//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p103"
	"unsafe"
)

func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, ag, bQ, U, V, ah, W, ai, X, bR, bS, aj, bT, H, ak int32
	var Y, bU, I, bV, bW, bX, J, al, am, K, an, Z, aa, ao, bY, L int32
	var ap, N, bZ, d, p, aq, b0, ar, b1, as, b2, x, b3, at, au, av int32
	var b4, b5, b6, O, aw, ax, ay, b7, q, az, P, aA, b8, aB, b9, aC int32
	var ca, cb, c, aD, aE, cc, aF, cd, aG, ce, cf, e, r, cg, ch, ci int32
	var aH, aI, aJ, Q, ab, cj, ck, cl, aK, aL, cm, cn, f, aM, aN, aO int32
	var z, A, B, C, aP, aQ, D, co, cp, h, aR, ac, aS, aT, aU, aV int32
	var cq, aW, cr, aX, cs, ct, g, E, cu, cv, cw, cx, aY, aZ, a0, a1 int32
	var a2, cy, ad, a3, cz, cA, cB, s, a4, cC, a5, cD, a6, cE, cF, y int32
	var cG, cH, F, a7, a8, a9, ba, bb, bc, cI, bd, be, cJ, cK, cL, cM int32
	var i, j, k, l, n, o, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, t, cN, cO, u, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, cP, cQ, bD, cR, cS, cT, cU, ae, cV, bE, bF, bG, bH, bI int32
	var v, bJ, af, bK, R, S, bL, bM, w, T, bN, bO, G int32
	var cW int64
	_, _, _, _, _ = bX, b3, b6, cM, cU
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	cW = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 46057
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	at = x + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 1 {
		goto N
	}
	au = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	if l2 < 1 {
		goto P
	}
	av = x + 29040
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, x+106331, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	ay = m.G1
	Fn780(m, ay+46021, 927, ay+2244)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
s:
	az = 930
	P = 0
	if q != 0 {
		goto R
	}
	aA = 0
	z = P
	A = aA
	B = aA
	C = az
e:
	aP = 0
	i = aP
	j = z
	k = A
	l = B
	n = C
	o = aP
a:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if k == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if i == 0 {
		v = n
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		v = n
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq == 0 {
		bH = i
		bI = n
		goto u
	}
	v = n
b:
	bJ = m.G1
	Fn780(m, bJ+46021, v, bJ+2244)
	a = m.M
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK == af {
		w = af
		goto n
	}
	R = af
	S = bK
S:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		w = R
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		w = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	w = R
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = w
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		G = w
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = w
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	q = b7
	goto s
f:
	bZ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
U:
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[4])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == 0 {
		goto T
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	q = b2
	goto s
p:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto v
	case 1:
		goto V
	default:
		goto K
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
q:
	X = 0
	bR = m.G1
	bS = Fn927(m, l3, l1+l2<<2, b+96, X, b+88, l2, U, bR+46057, X)
	a = m.M
	if bS < X {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj != 0 {
		Y = aj
		goto W
	}
	bT = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	Y = H
W:
	if l2 != 0 {
		N = Y
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		N = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 46057
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I + 106951
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, I+106331, b+64)
	a = m.M
	goto h
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	goto q
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	goto r
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if Z != 0 {
		N = Z
		goto f
	}
	bY = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	N = L
	goto f
V:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Z = K
	goto v
L:
	at = x + 8377
	goto M
N:
	au = 1
	goto O
P:
	av = x + 106951
	goto Q
u:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	v = bI
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483642), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bB = 928
	if u == 0 {
		v = bB
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cP = m.G33
	if bC == cP {
		goto B
	}
	cQ = m.G5
	if u == cQ {
		goto B
	}
	bD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bD+28805, b+32)
	a = m.M
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		v = bB
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	bG = 928
	if bF != 0 {
		v = bG
		goto b
	}
	bH = u
	bI = bG
	goto u
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
af:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	h = m.Env.PyObject_VectorcallMethod(m, cp, b+96, int32(-2147483647), D)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto o
	}
	ac = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		aT = ac
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS
ag:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h != 0 {
		goto ah
	}
	aV = 0
	i = aV
	j = aV
	k = e
	l = c
	n = aO
	o = D
	goto a
R:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto ai
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, q, aB)
	a = m.M
	c = ca
aj:
	if c != 0 {
		goto ak
	}
	z = P
	A = q
	B = 0
	C = az
	goto e
ai:
	cb = m.Env.PyObject_GetAttr(m, q, aB)
	a = m.M
	c = cb
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cc = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[6])))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aG == 0 {
		goto al
	}
	ce = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	e = ce
am:
	if e != 0 {
		goto an
	}
	z = P
	A = 0
	B = c
	C = 931
	goto e
al:
	cf = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	e = cf
	goto am
an:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		cg = m.G1
		ch = m.G6
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.Env.PyErr_SetString(m, ci, cg+52997)
		a = m.M
		z = P
		A = e
		B = c
		C = 932
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aI = b + 100
	aJ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	ab = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[8])))
	if ab != cj {
		goto ap
	}
	aK = 24
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(Q+aK)))
	if aL == 0 {
		goto D
	}
	cm = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aI, -2147483646, 0)
	a = m.M
	f = cm
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aO = 932
	if f != 0 {
		goto ae
	}
	z = 0
	A = e
	B = c
	C = aO
	goto e
D:
	cn = m.Env.PyObject_VectorcallDict(m, Q, aI, int32(-2147483646), int32(0))
	a = m.M
	f = cn
	goto ar
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if ck&8 == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aK = cl
	goto aq
ah:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[11])))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aX == 0 {
		goto as
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	g = cs
at:
	E = 933
	if g != 0 {
		goto au
	}
	i = 0
	j = h
	k = e
	l = c
	n = E
	o = D
	goto a
as:
	ct = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	g = ct
	goto at
au:
	cu = m.G26
	if g == cu {
		goto F
	}
	cv = m.G14
	if g == cv {
		goto F
	}
	cw = m.G5
	if g != cw {
		goto av
	}
F:
	cx = m.G26
	a0 = base.B2i32(g == cx)
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if a0 != 0 {
		goto ax
	}
	cy = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		t = ad
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2])))
	t = cA
	goto g
av:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aw
	}
	i = aY
	j = h
	k = e
	l = c
	n = E
	o = g
	goto a
ax:
	cB = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ay:
	cC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[11])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a6 == 0 {
		goto az
	}
	cE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	y = cE
aA:
	if y == 0 {
		i = s
		j = h
		k = e
		l = c
		n = E
		o = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	F = m.Env.PyObject_VectorcallMethod(m, cH, b+96, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bb = 0
	if F != 0 {
		goto aB
	}
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = 0
	goto a
az:
	cF = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	y = cF
	goto aA
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = m.G33
	if bc == cI {
		t = F
		goto g
	}
	bd = m.G5
	if F == bd {
		t = bd
		goto g
	}
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, be+28805, b+48)
	a = m.M
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = F
	goto a
B:
	ae = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ae == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(cV))) = u
	R = ae
	S = d
	goto S
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, as, b0, K, at, ab, au, ac, av, b1, b2, ad, aw, ae, ax int32
	var L, b3, b4, b5, b6, b7, ay, af, ag, az, b8, aA, aB, ah, v, w int32
	var b9, ca, cb, cc, aC, aD, ai, x, cd, aj, ce, B, aE, aF, cf, cg int32
	var ch, aG, j, ci, cj, ak, al, aH, aI, aJ, aK, y, aL, C, aM, ck int32
	var e, aN, aO, aP, aQ, cl, aR, cm, aS, cn, co, k, aT, aU, aV, cp int32
	var cq, cr, cs, ct, cu, cv, o, aW, aX, cw, aY, cx, aZ, cy, cz, a0 int32
	var a1, a2, a3, cA, a4, cB, a5, cC, cD, f, a6, cE, cF, a7, a8, a9 int32
	var N, cG, ba, cH, am, O, P, Q, bb, R, c, D, h, i, cI, cJ int32
	var bc, cK, an, bd, ao, be, bf, ap, aq, bg, bh, cL, cM, cN, bi, bj int32
	var bk, bl, d, E, bm, bn, cO, bo, cP, bp, cQ, cR, p, bq, br, bs int32
	var bt, bu, cS, bv, cT, bw, cU, cV, g, bx, cW, cX, by, S, bz, cY int32
	var cZ, c0, c1, T, bA, bB, bC, bD, bE, bF, bG, bH, q, l, r, s int32
	var bI, bJ, F, G, H, bK, bL, z, A, bM, c2, U, ar, V, bN, t int32
	var u, bO, bP, n, W, bQ, bR, X, bS, bT, I, Y, c3, c4, c5, Z int32
	var bU, bV, aa, bW, bX, bY, J int32
	var c6 int64
	_, _, _ = b5, ct, c5
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	as = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	c6 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	if l3 == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto t
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 96017
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 29040
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, L+106331, b+16)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	bY = m.G1
	Fn1193(m, bY+95919, 530, bY+2429)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 96017
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 29040
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, Y+106331, b+48)
	a = m.M
	goto e
N:
	I = v + 2
	goto b
O:
	I = v + 3
	goto b
h:
	aD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	aj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	ce = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cd, aj, ce)
	a = m.M
	if B == 0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
	j = B
v:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = m.G32
	if ci == cj {
		goto Q
	}
	y = 0
	aL = -2147483647
	C = j
	aM = b + 76
R:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	e = Fn1200(m, C, aM, aL)
	a = m.M
	if y == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if e == 0 {
		goto n
	}
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[17])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto S
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, x, aR)
	a = m.M
	k = cn
T:
	if k != 0 {
		goto U
	}
	z = 0
	A = 533
c:
	bM = m.G1
	Fn1193(m, bM+95919, A, bM+2429)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	U = z
	ar = c2
	V = 0
V:
	if 1073741823 < ar {
		t = U
		u = V
		goto o
	}
	bN = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		t = U
		u = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = U
	u = V
o:
	if t == 0 {
		n = u
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		n = u
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		n = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		J = n
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		J = n
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		J = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = n
	goto g
x:
	ay = (2 - l2) & 3
	if ay == 0 {
		ah = l2
		goto W
	}
	af = l2
	ag = b + 88 + l2<<2
	az = ay
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b8 == 0 {
		I = af
		goto b
	}
	aA = af + 1
	aB = az + -1
	if aB != 0 {
		af = aA
		ag = ag + 4
		az = aB
		goto X
	}
	ah = aA
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = ah
	w = b + 88 + ah<<2
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b9 == 0 {
		I = v
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ca != 0 {
		goto Z
	}
	I = v + 1
	goto b
K:
	b6 = m.G1
	b7 = Fn1234(m, l3, at, b+72, b+88, l2, K, b6+96017)
	a = m.M
	if b7 < 0 {
		goto e
	}
	goto x
t:
	if l2 != 2 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	b1 = m.G1
	b2 = Fn1234(m, l3, at, b+72, b+88, l2, K, b1+96017)
	a = m.M
	if b2 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto u
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cb == 0 {
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cc == 0 {
		goto O
	}
	aC = v + 4
	if aC != 2 {
		v = aC
		w = w + 16
		goto Y
	}
	goto h
q:
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		z = F
		A = G
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		z = F
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = F
	A = G
	goto c
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if s == 0 {
		z = q
		A = r
		goto c
	}
	F = q
	G = r
	H = s
	goto q
z:
	q = bF
	l = bG
	r = bH
	s = 0
	goto a
n:
	bE = m.G1
	Fn1193(m, bE+95919, 532, bE+2429)
	a = m.M
	n = 0
	goto i
P:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	cf = m.G20
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aF, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aG = Fn1199(m, aj)
	a = m.M
	if aG == 0 {
		goto n
	}
	j = aG
	goto v
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	y = al
	aL = 2
	C = ak
	aM = b + 72
	goto R
S:
	co = m.Env.PyObject_GetAttr(m, x, aR)
	a = m.M
	k = co
	goto T
U:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV != 0 {
		goto ai
	}
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+71358, b)
	a = m.M
aj:
	bF = 0
	bG = k
	bH = 533
	goto z
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cw = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[17])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aZ == 0 {
		goto al
	}
	cy = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, e, aY, o)
	a = m.M
	a0 = cy
am:
	a1 = 0
	if a1 <= a0 {
		goto an
	}
	F = a1
	G = 533
	H = o
	goto q
ai:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	o = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	if o != 0 {
		goto ak
	}
	goto aj
al:
	cz = m.Env.PyObject_SetAttr(m, e, aY, o)
	a = m.M
	a0 = cz
	goto am
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[17])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a5 == 0 {
		goto ao
	}
	cC = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ai, a4)
	a = m.M
	f = cC
ap:
	if f != 0 {
		goto aq
	}
	z = 0
	A = 534
	goto c
ao:
	cD = m.Env.PyObject_GetAttr(m, ai, a4)
	a = m.M
	f = cD
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G11
	if a6 == cE {
		goto ar
	}
	cF = m.G13
	if a6 != cF {
		goto as
	}
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 <= 1073741823 {
		goto at
	}
	R = 0
	c = f
	D = 0
r:
	h = 0
	i = R
j:
	if D != 0 {
		goto au
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto av
	}
	if bc <= i {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cK+i<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if bd < 1073741824 {
		bf = bd
		ap = an
		goto D
	}
	aq = an
E:
	d = aq
	E = i + 1
aw:
	if h == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cO = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[17])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bp == 0 {
		goto ax
	}
	cQ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, x, bo)
	a = m.M
	p = cQ
ay:
	bq = 535
	br = 0
	if p != 0 {
		goto az
	}
	q = d
	l = c
	r = bq
	s = br
	goto a
F:
	if 1073741823 < am {
		R = O
		c = P
		D = Q
		goto r
	}
	bb = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		R = O
		c = P
		D = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	c = P
	D = Q
	goto r
as:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto aA
	}
	F = 0
	G = 534
	H = f
	goto q
at:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	a9 = 0
	am = a8
	O = a9
	P = f
	Q = a9
	goto F
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if ba == 0 {
		q = 0
		l = N
		r = 534
		s = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cH
	O = -1
	P = N
	Q = ba
	goto F
k:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto aB
	}
	t = h
	u = e
	goto o
au:
	bg = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bg != 0 {
		d = bg
		E = i
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto k
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn1272(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto aC
	}
	bF = h
	bG = c
	bH = 534
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	aq = ap
	goto E
av:
	if bc <= i {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		aq = ao
		goto E
	}
	bf = be
	ap = ao
	goto D
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	U = h
	ar = bl
	V = e
	goto V
ax:
	cR = m.Env.PyObject_GetAttr(m, x, bo)
	a = m.M
	p = cR
	goto ay
az:
	bs = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(0 <= bs) {
		q = d
		l = c
		r = bq
		s = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bs != 0 {
		h = d
		i = E
		goto j
	}
	cS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bw == 0 {
		goto aD
	}
	cU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	g = cU
aE:
	bx = 536
	if g != 0 {
		goto aF
	}
	q = d
	l = c
	r = bx
	s = br
	goto a
aD:
	cV = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	g = cV
	goto aE
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G11
	if cW != cX {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if by <= S {
		goto I
	}
	if S <= by>>1 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S + 1
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+S<<2))) = d
d:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		h = d
		i = E
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		h = d
		i = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = E
	goto j
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
J:
	q = d
	l = c
	r = bx
	s = g
	goto a
aG:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	T = m.Env.PyObject_VectorcallMethod(m, c1, b+72, int32(-2147483646), int32(0))
	a = m.M
	if T != 0 {
		goto aI
	}
	goto J
I:
	cZ = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cZ < 0 {
		goto J
	}
	goto d
	goto d
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, af, bJ, B, ag, R, ah, S, ai, T, bK, bL, U, aj, V int32
	var ak, C, bM, bN, bO, W, bP, bQ, al, X, Y, am, bR, an, ao, Z int32
	var r, s, bS, bT, bU, bV, ap, e, g, aq, ar, bW, as, bX, at, bY int32
	var bZ, k, b0, au, b1, av, aa, b2, b3, aw, b4, b5, b6, b7, ax, t int32
	var ay, az, f, aA, aB, aC, aD, b8, aE, b9, aF, ca, cb, h, cc, aG int32
	var cd, aH, ce, cf, aI, cg, ch, ci, cj, aJ, u, aK, aL, c, aM, aN int32
	var aO, aP, ck, cl, d, aQ, cm, D, cn, co, cp, aR, cq, aS, aT, cr int32
	var cs, ct, cu, aU, aV, cv, aW, aX, cw, aY, cx, aZ, cy, a0, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, ab, cJ, a1, cK, a2, a3, a4, cL int32
	var a5, a6, cM, cN, a7, cO, a8, a9, cP, cQ, ba, cR, bb, bc, bd, cS int32
	var cT, be, bf, cU, bg, cV, bh, cW, bi, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, i, E, c7, F, G, ac, bj, H, I, J, bk, bl, K int32
	var v, w, x, y, bm, bn, bo, bp, bq, br, o, p, q, bs, j, l int32
	var n, bt, bu, bv, bw, L, bx, by, N, bz, bA, z, O, c8, c9, da int32
	var P, bB, bC, Q, bD, bE, bF, A int32
	var db int64
	var dc, dd, bG, ad, de, bH, ae, df float64
	_, _, _, _ = bO, cH, c5, da
	bI = m.G0
	b = bI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	db = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	if l3 == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto v
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto w
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 79264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29040
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+106331, b+32)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bF = m.G1
	Fn1332(m, bF+79246, 103, bF+2799)
	a = m.M
	A = 0
g:
	m.G0 = b + 112
	return A
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 79264
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + 29040
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, O+106331, b+64)
	a = m.M
	goto e
P:
	z = r + 2
	goto d
Q:
	z = r + 3
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
S:
	bW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[22])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if at == 0 {
		goto T
	}
	bY = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	k = bY
U:
	if k != 0 {
		goto V
	}
	o = e
	p = g
	q = 104
b:
	bs = m.G1
	Fn1332(m, bs+79246, q, bs+2799)
	a = m.M
	j = 0
	l = o
	n = p
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		A = j
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		A = j
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		A = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = j
	goto g
z:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto W
	}
	X = l2
	Y = b + 104 + l2<<2
	am = al
X:
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bR == 0 {
		z = X
		goto d
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto X
	}
	Z = an
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Z
	s = b + 104 + Z<<2
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		z = r
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto Z
	}
	z = r + 1
	goto d
M:
	W = 0
	bP = m.G1
	bQ = Fn1408(m, l3, ag, b+88, W, b+104, l2, B, bP+79264, W)
	a = m.M
	if bQ < W {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto h
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = 0
	bK = m.G1
	bL = Fn1408(m, l3, ag, b+88, T, b+104, l2, B, bK+79264, T)
	a = m.M
	if bL < T {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto w
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto Q
	}
	ap = r + 4
	if ap != 2 {
		r = ap
		s = s + 16
		goto Y
	}
	goto h
T:
	bZ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	k = bZ
	goto U
V:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if av == 0 {
		goto ae
	}
	aa = 104
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+14034)
	a = m.M
	if b3 != 0 {
		K = aa
		goto o
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		t = aw
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		K = aa
		goto o
	}
	b5 = m.G1
	b6 = m.G24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+53150)
	a = m.M
	K = aa
o:
	v = e
	w = k
	x = g
	y = K
p:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		o = v
		p = x
		q = y
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		o = v
		p = x
		q = y
		goto b
	}
	bo = v
	bp = w
	bq = x
	br = y
af:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	o = bo
	p = bq
	q = br
	goto b
A:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	f = Fn1428(m, t, 0)
	a = m.M
	if f != 0 {
		goto ag
	}
	H = t
	I = g
	J = 104
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if bk <= 1073741823 {
		goto ai
	}
	o = e
	p = I
	q = J
	goto b
ae:
	ax = m.Env.PyObject_Call(m, k, au, int32(0))
	a = m.M
	if ax != 0 {
		t = ax
		goto A
	}
	K = 104
	goto o
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	b8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aF == 0 {
		goto aj
	}
	ca = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	h = ca
ak:
	if h != 0 {
		goto al
	}
	o = e
	p = f
	q = 105
	goto b
aj:
	cb = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	h = cb
	goto ak
al:
	cc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[23])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+64))
	if aH == 0 {
		goto am
	}
	ce = m.G1
	cf = m.Env.Py_EnterRecursiveCall(m, ce+14034)
	a = m.M
	if cf != 0 {
		goto E
	}
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aI != 0 {
		u = aI
		goto F
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		goto E
	}
	ch = m.G1
	ci = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+53150)
	a = m.M
E:
	v = e
	w = h
	x = f
	y = 105
	goto p
F:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto G
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	c = Fn1428(m, u, 1)
	a = m.M
	if c != 0 {
		goto an
	}
	H = u
	I = f
	J = 105
	goto ah
am:
	aJ = m.Env.PyObject_Call(m, h, aG, int32(0))
	a = m.M
	if aJ != 0 {
		u = aJ
		goto F
	}
	v = e
	w = h
	x = f
	y = 105
	goto p
an:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[25])))
	d = m.Env.PyNumber_Add(m, f, cl)
	a = m.M
	if d == 0 {
		o = c
		p = f
		q = 106
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G25
	if aQ != cm {
		goto ao
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G25
	if D != cn {
		goto ap
	}
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dc, dd))
	a = m.M
	i = co
a:
	if i != 0 {
		E = i
		goto i
	}
j:
	v = c
	w = d
	x = f
	y = 106
	goto p
J:
	if 1073741823 < ac {
		j = G
		l = c
		n = f
		goto c
	}
	bj = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		j = G
		l = c
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = G
	l = c
	n = f
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = d
	ac = F
	goto J
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	ac = c7
	goto J
ao:
	cI = m.G27
	if aQ != cI {
		goto aq
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G27
	if ab != cJ {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a1) {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK * (1 - a1&3)
	if a2 != 0 {
		goto at
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 < 1073741824 {
		bd = a3
		goto K
	}
	E = c
	goto i
ap:
	cp = m.G27
	if D != cp {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aR) {
		goto av
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cq * (1 - aR&3)
	if aS != 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT <= 1073741823 {
		goto ax
	}
	j = d
	l = c
	n = f
	goto c
au:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ct&1 == 0 {
		goto r
	}
	cu = m.G25
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aU == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto r
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cv
	goto a
s:
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(ad, de))
	a = m.M
	i = cs
	goto a
aw:
	ad = base.F64_convert_i32_s(aS)
	goto s
av:
	bG = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bG, float64(-1)) != 0 {
		ad = bG
		goto s
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		ad = float64(-1)
		goto s
	}
	goto j
ax:
	F = aT + 1
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if aW == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto k
	}
	cw = m.G39
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cw != aY {
		i = aY
		goto a
	}
	cx = m.G39
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aZ {
		goto k
	}
	cy = m.G39
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = a0
	if a0 != 0 {
		goto k
	}
	cz = m.G39
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+106731, b)
	a = m.M
	goto j
aq:
	c6 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	i = c6
	goto a
t:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if be == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 0 {
		goto l
	}
	cU = m.G39
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cU != bg {
		i = bg
		goto a
	}
	cV = m.G39
	bh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bh {
		goto l
	}
	cW = m.G39
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = bi
	if bi != 0 {
		goto l
	}
	cX = m.G39
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+106731, b+16)
	a = m.M
	goto j
u:
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cT = m.Env.PyFloat_FromDouble(m, base.F64_add(ae, df))
	a = m.M
	i = cT
	goto a
ay:
	ae = base.F64_convert_i32_s(bb)
	goto u
az:
	bH = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bH, float64(-1)) != 0 {
		ae = bH
		goto u
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		ae = float64(-1)
		goto u
	}
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	E = c
	goto i
ar:
	cQ = m.G25
	if ab != cQ {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ba) {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cR * (1 - ba&3)
	if bb != 0 {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bc {
		E = c
		goto i
	}
	bd = bc
	goto K
L:
	cO = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a8 == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		goto t
	}
	cP = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cP
	goto a
as:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cN&1 == 0 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 <= 1073741823 {
		goto aA
	}
	j = d
	l = c
	n = f
	goto c
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a4) {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = cL * (1 - a4&3)
	if a5 != 0 {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 <= 1073741823 {
		goto aC
	}
	j = d
	l = c
	n = f
	goto c
aB:
	cM = m.Env.PyLong_FromSsize_t(m, a5+a2)
	a = m.M
	i = cM
	goto a
aC:
	F = a6 + 1
	goto q
aA:
	F = a7 + 1
	goto q
ai:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		o = e
		p = I
		q = J
		goto b
	}
	bo = e
	bp = H
	bq = I
	br = J
	goto af
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ca, b, cb, ag, ah, az, cc, cd, u, O, ce, cf, cg, P, aA int32
	var e, ch, aB, ci, aC, cj, Q, ck, cl, cm, aD, aE, cn, h, co, cp int32
	var cq, cr, aF, aG, aH, aI, aJ, cs, R, ct, aK, cu, cv, i, cw, cx int32
	var cy, cz, aL, aM, cA, aN, cB, cC, j, aO, aP, S, cD, cE, d, aQ int32
	var ai, aR, aS, aT, cF, aU, cG, aV, cH, cI, B, aW, aX, cJ, cK, g int32
	var aY, aZ, a0, cL, cM, a1, a2, a3, a4, a5, T, cN, a6, cO, U, aj int32
	var V, W, a7, X, c, D, v, o, cP, cQ, a8, cR, ak, a9, al, ba int32
	var am, bb, an, bc, bd, cS, cT, cU, be, bf, bg, bh, bi, f, bj, bk int32
	var bl, cV, cW, E, F, bm, bn, ao, ap, bo, bp, Y, p, w, Z, l int32
	var bq, br, bs, bt, cX, cY, cZ, c0, bu, bv, bw, bx, c1, by, c2, bz int32
	var c3, c4, k, bA, bB, c5, c6, aa, bC, aq, bD, bE, bF, bG, bH, c7 int32
	var ar, bI, c8, c9, bJ, bK, bL, bM, bN, bO, da, as, bP, db, dc, bQ int32
	var dd, at, de, G, bR, bS, df, dg, dh, bT, ab, bU, bV, bW, bX, bY int32
	var H, C, I, J, K, bZ, b0, x, y, z, A, b1, b2, q, r, s int32
	var b3, au, av, ac, di, aw, ad, ae, ax, b4, t, L, b5, b6, n, af int32
	var b7, b8, b9, N int32
	var dj int64
	_, _ = cg, cm
	ay = 0
	ca = m.G0
	b = ca - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	cb = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	if l3 == ay {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 68296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 106951
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+106331, b)
	a = m.M
b:
	b9 = m.G1
	Fn1914(m, b9+68263, 79, b9+2217)
	a = m.M
	N = 0
e:
	m.G0 = b + 64
	return N
t:
	if h != 0 {
		goto N
	}
	ab = 80
i:
	bU = 0
	q = ab
	r = bU
	s = bU
a:
	b3 = m.G1
	Fn1914(m, b3+68263, q, b3+2217)
	a = m.M
	au = r
	av = 0
	ac = s
O:
	if ac == 0 {
		t = au
		L = av
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	aw = di
	ad = au
	ae = av
	ax = ac
P:
	if 1073741823 < aw {
		t = ad
		L = ae
		goto f
	}
	b4 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4
	if b4 != 0 {
		t = ad
		L = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	t = ad
	L = ae
f:
	if t == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	n = L
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		N = n
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		N = n
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b8
	if b8 != 0 {
		N = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	N = n
	goto e
Q:
	cn = m.Env.PyObject_GetAttr(m, e, aB)
	a = m.M
	h = cn
	goto t
R:
	if u == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	ch = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[27])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aC == 0 {
		goto Q
	}
	cj = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, e, aB)
	a = m.M
	h = cj
	goto t
r:
	if l2 != 1 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	e = P
	goto k
s:
	cc = m.G1
	cd = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cc+68296)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd < 0 {
		goto R
	}
	if l2 != 0 {
		e = u
		goto k
	}
	if u != 0 {
		e = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 68296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 106951
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+106331, b+32)
	a = m.M
	goto b
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto s
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		q = x
		r = y
		s = A
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		q = x
		r = y
		s = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = x
	r = y
	s = A
	goto a
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if J == 0 {
		q = H
		r = I
		s = K
		goto a
	}
	x = H
	y = I
	z = J
	A = K
	goto d
v:
	bY = 0
	H = bV
	C = bW
	I = bY
	J = bY
	K = bX
	goto g
N:
	co = m.G26
	if h == co {
		goto w
	}
	cp = m.G14
	if h == cp {
		goto w
	}
	cq = m.G5
	if h != cq {
		goto U
	}
w:
	cr = m.G26
	aH = base.B2i32(h == cr)
V:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aH != 0 {
		goto W
	}
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[28])))
	if R == 0 {
		goto X
	}
	cu = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	i = cu
Y:
	if i != 0 {
		goto Z
	}
	ab = 81
	goto i
U:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aF <= aG {
		aH = aG
		goto V
	}
	bV = 80
	bW = h
	bX = aF
	goto v
y:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bM == 0 {
		goto aa
	}
	da = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		n = as
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[29])))
	n = dc
	goto c
W:
	cA = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[27])))
	if R == 0 {
		goto ab
	}
	cB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	j = cB
ac:
	aO = 86
	if j == 0 {
		ab = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
ad:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483647), S)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto l
	}
	ai = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		aS = ai
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
ae:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d != 0 {
		goto af
	}
	q = aO
	r = S
	s = 0
	goto a
X:
	cv = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	i = cv
	goto Y
Z:
	cw = m.G26
	if i == cw {
		goto A
	}
	cx = m.G14
	if i == cx {
		goto A
	}
	cy = m.G5
	if i != cy {
		goto ag
	}
A:
	cz = m.G26
	bM = base.B2i32(i == cz)
	goto y
ag:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aL <= aM {
		bM = aM
		goto y
	}
	bV = 81
	bW = i
	bX = aL
	goto v
ab:
	cC = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	j = cC
	goto ac
af:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto ah
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	B = cH
ai:
	aW = 90
	if B == 0 {
		q = aW
		r = S
		s = d
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = Fn1906(m, cK, b+60, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if g == 0 {
		q = aW
		r = aX
		s = d
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G11
	if a0 == cL {
		goto aj
	}
	cM = m.G13
	if a0 != cM {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto al
	}
	X = 0
	c = g
	D = 0
m:
	v = X
	o = 0
am:
	if D != 0 {
		goto an
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP != cQ {
		goto ao
	}
	if a8 <= v {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cR+v<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if a9 < 1073741824 {
		am = ak
		bb = a9
		goto C
	}
	an = ak
D:
	bi = v + 1
	f = an
ap:
	if o == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G32
	if cV == cW {
		goto ar
	}
	Y = -2147483647
	p = 0
	w = f
	Z = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	l = Fn1906(m, w, Z, Y)
	a = m.M
	if p == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if l != 0 {
		goto as
	}
	x = 91
	y = f
	z = c
	A = d
	goto d
ah:
	cI = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	B = cI
	goto ai
F:
	if 1073741823 < aj {
		X = U
		c = V
		D = W
		goto m
	}
	a7 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		X = U
		c = V
		D = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = U
	c = V
	D = W
	goto m
ak:
	a4 = 90
	a5 = 0
	T = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if T != 0 {
		goto at
	}
	H = a4
	C = g
	I = a5
	J = 0
	K = d
	goto g
al:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 0
	U = a3
	aj = a2
	V = g
	W = a3
	goto F
at:
	cN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	if a6 == 0 {
		H = a4
		C = g
		I = a5
		J = T
		K = d
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	U = -1
	aj = cO
	V = T
	W = a6
	goto F
au:
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[27])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bz == 0 {
		goto av
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, by)
	a = m.M
	k = c3
aw:
	bA = 93
	if k != 0 {
		goto ax
	}
	x = bA
	y = f
	z = c
	A = d
	goto d
h:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= 1073741823 {
		goto ay
	}
	t = o
	L = d
	goto f
an:
	bc = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bc != 0 {
		bi = v
		f = bc
		goto ap
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = Fn1937(m, bd, cT)
	a = m.M
	if cU != 0 {
		goto az
	}
	x = 90
	y = o
	z = c
	A = d
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + 1
	an = am
	goto D
ao:
	if a8 <= v {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16+v<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		an = al
		goto D
	}
	am = al
	bb = ba
	goto C
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	aw = bh
	ad = o
	ae = d
	ax = d
	goto P
ar:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bm + 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bn + 1
aB:
	ao = 2
	ap = b + 56
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Y = ao
	p = F
	w = E
	Z = ap
	goto o
as:
	cX = m.G26
	if l == cX {
		goto H
	}
	cY = m.G14
	if l == cY {
		goto H
	}
	cZ = m.G5
	if l != cZ {
		goto aC
	}
H:
	c0 = m.G26
	bv = base.B2i32(l == c0)
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if bv == 0 {
		v = bi
		o = f
		goto am
	}
	goto au
aC:
	bu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aD
	}
	H = 91
	C = l
	I = f
	J = c
	K = d
	goto g
av:
	c4 = m.Env.PyObject_GetAttr(m, e, by)
	a = m.M
	k = c4
	goto aw
ax:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto q
	}
	aq = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		bE = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
aF:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if aa == 0 {
		x = bA
		y = f
		z = c
		A = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[29])))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		bJ = ar
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[29])))
	bJ = c9
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	au = f
	av = bJ
	ac = d
	goto O
aa:
	bQ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[34])))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if G == 0 {
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	n = G
	goto c
aH:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aI
	}
	df = m.G20
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bS, dg)
	a = m.M
	if dh == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bT = Fn1917(m, at)
	a = m.M
	if bT != 0 {
		n = bT
		goto c
	}
aJ:
	ab = 83
	goto i
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, co, b, aI, an, ao, aJ, ap, aK, aq, aL, cp, cq, aM, cr, aN int32
	var cs, aO, ar, aP, ct, aQ, cu, aR, as, cv, J, cw, cx, cy, K, aS int32
	var aT, L, aU, aV, N, aW, at, au, av, aX, cz, aY, cA, aZ, aw, cB int32
	var a0, cC, a1, d, f, g, a2, a3, a4, cD, ax, cE, F, a5, u, cF int32
	var a6, a7, a8, cG, cH, cI, O, a9, ba, P, bb, bc, bd, be, cJ, cK int32
	var cL, bf, k, cM, bg, cN, bh, cO, cP, c, bi, bj, bk, cQ, cR, cS int32
	var cT, bl, bm, bn, bo, cU, ay, bp, cV, cW, l, bq, cX, o, br, cY int32
	var cZ, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, c0, c1, bC, c2 int32
	var bD, c3, c4, c5, az, bE, c6, c7, Q, c8, bF, c9, bG, da, h, db int32
	var bH, R, dc, dd, de, bI, i, df, S, T, dg, dh, di, bJ, j, dj int32
	var U, dk, dl, dm, bK, n, dn, bL, bM, bN, do, dp, dq, V, aA, aB int32
	var aC, bO, W, bP, bQ, bR, bS, bT, bU, aD, bV, bW, X, bX, bY, bZ int32
	var b0, v, w, b1, b2, b3, b4, b5, b6, b7, b8, b9, x, y, z, A int32
	var B, Y, Z, aa, ab, ac, ca, cb, p, q, r, s, cc, cd, C, D int32
	var E, ad, ae, af, ce, G, ag, ah, dr, aE, aF, aG, aH, cf, ai, aj int32
	var cg, ch, t, ak, ci, cj, al, ck, cl, am, cm, cn, H int32
	var ds, dt int64
	_, _, _ = cy, cF, cI
	I = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == I {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto k
	}
	if an == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 98087
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a6 = u + 7696
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto W
	}
	a7 = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto Y
	}
	a8 = u + 29040
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, u+106331, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bd = m.G1
	Fn3061(m, bd+98075, 380, bd+1860)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		H = t
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		H = t
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		H = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = t
	goto d
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = aj
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		t = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	t = aj
	goto e
x:
	if 1073741823 < aF {
		goto y
	}
	cf = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aG == 0 {
		t = aH
		goto e
	}
	ai = aG
	aj = aH
	goto w
f:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = G
	aF = dr
	aG = ag
	aH = ah
	goto x
g:
	ce = m.G1
	Fn3061(m, ce+98075, af, ce+1860)
	a = m.M
	G = ad
	ag = ae
	ah = 0
	goto f
p:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto aa
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	c = cO
ab:
	if c == 0 {
		X = k
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ac:
	cQ = m.G26
	if f == cQ {
		goto B
	}
	cR = m.G14
	if f == cR {
		goto B
	}
	cS = m.G5
	if f != cS {
		goto ad
	}
B:
	cT = m.G26
	bn = base.B2i32(f == cT)
ae:
	if bn == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		l = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
	l = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	bq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[43])))
	if o == 0 {
		aD = l
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
ag:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[44])))
	e = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483646), o)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e != 0 {
		goto ah
	}
	ad = g
	ae = d
	af = 387
	goto g
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	cJ = m.G20
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, be, cK)
	a = m.M
	if cL != 0 {
		goto aj
	}
	ad = g
	ae = d
	af = 387
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
al:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ax, cE)
	a = m.M
	if F == 0 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	k = F
	goto p
s:
	switch l2 + -1 {
	case 0:
		at = I
		au = 0
		goto I
	case 1:
		aV = I
		goto J
	case 2:
		goto am
	default:
		goto T
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
t:
	cp = m.G1
	cq = Fn3150(m, l3, l1+l2<<2, b+80, b+64, l2, an, cp+98087)
	a = m.M
	if cq < 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM != 0 {
		ar = aM
		goto an
	}
	cr = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aN {
		goto ao
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN + 1
ao:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	ar = aO
an:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		as = aP
		goto ap
	}
	ct = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aQ {
		goto aq
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aQ + 1
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	as = aR
ap:
	if l2 != 0 {
		d = as
		f = ar
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		d = as
		f = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 98087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106951
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, J+106331, b+32)
	a = m.M
	goto k
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto t
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto u
S:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto v
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if au != 0 {
		aw = au
		goto av
	}
	cz = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aY {
		goto aw
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY + 1
aw:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	aw = aZ
av:
	if at != 0 {
		d = at
		f = aw
		goto h
	}
	cB = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a0 {
		goto ax
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a0 + 1
ax:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	d = a1
	f = aw
	goto h
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	at = aV
	au = N
	goto I
am:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = L
	goto J
U:
	a6 = u + 8377
	goto V
W:
	a7 = 1
	goto X
Y:
	a8 = u + 106951
	goto Z
H:
	bf = Fn3064(m, ax)
	a = m.M
	if bf != 0 {
		k = bf
		goto p
	}
	ad = g
	ae = d
	af = 387
	goto g
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aa:
	cP = m.Env.PyObject_GetAttr(m, k, bg)
	a = m.M
	c = cP
	goto ab
a:
	ad = E
	ae = C
	af = D
	goto g
i:
	if s == 0 {
		C = p
		D = q
		E = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		C = p
		D = q
		E = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		C = p
		D = q
		E = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	C = p
	D = q
	E = r
	goto a
K:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = Z
	q = aa
	r = ab
	s = ac
	goto i
b:
	if x == 0 {
		p = y
		q = z
		r = A
		s = B
		goto i
	}
	Y = x
	Z = y
	aa = z
	ab = A
	ac = B
	goto K
L:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	x = b5
	y = b6
	z = b7
	A = b8
	B = b9
	goto b
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 <= 1073741823 {
		goto aA
	}
	x = v
	y = h
	z = 392
	A = e
	B = w
	goto b
M:
	v = 0
	w = S
	goto j
z:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX <= 1073741823 {
		goto aB
	}
	x = c
	y = d
	z = 387
	A = g
	B = 0
	goto b
C:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD != 0 {
		X = aD
		goto z
	}
	Y = c
	Z = d
	aa = 387
	ab = g
	ac = 0
	goto K
ad:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bm < bl {
		aD = bl
		goto C
	}
	bn = bm
	goto ae
af:
	cU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[41])))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		l = ay
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[41])))
	l = cW
	goto q
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c0 = m.G5
	if f != c0 {
		goto P
	}
	c1 = m.G5
	if d != c1 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = m.G5
	if bC <= 1073741823 {
		goto aC
	}
	ai = c2
	aj = e
	goto w
P:
	c4 = m.G5
	if d != c4 {
		h = d
		goto r
	}
	c5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[42])))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		Q = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[42])))
	Q = c7
aD:
	c8 = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bF {
		h = Q
		goto r
	}
	c9 = m.G5
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = bG
	if bG != 0 {
		h = Q
		goto r
	}
	da = m.G5
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	h = Q
r:
	db = m.G1
	bH = 392
	R = m.Env.PyObject_Str(m, f)
	a = m.M
	if R == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[45])))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	de = m.G33
	if dd == de {
		i = R
		goto aE
	}
	bI = Fn3161(m, R, dc)
	a = m.M
	if bI == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	i = bI
aE:
	df = m.G1
	S = 0
	T = m.Env.PyObject_Str(m, h)
	a = m.M
	if T == S {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[45])))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = m.G33
	if dh == di {
		j = T
		goto aF
	}
	bJ = Fn3161(m, T, dg)
	a = m.M
	if bJ == 0 {
		goto M
	}
	j = bJ
aF:
	dj = m.G1
	U = m.Env.PyObject_Str(m, e)
	a = m.M
	if U == 0 {
		v = j
		w = S
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[45])))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dm = m.G33
	if dl == dm {
		n = U
		goto aG
	}
	bK = Fn3161(m, U, dk)
	a = m.M
	if bK == 0 {
		v = j
		w = S
		goto j
	}
	n = bK
aG:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = 2
	aA = 25
	aB = 31
	aC = 7
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn3162(m, b+80, 5, do+dp+dq+V, bN<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bN)>>(uint(V)%32))&aC|(bM<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bM)>>(uint(V)%32))&aC)|(bO<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bO)>>(uint(V)%32))&aC))
	a = m.M
	if W != 0 {
		goto aH
	}
	v = j
	w = n
	goto j
aC:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	c3 = m.G5
	aE = e
	aF = bD
	aG = c3
	aH = e
	goto x
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(bT <= 1073741823) {
		G = e
		ag = h
		ah = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		G = e
		ag = h
		ah = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = e
	ag = h
	ah = W
	goto f
aB:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 0
	b0 = 387
	if bY != 0 {
		x = c
		y = d
		z = b0
		A = g
		B = bZ
		goto b
	}
	b4 = X
	b5 = c
	b6 = d
	b7 = b0
	b8 = g
	b9 = bZ
	goto L
aA:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	b3 = 392
	if b2 != 0 {
		x = v
		y = h
		z = b3
		A = e
		B = w
		goto b
	}
	b4 = i
	b5 = v
	b6 = h
	b7 = b3
	b8 = e
	b9 = w
	goto L
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, cc, b, d, L, N, au, O, av, P, aw, Q, ax, R, ay, S int32
	var az, T, aA, U, aB, V, aC, cd, ce, aD, cf, aE, cg, aF, W, aG int32
	var ch, aH, ci, aI, X, aJ, cj, aK, ck, aL, Y, aM, cl, aN, cm, aO int32
	var Z, aP, cn, aQ, co, aR, aa, aS, cp, aT, cq, aU, ab, aV, cr, aW int32
	var cs, aX, ac, aY, ct, aZ, cu, a0, ad, cv, f, cw, cx, cy, g, a1 int32
	var a2, ae, a3, af, a4, ag, a5, ah, a6, ai, a7, aj, a8, ak, a9, h int32
	var ba, bb, al, bc, cz, am, cA, bd, cB, be, an, bf, cC, bg, cD, bh int32
	var ao, bi, cE, bj, cF, bk, ap, bl, cG, bm, cH, bn, aq, bo, cI, bp int32
	var cJ, bq, ar, br, cK, bs, cL, bt, as, bu, cM, bv, cN, bw, at, bx int32
	var cO, by, cP, bz, i, j, k, l, n, o, p, q, cQ, r, s, bA int32
	var bB, t, bC, bD, u, bE, bF, v, bG, bH, w, bI, bJ, x, bK, bL int32
	var y, bM, bN, z, bO, bP, A, bQ, bR, c, cR, bS, bT, bU, cS, cT int32
	var cU, B, bV, bW, C, bX, bY, D, bZ, b0, E, b1, b2, F, b3, b4 int32
	var G, b5, b6, H, b7, b8, I, b9, ca, cb, e int32
	var J, cV, cW, cX, cY, cZ int64
	_, _, _ = cy, cR, cU
	K = 0
	cc = m.G0
	b = cc - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	d = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == K {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 43571
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	bS = c + 7696
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto Q
	}
	bT = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto S
	}
	bU = c + 29040
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, c+106331, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	cb = m.G1
	Fn5071(m, cb+43554, 129, cb+1482)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = Fn5152(m, cQ, k, i, l, j, n, o, p, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		e = r
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		e = r
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = r
	goto b
u:
	switch l2 + -1 {
	case 0:
		bb = K
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto U
	default:
		goto N
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	cd = m.G1
	ce = Fn5123(m, l3, l1+l2<<2, b+64, b+112, l2, L, cd+43571)
	a = m.M
	if ce < 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		W = aD
		goto V
	}
	cf = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aE {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aE + 1
W:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	W = aF
V:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		X = aG
		goto X
	}
	ch = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aH {
		goto Y
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aH + 1
Y:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	X = aI
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		Y = aJ
		goto Z
	}
	cj = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aK {
		goto aa
	}
	ck = m.G26
	*(*int32)(unsafe.Add(a, uint32(ck))) = aK + 1
aa:
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	Y = aL
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		Z = aM
		goto ab
	}
	cl = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aN {
		goto ac
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = aN + 1
ac:
	aO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	Z = aO
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		aa = aP
		goto ad
	}
	cn = m.G14
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto ae
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
ae:
	aR = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aa = aR
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ab = aS
		goto af
	}
	cp = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto ag
	}
	cq = m.G14
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
ag:
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ab = aU
af:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ac = aV
		goto ah
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto ai
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
ai:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ac = aX
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aY != 0 {
		ad = aY
		goto aj
	}
	ct = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto ak
	}
	cu = m.G26
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
ak:
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ad = a0
aj:
	if l2 != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 43571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, f+106331, b+32)
	a = m.M
	goto d
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto z
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto A
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	goto C
M:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		am = bb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	am = cz
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	if am != 0 {
		an = am
		goto av
	}
	cA = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < bd {
		goto aw
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = bd + 1
aw:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	an = be
av:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf != 0 {
		ao = bf
		goto ax
	}
	cC = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bg {
		goto ay
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bg + 1
ay:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	ao = bh
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bi != 0 {
		ap = bi
		goto az
	}
	cE = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < bj {
		goto aA
	}
	cF = m.G26
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj + 1
aA:
	bk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	ap = bk
az:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl != 0 {
		aq = bl
		goto aB
	}
	cG = m.G14
	bm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < bm {
		goto aC
	}
	cH = m.G14
	*(*int32)(unsafe.Add(a, uint32(cH))) = bm + 1
aC:
	bn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aq = bn
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo != 0 {
		ar = bo
		goto aD
	}
	cI = m.G14
	bp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < bp {
		goto aE
	}
	cJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp + 1
aE:
	bq = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ar = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br != 0 {
		as = br
		goto aF
	}
	cK = m.G14
	bs = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bs {
		goto aG
	}
	cL = m.G14
	*(*int32)(unsafe.Add(a, uint32(cL))) = bs + 1
aG:
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	as = bt
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bu != 0 {
		at = bu
		goto aH
	}
	cM = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bv {
		goto aI
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bv + 1
aI:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	at = bw
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != 0 {
		i = ao
		j = aq
		k = an
		l = ap
		n = ar
		o = as
		p = at
		q = bx
		goto c
	}
	cO = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < by {
		goto aJ
	}
	cP = m.G26
	*(*int32)(unsafe.Add(a, uint32(cP))) = by + 1
aJ:
	bz = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	i = ao
	j = aq
	k = an
	l = ap
	n = ar
	o = as
	p = at
	q = bz
	goto c
F:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bb = h
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto F
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto G
I:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto H
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto I
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto J
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto K
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto L
O:
	bS = c + 8377
	goto P
Q:
	bT = 1
	goto R
S:
	bU = c + 106951
	goto T
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, al, bU, H, am, U, an, V, ao, bV, bW, W, ap, X, aq int32
	var I, bX, bY, bZ, b0, b1, ar, Y, Z, as, b2, at, au, aa, u, v int32
	var b3, b4, b5, b6, av, b7, aw, b8, ax, b9, ca, w, ay, az, cb, cc int32
	var cd, ce, cf, aA, cg, ab, ch, x, aB, aC, ci, cj, ck, aD, g, cl int32
	var aE, cm, aF, cn, co, e, aG, aH, aI, cp, ac, cq, y, aJ, aK, cr int32
	var cs, ct, aL, h, cu, aM, cv, aN, cw, cx, c, aO, aP, aQ, cy, ad int32
	var cz, z, aR, aS, cA, cB, cC, aT, i, cD, aU, cE, aV, cF, cG, d int32
	var aW, aX, cH, cI, aY, cJ, aZ, cK, a0, a1, a2, cL, a3, a4, cM, cN int32
	var a5, cO, a6, a7, cP, a8, a9, cQ, ba, cR, bb, cS, bc, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, A, ae, af, c3, J, ag, bd, f, be int32
	var bf, c4, c5, K, k, bg, bh, bi, bj, c6, bk, ah, c7, bl, l, bm int32
	var B, C, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ai int32
	var aj, L, N, D, O, bA, bB, ak, bC, n, o, p, q, bD, bE, r int32
	var s, t, bF, bG, bH, bI, j, bJ, E, P, bK, bL, Q, bM, bN, F int32
	var R, c8, c9, da, S, bO, bP, T, bQ, bR, bS, G int32
	var db int64
	_, _, _ = bZ, c1, da
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	db = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 43678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 29040
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+106331, b+16)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bS = m.G1
	Fn6104(m, bS+43645, 94, bS+2023)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 43678
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 29040
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, R+106331, b+48)
	a = m.M
	goto c
T:
	F = u + 2
	goto b
U:
	F = u + 3
	goto b
f:
	b7 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	if b8 == 0 {
		goto s
	}
	ax = 95
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[55])))
	w = Fn6095(m, ca)
	a = m.M
	if w == 0 {
		j = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	cb = m.G5
	if w != cb {
		goto s
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[56])))
	ce = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Fn6156(m, cf, cd)
	a = m.M
	j = ax
a:
	bJ = m.G1
	Fn6104(m, bJ+43645, j, bJ+2023)
	a = m.M
	E = 0
V:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		G = E
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		G = E
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		G = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = E
	goto e
u:
	ar = (2 - l2) & 3
	if ar == 0 {
		aa = l2
		goto W
	}
	Y = l2
	Z = b + 72 + l2<<2
	as = ar
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 == 0 {
		F = Y
		goto b
	}
	at = Y + 1
	au = as + -1
	if au != 0 {
		Y = at
		Z = Z + 4
		as = au
		goto X
	}
	aa = at
W:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aa
	v = b + 72 + aa<<2
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b3 == 0 {
		F = u
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b4 != 0 {
		goto Z
	}
	F = u + 1
	goto b
Q:
	b0 = m.G1
	b1 = Fn6148(m, l3, am, b+80, b+72, l2, H, b0+43678)
	a = m.M
	if b1 < 0 {
		goto c
	}
	goto u
q:
	if l2 != 2 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto f
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bV = m.G1
	bW = Fn6148(m, l3, am, b+80, b+72, l2, H, bV+43678)
	a = m.M
	if bW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
R:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b5 == 0 {
		goto T
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b6 == 0 {
		goto U
	}
	av = u + 4
	if av != 2 {
		u = av
		v = v + 16
		goto Y
	}
	goto f
s:
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ab, ch)
	a = m.M
	if x == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		g = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	g = x
v:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[58])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto af
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	e = cn
ag:
	if e != 0 {
		goto ah
	}
	ai = 0
	aj = g
w:
	L = 0
	N = ai
	D = aj
	O = 96
x:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	ak = 0
	if N == ak {
		r = L
		s = ak
		t = O
		goto m
	}
	n = L
	o = N
	p = ak
	q = O
g:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = n
		s = p
		t = q
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = n
		s = p
		t = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = n
	s = p
	t = q
m:
	if r == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		j = t
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		j = t
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	goto a
ae:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aC, cj)
	a = m.M
	if ck != 0 {
		goto ai
	}
	j = 96
	goto a
z:
	aD = Fn6108(m, ab)
	a = m.M
	if aD != 0 {
		g = aD
		goto v
	}
	j = 96
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	co = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	e = co
	goto ag
A:
	bC = 0
	n = bC
	o = e
	p = bC
	q = 97
	goto g
B:
	n = c
	o = e
	p = 0
	q = 97
	goto g
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[55])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if y == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		h = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	h = y
D:
	cu = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[59])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aN == 0 {
		goto ak
	}
	cw = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	c = cw
al:
	if c != 0 {
		goto am
	}
	L = 0
	N = e
	D = h
	O = 97
	goto x
aj:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto an
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aK, cs)
	a = m.M
	if ct == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aL = Fn6108(m, ac)
	a = m.M
	if aL == 0 {
		goto A
	}
	h = aL
	goto D
ak:
	cx = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	c = cx
	goto al
am:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55])))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ad, cz)
	a = m.M
	if z == 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		i = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	i = z
F:
	cD = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[60])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aV == 0 {
		goto ap
	}
	cF = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	d = cF
aq:
	if d != 0 {
		goto ar
	}
	L = c
	N = e
	D = i
	O = 97
	goto x
ao:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aS, cB)
	a = m.M
	if cC == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn6108(m, ad)
	a = m.M
	if aT == 0 {
		goto B
	}
	i = aT
	goto F
ap:
	cG = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	d = cG
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G27
	if cH != cI {
		goto at
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if aY != cJ {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cK * (1 - aZ&3)
	if a0 != 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		af = d
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	af = d
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	J = af
	ag = c3
aw:
	if 1073741823 < ag {
		f = J
		goto h
	}
	bd = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		f = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = J
h:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G32
	if c4 != c5 {
		goto ax
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
az:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c6 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[61])))
	if bk == 0 {
		goto aA
	}
	l = bk
	bm = b + 80
	B = K
	C = k
	bn = 2
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	bp = m.Env.PyObject_Vectorcall(m, B, bm, bn, l)
	a = m.M
	if C == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bp != 0 {
		E = bp
		goto V
	}
	j = 96
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	J = c
	ag = ae
	goto aw
i:
	if A != 0 {
		af = A
		goto H
	}
	n = c
	o = e
	p = d
	q = 97
	goto g
at:
	c2 = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	A = c2
	goto i
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if a8 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+60))
	if a9 == 0 {
		goto j
	}
	cQ = m.G39
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cQ != ba {
		A = ba
		goto i
	}
	cR = m.G39
	bb = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bb {
		goto j
	}
	cS = m.G39
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = bc
	if bc != 0 {
		goto j
	}
	cT = m.G39
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 124
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+106731, b)
	a = m.M
	n = c
	o = e
	p = d
	q = 97
	goto g
O:
	cO = m.G27
	a6 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a6 == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	if a7 == 0 {
		goto o
	}
	cP = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = cP
	goto i
au:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cN&1 == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto aD
	}
	f = c
	goto h
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a2) {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = cL * (1 - a2&3)
	if a3 != 0 {
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto aF
	}
	f = c
	goto h
aE:
	cM = m.Env.PyLong_FromSsize_t(m, a3|a0)
	a = m.M
	A = cM
	goto i
aF:
	ae = a4 + 1
	goto N
aD:
	ae = a5 + 1
	goto N
aA:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ai = K
	aj = f
	goto w
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[61])))
	if bl == ah {
		ai = e
		aj = f
		goto w
	}
	l = bl
	bm = b + 84
	B = e
	C = ah
	bn = -2147483647
	goto aB
}
func Fn6243(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, c, aP, e, aQ, aR, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if b == 0 {
		goto b
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	O = m.G26
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	af = m.G5
	ag = m.Env.PyDict_SetItem(m, b, ae, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = m.G5
	ak = m.Env.PyDict_SetItem(m, b, ai, aj)
	a = m.M
	if ak < 0 {
		goto a
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
	an = m.G5
	ao = m.Env.PyDict_SetItem(m, b, am, an)
	a = m.M
	if ao < 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[77])))
	ar = m.G5
	as = m.Env.PyDict_SetItem(m, b, aq, ar)
	a = m.M
	if as < 0 {
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[78])))
	av = m.G26
	aw = m.Env.PyDict_SetItem(m, b, au, av)
	a = m.M
	if aw < 0 {
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = m.Env.PyDict_SetItem(m, b, ay, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aG = m.Env.PyDict_SetItem(m, b, aD, aF)
	a = m.M
	if aG < 0 {
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[81])))
	aJ = m.G5
	aK = m.Env.PyDict_SetItem(m, b, aI, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[82])))
	aN = m.G5
	aO = m.Env.PyDict_SetItem(m, b, aM, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	aP = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e {
		goto c
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	return c
b:
	h = m.G1
	Fn6255(m, h+87711, 2662, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn7108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, v, bS, w, aj, Q, ak, R, al, S, am, T, an, U, ao int32
	var V, ap, bT, bU, W, aq, X, ar, Y, as, Z, at, aa, au, ab, av int32
	var x, bV, bW, bX, bY, bZ, aw, ac, ax, ad, b0, ay, az, ae, n, o int32
	var b1, b2, b3, b4, aA, b5, aB, aC, h, b6, b7, b8, c, b9, aD, ca int32
	var cb, aE, aF, aG, cc, af, cd, r, aH, aI, ce, cf, cg, aJ, i, ch int32
	var ci, ag, ah, aK, aL, aM, aN, p, aO, f, aP, cj, k, aQ, l, aR int32
	var aS, aT, aU, aV, aW, ck, aX, cl, aY, cm, cn, aZ, a0, a1, co, cp int32
	var cq, cr, a2, a3, a4, a5, a6, cs, a7, ct, a8, cu, cv, j, cw, a9 int32
	var cx, ba, cy, cz, g, bb, bc, s, d, cA, bd, cB, be, cC, cD, bf int32
	var bg, bh, bi, bj, bk, y, z, bl, bm, A, B, bn, bo, bp, bq, e int32
	var br, q, C, bs, bt, D, bu, bv, E, bw, bx, F, by, bz, G, bA int32
	var bB, H, bC, bD, t, I, cE, cF, cG, J, bE, bF, K, bG, bH, L int32
	var bI, bJ, N, bK, bL, O, bM, bN, P, bO, bP, bQ, u int32
	var ai, cH, cI, cJ int64
	_, _ = bX, cG
	bR = m.G0
	b = bR - 128
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	v = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29040
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, x+106331, b)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bQ = m.G1
	Fn7008(m, bQ+85720, 14, bQ+808)
	a = m.M
	u = 0
f:
	m.G0 = b + 128
	return u
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29040
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, I+106331, b+32)
	a = m.M
	goto d
R:
	t = o + 2
	goto b
S:
	t = o + 3
	goto b
g:
	b5 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[87])))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto T
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, aC)
	a = m.M
	aE = ca
U:
	aF = 0
	if aF <= aE {
		goto V
	}
	e = 22
a:
	br = m.G1
	Fn7008(m, br+85720, e, br+808)
	a = m.M
	q = aF
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		u = q
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		u = q
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = q
	goto f
A:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto W
	}
	ac = b + 96 + l2<<2
	ax = aw
	ad = l2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b0 == 0 {
		t = ad
		goto b
	}
	ay = ad + 1
	az = ax + -1
	if az != 0 {
		ac = ac + 4
		ax = az
		ad = ay
		goto X
	}
	ae = ay
W:
	if uint32(l2+-3) < 3 {
		goto g
	}
	n = b + 96 + ae<<2
	o = ae
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 == 0 {
		t = o
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b2 != 0 {
		goto Z
	}
	t = o + 1
	goto b
O:
	bY = m.G1
	bZ = Fn7109(m, l3, aj, b+64, b+96, l2, w, bY+86808)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto A
t:
	if l2 != 6 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	goto g
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bT = m.G1
	bU = Fn7109(m, l3, aj, b+64, b+96, l2, w, bT+86808)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 5 < uint32(l2) {
		goto g
	}
	goto A
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto v
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto x
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto y
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b4 == 0 {
		goto S
	}
	aA = o + 4
	if aA != 6 {
		n = n + 16
		o = aA
		goto Y
	}
	goto g
T:
	cb = m.Env.PyObject_SetAttr(m, c, aB, aC)
	a = m.M
	aE = cb
	goto U
V:
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[88])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[89])))
	cd = *(*int32)(unsafe.Add(a, uint32(af)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cc, af, cd)
	a = m.M
	if r == 0 {
		goto am
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		i = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	i = r
B:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G32
	if ch == ci {
		goto an
	}
	p = i
	aO = b + 64 | 4
	f = 0
	aP = -2147483648
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[90])))
	if k == 0 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aq:
	l = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	if f == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if l != 0 {
		goto ar
	}
	e = 24
	goto a
am:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto E
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg != 0 {
		goto as
	}
	e = 24
	goto a
E:
	aJ = Fn7011(m, af)
	a = m.M
	if aJ != 0 {
		i = aJ
		goto B
	}
	e = 24
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
at:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
au:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	p = ag
	aO = b + 64
	f = ah
	aP = 1
	goto ao
G:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
H:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		e = A
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		e = A
		goto a
	}
	bp = A
	bq = B
	goto G
I:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		e = y
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		e = y
		goto a
	}
	bp = y
	bq = z
	goto G
J:
	if a5 == 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
	d = h
c:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[91])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aw
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, d)
	a = m.M
	bf = cC
ax:
	if 0 <= bf {
		goto ay
	}
	A = 29
	B = d
	goto H
ap:
	if f == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	y = 24
	z = p
	goto I
ar:
	ck = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[92])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aY == 0 {
		goto az
	}
	cm = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cm
aA:
	if 0 <= aZ {
		goto aB
	}
	A = 24
	B = l
	goto H
az:
	cn = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = cn
	goto aA
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	co = m.G26
	if h == co {
		goto L
	}
	cp = m.G14
	if h == cp {
		goto L
	}
	cq = m.G5
	if h != cq {
		goto aC
	}
L:
	cr = m.G26
	a5 = base.B2i32(h == cr)
	goto J
aC:
	a2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto J
	}
	e = 29
	goto a
av:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[93])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a8 == 0 {
		goto aD
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	j = cu
aE:
	if j != 0 {
		goto aF
	}
	e = 29
	goto a
aD:
	cv = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	j = cv
	goto aE
aF:
	cw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[94])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if ba == 0 {
		goto aG
	}
	cy = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cy
aH:
	if g != 0 {
		goto aI
	}
	y = 29
	z = j
	goto I
aG:
	cz = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cz
	goto aH
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		d = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto c
aw:
	cD = m.Env.PyObject_SetAttr(m, c, bd, d)
	a = m.M
	bf = cD
	goto ax
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		q = bi
		goto z
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	q = bk
	goto z
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ce, b, c, cf, cg, au, ch, ci, cj, ck, ab, j, cl, av, ac int32
	var aw, ad, ax, cm, x, y, z, k, ay, cn, co, cp, A, az, aA, aB int32
	var aC, aD, aE, ae, aF, aG, K, aH, aI, aJ, aK, aL, af, p, q, ag int32
	var aM, cq, L, l, h, cr, aN, cs, ct, cu, cv, cw, ah, aO, aP, ai int32
	var cx, aQ, aj, aR, cy, cz, ak, aS, al, aT, aU, cA, am, cB, B, aV int32
	var aW, cC, cD, cE, aX, d, cF, cG, an, ao, aY, aZ, a0, a1, n, r int32
	var a2, a3, cH, cI, cJ, o, a4, N, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, s, O, P, cK, cL, Q, bh, bi, bj, bk, bl, bm int32
	var R, bn, bo, C, D, bp, t, S, bq, br, bs, bt, bu, e, ap, cM int32
	var bv, bw, aq, bx, E, by, ar, bz, F, G, bA, as, bB, bC, bD, bE int32
	var T, bF, bG, bH, bI, bJ, bK, u, U, V, cN, cO, W, bL, bM, bN int32
	var bO, bP, bQ, at, f, i, bR, X, bS, bT, bU, bV, bW, bX, v, w int32
	var Y, bY, bZ, Z, b0, b1, aa, b2, b3, cP, b4, H, I, J, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cQ, cR, cd int32
	var cS int64
	_, _ = cL, cO
	g = 0
	ce = m.G0
	b = ce - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cf {
	case 0:
		goto T
	case 1:
		goto U
	default:
		cd = g
	}
V:
	m.G0 = b + 48
	return cd
C:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cd = cR
	goto V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	goto C
D:
	if I == 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	if H == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	if J == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		goto b
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cc + 1
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if cP == 0 {
		goto b
	}
	b4 = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, b4+94439, w, b4+2662)
	a = m.M
	goto b
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cq = m.G20
	L = 164
	if aM == ag {
		f = l1
		i = L
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	if l == h {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if aN&67108864 == 0 {
		goto W
	}
	cs = Fn7982(m, l, h)
	a = m.M
	ak = cs
E:
	if ak == 0 {
		f = l1
		i = L
		goto c
	}
l:
	aS = m.G1
	Fn7830(m, aS+94041, 164, aS+2662)
	a = m.M
	Fn7977(m, l1, b+40, b+36, b+32)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	aU = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[96])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
	a = m.M
	if B == 0 {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		d = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
	d = B
F:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G32
	if cF == cG {
		goto Z
	}
	n = 0
	r = d
	a2 = -2147483648
	a3 = b + 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[97])))
	if o == 0 {
		bc = n
		bd = r
		goto ab
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
ac:
	N = m.Env.PyObject_Vectorcall(m, r, a3, a2, o)
	a = m.M
	if n == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if N != 0 {
		goto ad
	}
	bb = 0
	bc = bb
	bd = bb
ab:
	C = bc
	D = bd
	bp = 166
ae:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if C == S {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+92))
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap
	if e == ap {
		goto af
	}
	cM = m.G5
	if e != cM {
		goto ag
	}
af:
	if e == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bz = 0
	F = bz
	G = bz
	bA = ap
ah:
	Fn7977(m, t, b+28, b+24, b+20)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	if T == bD {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto J
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cN == u {
		goto J
	}
	cO = m.Env.PyException_SetTraceback(m, V, u)
	a = m.M
J:
	W = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = V
	if W == 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	f = t
	i = bp
c:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = af
	if X == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		v = f
		w = i
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		v = f
		w = i
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		v = f
		w = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = f
	w = i
	goto a
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if l2 != 0 {
		H = aJ
		I = aK
		J = aL
		goto D
	}
	af = aJ
	p = aK
	q = aL
	goto k
T:
	cg = m.G5
	if l2 == cg {
		goto ai
	}
	au = 162
	if l2 == 0 {
		v = l1
		w = au
		goto a
	}
	ch = m.G1
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+67988)
	a = m.M
	v = l1
	w = au
	goto a
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = ck
aj:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j == 0 {
		goto ak
	}
	cl = m.G5
	if j != cl {
		goto al
	}
ak:
	av = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if av != 0 {
		ab = av
		goto aj
	}
	ac = 0
	x = ac
	y = ac
	z = ac
am:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
an:
	cS = *(*int64)(unsafe.Add(a, uint32(c)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(cS, int64(32))
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	A = m.Env.PyObject_VectorcallMethod(m, cp, b, int32(-2147483644), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto K
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if A == aB {
		af = x
		p = y
		q = z
		goto k
	}
	aC = Fn7989(m, l0, A, b+44)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto L
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aC == 1 {
		goto ao
	}
	if aC != 0 {
		af = x
		p = y
		q = z
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto M
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	if aG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	H = x
	I = y
	J = z
	goto D
al:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	x = j
	y = ad
	z = cm
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto C
W:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	if -1 < cu {
		goto d
	}
	if -1 < aN {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if cv&1073741824 == 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cw&64 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if ah == 0 {
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aO < 1 {
		f = l1
		i = L
		goto c
	}
	aP = aO
	ai = ah + 16
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cx == h {
		goto l
	}
	aQ = aP + -1
	if aQ == 0 {
		f = l1
		i = L
		goto c
	}
	aP = aQ
	ai = ai + 4
	goto as
d:
	cz = m.Env.PyErr_GivenExceptionMatches(m, l, h)
	a = m.M
	ak = cz
	goto E
ar:
	aj = l
at:
	if aj == 0 {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if aR != h {
		aj = aR
		goto at
	}
	goto l
au:
	cy = m.G23
	ak = base.B2i32(h == cy)
	goto E
N:
	C = bn
	D = 0
	bp = bo
	goto ae
O:
	bn = 0
	bo = 166
	goto N
Y:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto av
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aW, cD)
	a = m.M
	if cE == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aX = Fn7833(m, am)
	a = m.M
	if aX == 0 {
		goto O
	}
	d = aX
	goto F
Z:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto P
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	n = ao
	r = an
	a2 = 1
	a3 = b
	goto aa
ad:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	bg = m.Env.PyThreadState_Get(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cK == s {
		goto R
	}
	cL = m.Env.PyException_SetTraceback(m, P, s)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = P
	if Q == 0 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bn = R
	bo = 167
	goto N
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
ay:
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if E != 0 {
		goto az
	}
	ar = 0
S:
	F = ar
	G = aq
	bA = e
	goto ah
az:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		ar = E
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	ar = E
	goto S
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bQ, b, bR, ae, af, av, ag, bS, bT, q, Q, bU, bV, bW, R int32
	var aw, i, ah, ax, bX, k, bY, ay, bZ, az, b0, S, b1, b2, b3, aA int32
	var aB, b4, e, b5, aC, b6, aD, b7, b8, c, b9, aE, ca, aF, cb, cc int32
	var r, F, ai, aG, aH, d, cd, aI, ce, aJ, cf, y, aK, cg, ch, ci int32
	var cj, ck, cl, aL, cm, aM, cn, co, z, aN, aO, T, aj, cp, cq, cr int32
	var aP, aQ, cs, ct, s, aR, aS, aT, aU, ak, cu, aV, aW, cv, aX, cw int32
	var aY, cx, cy, n, aZ, U, a0, cz, a1, a2, o, cA, cB, a3, a4, a5 int32
	var a6, al, am, a7, a8, t, a9, cC, G, cD, cE, cF, cG, cH, A, ba int32
	var bb, bc, bd, cI, H, be, bf, bg, bh, bi, bj, an, cJ, bk, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, V, j, ao, cV, bl, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, W, l, bm, c7, c8, p, ap int32
	var c9, da, db, bn, dc, dd, de, bo, aq, ar, as, at, bp, X, bq, br int32
	var bs, bt, bu, bv, u, B, C, D, E, bw, bx, Y, Z, aa, ab, by int32
	var bz, I, J, K, L, N, O, bA, bB, bC, bD, f, g, h, bE, v int32
	var w, x, bF, bG, bH, bI, bJ, bK, bL, bM, ac, bN, bO, bP, P int32
	var df, ad int64
	_, _, _, _, _ = bW, b3, cf, ck, cA
	au = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bR = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == au {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 106951
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, S+106331, b+16)
	a = m.M
b:
	bP = m.G1
	Fn8845(m, bP+37142, 359, bP+1770)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
n:
	if e != 0 {
		goto J
	}
	bC = 361
K:
	bD = 0
	f = bD
	g = bC
	h = bD
a:
	bE = m.G1
	Fn8845(m, bE+37142, g, bE+1770)
	a = m.M
	v = f
	w = 0
	x = h
e:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if e == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if v == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		P = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		P = w
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		P = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = w
	goto c
L:
	b4 = m.Env.PyObject_GetAttr(m, k, ay)
	a = m.M
	e = b4
	goto n
M:
	if q == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		k = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = bX
N:
	bY = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[100])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if az == 0 {
		goto L
	}
	b0 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, ay)
	a = m.M
	e = b0
	goto n
l:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	i = R
	goto i
m:
	ag = 0
	bS = m.G1
	bT = Fn9006(m, l3, l1+l2<<2, b+80, ag, b+76, l2, ae, bS+37152, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT < ag {
		goto M
	}
	if l2 != 0 {
		i = q
		goto i
	}
	if q != 0 {
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 37152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 106951
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, Q+106331, b+48)
	a = m.M
	goto b
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto m
J:
	b5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[101])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aD == 0 {
		goto Q
	}
	b7 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	c = b7
R:
	if c != 0 {
		goto S
	}
	bC = 362
	goto K
Q:
	b8 = m.Env.PyObject_GetAttr(m, k, aC)
	a = m.M
	c = b8
	goto R
S:
	b9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aF == 0 {
		goto T
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	r = cb
U:
	if r != 0 {
		goto V
	}
	f = c
	g = 363
	h = 0
	goto a
T:
	cc = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	r = cc
	goto U
V:
	F = m.Env.PyObject_Repr(m, r)
	a = m.M
	if F != 0 {
		goto W
	}
	ai = 0
	u = r
	B = ai
	C = 363
	D = ai
	E = ai
d:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if E == 0 {
		I = B
		J = C
		K = D
		goto j
	}
	Y = B
	Z = C
	aa = D
	ab = E
X:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		I = Y
		J = Z
		K = aa
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		I = Y
		J = Z
		K = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = Y
	J = Z
	K = aa
j:
	if I == 0 {
		f = c
		g = J
		h = K
		goto a
	}
	L = I
	N = J
	O = K
q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		f = c
		g = N
		h = O
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		f = c
		g = N
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = N
	h = O
	goto a
W:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		goto Y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = F
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104])))
	cf = m.Env.PyObject_GetOptionalAttr(m, ce, aJ, b+80)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto Z
	}
	aK = 364
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		f = c
		g = aK
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	ch = m.G1
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+77365, b)
	a = m.M
	f = c
	g = aK
	h = d
	goto a
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G33
	if an != cJ {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		j = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
	j = e
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G33
	if ao != cV {
		goto ac
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		l = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
	l = c
u:
	bm = 366
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[108])))
	p = m.Env.PyUnicode_Join(m, c8, d)
	a = m.M
	if p == 0 {
		u = l
		B = j
		C = bm
		D = d
		E = ak
		goto d
	}
	ap = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	de = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = Fn9060(m, b+80, 6, dc+dd+de+3, bo<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bo)>>(uint(as)%32))&at|(bn<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bn)>>(uint(as)%32))&at)|(bp<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bp)>>(uint(as)%32))&at))
	a = m.M
	if X != 0 {
		goto ad
	}
	u = l
	B = j
	C = bm
	D = d
	E = p
	goto d
k:
	be = 365
	bf = m.G1
	Fn8845(m, bf+35011, be, bf+1770)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	u = n
	B = 0
	C = be
	D = d
	E = ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a9 + 1
ae:
	cC = m.G2
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	A = Fn9079(m, cD, cC+5044, cE, t, cF, cG, cH)
	a = m.M
	if A == 0 {
		H = t
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	cI = m.Env.PyList_Extend(m, d, A)
	a = m.M
	if cI != -1 {
		goto aa
	}
	L = A
	N = 365
	O = d
	goto q
Y:
	al = 363
	am = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		f = c
		g = al
		h = am
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		f = c
		g = al
		h = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = c
	g = al
	h = am
	goto a
Z:
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[105])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto af
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	z = cn
ag:
	if z != 0 {
		goto ah
	}
	Y = 0
	Z = 364
	aa = d
	ab = y
	goto X
af:
	co = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	z = co
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aN = b + 84
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	aj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[107])))
	if aj != cp {
		goto ai
	}
	aP = 24
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(T+aP)))
	if aQ == 0 {
		goto z
	}
	cs = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aN, -2147483646, 0)
	a = m.M
	s = cs
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if s != 0 {
		goto al
	}
	f = c
	g = 364
	h = d
	goto a
z:
	ct = m.Env.PyObject_VectorcallDict(m, T, aN, int32(-2147483646), int32(0))
	a = m.M
	s = ct
	goto ak
ai:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if cq&8 == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aP = cr
	goto aj
al:
	ak = 0
	cu = m.Env.PyList_Extend(m, d, s)
	a = m.M
	if cu == -1 {
		u = s
		B = 0
		C = 364
		D = d
		E = ak
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[117])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aY == 0 {
		goto am
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, i, aX)
	a = m.M
	n = cx
an:
	if n != 0 {
		goto ao
	}
	f = c
	g = 365
	h = d
	goto a
am:
	cy = m.Env.PyObject_GetAttr(m, i, aX)
	a = m.M
	n = cy
	goto an
ao:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[119])))
	if a0 < 1 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cz == 36 {
		a1 = m.G1
		a2 = a0 + -1
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[119]))) = a2
		o = *(*int32)(unsafe.Add(a, uint32(a1+982756+a2<<2)+2616))
		*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(o))) = ad
		cA = m.Env.PyObject_Init(m, o, U)
		a = m.M
		m.Env.PyObject_GC_Track(m, o)
		a = m.M
		t = o
		goto w
	}
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(U)+152))
	a3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if a3 != 0 {
		t = a3
		goto w
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		H = a4
		goto k
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	H = a6
	goto k
ab:
	cK = m.G27
	if an != cK {
		goto aq
	}
	cL = m.G27
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = cN
D:
	if V != 0 {
		j = V
		goto t
	}
	f = c
	g = 366
	h = d
	goto a
aq:
	cO = m.G25
	if an == cO {
		cP = m.G25
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = cR
		goto D
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[120])))
	cU = m.Env.PyObject_Format(m, e, cT)
	a = m.M
	V = cU
	goto D
ac:
	cW = m.G27
	if ao != cW {
		goto ar
	}
	cX = m.G27
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = cZ
E:
	if W != 0 {
		l = W
		goto u
	}
	L = j
	N = 366
	O = d
	goto q
ar:
	c0 = m.G25
	if ao == c0 {
		c1 = m.G25
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		W = c3
		goto E
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[120])))
	c6 = m.Env.PyObject_Format(m, c, c5)
	a = m.M
	W = c6
	goto E
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bu <= 1073741823) {
		v = c
		w = X
		x = d
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		v = c
		w = X
		x = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = c
	w = X
	x = d
	goto e
}
func Fn9129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bO, b, e, am, an, bP, bQ, bR, bS, ao, ap, bT, R, bU, t int32
	var aq, ar, bV, bW, bX, as, S, g, bY, bZ, C, D, at, au, av, aw int32
	var u, ax, r, ay, az, c, aA, aB, aC, aD, aE, T, aF, aG, aH, U int32
	var aI, aJ, b0, b1, b2, aK, h, aL, b3, b4, b5, aM, V, b6, b7, v int32
	var aN, aO, aP, aQ, aR, aS, E, aT, aU, j, w, b8, W, k, b9, aV int32
	var X, aW, Y, aX, ca, l, n, o, x, aY, cb, cc, cd, aZ, a0, a1 int32
	var a2, ce, cf, cg, ch, p, a3, a4, a5, a6, a7, a8, a9, s, ci, cj int32
	var ck, cl, cm, ba, y, Z, bb, cn, co, cp, cq, cr, cs, ct, aa, F int32
	var cu, cv, cw, cx, bc, cy, cz, cA, ab, ac, cB, f, cC, bd, cD, cE int32
	var cF, cG, cH, ad, ae, be, bf, bg, bh, bi, bj, z, af, cI, bk, bl int32
	var bm, ag, bn, bo, cJ, cK, cL, cM, ah, cN, cO, cP, cQ, cR, G, bp int32
	var bq, cS, cT, cU, br, cV, bs, ai, aj, ak, H, q, I, J, K, bt int32
	var bu, L, bv, bw, N, bx, by, O, bz, bA, P, bB, bC, Q, bD, bE int32
	var bF, bG, bH, cW, al, cX, cY, i, bI, bJ, A, B, bK, bL, bM, bN int32
	_, _, _, _, _, _, _ = bR, b2, b5, cd, cp, cF, cU
	d = 0
	bO = m.G0
	b = bO - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am != 0 {
		goto D
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 50793
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, an+67398, b)
	a = m.M
	aF = 0
	aG = 922
E:
	aH = 0
	H = aH
	q = aF
	I = aG
	J = aH
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if K == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if L == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if P == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bH = m.G1
	Fn8845(m, bH+57317, I, bH+1770)
	a = m.M
	bJ = 0
	A = H
	B = J
F:
	if A == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	m.G0 = b + 160
	return bJ
b:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bI + 1
G:
	bJ = i
	A = j
	B = i
	goto F
H:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8804(m, cW)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8804(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	cY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8804(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	Fn8836(m, w, n, l, o)
	a = m.M
	i = G
	goto b
a:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	W = b8
I:
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
		goto J
	}
	b9 = m.G5
	if k != b9 {
		goto K
	}
J:
	aV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aV != 0 {
		W = aV
		goto I
	}
	X = 0
	l = X
	n = X
	o = X
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if x != 0 {
		goto M
	}
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 71731
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, aY+67398, b+64)
	a = m.M
N:
	s = 0
	Fn8804(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	ci = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8804(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8804(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	ck = m.G21
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn8835(m, w, cl)
	a = m.M
	if cm != 0 {
		goto O
	}
	ai = s
	aj = 928
	ak = 0
p:
	Fn8836(m, w, n, l, o)
	a = m.M
	H = j
	q = ai
	I = aj
	J = ak
	goto c
P:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aI != 0 {
		goto Q
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 50793
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aJ+67398, b+80)
	a = m.M
R:
	H = c
	q = U
	I = 924
	J = 0
	goto c
D:
	bS = m.G5
	if am == bS {
		j = d
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122])))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bT, R, bU)
	a = m.M
	if t == ao {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	g = t
U:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G32
	if bY == bZ {
		goto V
	}
	u = g
	ax = b + 116
	r = 0
	ay = -2147483648
W:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	c = Fn8833(m, u, ax, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if r == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if c != 0 {
		goto P
	}
	T = aC
r:
	aF = T
	aG = 923
	goto E
S:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto s
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, ar, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	T = as
	goto r
s:
	S = Fn8843(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	if S != 0 {
		g = S
		goto U
	}
	T = 0
	goto r
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
V:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	u = D
	ax = b + 112
	r = C
	ay = 1
	goto W
aa:
	if aK == 0 {
		j = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h != 0 {
		goto ab
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL + 71731
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aL+67398, b+96)
	a = m.M
	aP = U
ac:
	H = c
	q = aP
	I = 925
	J = 0
	goto c
Q:
	aK = Fn9119(m, aI, c)
	a = m.M
	if 0 <= aK {
		goto aa
	}
	goto R
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
ae:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if E == 0 {
		j = c
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		j = c
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		j = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = c
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
af:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	v = m.Env.PyObject_VectorcallMethod(m, b7, b+112, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if v != 0 {
		goto ad
	}
	aP = V
	goto ac
K:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ah:
	ca = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	n = Y
	o = ca
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto w
	}
	ce = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, l1)
	a = m.M
	p = ce
x:
	if p == 0 {
		goto N
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	if n == a3 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if o == 0 {
		i = p
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		i = p
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
w:
	if a0 == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if cf != 0 {
		cg = Fn9037(m, x, l1)
		a = m.M
		p = cg
		goto x
	}
ai:
	ch = Fn9038(m, x, l1)
	a = m.M
	p = ch
	goto x
O:
	ba = m.G1
	Fn8845(m, ba+57317, 928, ba+1770)
	a = m.M
	Fn9057(m, w, b+156, b+148, b+152)
	a = m.M
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8834(m, y, b+144, b+140, b+136)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Z != 0 {
		goto aj
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 293
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, bb+67398, b+48)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8804(m, cx)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	cy = m.G21
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn8835(m, y, cz)
	a = m.M
	if cA != 0 {
		goto ak
	}
	ag = 931
z:
	bn = 0
	bo = ag
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8836(m, y, cJ, cK, cL)
	a = m.M
	ai = bn
	aj = bo
	ak = bc
	goto p
A:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bp != 0 {
		goto am
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 71731
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bq+67398, b+32)
	a = m.M
	bs = s
an:
	ai = bs
	aj = 934
	ak = G
	goto p
aj:
	cq = m.G5
	if Z == cq {
		cr = m.G1
		cs = m.G16
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		m.Env.PyErr_SetString(m, ct, cr+70985)
		a = m.M
		goto y
	}
	aa = Fn9130(m, Z, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	if aa == 0 {
		goto y
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	cu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8804(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8804(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8804(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	G = aa
	goto A
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8804(m, cM)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	cN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8804(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8804(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	cP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8836(m, y, cP, cQ, cR)
	a = m.M
	G = bk
	goto A
ak:
	ab = m.G1
	Fn8845(m, ab+57317, 931, ab+1770)
	a = m.M
	Fn9057(m, y, b+132, b+128, b+124)
	a = m.M
	ac = 933
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	f = Fn8830(m, cB)
	a = m.M
	if f == 0 {
		ag = ac
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cC == 0 {
		bd = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 293
		cD = m.G17
		cE = *(*int32)(unsafe.Add(a, uint32(cD)))
		cF = m.Env.PyErr_Format(m, cE, bd+67398, b+16)
		a = m.M
		bn = f
		bo = ac
		goto al
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cH = m.G32
	if cG == cH {
		goto ap
	}
	bi = -2147483646
	bj = b + 116
	z = f
	af = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	bk = Fn8833(m, z, bj, bi)
	a = m.M
	Fn8804(m, af)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if bk != 0 {
		goto ao
	}
	ag = ac
	goto z
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
as:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bi = 3
	bj = b + 112
	z = ad
	af = ae
	goto aq
am:
	br = 0
	cV = m.Env.PyObject_SetItem(m, bp, l1, G)
	a = m.M
	if br <= cV {
		goto H
	}
	bs = br
	goto an
}
func Fn9801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79856
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+106331, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn9685(m, bN+79846, 125, bN+3039)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+106331, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[129])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 126
a:
	bw = m.G1
	Fn9685(m, bw+79846, d, bw+3039)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn9787(m, l3, ad, b+64, b+96, l2, z, bW+79856)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn9787(m, l3, ad, b+64, b+96, l2, z, bR+79856)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 126
	goto a
B:
	aw = Fn9697(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 126
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 126
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 126
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 126
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 127
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 128
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 128
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 128
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 129
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 129
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 129
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 126
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+106331, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn9685(m, bN+79817, 133, bN+3039)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+106331, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[137])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 134
a:
	bw = m.G1
	Fn9685(m, bw+79817, d, bw+3039)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn9787(m, l3, ad, b+64, b+96, l2, z, bW+79827)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn9787(m, l3, ad, b+64, b+96, l2, z, bR+79827)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 134
	goto a
B:
	aw = Fn9697(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 134
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 134
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 134
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 134
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 135
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 136
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 136
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 136
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 137
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 137
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 137
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 134
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, bx, b, by, C, D, K, bz, bA, q, w, bB, bC, bD, x, L int32
	var d, bE, N, bF, O, bG, y, bH, bI, bJ, P, Q, bK, e, R, bL int32
	var S, bM, T, bN, bO, u, bP, bQ, c, U, V, W, X, Y, Z, bR int32
	var aa, bS, ab, bT, bU, k, bV, ac, bW, ad, bX, bY, ae, af, ag, bZ int32
	var ah, b0, ai, b1, b2, l, b3, aj, b4, ak, b5, b6, al, am, an, b7 int32
	var ao, b8, ap, b9, ca, g, cb, cc, cd, ce, aq, ar, E, as, at, au int32
	var av, aw, ax, ay, az, cf, z, cg, aA, ch, ci, h, aB, aC, aD, cj int32
	var ck, r, aE, F, aF, aG, aH, cl, aI, cm, aJ, cn, co, aK, aL, aM int32
	var cp, aN, cq, aO, cr, cs, ct, cu, aP, aQ, cv, aR, cw, aS, cx, cy int32
	var cz, cA, aT, cB, aU, cC, cD, cE, cF, aV, cG, aW, cH, aX, cI, cJ int32
	var i, aY, aZ, a0, cK, cL, s, a1, G, a2, a3, a4, cM, a5, cN, a6 int32
	var cO, cP, a7, a8, a9, cQ, ba, cR, bb, cS, cT, j, bc, bd, be, cU int32
	var cV, t, bf, H, bg, bh, bi, cW, bj, cX, bk, cY, cZ, bl, bm, bn int32
	var bo, bp, n, o, bq, br, f, bs, c0, I, A, bt, p, B, bu, bv int32
	var bw, v int32
	var c1 int64
	_, _ = bD, bJ
	J = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	by = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	if l3 == J {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, y+106331, b)
	a = m.M
b:
	bw = m.G1
	Fn9685(m, bw+762, 173, bw+3039)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if e == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
C:
	bL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if T == 0 {
		goto D
	}
	bN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	u = bN
E:
	if u == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ab == 0 {
		goto G
	}
	bT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	k = bT
H:
	if k != 0 {
		goto I
	}
	f = 180
a:
	bs = m.G1
	Fn9685(m, bs+762, f, bs+3039)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c0
	A = 0
J:
	if 1073741823 < I {
		p = A
		goto e
	}
	bt = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		v = p
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
K:
	bK = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	e = bK
	goto n
L:
	if q == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[139])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if O == 0 {
		goto K
	}
	bG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = bG
	goto n
l:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = x
	goto g
m:
	bz = m.G1
	bA = Fn9787(m, l3, l1+l2<<2, b+56, b+52, l2, C, bz+772)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto L
	}
	if l2 != 0 {
		d = q
		goto g
	}
	if q != 0 {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, w+106331, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
c:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		f = o
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cf = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	if ax == 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto P
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	h = ch
Q:
	aB = 183
	if h == 0 {
		f = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	r = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto h
	}
	F = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		aG = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
S:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if r == 0 {
		f = aB
		goto a
	}
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[132])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto T
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, r)
	a = m.M
	aK = cn
U:
	if 0 <= aK {
		goto V
	}
	n = r
	o = 183
	goto c
u:
	p = 0
	goto e
o:
	aw = m.G1
	Fn9685(m, aw+762, 179, aw+3039)
	a = m.M
	goto u
D:
	bO = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	u = bO
	goto E
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
W:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = m.G1
	Fn9685(m, av+762, 179, av+3039)
	a = m.M
	goto u
G:
	bU = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	k = bU
	goto H
I:
	bV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ad == 0 {
		goto X
	}
	bX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, k)
	a = m.M
	ae = bX
Y:
	if 0 <= ae {
		goto Z
	}
	n = k
	o = 180
	goto c
X:
	bY = m.Env.PyObject_SetAttr(m, c, ac, k)
	a = m.M
	ae = bY
	goto Y
Z:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[136])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ai == 0 {
		goto aa
	}
	b1 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	l = b1
ab:
	if l != 0 {
		goto ac
	}
	f = 181
	goto a
aa:
	b2 = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	l = b2
	goto ab
ac:
	b3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[136])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ak == 0 {
		goto ad
	}
	b5 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, l)
	a = m.M
	al = b5
ae:
	if 0 <= al {
		goto af
	}
	n = l
	o = 181
	goto c
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aj, l)
	a = m.M
	al = b6
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	b7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ap == 0 {
		goto ag
	}
	b9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	g = b9
ah:
	if g != 0 {
		goto ai
	}
	f = 182
	goto a
ag:
	ca = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	g = ca
	goto ah
ai:
	cb = m.G26
	if g == cb {
		goto x
	}
	cc = m.G14
	if g == cc {
		goto x
	}
	cd = m.G5
	if g != cd {
		goto aj
	}
x:
	ce = m.G26
	ax = base.B2i32(g == ce)
	goto s
aj:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ax = aq
		goto s
	}
	n = g
	o = 182
	goto c
f:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo <= 1073741823 {
		goto ak
	}
	p = c
	goto e
O:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aU == 0 {
		goto al
	}
	cC = m.G5
	cD = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, z, cC)
	a = m.M
	aV = cD
am:
	if 0 <= aV {
		goto an
	}
	f = 186
	goto a
P:
	ci = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	h = ci
	goto Q
T:
	co = m.Env.PyObject_SetAttr(m, c, aI, r)
	a = m.M
	aK = co
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[133])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aO == 0 {
		goto ao
	}
	cr = m.G5
	cs = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, cr)
	a = m.M
	aP = cs
ap:
	aQ = 184
	if aP < 0 {
		f = aQ
		goto a
	}
	cv = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[134])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aS == 0 {
		goto aq
	}
	cx = m.G5
	cy = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, cx)
	a = m.M
	aT = cy
ar:
	if 0 <= aT {
		goto f
	}
	f = aQ
	goto a
ao:
	ct = m.G5
	cu = m.Env.PyObject_SetAttr(m, c, aN, ct)
	a = m.M
	aP = cu
	goto ap
aq:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aR, cz)
	a = m.M
	aT = cA
	goto ar
al:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, z, cE)
	a = m.M
	aV = cF
	goto am
an:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[133])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto as
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = cI
at:
	aY = 187
	if i == 0 {
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	s = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto j
	}
	G = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		a3 = G
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
av:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if s == 0 {
		f = aY
		goto a
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[133])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto aw
	}
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, s)
	a = m.M
	a7 = cO
ax:
	if 0 <= a7 {
		goto ay
	}
	n = s
	o = 187
	goto c
as:
	cJ = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = cJ
	goto at
aw:
	cP = m.Env.PyObject_SetAttr(m, c, a5, s)
	a = m.M
	a7 = cP
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto az
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	j = cS
aA:
	bc = 188
	if j == 0 {
		f = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	t = m.Env.PyObject_VectorcallMethod(m, cV, b+56, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto k
	}
	H = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		bh = H
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg
aC:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if t == 0 {
		f = bc
		goto a
	}
	cW = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if bk == 0 {
		goto aD
	}
	cY = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, t)
	a = m.M
	bl = cY
aE:
	if 0 <= bl {
		goto aF
	}
	n = t
	o = 188
	goto c
az:
	cT = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	j = cT
	goto aA
aD:
	cZ = m.Env.PyObject_SetAttr(m, c, bj, t)
	a = m.M
	bl = cZ
	goto aE
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
ak:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	I = bp
	A = c
	goto J
}
func Fn10209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aD, co, H, aE, X, aF, Y, aG, Z, cp, cq, aa, aH, ab int32
	var aI, I, cr, cs, ct, ac, cu, cv, aJ, ad, ae, aK, cw, aL, aM, af int32
	var s, t, cx, cy, cz, cA, aN, j, k, cB, ag, q, cC, aO, ah, aP int32
	var ai, aQ, cD, r, e, f, aR, aS, cE, cF, o, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, cG, cH, aj, a1, cI, cJ, p, a2, w, a3, x, a4, i int32
	var c, a5, cK, ak, cL, y, a6, a7, cM, cN, cO, a8, cP, a9, cQ, ba int32
	var cR, cS, g, bb, cT, cU, l, bc, al, bd, be, bf, bg, am, cV, bh int32
	var bi, z, cW, J, bj, bk, bl, bm, cX, cY, cZ, c0, c1, bn, d, c2 int32
	var c3, c4, c5, bo, c6, bp, an, bq, ao, ap, br, bs, aq, bt, c7, A int32
	var bu, ar, as, bv, c8, bw, at, u, c9, da, db, K, au, bx, av, by int32
	var dc, bz, aw, bA, dd, bB, B, ax, de, L, bC, bD, df, dg, N, bE int32
	var bF, bG, bH, bI, bJ, ay, O, bK, bL, bM, dh, az, bN, di, dj, C int32
	var bO, P, bP, bQ, bR, bS, bT, bU, aA, D, E, aB, bV, Q, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, v, R, b7, b8, b9, aC, n int32
	var ca, cb, cc, cd, h, S, ce, cf, T, cg, ch, F, U, dk, dl, dm int32
	var V, ci, cj, W, ck, cl, cm, G int32
	var dn int64
	_, _, _, _ = ct, c1, dg, dm
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	dn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	if l3 == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto G
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto H
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 77776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 29040
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+106331, b+16)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	cm = m.G1
	Fn10013(m, cm+77751, 764, cm+1036)
	a = m.M
	G = 0
i:
	m.G0 = b + 96
	return G
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 77776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29040
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, U+106331, b+48)
	a = m.M
	goto g
X:
	F = s + 2
	goto c
Y:
	F = s + 3
	goto c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ag = cB
Z:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto aa
	}
	cC = m.G5
	if q != cC {
		goto ab
	}
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aO != 0 {
		ag = aO
		goto Z
	}
	ah = 0
	r = ah
	e = ah
	f = ah
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ad:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	o = m.Env.PyObject_VectorcallMethod(m, cF, b+72, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if o == 0 {
		goto ae
	}
	if f == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	cG = m.G5
	if o != cG {
		goto af
	}
	cH = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[145])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		n = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[145])))
	n = cJ
b:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		h = n
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		h = n
		goto a
	}
	cc = o
	cd = n
ag:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	h = cd
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = h
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		G = h
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		G = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = h
	goto i
J:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		af = l2
		goto ah
	}
	ad = l2
	ae = b + 88 + l2<<2
	aK = aJ
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cw == 0 {
		F = ad
		goto c
	}
	aL = ad + 1
	aM = aK + -1
	if aM != 0 {
		ad = aL
		ae = ae + 4
		aK = aM
		goto ai
	}
	af = aL
ah:
	if uint32(l2+1) < 3 {
		goto j
	}
	s = af
	t = b + 88 + af<<2
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if cx == 0 {
		F = s
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cy != 0 {
		goto ak
	}
	F = s + 1
	goto c
U:
	ac = 0
	cu = m.G1
	cv = Fn10114(m, l3, aE, b+72, ac, b+88, l2, H, cu+77776, ac)
	a = m.M
	if cv < ac {
		goto g
	}
	goto J
G:
	if l2 != 2 {
		goto W
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto j
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = 0
	cp = m.G1
	cq = Fn10114(m, l3, aE, b+72, Z, b+88, l2, H, cp+77776, Z)
	a = m.M
	if cq < Z {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
V:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto H
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cz == 0 {
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cA == 0 {
		goto Y
	}
	aN = s + 4
	if aN != 2 {
		s = aN
		t = t + 16
		goto aj
	}
	goto j
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ + 1
aq:
	cD = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cD
	f = ai
	goto ac
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b9 = m.G1
	Fn10013(m, b9+77751, R, b9+1036)
	a = m.M
	aC = 0
	if o == aC {
		h = aC
		goto a
	}
	n = aC
	goto b
L:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = r
	if Q == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if aA != 0 {
		v = aA
		R = aB
		goto k
	}
	b6 = m.G1
	Fn10013(m, b6+77751, aB, b6+1036)
	a = m.M
	h = 0
	goto a
v:
	if c == d {
		L = 1
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto x
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c4&64 == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c5)+84))
	if -1 < bo {
		goto M
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c6&64 == 0 {
		goto M
	}
	bp = 1
	if c == d {
		A = bp
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 1 <= bq {
		goto as
	}
	bu = 0
at:
	L = bu
w:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if df == i {
		goto O
	}
	dg = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
O:
	N = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if L != 0 {
		goto au
	}
	ay = 0
	aA = ay
	D = ay
	E = ay
	aB = 768
	goto L
P:
	aA = i
	D = p
	E = c
	aB = 769
	goto L
af:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[146])))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto av
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cR
aw:
	if g == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	l = m.Env.PyObject_VectorcallMethod(m, cU, b+72, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto B
	}
	al = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		be = al
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto B
	}
	be = bd
ay:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if l == 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if am == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cV == 0 {
		goto R
	}
	bh = 775
	bi = m.G5
	z = m.Env.PySlice_New(m, bi, o, bi)
	a = m.M
	if z == 0 {
		v = l
		R = bh
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	J = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, z)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto S
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if J == 0 {
		v = l
		R = bh
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		n = J
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		n = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = J
	goto b
ae:
	p = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	if p != 0 {
		goto az
	}
	a2 = 0
	i = a2
	c = a2
C:
	a5 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[148])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ak, cL)
	a = m.M
	if y == 0 {
		goto aA
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		d = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
	d = y
	goto v
az:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aB:
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x == 0 {
		i = 0
		c = w
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		i = x
		c = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	i = x
	c = w
	goto C
aA:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a7, cN)
	a = m.M
	if cO == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn10016(m, ak)
	a = m.M
	if a8 != 0 {
		d = a8
		goto v
	}
	goto P
av:
	cS = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cS
	goto aw
Q:
	bn = m.G1
	Fn10013(m, bn+77751, 775, bn+1036)
	a = m.M
	n = 0
	goto b
R:
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = m.G1
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+71358, b)
	a = m.M
	v = l
	R = 775
	goto k
x:
	de = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	L = de
	goto w
M:
	if bo&67108864 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ar {
		goto aD
	}
	ax = 0
T:
	L = ax
	goto w
d:
	bu = A
	goto at
ar:
	aq = c
aE:
	if aq == 0 {
		goto aF
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bt != d {
		aq = bt
		goto aE
	}
	A = bp
	goto d
as:
	ao = an + 16
	ap = bq + -1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	bs = base.B2i32(br == d)
	if br == d {
		A = bs
		goto d
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap + -1
		goto aG
	}
	A = bs
	goto d
aF:
	c7 = m.G23
	A = base.B2i32(d == c7)
	goto d
aD:
	as = d + 16
	bv = ar
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c == c8 {
		goto aI
	}
	bw = bv + -1
	if bw != 0 {
		as = as + 4
		bv = bw
		goto aH
	}
	at = 0
aJ:
	u = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+84))
	if -1 < da {
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if db&64 == 0 {
		goto e
	}
	K = 1
	if c == u {
		B = K
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if au == 0 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bx < 1 {
		goto e
	}
	av = au + 16
	by = bx
aL:
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if dc == u {
		B = K
		goto f
	}
	bz = by + -1
	if bz == 0 {
		goto e
	}
	av = av + 4
	by = bz
	goto aL
aI:
	ax = 1
	goto T
f:
	ax = B
	goto T
aM:
	B = 0
	goto f
e:
	bB = at + 1
	if bB != ar {
		at = bB
		goto aJ
	}
	goto aM
aK:
	aw = c
aN:
	if aw == 0 {
		goto aO
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bA != u {
		aw = bA
		goto aN
	}
	B = K
	goto f
aO:
	dd = m.G23
	if u == dd {
		B = K
		goto f
	}
	goto e
au:
	O = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bK
	if O == bK {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[145])))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		C = az
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[145])))
	C = dj
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = r
	if P == 0 {
		goto E
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto F
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		h = C
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		h = C
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU == 0 {
		cc = e
		cd = C
		goto ag
	}
	h = C
	goto a
}
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bO, b, bP, U, V, af, W, bQ, bR, k, x, bS, bT, bU, y int32
	var ag, c, z, ah, bV, X, bW, u, ai, A, bX, bY, bZ, aj, ak, al int32
	var b0, b1, b2, am, g, b3, an, b4, ao, b5, b6, ap, B, C, aq, b7 int32
	var ar, b8, as, b9, ca, d, cb, cc, cd, ce, at, Y, au, av, cf, aw int32
	var cg, ax, ch, ci, cj, ck, ay, az, aA, cl, cm, D, aB, aC, aD, aE int32
	var cn, aF, co, aG, cp, cq, e, cr, cs, ct, cu, aH, aI, cv, aJ, cw int32
	var aK, cx, cy, cz, cA, aL, aM, aN, cB, cC, E, aO, aP, aQ, aR, aS int32
	var aT, aU, F, p, aV, h, Z, cD, aW, aX, aa, aY, v, aZ, ab, a0 int32
	var i, ac, j, cE, a1, cF, a2, cG, cH, f, cI, cJ, cK, cL, a3, a4 int32
	var cM, a5, cN, a6, cO, cP, cQ, cR, a7, a8, a9, cS, cT, G, ba, bb int32
	var bc, bd, be, H, bf, bg, bh, bi, bj, bk, q, I, J, cU, cV, K int32
	var bl, bm, bn, bo, bp, bq, ad, L, br, N, bs, bt, bu, bv, bw, bx int32
	var O, by, bz, bA, P, bB, bC, bD, Q, bE, bF, R, S, l, n, o int32
	var bG, r, s, t, bH, bI, bJ, bK, T, bL, bM, bN, w int32
	var cW int64
	_, _, _ = bU, bZ, cV
	ae = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bP = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == ae {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 65003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 106951
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, A+106331, b)
	a = m.M
b:
	bN = m.G1
	Fn10013(m, bN+64866, 1075, bN+1036)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
h:
	if s == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		w = t
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		w = t
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = t
	goto c
a:
	bG = m.G1
	Fn10013(m, bG+64866, o, bG+1036)
	a = m.M
	r = l
	s = n
	t = 0
	goto h
d:
	l = 0
	n = R
	o = S
	goto a
D:
	R = 0
	S = 1077
	goto d
k:
	b3 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[152])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ao == 0 {
		goto Q
	}
	b5 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = b5
R:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < B {
		goto S
	}
	if 1073741823 < C {
		goto E
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[153])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	d = b9
U:
	if d != 0 {
		goto V
	}
	F = 1079
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	if h == Z {
		goto W
	}
	cD = m.G5
	if h != cD {
		goto X
	}
W:
	if h == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a0 = 0
	i = a0
	ac = Z
	j = a0
Y:
	Fn10115(m, p, b+76, b+72, b+68)
	a = m.M
	cE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[154])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a2 == 0 {
		goto Z
	}
	cG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = cG
aa:
	if f != 0 {
		goto ab
	}
	L = 1084
n:
	br = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ac
	if N == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == bD {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	l = f
	n = d
	o = L
	goto a
ac:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto ad
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, al, b1)
	a = m.M
	if b2 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	am = Fn10016(m, X)
	a = m.M
	if am == 0 {
		goto D
	}
	g = am
	goto k
ae:
	if k == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
u:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ah = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148])))
	X = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[151])))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, X, bW)
	a = m.M
	if u == z {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		g = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	g = u
	goto k
B:
	if l2 != 1 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto u
C:
	W = 0
	bQ = m.G1
	bR = Fn10114(m, l3, l1+l2<<2, b+56, W, b+52, l2, U, bQ+65003, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < W {
		goto ae
	}
	if l2 != 0 {
		c = k
		goto u
	}
	if k != 0 {
		c = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 65003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106951
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, x+106331, b+32)
	a = m.M
	goto b
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	goto C
Q:
	b6 = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = b6
	goto R
F:
	if av == 0 {
		goto e
	}
	cf = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[153])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if ax == 0 {
		goto ah
	}
	ch = m.G5
	ci = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, ch)
	a = m.M
	ay = ci
ai:
	if 0 <= ay {
		goto aj
	}
	F = 1081
	goto l
S:
	Y = 1077
	if 1073741823 < C {
		R = B
		S = Y
		goto d
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		R = B
		S = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = B
	S = Y
	goto d
T:
	ca = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	d = ca
	goto U
V:
	cb = m.G26
	if d == cb {
		goto G
	}
	cc = m.G14
	if d == cc {
		goto G
	}
	cd = m.G5
	if d != cd {
		goto ak
	}
G:
	ce = m.G26
	av = base.B2i32(d == ce)
	goto F
ak:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= at {
		av = at
		goto F
	}
	F = 1080
	goto l
e:
	cn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[154])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aG == 0 {
		goto al
	}
	cp = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	e = cp
am:
	if e != 0 {
		goto an
	}
	l = 0
	n = d
	o = 1084
	goto a
ah:
	cj = m.G5
	ck = m.Env.PyObject_SetAttr(m, c, aw, cj)
	a = m.M
	ay = ck
	goto ai
aj:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ao:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto H
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if D == 0 {
		F = 1082
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
al:
	cq = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	e = cq
	goto am
an:
	cr = m.G26
	if e == cr {
		goto I
	}
	cs = m.G14
	if e == cs {
		goto I
	}
	ct = m.G5
	if e != ct {
		goto ap
	}
I:
	cu = m.G26
	aI = base.B2i32(e == cu)
aq:
	if aI == 0 {
		goto f
	}
	cv = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[154])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aK == 0 {
		goto ar
	}
	cx = m.G5
	cy = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, cx)
	a = m.M
	aL = cy
as:
	if 0 <= aL {
		goto at
	}
	l = e
	n = d
	o = 1086
	goto a
ap:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aq
	}
	l = e
	n = d
	o = 1085
	goto a
f:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		r = e
		s = d
		t = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	r = e
	s = d
	t = aU
	goto h
ar:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aJ, cz)
	a = m.M
	aL = cA
	goto as
at:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	E = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if E == 0 {
		l = e
		n = d
		o = 1087
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
X:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
av:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v != 0 {
		goto aw
	}
	ab = 0
K:
	i = ab
	ac = h
	j = aa
	goto Y
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		ab = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	ab = v
	goto K
Z:
	cH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = cH
	goto aa
ab:
	cI = m.G26
	if f == cI {
		goto L
	}
	cJ = m.G14
	if f == cJ {
		goto L
	}
	cK = m.G5
	if f != cK {
		goto ax
	}
L:
	cL = m.G26
	a4 = base.B2i32(f == cL)
ay:
	if a4 == 0 {
		goto g
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto az
	}
	cO = m.G5
	cP = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cO)
	a = m.M
	a7 = cP
aA:
	if 0 <= a7 {
		goto aB
	}
	L = 1086
	goto n
ax:
	a3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto ay
	}
	L = 1085
	goto n
g:
	be = *(*int32)(unsafe.Add(a, uint32(p)+92))
	H = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	if H == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cU == q {
		goto M
	}
	cV = m.Env.PyException_SetTraceback(m, J, q)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = J
	if K == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	l = f
	n = d
	o = F
	goto a
az:
	cQ = m.G5
	cR = m.Env.PyObject_SetAttr(m, c, a5, cQ)
	a = m.M
	a7 = cR
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aC:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, cT, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if G == 0 {
		L = 1087
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
}
func Fn12102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aL, cw, K, aM, aa, aN, ab, aO, cx, cy, ac, aP, ad, aQ int32
	var L, cz, cA, cB, cC, cD, aR, ae, af, aS, cE, aT, aU, ag, B, C int32
	var cF, cG, cH, cI, aV, aW, d, c, cJ, ah, cK, E, aX, aY, cL, cM int32
	var cN, aZ, r, a0, a1, a2, cO, N, a3, cP, a4, cQ, a5, cR, cS, h int32
	var ai, aj, cT, a6, cU, a7, cV, cW, s, a8, a9, ba, bb, bc, bd, cX int32
	var be, O, P, cY, cZ, c0, bf, g, c1, Q, c2, c3, c4, bg, i, bh int32
	var c5, c6, bi, F, c7, c8, bj, bk, bl, bm, bn, G, bo, bp, bq, br int32
	var bs, c9, da, H, bt, bu, D, bv, bw, bx, db, by, dc, bz, dd, de int32
	var j, ak, al, df, bA, dg, bB, dh, di, t, bC, bD, bE, bF, bG, bH int32
	var dj, R, dk, bI, dl, dm, k, am, S, dn, bJ, do, bK, dp, dq, u int32
	var T, bL, bM, bN, bO, dr, bP, ds, dt, l, an, ao, du, bQ, dv, bR int32
	var dw, dx, v, bS, bT, bU, bV, bW, bX, dy, bY, dz, bZ, dA, dB, n int32
	var ap, U, dC, b0, dD, b1, dE, dF, w, b2, b3, b4, b5, V, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aq, ar, as, at, ci, au int32
	var av, aw, ax, o, p, cj, ay, x, y, z, A, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, ck, aK, cl, e, f, cm, cn, q, W, co int32
	var cp, I, X, dG, dH, dI, Y, cq, cr, Z, cs, ct, cu, J int32
	var dJ int64
	_, _ = cB, dI
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	dJ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto m
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto n
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 29040
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+106331, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cu = m.G1
	Fn11782(m, cu+81845, 708, cu+1278)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29040
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+106331, b+32)
	a = m.M
	goto e
M:
	I = B + 2
	goto d
N:
	I = B + 3
	goto d
h:
	aW = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[158])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[159])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if E == 0 {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		r = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
	r = E
o:
	a0 = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if a0 != -1 {
		goto P
	}
	au = r
	av = 0
	aw = 709
p:
	ax = 0
	aE = ax
	aF = au
	aG = ax
	aH = ax
	aI = av
	aJ = aw
q:
	Fn11741(m, aF)
	a = m.M
	Fn11741(m, aE)
	a = m.M
	Fn11741(m, aG)
	a = m.M
	Fn11741(m, aI)
	a = m.M
	Fn11741(m, aH)
	a = m.M
	ck = m.G1
	Fn11782(m, ck+81845, aJ, ck+1278)
	a = m.M
	aK = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cl == aK {
		q = aK
		goto i
	}
	e = aK
	f = cl
a:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		q = e
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		q = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		J = q
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		J = q
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		J = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = q
	goto g
r:
	aR = (2 - l2) & 3
	if aR == 0 {
		ag = l2
		goto Q
	}
	ae = l2
	af = b + 64 + l2<<2
	aS = aR
R:
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if cE == 0 {
		I = ae
		goto d
	}
	aT = ae + 1
	aU = aS + -1
	if aU != 0 {
		ae = aT
		af = af + 4
		aS = aU
		goto R
	}
	ag = aT
Q:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = ag
	C = b + 64 + ag<<2
S:
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if cF == 0 {
		I = B
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cG != 0 {
		goto T
	}
	I = B + 1
	goto d
J:
	cC = m.G1
	cD = Fn11968(m, l3, aM, b+80, b+64, l2, K, cC+82003)
	a = m.M
	if cD < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	cx = m.G1
	cy = Fn11968(m, l3, aM, b+80, b+64, l2, K, cx+82003)
	a = m.M
	if cy < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto n
T:
	cH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cH == 0 {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cI == 0 {
		goto N
	}
	aV = B + 4
	if aV != 2 {
		B = aV
		C = C + 16
		goto S
	}
	goto h
k:
	aE = az
	aF = 0
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	goto q
c:
	az = 0
	aA = x
	aB = y
	aC = z
	aD = A
	goto k
s:
	ay = 0
	x = ay
	y = ay
	z = ay
	A = 709
	goto c
O:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto Y
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aY, cM)
	a = m.M
	if cN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aZ = Fn11789(m, ah)
	a = m.M
	if aZ == 0 {
		goto s
	}
	r = aZ
	goto o
b:
	cj = 0
	x = cj
	y = cj
	z = o
	A = p
	goto c
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if a0 != 0 {
		goto Z
	}
	cO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[160])))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aa:
	if c != 0 {
		e = N
		f = c
		goto a
	}
	q = N
	goto i
Z:
	cP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[161])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a5 == 0 {
		goto ab
	}
	cR = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	h = cR
ac:
	ai = 711
	aj = 0
	if h == aj {
		o = aj
		p = ai
		goto b
	}
	cT = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[161])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a7 == 0 {
		goto ad
	}
	cV = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	s = cV
ae:
	if s == 0 {
		au = h
		av = aj
		aw = ai
		goto p
	}
	a8 = 0
	a9 = Fn11989(m, h, s)
	a = m.M
	if a9 < a8 {
		aq = s
		ar = h
		as = a8
		at = ai
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if a9 == 0 {
		goto af
	}
	cX = m.G1
	be = 713
	O = 0
	P = m.Env.PyObject_Str(m, c)
	a = m.M
	if P == O {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[162])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c0 = m.G33
	if cZ == c0 {
		g = P
		goto ag
	}
	bf = Fn11969(m, P, cY)
	a = m.M
	if bf == 0 {
		goto w
	}
	g = bf
ag:
	c1 = m.G1
	Q = m.Env.PyObject_Str(m, d)
	a = m.M
	if Q == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[162])))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c4 = m.G33
	if c3 == c4 {
		i = Q
		goto ah
	}
	bg = Fn11969(m, Q, c2)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
ah:
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	F = 712
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = 25
	bl = 31
	bm = 2
	bn = 7
	G = Fn12012(m, b+80, 4, c7+c8+33, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(bm)%32))&bn|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(bm)%32))&bn))
	a = m.M
	if G == 0 {
		x = g
		y = O
		z = i
		A = F
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	H = Fn11775(m, da, b+76, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		o = bs
		p = F
		goto b
	}
	D = 0
	Fn11816(m, H, D, D, D)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		o = D
		p = F
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		o = D
		p = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bx = 0
	x = bx
	y = bx
	z = D
	A = F
	goto c
ab:
	cS = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	h = cS
	goto ac
ad:
	cW = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	s = cW
	goto ae
l:
	ci = 0
	aE = aq
	aF = ar
	aG = ci
	aH = ci
	aI = as
	aJ = at
	goto q
w:
	ch = 0
	x = ch
	y = O
	z = ch
	A = be
	goto c
x:
	x = g
	y = O
	z = 0
	A = be
	goto c
af:
	db = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[165])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bz == 0 {
		goto ai
	}
	dd = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	j = dd
aj:
	ak = 714
	al = 0
	if j == al {
		o = al
		p = ak
		goto b
	}
	df = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[165])))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bB == 0 {
		goto ak
	}
	dh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, bA)
	a = m.M
	t = dh
al:
	if t == 0 {
		b2 = j
		b3 = al
		b4 = ak
		goto B
	}
	bC = 0
	bD = Fn11989(m, j, t)
	a = m.M
	if bD < bC {
		cd = j
		ce = t
		cf = bC
		cg = ak
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bD == 0 {
		goto am
	}
	dk = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[165])))
	if R == 0 {
		goto an
	}
	dl = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	k = dl
ao:
	am = 715
	S = 0
	if k == S {
		o = S
		p = am
		goto b
	}
	dn = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[165])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bK == 0 {
		goto ap
	}
	dp = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	u = dp
aq:
	if u != 0 {
		goto ar
	}
	x = 0
	y = k
	z = S
	A = am
	goto c
ai:
	de = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	j = de
	goto aj
ak:
	di = m.Env.PyObject_GetAttr(m, d, bA)
	a = m.M
	t = di
	goto al
C:
	az = cd
	aA = 0
	aB = ce
	aC = cf
	aD = cg
	goto k
as:
	ca = m.G14
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		e = ca
		f = c
		goto a
	}
	cc = m.G14
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	e = cc
	f = c
	goto a
at:
	V = Fn12076(m, n, w)
	a = m.M
	if V == 0 {
		aq = n
		ar = w
		as = U
		at = ap
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		e = V
		f = c
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		e = V
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = V
	f = c
	goto a
B:
	b5 = 0
	az = b2
	aA = b5
	aB = b5
	aC = b3
	aD = b4
	goto k
am:
	dr = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[166])))
	if R == 0 {
		goto au
	}
	ds = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	l = ds
av:
	an = 716
	ao = 0
	if l == ao {
		o = ao
		p = an
		goto b
	}
	du = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[166])))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bR == 0 {
		goto aw
	}
	dw = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	v = dw
ax:
	if v == 0 {
		au = l
		av = ao
		aw = an
		goto p
	}
	bS = 0
	bT = Fn11989(m, l, v)
	a = m.M
	if bT < bS {
		aq = v
		ar = l
		as = bS
		at = an
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if bT == 0 {
		goto as
	}
	dy = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[166])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bZ == 0 {
		goto ay
	}
	dA = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	n = dA
az:
	ap = 717
	U = 0
	if n == U {
		o = U
		p = ap
		goto b
	}
	dC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[166])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b1 == 0 {
		goto aA
	}
	dE = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	w = dE
aB:
	if w != 0 {
		goto at
	}
	b2 = n
	b3 = U
	b4 = ap
	goto B
an:
	dm = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	k = dm
	goto ao
ap:
	dq = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	u = dq
	goto aq
ar:
	T = Fn12076(m, k, u)
	a = m.M
	if T == 0 {
		cd = u
		ce = k
		cf = S
		cg = am
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		e = T
		f = c
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		e = T
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = T
	f = c
	goto a
au:
	dt = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	l = dt
	goto av
aw:
	dx = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	v = dx
	goto ax
ay:
	dB = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	n = dB
	goto az
aA:
	dF = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	w = dF
	goto aB
}
func Fn12152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, Z, bI, y, aa, J, ab, K, ac, bJ, bK, L, ad, N, ae int32
	var z, bL, bM, bN, bO, bP, af, O, P, ag, bQ, ah, ai, Q, n, o int32
	var bR, bS, bT, bU, aj, c, e, ak, al, am, bV, bW, A, an, ao, ap int32
	var aq, bX, ar, bY, as, bZ, b0, at, au, av, aw, ax, ay, b1, b2, B int32
	var az, aA, aB, aC, b3, aD, b4, b5, b6, aE, h, aF, b7, aG, b8, b9 int32
	var aH, ca, aI, cb, cc, aJ, aK, aL, aM, aN, aO, aP, cd, aQ, aR, d int32
	var R, ce, aS, cf, aT, cg, aU, r, ch, ci, g, cj, S, C, ck, cl int32
	var cm, aV, p, cn, co, s, q, aW, aX, aY, aZ, a0, a1, a2, cp, cq int32
	var T, U, a3, a4, a5, a6, a7, t, V, a8, u, a9, ba, bb, bc, W int32
	var bd, be, bf, cr, cs, i, bg, bh, j, bi, ct, bj, cu, bk, cv, cw int32
	var bl, bm, bn, bo, bp, bq, D, br, X, bs, bt, bu, Y, k, l, bv int32
	var bw, v, bx, f, E, by, bz, F, bA, bB, w, G, cx, cy, cz, H int32
	var bC, bD, I, bE, bF, bG, x int32
	var cA int64
	_, _ = bN, cz
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto n
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+106331, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bG = m.G1
	Fn11782(m, bG+83441, 1269, bG+1278)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+106331, b+32)
	a = m.M
	goto e
K:
	w = n + 2
	goto c
L:
	w = n + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if al&16777216 == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if A != 0 {
		goto O
	}
	v = 1287
i:
	bx = m.G1
	Fn11782(m, bx+83441, v, bx+1278)
	a = m.M
	f = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		x = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		x = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto g
p:
	af = (2 - l2) & 3
	if af == 0 {
		Q = l2
		goto P
	}
	O = l2
	P = b + 56 + l2<<2
	ag = af
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		w = O
		goto c
	}
	ah = O + 1
	ai = ag + -1
	if ai != 0 {
		O = ah
		P = P + 4
		ag = ai
		goto Q
	}
	Q = ah
P:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = Q
	o = b + 56 + Q<<2
R:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR == 0 {
		w = n
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bS != 0 {
		goto S
	}
	w = n + 1
	goto c
H:
	bO = m.G1
	bP = Fn11968(m, l3, aa, b+64, b+56, l2, y, bO+86808)
	a = m.M
	if bP < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bJ = m.G1
	bK = Fn11968(m, l3, aa, b+64, b+56, l2, y, bJ+86808)
	a = m.M
	if bK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
I:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto n
S:
	bT = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bU == 0 {
		goto L
	}
	aj = n + 4
	if aj != 2 {
		n = aj
		o = o + 16
		goto R
	}
	goto h
M:
	if al&134217728 == 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if B != 0 {
		goto Z
	}
	v = 1293
	goto i
O:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[172])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if as == 0 {
		goto aa
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bZ
ab:
	if 0 <= at {
		goto ac
	}
	v = 1288
	goto i
aa:
	b0 = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = b0
	goto ab
ac:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		f = au
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	f = aw
	goto a
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		f = k
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
s:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bu = m.G1
	Fn11782(m, bu+83441, br, bu+1278)
	a = m.M
	Y = 0
	if X == Y {
		f = Y
		goto a
	}
	k = Y
	l = X
	goto d
X:
	cd = m.G33
	if ak != cd {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
	d = e
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R&28 != 4 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R&32 == 0 {
		goto af
	}
	if R&64 != 0 {
		goto ag
	}
	aS = 28
ah:
	aT = d + aS
ai:
	cg = m.Env.Memchr(m, aT, int32(47), ce)
	a = m.M
	if cg != 0 {
		goto v
	}
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if i != 0 {
		goto al
	}
	j = 1302
b:
	bi = m.G1
	Fn11782(m, bi+83441, j, bi+1278)
	a = m.M
	k = 0
	l = d
	goto d
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	b3 = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aD {
		goto am
	}
	b4 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b4))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[174])))
	aE = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	h = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto y
	}
	b7 = m.G27
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	if aG != 0 {
		goto y
	}
	b8 = m.G27
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	if h == 0 {
		v = 1294
		goto i
	}
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[172])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aI == 0 {
		goto an
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, h)
	a = m.M
	aJ = cb
ao:
	aK = 0
	if aK <= aJ {
		goto ap
	}
	D = h
	br = 1294
	X = aK
	goto s
an:
	cc = m.Env.PyObject_SetAttr(m, c, aH, h)
	a = m.M
	aJ = cc
	goto ao
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		f = aN
		goto a
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	f = aP
	goto a
ad:
	aR = m.Env.PyObject_Str(m, e)
	a = m.M
	if aR != 0 {
		d = aR
		goto u
	}
	v = 1299
	goto i
al:
	ct = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[172])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if bk == 0 {
		goto aq
	}
	cv = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, i)
	a = m.M
	bl = cv
ar:
	if 0 <= bl {
		goto as
	}
	D = i
	br = 1302
	X = d
	goto s
v:
	r = 1301
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[175])))
	g = Fn11777(m, ci)
	a = m.M
	if g == 0 {
		j = r
		goto b
	}
	cj = m.G1
	S = 0
	C = m.Env.PyObject_Repr(m, e)
	a = m.M
	if C == S {
		q = S
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[162])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = m.G33
	if cl == cm {
		p = C
		goto at
	}
	aV = Fn11969(m, C, ck)
	a = m.M
	if aV == 0 {
		q = S
		goto A
	}
	p = aV
at:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[176])))
	s = m.Env.PyUnicode_Concat(m, co, p)
	a = m.M
	if s != 0 {
		goto au
	}
	q = p
A:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if q == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	a0 = m.G1
	Fn11782(m, a0+83441, 1301, a0+1278)
	a = m.M
	k = 0
	l = d
	goto d
ae:
	aU = m.Env.PyUnicode_FindChar(m, d, int32(47), int32(0), int32(2147483647), int32(1))
	a = m.M
	if aU != -2 {
		goto av
	}
	j = 1300
	goto b
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aT = cf
	goto ai
ag:
	aS = 20
	goto ah
av:
	if aU < 0 {
		goto aj
	}
	goto v
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G32
	if cp == cq {
		goto aw
	}
	a7 = b + 68
	t = g
	V = 0
	a8 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	u = Fn11775(m, t, a7, a8)
	a = m.M
	Fn11741(m, V)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if u == 0 {
		j = r
		goto b
	}
	W = 0
	Fn11816(m, u, W, W, W)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		j = r
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = r
	goto b
aw:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + 1
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = b + 64
	t = T
	V = U
	a8 = 2
	goto ax
aq:
	cw = m.Env.PyObject_SetAttr(m, c, bj, i)
	a = m.M
	bl = cw
	goto ar
as:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		k = bo
		l = d
		goto d
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	k = bq
	l = d
	goto d
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bQ, c, bR, Z, aa, as, bS, bT, x, N, bU, bV, bW, O, at int32
	var A, au, P, av, bX, aw, ax, E, bY, Q, bZ, b0, b1, ay, az, ab int32
	var b2, aA, aB, aC, aD, aE, aF, b, aG, b3, R, b4, aH, b5, aI, b6 int32
	var b7, t, S, ac, ad, ae, af, b8, b9, aJ, ca, aK, cb, cc, ag, cd int32
	var aL, ah, ce, aM, cf, cg, q, ch, F, ci, aN, cj, aO, ck, cl, r int32
	var cm, aP, aQ, aR, T, aS, cn, aT, aU, B, co, cp, aV, aW, aX, aY int32
	var u, aZ, a0, cq, G, cr, cs, ct, cu, cv, k, a1, a2, a3, a4, cw int32
	var cx, ai, cy, cz, cA, cB, H, a5, a6, a7, cC, a8, cD, cE, a9, cF int32
	var aj, d, ba, bb, cG, cH, cI, cJ, bc, bd, cK, be, y, bf, cL, bg int32
	var ak, cM, bh, cN, cO, s, cP, U, V, cQ, cR, cS, cT, bi, cU, bj int32
	var cV, cW, j, cX, bk, bl, bm, W, bn, cY, bo, bp, C, cZ, c0, bq int32
	var br, bs, bt, v, bu, bv, c1, I, c2, c3, c4, c5, c6, l, bw, bx int32
	var by, bz, c7, c8, al, c9, da, db, dc, J, X, bA, bB, dd, bC, de int32
	var df, bD, dg, bE, w, bF, bG, K, dh, di, dj, am, dk, an, e, f int32
	var g, h, i, bH, ao, ap, aq, n, o, p, bI, bJ, D, z, bK, bL int32
	var Y, bM, bN, L int32
	var dl, bO, bP int64
	_, _, _, _, _, _, _ = bW, bY, b1, co, cF, cZ, dg
	ar = 0
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	bR = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dl
	if l3 == ar {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 63141
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 106951
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, Q+106331, c)
	a = m.M
c:
	aF = m.G1
	Fn11782(m, aF+63052, 2092, aF+1278)
	a = m.M
	L = 0
d:
	m.G0 = c + 80
	return L
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y == 0 {
		L = z
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		L = z
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		L = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = z
	goto d
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		D = o
		z = p
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		D = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = o
	z = p
	goto e
n:
	if ao == 0 {
		D = ap
		z = aq
		goto e
	}
	n = ao
	o = ap
	p = aq
	goto b
a:
	Fn11741(m, f)
	a = m.M
	Fn11741(m, h)
	a = m.M
	bH = m.G1
	Fn11782(m, bH+63052, i, bH+1278)
	a = m.M
	ao = e
	ap = g
	aq = 0
	goto n
F:
	b8 = m.G5
	if t == b8 {
		goto G
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[190])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aK == 0 {
		goto H
	}
	cb = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, t, aJ)
	a = m.M
	ag = cb
I:
	if ag != 0 {
		ao = t
		ap = b
		aq = ag
		goto n
	}
	e = t
	f = 0
	g = b
	h = S
	i = 2111
	goto a
f:
	e = 0
	f = ac
	g = ad
	h = ae
	i = af
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		R = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = b3
J:
	b4 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[180])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aI == 0 {
		goto K
	}
	b6 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, aH)
	a = m.M
	t = b6
L:
	S = 0
	if t != 0 {
		goto F
	}
	ac = 0
	ad = b
	ae = S
	af = 2109
	goto f
p:
	ab = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, P, ab)
	a = m.M
	if aA != 0 {
		b = aA
		goto o
	}
	aB = 2092
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= 1073741823 {
		goto M
	}
	ac = ab
	ad = aC
	ae = 0
	af = aB
	goto f
N:
	if x == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
g:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
	if av < 1 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bX != 12 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[179]))) = ax
	E = *(*int32)(unsafe.Add(a, uint32(aw+1024500+ax<<2)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bY = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	b = E
	goto o
k:
	if l2 != 1 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	A = O
	goto g
l:
	bS = m.G1
	bT = Fn11968(m, l3, l1+l2<<2, c+64, c+76, l2, Z, bS+63141)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		A = x
		goto g
	}
	if x != 0 {
		A = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 63141
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N + 106951
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+106331, c+32)
	a = m.M
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto l
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	ac = ab
	ad = aE
	ae = 0
	af = aB
	goto f
K:
	b7 = m.Env.PyObject_GetAttr(m, R, aH)
	a = m.M
	t = b7
	goto L
G:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[181])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto Q
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ah, aL)
	a = m.M
	q = cf
R:
	ch = m.G5
	F = 2113
	if q != 0 {
		goto S
	}
	e = ch
	f = 0
	g = b
	h = S
	i = F
	goto a
H:
	cc = m.Env.PyObject_GetAttr(m, t, aJ)
	a = m.M
	ag = cc
	goto I
Q:
	cg = m.Env.PyObject_GetAttr(m, ah, aL)
	a = m.M
	q = cg
	goto R
S:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[182])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aO == 0 {
		goto T
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, aN)
	a = m.M
	r = ck
U:
	cm = m.G5
	if r == 0 {
		e = cm
		f = q
		g = b
		h = S
		i = F
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
	if aS < 1 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cn != 20 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[184]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+1024500+aU<<2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(B))) = bO
	co = m.Env.PyObject_Init(m, B, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	u = B
V:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
X:
	cq = m.G2
	G = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[188])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[189])))
	k = Fn11987(m, cr, cq+6746, cs, u, ct, cu, cv)
	a = m.M
	if k == 0 {
		H = u
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(cx)
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	if cw == ai {
		goto Y
	}
	cy = m.G1
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+57901)
	a = m.M
	cB = m.G5
	e = cB
	f = k
	g = b
	h = ai
	i = F
	goto a
T:
	cl = m.Env.PyObject_GetAttr(m, q, aN)
	a = m.M
	r = cl
	goto U
i:
	e = an
	f = 0
	g = b
	h = r
	i = a5
	goto a
Y:
	a9 = m.G5
	cF = Fn11798(m, k, a9, c+64)
	a = m.M
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(aj)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == aj {
		e = a9
		f = k
		g = b
		h = aj
		i = F
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cG = m.G26
	if d == cG {
		goto v
	}
	cH = m.G14
	if d == cH {
		goto v
	}
	cI = m.G5
	if d != cI {
		goto Z
	}
v:
	cJ = m.G26
	be = base.B2i32(d == cJ)
aa:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	bf = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[181])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bh == 0 {
		goto ac
	}
	cN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, ak, bg)
	a = m.M
	s = cN
ad:
	cP = m.G5
	U = 2114
	V = 0
	if s != 0 {
		goto ae
	}
	e = cP
	f = 0
	g = b
	h = V
	i = U
	goto a
h:
	a5 = 2113
	a6 = m.G1
	Fn11782(m, a6+35914, a5, a6+1278)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	cC = m.G5
	if 1073741823 < a7 {
		an = cC
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	cD = m.G5
	if a8 != 0 {
		an = cD
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cE = m.G5
	an = cE
	goto i
r:
	cp = *(*int32)(unsafe.Add(a, uint32(T)+152))
	aV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if aV != 0 {
		u = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		H = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	H = aY
	goto h
Z:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	cK = m.G5
	if bc <= bd {
		be = bd
		goto aa
	}
	e = cK
	f = bc
	g = b
	h = d
	i = F
	goto a
x:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dk = m.G5
	n = dk
	o = b
	p = am
	goto b
ae:
	cT = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[193])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bj == 0 {
		goto af
	}
	cV = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	j = cV
ag:
	cX = m.G5
	if j != 0 {
		goto ah
	}
	e = cX
	f = 0
	g = b
	h = s
	i = U
	goto a
ab:
	cQ = m.G5
	if 1073741823 < y {
		n = cQ
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	cR = m.G5
	if y == 1073741823 {
		n = cR
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	cS = m.G5
	if y == 0 {
		am = d
		goto x
	}
	n = cS
	o = b
	p = d
	goto b
ac:
	cO = m.Env.PyObject_GetAttr(m, ak, bg)
	a = m.M
	s = cO
	goto ad
af:
	cW = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	j = cW
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[194])))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[195])))
	if bn < 1 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cY != 20 {
		goto z
	}
	bo = m.G1
	bp = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[195]))) = bp
	C = *(*int32)(unsafe.Add(a, uint32(bo+1024500+bp<<2)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(C))) = bP
	cZ = m.Env.PyObject_Init(m, C, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
ak:
	c1 = m.G2
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[188])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	l = Fn11987(m, c2, c1+6747, c3, v, c4, c5, c6)
	a = m.M
	if l == 0 {
		J = v
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(c8)
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	if c7 != al {
		c9 = m.G1
		da = m.G34
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		m.Env.PyErr_SetString(m, db, c9+57901)
		a = m.M
		dc = m.G5
		e = dc
		f = al
		g = b
		h = l
		i = U
		goto a
	}
	bD = m.G5
	dg = Fn11798(m, l, bD, c+64)
	a = m.M
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bE)
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if w != 0 {
		goto al
	}
	e = bD
	f = bE
	g = b
	h = l
	i = U
	goto a
j:
	X = 2114
	bA = m.G1
	Fn11782(m, bA+35914, X, bA+1278)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	dd = m.G5
	if 1073741823 < bB {
		e = dd
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	de = m.G5
	if bC != 0 {
		e = de
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	df = m.G5
	e = df
	f = j
	g = b
	h = V
	i = X
	goto a
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bq = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bq != 0 {
		v = bq
		goto ai
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		J = br
		goto j
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	J = bt
	goto j
al:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = m.G5
	if 1073741823 < K {
		n = dh
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	di = m.G5
	if K == 1073741823 {
		n = di
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dj = m.G5
	if K != 0 {
		n = dj
		o = b
		p = w
		goto b
	}
	am = w
	goto x
}
