//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p85"
	"unsafe"
)

func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bI, b, bJ, U, V, ag, W, bK, bL, y, N, bM, bN, bO, O int32
	var ah, c, ai, bP, X, bQ, D, aj, P, bR, bS, bT, ak, al, am, bU int32
	var bV, bW, an, ao, g, bX, ap, bY, aq, bZ, b0, l, Y, Z, b1, ar int32
	var b2, as, b3, b4, d, b5, at, b6, au, b7, b8, e, aa, b9, av, ca int32
	var aw, cb, cc, f, ax, cd, ay, ce, az, cf, cg, h, aA, ch, aB, ci int32
	var aC, cj, ck, i, cl, aD, cm, aE, cn, co, j, Q, aF, R, cp, cq int32
	var w, aG, ab, aH, aI, aJ, cr, aK, cs, aL, ct, cu, k, aM, aN, cv int32
	var cw, A, aO, ac, aP, aQ, aR, cx, aS, cy, aT, cz, cA, B, cB, cC int32
	var ad, ae, aU, aV, aW, aX, aY, E, C, aZ, n, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, F, S, G, H, I, J, K, bm, o, p, q, r, s, t, u int32
	var v, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, z, bF, x, T, bG, bH, L int32
	var cD int64
	_, _ = bO, bT
	af = 0
	bI = m.G0
	b = bI - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bJ = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == af {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 122975
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, P+122397, b)
	a = m.M
b:
	ao = m.G1
	Fn388(m, ao+616, 4096, ao+2351)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		L = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		L = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		L = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	L = x
	goto e
a:
	bF = m.G1
	Fn388(m, bF+616, z, bF+2351)
	a = m.M
	x = 0
	goto c
g:
	bX = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aq == 0 {
		goto K
	}
	bZ = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	l = bZ
L:
	Y = 4098
	Z = 0
	if l == Z {
		goto u
	}
	b1 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if as == 0 {
		goto M
	}
	b3 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	d = b3
N:
	if d == 0 {
		goto u
	}
	b5 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if au == 0 {
		goto O
	}
	b7 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = b7
P:
	if e != 0 {
		goto Q
	}
	aa = 0
	G = Y
	H = d
	I = aa
	J = aa
	K = aa
f:
	bm = 0
	o = Z
	p = bm
	q = G
	r = H
	s = I
	t = J
	u = K
	v = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if l == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if r == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if v == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		z = q
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		z = q
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		z = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = q
	goto a
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, am, bV)
	a = m.M
	if bW != 0 {
		goto S
	}
	z = 4098
	goto a
T:
	if y == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	ai = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	X = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, bP, X, bQ)
	a = m.M
	if D == 0 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		g = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	g = D
	goto g
s:
	if l2 != 1 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	c = O
	goto o
t:
	W = 0
	bK = m.G1
	bL = Fn524(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, bK+690, W)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL < W {
		goto T
	}
	if l2 != 0 {
		c = y
		goto o
	}
	if y != 0 {
		c = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, N+122397, b+32)
	a = m.M
	goto b
I:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto t
w:
	an = Fn410(m, X)
	a = m.M
	if an != 0 {
		g = an
		goto g
	}
	z = 4098
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
K:
	b0 = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	l = b0
	goto L
u:
	S = 0
	G = Y
	H = S
	I = S
	J = S
	K = S
	goto f
M:
	b4 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	d = b4
	goto N
O:
	b8 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = b8
	goto P
Q:
	b9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[6])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aw == 0 {
		goto W
	}
	cb = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = cb
X:
	if f != 0 {
		goto Y
	}
	ax = 0
	G = Y
	H = d
	I = e
	J = ax
	K = ax
	goto f
W:
	cc = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = cc
	goto X
Y:
	cd = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if az == 0 {
		goto Z
	}
	cf = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	h = cf
aa:
	aA = 4099
	if h != 0 {
		goto ab
	}
	G = aA
	H = d
	I = e
	J = f
	K = 0
	goto f
Z:
	cg = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	h = cg
	goto aa
ab:
	ch = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[8])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aC == 0 {
		goto ac
	}
	cj = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	i = cj
ad:
	if i == 0 {
		G = aA
		H = d
		I = e
		J = f
		K = h
		goto f
	}
	cl = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aE == 0 {
		goto ae
	}
	cn = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	j = cn
af:
	Q = 4100
	if j != 0 {
		goto ag
	}
	o = Z
	p = 0
	q = Q
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
ac:
	ck = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	i = ck
	goto ad
ae:
	co = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	j = co
	goto af
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
ah:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), R)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto p
	}
	ab = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		aI = ab
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH
ai:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if w == 0 {
		o = 0
		p = R
		q = Q
		r = d
		s = e
		t = f
		u = h
		v = i
		goto d
	}
	cr = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aL == 0 {
		goto aj
	}
	ct = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	k = ct
ak:
	if k == 0 {
		o = w
		p = R
		q = Q
		r = d
		s = e
		t = f
		u = h
		v = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
al:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	A = m.Env.PyObject_VectorcallMethod(m, cw, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto q
	}
	ac = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		aQ = ac
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP
am:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if A != 0 {
		goto an
	}
	o = w
	p = 0
	q = Q
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
aj:
	cu = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	k = cu
	goto ak
an:
	cx = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[12])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aT == 0 {
		goto ao
	}
	cz = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	B = cz
ap:
	if B != 0 {
		goto aq
	}
	o = w
	p = A
	q = 4101
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
ao:
	cA = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	B = cA
	goto ap
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G43
	if cB == cC {
		goto ar
	}
	aY = b + 64 | 4
	E = g
	C = 0
	aZ = -2147483639
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	n = Fn399(m, E, aY, aZ)
	a = m.M
	if C == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if n != 0 {
		goto at
	}
	z = 4098
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aY = b + 64
	E = ad
	C = ae
	aZ = 10
	goto as
at:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= F {
		x = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	if F == 1073741823 {
		x = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = n
	goto c
}
func Fn1530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bA, b, K, L, bB, N, ae, O, af, P, ag, Q, ah, R, bC int32
	var bD, ai, t, aj, c, bE, S, bF, T, bG, U, bH, bI, bJ, bK, n int32
	var bL, ak, al, bM, bN, bO, V, u, bP, bQ, bR, am, an, bS, bT, bU int32
	var bV, bW, v, ao, ap, w, aq, ar, x, as, at, y, au, av, z, aw int32
	var ax, ay, az, bX, bY, bZ, b0, b1, d, b2, b3, g, aA, b4, W, b5 int32
	var o, aB, aC, aD, b6, b7, b8, X, b9, Y, p, aE, aF, aG, ca, cb int32
	var A, aH, aI, aJ, aK, cc, Z, aL, cd, ce, aM, aN, aO, i, cf, aP int32
	var cg, aQ, ch, ci, e, aR, f, aS, cj, ck, cl, cm, aT, cn, aU, aa int32
	var co, cp, aV, cq, cr, cs, ct, aW, B, aX, aY, aZ, a0, a1, a2, a3 int32
	var cu, j, a4, cv, cw, a5, a6, a7, a8, a9, ba, bb, h, bc, bd, k int32
	var C, be, bf, bg, q, r, bh, bi, ab, ac, bj, bk, bl, bm, D, E int32
	var bn, bo, l, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw, J int32
	var bx, by, s int32
	var bz, cx, cy, cz int64
	_, _, _, _, _ = bK, bL, bO, bR, bW
	ad = 0
	bA = m.G0
	b = bA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	K = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	if l3 == ad {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70466
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	bL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	ak = n + 6181
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 3 {
		goto R
	}
	al = 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	ay = m.G1
	Fn1370(m, ay+70441, 244, ay+2711)
	a = m.M
	s = 0
d:
	m.G0 = b + 160
	return s
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
U:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[17])))
	d = Fn1355(m, b1)
	a = m.M
	if d == 0 {
		goto V
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	g = Fn1355(m, b3)
	a = m.M
	if g != 0 {
		goto W
	}
	q = c
	r = 246
e:
	bh = m.G1
	Fn1370(m, bh+70441, r, bh+2711)
	a = m.M
	bi = q
X:
	ab = bi
	ac = 0
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if g == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if ab == 0 {
		l = ac
		goto m
	}
	D = ab
	E = ac
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		l = E
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		l = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	l = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		s = l
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		s = l
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		s = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = l
	goto d
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		goto T
	}
	an = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 70466
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, an+113406, b+48)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 70466
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 30144
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, u+122397, b+64)
	a = m.M
	goto b
v:
	if uint32(l2+-5) < 4294967294 {
		goto O
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 70466
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, U+113406, b+32)
	a = m.M
	goto b
w:
	R = 0
	bC = m.G1
	bD = Fn1495(m, l3, l1+l2<<2, b+128, R, b+96, l2, L, bC+70466, R)
	a = m.M
	if bD < R {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		c = ai
		goto aa
	}
	t = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	c = t
aa:
	if 3 <= uint32(l2) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto ac
	}
	V = l2
	goto r
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto x
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto y
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto z
ac:
	S = l2 + 1
	if S == 3 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bF == 0 {
		V = S
		goto r
	}
	T = l2 + 2
	if T == 3 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bG != 0 {
		goto f
	}
	V = T
	goto r
P:
	ak = n + 7131
	goto Q
R:
	al = 3
	goto S
g:
	if k == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bg = m.G1
	Fn1370(m, bg+70441, C, bg+2711)
	a = m.M
	bi = i
	goto X
a:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		k = f
		C = h
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		k = f
		C = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
	C = h
	goto g
V:
	bb = m.G1
	Fn1370(m, bb+70441, 245, bb+2711)
	a = m.M
	D = c
	E = 0
	goto Z
W:
	aA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b4, W, b5)
	a = m.M
	if o == 0 {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB < 1073741824 {
		goto ai
	}
	if c == o {
		goto t
	}
	i = c
u:
	cf = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[21])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aQ == 0 {
		goto aj
	}
	ch = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, g, aP)
	a = m.M
	e = ch
ak:
	if e != 0 {
		goto al
	}
	q = i
	r = 253
	goto e
t:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
am:
	aG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cb, b+128, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if A != 0 {
		goto an
	}
	q = c
	r = 249
	goto e
C:
	if 1073741823 < Y {
		goto D
	}
	aE = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto t
	}
	i = c
	goto u
ah:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto E
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aD, b7)
	a = m.M
	if b8 != 0 {
		goto ao
	}
	q = c
	r = 248
	goto e
ai:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	Y = aC
	p = o
	goto C
E:
	X = Fn1373(m, W)
	a = m.M
	if X != 0 {
		goto ap
	}
	q = c
	r = 248
	goto e
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = b9
	p = X
	goto C
D:
	if c != p {
		i = c
		goto u
	}
	goto t
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		aM = Z
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	aM = ce
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	i = aM
	goto u
aj:
	ci = m.Env.PyObject_GetAttr(m, g, aP)
	a = m.M
	e = ci
	goto ak
al:
	aR = 257
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		h = aR
		goto a
	}
	aS = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	cl = m.Env.PyDict_SetItem(m, f, cj, ck)
	a = m.M
	if cl < 0 {
		h = aR
		goto a
	}
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[27])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if aU == 0 {
		goto ar
	}
	aa = 253
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+19140)
	a = m.M
	if cp != 0 {
		h = aa
		goto a
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, e, aT, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		B = aV
		goto H
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq != 0 {
		h = aa
		goto a
	}
	cr = m.G1
	cs = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+55227)
	a = m.M
	h = aa
	goto a
H:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cu = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[28])))
	if j == 0 {
		ba = d
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a4 + 1
au:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[29])))
	a5 = m.Env.PyObject_VectorcallMethod(m, cw, b+128, int32(-2147483646), j)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if a5 != 0 {
		ab = i
		ac = a5
		goto Y
	}
	ba = 0
at:
	k = ba
	C = 259
	goto g
ar:
	aW = m.Env.PyObject_Call(m, e, aT, f)
	a = m.M
	if aW != 0 {
		B = aW
		goto H
	}
	h = 253
	goto a
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, bH, b, E, bI, bJ, ac, bK, bL, bM, ad, bN, F, bO, q, ae int32
	var af, bP, bQ, bR, ag, j, bS, bT, G, H, ah, ai, aj, ak, o, r int32
	var al, am, an, ao, ap, aq, ar, as, at, bU, I, bV, s, au, av, bW int32
	var bX, bY, aw, f, c, ax, bZ, e, z, b0, b1, b2, ay, b3, az, aA int32
	var b4, b5, b6, b7, aB, aC, b8, aD, aE, b9, aF, ca, aG, cb, aH, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, J, cm, aI, aJ, cn, aK, aL int32
	var co, cp, cq, aM, cr, aN, aO, cs, ct, aP, cu, cv, cw, aQ, aR, cx int32
	var aS, cy, aT, cz, aU, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, i int32
	var K, d, g, cK, L, aV, cL, t, N, aW, O, aX, aY, aZ, a0, u int32
	var a1, P, Q, R, cM, cN, S, a2, cO, cP, cQ, cR, T, cS, cT, v int32
	var a3, A, w, a4, a5, U, a6, cU, a7, a8, B, V, a9, k, cV, cW int32
	var W, X, ba, bb, bc, bd, be, p, bf, x, y, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, Y, bq, br, bs, bt, cX, C, bu, bv, bw, l int32
	var n, bx, by, bz, bA, D, bB, bC, h, cY, bD, cZ, bE int32
	var c0, c1, bF, Z, c2, bG, aa, c3 float64
	_, _ = ck, cI
	ab = 0
	bH = m.G0
	b = bH - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto N
	case 1:
		goto O
	default:
		bE = ab
	}
P:
	m.G0 = b + 48
	return bE
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = cZ
	goto P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2035(m, l0)
	a = m.M
	goto w
a:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == 0 {
		goto d
	}
	bD = m.G1
	Fn2140(m)
	a = m.M
	Fn2018(m, bD+55349, h, bD+2120)
	a = m.M
	goto d
e:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if l == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	D = 125
	if n == 0 {
		h = D
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		h = D
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = D
	goto a
c:
	bw = 0
	l = bw
	n = bw
	goto e
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
f:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto d
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bt + 1
	goto d
y:
	g = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	if g != 0 {
		goto R
	}
	l = d
	n = 0
	goto e
g:
	d = c
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	goto g
n:
	h = 125
	goto a
o:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = m.G43
	if bS == bT {
		goto S
	}
	o = 0
	r = j
	al = b + 40
	am = -2147483648
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	ao = Fn2021(m, r, al, am)
	a = m.M
	if o == an {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if ao != 0 {
		goto U
	}
	h = 124
	goto a
O:
	if l2 != 0 {
		goto f
	}
	goto n
N:
	bJ = m.G5
	if l2 == bJ {
		goto V
	}
	ac = 114
	if l2 == 0 {
		h = ac
		goto a
	}
	bK = m.G1
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+77816)
	a = m.M
	h = ac
	goto a
V:
	ad = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bN, F, bO)
	a = m.M
	if q == 0 {
		goto W
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		j = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	j = q
	goto o
W:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto A
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, af, bQ)
	a = m.M
	if bR != 0 {
		goto X
	}
	h = 124
	goto a
A:
	ag = Fn2025(m, F)
	a = m.M
	if ag != 0 {
		j = ag
		goto o
	}
	h = 124
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
S:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	o = H
	r = G
	al = b + 36
	am = 1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ao
	at = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bU, I, bV)
	a = m.M
	if s == 0 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
C:
	c = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ax != bZ {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G35
	if z != b0 {
		goto ac
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_sub(c0, c1))
	a = m.M
	i = b1
b:
	if i == 0 {
		goto c
	}
	d = i
	goto y
aa:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, av, bX)
	a = m.M
	if bY == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn2025(m, I)
	a = m.M
	if aw == 0 {
		goto n
	}
	f = aw
	goto C
ab:
	cl = m.G36
	if ax != cl {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = m.G36
	if J != cm {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aI) {
		goto ag
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aJ) {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = cn * (1 - aJ&3)
	if aK != 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aL {
		goto g
	}
	K = aL
	goto m
ac:
	b2 = m.G36
	if z != b2 {
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ay) {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = b3 * (1 - ay&3)
	if az != 0 {
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA < 1073741824 {
		K = aA
		goto m
	}
	goto g
ai:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if b6&1 == 0 {
		goto q
	}
	b7 = m.G35
	aB = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	if aB == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC == 0 {
		goto q
	}
	b8 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	i = b8
	goto b
r:
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(c2, Z))
	a = m.M
	i = b5
	goto b
ak:
	Z = base.F64_convert_i32_s(az)
	goto r
aj:
	bF = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(bF, float64(-1)) != 0 {
		Z = bF
		goto r
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		Z = float64(-1)
		goto r
	}
	goto c
q:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aD == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == 0 {
		goto h
	}
	b9 = m.G41
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if b9 != aF {
		i = aF
		goto b
	}
	ca = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aG {
		goto h
	}
	cb = m.G41
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aH
	if aH != 0 {
		goto h
	}
	cc = m.G41
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 45
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+122758, b)
	a = m.M
	goto c
ae:
	cJ = m.Env.PyNumber_Subtract(m, c, e)
	a = m.M
	i = cJ
	goto b
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aQ == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto i
	}
	cx = m.G41
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if cx != aS {
		i = aS
		goto b
	}
	cy = m.G41
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto i
	}
	cz = m.G41
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aU
	if aU != 0 {
		goto i
	}
	cA = m.G41
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 45
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, cF+122758, b+16)
	a = m.M
	goto c
af:
	ct = m.G35
	if J != ct {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aP) {
		goto al
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = base.F64_convert_i32_s(cu * (1 - aP&3))
E:
	c3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cw = m.Env.PyFloat_FromDouble(m, base.F64_sub(aa, c3))
	a = m.M
	i = cw
	goto b
D:
	cr = m.G36
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	if aN == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto s
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	i = cs
	goto b
ag:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cq&1 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM < 1073741824 {
		K = aM
		goto m
	}
	goto g
ah:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = m.Env.PyLong_FromSsize_t(m, co*(1-aI&3)-aK)
	a = m.M
	i = cp
	goto b
al:
	bG = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bG, float64(-1)) != 0 {
		aa = bG
		goto E
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto c
	}
	aa = float64(-1)
	goto E
R:
	cK = m.G5
	if g == cK {
		goto F
	}
	L = 0
	if g == d {
		w = L
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G36
	if aV != cL {
		goto am
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != N {
		goto an
	}
	u = int32(uint32(t) >> 3)
ao:
	if u == 0 {
		w = L
		goto j
	}
	if u == 1 {
		goto ap
	}
	a1 = u<<2 + 8
	P = g + a1
	Q = d + a1
	R = u
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = cM - cN
	if uint32(R) < 2 {
		v = S
		goto G
	}
	a2 = -4
	if S == 0 {
		P = P + a2
		Q = Q + a2
		R = R + -1
		goto aq
	}
	v = S
G:
	if v == 0 {
		w = L
		goto j
	}
	if t&2 != 0 {
		goto ar
	}
	a3 = v
as:
	A = a3
t:
	w = base.B2i32(0 < A)
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if w == 0 {
		goto at
	}
	U = 0
	a6 = m.Env.PyLong_FromLong(m, U)
	a = m.M
	if a6 == U {
		l = d
		n = U
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	B = a6
	V = cU
au:
	if 1073741823 < V {
		k = B
		goto u
	}
	a9 = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		k = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = B
u:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G43
	if cV == cW {
		goto av
	}
	be = b + 40
	p = 0
	bf = -2147483647
	x = f
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	y = Fn2021(m, x, be, bf)
	a = m.M
	if p == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bm = 125
	if y == 0 {
		h = bm
		goto a
	}
	bn = Fn2139(m, l0, y, b+44)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if bn == 1 {
		goto Q
	}
	if bn != 0 {
		h = bm
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = cS - cT
	goto G
L:
	if T < 0 {
		l = d
		n = g
		goto e
	}
	w = T
	goto j
F:
	cQ = m.Env.PyObject_RichCompare(m, g, d, int32(4))
	a = m.M
	cR = Fn2015(m, cQ)
	a = m.M
	T = cR
	goto L
am:
	cO = m.G35
	if aV != cO {
		goto F
	}
	cP = Fn2146(m, g, d)
	a = m.M
	T = cP
	goto L
an:
	aW = 3
	O = t & aW
	aX = N & aW
	if !(uint32(O) <= uint32(aX)) {
		A = -1
		goto t
	}
	if !(uint32(aX) <= uint32(O)) {
		A = 1
		goto t
	}
	aY = 3
	aZ = int32(uint32(t) >> (uint(aY) % 32))
	a0 = (aZ - int32(uint32(N)>>(uint(aY)%32))) * (1 - O)
	if a0 != 0 {
		A = a0
		goto t
	}
	u = aZ
	goto ao
ar:
	a3 = 0 - v
	goto as
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(a7 <= 1073741823) {
		k = d
		goto u
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	B = d
	V = a8
	goto au
av:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	be = b + 36
	p = X
	bf = 2
	x = W
	goto aw
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, O, by, P, Q, ad, R, ae, bz, bA, af, bB, ag, bC, ah int32
	var w, ai, bD, aj, bE, ak, x, bF, S, bG, T, al, U, am, bH, an int32
	var bI, bJ, bK, ao, bL, ap, bM, y, bN, bO, bP, d, n, c, bQ, bR int32
	var aq, bS, bT, ar, bU, bV, o, as, at, au, av, V, bW, bX, aw, ax int32
	var bY, bZ, ay, b0, b1, p, az, aA, aB, aC, b2, j, b3, aD, b4, b5 int32
	var aE, b6, b7, q, aF, aG, aH, aI, b8, aJ, b9, ca, cb, cc, aK, cd int32
	var r, W, aL, X, aM, aN, aO, aP, s, aQ, Y, Z, aa, ce, cf, ab int32
	var aR, cg, ac, ch, aS, f, ci, cj, ck, cl, cm, z, aT, aU, cn, co int32
	var cp, aV, cq, cr, aW, cs, ct, cu, cv, cw, aX, cx, cy, cz, cA, g int32
	var cB, cC, cD, cE, cF, A, aY, aZ, h, cG, cH, t, a0, B, i, a1 int32
	var cI, cJ, a2, cK, cL, u, a3, a4, a5, a6, cM, a7, cN, a8, cO, cP int32
	var a9, ba, bb, bc, C, D, e, bd, k, E, be, bf, F, bg, bh, G int32
	var bi, bj, H, bk, bl, bm, I, cQ, cR, cS, J, bn, bo, K, bp, bq int32
	var L, br, bs, N, bt, bu, bv, v int32
	var bw, cT, cU int64
	var cV, cW, l float64
	_, _ = bP, cS
	bx = m.G0
	b = bx - 112
	m.G0 = b
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	O = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	cT = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto l
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, y+122397, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	bv = m.G1
	Fn3995(m, bv+101914, 405, bv+2258)
	a = m.M
	v = 0
h:
	m.G0 = b + 112
	return v
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, I+122397, b+32)
	a = m.M
	goto l
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&1 != 0 {
		goto D
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	ar = 413
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	o = Fn3987(m, bV, b+68, -2147483647)
	a = m.M
	if o == aq {
		e = ar
		goto a
	}
	as = 0
	Fn4028(m, o, as, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		e = ar
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 413
	if au == 0 {
		C = av
		D = o
		goto j
	}
	e = av
a:
	bd = m.G1
	Fn3995(m, bd+101914, e, bd+2258)
	a = m.M
	k = 0
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		v = k
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		v = k
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		v = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = k
	goto h
t:
	if l2 != 2 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bH = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < an {
		goto G
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = an + 1
G:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = m.G30
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto H
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
H:
	ap = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	bM = m.G5
	d = bM
	n = ap
	goto i
u:
	bz = m.G1
	bA = Fn4207(m, l3, l1+l2<<2, b+64, b+96, l2, P, bz+102489)
	a = m.M
	if bA < 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		w = af
		goto I
	}
	bB = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ag {
		goto J
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag + 1
J:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	w = ah
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		x = ai
		goto K
	}
	bD = m.G30
	aj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aj {
		goto L
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj + 1
L:
	ak = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	x = ak
K:
	if 1 < uint32(l2) {
		d = w
		n = x
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bF == 0 {
		bm = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		d = w
		n = x
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bG == 0 {
		bm = S
		goto w
	}
	d = w
	n = x
	goto i
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto u
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto v
j:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = C
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37])))
	aw = Fn4284(m, c, bX)
	a = m.M
	if !(0 <= aw) {
		e = 414
		goto a
	}
	if aw == 0 {
		goto O
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	ay = 415
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	p = Fn3987(m, b1, b+68, -2147483647)
	a = m.M
	if p == ax {
		e = ay
		goto a
	}
	az = 0
	Fn4028(m, p, az, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = ay
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	aC = 415
	if aB != 0 {
		e = aC
		goto a
	}
	C = aC
	D = p
	goto j
O:
	b2 = m.G5
	if d == b2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if b3&1 != 0 {
		goto P
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	aE = 418
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	q = Fn3987(m, b7, b+68, -2147483647)
	a = m.M
	if q == aD {
		e = aE
		goto a
	}
	aF = 0
	Fn4028(m, q, aF, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		e = aE
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	aI = 418
	if aH == 0 {
		C = aI
		D = q
		goto j
	}
	e = aI
	goto a
b:
	cM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	cN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a8 == 0 {
		goto Q
	}
	cO = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, V, a7, n)
	a = m.M
	a9 = cO
R:
	if 0 <= a9 {
		goto S
	}
	e = 424
	goto a
P:
	b8 = m.G35
	if j != b8 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G35
	if aJ != b9 {
		goto U
	}
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(cV, cW) == 0 {
		goto b
	}
f:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	a2 = 420
	cK = m.G25
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	u = Fn3987(m, cL, b+68, -2147483647)
	a = m.M
	if u == a1 {
		e = a2
		goto a
	}
	a3 = 0
	Fn4028(m, u, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		e = a2
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	a6 = 420
	if a5 == 0 {
		C = a6
		D = u
		goto j
	}
	e = a6
	goto a
c:
	if i == 0 {
		goto b
	}
	goto f
k:
	i = int32(uint32(B) >> 31)
	goto c
s:
	if t == 0 {
		goto b
	}
	if r&2 != 0 {
		goto V
	}
	a0 = t
W:
	B = a0
	goto k
X:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = cG - cH
	goto s
y:
	i = int32(uint32(aV) >> 31)
	goto c
d:
	if 0 <= h {
		i = h
		goto c
	}
	e = 419
	goto a
e:
	g = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if g != 0 {
		goto Y
	}
	e = 419
	goto a
T:
	cc = m.G36
	if j != cc {
		goto Z
	}
	if d == c {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G36
	if aK != cd {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != W {
		goto ab
	}
	s = int32(uint32(r) >> 3)
ac:
	if s == 0 {
		goto b
	}
	if s == 1 {
		goto X
	}
	aQ = s<<2 + 8
	Y = s
	Z = c + aQ
	aa = d + aQ
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = ce - cf
	if uint32(Y) < 2 {
		t = ab
		goto s
	}
	aR = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aR
		aa = aa + aR
		goto ad
	}
	t = ab
	goto s
U:
	ca = m.G36
	if aJ != ca {
		goto e
	}
	cb = Fn4285(m, d, c)
	a = m.M
	h = cb
	goto d
Z:
	cn = m.G17
	if j != cn {
		goto ae
	}
	if d == c {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G17
	if co != cp {
		goto e
	}
	aV = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aV != -1 {
		goto y
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto y
	}
	e = 419
	goto a
aa:
	cg = m.G35
	if aK != cg {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(l, base.F64_convert_i32_s(ch*(1-ac&3))) != 0 {
		goto f
	}
	goto b
ab:
	aL = 3
	X = r & aL
	aM = W & aL
	if !(uint32(X) <= uint32(aM)) {
		B = -1
		goto k
	}
	if !(uint32(aM) <= uint32(X)) {
		B = 1
		goto k
	}
	aN = 3
	aO = int32(uint32(r) >> (uint(aN) % 32))
	aP = (aO - int32(uint32(W)>>(uint(aN)%32))) * (1 - X)
	if aP != 0 {
		B = aP
		goto k
	}
	s = aO
	goto ac
af:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto ag
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	goto f
ag:
	aS = ac & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aS) {
		goto f
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto b
	}
ai:
	f = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if f != 0 {
		goto aj
	}
	e = 419
	goto a
ah:
	if aS == 0 {
		goto b
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto ai
aj:
	ci = m.G31
	if f == ci {
		goto z
	}
	cj = m.G30
	if f == cj {
		goto z
	}
	ck = m.G5
	if f != ck {
		goto ak
	}
z:
	cl = m.G31
	z = base.B2i32(f == cl)
al:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		h = z
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		h = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = z
	goto d
ak:
	cm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	z = cm
	goto al
ae:
	cr = m.G37
	if j != cr {
		goto am
	}
	if d == c {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G37
	if aW != cs {
		goto an
	}
	ct = Fn4286(m, d, c)
	a = m.M
	i = ct
	goto c
am:
	cw = m.G38
	if j != cw {
		goto e
	}
	if d == c {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G38
	if aX != cx {
		goto ao
	}
	cy = Fn4288(m, d, c)
	a = m.M
	i = cy
	goto c
an:
	cu = m.G38
	if aW != cu {
		goto e
	}
	cv = Fn4287(m, d, c)
	a = m.M
	i = cv
	goto c
ao:
	cz = m.G37
	if aX != cz {
		goto e
	}
	cA = Fn4289(m, d, c)
	a = m.M
	i = cA
	goto c
Y:
	cB = m.G31
	if g == cB {
		goto A
	}
	cC = m.G30
	if g == cC {
		goto A
	}
	cD = m.G5
	if g != cD {
		goto ap
	}
A:
	cE = m.G31
	A = base.B2i32(g == cE)
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		h = A
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		h = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = A
	goto d
ap:
	cF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	A = cF
	goto aq
V:
	a0 = 0 - t
	goto W
Q:
	cP = m.Env.PyObject_SetAttr(m, V, a7, n)
	a = m.M
	a9 = cP
	goto R
S:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		k = ba
		goto x
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	k = bc
	goto x
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bd, b, c, A, B, U, C, V, D, W, E, X, F, Y, G int32
	var Z, H, aa, I, ab, be, bf, bg, bh, ac, bi, bj, bk, bl, ad, bm int32
	var bn, bo, bp, ae, bq, br, bs, bt, af, bu, bv, bw, bx, ag, by, bz int32
	var bA, bB, ah, bC, bD, bE, bF, ai, bG, bH, bI, J, bJ, K, aj, L int32
	var ak, N, al, O, am, P, an, Q, ao, R, ap, S, aq, bK, bL, ar int32
	var bM, bN, bO, bP, as, bQ, bR, bS, bT, at, bU, bV, bW, bX, au, bY int32
	var bZ, b0, b1, av, b2, b3, b4, b5, aw, b6, b7, b8, b9, ax, ca, cb int32
	var d, cc, ay, az, cd, ce, cf, cg, aA, ch, f, aB, aC, g, aD, aE int32
	var h, aF, aG, i, aH, aI, j, aJ, aK, k, aL, aM, l, aN, aO, n int32
	var aP, aQ, ci, o, aR, cj, aS, ck, cl, aT, p, cm, cn, co, q, aU int32
	var aV, r, aW, aX, s, aY, aZ, t, a0, a1, u, a2, a3, v, a4, a5 int32
	var w, a6, a7, x, a8, a9, y, ba, bb, bc, e int32
	var z, cp, cq, cr, cs, ct int64
	_, _, _ = cc, cf, co
	T = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	c = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	if l3 == T {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 30144
	cc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	ay = d + 6181
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto O
	}
	az = 8
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, d+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if s == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if t == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if v == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if y == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	bc = m.G1
	Fn4407(m, bc+102088, 61, bc+2539)
	a = m.M
	e = 0
c:
	m.G0 = b + 160
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, p+122397, b+32)
	a = m.M
	goto d
a:
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto Q
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
Q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if g == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ci = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		e = ci
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = m.G5
	if 1073741823 < aR {
		e = cj
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	ck = m.G5
	if aS != 0 {
		e = ck
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cl = m.G5
	e = cl
	goto c
u:
	switch l2 + -2 {
	case 0:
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
		goto R
	default:
		goto L
	}
v:
	be = m.G1
	bf = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, A, be+102489)
	a = m.M
	if bf < 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg != 0 {
		goto S
	}
	bh = m.G61
	ac = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ac {
		goto T
	}
	bi = m.G61
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac + 1
T:
	bj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
S:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bk != 0 {
		goto U
	}
	bl = m.G61
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ad {
		goto V
	}
	bm = m.G61
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
V:
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
U:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		goto W
	}
	bp = m.G61
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ae {
		goto X
	}
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae + 1
X:
	br = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		goto Y
	}
	bt = m.G61
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto Z
	}
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
Z:
	bv = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bw != 0 {
		goto aa
	}
	bx = m.G61
	ag = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ag {
		goto ab
	}
	by = m.G61
	*(*int32)(unsafe.Add(a, uint32(by))) = ag + 1
ab:
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 0 {
		goto ac
	}
	bB = m.G61
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ah {
		goto ad
	}
	bC = m.G61
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah + 1
ad:
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE != 0 {
		goto ae
	}
	bF = m.G61
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ai {
		goto af
	}
	bG = m.G61
	*(*int32)(unsafe.Add(a, uint32(bG))) = ai + 1
af:
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
ae:
	if 1 < uint32(l2) {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bI == 0 {
		aT = l2
		goto D
	}
	J = l2 + 1
	if J == 2 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+J<<2)))
	if bJ == 0 {
		aT = J
		goto D
	}
	goto a
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto x
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto y
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto z
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	goto A
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	goto B
K:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	goto C
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 0 {
		goto aq
	}
	bL = m.G61
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ar {
		goto ar
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar + 1
ar:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO != 0 {
		goto as
	}
	bP = m.G61
	as = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < as {
		goto at
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as + 1
at:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
as:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		goto au
	}
	bT = m.G61
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < at {
		goto av
	}
	bU = m.G61
	*(*int32)(unsafe.Add(a, uint32(bU))) = at + 1
av:
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
au:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW != 0 {
		goto aw
	}
	bX = m.G61
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto ax
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
ax:
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto ay
	}
	b1 = m.G61
	av = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < av {
		goto az
	}
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b2))) = av + 1
az:
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
ay:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b4 != 0 {
		goto aA
	}
	b5 = m.G61
	aw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aw {
		goto aB
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw + 1
aB:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 0 {
		goto a
	}
	b9 = m.G61
	ax = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ax {
		goto aC
	}
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax + 1
aC:
	cb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto E
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto F
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto G
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto H
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto I
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto J
M:
	ay = d + 7131
	goto N
O:
	az = 2
	goto P
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bB, b, d, l, K, af, L, ag, bC, bD, N, ah, O, P, Q int32
	var ai, aj, R, S, ak, bE, al, am, bF, bG, T, an, U, ao, bH, ap int32
	var bI, bJ, aq, bK, ar, bL, as, n, at, bM, au, bN, av, o, aw, bO int32
	var ax, bP, ay, p, az, bQ, q, aA, r, aB, bR, aC, bS, aD, s, aE int32
	var bT, t, aF, u, aG, bU, aH, bV, aI, v, aJ, bW, aK, bX, aL, w int32
	var aM, bY, aN, bZ, aO, x, aP, b0, y, aQ, z, aR, aS, V, W, b1 int32
	var aT, aU, X, f, g, b2, b3, b4, b5, aV, A, h, B, b6, b7, b8 int32
	var C, D, aW, E, Y, Z, aX, b9, aY, aZ, F, ca, aa, cb, cc, cd int32
	var ce, G, cf, cg, ch, ci, a0, a1, a2, a3, c, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, cj, i, ck, cl, cm int32
	var cn, co, H, bk, bl, j, bm, bn, bo, bp, bq, br, k, ab, I, bs int32
	var bt, bu, ac, bv, cp, cq, cr, cs, ct, ad, J, bw, bx, by, bz, bA int32
	var e, cu, cv, cw, cx, cy, cz, cA, cB int64
	_, _, _, _, _ = b8, ca, ce, ch, ct
	ae = 0
	bB = m.G0
	b = bB - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	d = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	if l3 == ae {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 23216
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 30144
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+122397, b+16)
	a = m.M
a:
	ad = 0
r:
	J = *(*int32)(unsafe.Add(a, uint32(b+160+ad)))
	if J == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
d:
	by = ad + 4
	if by != 60 {
		ad = by
		goto r
	}
	bz = m.G1
	Fn5024(m, bz+23182, 248, bz+2153)
	a = m.M
	bA = 0
s:
	m.G0 = b + 224
	return bA
e:
	bv = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv + 23216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, bv+113406, b+48)
	a = m.M
	goto a
b:
	ab = 0
t:
	I = *(*int32)(unsafe.Add(a, uint32(b+160+ab)))
	if I == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	bu = ab + 4
	if bu != 60 {
		ab = bu
		goto t
	}
	bA = k
	goto s
k:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	k = br
	goto b
g:
	bm = m.G1
	Fn5024(m, bm+23182, 248, bm+2153)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		k = 0
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	bp = 0
	if bo != 0 {
		k = bp
		goto b
	}
	bq = j
	br = bp
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a9 + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bb + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bc + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
I:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	cj = m.G2
	i = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	H = Fn5250(m, ck, cj+3168, cl, c, cm, cn, co)
	a = m.M
	if H == bj {
		j = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		k = H
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		bq = c
		br = H
		goto k
	}
	k = H
	goto b
m:
	ci = *(*int32)(unsafe.Add(a, uint32(E)+152))
	a0 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if a0 != 0 {
		c = a0
		goto l
	}
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto g
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto g
h:
	if l2 != 2 {
		goto q
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 23216
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aa+113406, b)
	a = m.M
	goto a
i:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if bD&4 == 0 {
		goto J
	}
	N = l2 << 2
	ah = l1 + N
	O = b + 96 + N
	P = 0
K:
	Q = P << 2
	ai = *(*int32)(unsafe.Add(a, uint32(l3+16+Q)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if aj == 0 {
		goto L
	}
	R = b + 160 + N
	S = O + 4
	ak = aj
M:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bE == ai {
		goto N
	}
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if am != 0 {
		R = R + al
		S = S + al
		ak = am
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	bF = m.G1
	bG = Fn5241(m, ai, b+96, O, b+220, bF+23216)
	a = m.M
	switch bG + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto O
	}
n:
	ap = P + 1
	if ap != l {
		P = ap
		goto K
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aq != 0 {
		n = aq
		goto Q
	}
	bK = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ar {
		goto R
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar + 1
R:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	n = as
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if at != 0 {
		o = at
		goto S
	}
	bM = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < au {
		goto T
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	o = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aw != 0 {
		p = aw
		goto U
	}
	bO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ax {
		goto V
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	p = ay
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if az != 0 {
		r = az
		goto W
	}
	bQ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[61])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	r = q
W:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aB != 0 {
		s = aB
		goto Y
	}
	bR = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aC {
		goto Z
	}
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC + 1
Z:
	aD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	s = aD
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aE != 0 {
		u = aE
		goto aa
	}
	bT = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	u = t
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aG != 0 {
		v = aG
		goto ac
	}
	bU = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aH {
		goto ad
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH + 1
ad:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aI
	v = aI
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aJ != 0 {
		w = aJ
		goto ae
	}
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto af
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
af:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aL
	w = aL
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aM != 0 {
		x = aM
		goto ag
	}
	bY = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aN {
		goto ah
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aO
	x = aO
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aP != 0 {
		z = aP
		goto ai
	}
	b0 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[63])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = y
	z = y
ai:
	if 1 < l2 {
		goto o
	}
	aR = (2 - l2) & 3
	if aR == 0 {
		X = l2
		goto ak
	}
	aS = aR
	V = l2
	W = b + 160 + l2<<2
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b1 == 0 {
		h = V
		goto c
	}
	aT = V + 1
	aU = aS + -1
	if aU != 0 {
		aS = aU
		V = aT
		W = W + 4
		goto al
	}
	X = aT
ak:
	if uint32(l2+1) < 3 {
		goto o
	}
	f = X
	g = b + 160 + X<<2
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2 == 0 {
		h = f
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b3 == 0 {
		goto an
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b4 == 0 {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b5 == 0 {
		goto ap
	}
	aV = f + 4
	if aV != 2 {
		f = aV
		g = g + 16
		goto am
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A != 0 {
		goto aq
	}
	ac = b + 96 | 8
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	goto j
J:
	bI = m.G1
	bJ = Fn5242(m, l3, b+96, b+160, l2, l, bI+23216, 1)
	a = m.M
	if bJ < 0 {
		goto a
	}
	goto P
O:
	U = *(*int32)(unsafe.Add(a, uint32(ah+Q)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
at:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b+160+bH<<2))) = U
	goto n
N:
	T = *(*int32)(unsafe.Add(a, uint32(ah+Q)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
au:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto n
aq:
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if C != 0 {
		goto av
	}
	ac = b + 96 | 12
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B + 23216
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + 30144
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, B+122397, b+64)
	a = m.M
	goto a
ap:
	h = f + 3
	goto c
ao:
	h = f + 2
	goto c
an:
	h = f + 1
	goto c
av:
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if D == 0 {
		ac = b + 112
		goto e
	}
	aW = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[65])))
	if aX < 1 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b9 != 72 {
		goto m
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[65]))) = aZ
	F = *(*int32)(unsafe.Add(a, uint32(aY+924980+aZ<<2)+2008))
	base.MemoryFill(m, F, int32(0), int32(72))
	ca = m.Env.PyObject_Init(m, F, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
	goto l
}
func Fn6185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ah, bD, T, U, ai, V, aj, W, bE, bF, ak, bG, al, bH int32
	var am, X, bI, I, bJ, bK, bL, J, an, ao, K, ap, Y, Z, aq, bM int32
	var ar, bN, bO, A, bP, as, at, au, bQ, bR, bS, L, av, aw, ax, k int32
	var bT, bU, bV, ay, az, aa, N, B, bW, ab, r, bX, aA, ac, aB, ad int32
	var aC, bY, s, t, u, bZ, aD, b0, aE, b1, b2, f, b3, aF, b4, aG int32
	var b5, b6, l, aH, aI, b7, b8, C, b9, ca, cb, cc, D, cd, ce, aJ int32
	var aK, cf, cg, ch, ci, cj, v, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, ck, aX, cl, cm, cn, co, cp, O, aY, aZ, a0, cq, a1 int32
	var cr, cs, d, ct, cu, cv, cw, a2, cx, cy, a3, a4, i, E, ae, c int32
	var h, a5, a6, F, e, a7, cz, cA, cB, cC, a8, a9, cD, af, ba, cE int32
	var cF, g, bb, bc, bd, cG, cH, cI, be, cJ, bf, cK, ag, cL, bg, cM int32
	var bh, bi, bj, bk, cN, cO, P, bl, bm, Q, G, bn, bo, bp, bq, n int32
	var o, p, q, br, w, x, y, z, bs, bt, bu, bv, bw, bx, j, R int32
	var by, bz, S, bA, bB, H int32
	var cP int64
	_, _, _ = bL, bP, bS
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	cP = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	if l3 == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 78854
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	as = A + 6181
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto M
	}
	at = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto O
	}
	au = A + 30144
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, A+122397, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	ax = m.G1
	Fn6074(m, ax+78837, 28, ax+1616)
	a = m.M
	H = 0
e:
	m.G0 = b + 96
	return H
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		H = j
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		H = j
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		H = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = j
	goto e
f:
	if y == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if z == 0 {
		j = w
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		j = w
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = w
	goto b
a:
	br = m.G1
	Fn6074(m, br+78837, q, br+1616)
	a = m.M
	w = 0
	x = n
	y = o
	z = p
	goto f
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ab = bW
Q:
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r == 0 {
		goto R
	}
	bX = m.G5
	if r != bX {
		goto S
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aA != 0 {
		ab = aA
		goto Q
	}
	ac = 0
	s = ac
	t = ac
	u = ac
T:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aE == 0 {
		goto U
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, N, aD)
	a = m.M
	f = b1
V:
	if f != 0 {
		goto W
	}
	aT = 33
X:
	aU = 0
	aV = aT
Y:
	Fn6052(m, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if aW == 0 {
		aX = 0
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = ck
Z:
	cl = m.G54
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.G4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn6111(m, aX, co, cm)
	a = m.M
	if cp == 0 {
		goto aa
	}
	O = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = aY
	if O == aY {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	cq = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < a1 {
		goto ab
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = a1 + 1
ab:
	Fn6187(m, B, t, s, u)
	a = m.M
	cs = m.G5
	d = cs
g:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[69])))
	cv = m.Env.PyObject_GetOptionalAttr(m, N, cu, b+72)
	a = m.M
	if cv != 0 {
		goto ac
	}
	cw = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a2 {
		goto ad
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2 + 1
ad:
	cy = m.G5
	i = cy
ae:
	E = 39
	ae = 0
	c = m.Env.PyList_New(m, ae)
	a = m.M
	if c == ae {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		Q = ae
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	if F == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ah:
	cz = m.G31
	if e == cz {
		goto x
	}
	cA = m.G30
	if e == cA {
		goto x
	}
	cB = m.G5
	if e != cB {
		goto ai
	}
x:
	cC = m.G31
	a9 = base.B2i32(e == cC)
aj:
	if a9 == 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cD <= af {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cE+af<<2))) = e
y:
	g = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
am:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	cG = m.G31
	if g == cG {
		goto p
	}
	cH = m.G30
	if g == cH {
		goto p
	}
	cI = m.G5
	if g == cI {
		goto p
	}
	be = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= be {
		bf = be
		goto A
	}
an:
	Q = g
n:
	Fn6052(m, Q)
	a = m.M
	G = h
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if G == 0 {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = d
	o = f
	p = i
	q = E
	goto a
q:
	bT = m.G5
	if k == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G17
	if bU != bV {
		goto ap
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		j = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
	j = k
	goto b
t:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto C
	case 1:
		goto aq
	default:
		goto J
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
u:
	W = 0
	bE = m.G1
	bF = Fn6186(m, l3, l1+l2<<2, b+72, W, b+88, l2, T, bE+78854, W)
	a = m.M
	if bF < W {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak != 0 {
		X = ak
		goto ar
	}
	bG = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < al {
		goto as
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = al + 1
as:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	X = am
ar:
	if l2 != 0 {
		k = X
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bI != 0 {
		k = X
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 78854
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122975
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, I+122397, b+48)
	a = m.M
	goto h
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto u
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto v
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Y != 0 {
		k = Y
		goto q
	}
	bM = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ar {
		goto aw
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ar + 1
aw:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto w
aq:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Y = K
	goto C
K:
	as = A + 7131
	goto L
M:
	at = 1
	goto N
O:
	au = A + 122975
	goto P
ap:
	az = m.Env.PyObject_Str(m, k)
	a = m.M
	if az != 0 {
		j = az
		goto b
	}
	aa = 0
	n = aa
	o = aa
	p = aa
	q = 30
	goto a
S:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
az:
	bY = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	t = ad
	u = bY
	goto T
U:
	b2 = m.Env.PyObject_GetAttr(m, N, aD)
	a = m.M
	f = b2
	goto V
aa:
	Fn6187(m, B, t, s, u)
	a = m.M
	a4 = 0
	n = a4
	o = f
	p = a4
	q = aV
	goto a
W:
	b3 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[70])))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aG == 0 {
		goto aA
	}
	b5 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	l = b5
aB:
	aH = 34
	if l == 0 {
		aT = aH
		goto X
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = m.G9
	b8 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[71])))
	if aI == b7 {
		goto aC
	}
	b9 = m.G28
	if aI != b9 {
		goto aD
	}
aC:
	ca = m.Env.PyDict_GetItemRef(m, l, C, b+72)
	a = m.M
	if ca != 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&4 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if D == 0 {
		goto c
	}
	cd = m.G54
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetObject(m, ce, D)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = cf
D:
	if v == 0 {
		aU = l
		aV = aH
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if t == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if u == 0 {
		d = v
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		d = v
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		d = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = v
	goto g
aA:
	b6 = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	l = b6
	goto aB
aD:
	cj = m.Env.PyObject_GetItem(m, l, C)
	a = m.M
	v = cj
	goto D
c:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = ci
	goto D
aE:
	cg = m.G54
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetObject(m, ch, C)
	a = m.M
	goto c
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		i = a3
		goto ae
	}
	n = d
	o = f
	p = 0
	q = 38
	goto a
ai:
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a8 < 0 {
		Q = e
		goto n
	}
	a9 = a8
	goto aj
ak:
	cF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cF != 0 {
		Q = e
		goto n
	}
	goto y
A:
	if bf == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < cK {
		goto aF
	}
	cL = m.Env.PyList_Append(m, c, g)
	a = m.M
	if cL != 0 {
		goto an
	}
F:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[72])))
	P = m.Env.PyUnicode_Join(m, cO, c)
	a = m.M
	if P != 0 {
		goto aG
	}
	G = 0
	goto ao
p:
	cJ = m.G31
	bf = base.B2i32(g == cJ)
	goto A
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag + 1
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+ag<<2))) = g
	goto F
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		w = P
		x = d
		y = f
		z = i
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		w = P
		x = d
		y = f
		z = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = P
	x = d
	y = f
	z = i
	goto f
}
func Fn7132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, bC, b, f, bD, bE, U, bF, bG, bH, E, V, bI, W, X, bJ int32
	var F, bK, q, Y, Z, bL, bM, bN, aa, h, bO, bP, G, H, ab, ac int32
	var ad, ae, r, k, af, ag, ah, s, ai, aj, ak, al, am, an, ao, ap int32
	var I, aq, ar, J, as, bQ, at, y, au, av, c, aw, bR, d, z, bS int32
	var bT, A, ax, ay, bU, az, bV, aA, aB, bW, bX, bY, bZ, aC, aD, b0 int32
	var aE, aF, b1, aG, b2, aH, b3, aI, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, K, ce, aJ, cf, aK, aL, aM, cg, aN, aO, ch, ci, aP, cj int32
	var aQ, aR, ck, cl, aS, cm, aT, aU, t, l, cn, co, aV, aW, cp, aX int32
	var cq, aY, cr, aZ, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, g, j int32
	var L, a0, a1, a2, cC, N, cD, u, a3, a4, cE, cF, cG, a5, i, cH int32
	var cI, O, P, a6, a7, a8, a9, v, n, ba, bb, bc, w, bd, be, bf int32
	var bg, bh, bi, bj, bk, Q, bl, bm, R, bn, cJ, x, B, bo, bp, cK int32
	var bq, br, bs, bt, C, bu, bv, cL, cM, bw, bx, by, e, cN, bz, cO int32
	var D, o int32
	var cP, cQ, bA, S, cR, bB, T, cS float64
	_, _ = cc, cA
	p = 0
	bC = m.G0
	b = bC - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bD {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		o = p
	}
d:
	m.G0 = b + 48
	return o
t:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = x
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	o = D
	goto d
i:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = cO
	goto d
a:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cN == 0 {
		goto N
	}
	Fn7095(m, 1)
	a = m.M
	bz = m.G1
	Fn6832(m, bz+10038, e, bz+1435)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto i
O:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[75])))
	bw = m.Env.X_PyObject_GC_New(m, cM)
	a = m.M
	if bw != 0 {
		D = bw
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		o = p
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		o = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = p
	goto d
P:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto i
f:
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		x = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = cJ
Q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cK = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[76])))
	if bq == 0 {
		goto O
	}
	br = m.G1
	bs = bq + -1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(br+937076+bs<<2+2488)))
	m.Env.X_Py_NewReference(m, bt)
	a = m.M
	D = bt
	goto t
c:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	a2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	N = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[77])))
	cD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cC, N, cD)
	a = m.M
	if u == 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		i = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
	i = u
v:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G43
	if cH == cI {
		goto S
	}
	v = i
	n = 0
	ba = b + 40
	bb = -2147483648
T:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	w = Fn6824(m, v, ba, bb)
	a = m.M
	if n == bc {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bh = 280
	if w == 0 {
		e = bh
		goto a
	}
	bi = Fn7091(m, l0, w, b+44)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if bi == 1 {
		goto P
	}
	if bi != 0 {
		e = bh
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
b:
	if g != 0 {
		j = g
		goto c
	}
	e = 279
	goto a
U:
	cB = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	g = cB
	goto b
m:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if aV == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto g
	}
	cp = m.G41
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cp != aX {
		g = aX
		goto b
	}
	cq = m.G41
	aY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aY {
		goto g
	}
	cr = m.G41
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aZ
	if aZ != 0 {
		goto g
	}
	cs = m.G41
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15659
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, cx+122758, b+16)
	a = m.M
	e = 279
	goto a
n:
	cS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(T, cS))
	a = m.M
	g = co
	goto b
V:
	T = base.F64_convert_i32_s(aT)
	goto n
W:
	bB = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bB, float64(-1)) != 0 {
		T = bB
		goto n
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		T = float64(-1)
		goto n
	}
	e = 279
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	j = l
	goto c
X:
	cd = m.G36
	if aw != cd {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G36
	if K != ce {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = cf * (1 - aJ&3)
	if aK != 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aL {
		j = d
		goto c
	}
	t = aL
	l = d
	goto e
ab:
	bU = m.G36
	if z != bU {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(az) {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = bV * (1 - az&3)
	if aA != 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		j = c
		goto c
	}
	t = aB
	l = c
	goto e
af:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
y:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		at = J
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = bQ
ag:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	if y == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aw != bR {
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G35
	if z != bS {
		goto ab
	}
	cP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bT = m.Env.PyFloat_FromDouble(m, base.F64_add(cP, cQ))
	a = m.M
	g = bT
	goto b
z:
	X = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, F, bK)
	a = m.M
	if q == 0 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		h = q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
	h = q
A:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = m.G43
	if bO == bP {
		goto ai
	}
	r = h
	k = 0
	af = b + 40
	ag = -2147483648
aj:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	s = Fn6824(m, r, af, ag)
	a = m.M
	if k == ah {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = 277
	if s == 0 {
		e = am
		goto a
	}
	an = Fn7091(m, l0, s, b+44)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto C
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if an == 1 {
		goto af
	}
	if an != 0 {
		e = am
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto D
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	if ar != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto y
M:
	if l2 != 0 {
		goto z
	}
	e = 281
	goto a
L:
	if l2 != 0 {
		goto f
	}
	e = 280
	goto a
K:
	if l2 != 0 {
		goto y
	}
	e = 277
	goto a
J:
	bE = m.G5
	if l2 == bE {
		goto ak
	}
	U = 274
	if l2 == 0 {
		e = U
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+34095)
	a = m.M
	e = U
	goto a
ak:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		W = E
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = bI
al:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	goto z
ah:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto E
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, Z, bM)
	a = m.M
	if bN != 0 {
		goto am
	}
	e = 277
	goto a
E:
	aa = Fn6835(m, F)
	a = m.M
	if aa != 0 {
		h = aa
		goto A
	}
	e = 277
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ai:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto F
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	r = G
	k = H
	af = b + 36
	ag = 1
	goto aj
ac:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bY&1 == 0 {
		goto r
	}
	bZ = m.G35
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+48))
	if aC == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto r
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b0
	goto b
s:
	cR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(S, cR))
	a = m.M
	g = bX
	goto b
ae:
	S = base.F64_convert_i32_s(aA)
	goto s
ad:
	bA = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bA, float64(-1)) != 0 {
		S = bA
		goto s
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		S = float64(-1)
		goto s
	}
	e = 279
	goto a
r:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aE == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		goto h
	}
	b1 = m.G41
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b1 != aG {
		g = aG
		goto b
	}
	b2 = m.G41
	aH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aH {
		goto h
	}
	b3 = m.G41
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aI
	if aI != 0 {
		goto h
	}
	b4 = m.G41
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15659
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+122758, b)
	a = m.M
	e = 279
	goto a
Y:
	cl = m.G35
	if K != cl {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aS) {
		goto W
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = cm * (1 - aS&3)
	if aT != 0 {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aU {
		j = d
		goto c
	}
	t = aU
	l = d
	goto e
G:
	cj = m.G36
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+48))
	if aQ == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto m
	}
	ck = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = ck
	goto b
Z:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ci&1 == 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aP {
		j = c
		goto c
	}
	t = aP
	l = c
	goto e
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aM) {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cg * (1 - aM&3)
	if aN != 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO < 1073741824 {
		t = aO
		l = c
		goto e
	}
	j = c
	goto c
ap:
	ch = m.Env.PyLong_FromSsize_t(m, aN+aK)
	a = m.M
	g = ch
	goto b
R:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto H
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a4, cF)
	a = m.M
	if cG != 0 {
		goto aq
	}
	e = 280
	goto a
H:
	a5 = Fn6835(m, N)
	a = m.M
	if a5 != 0 {
		i = a5
		goto v
	}
	e = 280
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
S:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	v = O
	n = P
	ba = b + 36
	bb = 1
	goto T
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, c, bR, e, bS, al, bT, bU, bV, n, am, an, bW, X, bX, A int32
	var ao, ap, bY, bZ, b0, aq, h, b1, ar, b2, as, b3, b4, s, at, au int32
	var b5, b6, av, aw, ax, ay, az, aA, b7, Y, b8, B, aB, aC, b9, ca int32
	var cb, aD, i, cc, aE, cd, aF, ce, cf, j, aG, aH, cg, ch, Z, aa int32
	var aI, aJ, aK, aL, aM, t, C, aN, ci, cj, ck, p, aO, aP, aQ, aR int32
	var cl, cm, cn, co, aS, aT, u, aU, aV, cp, cq, g, aW, aX, cr, cs int32
	var aY, aZ, a0, ct, ab, L, a1, o, v, a2, a3, cu, cv, a4, d, a5 int32
	var a6, ac, cw, cx, cy, cz, a7, a8, q, a9, ad, ba, f, cA, cB, bb int32
	var bc, bd, cC, ae, N, be, O, k, af, bf, cD, bg, ag, bh, cE, bi int32
	var bj, cF, cG, bk, l, cH, cI, cJ, cK, cL, ah, bl, bm, bn, bo, r int32
	var ai, cM, bp, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, D int32
	var w, cZ, c0, E, bq, br, c1, c2, F, bs, bt, P, aj, bu, bv, bw int32
	var c3, c4, Q, c5, c6, G, ak, bx, by, bz, bA, R, S, T, bB, bC int32
	var bD, bE, U, V, W, bF, bG, bH, bI, bJ, x, y, bK, H, z, I int32
	var bL, bM, J, K, bN, bO, b, c7, bP int32
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bR != 0 {
		goto L
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = m.G5
	if l2 == bS {
		goto M
	}
	al = 277
	if l2 == 0 {
		b = al
		goto a
	}
	bT = m.G1
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+77816)
	a = m.M
	b = al
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c7 == 0 {
		goto N
	}
	bP = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, bP+65556, b, bP+1407)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
L:
	m.G0 = c + 16
	return 0
M:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
O:
	an = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[78])))
	X = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[79])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if A == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		h = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
	h = A
i:
	b1 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[80])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if as == 0 {
		goto Q
	}
	b3 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	s = b3
R:
	if s != 0 {
		goto S
	}
	U = n
	V = 278
	W = h
T:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bF {
		x = V
		y = W
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if bG != 0 {
		x = V
		y = W
		goto b
	}
	bH = U
	bI = V
	bJ = W
U:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	x = bI
	y = bJ
b:
	bK = 0
	if y == bK {
		b = x
		goto a
	}
	H = x
	z = y
	I = bK
d:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if I == 0 {
		b = H
		goto a
	}
	J = H
	K = I
k:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		b = J
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	b = J
	goto a
l:
	U = bD
	V = bE
	W = 0
	goto T
m:
	bD = n
	bE = 278
	goto l
P:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto V
	}
	bY = m.G11
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, ap, bZ)
	a = m.M
	if b0 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aq = Fn7960(m, X)
	a = m.M
	if aq == 0 {
		goto m
	}
	h = aq
	goto i
Q:
	b4 = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	s = b4
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	av = m.Env.PyObject_VectorcallMethod(m, b6, c+4, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if av == 0 {
		b = 278
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	aA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[78])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[82])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b7, Y, b8)
	a = m.M
	if B == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		i = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
	i = B
q:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[83])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto X
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	j = ce
Y:
	if j != 0 {
		goto Z
	}
	bD = i
	bE = 279
	goto l
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto r
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aC, ca)
	a = m.M
	if cb != 0 {
		goto aa
	}
	b = 279
	goto a
r:
	aD = Fn7960(m, Y)
	a = m.M
	if aD != 0 {
		i = aD
		goto q
	}
	b = 279
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
X:
	cf = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	j = cf
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G43
	if cg == ch {
		goto ab
	}
	aM = c + 8
	t = 0
	C = j
	aN = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	p = Fn7949(m, C, aM, aN)
	a = m.M
	if t == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if p != 0 {
		goto ad
	}
	b = 279
	goto a
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = c + 4
	t = aa
	C = Z
	aN = 3
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	cl = m.G31
	if p == cl {
		goto v
	}
	cm = m.G30
	if p == cm {
		goto v
	}
	cn = m.G5
	if p != cn {
		goto ag
	}
v:
	co = m.G31
	aT = base.B2i32(p == co)
ah:
	if aT == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
ai:
	aV = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	g = m.Env.PyObject_VectorcallMethod(m, cq, c+4, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if g != 0 {
		goto aj
	}
	b = 281
	goto a
ag:
	aS = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ah
	}
	b = 280
	goto a
y:
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		x = S
		y = T
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		x = S
		y = T
		goto b
	}
	bH = R
	bI = S
	bJ = T
	goto U
z:
	R = bz
	S = bA
	T = 0
	goto y
w:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4
	Q = 288
	c5 = m.G57
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	G = Fn7949(m, c6, c+8, -2147483647)
	a = m.M
	if G == bw {
		b = Q
		goto a
	}
	ak = 0
	Fn7992(m, G, ak, ak, ak)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		b = Q
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	b = Q
	goto a
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G36
	if cr != cs {
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY <= 1073741823 {
		goto al
	}
	o = g
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 + 1
am:
	a3 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	a4 = 0
	d = m.Env.PyObject_VectorcallMethod(m, cv, c+4, int32(-2147483646), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	ac = 281
	if d == 0 {
		H = ac
		z = o
		I = a4
		goto d
	}
	cw = m.G31
	if d == cw {
		goto B
	}
	cx = m.G30
	if d == cx {
		goto B
	}
	cy = m.G5
	if d != cy {
		goto an
	}
B:
	cz = m.G31
	a8 = base.B2i32(d == cz)
ao:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 != 0 {
		goto ap
	}
	if 1073741823 < q {
		goto C
	}
	a9 = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ad = 0
	ba = m.Env.PyLong_FromLong(m, ad)
	a = m.M
	if ba == ad {
		H = ac
		z = o
		I = ad
		goto d
	}
	f = ba
c:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = m.G36
	if cA != cB {
		goto aq
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb <= 1073741823 {
		goto ar
	}
	O = f
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k != 0 {
		goto as
	}
	b = 282
	goto a
D:
	if 1073741823 < ab {
		o = L
		goto f
	}
	a1 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		o = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = L
	goto f
ak:
	a0 = m.Env.PyNumber_Long(m, g)
	a = m.M
	if a0 != 0 {
		goto at
	}
	bz = g
	bA = 281
	goto z
al:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	ab = aZ
	L = g
	goto D
at:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ct
	L = a0
	goto D
an:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto ao
	}
	H = ac
	z = o
	I = d
	goto d
ap:
	if 1073741823 < q {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto c
E:
	if 1073741823 < ae {
		O = N
		goto g
	}
	be = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		O = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	O = N
	goto g
aq:
	bd = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bd != 0 {
		goto au
	}
	R = f
	S = 281
	T = o
	goto y
ar:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	ae = bc
	N = f
	goto E
au:
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cC
	N = bd
	goto E
as:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		bg = af
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = cD
av:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bg
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		bi = ag
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = cE
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bi
	bj = 282
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[89])))
	bk = 0
	l = m.Env.PyObject_RichCompare(m, k, cG, bk)
	a = m.M
	if l == bk {
		J = bj
		K = k
		goto k
	}
	cH = m.G31
	if l == cH {
		goto F
	}
	cI = m.G30
	if l == cI {
		goto F
	}
	cJ = m.G5
	if l != cJ {
		goto ax
	}
F:
	cK = m.G31
	ah = base.B2i32(l == cK)
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ah < 0 {
		J = bj
		K = k
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if ah == 0 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cM = m.G17
	if ai != cM {
		goto az
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		w = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bp + 1
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	D = cN
h:
	if D != 0 {
		w = D
		goto I
	}
	b = 285
	goto a
ax:
	cL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	ah = cL
	goto ay
I:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[90])))
	E = m.Env.PyUnicode_Concat(m, c0, w)
	a = m.M
	if E != 0 {
		goto aA
	}
	bz = w
	bA = 284
	goto z
az:
	cO = m.G36
	if ai == cO {
		cP = m.G36
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		D = cR
		goto h
	}
	cS = m.G35
	if ai == cS {
		cT = m.G35
		cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
		cV = m.T0[cU].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		D = cV
		goto h
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[91])))
	cY = m.Env.PyObject_Format(m, r, cX)
	a = m.M
	D = cY
	goto h
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	c1 = m.G57
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	F = Fn7949(m, c2, c+8, -2147483647)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	P = 283
	if F == 0 {
		b = P
		goto a
	}
	aj = 0
	Fn7992(m, F, aj, aj, aj)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		b = P
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		b = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = P
	goto a
}
func Fn9259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bK, b, bL, P, Q, am, R, bM, bN, n, B, bO, bP, bQ, C int32
	var an, c, S, ao, bR, T, bS, t, ap, D, bT, bU, bV, aq, ar, as int32
	var bW, bX, bY, U, at, u, bZ, b0, au, av, aw, V, b1, b2, ax, b3 int32
	var b4, v, W, ay, az, aA, E, b5, X, o, b6, aB, Y, aC, Z, aD int32
	var b7, r, e, f, aE, aF, b8, aa, b9, w, aG, aH, ca, cb, cc, aI int32
	var g, cd, aJ, ce, aK, cf, cg, h, aL, aM, aN, ch, ab, ci, x, aO int32
	var aP, cj, ck, cl, aQ, i, cm, aR, cn, aS, co, cp, s, aT, aU, aV int32
	var cq, cr, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, cs, ba, ct, cu, ac, F, bb, bc, bd, p, be, bf, bg, bh, bi int32
	var bj, cv, G, q, k, cw, bk, cx, cy, cz, cA, cB, ad, bl, bm, ae int32
	var cC, bn, af, bo, cD, cE, ag, ah, ai, cF, H, cG, cH, z, aj, bp int32
	var bq, d, br, I, bs, bt, bu, bv, bw, bx, l, J, by, bz, bA, bB int32
	var j, K, bC, bD, L, bE, bF, bG, ak, bH, N, O, bI, bJ, A int32
	var cI int64
	_, _ = bQ, bV
	al = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bL = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == al {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+122397, b)
	a = m.M
c:
	at = m.G1
	Fn8947(m, at+8655, 91, at+918)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
t:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = O
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = O
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bG = m.G1
	Fn8947(m, bG+8655, j, bG+918)
	a = m.M
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == ak {
		A = ak
		goto e
	}
	N = bH
	O = ak
	goto t
u:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[93])))
	au = m.Env.PyObject_HasAttrWithError(m, u, b0)
	a = m.M
	if au != -1 {
		goto N
	}
	l = 92
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		j = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		j = l
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		j = l
		goto a
	}
	bA = J
	bB = l
O:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	j = bB
	goto a
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, as, bX)
	a = m.M
	if bY != 0 {
		goto Q
	}
	j = 92
	goto a
R:
	if n == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[95])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if t == S {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	u = t
	goto u
r:
	if l2 != 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto k
s:
	R = 0
	bM = m.G1
	bN = Fn9245(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bM+8675, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN < R {
		goto R
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 8675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+122397, b+32)
	a = m.M
	goto c
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
v:
	U = Fn8967(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		u = U
		goto u
	}
	j = 92
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if au != 0 {
		goto V
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ax = 93
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	v = Fn8957(m, b4, b+68, -2147483647, V)
	a = m.M
	if v == V {
		j = ax
		goto a
	}
	W = 0
	Fn8996(m, v, W, W, W)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		j = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	aA = 93
	if az == 0 {
		bA = v
		bB = aA
		goto O
	}
	j = aA
	goto a
V:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = b5
W:
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		goto X
	}
	b6 = m.G5
	if o != b6 {
		goto Y
	}
X:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aB != 0 {
		X = aB
		goto W
	}
	Y = 0
	r = Y
	e = Y
	f = Y
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aa:
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[94])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b8, aa, b9)
	a = m.M
	if w == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
x:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[97])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto ac
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cf
ad:
	if h == 0 {
		bd = g
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ab, ci)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	i = x
A:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto af
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	s = co
ag:
	if s == 0 {
		F = i
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aV = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if y == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cs = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ba {
		goto ai
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = ba + 1
ai:
	cu = m.G5
	N = c
	O = cu
	goto t
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ak:
	b7 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	e = Z
	f = b7
	goto Z
d:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cv = m.G67
	G = 96
	if bj == 0 {
		d = G
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if bk&67108864 == 0 {
		goto al
	}
	cx = Fn8965(m, q, k)
	a = m.M
	ag = cx
H:
	if ag == 0 {
		d = G
		goto b
	}
o:
	ah = m.G1
	Fn8947(m, ah+8655, 96, ah+918)
	a = m.M
	Fn8948(m, E, b+92, b+84, b+88)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = 98
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = Fn8957(m, cH, b+68, -2147483647, ai)
	a = m.M
	if z == ai {
		d = H
		goto b
	}
	aj = 0
	Fn8996(m, z, aj, aj, aj)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = H
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		d = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = H
b:
	br = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	if I == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		l = d
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto f
g:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if p == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	p = bd
	goto g
J:
	bd = 0
	goto y
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aH, cb)
	a = m.M
	if cc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn8967(m, aa)
	a = m.M
	if aI == 0 {
		goto J
	}
	g = aI
	goto x
ac:
	cg = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cg
	goto ad
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		p = F
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = F
	goto g
K:
	F = 0
	goto B
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto an
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aQ = Fn8967(m, ab)
	a = m.M
	if aQ == 0 {
		goto K
	}
	i = aQ
	goto A
af:
	cp = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	s = cp
	goto ag
ah:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto d
al:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto h
	}
	if -1 < bk {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ad == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bl < 1 {
		d = G
		goto b
	}
	bm = bl
	ae = ad + 16
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == k {
		goto o
	}
	bn = bm + -1
	if bn == 0 {
		d = G
		goto b
	}
	bm = bn
	ae = ae + 4
	goto ap
h:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ag = cE
	goto H
ao:
	af = q
aq:
	if af == 0 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if bo != k {
		af = bo
		goto aq
	}
	goto o
ar:
	cD = m.G14
	ag = base.B2i32(k == cD)
	goto H
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, K, bv, u, ad, L, ae, N, af, O, ag, P, ah, Q, bw int32
	var bx, R, ai, S, aj, T, ak, U, al, v, by, bz, bA, V, bB, bC int32
	var am, an, W, ao, X, bD, ap, aq, Y, j, k, bE, bF, bG, bH, ar int32
	var as, at, bI, bJ, bK, w, bL, Z, bM, q, au, av, bN, bO, bP, aw int32
	var f, bQ, ax, bR, ay, bS, bT, g, x, az, bU, bV, aa, ab, aA, aB int32
	var aC, aD, l, r, aE, aF, aG, c, aH, aI, aJ, aK, bW, aL, bX, aM int32
	var bY, bZ, e, b0, b1, b2, b3, aN, aO, aP, aQ, aR, aS, aT, b4, aU int32
	var b5, aV, b6, b7, i, b8, aW, aX, b9, aY, ca, aZ, cb, cc, d, cd int32
	var ce, a0, y, a1, cf, cg, ch, ci, z, a2, a3, a4, a5, a6, a7, n int32
	var o, a8, a9, p, ba, cj, A, ac, bb, h, B, bc, bd, C, be, bf int32
	var D, bg, bh, E, bi, bj, s, F, ck, cl, cm, G, bk, bl, H, bm int32
	var bn, I, bo, bp, J, bq, br, bs, t int32
	var bt, cn, co int64
	_, _ = bA, cm
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	K = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	if l3 == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto s
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 48806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, v+122397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bs = m.G1
	Fn8947(m, bs+48772, 851, bs+918)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 48806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+122397, b+32)
	a = m.M
	goto c
L:
	s = k + 2
	goto a
M:
	s = k + 3
	goto a
f:
	at = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	Z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, Z, bM)
	a = m.M
	if q == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		f = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	f = q
w:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto O
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	g = bS
P:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < x {
		goto x
	}
	az = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G43
	if bU == bV {
		goto R
	}
	l = 0
	r = g
	aE = b + 80 | 4
	aF = -2147483644
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aG = 0
	c = Fn8957(m, r, aE, aF, aG)
	a = m.M
	if l == aG {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if c == 0 {
		goto o
	}
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[106])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto T
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	e = bY
U:
	if e != 0 {
		goto V
	}
	p = 853
b:
	ba = m.G1
	Fn8947(m, ba+48772, p, ba+918)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	ac = cj
W:
	if 1073741823 < ac {
		h = A
		goto g
	}
	bb = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = h
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		t = h
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = h
	goto e
z:
	am = 0
	an = (am - l2) & 3
	if an == am {
		Y = l2
		goto X
	}
	W = b + 64 + l2<<2
	ao = an
	X = l2
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if bD == 0 {
		s = X
		goto a
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		W = W + 4
		ao = aq
		X = ap
		goto Y
	}
	Y = ap
X:
	if uint32(l2+-1) < 3 {
		goto f
	}
	j = b + 64 + Y<<2
	k = Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if bE == 0 {
		s = k
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bF != 0 {
		goto aa
	}
	s = k + 1
	goto a
I:
	V = 0
	bB = m.G1
	bC = Fn9245(m, l3, ad, b+80, V, b+64, l2, u, bB+48806, V)
	a = m.M
	if bC < V {
		goto c
	}
	goto z
s:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = 0
	bw = m.G1
	bx = Fn9245(m, l3, ad, b+80, Q, b+64, l2, u, bw+48806, Q)
	a = m.M
	if bx < Q {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto z
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto v
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bG == 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bH == 0 {
		goto M
	}
	ar = 4
	as = k + ar
	if as != ar {
		j = j + 16
		k = as
		goto Z
	}
	goto f
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		p = o
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto b
A:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aR == 0 {
		goto i
	}
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[106])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto aj
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = b6
ak:
	if i != 0 {
		goto al
	}
	p = 854
	goto b
C:
	h = 0
	goto g
o:
	aQ = m.G1
	Fn8947(m, aQ+48772, 852, aQ+918)
	a = m.M
	goto C
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto am
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aw = Fn8967(m, Z)
	a = m.M
	if aw == 0 {
		goto o
	}
	f = aw
	goto w
O:
	bT = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	g = bT
	goto P
Q:
	if 1073741823 < x {
		goto D
	}
	aO = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aP = m.G1
	Fn8947(m, aP+48772, 852, aP+918)
	a = m.M
	goto C
R:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
an:
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	l = ab
	r = aa
	aE = b + 80
	aF = 5
	goto S
T:
	bZ = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	e = bZ
	goto U
V:
	b0 = m.G31
	if e == b0 {
		goto F
	}
	b1 = m.G30
	if e == b1 {
		goto F
	}
	b2 = m.G5
	if e != b2 {
		goto ap
	}
F:
	b3 = m.G31
	aR = base.B2i32(e == b3)
	goto A
ap:
	aN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aN {
		aR = aN
		goto A
	}
	n = e
	o = 853
	goto h
i:
	b9 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aZ == 0 {
		goto aq
	}
	cb = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, w, aY)
	a = m.M
	d = cb
ar:
	if d != 0 {
		goto as
	}
	p = 855
	goto b
aj:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = b7
	goto ak
al:
	b8 = Fn9325(m, i)
	a = m.M
	if !(0 <= b8) {
		n = i
		o = 854
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
aq:
	cc = m.Env.PyObject_GetAttr(m, w, aY)
	a = m.M
	d = cc
	goto ar
as:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G20
	if cd != ce {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 <= y {
		goto G
	}
	if y <= a0>>1 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cf+y<<2))) = c
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto av
	}
	h = c
	goto g
at:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+80, int32(-2147483646), int32(0))
	a = m.M
	if z != 0 {
		goto aw
	}
	n = d
	o = 855
	goto h
G:
	cg = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= cg {
		goto j
	}
	n = d
	o = 855
	goto h
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
av:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	A = c
	ac = a7
	goto W
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, V, bI, I, J, W, K, X, bJ, bK, Y, bL, Z, bM, aa int32
	var L, bN, B, bO, bP, bQ, C, ab, ac, D, ad, N, O, ae, bR, af int32
	var bS, ag, n, d, ah, bT, ai, bU, P, bV, v, aj, p, bW, ak, al int32
	var am, bX, bY, bZ, E, an, ao, ap, aq, b0, b1, b2, b3, b4, ar, h int32
	var b5, b6, Q, R, as, at, au, av, w, q, aw, ax, ay, az, aA, aB int32
	var aC, aD, b7, b8, aE, b9, aF, ca, c, cb, aG, cc, aH, cd, ce, aI int32
	var cf, aJ, cg, aK, ch, ci, j, cj, aL, ck, aM, cl, cm, aN, aO, aP int32
	var cn, aQ, co, aR, cp, cq, k, cr, aS, cs, aT, ct, cu, aU, aV, aW int32
	var cv, aX, cw, aY, cx, cy, l, cz, aZ, cA, a0, cB, cC, a1, a2, a3 int32
	var a4, cD, S, cE, x, a5, a6, cF, cG, cH, a7, g, cI, a8, cJ, a9 int32
	var cK, cL, i, F, ba, cM, cN, T, U, bb, bc, bd, be, bf, y, r int32
	var bg, bh, o, bi, bj, bk, bl, cO, bm, cP, bn, cQ, cR, bo, bp, bq int32
	var br, bs, bt, bu, bv, s, t, bw, bx, by, bz, e, f, bA, u, z int32
	var bB, bC, G, bD, bE, H, bF, bG, A int32
	var cS int64
	_, _, _ = bQ, bW, bZ
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102489
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	ak = p + 6181
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto J
	}
	al = 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto L
	}
	am = p + 30144
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, p+122397, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	ap = m.G1
	Fn10022(m, ap+100927, 229, ap+1667)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
g:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		A = u
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		A = u
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		A = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = u
	goto c
a:
	bA = m.G1
	Fn10022(m, bA+100927, e, bA+1667)
	a = m.M
	u = 0
	z = f
	goto g
q:
	cb = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[111])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aH == 0 {
		goto N
	}
	cd = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, c)
	a = m.M
	aI = cd
O:
	if 0 <= aI {
		goto P
	}
	e = 233
	f = c
	goto a
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = m.G43
	if b5 == b6 {
		goto Q
	}
	w = h
	q = 0
	aw = b + 60
	ax = -2147483648
R:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	az = Fn10021(m, w, aw, ax)
	a = m.M
	if q == ay {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	b7 = m.G5
	if az != 0 {
		goto S
	}
	e = 231
	f = b7
	goto a
T:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto s
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.G5
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aq, b1)
	a = m.M
	if b3 != 0 {
		goto U
	}
	e = 231
	f = b2
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
V:
	bT = m.G5
	if n != bT {
		c = n
		goto q
	}
	ai = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119])))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bU, P, bV)
	a = m.M
	if v == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		h = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	h = v
	goto i
m:
	switch l2 + -1 {
	case 0:
		N = 0
		goto t
	case 1:
		goto W
	default:
		goto G
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
n:
	bJ = m.G1
	bK = Fn10194(m, l3, l1+l2<<2, b+56, b+72, l2, I, bJ+102489)
	a = m.M
	if bK < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		L = Y
		goto X
	}
	bL = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Z {
		goto Y
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = Z + 1
Y:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	L = aa
X:
	if l2 != 0 {
		n = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN != 0 {
		n = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+122397, b+32)
	a = m.M
	goto e
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto n
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto o
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		n = N
		goto d
	}
	bR = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < af {
		goto ac
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = af + 1
ac:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	n = ag
	goto d
W:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	N = D
	goto t
H:
	ak = p + 7131
	goto I
J:
	al = 1
	goto K
L:
	am = p + 122975
	goto M
s:
	b4 = m.G5
	ar = Fn10029(m, P)
	a = m.M
	if ar != 0 {
		h = ar
		goto i
	}
	e = 231
	f = b4
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
af:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	w = Q
	q = R
	aw = b + 56
	ax = 1
	goto R
S:
	b8 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aE {
		goto v
	}
	b9 = m.G5
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF
	if aF != 0 {
		goto v
	}
	ca = m.G5
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
v:
	c = az
	goto q
N:
	ce = m.Env.PyObject_SetAttr(m, d, aG, c)
	a = m.M
	aI = ce
	goto O
P:
	cf = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[112])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aK == 0 {
		goto ag
	}
	ch = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	j = ch
ah:
	if j != 0 {
		goto ai
	}
	e = 235
	f = c
	goto a
ag:
	ci = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	j = ci
	goto ah
ai:
	cj = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[112])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aM == 0 {
		goto aj
	}
	cl = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, aL, j)
	a = m.M
	aN = cl
ak:
	if 0 <= aN {
		goto al
	}
	s = 235
	t = j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		e = s
		f = c
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		e = s
		f = c
		goto a
	}
	by = s
	bz = t
am:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = by
	f = c
	goto a
aj:
	cm = m.Env.PyObject_SetAttr(m, d, aL, j)
	a = m.M
	aN = cm
	goto ak
al:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cn = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[113])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aR == 0 {
		goto an
	}
	cp = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	k = cp
ao:
	if k != 0 {
		goto ap
	}
	e = 236
	f = c
	goto a
an:
	cq = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	k = cq
	goto ao
ap:
	cr = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[113])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aT == 0 {
		goto aq
	}
	ct = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, d, aS, k)
	a = m.M
	aU = ct
ar:
	if 0 <= aU {
		goto as
	}
	s = 236
	t = k
	goto k
aq:
	cu = m.Env.PyObject_SetAttr(m, d, aS, k)
	a = m.M
	aU = cu
	goto ar
as:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[114])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aY == 0 {
		goto at
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	l = cx
au:
	if l != 0 {
		goto av
	}
	e = 237
	f = c
	goto a
at:
	cy = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	l = cy
	goto au
av:
	cz = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[114])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a0 == 0 {
		goto aw
	}
	cB = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, l)
	a = m.M
	a1 = cB
ax:
	if 0 <= a1 {
		goto ay
	}
	s = 237
	t = l
	goto k
aw:
	cC = m.Env.PyObject_SetAttr(m, d, aZ, l)
	a = m.M
	a1 = cC
	goto ax
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[115])))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[116])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cD, S, cE)
	a = m.M
	if x == 0 {
		goto az
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		g = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	g = x
z:
	cI = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[117])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a9 == 0 {
		goto aA
	}
	cK = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	i = cK
aB:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto aC
	}
	if 1073741823 < F {
		goto A
	}
	ba = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = m.G43
	if cM == cN {
		goto aD
	}
	bf = b + 60
	y = i
	r = 0
	bg = -2147483648
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	o = Fn10021(m, y, bf, bg)
	a = m.M
	if r == bh {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if o != 0 {
		goto aF
	}
	e = 239
	f = c
	goto a
az:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cF = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a6, cG)
	a = m.M
	if cH != 0 {
		goto aG
	}
	e = 239
	f = c
	goto a
C:
	a7 = Fn10029(m, S)
	a = m.M
	if a7 != 0 {
		g = a7
		goto z
	}
	e = 239
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aA:
	cL = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	i = cL
	goto aB
aC:
	if F <= 1073741823 {
		goto aH
	}
	e = 239
	f = c
	goto a
aD:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bf = b + 56
	y = T
	r = U
	bg = 1
	goto aE
aF:
	cO = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if bn == 0 {
		goto aK
	}
	cQ = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, o)
	a = m.M
	bo = cQ
aL:
	if 0 <= bo {
		goto aM
	}
	s = 239
	t = o
	goto k
aK:
	cR = m.Env.PyObject_SetAttr(m, d, bm, o)
	a = m.M
	bo = cR
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		u = br
		z = c
		goto g
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	u = bt
	z = c
	goto g
aH:
	bu = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	bv = 239
	if bu != 0 {
		e = bv
		f = c
		goto a
	}
	by = bv
	bz = g
	goto am
}
func Fn10235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aG, b8, P, aH, ak, aI, al, aJ, b9, ca, am, aK, an, aL int32
	var Q, cb, cc, cd, ce, cf, aM, ao, ap, aN, cg, aO, aP, aq, q, r int32
	var ch, ci, cj, ck, aQ, cl, o, ar, as, aR, cm, cn, z, co, aS, cp int32
	var aT, cq, cr, f, A, aU, cs, ct, aV, aW, aX, aY, aZ, R, cu, a0 int32
	var cv, at, S, T, U, a1, V, e, B, W, c, X, h, p, cw, cx int32
	var a2, cy, au, a3, av, a4, a5, aw, ax, a6, a7, cz, cA, cB, a8, a9 int32
	var d, C, ba, bb, cC, bc, cD, D, ay, bd, az, be, bf, bg, bh, Y int32
	var cE, cF, bi, aA, aB, aC, cG, cH, aD, bj, E, bk, Z, cI, cJ, cK int32
	var cL, aE, bl, bm, bn, cM, cN, g, bo, bp, cO, cP, cQ, cR, bq, br int32
	var bs, bt, bu, cS, cT, s, aF, bv, bw, bx, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, by, bz, c2, t, u, bA, bB, bC, c3, c4, c5, aa, bD, bE int32
	var bF, bG, ab, F, ac, ad, ae, bH, bI, i, j, k, l, bJ, bK, G int32
	var H, I, J, K, bL, bM, bN, bO, v, bP, bQ, bR, w, n, x, y int32
	var bS, bT, bU, bV, af, bW, bX, ag, bY, bZ, L, ah, c6, c7, c8, ai int32
	var b0, b1, aj, b2, b3, b4, N, O int32
	var c9, da, db, b5, b6 int64
	var dc float64
	_, _ = cd, c8
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	c9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	if l3 == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto u
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto v
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 3402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30144
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+122397, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	b4 = m.G1
	Fn10022(m, b4+3378, 333, b4+1667)
	a = m.M
	N = b
	O = 0
g:
	m.G0 = N + 80
	return O
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b1
	if b1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 3402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 30144
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ah+122397, b+32)
	a = m.M
	goto e
P:
	L = q + 2
	goto a
Q:
	L = q + 3
	goto a
h:
	cl = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		z = as
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[122])))
	z = cn
R:
	co = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[118])))
	cp = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aT == 0 {
		goto S
	}
	cq = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, ar, aS)
	a = m.M
	f = cq
T:
	A = 0
	if f != 0 {
		goto U
	}
	G = 0
	H = b
	I = 335
	J = z
	K = A
i:
	bL = m.G1
	Fn10022(m, bL+3378, I, bL+1667)
	a = m.M
	w = G
	n = H
	x = J
	y = K
w:
	if x == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if af == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if ag == 0 {
		N = n
		O = y
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bY {
		N = n
		O = y
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bZ
	if bZ != 0 {
		N = n
		O = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = n
	O = y
	goto g
x:
	aM = (2 - l2) & 3
	if aM == 0 {
		aq = l2
		goto V
	}
	ao = l2
	ap = b + 72 + l2<<2
	aN = aM
W:
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cg == 0 {
		L = ao
		goto a
	}
	aO = ao + 1
	aP = aN + -1
	if aP != 0 {
		ao = aO
		ap = ap + 4
		aN = aP
		goto W
	}
	aq = aO
V:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = aq
	r = b + 72 + aq<<2
X:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if ch == 0 {
		L = q
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ci != 0 {
		goto Y
	}
	L = q + 1
	goto a
M:
	ce = m.G1
	cf = Fn10194(m, l3, aH, b+56, b+72, l2, P, ce+3402)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto h
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	b9 = m.G1
	ca = Fn10194(m, l3, aH, b+56, b+72, l2, P, b9+3402)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto v
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if ck == 0 {
		goto Q
	}
	aQ = q + 4
	if aQ != 2 {
		q = aQ
		r = r + 16
		goto X
	}
	goto h
S:
	cr = m.Env.PyObject_GetAttr(m, ar, aS)
	a = m.M
	f = cr
	goto T
b:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		w = v
		n = b
		x = c
		y = bP
		goto w
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	w = v
	n = b
	x = c
	y = bR
	goto w
y:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = bO
	goto b
j:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM <= 1073741823 {
		goto ad
	}
	v = d
	goto b
U:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G20
	if aU == cs {
		goto ae
	}
	ct = m.G21
	if aU != ct {
		goto af
	}
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV <= 1073741823 {
		goto ag
	}
	V = 0
	e = f
	B = 0
p:
	W = 0
	c = z
	X = V
q:
	h = W
	p = X
ah:
	if B != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cw != cx {
		goto aj
	}
	if a2 <= p {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cy+p<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a3 < 1073741824 {
		a5 = a3
		aw = au
		goto z
	}
	ax = au
A:
	d = ax
	C = p + 1
ak:
	if h == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	cC = m.G5
	if c == cC {
		goto B
	}
	if c == o {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = m.G36
	if bc != cD {
		goto al
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if D != ay {
		goto am
	}
	Y = int32(uint32(D) >> 3)
an:
	switch Y {
	case 0:
		goto j
	case 1:
		goto ao
	default:
	}
	bi = Y << 2
	aA = c + 8 + bi
	aB = Y
	aC = o + 8 + bi
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(aA)))
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cG - cH
	if uint32(aB) < 2 {
		E = aD
		goto C
	}
	bj = -4
	if aD == 0 {
		aA = aA + bj
		aB = aB + -1
		aC = aC + bj
		goto ap
	}
	E = aD
C:
	if E == 0 {
		goto j
	}
	if D&2 != 0 {
		goto aq
	}
	bk = E
ar:
	Z = bk
s:
	bl = int32(uint32(Z^-1) >> 31)
as:
	if bl != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
at:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if g != 0 {
		goto au
	}
	i = d
	j = 339
	k = c
	l = e
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		G = i
		H = b
		I = j
		J = k
		K = A
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		G = i
		H = b
		I = j
		J = k
		K = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = i
	H = b
	I = j
	J = k
	K = A
	goto i
t:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if ae == 0 {
		G = ab
		H = b
		I = ac
		J = ad
		K = A
		goto i
	}
	i = ab
	j = ac
	k = ad
	l = ae
	goto c
F:
	if 1073741823 < at {
		V = S
		e = T
		B = U
		goto p
	}
	a1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		V = S
		e = T
		B = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	e = T
	B = U
	goto p
af:
	aY = 335
	aZ = 0
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto av
	}
	ab = aZ
	F = f
	ac = aY
	ad = z
	ae = 0
	goto t
ag:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	aX = 0
	at = aW
	S = aX
	T = f
	U = aX
	goto F
av:
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if a0 == 0 {
		ab = aZ
		F = f
		ac = aY
		ad = z
		ae = R
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	at = cv
	S = -1
	T = R
	U = a0
	goto F
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G36
	cT = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[124])))
	if bu != cS {
		goto ax
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF&1 == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		u = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bv + 1
	u = s
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
az:
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = m.Env.PyObject_VectorcallMethod(m, c5, b+56, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if aa != 0 {
		goto aA
	}
	i = d
	j = 341
	k = u
	l = e
	goto c
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		v = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 == 0 {
		bO = h
		goto y
	}
	v = h
	goto b
ai:
	a6 = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a6 != 0 {
		d = a6
		C = p
		goto ak
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto k
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn10056(m, a7, cA)
	a = m.M
	if cB != 0 {
		goto aB
	}
	i = h
	j = 335
	k = c
	l = e
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
	ax = aw
	goto A
aj:
	if a2 <= p {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		ax = av
		goto A
	}
	a5 = a4
	aw = av
	goto z
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
J:
	if 0 <= aE {
		bl = aE
		goto as
	}
	i = d
	j = 336
	k = c
	l = e
	goto c
B:
	cK = m.Env.PyObject_RichCompare(m, c, o, int32(5))
	a = m.M
	cL = Fn10237(m, cK)
	a = m.M
	aE = cL
	goto J
al:
	cI = m.G35
	if bc != cI {
		goto B
	}
	cJ = Fn10236(m, c, o)
	a = m.M
	aE = cJ
	goto J
am:
	bd = 3
	az = D & bd
	be = ay & bd
	if !(uint32(az) <= uint32(be)) {
		Z = -1
		goto s
	}
	if !(uint32(be) <= uint32(az)) {
		Z = 1
		goto s
	}
	bf = 3
	bg = int32(uint32(D) >> (uint(bf) % 32))
	bh = (bg - int32(uint32(ay)>>(uint(bf)%32))) * (1 - az)
	if bh != 0 {
		Z = bh
		goto s
	}
	Y = bg
	goto an
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = cE - cF
	goto C
aq:
	bk = 0 - E
	goto ar
au:
	cO = m.G31
	if g == cO {
		goto K
	}
	cP = m.G30
	if g == cP {
		goto K
	}
	cQ = m.G5
	if g != cQ {
		goto aC
	}
K:
	cR = m.G31
	br = base.B2i32(g == cR)
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if br != 0 {
		h = d
		p = C
		goto ah
	}
	goto aw
aC:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aD
	}
	ab = d
	F = g
	ac = 339
	ad = c
	ae = e
	goto t
d:
	if t != 0 {
		u = t
		goto G
	}
	i = d
	j = 340
	k = c
	l = e
	goto c
aE:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw != 0 {
		goto aF
	}
	bz = by
aG:
	c2 = m.Env.PyLong_FromLong(m, bz+1)
	a = m.M
	t = c2
	goto d
ax:
	cZ = m.G35
	if bu != cZ {
		goto aH
	}
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c0 = m.Env.PyFloat_FromDouble(m, base.F64_add(dc, float64(1)))
	a = m.M
	t = c0
	goto d
ay:
	bw = aF & 2
	bx = int32(uint32(aF) >> 3)
	if bx == 1 {
		goto aE
	}
	if bx != 2 {
		goto aI
	}
	da = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	b5 = da<<30 | db
	if bw != 0 {
		goto aJ
	}
	b6 = b5
aK:
	cU = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	t = cU
	goto d
aI:
	cV = m.G36
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	t = cY
	goto d
aJ:
	b6 = 0 - b5
	goto aK
aH:
	c1 = m.Env.PyNumber_InPlaceAdd(m, c, s)
	a = m.M
	t = c1
	goto d
aF:
	bz = 0 - by
	goto aG
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		W = d
		c = u
		X = C
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		W = d
		c = u
		X = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	W = d
	c = u
	X = C
	goto q
ad:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		v = d
		goto b
	}
	bO = d
	goto y
}
func Fn10299(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, b, bE, ac, bF, bG, bH, ad, ae, C, J, af, ag, ah, ai, aj int32
	var ak, K, bI, bJ, bK, bL, L, al, N, am, bM, an, O, bN, ao, bO int32
	var ap, aq, ar, as, P, at, au, Q, D, R, S, av, bP, aw, ax, E int32
	var bQ, F, bR, ay, az, aA, aB, T, aC, U, bS, bT, bU, aD, bV, aE int32
	var A, aF, aG, aH, aI, bW, bX, aJ, bY, bZ, b0, b1, V, b2, b3, b4 int32
	var b5, W, b6, b7, aK, b8, b9, f, X, ca, aL, cb, s, cc, t, cd int32
	var ce, u, aM, cf, cg, ch, aN, aO, Y, ci, cj, aP, ck, j, aQ, cl int32
	var aR, v, aS, cm, cn, co, aT, aU, aV, aW, B, cp, cq, g, cr, aX int32
	var cs, aY, ct, cu, w, G, aZ, x, a0, a1, a2, a3, cv, cw, cx, a4 int32
	var a5, a6, cy, cz, e, cA, cB, cC, a7, cD, cE, cF, cG, a8, Z, a9 int32
	var H, cH, cI, cJ, cK, i, cL, cM, cN, cO, ba, cP, cQ, bb, bc, bd int32
	var be, bf, bg, cR, cS, k, cT, bh, bi, cU, cV, cW, bj, bk, bl, bm int32
	var y, bn, bo, cX, cY, cZ, bp, bq, br, l, n, o, z, p, q, r int32
	var bs, bt, bu, bv, bw, bx, h, c, d, c0, by, c1, c2, aa, bz, I int32
	var c3, bA, bB, c4, c5, c6, c7, c8, c9, bC, ab int32
	var da int64
	_, _, _ = bM, cL, cT
	bD = m.G0
	b = bD - 256
	m.G0 = b
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[126])))
	if ac == 0 {
		goto t
	}
	if ac != l0 {
		goto u
	}
	ab = 0
h:
	m.G0 = b + 256
	return ab
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
v:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126]))) = l0
	C = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127]))) = C
	J = 0
	if C != 0 {
		goto w
	}
	c = J
	d = 1
a:
	c0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[126])))
	if by == 0 {
		goto x
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[127])))
	if c^1|base.B2i32(c2 == 0) != 0 {
		I = by
		goto y
	}
	aa = m.G1
	Fn10310(m, aa+24424, d, aa+1283)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[126])))
	if bz == 0 {
		goto c
	}
	I = bz
y:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[126]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[126])))
	if c9 != 0 {
		goto z
	}
	bC = -1
A:
	ab = bC
	goto h
u:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+118331)
	a = m.M
	ab = -1
	goto h
w:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
B:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[128]))) = ah
	if ah == 0 {
		c = J
		d = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[129]))) = aj
	if aj == 0 {
		c = J
		d = 1
		goto a
	}
	ak = 0
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	bK = m.Env.PyObject_SetAttrString(m, bI, K+104043, bJ)
	a = m.M
	if !(ak <= bK) {
		c = ak
		d = 1
		goto a
	}
	bL = m.G7
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	if L&-65536 == 51314688 {
		goto C
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(L) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(L)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N + 24429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 60639
	am = b + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), N+90976, b+al)
	a = m.M
	an = 1
	O = 0
	bN = m.Env.PyErr_WarnEx(m, O, am, an)
	a = m.M
	if bN < O {
		c = O
		d = an
		goto a
	}
C:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[130]))) = ap
	if ap == 0 {
		c = ao
		d = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+122975, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[131]))) = as
	if as == 0 {
		c = aq
		d = 1
		goto a
	}
	P = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+122975, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132]))) = au
	if au == P {
		c = P
		d = 1
		goto a
	}
	Q = 0
	D = Q
	R = Q
	S = Q
D:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+487904+D))))
	aw = bP & 63
	ax = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, av+488064+R, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	if E == ax {
		F = E
		goto i
	}
	if uint32(S) < 5 {
		F = E
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = bQ
i:
	if F != 0 {
		goto E
	}
	c = 0
	d = 1
	goto a
F:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+488064+ay, int32(73))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[133]))) = aB
	T = 0
	aC = 1
	if aB == T {
		c = T
		d = aC
		goto a
	}
	U = 92
G:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS+963636+U)))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = T
		d = aC
		goto a
	}
	aD = U + 4
	if aD != 248 {
		U = aD
		goto G
	}
	bV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	aE = 1
	A = m.Env.PyTuple_Pack(m, aE, b)
	a = m.M
	if A == 0 {
		goto H
	}
	aF = m.G1
	aG = Fn10300(m, 0, aF+821808, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[134]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		aJ = aG
		goto I
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[134])))
	aJ = bX
I:
	if aJ != 0 {
		goto K
	}
H:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		h = aE
		goto b
	}
K:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		goto d
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[135])))
	if b1 == 0 {
		goto L
	}
	V = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	b5 = m.Env.PyObject_SetAttr(m, b2, b3, b4)
	a = m.M
	if b5 < 0 {
		goto d
	}
L:
	W = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if W == 0 {
		goto d
	}
	b6 = m.G1
	b7 = m.Env.PyDict_GetItemString(m, W, b6+24429)
	a = m.M
	if b7 != 0 {
		goto M
	}
	aK = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[126])))
	b9 = m.Env.PyDict_SetItemString(m, W, aK+24429, b8)
	a = m.M
	if b9 < 0 {
		goto d
	}
M:
	f = m.G1
	X = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = f + 963876
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))) = f + 963860
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = f + 963852
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	da = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))) = aL
	if aL == 0 {
		goto d
	}
	cb = Fn10301(m)
	a = m.M
	if cb < 0 {
		goto d
	}
	s = 1
	cc = Fn10302(m)
	a = m.M
	if 0 <= cc {
		goto N
	}
	c = s
	d = 1
	goto a
E:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+963636+D+92))) = F
	ay = R + aw
	az = S + 1
	if az != 38 {
		D = D + 4
		R = ay
		S = az
		goto D
	}
	goto F
b:
	c = 1
	d = h
	goto a
d:
	h = 1
	goto b
N:
	t = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[147])))
	u = Fn10303(m, ce, t, t, t, t)
	a = m.M
	if u == 0 {
		c = s
		d = 3
		goto a
	}
	aM = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	ch = m.Env.PyDict_SetItem(m, cf, cg, u)
	a = m.M
	if 0 <= ch {
		goto O
	}
	l = u
	n = 3
	o = t
e:
	z = l
	p = n
	q = o
	r = 0
f:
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
	if q == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if r == 0 {
		c = s
		d = p
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		c = s
		d = p
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		c = s
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	d = p
	goto a
O:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	Y = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	aP = 1
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	j = Fn10303(m, cj, b+48, aP, ck, aP)
	a = m.M
	if j == 0 {
		h = 4
		goto b
	}
	aQ = 4
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[148])))
	v = Fn10304(m, j, aR)
	a = m.M
	if v == 0 {
		l = j
		n = aQ
		o = t
		goto e
	}
	aS = 0
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[127])))
	co = m.Env.PyDict_SetItem(m, cn, aR, v)
	a = m.M
	if !(aS <= co) {
		z = j
		p = aQ
		q = v
		r = aS
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	B = 6
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[147])))
	g = Fn10305(m, cq)
	a = m.M
	if g == 0 {
		h = B
		goto b
	}
	cr = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[151])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aY == 0 {
		goto P
	}
	ct = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	w = ct
Q:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 0 {
		goto R
	}
	if 1073741823 < G {
		goto n
	}
	aZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	x = Fn10306(m, w, b+52, -2147483648)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if x == 0 {
		h = B
		goto b
	}
	a2 = 0
	a3 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[152])))
	cx = m.Env.PyDict_SetItem(m, cv, cw, x)
	a = m.M
	if a2 <= cx {
		goto S
	}
	l = x
	n = 6
	o = a2
	goto e
P:
	cu = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	w = cu
	goto Q
R:
	if 1073741823 < G {
		h = B
		goto b
	}
	br = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		h = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = B
	goto b
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[153])))
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
	e = Fn10307(m, cy, cz)
	a = m.M
	if e == 0 {
		h = 9
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G9
	cC = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[155])))
	if cA != cB {
		goto T
	}
	cD = m.G5
	cE = m.Env.PyDict_SetItem(m, e, a7, cD)
	a = m.M
	a8 = cE
U:
	Z = 0
	if Z <= a8 {
		goto V
	}
	l = e
	n = 10
	o = Z
	goto e
T:
	cF = m.G5
	cG = m.Env.PyObject_SetItem(m, e, a7, cF)
	a = m.M
	a8 = cG
	goto U
V:
	a9 = 12
	H = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	i = Fn10308(m, cH, cI, cJ, cK)
	a = m.M
	if i == 0 {
		l = e
		n = a9
		o = Z
		goto e
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = m.G9
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[158])))
	if cM != cN {
		goto W
	}
	cP = m.Env.PyDict_SetItem(m, e, ba, i)
	a = m.M
	bb = cP
X:
	bc = 0
	if bb < bc {
		z = e
		p = a9
		q = bc
		r = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bf = 9
	bg = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[153])))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[130])))
	k = Fn10309(m, cR, cS, e)
	a = m.M
	if k != 0 {
		goto Y
	}
	l = e
	n = bf
	o = 0
	goto e
W:
	cQ = m.Env.PyObject_SetItem(m, e, ba, i)
	a = m.M
	bb = cQ
	goto X
Y:
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bh = 0
	bi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[127])))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[153])))
	cW = m.Env.PyDict_SetItem(m, cU, cV, k)
	a = m.M
	if cW < bh {
		z = e
		p = bf
		q = bh
		r = k
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bn = 0
	bo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[127])))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[159])))
	cZ = m.Env.PyDict_SetItem(m, cX, cY, y)
	a = m.M
	if !(bn <= cZ) {
		l = y
		n = 1
		o = bn
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
x:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto c
	}
	c5 = m.G1
	c6 = m.G3
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+24424)
	a = m.M
	goto c
z:
	bC = 0
	goto A
}
func Fn10968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, by, b, e, j, I, J, al, K, am, L, an, N, ao, O, ap int32
	var P, aq, Q, ar, R, as, S, at, bz, bA, bB, bC, au, bD, bE, bF int32
	var bG, av, bH, bI, bJ, bK, T, aw, bL, U, ax, ay, k, az, f, aA int32
	var bM, aB, bN, aC, g, bO, V, bP, W, bQ, X, aD, Y, aE, Z, aF int32
	var aa, aG, ab, aH, ac, aI, ad, aJ, ae, aK, af, aL, bR, bS, aM, bT int32
	var bU, bV, bW, aN, bX, bY, bZ, b0, ag, aO, b1, ah, aP, aQ, l, aR int32
	var ai, aS, b2, aT, b3, aU, h, b4, aV, aW, b5, b6, b7, c, d, b8 int32
	var b9, ca, cb, cc, cd, ce, n, o, aX, aY, p, aZ, a0, q, a1, a2 int32
	var r, a3, a4, s, a5, a6, t, a7, a8, u, a9, ba, v, bb, bc, w int32
	var bd, be, aj, x, cf, cg, ch, y, bf, bg, z, bh, bi, A, bj, bk int32
	var B, bl, bm, C, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, G int32
	var bv, bw, bx, i int32
	var H, ci, cj, ck, cl, cm int64
	_, _, _ = b4, b7, ch
	ak = 0
	by = m.G0
	b = by - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	e = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ak {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50115
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30144
	b4 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto N
	}
	aV = h + 6181
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 3 {
		goto P
	}
	aW = 9
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, h+122397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bx = m.G1
	Fn10781(m, bx+50069, 168, bx+884)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 50115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, x+122397, b+32)
	a = m.M
	goto d
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = Fn10969(m, b8, b9, ca, cb, cc, cd, ce, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == 0 {
		i = n
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		i = n
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		i = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = n
	goto c
v:
	switch l2 + -3 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto R
	default:
		goto M
	}
w:
	bz = m.G1
	bA = Fn10947(m, l3, l1+l2<<2, b+64, b+112, l2, I, bz+50115)
	a = m.M
	if bA < 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto S
	}
	bC = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < au {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = au + 1
T:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
S:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		goto U
	}
	bG = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < av {
		goto V
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = av + 1
V:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bJ != 0 {
		goto W
	}
	bK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[165])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
W:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay != 0 {
		f = ay
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	f = k
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA != 0 {
		g = aA
		goto ac
	}
	bM = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aB {
		goto ad
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aB + 1
ad:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	g = aC
ac:
	if 2 < uint32(l2) {
		c = f
		d = g
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bO != 0 {
		goto ae
	}
	aj = l2
	goto m
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto x
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto y
A:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto z
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto A
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto B
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto C
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto D
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	goto E
ae:
	V = l2 + 1
	if V == 3 {
		c = f
		d = g
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+112+V<<2)))
	if bP == 0 {
		aj = V
		goto m
	}
	W = l2 + 2
	if W == 3 {
		c = f
		d = g
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+112+W<<2)))
	if bQ == 0 {
		aj = W
		goto m
	}
	c = f
	d = g
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bR != 0 {
		goto ar
	}
	bS = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aM {
		goto as
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aM + 1
as:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 0 {
		goto at
	}
	bW = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aN {
		goto au
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aN + 1
au:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ != 0 {
		goto av
	}
	b0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[165])))
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b1 != 0 {
		goto ax
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		ai = aQ
		goto az
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	ai = l
az:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		c = ai
		d = aS
		goto a
	}
	b2 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aT {
		goto aB
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aT + 1
aB:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	c = ai
	d = aU
	goto a
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto F
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	goto G
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	goto H
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	goto I
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	goto J
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	goto K
N:
	aV = h + 7131
	goto O
P:
	aW = 3
	goto Q
}
func Fn11042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, bv, c, bw, F, G, Q, bx, by, l, w, bz, bA, bB, x, R int32
	var b, bC, S, bD, T, bE, y, bF, bG, bH, U, V, bI, h, bJ, bK int32
	var bL, bM, W, X, Y, Z, aa, ab, ac, ad, bN, ae, bO, af, bP, bQ int32
	var bR, bS, ag, bT, ah, bU, ai, bV, bW, d, H, aj, bX, ak, bY, al int32
	var bZ, b0, n, b1, b2, z, am, an, ao, ap, aq, ar, as, at, b3, au int32
	var b4, av, b5, b6, i, b7, b8, b9, ca, aw, ax, ay, I, az, aA, aB int32
	var cb, aC, cc, aD, cd, ce, f, aE, cf, cg, o, J, aF, aG, aH, ch int32
	var ci, cj, ck, cl, cm, cn, co, aI, aJ, cp, p, j, aK, aL, cq, aM int32
	var cr, aN, cs, ct, aO, aP, aQ, cu, aR, cv, aS, cw, cx, g, aT, cy int32
	var aU, cz, aV, cA, cB, q, cC, cD, A, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, cE, a5, cF, a6, cG, cH, r, cI, cJ, cK, B, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, K, L, bg, N, bh, O, bi, t, s, u int32
	var bj, bk, C, D, bl, bm, bn, bo, e, bp, k, E, bq, br, bs, v int32
	var cL, cM, cN, bt, bu int64
	var cO float64
	_, _ = bB, bH
	P = 0
	bv = m.G0
	c = bv - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	bw = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cL
	if l3 == P {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 73654
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 122975
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+122397, c)
	a = m.M
b:
	bs = m.G1
	Fn10781(m, bs+73001, 867, bs+884)
	a = m.M
	v = 0
d:
	m.G0 = c + 80
	return v
k:
	if h != 0 {
		goto K
	}
	e = 868
a:
	bp = m.G1
	Fn10781(m, bp+73001, e, bp+884)
	a = m.M
	k = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		v = k
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		v = k
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = k
	goto d
L:
	bI = m.Env.PyObject_GetAttr(m, b, S)
	a = m.M
	h = bI
	goto k
M:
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
h:
	bC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[167])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if T == 0 {
		goto L
	}
	bE = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b, S)
	a = m.M
	h = bE
	goto k
i:
	if l2 != 1 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	b = x
	goto h
j:
	bx = m.G1
	by = Fn10947(m, l3, l1+l2<<2, c+64, c+60, l2, F, bx+73654)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if by < 0 {
		goto M
	}
	if l2 != 0 {
		b = l
		goto h
	}
	if l != 0 {
		b = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 73654
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 122975
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+122397, c+32)
	a = m.M
	goto b
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto j
K:
	bJ = m.G31
	if h == bJ {
		goto l
	}
	bK = m.G30
	if h == bK {
		goto l
	}
	bL = m.G5
	if h != bL {
		goto P
	}
l:
	bM = m.G31
	Y = base.B2i32(h == bM)
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if Y == 0 {
		goto R
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto e
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
	goto e
n:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
o:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		e = D
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		e = D
		goto a
	}
	bn = C
	bo = D
	goto n
f:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t == 0 {
		e = u
		goto a
	}
	C = t
	D = u
	goto o
P:
	W = 0
	X = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if W <= X {
		Y = X
		goto Q
	}
	t = W
	s = h
	u = 868
	goto f
R:
	bN = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[167])))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if af == 0 {
		goto S
	}
	bP = m.G31
	bQ = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, bP)
	a = m.M
	ag = bQ
T:
	if 0 <= ag {
		goto U
	}
	e = 870
	goto a
S:
	bR = m.G31
	bS = m.Env.PyObject_SetAttr(m, b, ae, bR)
	a = m.M
	ag = bS
	goto T
U:
	bT = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[168])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ai == 0 {
		goto V
	}
	bV = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	d = bV
W:
	H = 871
	if d == 0 {
		e = H
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
X:
	bX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[169])))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if al == 0 {
		goto Y
	}
	bZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b, ak)
	a = m.M
	n = bZ
Z:
	if n == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, b2, c+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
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
	if z == 0 {
		e = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[171])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if av == 0 {
		goto ab
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, b, au)
	a = m.M
	i = b5
ac:
	if i != 0 {
		goto ad
	}
	e = 872
	goto a
V:
	bW = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	d = bW
	goto W
Y:
	b0 = m.Env.PyObject_GetAttr(m, b, ak)
	a = m.M
	n = b0
	goto Z
u:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		e = O
		goto a
	}
	bn = N
	bo = O
	goto n
v:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		e = L
		goto a
	}
	N = K
	bh = bg
	O = L
	goto u
w:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if az != 0 {
		goto g
	}
	cb = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[172])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aD == 0 {
		goto ae
	}
	cd = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	f = cd
af:
	if f != 0 {
		goto ag
	}
	e = 873
	goto a
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = H
		goto a
	}
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		N = d
		bh = I
		O = 871
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = d
	L = 871
	goto v
ab:
	b6 = m.Env.PyObject_GetAttr(m, b, au)
	a = m.M
	i = b6
	goto ac
ad:
	b7 = m.G31
	if i == b7 {
		goto y
	}
	b8 = m.G30
	if i == b8 {
		goto y
	}
	b9 = m.G5
	if i != b9 {
		goto ah
	}
y:
	ca = m.G31
	az = base.B2i32(i == ca)
	goto w
ah:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aw <= ax {
		az = ax
		goto w
	}
	t = aw
	s = i
	u = 872
	goto f
g:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		k = bd
		goto e
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	k = bf
	goto e
ae:
	ce = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	f = ce
	goto af
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G36
	cg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[173])))
	if aE != cf {
		goto ai
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J&1 == 0 {
		goto aj
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
	j = o
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[172])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aN == 0 {
		goto ak
	}
	cs = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, j)
	a = m.M
	aO = cs
al:
	if 0 <= aO {
		goto am
	}
	K = j
	L = 873
	goto v
c:
	if p != 0 {
		j = p
		goto z
	}
	t = 0
	s = f
	u = 873
	goto f
an:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aG != 0 {
		goto ao
	}
	aJ = aI
ap:
	cp = m.Env.PyLong_FromLong(m, aJ+1)
	a = m.M
	p = cp
	goto c
ai:
	cm = m.G35
	if aE != cm {
		goto aq
	}
	cO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cn = m.Env.PyFloat_FromDouble(m, base.F64_add(cO, float64(1)))
	a = m.M
	p = cn
	goto c
aj:
	aG = J & 2
	aH = int32(uint32(J) >> 3)
	if aH == 1 {
		goto an
	}
	if aH != 2 {
		goto ar
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bt = cM<<30 | cN
	if aG != 0 {
		goto as
	}
	bu = bt
at:
	ch = m.Env.PyLong_FromLongLong(m, bu+1)
	a = m.M
	p = ch
	goto c
ar:
	ci = m.G36
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	p = cl
	goto c
as:
	bu = 0 - bt
	goto at
aq:
	co = m.Env.PyNumber_InPlaceAdd(m, f, o)
	a = m.M
	p = co
	goto c
ao:
	aJ = 0 - aI
	goto ap
ak:
	ct = m.Env.PyObject_SetAttr(m, b, aM, j)
	a = m.M
	aO = ct
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cu = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[168])))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aS == 0 {
		goto au
	}
	cw = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	g = cw
av:
	if g != 0 {
		goto aw
	}
	e = 874
	goto a
au:
	cx = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	g = cx
	goto av
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ax:
	cy = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[169])))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aV == 0 {
		goto ay
	}
	cA = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	q = cA
az:
	if q != 0 {
		goto aA
	}
	t = g
	s = g
	u = 874
	goto f
ay:
	cB = m.Env.PyObject_GetAttr(m, b, aU)
	a = m.M
	q = cB
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cD, c+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if A == 0 {
		e = 874
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 1
aB:
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[175])))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a6 == 0 {
		goto aC
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, a5)
	a = m.M
	r = cG
aD:
	if r != 0 {
		goto aE
	}
	C = b
	D = 875
	goto o
aC:
	cH = m.Env.PyObject_GetAttr(m, b, a5)
	a = m.M
	r = cH
	goto aD
aE:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	B = m.Env.PyObject_VectorcallMethod(m, cK, c+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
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
	if B == 0 {
		e = 875
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto g
}
func Fn11466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bs, c, bt, U, V, Z, W, bu, bv, q, I, bw, bx, by, J int32
	var aa, d, bz, ab, bA, ac, bB, K, bC, bD, bE, ad, ae, bF, h, af int32
	var bG, ag, bH, ah, bI, bJ, L, ai, aj, b, bK, bL, ak, bM, al, bN int32
	var bO, v, am, an, bP, bQ, ao, bR, ap, bS, bT, l, bU, aq, N, bV int32
	var bW, bX, ar, w, as, at, bY, bZ, i, au, av, aw, O, ax, b0, b1 int32
	var ay, az, b2, aA, b3, aB, b4, b5, x, aC, aD, b6, b7, aE, b8, aF int32
	var b9, ca, n, cb, aG, P, cc, cd, ce, aH, y, aI, aJ, cf, cg, j int32
	var aK, aL, aM, Q, aN, ch, ci, aO, aP, cj, aQ, ck, aR, cl, cm, z int32
	var aS, aT, cn, co, aU, cp, aV, cq, cr, o, cs, aW, R, ct, cu, cv int32
	var aX, A, aY, aZ, cw, cx, k, a0, a1, a2, S, a3, cy, cz, a4, a5 int32
	var cA, r, a6, cB, cC, E, cD, cE, F, a7, a8, a9, ba, bb, cF, bc int32
	var bd, cG, cH, cI, cJ, e, f, g, be, bf, s, bg, t, u, bh, bi int32
	var bj, bk, bl, B, G, bm, X, C, D, bn, bo, p, T, bp, bq, br int32
	var H int32
	var cK int64
	_, _, _ = by, bE, cJ
	Y = 0
	bs = m.G0
	c = bs - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	bt = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cK
	if l3 == Y {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K + 106022
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K + 122975
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, K+122397, c+16)
	a = m.M
c:
	br = m.G1
	Fn11333(m, br+105542, 30, br+1070)
	a = m.M
	H = 0
e:
	m.G0 = c + 80
	return H
o:
	if h != 0 {
		goto J
	}
	af = m.G1
	Fn11333(m, af+105542, 31, af+1070)
	a = m.M
	p = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T == 0 {
		H = p
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		H = p
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		H = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = p
	goto e
K:
	bF = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	h = bF
	goto o
L:
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
k:
	bz = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ac == 0 {
		goto K
	}
	bB = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	h = bB
	goto o
m:
	if l2 != 1 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = J
	d = J
	goto k
n:
	W = 0
	bu = m.G1
	bv = Fn11460(m, l3, l1+l2<<2, c+72, W, c+68, l2, U, bu+106022, W)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bv < W {
		goto L
	}
	if l2 != 0 {
		d = q
		goto k
	}
	if q != 0 {
		d = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I + 106022
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I + 122975
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, I+122397, c+48)
	a = m.M
	goto c
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	goto n
J:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto O
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	L = bI
P:
	if L != 0 {
		goto Q
	}
	e = 0
	f = h
	g = 31
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		B = e
		G = g
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		B = e
		G = g
		goto g
	}
	bj = e
	bk = f
	bl = g
R:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	B = bj
	G = bl
g:
	bm = m.G1
	Fn11333(m, bm+105542, G, bm+1070)
	a = m.M
	X = 0
	if B == X {
		p = X
		goto f
	}
	C = X
	D = B
l:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		p = C
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		p = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = C
	goto f
O:
	bJ = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	L = bJ
	goto P
d:
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		B = b
		G = u
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		B = b
		G = u
		goto g
	}
	bj = b
	bk = t
	bl = u
	goto R
b:
	bg = m.G1
	Fn11333(m, bg+105542, s, bg+1070)
	a = m.M
	C = 0
	D = b
	goto l
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		t = L
		u = 31
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bK))) = L
	bL = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[180])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if al == 0 {
		goto S
	}
	bN = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	v = bN
T:
	if v != 0 {
		goto U
	}
	s = 32
	goto b
S:
	bO = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	v = bO
	goto T
U:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bP = m.G5
	if v == bP {
		goto h
	}
	bQ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[180])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ap == 0 {
		goto V
	}
	bS = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	l = bS
W:
	if l != 0 {
		goto X
	}
	s = 33
	goto b
h:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[181])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto Y
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	x = b4
Z:
	if x != 0 {
		goto aa
	}
	s = 34
	goto b
V:
	bT = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	l = bT
	goto W
X:
	bU = m.G1
	aq = 33
	N = m.Env.PyObject_Repr(m, l)
	a = m.M
	if N == 0 {
		e = b
		f = l
		g = aq
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[186])))
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bX = m.G17
	if bW == bX {
		w = N
		goto r
	}
	ar = Fn11467(m, N, bV)
	a = m.M
	if ar != 0 {
		w = ar
		goto r
	}
	e = b
	f = l
	g = aq
	goto a
r:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[187])))
	i = m.Env.PyUnicode_Concat(m, bZ, w)
	a = m.M
	if i == 0 {
		t = w
		u = 33
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw <= O {
		goto u
	}
	if O <= aw>>1 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+O<<2))) = i
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
u:
	b1 = m.Env.PyList_Append(m, b, i)
	a = m.M
	if b1 != -1 {
		goto ac
	}
	e = b
	f = i
	g = 33
	goto a
Y:
	b5 = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	x = b5
	goto Z
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	b6 = m.G5
	if x == b6 {
		goto i
	}
	b7 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[181])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aF == 0 {
		goto ad
	}
	b9 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	n = b9
ae:
	if n != 0 {
		goto af
	}
	s = 35
	goto b
i:
	cj = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[182])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aR == 0 {
		goto ag
	}
	cl = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	z = cl
ah:
	if z != 0 {
		goto ai
	}
	s = 36
	goto b
ad:
	ca = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	n = ca
	goto ae
af:
	cb = m.G1
	aG = 35
	P = m.Env.PyObject_Repr(m, n)
	a = m.M
	if P == 0 {
		e = b
		f = n
		g = aG
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[186])))
	cd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ce = m.G17
	if cd == ce {
		y = P
		goto w
	}
	aH = Fn11467(m, P, cc)
	a = m.M
	if aH != 0 {
		y = aH
		goto w
	}
	e = b
	f = n
	g = aG
	goto a
w:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[188])))
	j = m.Env.PyUnicode_Concat(m, cg, y)
	a = m.M
	if j == 0 {
		t = y
		u = 35
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM <= Q {
		goto z
	}
	if Q <= aM>>1 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + 1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ch+Q<<2))) = j
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
z:
	ci = m.Env.PyList_Append(m, b, j)
	a = m.M
	if ci != -1 {
		goto ak
	}
	e = b
	f = j
	g = 35
	goto a
ag:
	cm = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	z = cm
	goto ah
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cn = m.G5
	if z == cn {
		goto j
	}
	co = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aV == 0 {
		goto al
	}
	cq = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	o = cq
am:
	if o != 0 {
		goto an
	}
	s = 37
	goto b
j:
	cA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[183])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a6 + 1
ao:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[184])))
	E = m.Env.PyUnicode_Join(m, cC, b)
	a = m.M
	if E != 0 {
		goto ap
	}
	t = r
	u = 38
	goto d
al:
	cr = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	o = cr
	goto am
an:
	cs = m.G1
	aW = 37
	R = m.Env.PyObject_Repr(m, o)
	a = m.M
	if R == 0 {
		e = b
		f = o
		g = aW
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[186])))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = m.G17
	if cu == cv {
		A = R
		goto B
	}
	aX = Fn11467(m, R, ct)
	a = m.M
	if aX != 0 {
		A = aX
		goto B
	}
	e = b
	f = o
	g = aW
	goto a
B:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[189])))
	k = m.Env.PyUnicode_Concat(m, cx, A)
	a = m.M
	if k == 0 {
		t = A
		u = 37
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 <= S {
		goto E
	}
	if S <= a2>>1 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cy+S<<2))) = k
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
E:
	cz = m.Env.PyList_Append(m, b, k)
	a = m.M
	if cz != -1 {
		goto ar
	}
	e = b
	f = k
	g = 37
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = r
	F = m.Env.PyObject_VectorcallMethod(m, cE, c+72, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if F == 0 {
		s = 38
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cF = m.G17
	if bb == cF {
		C = F
		D = b
		goto l
	}
	bc = m.G5
	if F == bc {
		C = bc
		D = b
		goto l
	}
	bd = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 30210
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bd+29915, c)
	a = m.M
	e = b
	f = F
	g = 38
	goto a
}
func Fn12608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, p, bO, W, X, aj, Y, ak, Z, al, aa, bP, bQ, am, bR int32
	var an, bS, ao, u, ap, bT, aq, bU, ar, v, as, bV, at, bW, au, w int32
	var av, bX, aw, bY, ax, x, ay, bZ, az, b0, aA, y, aB, b1, aC, b2 int32
	var aD, z, b3, ab, b4, A, aE, ac, ad, aF, ae, aG, b5, aH, b6, aI int32
	var aJ, b7, g, b8, aK, aL, b9, aM, ca, cb, aN, af, cc, cd, aO, q int32
	var ce, aP, aQ, cf, cg, ch, ci, cj, ag, ck, cl, h, i, j, k, l int32
	var n, o, aR, B, ah, ai, aS, cm, aT, aU, d, cn, co, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, cp, r, cq, cr, cs, ct int32
	var cu, C, a7, a8, s, a9, ba, bb, bc, bd, be, e, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br int32
	var bs, K, bt, bu, bv, L, cv, cw, cx, N, bw, bx, O, by, bz, P int32
	var bA, bB, Q, bC, bD, R, bE, bF, S, bG, bH, T, bI, bJ, U, bK int32
	var bL, bM, t int32
	var V, cy, cz, cA, cB, f int64
	_, _, _, _ = ce, ch, cn, cx
	bN = m.G0
	b = bN - 144
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	cy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50046
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	ce = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aP = q + 6181
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto I
	}
	aQ = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, q+122397, b)
	a = m.M
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bM = m.G1
	Fn12445(m, bM+50003, 223, bM+854)
	a = m.M
	t = 0
b:
	m.G0 = b + 144
	return t
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 50046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, L+122397, b+32)
	a = m.M
	goto e
c:
	aR = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[195])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[196])))
	if aS < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cm != 60 {
		goto z
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[196]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+979556+aU<<2)+2560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	cn = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
S:
	cp = m.G2
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	C = Fn12597(m, cq, cp+7694, cr, c, cs, ct, cu)
	a = m.M
	if C == 0 {
		s = c
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		e = C
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 == 0 {
		bd = C
		be = c
		goto A
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		t = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		t = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = e
	goto b
B:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	if 1073741823 < ag {
		goto T
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag + 1
T:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	i = h
	j = aJ
	k = h
	l = h
	n = h
	o = h
	goto c
C:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ag = cj
	goto B
u:
	switch l2 + -2 {
	case 0:
		ac = 0
		goto D
	case 1:
		goto U
	default:
		goto F
	}
v:
	aa = 0
	bP = m.G1
	bQ = Fn12564(m, l3, l1+l2<<2, b+64, aa, b+112, l2, W, bP+50046, aa)
	a = m.M
	if bQ < aa {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		u = am
		goto V
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	u = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		v = ap
		goto X
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	v = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		w = as
		goto Z
	}
	bV = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < at {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	w = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		x = av
		goto ab
	}
	bX = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aw {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	x = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		y = ay
		goto ad
	}
	bZ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	y = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		z = aB
		goto af
	}
	b1 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aC {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	z = aD
af:
	if 1 < uint32(l2) {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b3 == 0 {
		bv = l2
		goto y
	}
	ab = l2 + 1
	if ab == 2 {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if b4 == 0 {
		bv = ab
		goto y
	}
	i = z
	j = u
	k = v
	l = w
	n = x
	o = y
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto w
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto x
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		aJ = ac
		goto am
	}
	b5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aH {
		goto an
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aH + 1
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
am:
	b7 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	if g < 1073741824 {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
ap:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	af = b9
aq:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if 1073741823 < af {
		goto C
	}
	cd = m.G5
	aO = af + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ag = aO
	goto B
U:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ac = A
	goto D
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	if g < 1073741822 {
		goto at
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	goto C
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	if g != 1073741823 {
		goto as
	}
	goto ap
at:
	cb = m.G5
	aN = g + 3
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	af = aN
	goto aq
G:
	aP = q + 7131
	goto H
I:
	aQ = 2
	goto J
A:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bd
	goto d
m:
	a9 = m.G1
	Fn12445(m, a9+50003, 223, a9+854)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		e = 0
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	bc = 0
	if bb != 0 {
		e = bc
		goto d
	}
	bd = bc
	be = s
	goto A
z:
	co = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aV = m.T0[co].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto K
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto m
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto m
}
func Fn12634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, q, U, B, V, C, W, D, X, E, a5, a6, F int32
	var Y, G, Z, H, aa, r, a7, a8, a9, I, ba, bb, ab, ac, J, K int32
	var bc, L, N, f, g, bd, be, bf, bg, ad, ae, bh, bi, bj, O, bk int32
	var k, af, ag, bl, bm, bn, ah, d, bo, ai, bp, aj, bq, br, c, ak int32
	var al, am, bs, P, bt, l, an, ao, bu, bv, bw, ap, e, bx, aq, by int32
	var ar, bz, bA, h, as, at, bB, bC, Q, R, au, av, aw, ax, i, n int32
	var ay, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, t int32
	var aM, aN, aO, aP, aQ, j, u, aR, aS, v, aT, aU, w, aV, aW, o int32
	var x, bD, bE, bF, y, aX, aY, z, aZ, a0, A, a1, a2, a3, p int32
	var bG, bH int64
	_, _ = a9, bF
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == S {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 23820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, r+122397, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a3 = m.G1
	Fn12445(m, a3+23777, 451, a3+854)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 23820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, x+122397, b+32)
	a = m.M
	goto c
E:
	o = g + 2
	goto b
F:
	o = g + 3
	goto b
G:
	o = l2 + K
	goto b
f:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[205])))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, O, bk)
	a = m.M
	if k == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
p:
	bo = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[206])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aj == 0 {
		goto I
	}
	bq = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	c = bq
J:
	if c == 0 {
		t = d
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[204])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[205])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if l == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	e = l
s:
	bx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[207])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ar == 0 {
		goto L
	}
	bz = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bz
M:
	if h == 0 {
		t = e
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G43
	if bB == bC {
		goto N
	}
	i = 0
	n = c
	ay = b + 80 | 4
	az = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aA = 0
	s = Fn12434(m, n, ay, az, aA)
	a = m.M
	if i == aA {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if s == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		j = aJ
		goto x
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	j = aL
x:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		p = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		p = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = j
	goto e
y:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto P
	}
	J = b + 64 + l2<<2
	K = 0
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 64 + N<<2
	g = N
R:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		o = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto S
	}
	o = g + 1
	goto b
B:
	I = 0
	ba = m.G1
	bb = Fn12564(m, l3, U, b+80, I, b+64, l2, q, ba+23820, I)
	a = m.M
	if bb < I {
		goto c
	}
	goto y
m:
	if l2 != 3 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = 0
	a5 = m.G1
	a6 = Fn12564(m, l3, U, b+80, E, b+64, l2, q, a5+23820, E)
	a = m.M
	if a6 < E {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
S:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto R
	}
	goto f
a:
	aQ = m.G1
	Fn12445(m, aQ+23777, 453, aQ+854)
	a = m.M
	j = 0
	goto x
H:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ag, bm)
	a = m.M
	if bn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn12448(m, O)
	a = m.M
	if ah == 0 {
		goto a
	}
	d = ah
	goto p
I:
	br = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	c = br
	goto J
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	goto l
K:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aa
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ao, bv)
	a = m.M
	if bw == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ap = Fn12448(m, P)
	a = m.M
	if ap == 0 {
		goto l
	}
	e = ap
	goto s
L:
	bA = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bA
	goto M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	i = R
	n = Q
	ay = b + 80
	az = 4
	goto O
}
func Fn12679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, X, bI, G, H, Y, I, Z, J, bJ, bK, aa, bL, ab, bM int32
	var ac, K, bN, v, bO, bP, bQ, w, ad, ae, x, af, L, N, ag, bR int32
	var ah, bS, ai, y, bT, aj, c, bU, ak, bV, bW, k, bX, al, am, an int32
	var bY, bZ, b0, z, ao, ap, aq, b1, b2, ar, O, b3, as, b4, at, b5 int32
	var b6, e, au, b7, b8, b9, ca, av, aw, ax, ay, cb, az, cc, aA, cd int32
	var ce, g, aB, cf, aC, cg, aD, ch, ci, l, cj, ck, A, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, cl, aM, cm, aN, cn, co, i, aO, aP, aQ, cp int32
	var cq, B, aR, P, aS, aT, aU, aV, aW, cr, aX, cs, aY, ct, cu, f int32
	var aZ, cv, a0, cw, a1, cx, cy, n, cz, cA, C, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, cB, ba, cC, bb, cD, cE, h, bc, cF, bd, cG, be, cH int32
	var cI, o, cJ, cK, D, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, p, E, bt, Q, R, S, T, bu, U, bv, V, W, bw int32
	var q, r, bx, by, bz, bA, d, bB, bC, s, t, bD, bE, j, F, bF int32
	var bG, u int32
	var cL int64
	_, _, _ = bQ, bX, b0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72885
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	al = k + 6181
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto M
	}
	am = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto O
	}
	an = k + 30144
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, k+122397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aq = m.G1
	Fn12445(m, aq+72791, 829, aq+854)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
n:
	O = 0
	if O <= ar {
		goto Q
	}
	d = 830
a:
	bB = m.G1
	Fn12445(m, bB+72791, d, bB+854)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == 0 {
		j = O
		goto h
	}
	s = bC
	t = O
o:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		j = t
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		j = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		u = j
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		u = j
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = j
	goto c
R:
	b1 = m.G31
	b2 = m.Env.PyObject_SetAttr(m, c, aj, b1)
	a = m.M
	ar = b2
	goto n
d:
	bT = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[210])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if ak == 0 {
		goto R
	}
	bV = m.G31
	bW = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bV)
	a = m.M
	ar = bW
	goto n
k:
	switch l2 + -1 {
	case 0:
		L = 0
		goto p
	case 1:
		goto S
	default:
		goto J
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	J = 0
	bJ = m.G1
	bK = Fn12564(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bJ+72885, J)
	a = m.M
	if bK < J {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa != 0 {
		K = aa
		goto T
	}
	bL = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ab {
		goto U
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	K = ac
T:
	if l2 != 0 {
		y = K
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		y = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 72885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, v+122397, b+32)
	a = m.M
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto l
I:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		y = L
		goto d
	}
	bR = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ah {
		goto Y
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	y = ai
	goto d
S:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	L = x
	goto p
K:
	al = k + 7131
	goto L
M:
	am = 1
	goto N
O:
	an = k + 122975
	goto P
Q:
	b3 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[211])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if at == 0 {
		goto aa
	}
	b5 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	e = b5
ab:
	au = 831
	if e == 0 {
		d = au
		goto a
	}
	b7 = m.G31
	if e == b7 {
		goto q
	}
	b8 = m.G30
	if e == b8 {
		goto q
	}
	b9 = m.G5
	if e != b9 {
		goto ac
	}
q:
	ca = m.G31
	aw = base.B2i32(e == ca)
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if aw == 0 {
		goto e
	}
	cb = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[212])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aA == 0 {
		goto ae
	}
	cd = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	g = cd
af:
	if g != 0 {
		goto ag
	}
	d = 832
	goto a
aa:
	b6 = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	e = b6
	goto ab
s:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	d = bA
	goto a
i:
	if q == 0 {
		d = r
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		d = r
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		d = r
		goto a
	}
	bz = q
	bA = r
	goto s
t:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		q = V
		r = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = V
	r = W
	goto i
u:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		q = S
		r = T
		goto i
	}
	U = R
	bv = bu
	V = S
	W = T
	goto t
v:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		d = E
		goto a
	}
	Q = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		U = p
		bv = Q
		V = 0
		W = E
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = p
	S = 0
	T = E
	goto u
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		d = au
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	bs = 831
	if br != 0 {
		d = bs
		goto a
	}
	bz = e
	bA = bs
	goto s
ac:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if av < 0 {
		goto ah
	}
	aw = av
	goto ad
e:
	cl = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[211])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aN == 0 {
		goto ai
	}
	cn = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	i = cn
aj:
	aO = 833
	if i == 0 {
		d = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ak:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	B = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto j
	}
	P = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		aT = P
		goto al
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS
al:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if B == 0 {
		d = aO
		goto a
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
	cr = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[212])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aY == 0 {
		goto am
	}
	ct = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	f = ct
an:
	if f != 0 {
		goto ao
	}
	d = 834
	goto a
ae:
	ce = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	g = ce
	goto af
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
ap:
	cf = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[214])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aD == 0 {
		goto aq
	}
	ch = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	l = ch
ar:
	if l != 0 {
		goto as
	}
	p = g
	E = 832
	goto v
aq:
	ci = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	l = ci
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	A = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if A == 0 {
		d = 832
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
ai:
	co = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	i = co
	goto aj
am:
	cu = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	f = cu
	goto an
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
at:
	cv = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[214])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a1 == 0 {
		goto au
	}
	cx = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	n = cx
av:
	if n != 0 {
		goto aw
	}
	R = f
	S = f
	T = 834
	goto u
au:
	cy = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	n = cy
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	C = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if C == 0 {
		d = 834
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cB = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bb == 0 {
		goto ax
	}
	cD = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = cD
ay:
	if h != 0 {
		goto az
	}
	d = 835
	goto a
ax:
	cE = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = cE
	goto ay
az:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
aA:
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[217])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if be == 0 {
		goto aB
	}
	cH = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	o = cH
aC:
	if o != 0 {
		goto aD
	}
	p = h
	E = 835
	goto v
aB:
	cI = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	o = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	D = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483645), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if D == 0 {
		d = 835
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		s = c
		t = bn
		goto o
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	s = c
	t = bp
	goto o
}
func Fn13389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ae, bR, S, T, af, U, ag, bS, ah, bT, ai, bU, aj, bV int32
	var ak, V, bW, w, bX, bY, bZ, x, al, am, y, an, W, X, ao, b0 int32
	var ap, b1, aq, i, c, j, z, b2, b3, q, ar, as, at, au, b4, b5 int32
	var A, av, aw, k, b6, ax, ay, az, b7, b8, b9, B, aA, aB, aC, l int32
	var aD, f, Y, ca, aE, aF, Z, aG, r, aH, aa, aI, aJ, aK, aL, aM int32
	var d, e, C, aN, aO, cb, cc, D, aP, aQ, aR, aS, aT, E, aU, aV int32
	var aW, aX, aY, aZ, n, F, G, cd, ce, H, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, I, a9, ba, bb, bc, bd, be, J, bf, bg, K, bh, bi int32
	var bj, L, bk, bl, bm, bn, bo, h, s, bp, g, ab, cf, bq, br, ac int32
	var bs, t, bt, ad, bu, u, v, bv, bw, bx, by, N, bz, bA, bB, bC int32
	var bD, bE, o, O, P, cg, ch, Q, bF, bG, bH, bI, bJ, bK, bL, p int32
	var bM, bN, bO, bP, R int32
	var ci int64
	_, _, _, _, _ = bZ, b6, b9, ce, ch
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	ci = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 55631
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ax = k + 6181
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 1 {
		goto U
	}
	ay = 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if l2 < 1 {
		goto W
	}
	az = k + 30144
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, k+122397, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aC = m.G1
	Fn13203(m, aC+55606, 309, aC+2479)
	a = m.M
	R = 0
h:
	m.G0 = b + 112
	return R
c:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		R = p
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		R = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	goto h
a:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(s)+92))
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	if g == ab {
		goto Y
	}
	cf = m.G5
	if g != cf {
		goto Z
	}
Y:
	if g == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	bu = 0
	u = bu
	v = bu
	bv = ab
aa:
	Fn13334(m, s, b+88, b+92, b+96)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(s)+92))
	N = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bv
	if N == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		goto E
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cg == o {
		goto E
	}
	ch = m.Env.PyException_SetTraceback(m, P, o)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = P
	if Q == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bL = m.G1
	Fn13203(m, bL+55606, h, bL+2479)
	a = m.M
	p = 0
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	Fn13334(m, l, b+108, b+104, b+100)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if D == 0 {
		goto ac
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	if E == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cd == n {
		goto I
	}
	ce = m.Env.PyException_SetTraceback(m, G, n)
	a = m.M
I:
	H = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = G
	if H == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	a4 = 312
	if n == 0 {
		h = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		h = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 312
	if a6 != 0 {
		h = a7
		goto a
	}
	bn = n
	bo = a7
ad:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto a
d:
	aM = 0
	d = aM
	e = aM
	C = Y
	goto F
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto J
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		p = q
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		p = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = q
	goto c
af:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)+92))
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = Y
	if f == Y {
		goto ag
	}
	ca = m.G5
	if f != ca {
		goto ah
	}
ag:
	if f == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto L
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if q == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
ai:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+64, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto M
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if A != 0 {
		goto ae
	}
	h = 314
	goto a
z:
	switch l2 + -1 {
	case 0:
		W = 0
		goto N
	case 1:
		goto aj
	default:
		goto R
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
A:
	bS = m.G1
	ah = 0
	bT = Fn13324(m, l3, l1+l2<<2, b+64, b+80, l2, S, bS+55631, ah)
	a = m.M
	if bT < ah {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		V = ai
		goto ak
	}
	bU = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aj {
		goto al
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aj + 1
al:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	V = ak
ak:
	if l2 != 0 {
		i = V
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		i = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 55631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, w+122397, b+32)
	a = m.M
	goto f
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto A
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < af {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = af + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto B
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if W != 0 {
		i = W
		goto e
	}
	b0 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ap {
		goto ap
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap + 1
ap:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	i = aq
	goto e
aj:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	W = y
	goto N
S:
	ax = k + 7131
	goto T
U:
	ay = 1
	goto V
W:
	az = k + 122975
	goto X
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ar:
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r != 0 {
		goto as
	}
	aa = 0
O:
	d = aa
	e = Z
	C = f
	goto F
as:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		aa = r
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	aa = r
	goto O
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = C
	if I == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	bj = 314
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		h = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		h = bj
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	bm = 314
	if bl != 0 {
		h = bm
		goto a
	}
	bn = L
	bo = bm
	goto ad
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bs + 1
at:
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t != 0 {
		goto au
	}
	ad = 0
P:
	u = ad
	v = ac
	bv = g
	goto aa
au:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		ad = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bt + 1
	ad = t
	goto P
}
