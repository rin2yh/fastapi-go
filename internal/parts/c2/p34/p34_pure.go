//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p33"
	"unsafe"
)

func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, bQ, b, bR, L, ay, ab, az, bS, bT, bU, bV, bW, N, bX, bY int32
	var bZ, ac, aA, ad, b0, b1, aB, b2, q, aC, O, b3, b4, b5, b6, b7 int32
	var e, aD, w, aE, aF, c, ae, P, x, b8, b9, ca, cb, af, j, cc int32
	var aG, cd, ce, cf, aH, aI, aJ, cg, ag, ch, y, aK, aL, ci, cj, ck int32
	var aM, f, cl, aN, cm, aO, cn, co, d, aP, aQ, aR, aS, cp, ah, cq int32
	var z, aT, aU, cr, cs, ct, aV, g, cu, aW, cv, aX, cw, cx, h, aY int32
	var aZ, a0, cy, cz, ai, aj, a1, a2, a3, a4, a5, A, r, a6, a7, s int32
	var a8, a9, ba, bb, cA, cB, ak, al, bc, bd, be, bf, t, bg, k, bh int32
	var cC, l, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, am, bs, bt, bu int32
	var an, bv, u, Q, R, S, bw, bx, ao, ap, aq, ar, as, T, U, V int32
	var W, X, by, bz, B, C, n, D, bA, bB, at, au, av, E, F, Y int32
	var G, bC, bD, bE, bF, v, H, bG, aw, I, J, bH, bI, o, p, bJ int32
	var bK, i, Z, bL, bM, aa, bN, bO, bP, K int32
	var cD int64
	_, _ = bZ, b5
	ax = 0
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bR = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ax {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 64080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104795
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, O+104387, b)
	a = m.M
a:
	bP = m.G1
	Fn2460(m, bP+64029, 1843, bP+2690)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = i
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		K = i
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		K = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = i
	goto c
K:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	e = Fn2440(m, q, b7)
	a = m.M
	if e != 0 {
		goto L
	}
	aD = 0
	u = q
	Q = aD
	R = aD
	S = 1845
e:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = 0
	ap = Q
	aq = 0
	ar = R
	as = S
M:
	if ap == 0 {
		B = ao
		C = aq
		n = ar
		D = as
		goto f
	}
	T = ao
	U = ap
	V = aq
	W = ar
	X = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = T
	C = V
	n = W
	D = X
f:
	if n == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if C == 0 {
		v = B
		H = D
		goto d
	}
	at = B
	au = C
	av = D
p:
	E = at
	F = 0
	Y = au
	G = av
O:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if F == 0 {
		v = E
		H = G
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		v = E
		H = G
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		v = E
		H = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	H = G
d:
	bG = m.G1
	Fn2460(m, bG+64029, H, bG+2690)
	a = m.M
	aw = 0
	if e == aw {
		o = v
		p = aw
		goto h
	}
	I = v
	J = aw
r:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		o = I
		p = J
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		o = I
		p = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
h:
	if o == 0 {
		i = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		i = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
i:
	ad = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	aB = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	q = Fn2439(m, b1, b+64, aB, b2, aB)
	a = m.M
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn2460(m, aC+64029, 1845, aC+2690)
	a = m.M
	i = 0
	goto b
m:
	if l2 != 1 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
H:
	bU = m.G1
	bV = Fn2662(m, l3, ay, b+64, b+60, l2, L, bU+64080)
	a = m.M
	if bV < 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 64080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104795
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, N+104387, b+32)
	a = m.M
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bS = m.G1
	bT = Fn2662(m, l3, ay, b+64, b+60, l2, L, bS+64080)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto n
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto R
	}
	an = 1847
t:
	bv = m.G1
	Fn2460(m, bv+64029, an, bv+2690)
	a = m.M
	I = c
	J = 0
	goto r
R:
	ae = 1847
	P = 0
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	af = Fn2448(m, x+682824, P, b8, P, b9, ca, cb)
	a = m.M
	if af == 0 {
		u = c
		Q = 0
		R = P
		S = ae
		goto e
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		u = c
		Q = af
		R = P
		S = ae
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cc))) = af
	aG = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[8])))
	cf = m.Env.PyDict_SetItem(m, c, ce, j)
	a = m.M
	if !(aG <= cf) {
		u = c
		Q = aG
		R = j
		S = ae
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aJ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ag, ch)
	a = m.M
	if y == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		f = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	f = y
v:
	cl = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto T
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	d = cn
U:
	if d != 0 {
		goto V
	}
	aP = 0
	T = c
	U = f
	V = aP
	W = aP
	X = 1848
	goto N
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto w
	}
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aL, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	an = 1848
	goto t
w:
	aM = Fn2463(m, ag)
	a = m.M
	if aM != 0 {
		f = aM
		goto v
	}
	an = 1848
	goto t
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	co = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	d = co
	goto U
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if z == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
y:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto Y
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cw
Z:
	aY = 1850
	if h == 0 {
		E = c
		F = g
		Y = d
		G = aY
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G22
	if cy == cz {
		goto aa
	}
	a5 = b + 68
	A = h
	r = 0
	a6 = -2147483648
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn2447(m, A, a5, a6)
	a = m.M
	if r == a7 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if s == 0 {
		at = c
		au = d
		av = aY
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = m.G22
	if cA == cB {
		goto ac
	}
	t = d
	bg = b + 64 | 4
	k = 0
	bh = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[12])))
	if l == 0 {
		bs = s
		bt = t
		bu = k
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
af:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, l)
	a = m.M
	if k == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bj != 0 {
		I = c
		J = bj
		goto r
	}
	am = 0
	bs = am
	bt = am
	bu = am
ae:
	ao = c
	ap = bs
	aq = bt
	ar = bu
	as = 1848
	goto M
E:
	at = c
	au = d
	av = 1850
	goto p
X:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ag
	}
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aU, cs)
	a = m.M
	if ct == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aV = Fn2463(m, ah)
	a = m.M
	if aV == 0 {
		goto E
	}
	g = aV
	goto y
Y:
	cx = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cx
	goto Z
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	a5 = b + 64
	A = ai
	r = aj
	a6 = 1
	goto ab
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
ak:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	t = ak
	bg = b + 64
	k = al
	bh = 2
	goto ad
}
func Fn3135(m *base.Module, l0 int32) int32 {
	a := m.M
	var lr, b, ls, dV, lt, lu, lv, dW, dX, cv, cR, dY, dZ, d0, d1, d2 int32
	var d3, cS, lw, lx, ly, lz, cT, d4, cU, d5, lA, d6, cV, lB, d7, lC int32
	var d8, d9, ea, eb, ec, ed, ee, cW, P, bP, ef, eg, cX, lD, lE, a9 int32
	var cw, aO, lF, lG, eh, ei, lH, ej, ek, cY, bQ, lI, lJ, cZ, cx, c0 int32
	var c1, cy, cz, c2, c3, cA, c4, lK, el, em, cB, lL, cC, en, eo, lM int32
	var ep, eq, c5, cD, er, es, et, c6, c7, eu, ev, ew, ex, ey, c8, ez int32
	var eA, lN, lO, lP, eB, lQ, eC, lR, eD, bR, eE, eF, eG, eH, lS, lT int32
	var eI, lU, lV, lW, lX, lY, c9, lZ, l1, l2, l3, da, l4, l5, eJ, l6 int32
	var l7, ap, db, l8, l9, ma, mb, mc, md, me, mf, C, mg, cE, mh, mi int32
	var mj, eK, mk, dc, Q, dd, eL, eM, ba, eN, bb, eO, ml, mm, mn, eP int32
	var eQ, bc, eR, mo, mp, mq, eS, eT, bd, eU, mr, ms, mt, eV, eW, eX int32
	var eY, aP, mu, mv, mw, mx, my, mz, mA, eZ, be, bf, mB, mC, mD, mE int32
	var mF, mG, de, e0, bg, mH, mI, mJ, e1, e2, e3, e4, e5, df, mK, dg int32
	var mL, R, dh, e6, e7, bh, e8, bi, e9, mM, mN, mO, fa, fb, bj, fc int32
	var mP, mQ, mR, fd, fe, bk, ff, mS, mT, mU, fg, fh, fi, fj, di, mV int32
	var fk, mW, ah, fl, fm, cF, fn, bl, fo, mX, mY, mZ, fp, fq, bm, fr int32
	var m0, m1, m2, fs, ft, fu, fv, dj, m3, m4, m5, aQ, fw, m6, fx, bn int32
	var fy, m7, m8, m9, fz, fA, fB, fC, na, nb, ai, nc, nd, ne, nf, fD int32
	var fE, dk, fF, fG, fH, fI, dl, ng, nh, ni, aR, fJ, nj, fK, bo, fL int32
	var nk, nl, nm, fM, fN, fO, fP, dm, nn, no, np, aS, fQ, nq, fR, bp int32
	var fS, nr, ns, nt, fT, fU, fV, fW, dn, nu, nv, nw, aT, fX, nx, fY int32
	var bq, fZ, ny, nz, nA, f0, f1, f2, f3, nB, nC, aj, cG, nD, nE, aU int32
	var nF, nG, br, f4, aV, f5, f6, f7, f8, nH, nI, bs, f9, ga, bt, gb int32
	var gc, gd, ge, do, gf, nJ, aW, gg, bu, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, nK, nL, nM, dp, gt, gu, gv, nN, nO, bS, nP, nQ int32
	var bv, gw, gx, gy, gz, nR, nS, nT, dq, gA, gB, nU, nV, bw, dr, nW int32
	var gC, nX, aX, gD, bx, gE, gF, gG, gH, gI, gJ, gK, gL, gM, cH, gN int32
	var nY, nZ, n0, ds, gO, gP, n1, n2, aY, gQ, n3, n4, by, bz, gR, gS int32
	var gT, gU, D, gV, gW, gX, gY, z, gZ, g0, g1, bT, G, g2, g3, g4 int32
	var n5, A, g5, n6, n7, g6, g7, V, g8, g9, n8, n9, oa, ob, W, ha int32
	var hb, oc, od, oe, hc, hd, of, og, oh, he, bU, oi, oj, ok, ol, ak int32
	var om, hf, hg, hh, hi, hj, hk, on, oo, op, hl, oq, or, hm, hn, ho int32
	var hp, os, ot, aZ, ou, hq, hr, ov, ow, ox, hs, ht, hu, hv, hw, hx int32
	var hy, hz, oy, oz, aD, cI, dt, oA, oB, bA, oC, bB, hA, hB, bC, hC int32
	var hD, hE, hF, hG, hH, hI, E, hJ, hK, hL, e, hM, hN, hO, p, hP int32
	var du, hQ, oD, oE, c, hR, oF, oG, hS, hT, oH, oI, hU, hV, hW, oJ int32
	var oK, hX, dv, aE, J, hY, oL, oM, oN, oO, H, hZ, h0, oP, oQ, oR int32
	var h1, h2, oS, oT, oU, h3, h4, oV, oW, oX, h5, h6, oY, oZ, o0, h7 int32
	var bV, o1, o2, o3, o4, al, o5, h8, h9, ia, ib, ic, id, o6, o7, o8 int32
	var ie, o9, pa, ig, ih, ii, ij, bW, Y, ik, il, pb, pc, pd, im, in int32
	var pe, pf, pg, dw, bX, ph, pi, pj, pk, aq, pl, bY, pm, pn, po, io int32
	var pp, pq, ip, iq, ir, is, cJ, ar, it, iu, pr, ps, pt, iv, bZ, pu int32
	var pv, pw, px, as, py, b0, pz, pA, pB, iw, pC, pD, ix, iy, iz, iA int32
	var cK, at, iB, iC, pE, pF, pG, dx, b1, pH, pI, pJ, pK, au, pL, b2 int32
	var pM, pN, pO, iD, pP, pQ, iE, iF, iG, iH, cL, av, iI, iJ, pR, pS int32
	var pT, iK, b3, pU, pV, pW, pX, aw, pY, b4, pZ, p0, p1, iL, p2, p3 int32
	var iM, iN, iO, iP, cM, ax, iQ, iR, p4, p5, p6, dy, b5, p7, p8, p9 int32
	var qa, ay, qb, b6, qc, qd, qe, iS, qf, qg, iT, iU, iV, iW, qh, qi int32
	var a0, iX, qj, iY, iZ, qk, ql, qm, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var qn, qo, a1, dz, i8, qp, qq, bD, bE, i9, ja, jb, jc, F, jd, je int32
	var jf, x, jg, jh, ji, y, jj, dA, jk, qr, qs, f, jl, qt, qu, jm int32
	var jn, qv, qw, jo, jp, jq, qx, qy, jr, dB, am, I, dC, qz, qA, qB int32
	var qC, B, js, jt, qD, qE, qF, ju, jv, qG, qH, qI, jw, jx, qJ, qK int32
	var qL, jy, jz, qM, qN, qO, jA, jB, qP, qQ, qR, dD, b7, qS, qT, qU int32
	var qV, an, qW, jC, jD, jE, jF, jG, jH, qX, qY, qZ, jI, q0, q1, jJ int32
	var jK, jL, jM, b8, Z, jN, jO, q2, q3, q4, jP, jQ, q5, q6, q7, jR int32
	var b9, q8, q9, ra, rb, az, rc, ca, rd, re, rf, jS, rg, rh, jT, jU int32
	var jV, jW, a2, S, dE, jX, ri, rj, rk, X, jY, jZ, rl, rm, rn, j0 int32
	var j1, ro, rp, rq, j2, cb, rr, rs, rt, ru, ao, rv, j3, j4, j5, j6 int32
	var j7, j8, rw, rx, ry, j9, rz, rA, ka, kb, kc, kd, rB, rC, a3, rD int32
	var ke, kf, rE, rF, rG, kg, kh, ki, kj, kk, kl, km, kn, aa, ko, dF int32
	var kp, rH, rI, rJ, kq, kr, rK, rL, rM, dG, cc, rN, rO, rP, rQ, aF int32
	var rR, cd, ks, rS, rT, rU, kt, ku, T, cN, kv, rV, rW, rX, kw, rY int32
	var rZ, r0, kx, r1, r2, r3, ce, r4, ky, r5, r6, r7, aA, r8, r9, dH int32
	var kz, cf, kA, kB, sa, sb, sc, dI, kC, kD, U, kE, cO, kF, sd, se int32
	var sf, kG, kH, sg, sh, si, kI, kJ, sj, sk, sl, dJ, cg, sm, sn, so int32
	var sp, aB, sq, sr, dK, kK, ch, kL, ss, st, su, kM, kN, bF, kO, sv int32
	var sw, sx, kP, kQ, K, L, N, O, ci, cj, ck, cl, cm, kR, kS, kT int32
	var dL, dM, dN, dO, bG, bH, bI, bJ, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, aG, aH, aI, dP, ab, ac, cP, r, s, t, u, v, w int32
	var i, j, q, k, l, n, o, k5, k6, k7, k8, bK, bL, bM, bN, bO int32
	var aJ, aK, aL, aM, aN, k9, la, cn, co, cp, cq, a4, a5, a6, a7, lb int32
	var lc, cr, cs, ct, cu, a8, ld, le, ad, ae, af, ag, lf, lg, lh, sy int32
	var sz, sA, dQ, dR, li, lj, lk, ll, d, g, h, sB, lm, sC, sD, dS int32
	var ln, cQ, sE, lo, lp, sF, sG, sH, sI, aC, sJ, sK, lq, dT, dU int32
	var sL, sM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lA, om, ou, o5, pl, py, pL, pY, qb, qj, qW, rc, rv, rD, rR, r8
	_ = sq
	lr = m.G0
	b = lr - 256
	m.G0 = b
	ls = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[13])))
	if dV == 0 {
		goto bn
	}
	if dV != l0 {
		goto bo
	}
	dT = 0
	dU = b
C:
	m.G0 = dU + 256
	return dT
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dW + 1
bp:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[13]))) = l0
	cv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[14]))) = cv
	cR = 0
	if cv != 0 {
		goto bq
	}
	d = b
	g = cR
	h = 1
a:
	sB = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[13])))
	if lm == 0 {
		goto br
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[14])))
	if g^1|base.B2i32(sD == 0) != 0 {
		cQ = lm
		goto bs
	}
	dS = m.G1
	Fn3157(m, dS+33256, h, dS+1858)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[13])))
	if ln == 0 {
		aC = d
		goto h
	}
	cQ = ln
bs:
	sE = m.G1
	*(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[13]))) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lo {
		aC = d
		goto h
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lp
	if lp != 0 {
		aC = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aC = d
h:
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[13])))
	if sK != 0 {
		goto bt
	}
	lq = -1
bu:
	dT = lq
	dU = aC
	goto C
bo:
	lt = m.G1
	lu = m.G6
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+102069)
	a = m.M
	dT = -1
	dU = b
	goto C
bq:
	dY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dY {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dY + 1
bv:
	dZ = m.G1
	d0 = m.Env.PyImport_AddModuleRef(m, dZ+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[15]))) = d0
	if d0 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d1 = m.G1
	d2 = m.Env.PyImport_AddModuleRef(m, d1+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[16]))) = d2
	if d2 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d3 = 0
	cS = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[13])))
	lx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[15])))
	ly = m.Env.PyObject_SetAttrString(m, lw, cS+79008, lx)
	a = m.M
	if !(d3 <= ly) {
		d = b
		g = d3
		h = 1
		goto a
	}
	lz = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(lz)))
	if cT&-65536 == 51314688 {
		goto bw
	}
	d4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(d4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 33261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 43003
	d5 = b + 48
	lA = m.Env.PyOS_snprintf(m, d5, int32(200), cU+57353, b+d4)
	a = m.M
	d6 = 1
	cV = 0
	lB = m.Env.PyErr_WarnEx(m, cV, d5, d6)
	a = m.M
	if lB < cV {
		d = b
		g = cV
		h = d6
		goto a
	}
bw:
	d7 = 0
	lC = m.G1
	d8 = m.Env.PyTuple_New(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[17]))) = d8
	if d8 == 0 {
		d = b
		g = d7
		h = 1
		goto a
	}
	d9 = 0
	ea = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, ea+104795, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[18]))) = eb
	if eb == 0 {
		d = b
		g = d9
		h = 1
		goto a
	}
	ec = 0
	ed = m.G1
	ee = m.Env.PyUnicode_FromStringAndSize(m, ed+104795, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[19]))) = ee
	if ee == 0 {
		d = b
		g = ec
		h = 1
		goto a
	}
	cW = 0
	P = m.Env.PyBytes_FromStringAndSize(m, cW, int32(4244))
	a = m.M
	if P == cW {
		d = b
		g = cW
		h = 1
		goto a
	}
	bP = P + 16
	ef = 0
	eg = ef
	cX = ef
bx:
	lD = m.G1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(lD+275792+cX))))
	a9 = eg
	cw = lE | 65280
	aO = cX + 1
by:
	if cw&1 == 0 {
		goto bz
	}
	lF = m.G1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF+275792+aO))))
	*(*uint8)(unsafe.Add(a, uint32(bP+a9))) = uint8(lG)
	eh = 1
	cy = a9 + eh
	cz = aO + eh
bA:
	if 4244 <= uint32(cy) {
		goto bB
	}
	if cw&512 == 0 {
		eg = cy
		cX = cz
		goto bx
	}
	a9 = cy
	cw = int32(uint32(cw) >> 1)
	aO = cz
	goto by
bB:
	if cz != 2176 {
		goto bC
	}
	c2 = 0
	c3 = c2
	cA = c2
	c4 = c2
bD:
	lK = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(lK+275024+cA))))
	em = 0
	cB = m.Env.PyUnicode_DecodeUTF8(m, bP+c3, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	if cB == em {
		cC = cB
		goto D
	}
	if uint32(c4) < 40 {
		cC = cB
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = lL
D:
	if cC != 0 {
		goto bE
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	d = b
	g = 0
	h = 1
	goto a
bz:
	ei = aO + 2
	lH = m.G1
	ej = lH + 275792 + aO
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	cY = ek & 255
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej+1))))
	if ek <= -1 {
		goto bF
	}
	cZ = ei
	cx = bQ
	c0 = cY
F:
	c1 = cx + 3
	if c1 == 0 {
		goto bG
	}
	base.MemoryCopy(m, bP+a9, bP+(a9-(c0+cx))+-3, c1)
bG:
	cy = c1 + a9
	cz = cZ
	goto bA
bF:
	if !(base.I32_extend8_s(bQ) < 0) {
		cZ = ei
		cx = bQ & 31
		c0 = bQ<<2&384 + cY
		goto F
	}
	lI = m.G1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI+275792+aO+2))))
	cZ = aO + 3
	cx = lJ
	c0 = bQ<<7&16256 + cY
	goto F
G:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = b
	g = lk
	h = ll
	goto a
bC:
	sy = m.G1
	sz = m.G6
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	m.Env.PyErr_SetString(m, sA, sy+56996)
	a = m.M
	dQ = 0
	dR = 1
	li = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < li {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lj
	if lj != 0 {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lk = dQ
	ll = dR
	goto G
bH:
	c5 = ep
	cD = -84
bI:
	er = m.G1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+275696+cD+84))))
	et = m.Env.PyBytes_FromStringAndSize(m, bP+c5, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er+815668+cD+1040))) = et
	if et != 0 {
		goto bJ
	}
	c6 = 0
	c7 = 1
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		d = b
		g = c6
		h = c7
		goto a
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev == 0 {
		lk = c6
		ll = c7
		goto G
	}
	d = b
	g = c6
	h = c7
	goto a
bE:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+815668+cA+284))) = cC
	ep = c3 + el
	eq = c4 + 1
	if eq != 168 {
		c3 = ep
		cA = cA + 4
		c4 = eq
		goto bD
	}
	goto bH
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	c8 = 284
bL:
	ez = 0
	eA = 1
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN+815668+c8)))
	lP = m.Env.PyObject_Hash(m, lO)
	a = m.M
	if lP == -1 {
		d = b
		g = ez
		h = eA
		goto a
	}
	eB = c8 + 4
	if eB != 1040 {
		c8 = eB
		goto bL
	}
	lQ = m.G1
	eC = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[20]))) = eC
	if eC == 0 {
		d = b
		g = ez
		h = eA
		goto a
	}
	lR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lR
	eD = 1
	bR = m.Env.PyTuple_Pack(m, eD, b)
	a = m.M
	if bR == 0 {
		goto bM
	}
	eE = m.G1
	eF = Fn3136(m, 0, eE+686432, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[21]))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eG {
		eI = eF
		goto bN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH
	if eH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bO:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[21])))
	eI = lT
bN:
	if eI != 0 {
		goto I
	}
bM:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto I
	}
	d = b
	g = 1
	h = eD
	goto a
bJ:
	ew = cD + 4
	if ew != 0 {
		c5 = c5 + es
		cD = ew
		goto bI
	}
	goto bK
I:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV != 0 {
		goto d
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto d
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[22])))
	if lY == 0 {
		goto bP
	}
	c9 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[13])))
	l1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[23])))
	l2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[24])))
	l3 = m.Env.PyObject_SetAttr(m, lZ, l1, l2)
	a = m.M
	if l3 < 0 {
		goto d
	}
bP:
	da = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if da == 0 {
		goto d
	}
	l4 = m.G1
	l5 = m.Env.PyDict_GetItemString(m, da, l4+33261)
	a = m.M
	if l5 != 0 {
		goto bQ
	}
	eJ = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[13])))
	l7 = m.Env.PyDict_SetItemString(m, da, eJ+33261, l6)
	a = m.M
	if l7 < 0 {
		goto d
	}
bQ:
	ap = m.G1
	db = m.G10
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[28]))) = ap + 816620
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))) = ap + 816488
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[30]))) = ap + 816464
	l8 = Fn3137(m)
	a = m.M
	if l8 < 0 {
		goto d
	}
	l9 = Fn3138(m)
	a = m.M
	if l9 < 0 {
		goto d
	}
	ma = Fn3139(m)
	a = m.M
	if ma < 0 {
		goto d
	}
	mb = Fn3140(m)
	a = m.M
	if mb < 0 {
		goto d
	}
	mc = Fn3141(m)
	a = m.M
	if mc < 0 {
		goto d
	}
	md = Fn3142(m)
	a = m.M
	if md < 0 {
		goto d
	}
	me = Fn3143(m)
	a = m.M
	if me < 0 {
		goto d
	}
	mf = Fn3144(m)
	a = m.M
	if mf < 0 {
		goto d
	}
	C = 1
	mg = Fn3145(m)
	a = m.M
	if 0 <= mg {
		goto bR
	}
	d = b
	g = C
	h = 1
	goto a
d:
	lh = 1
	d = b
	g = lh
	h = lh
	goto a
bR:
	cE = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	eK = 3
	mk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	dc = 0
	Q = Fn3146(m, mk, b+48, eK, dc, dc)
	a = m.M
	if Q == dc {
		d = b
		g = C
		h = eK
		goto a
	}
	dd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[33])))
	eM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[32])))
	ba = 3
	eN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[31])))
	bb = Fn3147(m, Q, eN)
	a = m.M
	if bb == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eO = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[14])))
	mn = m.Env.PyDict_SetItem(m, mm, eN, bb)
	a = m.M
	if mn < eO {
		K = bb
		L = ba
		N = Q
		O = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eP {
		goto J
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ
	if eQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
J:
	bc = Fn3147(m, Q, eM)
	a = m.M
	if bc == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eR = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[14])))
	mq = m.Env.PyDict_SetItem(m, mp, eM, bc)
	a = m.M
	if mq < eR {
		K = bc
		L = ba
		N = Q
		O = eR
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = Fn3147(m, Q, eL)
	a = m.M
	if bd == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eU = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[14])))
	mt = m.Env.PyDict_SetItem(m, ms, eL, bd)
	a = m.M
	if mt < eU {
		K = bd
		L = ba
		N = Q
		O = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	eX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	aP = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[41])))
	eZ = 0
	be = Fn3146(m, mA, b+48, 6, eZ, eZ)
	a = m.M
	if be != 0 {
		goto bS
	}
	d = b
	g = C
	h = 4
	goto a
g:
	lf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lf {
		d = ad
		g = ae
		h = af
		goto a
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lg
	if lg != 0 {
		d = ad
		g = ae
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = ad
	g = ae
	h = af
	goto a
o:
	if a8 == 0 {
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ld {
		goto r
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = le
	if le != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
r:
	if cu == 0 {
		d = cr
		g = cs
		h = ct
		goto a
	}
	ad = cr
	ae = cs
	af = ct
	ag = cu
	goto g
l:
	lb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lb {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lc
	if lc != 0 {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	cr = b
	cs = C
	ct = a4
	cu = a5
	a8 = a6
	goto o
p:
	if cq == 0 {
		cr = b
		cs = C
		ct = cn
		cu = co
		a8 = cp
		goto o
	}
	a4 = cn
	a5 = co
	a6 = cp
	a7 = cq
	goto l
j:
	k9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k9 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = la
	if la != 0 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	cn = aJ
	co = aL
	cp = aM
	cq = aN
	goto p
m:
	if bL == 0 {
		cn = bK
		co = bM
		cp = bN
		cq = bO
		goto p
	}
	aJ = bK
	aK = bL
	aL = bM
	aM = bN
	aN = bO
	goto j
b:
	k5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k5 {
		goto N
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k6
	if k6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if i == 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bK = j
	bL = k
	bM = l
	bN = n
	bO = o
	goto m
c:
	i = 0
	j = r
	q = s
	k = t
	l = u
	n = v
	o = w
	goto b
f:
	cP = 0
	r = ab
	s = ac
	t = cP
	u = cP
	v = cP
	w = cP
	goto c
i:
	dP = 0
	r = aG
	s = aH
	t = dP
	u = aI
	v = dP
	w = dP
	goto c
O:
	k4 = 0
	r = k0
	s = k1
	t = k2
	u = k3
	v = k4
	w = k4
	goto c
P:
	r = 23
	s = z
	t = V
	u = g9
	v = A
	w = G
	goto c
Q:
	kZ = 0
	r = kV
	s = kW
	t = kZ
	u = kZ
	v = kX
	w = kY
	goto c
R:
	r = aE
	s = e
	t = hY
	u = c
	v = J
	w = p
	goto c
k:
	kU = 0
	r = bG
	s = bH
	t = kU
	u = bI
	v = kU
	w = bJ
	goto c
s:
	dO = 0
	r = dL
	s = dM
	t = dO
	u = dO
	v = dN
	w = dO
	goto c
S:
	i = f
	j = 76
	q = x
	k = 0
	l = y
	n = kS
	o = kT
	goto b
n:
	kR = 0
	i = ci
	j = cj
	q = ck
	k = kR
	l = cl
	n = cm
	o = kR
	goto b
e:
	ci = K
	cj = L
	ck = N
	cl = O
	cm = 0
	goto n
bS:
	bf = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mG
	de = 0
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b+48+de)))
	bg = Fn3147(m, be, e0)
	a = m.M
	if bg == 0 {
		goto T
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[14])))
	mJ = m.Env.PyDict_SetItem(m, mI, e0, bg)
	a = m.M
	if mJ < 0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
U:
	e3 = de + 4
	if e3 != 24 {
		de = e3
		goto bT
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
V:
	df = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mK
	sL = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sL
	dg = 0
	mL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[44])))
	R = Fn3146(m, mL, b+48, 3, dg, dg)
	a = m.M
	if R != 0 {
		goto bU
	}
	d = b
	g = C
	h = 6
	goto a
W:
	fH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fH {
		goto X
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fI
	if fI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if fG == 0 {
		goto q
	}
	dl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[46])))
	ni = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[47])))
	aR = Fn3146(m, nh, b+48, 1, ni, 2)
	a = m.M
	if aR != 0 {
		goto bV
	}
	d = b
	g = 1
	h = 12
	goto a
T:
	fF = 0
	ci = bg
	cj = 4
	ck = be
	cl = fF
	cm = fF
	goto n
bU:
	dh = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[48])))
	e7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[43])))
	bh = 6
	e8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[42])))
	bi = Fn3147(m, R, e8)
	a = m.M
	if bi == 0 {
		aG = bh
		aH = R
		aI = dg
		goto i
	}
	e9 = 0
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[14])))
	mO = m.Env.PyDict_SetItem(m, mN, e8, bi)
	a = m.M
	if mO < e9 {
		K = bi
		L = bh
		N = R
		O = e9
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fa {
		goto Y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fb
	if fb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	bj = Fn3147(m, R, e7)
	a = m.M
	if bj == 0 {
		ab = bh
		ac = R
		goto f
	}
	fc = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[14])))
	mR = m.Env.PyDict_SetItem(m, mQ, e7, bj)
	a = m.M
	if mR < fc {
		K = bj
		L = bh
		N = R
		O = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Z:
	bk = Fn3147(m, R, e6)
	a = m.M
	if bk == 0 {
		ab = bh
		ac = R
		goto f
	}
	ff = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[14])))
	mU = m.Env.PyDict_SetItem(m, mT, e6, bk)
	a = m.M
	if mU < ff {
		K = bk
		L = bh
		N = R
		O = ff
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	di = m.G1
	sM = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sM
	mV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[50])))
	fk = 2
	mW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[51])))
	ah = Fn3146(m, mV, b+48, fk, mW, fk)
	a = m.M
	if ah == 0 {
		d = b
		g = C
		h = 8
		goto a
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[52])))
	cF = 8
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[49])))
	bl = Fn3147(m, ah, fn)
	a = m.M
	if bl == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fo = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[14])))
	mZ = m.Env.PyDict_SetItem(m, mY, fn, bl)
	a = m.M
	if mZ < fo {
		K = bl
		L = cF
		N = ah
		O = fo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	bm = Fn3147(m, ah, fm)
	a = m.M
	if bm == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fr = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[14])))
	m2 = m.Env.PyDict_SetItem(m, m1, fm, bm)
	a = m.M
	if m2 < fr {
		K = bm
		L = cF
		N = ah
		O = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto ad
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	dj = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[54])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[55])))
	aQ = Fn3146(m, m4, b+48, 1, m5, 2)
	a = m.M
	if aQ == 0 {
		d = b
		g = 1
		h = 9
		goto a
	}
	fw = 9
	m6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[53])))
	bn = Fn3147(m, aQ, fx)
	a = m.M
	if bn == 0 {
		ab = fw
		ac = aQ
		goto f
	}
	fy = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[14])))
	m9 = m.Env.PyDict_SetItem(m, m8, fx, bn)
	a = m.M
	if m9 < fy {
		K = bn
		L = fw
		N = aQ
		O = fy
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[35])))
	ai = Fn3148(m, nb)
	a = m.M
	if ai == 0 {
		d = b
		g = 1
		h = 11
		goto a
	}
	nc = m.G12
	if ai == nc {
		goto ah
	}
	nd = m.G11
	if ai == nd {
		goto ah
	}
	ne = m.G5
	if ai != ne {
		goto bW
	}
ah:
	nf = m.G12
	fG = base.B2i32(ai == nf)
	goto W
bW:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if fD <= fE {
		fG = fE
		goto W
	}
	dk = 0
	r = 11
	s = ai
	t = dk
	u = fD
	v = dk
	w = dk
	goto c
q:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[40])))
	aj = Fn3148(m, nC)
	a = m.M
	if aj != 0 {
		goto bX
	}
	d = b
	g = 1
	h = 17
	goto a
bV:
	fJ = 12
	nj = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[45])))
	bo = Fn3147(m, aR, fK)
	a = m.M
	if bo == 0 {
		ab = fJ
		ac = aR
		goto f
	}
	fL = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[14])))
	nm = m.Env.PyDict_SetItem(m, nl, fK, bo)
	a = m.M
	if nm < fL {
		K = bo
		L = fJ
		N = aR
		O = fL
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fM {
		goto ai
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fN
	if fN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	fO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fO {
		goto aj
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fP
	if fP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	dm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[57])))
	np = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	aS = Fn3146(m, no, b+48, 1, np, 2)
	a = m.M
	if aS == 0 {
		d = b
		g = 1
		h = 13
		goto a
	}
	fQ = 13
	nq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[56])))
	bp = Fn3147(m, aS, fR)
	a = m.M
	if bp == 0 {
		ab = fQ
		ac = aS
		goto f
	}
	fS = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[14])))
	nt = m.Env.PyDict_SetItem(m, ns, fR, bp)
	a = m.M
	if nt < fS {
		K = bp
		L = fQ
		N = aS
		O = fS
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto ak
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ak:
	fV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fV {
		goto al
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fW
	if fW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	dn = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[60])))
	nw = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61])))
	aT = Fn3146(m, nv, b+48, 1, nw, 2)
	a = m.M
	if aT == 0 {
		d = b
		g = 1
		h = 14
		goto a
	}
	fX = 14
	nx = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[59])))
	bq = Fn3147(m, aT, fY)
	a = m.M
	if bq == 0 {
		ab = fX
		ac = aT
		goto f
	}
	fZ = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[14])))
	nA = m.Env.PyDict_SetItem(m, nz, fY, bq)
	a = m.M
	if nA < fZ {
		K = bq
		L = fX
		N = aT
		O = fZ
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto am
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto q
bX:
	cG = 17
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[48])))
	aU = Fn3148(m, nE)
	a = m.M
	if aU != 0 {
		goto bY
	}
	f9 = 0
bZ:
	ga = 0
	aJ = cG
	aK = aj
	aL = f9
	aM = ga
	aN = ga
	goto j
b0:
	bt = Fn3149(m, aV, bs)
	a = m.M
	if bt != 0 {
		goto b1
	}
	aJ = cG
	aK = aj
	aL = aV
	aM = bs
	aN = 0
	goto j
bY:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[53])))
	br = Fn3148(m, nG)
	a = m.M
	if br == 0 {
		f4 = 0
		aJ = cG
		aK = aj
		aL = f4
		aM = f4
		aN = aU
		goto j
	}
	aV = Fn3149(m, aU, br)
	a = m.M
	if aV == 0 {
		aJ = cG
		aK = aj
		aL = 0
		aM = br
		aN = aU
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f5 {
		goto an
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f6
	if f6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	f7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f7 {
		goto ao
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f8
	if f8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[43])))
	bs = Fn3148(m, nI)
	a = m.M
	if bs != 0 {
		goto b0
	}
	f9 = aV
	goto bZ
b1:
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ap:
	gd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aq:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	gf = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nJ
	aW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[63])))
	if aW == do {
		gp = aj
		gq = bt
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gg {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg + 1
b3:
	bu = m.Env.PyObject_Vectorcall(m, aj, b+52, int32(-2147483647), aW)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto ar
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ar:
	gj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gj {
		goto as
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gk
	if gk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if bu != 0 {
		goto b4
	}
	gn = 0
	gp = gn
	gq = gn
b2:
	gJ = 17
	gK = gp
	gL = do
	gM = gq
b5:
	bK = gJ
	bL = gK
	bM = 0
	bN = gL
	bO = gM
	goto m
b6:
	cH = 0
	gN = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[14])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[64])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, bx)
	a = m.M
	if cH <= n0 {
		goto b7
	}
	ds = 0
	r = 19
	s = bx
	t = ds
	u = cH
	v = ds
	w = ds
	goto c
b4:
	gr = 0
	gs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[14])))
	nL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[62])))
	nM = m.Env.PyDict_SetItem(m, nK, nL, bu)
	a = m.M
	if !(gr <= nM) {
		dp = 0
		r = 17
		s = bu
		t = dp
		u = gr
		v = dp
		w = dp
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	gv = 18
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[40])))
	bS = Fn3148(m, nO)
	a = m.M
	if bS == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nQ
	bv = Fn3150(m, bS, b+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
av:
	if bv == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	gy = 0
	gz = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[14])))
	nS = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[65])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, bv)
	a = m.M
	if !(gy <= nT) {
		dq = 0
		r = 18
		s = bv
		t = dq
		u = gy
		v = dq
		w = dq
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gA {
		goto aw
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gB
	if gB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aw:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[40])))
	bw = Fn3148(m, nV)
	a = m.M
	if bw == 0 {
		d = b
		g = 1
		h = 19
		goto a
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	nW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nW
	gC = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nX
	aX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[66])))
	if aX == dr {
		gI = bw
		goto b8
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD + 1
b9:
	bx = m.Env.PyObject_Vectorcall(m, bw, b+52, int32(-2147483647), aX)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ax:
	gG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	if bx != 0 {
		goto b6
	}
	gI = 0
b8:
	gJ = 19
	gK = gI
	gL = 0
	gM = dr
	goto b5
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto az
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[39])))
	aY = Fn3148(m, n2)
	a = m.M
	if aY == 0 {
		d = b
		g = 1
		h = 22
		goto a
	}
	gQ = 22
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[64])))
	by = Fn3148(m, n4)
	a = m.M
	if by == 0 {
		aG = gQ
		aH = aY
		aI = cH
		goto i
	}
	bz = Fn3151(m, aY, by)
	a = m.M
	if bz == 0 {
		k0 = gQ
		k1 = aY
		k2 = by
		k3 = cH
		goto O
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gR {
		goto aA
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gS
	if gS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gT {
		goto aB
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gU
	if gU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		gV = 0
		a4 = 22
		a5 = gV
		a6 = gV
		a7 = bz
		goto l
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gW {
		goto aC
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX
	if gX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aC:
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gY + 1
ca:
	z = Fn3152(m, D)
	a = m.M
	if z == 0 {
		gZ = 0
		aJ = 22
		aK = D
		aL = gZ
		aM = gZ
		aN = D
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	bT = 22
	G = Fn3153(m, z)
	a = m.M
	if G == 0 {
		k0 = bT
		k1 = z
		k2 = D
		k3 = 0
		goto O
	}
	g2 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[67])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[68])))
	A = Fn3154(m, G, z, g4, g4, n5, g2)
	a = m.M
	if A == 0 {
		r = bT
		s = z
		t = D
		u = g2
		v = 0
		w = G
		goto c
	}
	if z == D {
		goto cb
	}
	g5 = 0
	n6 = m.G1
	n7 = m.Env.PyDict_SetItemString(m, A, n6+79956, D)
	a = m.M
	if n7 < g5 {
		r = bT
		s = z
		t = D
		u = g5
		v = A
		w = G
		goto c
	}
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		g8 = 0
		r = 23
		s = z
		t = g8
		u = g8
		v = A
		w = G
		goto c
	}
	g9 = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[69])))
	oa = m.G49
	ob = m.Env.PyDict_SetItem(m, V, n9, oa)
	a = m.M
	if ob < g9 {
		goto P
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto P
	}
	ha = 0
	hb = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[69])))
	od = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[70])))
	oe = m.Env.PyDict_SetItem(m, W, oc, od)
	a = m.M
	if !(ha <= oe) {
		i = W
		j = 23
		q = z
		k = V
		l = ha
		n = A
		o = G
		goto b
	}
	hc = 0
	hd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[71])))
	og = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[72])))
	oh = m.Env.PyDict_SetItem(m, W, of, og)
	a = m.M
	if !(hc <= oh) {
		i = W
		j = 23
		q = z
		k = V
		l = hc
		n = A
		o = G
		goto b
	}
	he = 0
	bU = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[73])))
	oj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[68])))
	ok = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[14])))
	ol = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[74])))
	ak = Fn3155(m, bU+686224, oi, he, oj, ok, ol)
	a = m.M
	if ak == 0 {
		i = W
		j = 23
		q = z
		k = V
		l = he
		n = A
		o = G
		goto b
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = V
	hf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hf {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hf + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = W
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hg + 1
cd:
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hh {
		goto aF
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hi
	if hi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	hj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	on = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oo = m.G10
	op = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[75])))
	if on != oo {
		goto ce
	}
	oq = m.Env.PyDict_SetItem(m, A, hl, ak)
	a = m.M
	hm = oq
cf:
	hn = 0
	if hn <= hm {
		goto cg
	}
	r = 23
	s = z
	t = hn
	u = ak
	v = A
	w = G
	goto c
ce:
	or = m.Env.PyObject_SetItem(m, A, hl, ak)
	a = m.M
	hm = or
	goto cf
cg:
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto aH
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[67])))
	aZ = Fn3156(m, G, ot, z, A)
	a = m.M
	if aZ == 0 {
		kV = bT
		kW = z
		kX = A
		kY = G
		goto Q
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	hq = 0
	hr = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[14])))
	ow = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[67])))
	ox = m.Env.PyDict_SetItem(m, ov, ow, aZ)
	a = m.M
	if ox < hq {
		r = bT
		s = z
		t = hq
		u = aZ
		v = A
		w = G
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	hu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hu {
		goto aJ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hv
	if hv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto aL
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[33])))
	aD = Fn3148(m, oz)
	a = m.M
	if aD == 0 {
		d = b
		g = 1
		h = 26
		goto a
	}
	cI = 0
	dt = 26
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[36])))
	bA = Fn3148(m, oB)
	a = m.M
	if bA == cI {
		aG = dt
		aH = aD
		aI = cI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	oC = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oC
	bB = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bB == 0 {
		bG = dt
		bH = aD
		bI = cI
		bJ = bA
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hA {
		goto aM
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hB
	if hB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aM:
	bC = Fn3151(m, aD, bB)
	a = m.M
	if bC == 0 {
		hC = 0
		r = dt
		s = aD
		t = hC
		u = cI
		v = bB
		w = hC
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hD {
		goto aN
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hE
	if hE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	hF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hH = 26
	hI = 0
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		a4 = hH
		a5 = hI
		a6 = 0
		a7 = bC
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hJ {
		goto aP
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hK
	if hK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	hL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hL + 1
ch:
	e = Fn3152(m, E)
	a = m.M
	if e == 0 {
		a4 = hH
		a5 = hI
		a6 = E
		a7 = E
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	hO = 0
	p = Fn3153(m, e)
	a = m.M
	if p == 0 {
		hP = 0
		r = 26
		s = e
		t = hO
		u = hP
		v = E
		w = hP
		goto c
	}
	du = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[76])))
	oD = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[68])))
	oE = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[77])))
	c = Fn3154(m, p, e, hQ, hQ, oD, oE)
	a = m.M
	if c == 0 {
		r = 26
		s = e
		t = hO
		u = 0
		v = E
		w = p
		goto c
	}
	if e == E {
		goto ci
	}
	hR = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, c, oF+79956, E)
	a = m.M
	if !(hR <= oG) {
		r = 26
		s = e
		t = hR
		u = c
		v = E
		w = p
		goto c
	}
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hS {
		goto aR
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if hT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = m.G10
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[78])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[79])))
	if oH != oI {
		goto cj
	}
	oJ = m.Env.PyDict_SetItem(m, c, hW, hV)
	a = m.M
	hX = oJ
ck:
	dv = 0
	if dv <= hX {
		goto cl
	}
	r = 31
	s = e
	t = 0
	u = c
	v = dv
	w = p
	goto c
cj:
	oK = m.Env.PyObject_SetItem(m, c, hW, hV)
	a = m.M
	hX = oK
	goto ck
cl:
	aE = 33
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		r = aE
		s = e
		t = 0
		u = c
		v = dv
		w = p
		goto c
	}
	hY = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[80])))
	oN = m.G5
	oO = m.Env.PyDict_SetItem(m, J, oM, oN)
	a = m.M
	if oO < hY {
		goto R
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		goto R
	}
	hZ = 0
	h0 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[81])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[82])))
	oR = m.Env.PyDict_SetItem(m, H, oP, oQ)
	a = m.M
	if !(hZ <= oR) {
		i = H
		j = aE
		q = e
		k = hZ
		l = c
		n = J
		o = p
		goto b
	}
	h1 = 0
	h2 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[83])))
	oT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[49])))
	oU = m.Env.PyDict_SetItem(m, H, oS, oT)
	a = m.M
	if !(h1 <= oU) {
		i = H
		j = aE
		q = e
		k = h1
		l = c
		n = J
		o = p
		goto b
	}
	h3 = 0
	h4 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[80])))
	oW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[84])))
	oX = m.Env.PyDict_SetItem(m, H, oV, oW)
	a = m.M
	if !(h3 <= oX) {
		i = H
		j = aE
		q = e
		k = h3
		l = c
		n = J
		o = p
		goto b
	}
	h5 = 0
	h6 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[71])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[85])))
	o0 = m.Env.PyDict_SetItem(m, H, oY, oZ)
	a = m.M
	if !(h5 <= o0) {
		i = H
		j = aE
		q = e
		k = h5
		l = c
		n = J
		o = p
		goto b
	}
	h7 = 0
	bV = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[68])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	al = Fn3155(m, bV+686240, o1, h7, o2, o3, o4)
	a = m.M
	if al == 0 {
		i = H
		j = aE
		q = e
		k = h7
		l = c
		n = J
		o = p
		goto b
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = J
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h8 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = H
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h9 + 1
cn:
	ia = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ia {
		goto aS
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ib
	if ib != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	ic = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ic {
		goto aT
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = id
	if id != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aT:
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o7 = m.G10
	o8 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[88])))
	if o6 != o7 {
		goto co
	}
	o9 = m.Env.PyDict_SetItem(m, c, ie, al)
	a = m.M
	ig = o9
cp:
	ih = 0
	if ih <= ig {
		goto cq
	}
	r = aE
	s = e
	t = al
	u = c
	v = ih
	w = p
	goto c
co:
	pa = m.Env.PyObject_SetItem(m, c, ie, al)
	a = m.M
	ig = pa
	goto cp
cq:
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	bW = 45
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bG = bW
		bH = e
		bI = c
		bJ = p
		goto k
	}
	ik = 0
	il = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[89])))
	pc = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[82])))
	pd = m.Env.PyDict_SetItem(m, Y, pb, pc)
	a = m.M
	if pd < ik {
		r = bW
		s = e
		t = Y
		u = c
		v = ik
		w = p
		goto c
	}
	im = 0
	in = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[71])))
	pf = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[36])))
	pg = m.Env.PyDict_SetItem(m, Y, pe, pf)
	a = m.M
	if pg < im {
		r = bW
		s = e
		t = Y
		u = c
		v = im
		w = p
		goto c
	}
	dw = 0
	bX = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[90])))
	pi = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	pj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[14])))
	pk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	aq = Fn3155(m, bX+686256, ph, dw, pi, pj, pk)
	a = m.M
	if aq == dw {
		r = bW
		s = e
		t = Y
		u = c
		v = dw
		w = p
		goto c
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G10
	po = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[92])))
	if pm != pn {
		goto cr
	}
	pp = m.Env.PyDict_SetItem(m, c, io, aq)
	a = m.M
	ip = pp
cs:
	iq = 0
	if iq <= ip {
		goto ct
	}
	i = aq
	j = bW
	q = e
	k = 0
	l = c
	n = iq
	o = p
	goto b
cr:
	pq = m.Env.PyObject_SetItem(m, c, io, aq)
	a = m.M
	ip = pq
	goto cs
ct:
	ir = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aV:
	cJ = 48
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bG = cJ
		bH = e
		bI = c
		bJ = p
		goto k
	}
	it = 0
	iu = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[71])))
	ps = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[70])))
	pt = m.Env.PyDict_SetItem(m, ar, pr, ps)
	a = m.M
	if !(it <= pt) {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = it
		o = p
		goto b
	}
	iv = 0
	bZ = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[93])))
	pv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	pw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[14])))
	px = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	as = Fn3155(m, bZ+686272, pu, iv, pv, pw, px)
	a = m.M
	if as == 0 {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = iv
		o = p
		goto b
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
	if b0 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G10
	pB = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[95])))
	if pz != pA {
		goto cu
	}
	pC = m.Env.PyDict_SetItem(m, c, iw, as)
	a = m.M
	ix = pC
cv:
	iy = 0
	if ix < iy {
		r = cJ
		s = e
		t = as
		u = c
		v = iy
		w = p
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aW:
	cK = 51
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		bG = cK
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iB = 0
	iC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[71])))
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[96])))
	pG = m.Env.PyDict_SetItem(m, at, pE, pF)
	a = m.M
	if pG < iB {
		r = cK
		s = e
		t = at
		u = c
		v = iB
		w = p
		goto c
	}
	dx = 0
	b1 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[97])))
	pI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[68])))
	pJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[14])))
	pK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[98])))
	au = Fn3155(m, b1+686288, pH, dx, pI, pJ, pK)
	a = m.M
	if au == dx {
		r = cK
		s = e
		t = at
		u = c
		v = dx
		w = p
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
	if b2 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pN = m.G10
	pO = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[99])))
	if pM != pN {
		goto cw
	}
	pP = m.Env.PyDict_SetItem(m, c, iD, au)
	a = m.M
	iE = pP
cx:
	iF = 0
	if iF <= iE {
		goto cy
	}
	i = au
	j = cK
	q = e
	k = 0
	l = c
	n = iF
	o = p
	goto b
cu:
	pD = m.Env.PyObject_SetItem(m, c, iw, as)
	a = m.M
	ix = pD
	goto cv
cw:
	pQ = m.Env.PyObject_SetItem(m, c, iD, au)
	a = m.M
	iE = pQ
	goto cx
cy:
	iG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iG {
		goto aX
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iH
	if iH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	cL = 54
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		bG = cL
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iI = 0
	iJ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[71])))
	pS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[42])))
	pT = m.Env.PyDict_SetItem(m, av, pR, pS)
	a = m.M
	if !(iI <= pT) {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iI
		o = p
		goto b
	}
	iK = 0
	b3 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[100])))
	pV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	pW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[14])))
	pX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[101])))
	aw = Fn3155(m, b3+686304, pU, iK, pV, pW, pX)
	a = m.M
	if aw == 0 {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iK
		o = p
		goto b
	}
	pY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
	if b4 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p0 = m.G10
	p1 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[102])))
	if pZ != p0 {
		goto cz
	}
	p2 = m.Env.PyDict_SetItem(m, c, iL, aw)
	a = m.M
	iM = p2
cA:
	iN = 0
	if iM < iN {
		r = cL
		s = e
		t = aw
		u = c
		v = iN
		w = p
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iO {
		goto aY
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iP
	if iP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	cM = 65
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		bG = cM
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iQ = 0
	iR = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[71])))
	p5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[103])))
	p6 = m.Env.PyDict_SetItem(m, ax, p4, p5)
	a = m.M
	if p6 < iQ {
		r = cM
		s = e
		t = ax
		u = c
		v = iQ
		w = p
		goto c
	}
	dy = 0
	b5 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[104])))
	p8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[68])))
	p9 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[14])))
	qa = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105])))
	ay = Fn3155(m, b5+686320, p7, dy, p8, p9, qa)
	a = m.M
	if ay == dy {
		r = cM
		s = e
		t = ax
		u = c
		v = dy
		w = p
		goto c
	}
	qb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	qc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qd = m.G10
	qe = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[106])))
	if qc != qd {
		goto cB
	}
	qf = m.Env.PyDict_SetItem(m, c, iS, ay)
	a = m.M
	iT = qf
cC:
	iU = 0
	if iU <= iT {
		goto cD
	}
	i = ay
	j = cM
	q = e
	k = 0
	l = c
	n = iU
	o = p
	goto b
cz:
	p3 = m.Env.PyObject_SetItem(m, c, iL, aw)
	a = m.M
	iM = p3
	goto cA
cB:
	qg = m.Env.PyObject_SetItem(m, c, iS, ay)
	a = m.M
	iT = qg
	goto cC
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[76])))
	a0 = Fn3156(m, p, qi, e, c)
	a = m.M
	if a0 == 0 {
		iX = 0
		r = 26
		s = e
		t = iX
		u = c
		v = iX
		w = p
		goto c
	}
	qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	iY = 0
	iZ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[14])))
	ql = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[76])))
	qm = m.Env.PyDict_SetItem(m, qk, ql, a0)
	a = m.M
	if !(iY <= qm) {
		i = a0
		j = 26
		q = e
		k = 0
		l = c
		n = iY
		o = p
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto a2
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i6 {
		goto a3
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i7
	if i7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[37])))
	a1 = Fn3148(m, qo)
	a = m.M
	if a1 == 0 {
		d = b
		g = 1
		h = 76
		goto a
	}
	dz = 0
	i8 = 76
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[62])))
	bD = Fn3148(m, qq)
	a = m.M
	if bD == dz {
		dL = i8
		dM = a1
		dN = dz
		goto s
	}
	bE = Fn3151(m, a1, bD)
	a = m.M
	if bE == 0 {
		kV = i8
		kW = a1
		kX = dz
		kY = bD
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i9 {
		goto a4
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ja
	if ja != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	jb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jb {
		goto a5
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jc
	if jc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		ad = b
		ae = C
		af = 76
		ag = bE
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jd {
		goto a6
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = je
	if je != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = jf + 1
cE:
	x = Fn3152(m, F)
	a = m.M
	if x == 0 {
		a4 = 76
		a5 = F
		a6 = 0
		a7 = F
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jg {
		goto a7
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jh
	if jh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a7:
	ji = 0
	y = Fn3153(m, x)
	a = m.M
	if y == 0 {
		jj = 0
		r = 76
		s = x
		t = jj
		u = jj
		v = ji
		w = F
		goto c
	}
	dA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[107])))
	qr = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[68])))
	qs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[108])))
	f = Fn3154(m, y, x, jk, jk, qr, qs)
	a = m.M
	if f == 0 {
		r = 76
		s = x
		t = 0
		u = y
		v = ji
		w = F
		goto c
	}
	if x == F {
		goto cF
	}
	jl = 0
	qt = m.G1
	qu = m.Env.PyDict_SetItemString(m, f, qt+79956, F)
	a = m.M
	if qu < jl {
		kS = jl
		kT = F
		goto S
	}
cF:
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jm {
		goto a8
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jn
	if jn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	qv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qw = m.G10
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[109])))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[79])))
	if qv != qw {
		goto cG
	}
	qx = m.Env.PyDict_SetItem(m, f, jq, jp)
	a = m.M
	jr = qx
cH:
	dB = 0
	if dB <= jr {
		goto cI
	}
	ci = f
	cj = 81
	ck = x
	cl = y
	cm = dB
	goto n
cG:
	qy = m.Env.PyObject_SetItem(m, f, jq, jp)
	a = m.M
	jr = qy
	goto cH
cI:
	am = 83
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ci = f
		cj = am
		ck = x
		cl = y
		cm = dB
		goto n
	}
	dC = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[80])))
	qB = m.G5
	qC = m.Env.PyDict_SetItem(m, I, qA, qB)
	a = m.M
	if !(dC <= qC) {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	js = 0
	jt = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[81])))
	qE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[82])))
	qF = m.Env.PyDict_SetItem(m, B, qD, qE)
	a = m.M
	if qF < js {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = js
		o = I
		goto b
	}
	ju = 0
	jv = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[83])))
	qH = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[49])))
	qI = m.Env.PyDict_SetItem(m, B, qG, qH)
	a = m.M
	if qI < ju {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = ju
		o = I
		goto b
	}
	jw = 0
	jx = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[110])))
	qK = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[111])))
	qL = m.Env.PyDict_SetItem(m, B, qJ, qK)
	a = m.M
	if qL < jw {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jw
		o = I
		goto b
	}
	jy = 0
	jz = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[80])))
	qN = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[112])))
	qO = m.Env.PyDict_SetItem(m, B, qM, qN)
	a = m.M
	if qO < jy {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jy
		o = I
		goto b
	}
	jA = 0
	jB = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[71])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[85])))
	qR = m.Env.PyDict_SetItem(m, B, qP, qQ)
	a = m.M
	if qR < jA {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jA
		o = I
		goto b
	}
	dD = 0
	b7 = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[113])))
	qT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	qU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[14])))
	qV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[114])))
	an = Fn3155(m, b7+686336, qS, dD, qT, qU, qV)
	a = m.M
	if an == dD {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = dD
		o = I
		goto b
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = I
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jC + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = B
	jD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jD {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jD + 1
cK:
	jE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jE {
		goto a9
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jF
	if jF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	jG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jG {
		goto ba
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jH
	if jH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	qX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qY = m.G10
	qZ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[88])))
	if qX != qY {
		goto cL
	}
	q0 = m.Env.PyDict_SetItem(m, f, jI, an)
	a = m.M
	jJ = q0
cM:
	jK = 0
	if jK <= jJ {
		goto cN
	}
	i = f
	j = am
	q = x
	k = 0
	l = y
	n = an
	o = jK
	goto b
cL:
	q1 = m.Env.PyObject_SetItem(m, f, jI, an)
	a = m.M
	jJ = q1
	goto cM
cN:
	jL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jL {
		goto bb
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jM
	if jM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	b8 = 96
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		K = f
		L = b8
		N = x
		O = y
		goto e
	}
	jN = 0
	jO = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[115])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[82])))
	q4 = m.Env.PyDict_SetItem(m, Z, q2, q3)
	a = m.M
	if !(jN <= q4) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jN
		goto b
	}
	jP = 0
	jQ = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[71])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[85])))
	q7 = m.Env.PyDict_SetItem(m, Z, q5, q6)
	a = m.M
	if !(jP <= q7) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jP
		goto b
	}
	jR = 0
	b9 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[116])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	ra = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[14])))
	rb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[117])))
	az = Fn3155(m, b9+686352, q8, jR, q9, ra, rb)
	a = m.M
	if az == 0 {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jR
		goto b
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = Z
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca + 1
	if ca == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	rd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	re = m.G10
	rf = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[118])))
	if rd != re {
		goto cO
	}
	rg = m.Env.PyDict_SetItem(m, f, jS, az)
	a = m.M
	jT = rg
cP:
	jU = 0
	if jU <= jT {
		goto cQ
	}
	i = f
	j = b8
	q = x
	k = az
	l = y
	n = jU
	o = 0
	goto b
cO:
	rh = m.Env.PyObject_SetItem(m, f, jS, az)
	a = m.M
	jT = rh
	goto cP
cQ:
	jV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jV {
		goto bc
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jW
	if jW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bc:
	a2 = 111
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		K = f
		L = a2
		N = x
		O = y
		goto e
	}
	dE = 0
	jX = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[69])))
	rj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[20])))
	rk = m.Env.PyDict_SetItem(m, S, ri, rj)
	a = m.M
	if !(dE <= rk) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	jY = 0
	jZ = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[69])))
	rm = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[70])))
	rn = m.Env.PyDict_SetItem(m, X, rl, rm)
	a = m.M
	if !(jY <= rn) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = jY
		goto b
	}
	j0 = 0
	j1 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[71])))
	rp = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[119])))
	rq = m.Env.PyDict_SetItem(m, X, ro, rp)
	a = m.M
	if !(j0 <= rq) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j0
		goto b
	}
	j2 = 0
	cb = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	rs = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[68])))
	rt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[14])))
	ru = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	ao = Fn3155(m, cb+686368, rr, j2, rs, rt, ru)
	a = m.M
	if ao == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j2
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = S
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = j3 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = X
	j4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = j4 + 1
cS:
	j5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j5 {
		goto bd
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j6
	if j6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	j7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j7 {
		goto be
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j8
	if j8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
be:
	rw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rx = m.G10
	ry = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[106])))
	if rw != rx {
		goto cT
	}
	rz = m.Env.PyDict_SetItem(m, f, j9, ao)
	a = m.M
	ka = rz
cU:
	kb = 0
	if kb <= ka {
		goto cV
	}
	i = f
	j = a2
	q = x
	k = 0
	l = y
	n = kb
	o = ao
	goto b
cT:
	rA = m.Env.PyObject_SetItem(m, f, j9, ao)
	a = m.M
	ka = rA
	goto cU
cV:
	kc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kc {
		goto bf
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kd
	if kd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[107])))
	a3 = Fn3156(m, y, rC, x, f)
	a = m.M
	if a3 == 0 {
		ci = f
		cj = 76
		ck = x
		cl = y
		cm = 0
		goto n
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	ke = 0
	kf = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[14])))
	rF = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[107])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, a3)
	a = m.M
	if rG < ke {
		kS = ke
		kT = a3
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kg {
		goto bg
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kh
	if kh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ki = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ki {
		goto bh
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kj
	if kj != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bi
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	km = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < km {
		goto bj
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kn
	if kn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bj:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		g = 1
		h = 121
		goto a
	}
	ko = 0
	dF = 121
	kp = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[122])))
	rI = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[59])))
	rJ = m.Env.PyDict_SetItem(m, aa, rH, rI)
	a = m.M
	if rJ < ko {
		aG = dF
		aH = aa
		aI = ko
		goto i
	}
	kq = 0
	kr = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[71])))
	rL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[85])))
	rM = m.Env.PyDict_SetItem(m, aa, rK, rL)
	a = m.M
	if rM < kq {
		aG = dF
		aH = aa
		aI = kq
		goto i
	}
	dG = 0
	cc = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123])))
	rO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[68])))
	rP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[14])))
	rQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[124])))
	aF = Fn3155(m, cc+686384, rN, dG, rO, rP, rQ)
	a = m.M
	if aF == dG {
		dL = dF
		dM = aa
		dN = dG
		goto s
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aa
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
	if cd == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	ks = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[14])))
	rT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[123])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, aF)
	a = m.M
	if !(0 <= rU) {
		ad = b
		ae = C
		af = 121
		ag = aF
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kt {
		goto bk
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ku
	if ku != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bk:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = b
		g = 1
		h = 160
		goto a
	}
	cN = 160
	kv = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[125])))
	rW = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[126])))
	rX = m.Env.PyDict_SetItem(m, T, rV, rW)
	a = m.M
	if rX < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kw = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[127])))
	rZ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[128])))
	r0 = m.Env.PyDict_SetItem(m, T, rY, rZ)
	a = m.M
	if r0 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kx = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[71])))
	r2 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[85])))
	r3 = m.Env.PyDict_SetItem(m, T, r1, r2)
	a = m.M
	if r3 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	ce = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[129])))
	ky = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[68])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[14])))
	r7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[130])))
	aA = Fn3155(m, ce+686400, r4, ky, r5, r6, r7)
	a = m.M
	if aA == ky {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	r9 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = dH
	kz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kz {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kz + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = T
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	if cf == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	kA = 0
	kB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[14])))
	sb = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[129])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, aA)
	a = m.M
	if !(kA <= sc) {
		dI = 0
		r = 160
		s = aA
		t = dI
		u = kA
		v = dI
		w = dI
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto bl
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kD
	if kD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bl:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = b
		g = 1
		h = 201
		goto a
	}
	kE = 0
	cO = 201
	kF = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[125])))
	se = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[132])))
	sf = m.Env.PyDict_SetItem(m, U, sd, se)
	a = m.M
	if sf < kE {
		aG = cO
		aH = U
		aI = kE
		goto i
	}
	kG = 0
	kH = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[127])))
	sh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[128])))
	si = m.Env.PyDict_SetItem(m, U, sg, sh)
	a = m.M
	if si < kG {
		aG = cO
		aH = U
		aI = kG
		goto i
	}
	kI = 0
	kJ = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[71])))
	sk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[85])))
	sl = m.Env.PyDict_SetItem(m, U, sj, sk)
	a = m.M
	if sl < kI {
		aG = cO
		aH = U
		aI = kI
		goto i
	}
	dJ = 0
	cg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[133])))
	sn = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[68])))
	so = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[14])))
	sp = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
	aB = Fn3155(m, cg+686416, sm, dJ, sn, so, sp)
	a = m.M
	if aB == dJ {
		dL = cO
		dM = U
		dN = dJ
		goto s
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	sr = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = dK
	kK = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kK {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kK + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = U
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch + 1
	if ch == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	kL = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[14])))
	st = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[133])))
	su = m.Env.PyDict_SetItem(m, ss, st, aB)
	a = m.M
	if !(0 <= su) {
		ad = b
		ae = C
		af = 201
		ag = aB
		goto g
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kM {
		goto bm
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kN
	if kN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bm:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	kO = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[14])))
	sw = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[135])))
	sx = m.Env.PyDict_SetItem(m, sv, sw, bF)
	a = m.M
	if !(0 <= sx) {
		ad = b
		ae = C
		af = 1
		ag = bF
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kP {
		aC = b
		goto h
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kQ
	if kQ != 0 {
		aC = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aC = b
	goto h
br:
	sF = m.Env.PyErr_Occurred(m)
	a = m.M
	if sF != 0 {
		aC = d
		goto h
	}
	sG = m.G1
	sH = m.G3
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	m.Env.PyErr_SetString(m, sI, sG+33256)
	a = m.M
	aC = d
	goto h
bt:
	lq = 0
	goto bu
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dy, nr, b, dz, ns, nt, nu, bq, E, e7, cR, e8, nv, nw, dA, bY int32
	var bZ, nx, as, cS, e9, fa, fb, dB, cT, cU, fc, e, c, fd, fe, ff int32
	var fg, fh, fi, ny, nz, dC, b0, fj, fk, dD, dE, fl, fm, av, cV, cW int32
	var cX, fn, aw, fo, fp, fq, fr, fs, S, nA, ft, nB, fu, nC, nD, g int32
	var fv, fw, fx, b1, nE, nF, br, fy, fz, dF, fA, nG, dG, nH, b2, fB int32
	var fC, nI, nJ, nK, fD, X, fE, nL, dH, nM, b3, fF, fG, nN, nO, nP int32
	var fH, Y, fI, nQ, dI, nR, b4, fJ, fK, nS, nT, nU, fL, Z, fM, nV int32
	var dJ, nW, b5, fN, fO, nX, nY, nZ, fP, aa, dK, am, fQ, fR, n0, fS int32
	var fT, fU, n1, fV, fW, fX, fY, cY, n2, fZ, f0, f1, n3, f2, f3, an int32
	var f4, f5, f6, f7, n4, n5, n6, n7, f8, f9, ga, gb, gc, cZ, n8, n9 int32
	var gd, b6, oa, ob, L, dL, oc, ge, gf, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, c0, gg, c1, oo, dM, c2, gh, n, op, oq, N, dN int32
	var or, gi, gj, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, c3, gk int32
	var dO, oD, c4, dP, gl, r, ax, oE, oF, O, dQ, dR, oG, gm, gn, oH int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, c5, oS, c6, dS, gp, x int32
	var oT, oU, P, gq, dT, oV, gr, gs, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, c7, gt, o7, c8, dU, gu, Q, o8, o9, ay, pa, gv, pb int32
	var gw, pc, pd, F, gx, gy, dV, pe, gz, gA, pf, pg, ph, pi, pj, pk int32
	var pl, pm, pn, po, pp, c9, pq, dW, da, gB, ao, b7, pr, gC, ps, pt int32
	var pu, pv, pw, px, py, pz, gD, gE, b8, b9, ca, cb, gF, gG, gH, gI int32
	var gJ, cc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aX, pA, pB, pC int32
	var db, dc, gU, gV, gW, gX, cd, gY, dX, gZ, g0, ce, g1, g2, g3, g4 int32
	var dY, dd, g5, g6, pD, g7, pE, g8, pF, pG, g9, dZ, ha, aY, pH, hb int32
	var pI, hc, pJ, pK, hd, he, hf, hg, hh, hi, aZ, hj, pL, hk, pM, hl int32
	var pN, pO, hm, hn, ho, hp, hq, hr, hs, pP, ht, pQ, pR, hu, hv, hw int32
	var hx, hy, pS, hz, pT, pU, hA, hB, d0, hC, pV, pW, az, pX, pY, cf int32
	var cg, hD, hE, d1, d2, hF, hG, a0, ch, de, df, hH, T, hI, hJ, d3 int32
	var i, ap, pZ, d4, hK, p0, p1, d5, hL, p2, hM, p3, p4, p5, p6, p7 int32
	var p8, aA, d6, hN, hO, aB, R, o, y, p, z, f, A, j, B, s int32
	var C, q, D, aC, d7, aq, a1, hP, p9, qa, qb, k, hQ, hR, hS, d int32
	var hT, hU, hV, hW, hX, hY, qc, qd, bs, d8, hZ, h0, h1, qe, qf, qg int32
	var qh, qi, qj, qk, ql, h2, h3, qm, a2, h4, h5, h6, h7, qn, h8, qo int32
	var h9, qp, qq, a3, ia, ib, ic, id, ie, ig, qr, qs, a4, qt, ih, qu int32
	var ii, qv, qw, ij, ik, il, im, qx, in, qy, io, qz, qA, a5, ip, iq int32
	var ir, is, it, iu, qB, qC, a6, qD, iv, qE, iw, qF, qG, ix, iy, iz int32
	var iA, d9, ci, qH, qI, a7, qJ, qK, bt, ea, iB, iC, iD, iE, at, qL int32
	var iF, qM, qN, qO, iG, qP, iH, qQ, qR, a8, iI, qS, iJ, iK, iL, iM int32
	var bu, dg, qT, qU, a9, iN, qV, qW, eb, qX, qY, ec, aD, iO, ed, ee int32
	var iP, iQ, iR, iS, aE, qZ, iT, q0, q1, q2, iU, q3, iV, q4, q5, ba int32
	var iW, q6, iX, iY, iZ, i0, i1, q7, q8, bb, i2, q9, ra, bc, i3, rb int32
	var rc, cj, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ef, eg, eh, ei int32
	var ej, je, ck, cl, cm, cn, jf, co, cp, cq, ek, el, em, en, jg, U int32
	var jh, ji, rd, jj, re, jk, rf, rg, bd, rh, jl, ri, jm, rj, rk, be int32
	var jn, jo, jp, jq, rl, rm, eo, ep, h, jr, rn, js, ro, jt, rp, rq int32
	var bf, rr, ju, rs, jv, rt, ru, bv, jw, jx, jy, jz, jA, jB, jC, rv int32
	var jD, rw, jE, rx, ry, eq, l, jF, jG, rz, jH, rA, jI, rB, rC, er int32
	var rD, jJ, rE, jK, rF, rG, bg, jL, dh, jM, jN, jO, jP, jQ, rH, jR int32
	var rI, jS, rJ, rK, bh, jT, jU, rL, jV, jW, jX, jY, aF, jZ, j0, j1 int32
	var j2, rM, j3, j4, j5, j6, di, rN, rO, bw, rP, es, j7, j8, aG, rQ int32
	var j9, rR, rS, rT, rU, bx, ka, rV, kb, kc, kd, ke, rW, kf, rX, kg int32
	var rY, rZ, ar, kh, ki, r0, r1, kj, dj, kk, kl, km, kn, ko, kp, kq int32
	var r2, kr, r3, ks, r4, r5, bi, kt, r6, ku, r7, kv, r8, r9, bj, kw int32
	var kx, ky, kz, kA, kB, sa, kC, sb, kD, sc, sd, dk, kE, et, se, kF int32
	var kG, eu, kH, kI, dl, kJ, kK, sf, by, dm, sg, kL, kM, kN, kO, sh int32
	var si, bz, sj, ev, kP, kQ, aH, sk, kR, sl, sm, sn, so, bA, kS, sp int32
	var kT, kU, kV, kW, sq, kX, sr, kY, ss, st, ew, kZ, su, k0, sv, k1 int32
	var sw, sx, bk, k2, dn, k3, k4, k5, k6, k7, aI, k8, k9, la, lb, sy int32
	var lc, ld, le, lf, sz, lg, sA, lh, sB, sC, bl, li, sD, lj, sE, lk int32
	var sF, sG, bm, ll, lm, ln, lo, lp, lq, lr, sH, ls, sI, lt, sJ, sK int32
	var lu, do, sL, sM, bB, aJ, lv, sN, lw, sO, sP, ex, lx, ly, lz, lA int32
	var aK, sQ, lB, sR, sS, ey, sT, ez, lC, lD, sU, sV, sW, lE, sX, lF int32
	var sY, sZ, bn, eA, s0, lG, s1, lH, s2, s3, bo, lI, lJ, lK, lL, lM int32
	var lN, s4, lO, s5, lP, s6, s7, bp, eB, cr, lQ, lR, eC, s8, s9, lS int32
	var lT, ta, lU, tb, lV, tc, td, lW, cs, te, tf, bC, aL, tg, lX, th int32
	var ti, lY, eD, lZ, l3, l4, l5, aM, tj, l6, tk, tl, eE, tm, l7, l8 int32
	var eF, l9, ma, mb, eG, dp, dq, eH, eI, mc, md, me, mf, mg, mh, mi int32
	var mj, ct, cu, eJ, eK, mk, ml, mm, mn, eL, eM, mo, mp, t, u, v int32
	var w, mq, mr, ms, mt, mu, mv, eN, eO, mw, mx, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, my, dr, ds, dt, eY, eZ, e0, e1, e2, e3, mz, du int32
	var dv, cv, cw, cx, cy, cz, cA, cB, V, W, mA, cC, cD, cE, cF, e4 int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, cG, aN, aO, au, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, mM, mN, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, e5, mO, mP, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, ab, G, ac, ad, ae, H, I, J, K, af, ag, ah, ai, aj, ak int32
	var al, dw, mQ, mR, mS, mT, mU, mV, dx, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, bO, e6, bP, bQ, bR, bS, bT, bU, bV, bW, bX, m5, m6, m7 int32
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no int32
	var tn, to, np, nq int64
	var tp float64
	_ = p5
	dy = 0
	nr = m.G0
	b = nr - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[138])))
	bq = Fn7641(m, nu, b+16, 2)
	a = m.M
	if bq != 0 {
		goto b8
	}
	E = 0
	ab = E
	G = dy
	ac = E
	ad = E
	ae = 62
	H = E
	I = E
	J = E
	K = E
	af = E
	ag = E
	ah = E
	ai = E
	aj = E
	ak = E
	al = E
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dw == 0 {
		goto v
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		goto v
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mR
	if mR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	mS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mS {
		goto w
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mT
	if mT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	mU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mU {
		goto x
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mV
	if mV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx == 0 {
		goto y
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mW {
		goto y
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mX
	if mX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mY {
		goto z
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mZ
	if mZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if J == 0 {
		goto A
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m0 {
		goto A
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m1
	if m1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < m2 {
		goto B
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = m3
	if m3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	m4 = m.G1
	Fn7649(m, m4+75466, ae, m4+1729)
	a = m.M
	bO = ab
	e6 = 0
	bP = ac
	bQ = ad
	bR = af
	bS = ag
	bT = ah
	bU = ai
	bV = aj
	bW = ak
	bX = al
ak:
	if bX == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if bP == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bU == 0 {
		goto G
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nd {
		goto G
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ne
	if ne != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	if bT == 0 {
		goto H
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nf {
		goto H
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ng
	if ng != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
H:
	if bO == 0 {
		goto I
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nh {
		goto I
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ni
	if ni != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
I:
	if bQ == 0 {
		goto J
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nj {
		goto J
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nk
	if nk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
J:
	if bS == 0 {
		goto K
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nl {
		goto K
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nm
	if nm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
K:
	if bR == 0 {
		goto L
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nn {
		goto L
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = no
	if no != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
L:
	m.G0 = b + 80
	return e6
b8:
	e7 = b + 20
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	e8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	dA = cR
	bY = cR
	bZ = cR
b9:
	nx = *(*int32)(unsafe.Add(a, uint32(b+16+dA<<2)))
	as = Fn7642(m, bq, nx)
	a = m.M
	if as == 0 {
		goto ca
	}
	cS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch dA {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
		dB = cS
		cT = bY
		cU = bZ
	}
cd:
	if 1073741823 < dB {
		e = cT
		c = cU
		goto n
	}
	fc = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		e = cT
		c = cU
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	e = cT
	c = cU
n:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fe = 1
	ff = fd + fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ff
	if fd < fe {
		dA = ff
		bY = e
		bZ = c
		goto b9
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fg {
		goto al
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fh
	if fh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
al:
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fi + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ny = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = m.G22
	if ny != nz {
		av = 0
		cV = -2147483647
		cW = e7
		goto M
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fj + 1
cf:
	fk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fk {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fk + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = 2
	dE = b + 16
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fl {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	if fm != 0 {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = b0
	cV = dD
	cW = dE
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fn = 0
	aw = Fn7646(m, cX, cW, cV, fn)
	a = m.M
	if av == fn {
		goto N
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fo {
		goto N
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fp
	if fp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	fq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fq {
		goto am
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fr
	if fr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
am:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	if aw != 0 {
		goto ch
	}
	S = 0
	ab = S
	G = fs
	ac = S
	ad = S
	ae = 64
	H = S
	I = S
	J = S
	K = S
	af = S
	ag = S
	ah = S
	ai = S
	aj = S
	ak = e
	al = c
	goto c
f:
	bN = 0
	ab = bN
	G = bD
	ac = bE
	ad = bN
	ae = bF
	H = bG
	I = bH
	J = bI
	K = bJ
	af = bK
	ag = bN
	ah = bN
	ai = bN
	aj = bN
	ak = bL
	al = bM
	goto c
O:
	e5 = 0
	mO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mO {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mP
	if mP != 0 {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bD = cH
	bE = cI
	bF = cJ
	bG = cK
	bH = cL
	bI = cM
	bJ = cN
	bK = e5
	bL = cP
	bM = cQ
	goto f
d:
	mM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mM {
		goto an
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mN
	if mN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	if aU != 0 {
		cH = aN
		cI = aO
		cJ = aP
		cK = aQ
		cL = aR
		cM = aS
		cN = aT
		cO = aU
		cP = aV
		cQ = aW
		goto O
	}
	bD = aN
	bE = aO
	bF = aP
	bG = aQ
	bH = aR
	bI = aS
	bJ = aT
	bK = 0
	bL = aV
	bM = aW
	goto f
ao:
	cG = 0
	aN = cG
	aO = mG
	au = mH
	aP = mI
	aQ = cG
	aR = cG
	aS = cG
	aT = mJ
	aU = cG
	aV = mK
	aW = mL
	goto d
ap:
	mF = 0
	mG = mF
	mH = mB
	mI = mC
	mJ = mF
	mK = mD
	mL = mE
	goto ao
ch:
	nA = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[139])))
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if fu == 0 {
		goto ci
	}
	nC = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, aw, ft)
	a = m.M
	g = nC
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto ck
	}
	mB = aw
	mC = 64
	mD = e
	mE = c
	goto ap
ca:
	mB = bq
	mC = 62
	mD = bY
	mE = bZ
	goto ap
aq:
	fb = cS + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	dB = fb
	cT = e9
	cU = fa
	goto cd
cc:
	if cS <= 1073741823 {
		e9 = as
		fa = bZ
		goto aq
	}
	e = as
	c = bZ
	goto n
cb:
	if cS < 1073741824 {
		e9 = bY
		fa = as
		goto aq
	}
	e = bY
	c = as
	goto n
ci:
	nD = m.Env.PyObject_GetAttr(m, aw, ft)
	a = m.M
	g = nD
	goto cj
ck:
	fv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
cl:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	br = m.Env.PyObject_VectorcallMethod(m, nF, b+16, int32(-2147483647), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fy {
		goto as
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dF = 66
	if br == 0 {
		V = b1
		W = dF
		goto b
	}
	fA = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[141])))
	dG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[142])))
	nH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dG, nH)
	a = m.M
	if b2 == 0 {
		goto cm
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fB {
		X = b2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB + 1
	X = b2
at:
	fE = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[141])))
	dH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[143])))
	nM = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, nL, dH, nM)
	a = m.M
	if b3 == 0 {
		goto cn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fF {
		Y = b3
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF + 1
	Y = b3
au:
	fI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[141])))
	dI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[144])))
	nR = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, dI, nR)
	a = m.M
	if b4 == 0 {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fJ {
		Z = b4
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fJ + 1
	Z = b4
av:
	fM = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[141])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[145])))
	nW = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, nV, dJ, nW)
	a = m.M
	if b5 == 0 {
		goto cp
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fN {
		aa = b5
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN + 1
	aa = b5
aw:
	dK = 0
	am = m.Env.PySet_New(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	fQ = 66
	if am == dK {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = dK
		e3 = Y
		goto P
	}
	fR = 0
	n0 = m.Env.PySet_Add(m, am, X)
	a = m.M
	if n0 < fR {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = fR
		e3 = Y
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	fU = 0
	n1 = m.Env.PySet_Add(m, am, Y)
	a = m.M
	if fU <= n1 {
		goto cq
	}
	fV = 0
	cH = Z
	cI = g
	cJ = 66
	cK = aa
	cL = fU
	cM = fV
	cN = fV
	cO = Y
	cP = e
	cQ = c
	goto O
g:
	e4 = 0
	bD = cC
	bE = g
	bF = cD
	bG = cE
	bH = cF
	bI = e4
	bJ = e4
	bK = e4
	bL = e
	bM = c
	goto f
b:
	mA = 0
	cC = V
	cD = W
	cE = mA
	cF = mA
	goto g
cm:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cr
	}
	nI = m.G17
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, fC, nJ)
	a = m.M
	if nK == 0 {
		V = b1
		W = dF
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fD = Fn7652(m, dG)
	a = m.M
	if fD == 0 {
		V = b1
		W = dF
		goto b
	}
	X = fD
	goto at
ay:
	mG = g
	mH = X
	mI = 66
	mJ = 0
	mK = e
	mL = c
	goto ao
cn:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cs
	}
	nN = m.G17
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_GivenExceptionMatches(m, fG, nO)
	a = m.M
	if nP == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fH = Fn7652(m, dH)
	a = m.M
	if fH == 0 {
		goto ay
	}
	Y = fH
	goto au
h:
	aN = 0
	aO = g
	au = cv
	aP = cw
	aQ = cx
	aR = cy
	aS = cz
	aT = cA
	aU = cB
	aV = e
	aW = c
	goto d
az:
	dv = 0
	cv = X
	cw = 66
	cx = dv
	cy = dv
	cz = dv
	cA = dv
	cB = Y
	goto h
co:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto ct
	}
	nS = m.G17
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, fK, nT)
	a = m.M
	if nU == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fL = Fn7652(m, dI)
	a = m.M
	if fL == 0 {
		goto az
	}
	Z = fL
	goto av
aA:
	du = 0
	aN = Z
	aO = g
	au = X
	aP = 66
	aQ = du
	aR = du
	aS = du
	aT = du
	aU = Y
	aV = e
	aW = c
	goto d
cp:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cu
	}
	nX = m.G17
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, fO, nY)
	a = m.M
	if nZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fP = Fn7652(m, dJ)
	a = m.M
	if fP == 0 {
		goto aA
	}
	aa = fP
	goto aw
P:
	mz = 0
	aN = eY
	aO = g
	au = eZ
	aP = e0
	aQ = e1
	aR = mz
	aS = mz
	aT = e2
	aU = e3
	aV = e
	aW = c
	goto d
cq:
	fW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	fY = 0
	cY = 66
	n2 = m.Env.PySet_Add(m, am, Z)
	a = m.M
	if n2 < fY {
		cC = Z
		cD = cY
		cE = aa
		cF = fY
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fZ {
		goto aC
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0
	if f0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	f1 = 0
	n3 = m.Env.PySet_Add(m, am, aa)
	a = m.M
	if n3 < f1 {
		dr = cY
		ds = aa
		dt = f1
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto aD
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	an = m.Env.PyNumber_And(m, br, am)
	a = m.M
	if an != 0 {
		goto cv
	}
	V = 0
	W = cY
	goto b
o:
	cC = 0
	cD = dr
	cE = ds
	cF = dt
	goto g
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f4 {
		goto aE
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f5
	if f5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n4 = m.G12
	if an == n4 {
		goto aG
	}
	n5 = m.G11
	if an == n5 {
		goto aG
	}
	n6 = m.G5
	if an != n6 {
		goto cw
	}
aG:
	n7 = m.G12
	ga = base.B2i32(an == n7)
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	if ga == 0 {
		goto cy
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[146])))
	gd = Fn7643(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	b6 = 67
	if gd == cZ {
		eW = b6
		eX = cZ
		goto Q
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[142])))
	L = Fn7643(m, ob)
	a = m.M
	if L != 0 {
		goto cz
	}
	gg = 0
cA:
	c1 = 0
	bD = gg
	bE = g
	bF = 68
	bG = cZ
	bH = c1
	bI = c1
	bJ = c1
	bK = c1
	bL = e
	bM = c
	goto f
cw:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if f9 < f8 {
		dr = cY
		ds = an
		dt = f8
		goto o
	}
	ga = f9
	goto cx
Q:
	my = 0
	cC = my
	cD = eW
	cE = eX
	cF = my
	goto g
cy:
	pD = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[147])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(pE)+76))
	if g8 == 0 {
		goto cB
	}
	pF = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, l1)
	a = m.M
	g9 = pF
cC:
	dZ = 0
	if dZ <= g9 {
		goto cD
	}
	V = dZ
	W = 72
	goto b
p:
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[143])))
	N = Fn7643(m, oq)
	a = m.M
	if N != 0 {
		goto cE
	}
	gk = 0
cF:
	dO = 0
	cH = gk
	cI = g
	cJ = 68
	cK = 0
	cL = dO
	cM = dO
	cN = dO
	cO = n
	cP = e
	cQ = c
	goto O
aI:
	if 1073741823 < dM {
		n = c2
		goto p
	}
	gh = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gh
	if gh != 0 {
		n = c2
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = c2
	goto p
cG:
	oo = *(*int32)(unsafe.Add(a, uint32(L)))
	dM = oo
	c2 = c0
	goto aI
cz:
	dL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oc = m.G25
	if dL != oc {
		goto cH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if ge <= 1073741823 {
		goto cI
	}
	n = L
	goto p
cH:
	od = m.G24
	if dL != od {
		goto cJ
	}
	oe = m.G24
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	c0 = og
aJ:
	if c0 != 0 {
		goto cG
	}
	gg = L
	goto cA
cI:
	gf = ge + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	dM = gf
	c2 = L
	goto aI
cJ:
	oh = m.G23
	if dL == oh {
		oi = m.G23
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		c0 = ok
		goto aJ
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[148])))
	on = m.Env.PyObject_Format(m, L, om)
	a = m.M
	c0 = on
	goto aJ
q:
	ax = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[144])))
	O = Fn7643(m, oF)
	a = m.M
	if O != 0 {
		goto cK
	}
	dQ = 0
	cv = r
	cw = 68
	cx = ax
	cy = dQ
	cz = dQ
	cA = dQ
	cB = n
	goto h
aK:
	if 1073741823 < dP {
		r = c4
		goto q
	}
	gl = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gl
	if gl != 0 {
		r = c4
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = c4
	goto q
cL:
	oD = *(*int32)(unsafe.Add(a, uint32(N)))
	c4 = c3
	dP = oD
	goto aK
cE:
	dN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	or = m.G25
	if dN != or {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	if gi <= 1073741823 {
		goto cN
	}
	r = N
	goto q
cM:
	os = m.G24
	if dN != os {
		goto cO
	}
	ot = m.G24
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+44))
	ov = m.T0[ou].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	c3 = ov
aL:
	if c3 != 0 {
		goto cL
	}
	gk = N
	goto cF
cN:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	c4 = N
	dP = gj
	goto aK
cO:
	ow = m.G23
	if dN == ow {
		ox = m.G23
		oy = *(*int32)(unsafe.Add(a, uint32(ox)+44))
		oz = m.T0[oy].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		c3 = oz
		goto aL
	}
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[148])))
	oC = m.Env.PyObject_Format(m, N, oB)
	a = m.M
	c3 = oC
	goto aL
cK:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oG = m.G25
	if dR != oG {
		goto cP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if gm <= 1073741823 {
		goto cQ
	}
	x = O
R:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[145])))
	P = Fn7643(m, oU)
	a = m.M
	if P != 0 {
		goto cR
	}
	gq = 0
	cv = r
	cw = 68
	cx = ax
	cy = x
	cz = gq
	cA = gq
	cB = n
	goto h
aM:
	if 1073741823 < dS {
		x = c6
		goto R
	}
	gp = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gp
	if gp != 0 {
		x = c6
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = c6
	goto R
cP:
	oH = m.G24
	if dR != oH {
		goto cS
	}
	oI = m.G24
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+44))
	oK = m.T0[oJ].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	c5 = oK
aN:
	if c5 != 0 {
		goto cT
	}
	eY = O
	eZ = r
	e0 = 68
	e1 = ax
	e2 = 0
	e3 = n
	goto P
cQ:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = gn
	c6 = O
	dS = gn
	goto aM
cS:
	oL = m.G23
	if dR == oL {
		oM = m.G23
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		c5 = oO
		goto aN
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[148])))
	oR = m.Env.PyObject_Format(m, O, oQ)
	a = m.M
	c5 = oR
	goto aN
cT:
	oS = *(*int32)(unsafe.Add(a, uint32(O)))
	c6 = c5
	dS = oS
	goto aM
cR:
	dT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oV = m.G25
	if dT != oV {
		goto cU
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if gr <= 1073741823 {
		goto cV
	}
	Q = P
S:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[149])))
	ay = Fn7643(m, o9)
	a = m.M
	if ay != 0 {
		goto cW
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = 0
	cB = n
	goto h
aO:
	if 1073741823 < dU {
		Q = c8
		goto S
	}
	gu = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gu
	if gu != 0 {
		Q = c8
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = c8
	goto S
cU:
	oW = m.G24
	if dT != oW {
		goto cX
	}
	oX = m.G24
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+44))
	oZ = m.T0[oY].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c7 = oZ
aP:
	if c7 != 0 {
		goto cY
	}
	gt = 0
	aN = P
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = gt
	aT = gt
	aU = n
	aV = e
	aW = c
	goto d
cV:
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	c8 = P
	dU = gs
	goto aO
cX:
	o0 = m.G23
	if dT == o0 {
		o1 = m.G23
		o2 = *(*int32)(unsafe.Add(a, uint32(o1)+44))
		o3 = m.T0[o2].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		c7 = o3
		goto aP
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[148])))
	o6 = m.Env.PyObject_Format(m, P, o5)
	a = m.M
	c7 = o6
	goto aP
cY:
	o7 = *(*int32)(unsafe.Add(a, uint32(P)))
	c8 = c7
	dU = o7
	goto aO
cW:
	pa = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[150])))
	pb = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if gw == 0 {
		goto cZ
	}
	pc = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ay, gv)
	a = m.M
	F = pc
c0:
	if F != 0 {
		goto c1
	}
	aN = ay
	aO = g
	au = r
	aP = 69
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
cZ:
	pd = m.Env.PyObject_GetAttr(m, ay, gv)
	a = m.M
	F = pd
	goto c0
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		goto aQ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gy
	if gy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pe = m.G25
	if dV != pe {
		goto c2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(F)))
	if gz <= 1073741823 {
		goto c3
	}
	ao = F
T:
	b7 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pr
	gC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC
	ps = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	pv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	pw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	px = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	py = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gD = py + (px + (pw + pv)) + pz + 81
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	b8 = 25
	b9 = 31
	ca = 2
	cb = 7
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gJ = gE<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gE)>>(uint(ca)%32))&cb | (gF<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gF)>>(uint(ca)%32))&cb | (gG<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gG)>>(uint(ca)%32))&cb | (gH<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gH)>>(uint(ca)%32))&cb | (gI<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gI)>>(uint(ca)%32))&cb))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gJ
	cc = Fn7729(m, b+16, 11, gD, gJ)
	a = m.M
	if cc != 0 {
		goto c4
	}
	aN = ao
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
aR:
	if 1073741823 < dW {
		ao = da
		goto T
	}
	gB = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		ao = da
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ao = da
	goto T
c2:
	pf = m.G24
	if dV != pf {
		goto c5
	}
	pg = m.G24
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+44))
	pi = m.T0[ph].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c9 = pi
aS:
	if c9 != 0 {
		goto c6
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = F
	cB = n
	goto h
c3:
	gA = gz + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = gA
	dW = gA
	da = F
	goto aR
c5:
	pj = m.G23
	if dV == pj {
		pk = m.G23
		pl = *(*int32)(unsafe.Add(a, uint32(pk)+44))
		pm = m.T0[pl].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		c9 = pm
		goto aS
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[148])))
	pp = m.Env.PyObject_Format(m, F, po)
	a = m.M
	c9 = pp
	goto aS
c6:
	pq = *(*int32)(unsafe.Add(a, uint32(F)))
	dW = pq
	da = c9
	goto aR
c4:
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto aT
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	gQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	pB = m.G22
	if pA == pB {
		goto c7
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cd = aX
	gY = -2147483647
	dX = pC
	gZ = b + 8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	g0 = 0
	ce = Fn7646(m, cd, gZ, gY, g0)
	a = m.M
	Fn7631(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aZ:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if ce == dY {
		eW = b6
		eX = dY
		goto Q
	}
	dd = 0
	Fn7730(m, ce, dd)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g5 {
		V = dd
		W = b6
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = g6
	if g6 != 0 {
		V = dd
		W = b6
		goto b
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	V = dd
	W = b6
	goto b
c7:
	db = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gU {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gU + 1
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gV + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	gW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gW {
		goto a0
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gX
	if gX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	cd = dc
	gY = 2
	dX = db
	gZ = b + 4
	goto c8
cB:
	pG = m.Env.PyObject_SetAttr(m, l0, g7, l1)
	a = m.M
	g9 = pG
	goto cC
cD:
	ha = 73
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		V = dZ
		W = ha
		goto b
	}
	pH = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[156])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pI)+76))
	if hc == 0 {
		goto db
	}
	pJ = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, l0, hb, aY)
	a = m.M
	hd = pJ
dc:
	he = 0
	if hd < he {
		dr = ha
		ds = aY
		dt = he
		goto o
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hf {
		goto a1
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hg
	if hg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	hh = 74
	hi = 0
	aZ = m.Env.PySet_New(m, hi)
	a = m.M
	if aZ != 0 {
		goto dd
	}
	hj = 0
	cC = hj
	cD = hh
	cE = hj
	cF = hi
	goto g
db:
	pK = m.Env.PyObject_SetAttr(m, l0, hb, aY)
	a = m.M
	hd = pK
	goto dc
dd:
	pL = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[157])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(pM)+76))
	if hl == 0 {
		goto de
	}
	pN = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, l0, hk, aZ)
	a = m.M
	hm = pN
df:
	hn = 0
	if hm < hn {
		dr = hh
		ds = aZ
		dt = hn
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[158])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[159])))
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pP)+76))
	if ht == 0 {
		goto dg
	}
	pQ = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, l0, hs, hr)
	a = m.M
	hu = pQ
dh:
	hv = 0
	if hv <= hu {
		goto di
	}
	V = hv
	W = 75
	goto b
de:
	pO = m.Env.PyObject_SetAttr(m, l0, hk, aZ)
	a = m.M
	hm = pO
	goto df
dg:
	pR = m.Env.PyObject_SetAttr(m, l0, hs, hr)
	a = m.M
	hu = pR
	goto dh
di:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[160])))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[161])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if hz == 0 {
		goto dj
	}
	pT = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, l0, hy, hx)
	a = m.M
	hA = pT
dk:
	hB = 0
	if hB <= hA {
		goto dl
	}
	V = hB
	W = 76
	goto b
dj:
	pU = m.Env.PyObject_SetAttr(m, l0, hy, hx)
	a = m.M
	hA = pU
	goto dk
dl:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	hC = 78
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[162])))
	az = Fn7643(m, pW)
	a = m.M
	if az == d0 {
		eW = hC
		eX = d0
		goto Q
	}
	pX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pY = m.G22
	if pX == pY {
		goto dm
	}
	a0 = az
	ch = 0
	de = -2147483647
	df = e7
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	hH = 0
	T = Fn7646(m, a0, df, de, hH)
	a = m.M
	Fn7631(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hI {
		goto a3
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hJ
	if hJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a3:
	d3 = 0
	if T == d3 {
		V = d3
		W = hC
		goto b
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto dn
	}
	ap = 0
	ab = ap
	G = d3
	ac = g
	ad = ap
	ae = 81
	H = ap
	I = ap
	J = ap
	K = ap
	af = ap
	ag = ap
	ah = ap
	ai = ap
	aj = T
	ak = e
	al = c
	goto c
dm:
	cf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hE + 1
dp:
	d1 = 2
	d2 = b + 16
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a0 = cf
	ch = cg
	de = d1
	df = d2
	goto U
dn:
	pZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[163])))
	hK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hK {
		d5 = d4
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hK + 1
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[163])))
	d5 = p1
dq:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hL
	p2 = m.G5
	if g != p2 {
		goto dr
	}
	hM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM + 14935
	p3 = m.G4
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, hM+104551, b)
	a = m.M
	p6 = m.G5
	hN = p6
	hO = 82
ds:
	aB = 0
	ab = aB
	G = hL
	ac = hN
	ad = aB
	ae = hO
	H = d5
	I = aB
	J = aB
	K = aB
	af = aB
	ag = aB
	ah = aB
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dt:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	y = R
	z = R
	A = d5
	B = R
	C = R
	D = R
	d7 = R
	a1 = R
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
e:
	hP = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qb = Fn7732(m, aA, p9, b+76, b+72, b+68, qa)
	a = m.M
	switch qb + 1 {
	case 0:
		ab = o
		G = R
		ac = g
		ad = p
		ae = d6
		H = f
		I = hP
		J = hP
		K = aA
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	case 1:
		goto du
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == hS {
		goto W
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hT {
		goto W
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hU
	if hU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hV + 1
dv:
	if q == 0 {
		goto X
	}
	hW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	hY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qc = m.G24
	qd = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[164])))
	if hY != qc {
		goto dw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d8&1 == 0 {
		goto dx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hZ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	U = bs
dz:
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jh {
		goto a4
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ji
	if ji != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	rd = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[165])))
	re = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if jk == 0 {
		goto dA
	}
	rf = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, d, jj)
	a = m.M
	bd = rf
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if bd == 0 {
		goto a5
	}
	rh = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[166])))
	ri = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if jm == 0 {
		goto dC
	}
	rj = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, d, jl)
	a = m.M
	be = rj
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto a5
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jn {
		goto a6
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jo
	if jo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jp {
		goto a7
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jq
	if jq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a7:
	if bd != be {
		goto dE
	}
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[167])))
	eo = Fn7643(m, rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	if eo != 0 {
		h = eo
		goto a8
	}
	eN = 84
	eO = U
a9:
	mw = 0
	eP = R
	eQ = eN
	eR = eO
	eS = mw
	eT = mw
	eU = j
	eV = s
ba:
	ab = k
	G = eP
	ac = g
	ad = d
	ae = eQ
	H = eR
	I = eS
	J = eT
	K = aA
	af = eU
	ag = eV
	ah = f
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dr:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[168])))
	aA = Fn7731(m, g, 0, p8, b+4, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d6 = 82
	if aA != 0 {
		goto dt
	}
	hN = g
	hO = d6
	goto ds
a5:
	mx = 0
	eP = R
	eQ = 83
	eR = U
	eS = mx
	eT = mx
	eU = j
	eV = s
	goto ba
bb:
	eP = mr
	eQ = ms
	eR = U
	eS = mt
	eT = mu
	eU = mv
	eV = h
	goto ba
Y:
	mq = 0
	mr = R
	ms = 88
	mt = mq
	mu = mq
	mv = j
	goto bb
a:
	mr = t
	ms = u
	mt = v
	mu = w
	mv = l
	goto bb
bc:
	t = mo
	u = 89
	v = mp
	w = 0
	goto a
bd:
	mo = R
	mp = 0
	goto bc
Z:
	t = eL
	u = 92
	v = eM
	w = 0
	goto a
be:
	eL = 0
	eM = di
	goto Z
bf:
	eL = aG
	eM = mn
	goto Z
bg:
	t = ml
	u = 94
	v = mm
	w = 0
	goto a
bh:
	ml = bi
	mm = mk
	goto bg
aa:
	t = eJ
	u = 97
	v = eK
	w = 0
	goto a
dF:
	eJ = 0
	eK = dm
	goto aa
du:
	h4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h4 {
		goto bi
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h5
	if h5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	if aq != 0 {
		goto r
	}
	qn = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[159])))
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if h9 == 0 {
		goto dG
	}
	qp = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, l0, h8)
	a = m.M
	a3 = qp
dH:
	ia = 111
	if a3 == 0 {
		cn = ia
		goto i
	}
	ib = 0
	ic = m.Env.PyDict_Contains(m, i, a3)
	a = m.M
	if ic < ib {
		ck = ia
		cl = a3
		cm = ib
		goto j
	}
	id = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < id {
		goto bk
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ie
	if ie != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	if ic != 1 {
		goto r
	}
	ig = 112
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[142])))
	a4 = Fn7643(m, qs)
	a = m.M
	if a4 == 0 {
		cn = ig
		goto i
	}
	qt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[159])))
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ii == 0 {
		goto dI
	}
	qv = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, a4)
	a = m.M
	ij = qv
dJ:
	ik = 0
	if ij < ik {
		ck = ig
		cl = a4
		cm = ik
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < il {
		goto r
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = im
	if im != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if aC != 0 {
		goto s
	}
	qx = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[161])))
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if io == 0 {
		goto dK
	}
	qz = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	a5 = qz
dL:
	ip = 115
	if a5 == 0 {
		cn = ip
		goto i
	}
	iq = 0
	ir = m.Env.PyDict_Contains(m, i, a5)
	a = m.M
	if ir < iq {
		ck = ip
		cl = a5
		cm = iq
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < is {
		goto bl
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = it
	if it != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bl:
	if ir != 1 {
		goto s
	}
	iu = 116
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[143])))
	a6 = Fn7643(m, qC)
	a = m.M
	if a6 == 0 {
		cn = iu
		goto i
	}
	qD = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[161])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qE)+76))
	if iw == 0 {
		goto dM
	}
	qF = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, l0, iv, a6)
	a = m.M
	ix = qF
dN:
	iy = 0
	if ix < iy {
		ck = iu
		cl = a6
		cm = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if aq != 0 {
		goto t
	}
	d9 = 120
	ci = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[169])))
	a7 = Fn7643(m, qI)
	a = m.M
	if a7 == ci {
		goto bm
	}
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[167])))
	bt = Fn7643(m, qK)
	a = m.M
	if bt == 0 {
		co = ci
		cp = d9
		cq = a7
		goto k
	}
	ea = Fn7644(m, a7, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ea
	if ea == 0 {
		eh = ci
		ei = a7
		ej = bt
		goto bn
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto bo
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	iD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iD {
		goto bp
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iE
	if iE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bp:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ea
	qL = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < iF {
		goto dO
	}
	qM = m.G5
	*(*int32)(unsafe.Add(a, uint32(qM))) = iF + 1
dO:
	qN = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = qN
	qO = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[159])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if iH == 0 {
		goto dP
	}
	qQ = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	a8 = qQ
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto dR
	}
	eh = ci
	ei = 0
	ej = at
bn:
	je = 0
	ab = o
	G = eh
	ac = g
	ad = p
	ae = d9
	H = ei
	I = je
	J = je
	K = ej
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 != 0 {
		U = a2
		goto dz
	}
	eN = d6
	eO = f
	goto a9
dS:
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h0 != 0 {
		goto dT
	}
	h3 = h2
dU:
	qm = m.Env.PyLong_FromLong(m, h3+1)
	a = m.M
	a2 = qm
	goto l
dw:
	qj = m.G23
	if hY != qj {
		goto dV
	}
	tp = *(*float64)(unsafe.Add(a, uint32(f)+8))
	qk = m.Env.PyFloat_FromDouble(m, base.F64_add(tp, float64(1)))
	a = m.M
	a2 = qk
	goto l
dx:
	h0 = d8 & 2
	h1 = int32(uint32(d8) >> 3)
	if h1 == 1 {
		goto dS
	}
	if h1 != 2 {
		goto dW
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	np = tn<<30 | to
	if h0 != 0 {
		goto dX
	}
	nq = np
dY:
	qe = m.Env.PyLong_FromLongLong(m, nq+1)
	a = m.M
	a2 = qe
	goto l
dW:
	qf = m.G24
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, f, bs)
	a = m.M
	a2 = qi
	goto l
dX:
	nq = 0 - np
	goto dY
dV:
	ql = m.Env.PyNumber_Add(m, f, bs)
	a = m.M
	a2 = ql
	goto l
dT:
	h3 = 0 - h2
	goto dU
ab:
	jg = 0
	ab = o
	G = ek
	ac = g
	ad = p
	ae = el
	H = em
	I = en
	J = jg
	K = jg
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
k:
	ek = co
	el = cp
	em = cq
	en = 0
	goto ab
i:
	jf = 0
	co = jf
	cp = cn
	cq = jf
	goto k
j:
	ek = 0
	el = ck
	em = cl
	en = cm
	goto ab
dG:
	qq = m.Env.PyObject_GetAttr(m, l0, h8)
	a = m.M
	a3 = qq
	goto dH
dI:
	qw = m.Env.PyObject_SetAttr(m, l0, ih, a4)
	a = m.M
	ij = qw
	goto dJ
dK:
	qA = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	a5 = qA
	goto dL
dM:
	qG = m.Env.PyObject_SetAttr(m, l0, iv, a6)
	a = m.M
	ix = qG
	goto dN
bm:
	co = ci
	cp = d9
	cq = 0
	goto k
t:
	if aC != 0 {
		goto u
	}
	bu = 124
	dg = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[170])))
	a9 = Fn7643(m, qU)
	a = m.M
	if a9 != 0 {
		goto dZ
	}
	iN = 0
	ek = iN
	el = bu
	em = iN
	en = dg
	goto ab
dP:
	qR = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	a8 = qR
	goto dQ
dR:
	iI = 0
	qS = m.Env.PyDict_SetItem(m, i, a8, at)
	a = m.M
	if !(iI <= qS) {
		eh = 0
		ei = iI
		ej = at
		goto bn
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iJ {
		goto bq
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iK
	if iK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iL {
		goto t
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iM
	if iM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto t
ac:
	eg = 0
	ab = o
	G = eg
	ac = g
	ad = p
	ae = bu
	H = eg
	I = ef
	J = eg
	K = a9
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i1 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1 + 1
d0:
	q7 = m.G11
	q8 = m.G12
	if aq != 0 {
		goto d1
	}
	bb = q7
d2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i2 + 1
d3:
	q9 = m.G11
	ra = m.G12
	if aC != 0 {
		goto d4
	}
	bc = q9
d5:
	i3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = i3 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	cj = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	Fn7631(m, l0)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i4 {
		goto br
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i5
	if i5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	i6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bs:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i8
	if cj != 0 {
		goto d7
	}
	co = i8
	cp = 126
	cq = 0
	goto k
dZ:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[167])))
	eb = Fn7643(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	if eb == 0 {
		ef = dg
		goto ac
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[167])))
	ec = Fn7643(m, qY)
	a = m.M
	if ec == 0 {
		ef = dg
		goto ac
	}
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if aD == 0 {
		iO = 0
		ab = o
		G = iO
		ac = g
		ad = p
		ae = bu
		H = ec
		I = dg
		J = iO
		K = a9
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = eb
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = Fn7644(m, a9, aD)
	a = m.M
	if ee == ed {
		ef = ed
		goto ac
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iP {
		goto bt
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iQ
	if iQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	iR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iR {
		goto bu
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS
	if iS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if aE == 0 {
		co = 0
		cp = bu
		cq = ee
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = ee
	qZ = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < iT {
		goto d8
	}
	q0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q0))) = iT + 1
d8:
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = q1
	q2 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[161])))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if iV == 0 {
		goto d9
	}
	q4 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l0, iU)
	a = m.M
	ba = q4
ea:
	if ba == 0 {
		cn = bu
		goto i
	}
	iW = 0
	q6 = m.Env.PyDict_SetItem(m, i, ba, aE)
	a = m.M
	if q6 < iW {
		ck = bu
		cl = ba
		cm = iW
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iX {
		goto bv
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY
	if iY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	iZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto u
d9:
	q5 = m.Env.PyObject_GetAttr(m, l0, iU)
	a = m.M
	ba = q5
	goto ea
d1:
	bb = q8
	goto d2
d4:
	bc = ra
	goto d5
d7:
	i9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i9 {
		goto bw
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja
	if ja != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jb = m.G5
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < jc {
		bO = o
		e6 = jb
		bP = g
		bQ = p
		bR = j
		bS = s
		bT = q
		bU = i
		bV = T
		bW = e
		bX = c
		goto ak
	}
	jd = m.G5
	*(*int32)(unsafe.Add(a, uint32(jd))) = jc + 1
	bO = o
	e6 = jd
	bP = g
	bQ = p
	bR = j
	bS = s
	bT = q
	bU = i
	bV = T
	bW = e
	bX = c
	goto ak
dA:
	rg = m.Env.PyObject_GetAttr(m, d, jj)
	a = m.M
	bd = rg
	goto dB
dC:
	rk = m.Env.PyObject_GetAttr(m, d, jl)
	a = m.M
	be = rk
	goto dD
a8:
	Fn7631(m, s)
	a = m.M
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	rn = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[172])))
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if jt == jr {
		goto eb
	}
	rp = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, d, js)
	a = m.M
	bf = rp
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf == 0 {
		goto Y
	}
	rr = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[166])))
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rs)+72))
	if jv == 0 {
		goto ed
	}
	rt = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, d, ju)
	a = m.M
	bv = rt
ee:
	if bv == 0 {
		goto Y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jy {
		goto by
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jz
	if jz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	if bf != bv {
		goto ef
	}
	jA = m.G49
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < jB {
		l = jA
		goto bz
	}
	jC = m.G49
	*(*int32)(unsafe.Add(a, uint32(jC))) = jB + 1
	l = jC
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if j == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	rz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[173])))
	rA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jI == 0 {
		goto eg
	}
	rB = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, d, jH)
	a = m.M
	er = rB
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er == 0 {
		goto bd
	}
	rD = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[174])))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(rE)+72))
	if jK == 0 {
		goto ei
	}
	rF = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, c, jJ)
	a = m.M
	bg = rF
ej:
	if bg == 0 {
		goto bd
	}
	jL = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jM = Fn7733(m, dh, bg)
	a = m.M
	if jL <= jM {
		goto ek
	}
	mo = bg
	mp = jL
	goto bc
dE:
	ep = Fn7644(m, T, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	if ep != 0 {
		h = ep
		goto a8
	}
	eN = 86
	eO = U
	goto a9
eb:
	rq = m.Env.PyObject_GetAttr(m, d, js)
	a = m.M
	bf = rq
	goto ec
ed:
	ru = m.Env.PyObject_GetAttr(m, d, ju)
	a = m.M
	bv = ru
	goto ee
ef:
	rv = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[172])))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jE == 0 {
		goto el
	}
	rx = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, d, jD)
	a = m.M
	eq = rx
em:
	if eq == 0 {
		goto Y
	}
	l = eq
	goto bz
el:
	ry = m.Env.PyObject_GetAttr(m, d, jD)
	a = m.M
	eq = ry
	goto em
eg:
	rC = m.Env.PyObject_GetAttr(m, d, jH)
	a = m.M
	er = rC
	goto eh
ei:
	rG = m.Env.PyObject_GetAttr(m, c, jJ)
	a = m.M
	bg = rG
	goto ej
ek:
	jN = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jN {
		goto bA
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jO
	if jO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jP {
		goto bB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jQ
	if jQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bB:
	if jM == 0 {
		goto en
	}
	rH = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[156])))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jS == 0 {
		goto eo
	}
	rJ = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	bh = rJ
ep:
	if bh != 0 {
		goto eq
	}
	jT = 0
	jV = jT
	jW = jT
er:
	t = jV
	u = 90
	v = jW
	w = 0
	goto a
ae:
	goto dF
m:
	y = k
	z = d
	A = U
	B = l
	C = h
	D = f
	d7 = ct
	a1 = cu
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
	goto e
en:
	r2 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[173])))
	r3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(r3)+72))
	if ks == 0 {
		goto es
	}
	r4 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, d, kr)
	a = m.M
	bi = r4
et:
	kt = 0
	if bi != 0 {
		goto eu
	}
	ml = 0
	mm = kt
	goto bg
eo:
	rK = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	bh = rK
	goto ep
ev:
	jX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jX {
		goto bC
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jY
	if jY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	aF = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aF != 0 {
		goto ew
	}
	jZ = 0
	j3 = jZ
	j4 = jZ
ex:
	t = j3
	u = 91
	v = j4
	w = 0
	goto a
eq:
	jU = 0
	rL = m.Env.PyObject_SetItem(m, bh, f, k)
	a = m.M
	if jU <= rL {
		goto ev
	}
	jV = bh
	jW = jU
	goto er
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	di = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[169])))
	bw = Fn7643(m, rO)
	a = m.M
	if bw == di {
		goto be
	}
	rP = m.G25
	es = Fn7644(m, bw, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	if es != 0 {
		goto ez
	}
	eL = bw
	eM = di
	goto Z
ew:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j0 + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = h
	j1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j1 + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = l
	j2 = 0
	rM = m.Env.PyDict_SetItem(m, i, k, aF)
	a = m.M
	if j2 <= rM {
		goto ey
	}
	j3 = aF
	j4 = j2
	goto ex
ez:
	j7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bE:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = es
	rQ = m.G5
	j9 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < j9 {
		goto eC
	}
	rR = m.G5
	*(*int32)(unsafe.Add(a, uint32(rR))) = j9 + 1
eC:
	rS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = rS
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[144])))
	bx = Fn7643(m, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	if bx == 0 {
		mn = di
		goto bf
	}
	ka = 0
	rV = m.Env.PyDict_SetItem(m, i, bx, aG)
	a = m.M
	if rV < ka {
		mn = ka
		goto bf
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kb {
		goto bF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kc
	if kc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kd {
		goto bG
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ke
	if ke != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bG:
	rW = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[157])))
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kg == 0 {
		goto eD
	}
	rY = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l0, kf)
	a = m.M
	ar = rY
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		goto eF
	}
	kh = 0
	kn = kh
	ko = kh
eG:
	t = kn
	u = 93
	v = ko
	w = 0
	goto a
eD:
	rZ = m.Env.PyObject_GetAttr(m, l0, kf)
	a = m.M
	ar = rZ
	goto eE
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kp {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kq
	if kq != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	ct = aC
	cu = aq
	goto m
eF:
	ki = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ki {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[175])))
	kj = 0
	dj = m.Env.PyObject_VectorcallMethod(m, r1, b+16, int32(-2147483646), kj)
	a = m.M
	Fn7631(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kk {
		goto bH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kl
	if kl != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bH:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = km
	if dj != 0 {
		goto eH
	}
	kn = 0
	ko = km
	goto eG
es:
	r5 = m.Env.PyObject_GetAttr(m, d, kr)
	a = m.M
	bi = r5
	goto et
eu:
	r6 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[176])))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if kv == 0 {
		goto eJ
	}
	r8 = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, c, ku)
	a = m.M
	bj = r8
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if bj == 0 {
		mk = kt
		goto bh
	}
	kw = 0
	kx = Fn7733(m, bi, bj)
	a = m.M
	if kx < kw {
		mk = kw
		goto bh
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ky {
		goto bI
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kz
	if kz != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kA {
		goto bJ
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kB
	if kB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bJ:
	if kx == 0 {
		goto eL
	}
	sa = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[156])))
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if kD == 0 {
		goto eM
	}
	sc = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	dk = sc
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	if dk != 0 {
		goto eO
	}
	kE = 0
	kF = kE
	kG = kE
eP:
	t = kF
	u = 95
	v = kG
	w = 0
	goto a
eJ:
	r9 = m.Env.PyObject_GetAttr(m, c, ku)
	a = m.M
	bj = r9
	goto eK
eL:
	sq = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[173])))
	sr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(sr)+72))
	if kY == 0 {
		goto eQ
	}
	ss = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, d, kX)
	a = m.M
	ew = ss
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	kZ = 0
	if ew == kZ {
		goto bK
	}
	su = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[177])))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if k1 == 0 {
		goto eS
	}
	sw = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, c, k0)
	a = m.M
	bk = sw
eT:
	if bk == 0 {
		goto bK
	}
	k2 = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k3 = Fn7733(m, dn, bk)
	a = m.M
	if k2 <= k3 {
		goto eU
	}
	mi = bk
	mj = k2
eV:
	t = mi
	u = 98
	v = mj
	w = 0
	goto a
eM:
	sd = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	dk = sd
	goto eN
eW:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kH = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kH {
		goto bL
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = kI
	if kI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bL:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	if dl == 0 {
		kL = et
		goto eX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kJ {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kJ + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = h
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		by = dl
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
	sf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	by = sf
eZ:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = l
	dm = 0
	sg = m.Env.PyDict_SetItem(m, i, k, by)
	a = m.M
	if dm <= sg {
		goto e0
	}
	kL = dm
eX:
	kM = 0
	t = kM
	u = 96
	v = kL
	w = kM
	goto a
eO:
	et = 0
	se = m.Env.PyObject_SetItem(m, dk, f, k)
	a = m.M
	if et <= se {
		goto eW
	}
	kF = 0
	kG = et
	goto eP
e0:
	kN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kN {
		goto bM
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kO
	if kO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bM:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[169])))
	bz = Fn7643(m, si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	if bz == 0 {
		goto ae
	}
	sj = m.G25
	ev = Fn7644(m, bz, sj)
	a = m.M
	if ev == 0 {
		goto ae
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kP {
		goto bN
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kQ
	if kQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bN:
	aH = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	if aH == 0 {
		eJ = ev
		eK = dm
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ev
	sk = m.G5
	kR = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < kR {
		goto e1
	}
	sl = m.G5
	*(*int32)(unsafe.Add(a, uint32(sl))) = kR + 1
e1:
	sm = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = sm
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[145])))
	bA = Fn7643(m, so)
	a = m.M
	if bA == 0 {
		goto ae
	}
	kS = 0
	sp = m.Env.PyDict_SetItem(m, i, bA, aH)
	a = m.M
	if !(kS <= sp) {
		eJ = bA
		eK = kS
		goto aa
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kT {
		goto bO
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kU
	if kU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bO:
	kV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kV {
		goto bP
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kW
	if kW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ct = aC
	cu = aq
	goto m
eQ:
	st = m.Env.PyObject_GetAttr(m, d, kX)
	a = m.M
	ew = st
	goto eR
bK:
	mi = 0
	mj = kZ
	goto eV
eS:
	sx = m.Env.PyObject_GetAttr(m, c, k0)
	a = m.M
	bk = sx
	goto eT
eU:
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k4 {
		goto bQ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = k5
	if k5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if k3 == 0 {
		goto e2
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aI != 0 {
		goto e3
	}
	k8 = 0
	lc = k8
	ld = k8
e4:
	t = lc
	u = 99
	v = ld
	w = 0
	goto a
e2:
	sz = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[173])))
	sA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sA)+72))
	if lh == 0 {
		goto e5
	}
	sB = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, lg)
	a = m.M
	bl = sB
e6:
	li = 0
	if bl != 0 {
		goto e7
	}
	mg = 0
	mh = li
e8:
	t = mg
	u = 100
	v = mh
	w = 0
	goto a
e9:
	le = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < le {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lf
	if lf != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ct = aC
	cu = aq
	goto m
e3:
	k9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k9 + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = h
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = la + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = l
	lb = 0
	sy = m.Env.PyDict_SetItem(m, i, k, aI)
	a = m.M
	if lb <= sy {
		goto e9
	}
	lc = aI
	ld = lb
	goto e4
e5:
	sC = m.Env.PyObject_GetAttr(m, d, lg)
	a = m.M
	bl = sC
	goto e6
e7:
	sD = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[178])))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if lk == 0 {
		goto fc
	}
	sF = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, c, lj)
	a = m.M
	bm = sF
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if bm == 0 {
		mf = li
		goto bS
	}
	ll = 0
	lm = Fn7733(m, bl, bm)
	a = m.M
	if lm < ll {
		mf = ll
		goto bS
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ln {
		goto bT
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lo
	if lo != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bT:
	lp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lp {
		goto bU
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lq
	if lq != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bU:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lr
	if lm == lr {
		goto fe
	}
	sH = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[159])))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if lt == 0 {
		goto ff
	}
	sJ = m.T0[lt].(func(*base.Module, int32, int32, int32) int32)(m, l0, ls, k)
	a = m.M
	lu = sJ
fg:
	do = 0
	if do <= lu {
		goto fh
	}
	mc = 101
	md = do
fi:
	me = 0
	t = me
	u = mc
	v = md
	w = me
	goto a
fc:
	sG = m.Env.PyObject_GetAttr(m, c, lj)
	a = m.M
	bm = sG
	goto fd
bS:
	mg = bl
	mh = mf
	goto e8
af:
	t = eH
	u = 102
	v = eI
	w = 0
	goto a
ag:
	eH = 0
	eI = do
	goto af
fe:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[179])))
	if sV == 0 {
		goto bV
	}
	sW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[173])))
	sX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if lF == 0 {
		goto fj
	}
	sY = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, d, lE)
	a = m.M
	bn = sY
fk:
	eA = 0
	if bn == eA {
		eG = eA
		goto ah
	}
	s0 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[180])))
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if lH == 0 {
		goto fl
	}
	s2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, lG)
	a = m.M
	bo = s2
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		mb = eA
		goto bW
	}
	lI = 0
	lJ = Fn7733(m, bn, bo)
	a = m.M
	if lJ < lI {
		mb = lI
		goto bW
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lK {
		goto bX
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lL
	if lL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bX:
	lM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lM {
		goto bY
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lN
	if lN != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if lJ != 0 {
		goto bV
	}
	s4 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[173])))
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if lP == 0 {
		goto fn
	}
	s6 = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, d, lO)
	a = m.M
	bp = s6
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	eB = 0
	if bp == eB {
		eG = eB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	cr = m.Env.PyTuple_FromArray(m, b+16, int32(1))
	a = m.M
	if cr == 0 {
		eG = eB
		goto ah
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lQ {
		goto bZ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lR
	if lR != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	s8 = m.G52
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	Fn7730(m, s9, cr)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto b0
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	dp = eC
	dq = 0
ai:
	t = dp
	u = 105
	v = dq
	w = 0
	goto a
ff:
	sK = m.Env.PyObject_SetAttr(m, l0, ls, k)
	a = m.M
	lu = sK
	goto fg
fh:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[181])))
	bB = Fn7643(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	if bB == 0 {
		goto ag
	}
	aJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aJ == 0 {
		goto ag
	}
	lv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lv {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lv + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = h
	sN = m.G49
	lw = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < lw {
		goto fq
	}
	sO = m.G49
	*(*int32)(unsafe.Add(a, uint32(sO))) = lw + 1
fq:
	sP = m.G49
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = sP
	ex = Fn7644(m, bB, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	if ex == 0 {
		eH = aJ
		eI = do
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lz {
		goto b2
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lA
	if lA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b2:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aK == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ex
	sQ = m.G5
	lB = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < lB {
		goto fr
	}
	sR = m.G5
	*(*int32)(unsafe.Add(a, uint32(sR))) = lB + 1
fr:
	sS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = sS
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	sT = m.Env.PyDict_SetItem(m, i, k, aK)
	a = m.M
	if !(ey <= sT) {
		eH = aK
		eI = ey
		goto af
	}
	ez = 1
	lC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lC {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lD
	if lD != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ct = aC
	cu = ez
	goto m
ah:
	dp = 0
	dq = eG
	goto ai
bW:
	dp = bn
	dq = mb
	goto ai
b0:
	dp = eC
	dq = 0
	goto ai
bV:
	ta = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[161])))
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(tb)+76))
	if lV == 0 {
		goto fs
	}
	tc = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, l0, lU, k)
	a = m.M
	lW = tc
ft:
	cs = 0
	if cs <= lW {
		goto fu
	}
	mc = 106
	md = cs
	goto fi
fj:
	sZ = m.Env.PyObject_GetAttr(m, d, lE)
	a = m.M
	bn = sZ
	goto fk
fl:
	s3 = m.Env.PyObject_GetAttr(m, c, lG)
	a = m.M
	bo = s3
	goto fm
fn:
	s7 = m.Env.PyObject_GetAttr(m, d, lO)
	a = m.M
	bp = s7
	goto fo
fs:
	td = m.Env.PyObject_SetAttr(m, l0, lU, k)
	a = m.M
	lW = td
	goto ft
fu:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[170])))
	bC = Fn7643(m, tf)
	a = m.M
	if bC == 0 {
		eF = cs
		goto aj
	}
	aL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aL == 0 {
		goto b3
	}
	tg = m.G25
	lX = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < lX {
		goto fv
	}
	th = m.G25
	*(*int32)(unsafe.Add(a, uint32(th))) = lX + 1
fv:
	ti = m.G25
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = ti
	lY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lY {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lY + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = h
	eD = Fn7644(m, bC, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	if eD == 0 {
		goto b3
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lZ {
		goto b4
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l3
	if l3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b4:
	l4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < l4 {
		goto b5
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = l5
	if l5 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b5:
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	if aM == 0 {
		eF = cs
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eD
	tj = m.G5
	l6 = *(*int32)(unsafe.Add(a, uint32(tj)))
	if 1073741823 < l6 {
		goto fx
	}
	tk = m.G5
	*(*int32)(unsafe.Add(a, uint32(tk))) = l6 + 1
fx:
	tl = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = tl
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	tm = m.Env.PyDict_SetItem(m, i, k, aM)
	a = m.M
	if tm < eE {
		eF = eE
		goto aj
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < l7 {
		goto b6
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = l8
	if l8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ct = 1
	cu = aq
	goto m
b7:
	t = l9
	u = 107
	v = ma
	w = 0
	goto a
aj:
	l9 = 0
	ma = eF
	goto b7
b3:
	l9 = bC
	ma = cs
	goto b7
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var nn, b, eE, no, np, nq, eF, nr, eG, ns, nt, T, nu, eH, nv, eI int32
	var nw, nx, ar, eJ, eK, eL, ny, nz, bL, eM, eN, eO, eP, cL, nA, nB int32
	var nC, eQ, nD, eR, nE, nF, U, nG, eS, nH, eT, nI, nJ, as, eU, eV int32
	var eW, eX, nK, dk, nL, bM, eY, eZ, nM, nN, nO, e0, bh, e1, e2, e3 int32
	var e4, nP, nQ, nR, cM, nS, nT, cN, nU, nV, H, nW, e5, nX, e6, nY int32
	var nZ, t, dl, dm, n0, e7, e8, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var oa, ob, cO, e9, fa, oc, dn, cP, fb, I, od, fc, oe, fd, of, og int32
	var u, do, oh, fe, ff, oi, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var cQ, fg, ot, dp, cR, fh, Q, dq, ou, ov, ow, fi, ox, oy, fj, fk int32
	var fl, fm, fn, bN, fo, fp, fq, fr, oz, oA, dr, ds, fs, ft, fu, fv int32
	var fw, dt, bO, fx, bP, fy, fz, fA, fB, bi, fC, fD, oB, fE, oC, fF int32
	var oD, oE, J, oF, oG, oH, oI, fG, fH, fI, fJ, fK, fL, oJ, fM, oK int32
	var fN, oL, oM, bj, fO, oN, oO, k, fP, fQ, fR, fS, fT, oP, oQ, fU int32
	var fV, cS, fW, oR, fX, du, fY, fZ, bQ, oS, oT, oU, oV, dv, f0, f1 int32
	var f2, oW, oX, oY, cT, f3, dw, f4, f5, dx, f6, bR, bS, f7, f8, y int32
	var f9, ga, gb, oZ, dy, at, bT, gc, o0, o1, gd, ge, gf, gg, gh, z int32
	var s, gi, gj, o2, o3, o4, o5, gk, gl, cU, gm, gn, gp, gq, gr, o6 int32
	var gs, gt, o7, o8, o9, gu, d, c, pa, gv, pb, dz, pc, bU, gw, gx int32
	var pd, pe, pf, pg, ph, gy, R, pi, gz, pj, gA, pk, pl, bk, pm, gB int32
	var pn, po, dA, dB, gC, gD, gE, gF, gG, gH, bV, bl, gI, S, gJ, gK int32
	var gL, gM, gN, gO, pp, pq, pr, ps, pt, gP, pu, gQ, gR, gS, pv, gT int32
	var pw, gU, px, py, K, pz, pA, pB, pC, pD, gV, pE, pF, gW, pG, gX int32
	var pH, pI, aa, gY, pJ, dC, pK, bW, gZ, g0, pL, pM, pN, g1, au, g2 int32
	var g3, g4, g5, g6, g7, g8, pO, pP, i, g9, ha, hb, pQ, pR, hc, hd int32
	var cV, he, pS, hf, dD, hg, hh, bX, pT, pU, pV, pW, dE, hi, hj, hk int32
	var pX, pY, pZ, cW, hl, dF, hm, hn, ho, dG, bY, bZ, hp, hq, A, hr int32
	var hs, p0, dH, av, b0, p1, p2, ht, hu, hv, hw, hx, ab, ac, hy, hz int32
	var hA, hB, p3, hC, p4, hD, p5, p6, ad, hE, p7, dI, p8, b1, hF, hG int32
	var p9, qa, qb, hH, aw, hI, hJ, hK, hL, hM, hN, hO, qc, qd, n, hP int32
	var hQ, hR, qe, qf, hS, hT, cX, hU, qg, hV, dJ, hW, hX, b2, qh, qi int32
	var qj, qk, dK, hY, hZ, h0, ql, qm, qn, cY, h1, dL, h2, h3, dM, h4 int32
	var b3, b4, h5, h6, B, h7, h8, qo, dN, ax, b5, qp, qq, h9, ia, ib int32
	var ic, id, ay, az, ie, ig, qr, ih, qs, ii, qt, qu, ae, ij, qv, dO int32
	var qw, b6, ik, il, qx, qy, qz, im, aA, in, io, ip, iq, ir, is, it int32
	var qA, qB, l, iu, iv, iw, qC, qD, ix, iy, cZ, iz, qE, iA, dP, iB int32
	var iC, b7, qF, qG, qH, qI, dQ, iD, iE, iF, qJ, qK, qL, c0, iG, dR int32
	var iH, iI, dS, iJ, b8, b9, iK, iL, C, iM, iN, qM, dT, aB, ca, iO int32
	var qN, qO, iP, iQ, iR, iS, iT, aC, aD, iU, iV, qP, iW, qQ, iX, qR int32
	var qS, af, qT, qU, bm, iY, iZ, i0, i1, i2, i3, i4, qV, qW, j, i5 int32
	var qX, qY, i6, i7, c1, i8, qZ, i9, dU, ja, jb, cb, q0, q1, q2, q3 int32
	var dV, jc, jd, je, q4, q5, q6, c2, jf, dW, jg, jh, dX, ji, cc, cd int32
	var jj, jk, D, jl, jm, q7, dY, ag, ce, q8, q9, jn, jo, jp, jq, jr int32
	var aE, aF, js, jt, ra, ju, rb, jv, rc, rd, ah, jw, re, rf, bn, jx int32
	var jy, jz, jA, jB, jC, c3, rg, jD, rh, jE, ri, rj, bo, rk, rl, o int32
	var jF, jG, jH, rm, rn, jI, jJ, c4, jK, ro, jL, dZ, jM, jN, cf, rp int32
	var rq, rr, rs, d0, jO, jP, jQ, rt, ru, rv, c5, jR, d1, jS, jT, d2 int32
	var jU, cg, ch, jV, jW, E, jX, jY, rw, d3, ai, ci, rx, ry, jZ, j0 int32
	var j1, j2, j3, aG, aH, j4, j5, rz, rA, p, j6, rB, rC, j7, j8, c6 int32
	var j9, rD, ka, d4, kb, kc, cj, rE, rF, rG, rH, d5, kd, ke, kf, rI int32
	var rJ, rK, c7, kg, d6, kh, ki, d7, kj, ck, cl, kk, kl, F, km, kn int32
	var rL, d8, aI, cm, rM, rN, ko, kp, kq, kr, ks, aJ, aK, kt, ku, cn int32
	var co, L, N, h, q, rO, rP, rQ, rR, kv, kw, rS, kx, rT, ky, rU int32
	var rV, O, rW, rX, rY, rZ, kz, kA, kB, kC, kD, kE, r0, kF, r1, kG int32
	var r2, r3, bp, kH, r4, r5, kI, r, kJ, kK, kL, kM, kN, r6, r7, kO int32
	var kP, c8, kQ, r8, kR, d9, kS, kT, cp, r9, sa, sb, sc, ea, kU, kV int32
	var kW, sd, se, sf, c9, kX, eb, kY, kZ, k0, ec, cq, cr, k1, k2, G int32
	var k3, k4, sg, ed, aj, cs, k5, sh, si, k6, k7, k8, k9, la, ct, cu int32
	var lb, lc, ld, le, lf, lg, lh, li, sj, ee, ef, lj, aL, cv, da, lk int32
	var ll, lm, eg, eh, ln, lo, lp, lq, sk, ei, ej, lr, ls, lt, lu, lv int32
	var sl, lw, lx, sm, sn, so, ek, el, ly, lz, lA, lB, lC, sp, lD, lE int32
	var sq, sr, ss, db, dc, dd, lF, lG, lH, st, lI, lJ, su, sv, sw, lK int32
	var lL, lM, lN, lO, lP, lQ, lR, sx, lS, lT, em, lU, lV, lW, lX, lY int32
	var lZ, l5, l6, sy, sz, sA, en, eo, bq, br, bs, bt, bu, l7, l8, l9 int32
	var ma, mb, mc, md, me, sB, mf, mg, sC, sD, sE, mh, mi, mj, mk, cw int32
	var cx, cy, ml, mm, mn, sF, mo, sG, mp, sH, sI, P, sJ, sK, sL, sM int32
	var sN, mq, sO, sP, sQ, sR, V, sS, sT, sU, ak, sV, sW, ep, eq, mr int32
	var ms, mt, mu, er, cz, mv, mw, mx, cA, my, mz, sX, sY, sZ, es, et int32
	var mA, mB, mC, mD, cB, eu, mE, mF, ev, mG, mH, mI, mJ, s0, s1, de int32
	var s2, mK, s3, mL, W, X, Y, Z, al, am, an, ao, cC, cD, cE, cF int32
	var cG, aM, aN, aO, aP, aQ, ew, ex, ey, ez, eA, eB, aR, aS, ap, aT int32
	var aU, aV, aW, mM, mN, mO, mP, mQ, mR, mS, mT, s4, mU, s5, mV, s6 int32
	var s7, bv, s8, mW, s9, ta, tb, mX, mY, mZ, m0, tc, eC, m1, td, te int32
	var tf, tg, m2, m3, df, eD, m4, m5, m6, m7, bw, bx, by, bz, bA, bB int32
	var m8, m9, aX, aY, aZ, a0, a1, cH, aq, bC, bD, bE, bF, bG, bH, na int32
	var nb, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, nc, nd, dg int32
	var be, dh, di, bf, ne, nf, ng, nh, e, f, g, v, w, x, ni, bI int32
	var bJ, bK, cI, cJ, cK, nj, nk, bg, dj, nl, nm int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oV, oY, o9, pW, pZ, qk, qn, qI, qL, q3, q6, rs, rv, rH, rK, sc
	_, _, _, _, _, _ = sf, so, ss, sw, sA, sE
	nn = m.G0
	b = nn - 384
	m.G0 = b
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eE + 1
cq:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[182])))
	if np == 0 {
		goto P
	}
	nq = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[183])))
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if eG == 0 {
		goto cr
	}
	ns = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	T = ns
cs:
	if T != 0 {
		goto ct
	}
	e = l1
	f = 0
	g = 853
a:
	v = e
	w = f
	x = g
b:
	ni = m.G1
	Fn8287(m, ni+48377, x, ni+1665)
	a = m.M
	bI = v
	bJ = w
	bK = 0
q:
	if bJ == 0 {
		bg = bI
		dj = bK
		goto E
	}
	cI = bI
	cJ = bJ
	cK = bK
Q:
	nj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nj {
		bg = cI
		dj = cK
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nk
	if nk != 0 {
		bg = cI
		dj = cK
		goto E
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	bg = cI
	dj = cK
E:
	if bg == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	m.G0 = b + 384
	return dj
r:
	if bf == 0 {
		goto G
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ne {
		goto G
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nf
	if nf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	ng = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ng {
		goto H
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nh
	if nh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	e = dg
	f = di
	g = dh
	goto a
l:
	nc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nc {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nd
	if nd != 0 {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	dg = a8
	be = a9
	dh = bb
	di = bc
	bf = bd
	goto r
g:
	if a4 == 0 {
		dg = a2
		be = a3
		dh = a5
		di = a6
		bf = a7
		goto r
	}
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
	bd = a7
	goto l
h:
	na = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < na {
		goto R
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nb
	if nb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	a2 = bC
	a3 = bD
	a4 = bE
	a5 = bF
	a6 = bG
	a7 = bH
	goto g
i:
	cH = 0
	if aX == cH {
		a2 = aY
		a3 = cH
		a4 = aZ
		a5 = a0
		a6 = a1
		a7 = cH
		goto g
	}
	aq = aX
	bC = aY
	bD = cH
	bE = aZ
	bF = a0
	bG = a1
	bH = cH
	goto h
s:
	m8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m8 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m9
	if m9 != 0 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aX = bw
	aY = bx
	aZ = by
	a0 = bz
	a1 = bB
	goto i
S:
	m7 = 0
	bw = m7
	bx = l1
	by = m4
	bz = m5
	bA = m6
	bB = m7
	goto s
T:
	m4 = 0
	m5 = 855
	m6 = as
	goto S
U:
	e = l1
	f = 0
	g = cN
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(df))) = m2 + 1
	*(*int32)(unsafe.Add(a, uint32(eD)+20)) = df
	cI = m3
	cJ = df
	cK = eD
	goto Q
W:
	mR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mR {
		goto X
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mS
	if mS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if mQ == 0 {
		goto cu
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
cv:
	s4 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[189])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if mV == 0 {
		goto cw
	}
	s6 = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, l0, mU)
	a = m.M
	bv = s6
cx:
	s8 = m.G5
	if bv != 0 {
		goto cy
	}
	mW = 0
	a8 = s8
	a9 = mW
	ba = l0
	bb = 874
	bc = c
	bd = mW
	goto l
Y:
	mP = 0
	a8 = mO
	a9 = mP
	ba = V
	bb = 878
	bc = c
	bd = mP
	goto l
j:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto Z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	if aV == 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aW
		goto i
	}
	bw = aR
	bx = aS
	by = aT
	bz = aU
	bA = aV
	bB = aW
	goto s
I:
	aR = ew
	aS = ex
	ap = ey
	aT = 0
	aU = ez
	aV = eA
	aW = eB
	goto j
f:
	ew = 0
	ex = aM
	ey = aN
	ez = aO
	eA = aP
	eB = aQ
	goto I
P:
	nC = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[183])))
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if eR == 0 {
		goto cz
	}
	nE = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, l0, eQ)
	a = m.M
	U = nE
cA:
	if U != 0 {
		goto cB
	}
	e = l1
	f = 0
	g = 855
	goto a
cr:
	nt = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	T = nt
	goto cs
ct:
	nu = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[184])))
	nv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if eI == 0 {
		goto cC
	}
	nw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, T, eH)
	a = m.M
	ar = nw
cD:
	if ar != 0 {
		goto cE
	}
	eJ = 0
	aM = l1
	aN = T
	aO = 853
	aP = eJ
	aQ = eJ
	goto f
cC:
	nx = m.Env.PyObject_GetAttr(m, T, eH)
	a = m.M
	ar = nx
	goto cD
cE:
	eK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[190])))
	bL = Fn8273(m, nz)
	a = m.M
	if bL == 0 {
		m4 = 0
		m5 = 853
		m6 = ar
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ab
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eO {
		goto ac
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eP
	if eP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	if ar != bL {
		goto P
	}
	cL = 0
	nA = m.G52
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	Fn8322(m, nB, cL, cL, cL)
	a = m.M
	e = l1
	f = cL
	g = 853
	goto a
cz:
	nF = m.Env.PyObject_GetAttr(m, l0, eQ)
	a = m.M
	U = nF
	goto cA
cB:
	nG = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[184])))
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if eT == 0 {
		goto cF
	}
	nI = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, U, eS)
	a = m.M
	as = nI
cG:
	if as != 0 {
		goto cH
	}
	eU = 0
	aM = l1
	aN = U
	aO = 855
	aP = eU
	aQ = eU
	goto f
cF:
	nJ = m.Env.PyObject_GetAttr(m, U, eS)
	a = m.M
	as = nJ
	goto cG
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto ad
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	eX = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[185])))
	dk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[186])))
	nL = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dk, nL)
	a = m.M
	if bM == 0 {
		goto cI
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eY {
		bh = bM
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eY + 1
	bh = bM
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	if as != bh {
		goto cJ
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[182])))
	if nQ == 0 {
		goto ah
	}
	nR = m.G5
	if l4 != nR {
		goto ah
	}
	cM = 0
	nS = m.G52
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	Fn8322(m, nT, cM, cM, cM)
	a = m.M
	e = l1
	f = cM
	g = 856
	goto a
cI:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cK
	}
	nM = m.G17
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, eZ, nN)
	a = m.M
	if nO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e0 = Fn8290(m, dk)
	a = m.M
	if e0 == 0 {
		goto T
	}
	bh = e0
	goto ae
cJ:
	oB = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[187])))
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if fF == 0 {
		goto cL
	}
	oD = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, l0, fE)
	a = m.M
	J = oD
cM:
	if J != 0 {
		goto cN
	}
	e = l1
	f = 0
	g = 863
	goto a
ah:
	cN = 857
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[191])))
	H = Fn8273(m, nV)
	a = m.M
	if H == 0 {
		goto U
	}
	nW = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[192])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if e6 == 0 {
		goto cO
	}
	nY = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	t = nY
cP:
	dl = 0
	if t != 0 {
		goto cQ
	}
	e9 = 0
cR:
	fa = 0
	aq = H
	bC = l1
	bD = fa
	bE = e9
	bF = 858
	bG = dl
	bH = fa
	goto h
cO:
	nZ = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	t = nZ
	goto cP
t:
	od = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[193])))
	oe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if fd == 0 {
		goto cS
	}
	of = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, l4, fc)
	a = m.M
	u = of
cT:
	if u != 0 {
		goto cU
	}
	fg = 0
cV:
	aq = H
	bC = l1
	bD = 0
	bE = fg
	bF = 859
	bG = dl
	bH = I
	goto h
ai:
	if 1073741823 < dn {
		I = cP
		goto t
	}
	fb = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fb
	if fb != 0 {
		I = cP
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = cP
	goto t
cW:
	oc = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = oc
	cP = cO
	goto ai
cQ:
	dm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n0 = m.G25
	if dm != n0 {
		goto cX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e7 <= 1073741823 {
		goto cY
	}
	I = t
	goto t
cX:
	n1 = m.G24
	if dm != n1 {
		goto cZ
	}
	n2 = m.G24
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+44))
	n4 = m.T0[n3].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	cO = n4
aj:
	if cO != 0 {
		goto cW
	}
	e9 = t
	goto cR
cY:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = e8
	dn = e8
	cP = t
	goto ai
cZ:
	n5 = m.G23
	if dm == n5 {
		n6 = m.G23
		n7 = *(*int32)(unsafe.Add(a, uint32(n6)+44))
		n8 = m.T0[n7].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		cO = n8
		goto aj
	}
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[194])))
	ob = m.Env.PyObject_Format(m, t, oa)
	a = m.M
	cO = ob
	goto aj
cS:
	og = m.Env.PyObject_GetAttr(m, l4, fc)
	a = m.M
	u = og
	goto cT
u:
	dq = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = I
	fi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Q
	ox = *(*int32)(unsafe.Add(a, uint32(I)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fk = 25
	fl = 31
	fm = 2
	fn = 7
	bN = Fn8468(m, b+352, 5, ox+oy+103, fj<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fj)>>(uint(fm)%32))&fn|(fi<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fi)>>(uint(fm)%32))&fn))
	a = m.M
	if bN != 0 {
		goto c0
	}
	aq = H
	bC = l1
	bD = Q
	bE = 0
	bF = 858
	bG = dl
	bH = I
	goto h
ak:
	if 1073741823 < dp {
		Q = cR
		goto u
	}
	fh = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fh
	if fh != 0 {
		Q = cR
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Q = cR
	goto u
c1:
	ot = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = ot
	cR = cQ
	goto ak
cU:
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oh = m.G25
	if do != oh {
		goto c2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if fe <= 1073741823 {
		goto c3
	}
	Q = u
	goto u
c2:
	oi = m.G24
	if do != oi {
		goto c4
	}
	oj = m.G24
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+44))
	ol = m.T0[ok].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cQ = ol
al:
	if cQ != 0 {
		goto c1
	}
	fg = u
	goto cV
c3:
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	dp = ff
	cR = u
	goto ak
c4:
	om = m.G23
	if do == om {
		on = m.G23
		oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
		op = m.T0[oo].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cQ = op
		goto al
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[194])))
	os = m.Env.PyObject_Format(m, u, or)
	a = m.M
	cQ = os
	goto al
c0:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto am
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	fq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fq {
		goto an
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fr
	if fr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	oz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oA = m.G22
	if oz == oA {
		goto c5
	}
	fw = b + 380
	dt = 0
	bO = H
	fx = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bN
	bP = Fn8274(m, bO, fw, fx, 0)
	a = m.M
	Fn8256(m, dt)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ap:
	if bP == 0 {
		goto U
	}
	bi = 0
	Fn8322(m, bP, bi, bi, bi)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fC {
		e = l1
		f = bi
		g = cN
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fD
	if fD != 0 {
		e = l1
		f = bi
		g = cN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	e = l1
	f = bi
	g = cN
	goto a
c5:
	dr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fs {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fs + 1
c7:
	ft = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ft {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ft + 1
c8:
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fw = b + 376
	dt = ds
	bO = dr
	fx = 2
	goto c6
cL:
	oE = m.Env.PyObject_GetAttr(m, l0, fE)
	a = m.M
	J = oE
	goto cM
cN:
	oF = m.G12
	if J == oF {
		goto ar
	}
	oG = m.G11
	if J == oG {
		goto ar
	}
	oH = m.G5
	if J != oH {
		goto c9
	}
ar:
	oI = m.G12
	fI = base.B2i32(J == oI)
da:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if fI != 0 {
		goto db
	}
	d = l1
	c = 0
dc:
	pa = m.G5
	if d != pa {
		goto at
	}
	gv = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[185])))
	dz = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[198])))
	pc = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pb, dz, pc)
	a = m.M
	if bU == 0 {
		goto dd
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gw {
		R = bU
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gw + 1
	R = bU
au:
	pi = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[183])))
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if gA == 0 {
		goto de
	}
	pk = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, l0, gz)
	a = m.M
	bk = pk
df:
	pm = m.G5
	if bk != 0 {
		goto dg
	}
	gB = 0
	a8 = pm
	a9 = gB
	ba = R
	bb = 869
	bc = c
	bd = gB
	goto l
m:
	aM = cC
	aN = cD
	aO = cF
	aP = cG
	aQ = cE
	goto f
d:
	cC = al
	cD = am
	cE = an
	cF = ao
	cG = 0
	goto m
e:
	if X == 0 {
		e = W
		f = Y
		g = Z
		goto a
	}
	al = W
	am = X
	an = Y
	ao = Z
	goto d
c9:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fG <= fH {
		fI = fH
		goto da
	}
	W = l1
	X = J
	Y = fG
	Z = 863
	goto e
av:
	mm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mm {
		goto aw
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mn
	if mn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if ml == 0 {
		goto dh
	}
	sF = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[189])))
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if mp == 0 {
		goto di
	}
	sH = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, l0, mo)
	a = m.M
	P = sH
dj:
	sJ = m.G5
	if P != 0 {
		goto dk
	}
	v = sJ
	w = c
	x = 873
	goto b
n:
	a8 = d
	a9 = cw
	ba = cx
	bb = cy
	bc = c
	bd = 0
	goto l
ax:
	cw = 0
	cx = aa
	cy = 880
	goto n
ay:
	aR = 0
	aS = d
	ap = mh
	aT = mi
	aU = mj
	aV = mk
	aW = c
	goto j
az:
	md = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < md {
		goto aA
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = me
	if me != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	sB = Fn8426(m)
	a = m.M
	if sB != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mc
	mf = m.G1
	if av != 0 {
		goto dm
	}
	mg = 21106
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mf + mg
	sC = m.G26
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_Format(m, sD, mf+41674, b+288)
	a = m.M
dl:
	a2 = d
	a3 = 0
	a4 = av
	a5 = 881
	a6 = c
	a7 = 0
	goto g
aB:
	bw = mb
	bx = d
	by = l8
	bz = l9
	bA = ma
	bB = c
	goto s
aC:
	al = d
	am = ad
	an = c
	ao = 882
	goto d
k:
	l7 = 0
	aq = bq
	bC = br
	bD = l7
	bE = bs
	bF = bt
	bG = bu
	bH = l7
	goto h
J:
	bq = n
	br = d
	bs = en
	bt = eo
	bu = c
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lU
	l5 = m.G1
	if lX != 0 {
		goto do
	}
	l6 = 104795
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5 + l6
	sy = m.G26
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_Format(m, sz, l5+41674, b+32)
	a = m.M
	W = lV
	X = lW
	Y = lY
	Z = lZ
	goto e
aE:
	lU = lS
	lV = d
	lW = em
	lX = base.B2i32(em == 0)
	lY = c
	lZ = lT
	goto aD
aF:
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		goto aG
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	lR = 883
	sx = Fn8426(m)
	a = m.M
	if sx == 0 {
		lS = lO
		lT = lR
		em = ax
		goto aE
	}
	W = d
	X = ax
	Y = c
	Z = lR
	goto e
aH:
	aR = 0
	aS = d
	ap = lN
	aT = lM
	aU = lK
	aV = lL
	aW = c
	goto j
aI:
	bq = ae
	br = d
	bs = 0
	bt = 884
	bu = c
	goto k
aJ:
	lG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lG {
		goto aK
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lH
	if lH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	st = Fn8426(m)
	a = m.M
	if st != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lF
	lI = m.G1
	if aB != 0 {
		goto dr
	}
	lJ = 21106
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lI + lJ
	su = m.G26
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, lI+41674, b+240)
	a = m.M
dq:
	aX = aB
	aY = d
	aZ = 0
	a0 = 885
	a1 = c
	goto i
v:
	a2 = d
	a3 = 0
	a4 = dd
	a5 = db
	a6 = c
	a7 = dc
	goto g
aL:
	lz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lz {
		goto aM
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lA
	if lA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	lB = 887
	lC = 0
	sp = Fn8426(m)
	a = m.M
	if sp != 0 {
		db = lB
		dc = lC
		dd = ag
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ly
	lD = m.G1
	if ag != 0 {
		goto dt
	}
	lE = 21106
du:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD + lE
	sq = m.G26
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_Format(m, sr, lD+41674, b+192)
	a = m.M
	db = lB
	dc = lC
	dd = ag
	goto v
K:
	bq = o
	br = d
	bs = ek
	bt = el
	bu = c
	goto k
aN:
	ls = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ls {
		goto aO
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lt
	if lt != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	lu = 889
	lv = 0
	sl = Fn8426(m)
	a = m.M
	if sl != 0 {
		db = lu
		dc = lv
		dd = ai
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lr
	lw = m.G1
	if ai != 0 {
		goto dv
	}
	lx = 21106
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lw + lx
	sm = m.G26
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lw+41674, b+144)
	a = m.M
	db = lu
	dc = lv
	dd = ai
	goto v
L:
	bq = p
	br = d
	bs = ei
	bt = ej
	bu = c
	goto k
aP:
	lo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lo {
		goto aQ
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lp
	if lp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	lq = 892
	sk = Fn8426(m)
	a = m.M
	if sk == 0 {
		lS = ln
		lT = lq
		em = aI
		goto aE
	}
	W = d
	X = aI
	Y = c
	Z = lq
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eh)+20)) = eg
	cI = lm
	cJ = eg
	cK = eh
	goto Q
db:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL + 1
dx:
	oJ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[187])))
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if fN == 0 {
		goto dy
	}
	oL = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l0, fM)
	a = m.M
	bj = oL
dz:
	if bj != 0 {
		goto dA
	}
	fO = 0
	bq = l0
	br = l1
	bs = fO
	bt = 864
	bu = fO
	goto k
dy:
	oM = m.Env.PyObject_GetAttr(m, l0, fM)
	a = m.M
	bj = oM
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	k = m.Env.PyObject_VectorcallMethod(m, oO, b+352, int32(-2147483642), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aT:
	if k == 0 {
		e = l1
		f = 0
		g = 864
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oP = m.G32
	if fT == oP {
		goto dB
	}
	oQ = m.G37
	if fT != oQ {
		goto dC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fU != 2 {
		bQ = fU
		goto aU
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fW {
		fX = fV
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fW + 1
	oR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fX = oR
dD:
	du = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(du)))
	if fY <= 1073741823 {
		f5 = cS
		dx = du
		f6 = fY
		goto aV
	}
	bR = cS
	bS = du
aW:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		z = bR
		s = bS
		goto w
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 == 0 {
		gf = k
		gg = bR
		gh = bS
		goto aX
	}
	z = bR
	s = bS
w:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gi {
		goto aY
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gj
	if gj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aY:
	o2 = m.G12
	if s == o2 {
		goto aZ
	}
	o3 = m.G11
	if s == o3 {
		goto aZ
	}
	o4 = m.G5
	if s != o4 {
		goto dE
	}
aZ:
	o5 = m.G12
	gl = base.B2i32(s == o5)
dF:
	if gl != 0 {
		goto dG
	}
	d = z
	c = s
	goto dc
a0:
	gq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gq {
		goto a1
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gr
	if gr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a1:
	o6 = Fn8426(m)
	a = m.M
	if o6 != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gs = m.G1
	if at != 0 {
		goto dI
	}
	gt = 21106
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gs + gt
	o7 = m.G26
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, gs+41674, b+336)
	a = m.M
dH:
	gu = 0
	a2 = l1
	a3 = gu
	a4 = at
	a5 = 864
	a6 = 0
	a7 = gu
	goto g
aX:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	z = gg
	s = gh
	goto w
dK:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto a2
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	oZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(oZ)+112))
	at = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if at != 0 {
		goto dL
	}
	gp = 0
	goto a0
a3:
	f9 = 0
	aM = l1
	aN = k
	aO = 864
	aP = f9
	aQ = f9
	goto f
dC:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dK
	}
	goto a3
aV:
	*(*int32)(unsafe.Add(a, uint32(dx))) = f6 + 1
	bR = f5
	bS = dx
	goto aW
dM:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f3 + 1
dN:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= f4 {
		bR = cT
		bS = dw
		goto aW
	}
	f5 = cT
	dx = dw
	f6 = f4
	goto aV
aU:
	if bQ < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	oS = m.G1
	oT = m.G26
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_Format(m, oU, oS+104471, b+304)
	a = m.M
	goto a3
dB:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fZ == 2 {
		goto dM
	}
	bQ = fZ
	goto aU
dO:
	dv = 0
	f0 = 864
	if !(dv <= bQ) {
		aM = l1
		aN = k
		aO = f0
		aP = 0
		aQ = dv
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	f1 = m.G1
	if bQ == 1 {
		goto dP
	}
	f2 = 21106
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f1 + f2
	oW = m.G26
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, f1+41674, b+320)
	a = m.M
	aM = l1
	aN = k
	aO = f0
	aP = 0
	aQ = dv
	goto f
dP:
	f2 = 104795
	goto dQ
dL:
	bT = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT == 0 {
		gp = 1
		goto a0
	}
	gc = 0
	o0 = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	o1 = Fn8424(m, o0)
	a = m.M
	if !(gc <= o1) {
		bw = bT
		bx = l1
		by = at
		bz = 864
		bA = y
		bB = gc
		goto s
	}
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gd {
		z = at
		s = bT
		goto w
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ge
	if ge != 0 {
		z = at
		s = bT
		goto w
	}
	gf = y
	gg = at
	gh = bT
	goto aX
dE:
	gk = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= gk {
		gl = gk
		goto dF
	}
	v = z
	w = s
	x = 865
	goto b
dG:
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU == 0 {
		v = z
		w = s
		x = 866
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gm + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = z
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= gn {
		lm = z
		eg = s
		eh = cU
		goto aR
	}
	m2 = gn
	m3 = z
	df = s
	eD = cU
	goto V
dI:
	gt = 104795
	goto dJ
at:
	pF = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[199])))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gX == 0 {
		goto dS
	}
	pH = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aa = pH
dT:
	if aa != 0 {
		goto dU
	}
	e = d
	f = c
	g = 880
	goto a
dd:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a4
	}
	pd = m.G17
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.G5
	pg = m.Env.PyErr_GivenExceptionMatches(m, gx, pe)
	a = m.M
	if pg != 0 {
		goto dV
	}
	v = pf
	w = c
	x = 869
	goto b
a4:
	ph = m.G5
	gy = Fn8290(m, dz)
	a = m.M
	if gy != 0 {
		R = gy
		goto au
	}
	v = ph
	w = c
	x = 869
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
de:
	pl = m.Env.PyObject_GetAttr(m, l0, gz)
	a = m.M
	bk = pl
	goto df
dg:
	pn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	po = m.G22
	if pn == po {
		goto dW
	}
	gG = b + 356
	gH = -2147483647
	bV = R
	bl = 0
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bl
	gI = 0
	S = Fn8274(m, bV, gG, gH, gI)
	a = m.M
	if bl == gI {
		goto M
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto M
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	gL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gN {
		goto a6
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gO
	if gO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a6:
	pp = m.G5
	if S != 0 {
		goto dY
	}
	v = pp
	w = c
	x = 869
	goto b
dW:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gC {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gC + 1
dZ:
	gD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = gD + 1
d0:
	gE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	gG = b + 352
	gH = 2
	bV = dA
	bl = dB
	goto dX
dY:
	pq = m.G12
	if S == pq {
		goto a8
	}
	pr = m.G11
	if S == pr {
		goto a8
	}
	ps = m.G5
	if S != ps {
		goto d1
	}
a8:
	pt = m.G12
	gQ = base.B2i32(S == pt)
d2:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gR {
		goto a9
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gS
	if gS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	if gQ != 0 {
		goto at
	}
	pv = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[200])))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if gU == 0 {
		goto d3
	}
	px = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, l0, gT)
	a = m.M
	K = px
d4:
	pz = m.G5
	if K != 0 {
		goto d5
	}
	v = pz
	w = c
	x = 872
	goto b
d1:
	gP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	pu = m.G5
	if 0 <= gP {
		gQ = gP
		goto d2
	}
	W = pu
	X = S
	Y = c
	Z = 869
	goto e
d3:
	py = m.Env.PyObject_GetAttr(m, l0, gT)
	a = m.M
	K = py
	goto d4
d5:
	pA = m.G12
	if K == pA {
		goto ba
	}
	pB = m.G11
	if K == pB {
		goto ba
	}
	pC = m.G5
	if K != pC {
		goto d6
	}
ba:
	pD = m.G12
	ml = base.B2i32(K == pD)
	goto av
d6:
	gV = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	pE = m.G5
	if 0 <= gV {
		ml = gV
		goto av
	}
	W = pE
	X = K
	Y = c
	Z = 872
	goto e
dS:
	pI = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aa = pI
	goto dT
dU:
	gY = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[185])))
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[201])))
	pK = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, pJ, dC, pK)
	a = m.M
	if bW == 0 {
		goto d7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gZ {
		au = bW
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gZ + 1
	au = bW
bb:
	g2 = 0
	g3 = Fn8472(m, aa, au)
	a = m.M
	if g2 <= g3 {
		goto d8
	}
	mh = au
	mi = aa
	mj = 880
	mk = g2
	goto ay
d7:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto d9
	}
	pL = m.G17
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_GivenExceptionMatches(m, g0, pM)
	a = m.M
	if pN == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	g1 = Fn8290(m, dC)
	a = m.M
	if g1 == 0 {
		goto ax
	}
	au = g1
	goto bb
d8:
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g4 {
		goto bc
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	if g5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto bd
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bd:
	if g3 == 0 {
		goto ea
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	i = m.Env.PyObject_VectorcallMethod(m, pP, b+352, int32(-2147483643), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g9 {
		goto be
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ha
	if ha != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
be:
	if i != 0 {
		goto ec
	}
	e = d
	f = c
	g = 881
	goto a
o:
	rO = m.G12
	if h == rO {
		goto bf
	}
	rP = m.G11
	if h == rP {
		goto bf
	}
	rQ = m.G5
	if h != rQ {
		goto ed
	}
bf:
	rR = m.G12
	kw = base.B2i32(h == rR)
ee:
	if kw != 0 {
		goto bg
	}
	rS = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[189])))
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(rT)+72))
	if ky == 0 {
		goto ef
	}
	rU = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l0, kx)
	a = m.M
	O = rU
eg:
	if O == 0 {
		goto bh
	}
	rW = m.G12
	if O == rW {
		goto bi
	}
	rX = m.G11
	if O == rX {
		goto bi
	}
	rY = m.G5
	if O != rY {
		goto eh
	}
bi:
	rZ = m.G12
	kB = base.B2i32(O == rZ)
ei:
	kC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kC {
		goto bj
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kD
	if kD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bj:
	if kB == 0 {
		goto bg
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kE + 1
ej:
	r0 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[189])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if kG == 0 {
		goto ek
	}
	r2 = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, l0, kF)
	a = m.M
	bp = r2
el:
	if bp != 0 {
		goto em
	}
	kH = 0
	a2 = q
	a3 = kH
	a4 = l0
	a5 = 895
	a6 = h
	a7 = kH
	goto g
ea:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[199])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto en
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ad = p5
eo:
	if ad != 0 {
		goto ep
	}
	e = d
	f = c
	g = 882
	goto a
ec:
	hb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pQ = m.G32
	if hb == pQ {
		goto eq
	}
	pR = m.G37
	if hb != pR {
		goto er
	}
	hc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hc != 2 {
		bX = hc
		goto bk
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < he {
		hf = hd
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = he + 1
	pS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hf = pS
es:
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hg <= 1073741823 {
		hn = cV
		ho = hg
		dG = dD
		goto bl
	}
	bY = cV
	bZ = dD
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		ab = bY
		ac = bZ
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq == 0 {
		hv = i
		hw = bY
		hx = bZ
		goto bn
	}
	ab = bY
	ac = bZ
x:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto bo
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bo:
	if c != 0 {
		goto et
	}
	h = ac
	q = ab
	goto o
bn:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	ab = hw
	ac = hx
	goto x
er:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto eu
	}
	al = d
	am = i
	an = c
	ao = 881
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(dG))) = ho + 1
	bY = hn
	bZ = dG
	goto bm
ev:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hl {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hl + 1
ew:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= hm {
		bY = cW
		bZ = dF
		goto bm
	}
	hn = cW
	ho = hm
	dG = dF
	goto bl
bk:
	if bX < 3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	pT = m.G1
	pU = m.G26
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+104471, b+256)
	a = m.M
	al = d
	am = i
	an = c
	ao = 881
	goto d
eq:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hh == 2 {
		goto ev
	}
	bX = hh
	goto bk
ex:
	dE = 0
	hi = 881
	if bX < dE {
		cC = d
		cD = i
		cE = c
		cF = hi
		cG = dE
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bX
	hj = m.G1
	if bX == 1 {
		goto ey
	}
	hk = 21106
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hj + hk
	pX = m.G26
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, hj+41674, b+272)
	a = m.M
	cC = d
	cD = i
	cE = c
	cF = hi
	cG = dE
	goto m
ey:
	hk = 104795
	goto ez
eu:
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto bp
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bp:
	p0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(p0)+112))
	av = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if av == 0 {
		mc = 0
		goto az
	}
	b0 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if b0 == 0 {
		mc = 1
		goto az
	}
	p1 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	p2 = Fn8424(m, p1)
	a = m.M
	if !(0 <= p2) {
		l8 = av
		l9 = 881
		ma = A
		mb = b0
		goto aB
	}
	ht = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ht {
		ab = av
		ac = b0
		goto x
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hu
	if hu != 0 {
		ab = av
		ac = b0
		goto x
	}
	hv = A
	hw = av
	hx = b0
	goto bn
et:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(hA <= 1073741823) {
		h = ac
		q = ab
		goto o
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hB
	if hB != 0 {
		h = ac
		q = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	q = ab
	goto o
en:
	p6 = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ad = p6
	goto eo
ep:
	hE = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[185])))
	dI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[203])))
	p8 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, p7, dI, p8)
	a = m.M
	if b1 == 0 {
		goto eA
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hF {
		aw = b1
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF + 1
	aw = b1
bq:
	hI = 0
	hJ = m.Env.PySequence_Contains(m, aw, ad)
	a = m.M
	if hI <= hJ {
		goto eB
	}
	ew = aw
	ex = d
	ey = ad
	ez = 882
	eA = hI
	eB = c
	goto I
eA:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto eC
	}
	p9 = m.G17
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, hG, qa)
	a = m.M
	if qb == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	hH = Fn8290(m, dI)
	a = m.M
	if hH == 0 {
		goto aC
	}
	aw = hH
	goto bq
eB:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	hM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	if hJ != 1 {
		goto eD
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hO {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hO + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	n = m.Env.PyObject_VectorcallMethod(m, qd, b+352, int32(-2147483643), int32(0))
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hP {
		goto bt
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	if hQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bt:
	if n != 0 {
		goto eF
	}
	e = d
	f = c
	g = 883
	goto a
c:
	Fn8256(m, c)
	a = m.M
	h = L
	q = N
	goto o
p:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = cn
	N = co
	goto c
eD:
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[199])))
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if ii == 0 {
		goto eG
	}
	qt = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	ae = qt
eH:
	if ae != 0 {
		goto eI
	}
	e = d
	f = c
	g = 884
	goto a
eF:
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qe = m.G32
	if hR == qe {
		goto eJ
	}
	qf = m.G37
	if hR != qf {
		goto eK
	}
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hS != 2 {
		b2 = hS
		goto bu
	}
	hT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hU {
		hV = hT
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hU + 1
	qg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hV = qg
eL:
	dJ = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hW <= 1073741823 {
		h3 = hW
		dM = dJ
		h4 = cX
		goto bv
	}
	b3 = dJ
	b4 = cX
bw:
	h5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h5 {
		ay = b3
		az = b4
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h6
	if h6 == 0 {
		ib = n
		ic = b3
		id = b4
		goto bx
	}
	ay = b3
	az = b4
y:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		L = ay
		N = az
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ig
	if ig == 0 {
		cn = ay
		co = az
		goto p
	}
	L = ay
	N = az
	goto c
bx:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	ay = ic
	az = id
	goto y
eM:
	h7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h7 {
		goto by
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h8
	if h8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	qo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	ax = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if ax != 0 {
		goto eN
	}
	lO = 0
	goto aF
bz:
	en = 0
	eo = 883
	goto J
eK:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto eM
	}
	goto bz
bv:
	*(*int32)(unsafe.Add(a, uint32(dM))) = h3 + 1
	b3 = dM
	b4 = h4
	goto bw
eO:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < h1 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = h1 + 1
eP:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= h2 {
		b3 = dL
		b4 = cY
		goto bw
	}
	h3 = h2
	dM = dL
	h4 = cY
	goto bv
bu:
	if b2 < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qh = m.G1
	qi = m.G26
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_Format(m, qj, qh+104471, b+48)
	a = m.M
	goto bz
eJ:
	hX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hX == 2 {
		goto eO
	}
	b2 = hX
	goto bu
eQ:
	dK = 0
	hY = 883
	if b2 < dK {
		en = dK
		eo = hY
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	hZ = m.G1
	if b2 == 1 {
		goto eR
	}
	h0 = 21106
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ + h0
	ql = m.G26
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, hZ+41674, b+64)
	a = m.M
	en = dK
	eo = hY
	goto J
eR:
	h0 = 104795
	goto eS
eN:
	b5 = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b5 == 0 {
		lO = 1
		goto aF
	}
	qp = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	qq = Fn8424(m, qp)
	a = m.M
	if !(0 <= qq) {
		lK = 883
		lL = B
		lM = b5
		lN = ax
		goto aH
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h9 {
		ay = b5
		az = ax
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ia
	if ia != 0 {
		ay = b5
		az = ax
		goto y
	}
	ib = B
	ic = b5
	id = ax
	goto bx
eG:
	qu = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	ae = qu
	goto eH
eI:
	ij = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[185])))
	dO = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[205])))
	qw = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, qv, dO, qw)
	a = m.M
	if b6 == 0 {
		goto eT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ik {
		aA = b6
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik + 1
	aA = b6
bA:
	in = 0
	io = Fn8472(m, ae, aA)
	a = m.M
	if in <= io {
		goto eU
	}
	aq = ae
	bC = d
	bD = 0
	bE = aA
	bF = 884
	bG = c
	bH = in
	goto h
eT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto eV
	}
	qx = m.G17
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, il, qy)
	a = m.M
	if qz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	im = Fn8290(m, dO)
	a = m.M
	if im == 0 {
		goto aI
	}
	aA = im
	goto bA
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ip {
		goto bB
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iq
	if iq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bB:
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto bC
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = is
	if is != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	if io == 0 {
		goto eW
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, qB, b+352, int32(-2147483643), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iu {
		goto bD
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iv
	if iv != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bD:
	if l != 0 {
		goto eY
	}
	e = d
	f = c
	g = 885
	goto a
eW:
	qP = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[199])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if iX == 0 {
		goto eZ
	}
	qR = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	af = qR
e0:
	if af != 0 {
		goto e1
	}
	e = d
	f = c
	g = 886
	goto a
eY:
	iw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qC = m.G32
	if iw == qC {
		goto e2
	}
	qD = m.G37
	if iw != qD {
		goto e3
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ix != 2 {
		b7 = ix
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iz {
		iA = iy
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iz + 1
	qE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iA = qE
e4:
	dP = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iB <= 1073741823 {
		iI = iB
		dS = dP
		iJ = cZ
		goto bF
	}
	b8 = dP
	b9 = cZ
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iK {
		aC = b8
		aD = b9
		goto z
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iL
	if iL == 0 {
		iR = l
		iS = b8
		iT = b9
		goto bH
	}
	aC = b8
	aD = b9
z:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		L = aC
		N = aD
		goto c
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV == 0 {
		cn = aC
		co = aD
		goto p
	}
	L = aC
	N = aD
	goto c
bH:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	aC = iS
	aD = iT
	goto z
e5:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iM {
		goto bI
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iN
	if iN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bI:
	qM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(qM)+112))
	aB = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aB != 0 {
		goto e6
	}
	lF = 0
	goto aJ
bJ:
	cw = 0
	cx = l
	cy = 885
	goto n
e3:
	C = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if C != 0 {
		goto e5
	}
	goto bJ
bF:
	*(*int32)(unsafe.Add(a, uint32(dS))) = iI + 1
	b8 = dS
	b9 = iJ
	goto bG
e7:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iG + 1
e8:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= iH {
		b8 = dR
		b9 = c0
		goto bG
	}
	iI = iH
	dS = dR
	iJ = c0
	goto bF
bE:
	if b7 < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	qF = m.G1
	qG = m.G26
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.Env.PyErr_Format(m, qH, qF+104471, b+208)
	a = m.M
	goto bJ
e2:
	iC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iC == 2 {
		goto e7
	}
	b7 = iC
	goto bE
e9:
	dQ = 0
	iD = 885
	if b7 < dQ {
		cw = dQ
		cx = l
		cy = iD
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b7
	iE = m.G1
	if b7 == 1 {
		goto fa
	}
	iF = 21106
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE + iF
	qJ = m.G26
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, iE+41674, b+224)
	a = m.M
	cw = dQ
	cx = l
	cy = iD
	goto n
fa:
	iF = 104795
	goto fb
e6:
	ca = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ca == 0 {
		lF = 1
		goto aJ
	}
	iO = 0
	qN = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	qO = Fn8424(m, qN)
	a = m.M
	if !(iO <= qO) {
		aR = aB
		aS = d
		ap = ca
		aT = iO
		aU = 885
		aV = C
		aW = c
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iP {
		aC = ca
		aD = aB
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iQ
	if iQ != 0 {
		aC = ca
		aD = aB
		goto z
	}
	iR = C
	iS = ca
	iT = aB
	goto bH
eZ:
	qS = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	af = qS
	goto e0
e1:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[207])))
	bm = Fn8273(m, qU)
	a = m.M
	if bm == 0 {
		cw = 0
		cx = af
		cy = 886
		goto n
	}
	iY = 0
	iZ = Fn8472(m, af, bm)
	a = m.M
	if !(iY <= iZ) {
		mh = bm
		mi = af
		mj = 886
		mk = iY
		goto ay
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto bK
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bK:
	i2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i2 {
		goto bL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i3
	if i3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bL:
	if iZ == 0 {
		goto fc
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[208])))
	j = m.Env.PyObject_VectorcallMethod(m, qW, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn8256(m, l0)
	a = m.M
	if j != 0 {
		goto fe
	}
	e = d
	f = c
	g = 887
	goto a
fc:
	ra = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[199])))
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if jv == 0 {
		goto ff
	}
	rc = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l0, ju)
	a = m.M
	ah = rc
fg:
	if ah != 0 {
		goto fh
	}
	e = d
	f = c
	g = 888
	goto a
fe:
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qX = m.G32
	if i5 == qX {
		goto fi
	}
	qY = m.G37
	if i5 != qY {
		goto fj
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i6 != 2 {
		cb = i6
		goto bM
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < i8 {
		i9 = i7
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = i8 + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i9 = qZ
fk:
	dU = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ja <= 1073741823 {
		jh = ja
		dX = dU
		ji = c1
		goto bN
	}
	cc = dU
	cd = c1
bO:
	jj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jj {
		aE = cc
		aF = cd
		goto A
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jk
	if jk == 0 {
		jp = j
		jq = cc
		jr = cd
		goto bP
	}
	aE = cc
	aF = cd
A:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		L = aE
		N = aF
		goto c
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jt
	if jt == 0 {
		cn = aE
		co = aF
		goto p
	}
	L = aE
	N = aF
	goto c
bP:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	aE = jq
	aF = jr
	goto A
fj:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto fl
	}
	al = d
	am = j
	an = c
	ao = 887
	goto d
bN:
	*(*int32)(unsafe.Add(a, uint32(dX))) = jh + 1
	cc = dX
	cd = ji
	goto bO
fm:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jf {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jf + 1
fn:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741824 <= jg {
		cc = dW
		cd = c2
		goto bO
	}
	jh = jg
	dX = dW
	ji = c2
	goto bN
bM:
	if cb < 3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	q0 = m.G1
	q1 = m.G26
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_Format(m, q2, q0+104471, b+160)
	a = m.M
	al = d
	am = j
	an = c
	ao = 887
	goto d
fi:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jb == 2 {
		goto fm
	}
	cb = jb
	goto bM
fo:
	dV = 0
	jc = 887
	if cb < dV {
		cC = d
		cD = j
		cE = c
		cF = jc
		cG = dV
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	jd = m.G1
	if cb == 1 {
		goto fp
	}
	je = 21106
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jd + je
	q4 = m.G26
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, jd+41674, b+176)
	a = m.M
	cC = d
	cD = j
	cE = c
	cF = jc
	cG = dV
	goto m
fp:
	je = 104795
	goto fq
fl:
	jl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jl {
		goto bQ
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jm
	if jm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(q7)+112))
	ag = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag == 0 {
		ly = 0
		goto aL
	}
	ce = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ce == 0 {
		ly = 1
		goto aL
	}
	q8 = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	q9 = Fn8424(m, q8)
	a = m.M
	if !(0 <= q9) {
		l8 = ag
		l9 = 887
		ma = D
		mb = ce
		goto aB
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jn {
		aE = ce
		aF = ag
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	if jo != 0 {
		aE = ce
		aF = ag
		goto A
	}
	jp = D
	jq = ce
	jr = ag
	goto bP
ff:
	rd = m.Env.PyObject_GetAttr(m, l0, ju)
	a = m.M
	ah = rd
	goto fg
fh:
	jw = 888
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[209])))
	bn = Fn8273(m, rf)
	a = m.M
	if bn == 0 {
		al = d
		am = ah
		an = c
		ao = jw
		goto d
	}
	jx = 0
	jy = Fn8472(m, ah, bn)
	a = m.M
	if !(jx <= jy) {
		ew = bn
		ex = d
		ey = ah
		ez = jw
		eA = jx
		eB = c
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jz {
		goto bR
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jA
	if jA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	jB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jB {
		goto bS
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jC
	if jC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bS:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jy == 0 {
		goto fr
	}
	if 1073741823 < c3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fs:
	rg = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[210])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if jE == 0 {
		goto ft
	}
	ri = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l0, jD)
	a = m.M
	bo = ri
fu:
	if bo != 0 {
		goto fv
	}
	aM = d
	aN = l0
	aO = 889
	aP = 0
	aQ = c
	goto f
fr:
	if 1073741823 < c3 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[211])))
	p = m.Env.PyObject_VectorcallMethod(m, rA, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn8256(m, l0)
	a = m.M
	if p != 0 {
		goto fx
	}
	e = d
	f = c
	g = 892
	goto a
ft:
	rj = m.Env.PyObject_GetAttr(m, l0, jD)
	a = m.M
	bo = rj
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bo
	o = m.Env.PyObject_VectorcallMethod(m, rl, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn8256(m, l0)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jF {
		goto bT
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jG
	if jG != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bT:
	if o == 0 {
		e = d
		f = c
		g = 889
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rm = m.G32
	if jH == rm {
		goto fy
	}
	rn = m.G37
	if jH != rn {
		goto fz
	}
	jI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jI != 2 {
		cf = jI
		goto bU
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jK {
		jL = jJ
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = jK + 1
	ro = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jL = ro
fA:
	dZ = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if jM <= 1073741823 {
		jT = jM
		d2 = dZ
		jU = c4
		goto bV
	}
	cg = dZ
	ch = c4
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jV {
		aG = cg
		aH = ch
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jW
	if jW == 0 {
		j1 = o
		j2 = cg
		j3 = ch
		goto bX
	}
	aG = cg
	aH = ch
B:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		L = aG
		N = aH
		goto c
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 == 0 {
		cn = aG
		co = aH
		goto p
	}
	L = aG
	N = aH
	goto c
bX:
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	aG = j2
	aH = j3
	goto B
fB:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto bY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	rw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	ai = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ai != 0 {
		goto fC
	}
	lr = 0
	goto aN
bZ:
	ek = 0
	el = 889
	goto K
fz:
	E = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if E != 0 {
		goto fB
	}
	goto bZ
bV:
	*(*int32)(unsafe.Add(a, uint32(d2))) = jT + 1
	cg = d2
	ch = jU
	goto bW
fD:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jR {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jR + 1
fE:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741824 <= jS {
		cg = d1
		ch = c5
		goto bW
	}
	jT = jS
	d2 = d1
	jU = c5
	goto bV
bU:
	if cf < 3 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rp = m.G1
	rq = m.G26
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_Format(m, rr, rp+104471, b+112)
	a = m.M
	goto bZ
fy:
	jN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jN == 2 {
		goto fD
	}
	cf = jN
	goto bU
fF:
	d0 = 0
	jO = 889
	if cf < d0 {
		ek = d0
		el = jO
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	jP = m.G1
	if cf == 1 {
		goto fG
	}
	jQ = 21106
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jP + jQ
	rt = m.G26
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, jP+41674, b+128)
	a = m.M
	ek = d0
	el = jO
	goto K
fG:
	jQ = 104795
	goto fH
fC:
	ci = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ci == 0 {
		lr = 1
		goto aN
	}
	rx = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ry = Fn8424(m, rx)
	a = m.M
	if !(0 <= ry) {
		aR = 0
		aS = d
		ap = ci
		aT = ai
		aU = 889
		aV = E
		aW = c
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jZ {
		aG = ci
		aH = ai
		goto B
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = j0
	if j0 != 0 {
		aG = ci
		aH = ai
		goto B
	}
	j1 = E
	j2 = ci
	j3 = ai
	goto bX
fx:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rB = m.G32
	if j6 == rB {
		goto fI
	}
	rC = m.G37
	if j6 != rC {
		goto fJ
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if j7 != 2 {
		cj = j7
		goto b0
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		ka = j8
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = j9 + 1
	rD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ka = rD
fK:
	d4 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if kb <= 1073741823 {
		ki = kb
		d7 = d4
		kj = c6
		goto b1
	}
	ck = d4
	cl = c6
b2:
	kk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kk {
		aJ = ck
		aK = cl
		goto C
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kl
	if kl == 0 {
		kq = p
		kr = ck
		ks = cl
		goto b3
	}
	aJ = ck
	aK = cl
C:
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kt {
		L = aJ
		N = aK
		goto c
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ku
	if ku != 0 {
		L = aJ
		N = aK
		goto c
	}
	cn = aJ
	co = aK
	goto p
b3:
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	aJ = kr
	aK = ks
	goto C
fL:
	km = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < km {
		goto b4
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kn
	if kn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b4:
	rL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(rL)+112))
	aI = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aI != 0 {
		goto fM
	}
	ln = 0
	goto aP
b5:
	ei = 0
	ej = 892
	goto L
fJ:
	F = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if F != 0 {
		goto fL
	}
	goto b5
b1:
	*(*int32)(unsafe.Add(a, uint32(d7))) = ki + 1
	ck = d7
	cl = kj
	goto b2
fN:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kg + 1
fO:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= kh {
		ck = d6
		cl = c7
		goto b2
	}
	ki = kh
	d7 = d6
	kj = c7
	goto b1
b0:
	if cj < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	rE = m.G1
	rF = m.G26
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+104471, b+80)
	a = m.M
	goto b5
fI:
	kc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if kc == 2 {
		goto fN
	}
	cj = kc
	goto b0
fP:
	d5 = 0
	kd = 892
	if cj < d5 {
		ei = d5
		ej = kd
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ke = m.G1
	if cj == 1 {
		goto fQ
	}
	kf = 21106
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ke + kf
	rI = m.G26
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, ke+41674, b+96)
	a = m.M
	ei = d5
	ej = kd
	goto L
fQ:
	kf = 104795
	goto fR
fM:
	cm = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		ln = 1
		goto aP
	}
	rM = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rN = Fn8424(m, rM)
	a = m.M
	if !(0 <= rN) {
		lK = 892
		lL = F
		lM = cm
		lN = aI
		goto aH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ko {
		aJ = cm
		aK = aI
		goto C
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kp
	if kp != 0 {
		aJ = cm
		aK = aI
		goto C
	}
	kq = F
	kr = cm
	ks = aI
	goto b3
b6:
	da = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if da != 0 {
		goto fS
	}
	v = aL
	w = cv
	x = 896
	goto b
bg:
	aL = q
	cv = h
	goto b6
b7:
	v = q
	w = h
	x = lj
	goto b
bh:
	lj = 894
	goto b7
ed:
	kv = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kv < 0 {
		goto bh
	}
	kw = kv
	goto ee
ef:
	rV = m.Env.PyObject_GetAttr(m, l0, kx)
	a = m.M
	O = rV
	goto eg
eh:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ei
	}
	aX = O
	aY = q
	aZ = kz
	a0 = 894
	a1 = h
	goto i
ek:
	r3 = m.Env.PyObject_GetAttr(m, l0, kF)
	a = m.M
	bp = r3
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[188])))
	kI = 0
	r = m.Env.PyObject_VectorcallMethod(m, r5, b+352, int32(-2147483642), kI)
	a = m.M
	if l0 == kI {
		goto N
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kJ {
		goto N
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kK
	if kK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
N:
	kL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kL {
		goto b8
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kM
	if kM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b8:
	if r == 0 {
		lj = 895
		goto b7
	}
	kN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r6 = m.G32
	if kN == r6 {
		goto fT
	}
	r7 = m.G37
	if kN != r7 {
		goto fU
	}
	kO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kO != 2 {
		cp = kO
		goto b9
	}
	kP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kQ {
		kR = kP
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kQ + 1
	r8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kR = r8
fV:
	d9 = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if kS <= 1073741823 {
		kZ = kS
		k0 = c8
		ec = d9
		goto ca
	}
	cq = c8
	cr = d9
cb:
	k1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k1 {
		ct = cq
		cu = cr
		goto D
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k2
	if k2 == 0 {
		k8 = cq
		k9 = cr
		la = r
		goto cc
	}
	ct = cq
	cu = cr
D:
	lb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lb {
		goto cd
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lc
	if lc != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ld {
		goto ce
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = le
	if le != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	aL = ct
	cv = cu
	goto b6
O:
	bq = r
	br = q
	bs = ee
	bt = ef
	bu = h
	goto k
cf:
	lg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lg {
		goto cg
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lh
	if lh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cg:
	li = 895
	sj = Fn8426(m)
	a = m.M
	if sj == 0 {
		goto fW
	}
	W = q
	X = aj
	Y = h
	Z = li
	goto e
cc:
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
	ct = k8
	cu = k9
	goto D
fX:
	k3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k3 {
		goto ch
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k4
	if k4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	sg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(sg)+112))
	aj = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aj != 0 {
		goto fY
	}
	lf = 0
	goto cf
ci:
	ee = 0
	ef = 895
	goto O
fU:
	G = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if G != 0 {
		goto fX
	}
	goto ci
ca:
	*(*int32)(unsafe.Add(a, uint32(ec))) = kZ + 1
	cq = k0
	cr = ec
	goto cb
fZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kX = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kX {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = kX + 1
f0:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= kY {
		cq = c9
		cr = eb
		goto cb
	}
	kZ = kY
	k0 = c9
	ec = eb
	goto ca
b9:
	if cp < 3 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	r9 = m.G1
	sa = m.G26
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_Format(m, sb, r9+104471, b)
	a = m.M
	goto ci
fT:
	kT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kT == 2 {
		goto fZ
	}
	cp = kT
	goto b9
f1:
	ea = 0
	kU = 895
	if cp < ea {
		ee = ea
		ef = kU
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	kV = m.G1
	if cp == 1 {
		goto f2
	}
	kW = 21106
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kV + kW
	sd = m.G26
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_Format(m, se, kV+41674, b+16)
	a = m.M
	ee = ea
	ef = kU
	goto O
f2:
	kW = 104795
	goto f3
fY:
	cs = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if cs == 0 {
		lf = 1
		goto cf
	}
	k5 = 0
	sh = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	si = Fn8424(m, sh)
	a = m.M
	if !(k5 <= si) {
		aR = k5
		aS = q
		ap = aj
		aT = cs
		aU = 895
		aV = G
		aW = h
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k6 {
		ct = aj
		cu = cs
		goto D
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k7
	if k7 != 0 {
		ct = aj
		cu = cs
		goto D
	}
	k8 = aj
	k9 = cs
	la = G
	goto cc
fW:
	lU = lf
	lV = q
	lW = aj
	lX = base.B2i32(aj == 0)
	lY = h
	lZ = li
	goto aD
fS:
	lk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lk {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = lk + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = aL
	ll = *(*int32)(unsafe.Add(a, uint32(cv)))
	if ll < 1073741824 {
		m2 = ll
		m3 = aL
		df = cv
		eD = da
		goto V
	}
	lm = aL
	eg = cv
	eh = da
	goto aR
dv:
	lx = 104795
	goto dw
dt:
	lE = 104795
	goto du
dr:
	lJ = 104795
	goto ds
do:
	l6 = 21106
	goto dp
dm:
	mg = 104795
	goto dn
dh:
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[212])))
	sR = m.G5
	V = Fn8273(m, sQ)
	a = m.M
	if V != 0 {
		goto f5
	}
	v = sR
	w = c
	x = 878
	goto b
di:
	sI = m.Env.PyObject_GetAttr(m, l0, mo)
	a = m.M
	P = sI
	goto dj
dk:
	sK = m.G12
	if P == sK {
		goto cj
	}
	sL = m.G11
	if P == sL {
		goto cj
	}
	sM = m.G5
	if P != sM {
		goto f6
	}
cj:
	sN = m.G12
	mQ = base.B2i32(P == sN)
	goto W
f6:
	mq = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	sO = m.G5
	if 0 <= mq {
		mQ = mq
		goto W
	}
	W = sO
	X = P
	Y = c
	Z = 873
	goto e
f5:
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[213])))
	sU = m.G5
	ak = Fn8273(m, sT)
	a = m.M
	if ak == 0 {
		mO = sU
		goto Y
	}
	sV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sW = m.G22
	if sV == sW {
		goto f7
	}
	er = 0
	cz = ak
	mv = b + 356
	mw = -2147483648
f8:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = er
	cA = Fn8274(m, cz, mv, mw, mx)
	a = m.M
	Fn8256(m, er)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < my {
		goto ck
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mz
	if mz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ck:
	sX = m.G5
	if cA == 0 {
		mO = sX
		goto Y
	}
	sY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sZ = m.G22
	if sY == sZ {
		goto f9
	}
	cB = V
	eu = 0
	mE = b + 356
	mF = -2147483646
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cA
	ev = Fn8274(m, cB, mE, mF, 0)
	a = m.M
	Fn8256(m, eu)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mG {
		goto cl
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mH
	if mH != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cl:
	mI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mI {
		goto cm
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mJ
	if mJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cm:
	s0 = m.G5
	if ev != 0 {
		goto gb
	}
	v = s0
	w = c
	x = 878
	goto b
f7:
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mr {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mr + 1
gc:
	ms = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ms {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = ms + 1
gd:
	mt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mt {
		goto cn
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mu
	if mu != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cn:
	er = eq
	cz = ep
	mv = b + 352
	mw = 1
	goto f8
f9:
	es = *(*int32)(unsafe.Add(a, uint32(V)+8))
	et = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mA {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mA + 1
ge:
	mB = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mB {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mB + 1
gf:
	mC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mC {
		goto co
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mD
	if mD != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
co:
	cB = es
	eu = et
	mE = b + 352
	mF = 3
	goto ga
gb:
	s1 = m.G5
	de = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if de == 0 {
		al = s1
		am = ev
		an = c
		ao = 878
		goto d
	}
	s2 = m.G5
	mK = *(*int32)(unsafe.Add(a, uint32(s2)))
	if 1073741823 < mK {
		goto gg
	}
	s3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3))) = mK + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(de)+20)) = ev
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = mL
	bI = mL
	bJ = c
	bK = de
	goto q
cu:
	tc = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[214])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	td = m.G5
	if 1073741823 < m1 {
		bI = td
		bJ = c
		bK = eC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = m1 + 1
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[214])))
	tg = m.G5
	bI = tg
	bJ = c
	bK = tf
	goto q
cw:
	s7 = m.Env.PyObject_GetAttr(m, l0, mU)
	a = m.M
	bv = s7
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	s9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = s9
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bv
	mX = m.Env.PyObject_VectorcallMethod(m, tb, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn8256(m, l0)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mY {
		goto cp
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mZ
	if mZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cp:
	m0 = m.G5
	if mX != 0 {
		bI = m0
		bJ = c
		bK = mX
		goto q
	}
	v = m0
	w = c
	x = 874
	goto b
}
func Fn9420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var eW, rb, b, g2, rc, eX, rd, cc, g3, g4, re, rf, rg, g5, U, g6 int32
	var rh, eY, ri, cd, g7, g8, rj, rk, rl, g9, aa, ha, rm, eZ, rn, ce int32
	var hb, hc, ro, rp, rq, hd, e0, a8, he, hf, hg, hh, rr, rs, rt, ru int32
	var aG, e1, hi, hj, hk, F, hl, hm, hn, ho, rv, hp, rw, hq, rx, ry int32
	var c4, e2, rz, rA, c5, e3, hr, hs, ht, hu, cf, hv, hw, hx, c, c6 int32
	var hy, hz, hA, hB, e4, hC, hD, hE, hF, hG, d, hH, hI, bP, e, hJ int32
	var hK, z, hL, rB, e5, rC, cg, hM, hN, rD, rE, rF, hO, e6, v, rG int32
	var hP, rH, hQ, rI, rJ, aH, hR, hS, rK, rL, rM, ab, hT, aw, rN, rO int32
	var rP, rQ, hU, rR, hV, rS, rT, bQ, hW, rU, hX, hY, rV, e7, rW, rX int32
	var rY, rZ, f, hZ, r0, h0, r1, h1, r2, r3, H, c7, e8, r4, r5, h2 int32
	var r6, r7, r8, r9, h3, sa, sb, h4, sc, h5, h6, h7, h8, a9, h9, sd int32
	var ia, se, sf, e9, fa, ib, ic, sg, c8, c9, ch, fb, fc, sh, L, id int32
	var ie, ig, ih, fd, ii, ba, x, y, i, l, j, g, Y, si, ac, ij int32
	var ik, il, w, im, in, io, sj, fe, sk, ci, ip, iq, sl, sm, sn, ir int32
	var ff, cj, da, is, it, iu, iv, so, iw, sp, ix, sq, sr, V, iy, ss int32
	var st, fg, iz, fh, su, db, fi, iA, iB, iC, N, iD, iE, sv, fj, sw int32
	var ck, iF, iG, sx, sy, sz, iH, W, iI, sA, fk, sB, cl, iJ, iK, sC int32
	var sD, sE, iL, ad, sF, iM, sG, iN, sH, sI, bR, dc, sJ, sK, fl, fm int32
	var iO, iP, iQ, iR, iS, iT, bS, cm, cn, iU, iV, iW, iX, iY, iZ, i0 int32
	var sL, sM, sN, dd, fn, i1, i2, i3, i4, i5, co, i6, i7, sO, de, i8 int32
	var i9, ja, jb, jc, jd, cp, ax, sP, sQ, sR, sS, je, jf, jg, jh, ji int32
	var jj, jk, sT, fo, sU, cq, jl, jm, jn, sV, sW, sX, jo, ae, sY, jp int32
	var sZ, jq, s0, s1, df, jr, js, s2, s3, fp, fq, jt, ju, jv, jw, cr int32
	var bT, jx, jy, s4, jz, jA, fr, jB, jC, jD, jE, cs, Z, jF, jG, fs int32
	var jH, s5, s6, jI, jJ, jK, jL, dg, s7, jM, J, dh, ft, O, ay, bb int32
	var s8, s9, jN, ta, fu, jO, fv, jP, jQ, fw, di, fx, jR, tb, tc, td int32
	var jS, jT, jU, jV, jW, te, jX, jY, fy, jZ, j0, P, dj, j1, j2, j3 int32
	var j4, j5, j6, j7, tf, tg, th, ti, dk, fz, fA, j8, tj, fB, tk, ct int32
	var j9, ka, tl, tm, tn, kb, af, kc, kd, ke, kf, to, tp, tq, tr, bc int32
	var ts, tt, fC, fD, kg, kh, ki, kj, kk, cu, bU, kl, tu, bV, km, kn int32
	var ko, kp, kq, kr, ks, dl, dm, tv, kt, ku, kv, kw, kx, ky, X, tw int32
	var tx, ty, tz, kz, kA, kB, tA, dn, tB, kC, tC, tD, fE, tE, kD, tF int32
	var tG, fF, fG, kE, kF, tH, tI, tJ, fH, kG, kH, fI, tK, tL, tM, kI int32
	var tN, tO, tP, kJ, kK, tQ, kL, tR, kM, tS, tT, Q, kN, kO, R, tU int32
	var tV, tW, tX, kP, tY, kQ, tZ, t0, do, kR, kS, az, kT, kU, kV, kW int32
	var t1, t2, t3, t4, aA, kX, kY, kZ, k0, t5, fJ, t6, cv, k1, k2, t7 int32
	var t8, t9, k3, aB, ua, ub, fK, fL, k4, k5, k6, k7, cw, bW, k8, k9 int32
	var uc, ud, la, lb, lc, ld, fM, aI, le, lf, lg, ue, uf, lh, ug, uh int32
	var ui, bd, li, uj, lj, lk, ll, lm, ln, lo, lp, n, o, p, q, r int32
	var s, t, h, lq, uk, ul, lr, ls, lt, dp, um, lu, fN, k, dq, un int32
	var uo, up, lv, dr, be, A, aC, B, C, uq, ur, lw, us, fO, lx, fP int32
	var ly, lz, fQ, ds, fR, lA, ut, uu, uv, lB, lC, lD, uw, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, fS, lP, cx, ux, fT, lQ, lR, cy int32
	var lS, lT, lU, lV, G, lW, lX, lY, lZ, uy, fU, uz, cz, l7, l8, uA int32
	var uB, uC, l9, aD, uD, uE, fV, fW, ma, mb, mc, md, bX, bf, me, mf int32
	var uF, cA, mg, uG, mh, mi, fX, mj, mk, ml, mm, D, mn, mo, mp, mq int32
	var uH, uI, mr, ms, dt, mt, uJ, fY, fZ, mu, uK, mv, f0, mw, mx, cB int32
	var uL, uM, uN, uO, f1, my, mz, mA, uP, uQ, uR, du, mB, f2, mC, f3 int32
	var mD, mE, mF, f4, f5, f6, mG, mH, dv, S, mI, mJ, mK, uS, uT, dw int32
	var bg, mL, uU, uV, cC, mM, uW, uX, mN, mO, T, aE, mP, mQ, bY, mR int32
	var mS, mT, mU, mV, uY, cD, mW, mX, mY, mZ, m0, f7, uZ, u0, m1, m2 int32
	var u1, u2, m3, u3, u4, u5, bh, m4, dx, dy, m5, m6, m7, m8, u, m9 int32
	var u6, bZ, f8, u7, u8, bi, na, nb, nc, nd, f9, aJ, ne, u9, va, vb int32
	var ga, vc, vd, ve, aF, vf, vg, vh, vi, vj, gb, nf, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, vk, vl, np, nq, nr, vm, cE, ns, nt, nu, dz int32
	var nv, vn, vo, vp, cF, nw, nx, gc, gd, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, dA, nN, dB, dC, ge, gf, nO, nP int32
	var nQ, vq, vr, vs, vt, vu, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, nR int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var nS, nT, aK, gg, aL, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, aM, n7, n8, n9, b0, b1, b2, b3, gh, oa, ob, oc, od, oe int32
	var of, gi, b4, b5, b6, b7, b8, cG, cH, cI, og, cJ, cK, cL, cM, oh int32
	var oi, oj, ok, ol, cN, gj, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, b9, d7, d8, om, on, a6, gk, ca int32
	var vv, vw, d9, gl, oo, op, oq, or, bt, os, cO, ot, vx, a7, ou, ov int32
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL int32
	var oM, oN, I, K, E, gm, oO, oP, oQ, oR, gn, gp, gq, gr, gs, cP int32
	var cQ, cR, cS, cT, cU, ea, eb, ec, ed, ee, ef, eg, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py int32
	var pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int32
	var pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int32
	var ql, qm, qn, cb, bu, bv, bw, eh, ei, ej, bx, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, by, ez, qo, qp, qq, qr int32
	var qs, qt, eA, qu, qv, qw, qx, qy, qz, qA, qB, qC, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, qD, qE, eU, eV, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra int32
	_, _, _, _ = r8, uO, uR, vu
	eW = 0
	rb = m.G0
	b = rb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eW
	g2 = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[215])))
	eX = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[216])))
	rd = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, rc, eX, rd)
	a = m.M
	if cc == eW {
		goto cq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g3 {
		U = cc
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g3 + 1
	U = cc
aw:
	g6 = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[215])))
	eY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[217])))
	ri = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, rh, eY, ri)
	a = m.M
	if cd == 0 {
		goto cr
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g7 {
		aa = cd
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = g7 + 1
	aa = cd
ax:
	ha = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[215])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[218])))
	rn = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, rm, eZ, rn)
	a = m.M
	if ce == 0 {
		goto cs
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hb {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	a8 = ce
cu:
	he = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if hg == 0 {
		goto ay
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh == 0 {
		goto ay
	}
	rr = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aa, a8)
	a = m.M
	aG = rr
az:
	e1 = 697
	if aG != 0 {
		goto cv
	}
	hi = e1
cw:
	hj = 0
	hk = hi
cx:
	F = 0
	pH = U
	pI = aa
	pJ = F
	pK = hj
	pL = hk
	pM = F
	pN = F
	pO = F
	pP = F
	pQ = F
	pR = F
	pS = F
	pT = F
	pU = F
	pV = F
	pW = F
	pX = F
	pY = F
	pZ = F
	p0 = F
cy:
	p1 = b
	p2 = pH
	p3 = 0
	p4 = pI
	p5 = pJ
	p6 = pK
	p7 = pL
	p8 = pM
	p9 = pN
	qa = pO
	qb = pP
	qc = pQ
	qd = pR
	qe = pS
	qf = pT
	qg = pU
	qh = pV
	qi = pW
	qj = pX
	qk = pY
	ql = pZ
	qm = p0
cz:
	qn = 0
	cb = p1
	bu = p2
	bv = p3
	bw = p4
	eh = p5
	ei = p6
	ej = p7
	bx = qn
	ek = p8
	el = p9
	em = qa
	en = qb
	eo = qc
	ep = qd
	eq = qe
	er = qf
	es = qg
	et = qh
	eu = qi
	ev = qj
	ew = qk
	ex = ql
	ey = qm
	by = qn
u:
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+108))
	if ez == 0 {
		goto v
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qo {
		goto v
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qp
	if qp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
v:
	if bu == 0 {
		goto w
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qq {
		goto w
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qr
	if qr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qs {
		goto x
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qt
	if qt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+104))
	if eA == 0 {
		goto y
	}
	qu = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qu {
		goto y
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qv
	if qv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
y:
	if bv == 0 {
		goto z
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qw {
		goto z
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qx
	if qx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	qy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qy {
		goto A
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qz
	if qz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bx == 0 {
		goto B
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qA {
		goto B
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qB
	if qB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	qC = m.G1
	Fn9234(m, qC+62704, ej, qC+2736)
	a = m.M
	gJ = cb
	gK = 0
	gL = eh
	gM = ei
	gN = ek
	gO = el
	gP = em
	gQ = en
	gR = eo
	gS = ep
	gT = eq
	gU = er
	gV = es
	gW = et
	gX = eu
	gY = ev
	gZ = ew
	g0 = ex
	g1 = ey
cA:
	if gM == 0 {
		eU = gJ
		eV = gK
		bz = gL
		bA = gN
		bB = gO
		bC = gP
		bD = gQ
		bE = gR
		bF = gS
		bG = gT
		bH = gU
		bI = gV
		bJ = gW
		bK = gX
		bL = gY
		bM = gZ
		bN = g0
		bO = g1
		goto C
	}
	eB = gJ
	eC = gK
	eD = gL
	eE = gM
	eF = gN
	eG = gO
	eH = gP
	eI = gQ
	eJ = gR
	eK = gS
	eL = gT
	eM = gU
	eN = gV
	eO = gW
	eP = gX
	eQ = gY
	eR = gZ
	eS = g0
	eT = g1
cB:
	qD = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < qD {
		eU = eB
		eV = eC
		bz = eD
		bA = eF
		bB = eG
		bC = eH
		bD = eI
		bE = eJ
		bF = eK
		bG = eL
		bH = eM
		bI = eN
		bJ = eO
		bK = eP
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		goto C
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = qE
	if qE != 0 {
		eU = eB
		eV = eC
		bz = eD
		bA = eF
		bB = eG
		bC = eH
		bD = eI
		bE = eJ
		bF = eK
		bG = eL
		bH = eM
		bI = eN
		bJ = eO
		bK = eP
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		goto C
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	eU = eB
	eV = eC
	bz = eD
	bA = eF
	bB = eG
	bC = eH
	bD = eI
	bE = eJ
	bF = eK
	bG = eL
	bH = eM
	bI = eN
	bJ = eO
	bK = eP
	bL = eQ
	bM = eR
	bN = eS
	bO = eT
C:
	if bA == 0 {
		goto D
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qF {
		goto D
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qG
	if qG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if bB == 0 {
		goto E
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qH {
		goto E
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qI
	if qI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qJ {
		goto F
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qK
	if qK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bD == 0 {
		goto G
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qL {
		goto G
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qM
	if qM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
G:
	if bE == 0 {
		goto H
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qN {
		goto H
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qO
	if qO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
H:
	if bF == 0 {
		goto I
	}
	qP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qP {
		goto I
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qQ
	if qQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	if bG == 0 {
		goto J
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qR {
		goto J
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qS
	if qS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	if bH == 0 {
		goto K
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qT {
		goto K
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qU
	if qU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	if bI == 0 {
		goto L
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qV {
		goto L
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qW
	if qW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
L:
	if bJ == 0 {
		goto M
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qX {
		goto M
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qY
	if qY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
M:
	if bK == 0 {
		goto N
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qZ {
		goto N
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = q0
	if q0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
N:
	if bL == 0 {
		goto O
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < q1 {
		goto O
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = q2
	if q2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	if bM == 0 {
		goto P
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < q3 {
		goto P
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = q4
	if q4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
P:
	if bz == 0 {
		goto Q
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < q5 {
		goto Q
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = q6
	if q6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Q:
	if bN == 0 {
		goto R
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q7 {
		goto R
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q8
	if q8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
R:
	if bO == 0 {
		goto S
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < q9 {
		goto S
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ra
	if ra != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
S:
	m.G0 = eU + 112
	return eV
aA:
	pH = po
	pI = 0
	pJ = pp
	pK = pq
	pL = pr
	pM = ps
	pN = pt
	pO = pu
	pP = pv
	pQ = pw
	pR = px
	pS = py
	pT = pz
	pU = pA
	pV = pB
	pW = pC
	pX = pD
	pY = pE
	pZ = pF
	p0 = pG
	goto cy
aB:
	po = 0
	pp = o6
	pq = o7
	pr = o8
	ps = o9
	pt = pa
	pu = pb
	pv = pc
	pw = pd
	px = pe
	py = pf
	pz = pg
	pA = ph
	pB = pi
	pC = pj
	pD = pk
	pE = pl
	pF = pm
	pG = pn
	goto aA
T:
	gI = 0
	o6 = gI
	o7 = gt
	o8 = gu
	o9 = gv
	pa = gw
	pb = gx
	pc = gy
	pd = gz
	pe = gA
	pf = gB
	pg = gC
	ph = gD
	pi = gE
	pj = gF
	pk = gG
	pl = gH
	pm = gI
	pn = gI
	goto aB
aC:
	o5 = 0
	gt = oS
	gu = oT
	gv = oU
	gw = oV
	gx = oW
	gy = oX
	gz = oY
	gA = oZ
	gB = o0
	gC = o1
	gD = o2
	gE = o3
	gF = o4
	gG = o5
	gH = o5
	goto T
e:
	c3 = 0
	oS = cV
	oT = cW
	oU = cX
	oV = cY
	oW = cZ
	oX = c0
	oY = c1
	oZ = c2
	o0 = c3
	o1 = c3
	o2 = c3
	o3 = c3
	o4 = c3
	goto aC
j:
	cV = ea
	cW = eb
	cX = ec
	cY = ed
	cZ = ee
	c0 = ef
	c1 = eg
	c2 = 0
	goto e
f:
	ea = cP
	eb = cQ
	ec = cR
	ed = cS
	ee = cT
	ef = cU
	eg = 0
	goto j
U:
	cP = gn
	cQ = gp
	cR = gq
	cS = gr
	cT = gs
	cU = 0
	goto f
aD:
	gn = oO
	gp = oP
	gq = oQ
	gr = oR
	gs = 0
	goto U
aE:
	gm = 0
	oO = gm
	oP = 697
	oQ = gm
	oR = gm
	goto aD
cq:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto cC
	}
	re = m.G17
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_GivenExceptionMatches(m, g4, rf)
	a = m.M
	if rg == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	g5 = Fn9237(m, eX)
	a = m.M
	if g5 == 0 {
		goto aE
	}
	U = g5
	goto aw
aF:
	E = 0
	po = U
	pp = E
	pq = E
	pr = 697
	ps = E
	pt = E
	pu = E
	pv = E
	pw = E
	px = E
	py = E
	pz = E
	pA = E
	pB = E
	pC = E
	pD = E
	pE = E
	pF = E
	pG = E
	goto aA
cr:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cD
	}
	rj = m.G17
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_GivenExceptionMatches(m, g8, rk)
	a = m.M
	if rl == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	g9 = Fn9237(m, eY)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	aa = g9
	goto ax
cv:
	hl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	hn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hn {
		goto aH
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ho
	if ho != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	rv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[219])))
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if hq == 0 {
		goto cE
	}
	rx = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, l0, hp)
	a = m.M
	c4 = rx
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	if c4 != 0 {
		goto cG
	}
	e2 = 0
	oI = U
	oJ = aG
	oK = e2
	oL = e1
	oM = e2
	oN = e2
cH:
	I = 0
	p1 = b
	p2 = oI
	p3 = oJ
	p4 = I
	p5 = I
	p6 = oK
	p7 = oL
	p8 = oM
	p9 = oN
	qa = I
	qb = I
	qc = I
	qd = I
	qe = I
	qf = I
	qg = I
	qh = I
	qi = I
	qj = I
	qk = I
	ql = I
	qm = I
	goto cz
cs:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aI
	}
	ro = m.G17
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_GivenExceptionMatches(m, hc, rp)
	a = m.M
	if rq != 0 {
		goto cI
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hd
	hj = hd
	hk = 697
	goto cx
aI:
	e0 = Fn9237(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	if e0 != 0 {
		a8 = e0
		goto cu
	}
	hi = 697
	goto cw
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ay:
	if hf == 0 {
		goto cJ
	}
	rs = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	if rs != 0 {
		rt = Fn9238(m, aa, a8)
		a = m.M
		aG = rt
		goto az
	}
cJ:
	ru = Fn9239(m, aa, a8)
	a = m.M
	aG = ru
	goto az
cE:
	ry = m.Env.PyObject_GetAttr(m, l0, hp)
	a = m.M
	c4 = ry
	goto cF
cK:
	K = 0
	eB = b
	eC = ov
	eD = K
	eE = c
	eF = d
	eG = e
	eH = K
	eI = K
	eJ = K
	eK = K
	eL = K
	eM = K
	eN = K
	eO = K
	eP = K
	eQ = K
	eR = K
	eS = K
	eT = K
	goto cB
cG:
	rz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	rA = m.G22
	if rz == rA {
		goto cL
	}
	cf = U
	hv = b + 68
	hw = 0
	hx = -2147483646
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hw
	c = Fn9244(m, cf, hv, hx)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == 0 {
		goto V
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hy {
		goto V
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hz
	if hz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
aK:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hF {
		goto aL
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hG
	if hG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	if c != 0 {
		goto cN
	}
	hH = 0
	hI = e1
cO:
	oO = hH
	oP = hI
	oQ = 0
	oR = hE
	goto aD
cL:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hr + 1
cP:
	hs = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < hs {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = hs + 1
cQ:
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ht {
		goto aM
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hu
	if hu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	cf = e3
	hv = b + 64
	hw = c5
	hx = 3
	goto cM
cR:
	bP = 0
	e = m.Env.PySet_New(m, bP)
	a = m.M
	if e != 0 {
		goto cS
	}
	hJ = 0
	cP = c
	cQ = 699
	cR = d
	cS = hJ
	cT = hJ
	cU = bP
	goto f
cN:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto cR
	}
	hH = c
	hI = 698
	goto cO
cS:
	hK = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	z = 0
	switch hK + 1 {
	case 0:
		cb = b
		bu = z
		bv = z
		bw = z
		eh = z
		ei = c
		ej = 700
		bx = z
		ek = d
		el = e
		em = z
		en = bP
		eo = z
		ep = z
		eq = z
		er = z
		es = z
		et = z
		eu = z
		ev = z
		ew = z
		ex = z
		ey = z
		by = z
		goto u
	default:
	case 2:
		goto cT
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto cU
	}
	cP = c
	cQ = 711
	cR = d
	cS = e
	cT = 0
	cU = bP
	goto f
aN:
	gk = 0
	ca = Fn9369(m, c, gk, gk)
	a = m.M
	if ca != 0 {
		goto cV
	}
	gn = c
	gp = 702
	gq = d
	gr = e
	gs = gk
	goto U
cT:
	hL = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[215])))
	e5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[220])))
	rC = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, rB, e5, rC)
	a = m.M
	if cg == 0 {
		goto cW
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hM + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	a6 = cg
	goto aN
cW:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto aO
	}
	rD = m.G17
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = m.Env.PyErr_GivenExceptionMatches(m, hN, rE)
	a = m.M
	if rF != 0 {
		goto cY
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hO
	gn = c
	gp = 701
	gq = d
	gr = e
	gs = hO
	goto U
aO:
	e6 = Fn9237(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e6
	if e6 != 0 {
		a6 = e6
		goto aN
	}
	cP = c
	cQ = 701
	cR = d
	cS = e
	cT = 0
	cU = bP
	goto f
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cU:
	rG = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[221])))
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if hQ == 0 {
		goto cZ
	}
	rI = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	aH = rI
c0:
	if aH != 0 {
		goto c1
	}
	cP = c
	cQ = 713
	cR = d
	cS = e
	cT = v
	cU = bP
	goto f
cZ:
	rJ = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	aH = rJ
	goto c0
c1:
	hR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	rK = m.G5
	rL = m.G12
	rM = m.G11
	if aH == rK {
		goto c2
	}
	ab = rL
c3:
	hT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hT + 1
c4:
	aw = 0
	rN = m.G5
	if aH == rN {
		n = aw
		o = aw
		p = aw
		q = aw
		r = aw
		s = aw
		t = aw
		goto k
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[222])))
	if rP == 0 {
		goto aQ
	}
	rQ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[223])))
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if hV == 0 {
		goto c5
	}
	rS = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, l0, hU)
	a = m.M
	bQ = rS
c6:
	hW = 715
	rU = m.G12
	if bQ != 0 {
		goto c7
	}
	ea = c
	eb = hW
	ec = d
	ed = e
	ee = v
	ef = rU
	eg = 0
	goto j
c2:
	ab = rM
	goto c3
c8:
	cb = b
	bu = aO
	bv = aP
	bw = 0
	eh = aQ
	ei = c
	ej = aR
	bx = aS
	ek = d
	el = e
	em = v
	en = ab
	eo = aT
	ep = aU
	eq = a3
	er = aV
	es = aZ
	et = aW
	eu = aX
	ev = aY
	ew = a2
	ex = a5
	ey = a4
	by = a1
	goto u
l:
	om = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < om {
		goto aR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = on
	if on != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aR:
	cb = b
	bu = dS
	bv = dT
	bw = 0
	eh = dU
	ei = c
	ej = dV
	bx = dW
	ek = d
	el = e
	em = v
	en = ab
	eo = dX
	ep = dY
	eq = dZ
	er = d0
	es = d1
	et = d2
	eu = d3
	ev = d4
	ew = d8
	ex = d5
	ey = d6
	by = d7
	goto u
b:
	if a0 == 0 {
		goto c8
	}
	dS = aO
	dT = aP
	dU = aQ
	dV = aR
	dW = aS
	dX = aT
	dY = aU
	dZ = a3
	d0 = aV
	d1 = aZ
	d2 = aW
	d3 = aX
	d4 = aY
	d5 = a5
	d6 = a4
	b9 = a0
	d7 = a1
	d8 = a2
	goto l
W:
	aN = 0
	aO = aN
	aP = aN
	aQ = aN
	aR = gj
	aS = da
	aT = f
	aU = ac
	aV = i
	aW = j
	aX = g
	aY = aN
	aZ = l
	a0 = L
	a1 = aN
	a2 = aN
	a3 = w
	a4 = aN
	a5 = aN
	goto b
aS:
	cN = 0
	aO = oh
	aP = oi
	aQ = cN
	aR = oj
	aS = ok
	aT = f
	aU = N
	aV = i
	aW = j
	aX = g
	aY = cN
	aZ = l
	a0 = L
	a1 = ol
	a2 = cN
	a3 = w
	a4 = cN
	a5 = cN
	goto b
g:
	oh = 0
	oi = cJ
	oj = cK
	ok = cL
	ol = cM
	goto aS
h:
	og = 0
	cJ = og
	cK = cH
	cL = cI
	cM = og
	goto g
aT:
	cH = 723
	cI = da
	goto h
aU:
	cJ = W
	cK = 723
	cL = da
	cM = 0
	goto g
aV:
	cH = 724
	cI = cp
	goto h
d:
	cG = 0
	aO = b4
	aP = b5
	aQ = cG
	aR = b6
	aS = b7
	aT = f
	aU = N
	aV = Z
	aW = j
	aX = g
	aY = cG
	aZ = l
	a0 = L
	a1 = b8
	a2 = cG
	a3 = w
	a4 = cG
	a5 = cG
	goto b
aW:
	gi = 0
	b4 = gi
	b5 = gi
	b6 = oe
	b7 = of
	b8 = gi
	goto d
aX:
	oe = 725
	of = od
	goto aW
c9:
	oc = 0
	b4 = dg
	b5 = oc
	b6 = jL
	b7 = cs
	b8 = oc
	goto d
m:
	gh = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oa {
		b4 = J
		b5 = b0
		b6 = b2
		b7 = b3
		b8 = gh
		goto d
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ob
	if ob != 0 {
		b4 = J
		b5 = b0
		b6 = b2
		b7 = b3
		b8 = gh
		goto d
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	b4 = J
	b5 = b0
	b6 = b2
	b7 = b3
	b8 = gh
	goto d
X:
	b0 = fA
	b1 = P
	b2 = fz
	b3 = 0
	goto m
aY:
	b0 = n7
	b1 = P
	b2 = n8
	b3 = n9
	goto m
aZ:
	aM = 0
	aO = aM
	aP = aM
	aQ = aM
	aR = n5
	aS = R
	aT = f
	aU = N
	aV = i
	aW = j
	aX = g
	aY = aM
	aZ = n6
	a0 = L
	a1 = aM
	a2 = aM
	a3 = w
	a4 = aM
	a5 = aM
	goto b
a0:
	aO = nU
	aP = nV
	aQ = nW
	aR = nX
	aS = nY
	aT = f
	aU = N
	aV = i
	aW = aA
	aX = nZ
	aY = n0
	aZ = az
	a0 = L
	a1 = n1
	a2 = n2
	a3 = w
	a4 = n3
	a5 = n4
	goto b
Y:
	aL = 0
	nU = aL
	nV = aL
	nW = aL
	nX = 737
	nY = gg
	nZ = g
	n0 = aL
	n1 = aL
	n2 = aL
	n3 = aL
	n4 = aL
	goto a0
a1:
	aK = 0
	nU = aK
	nV = aK
	nW = aK
	nX = 738
	nY = nT
	nZ = aI
	n0 = aK
	n1 = aK
	n2 = aK
	n3 = aK
	n4 = aK
	goto a0
a:
	nS = 0
	dS = ag
	dT = ah
	dU = ai
	dV = aj
	dW = nS
	dX = ak
	dY = al
	dZ = am
	d0 = an
	d1 = ao
	d2 = ap
	d3 = aq
	d4 = ar
	d5 = as
	d6 = at
	b9 = au
	d7 = nS
	d8 = av
	goto l
n:
	nR = 0
	ag = nR
	ah = nR
	ai = dE
	aj = dF
	ak = dG
	al = dH
	am = dI
	an = dJ
	ao = dK
	ap = dL
	aq = dM
	ar = dN
	as = dO
	at = dP
	au = dQ
	av = dR
	goto a
c:
	dD = 0
	dE = dD
	dF = bj
	dG = bk
	dH = bl
	dI = bm
	dJ = bn
	dK = bo
	dL = bp
	dM = bq
	dN = br
	dO = dD
	dP = dD
	dQ = bs
	dR = dD
	goto n
k:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto da
	}
	gt = c
	gu = 745
	gv = d
	gw = e
	gx = v
	gy = ab
	gz = n
	gA = o
	gB = p
	gC = q
	gD = r
	gE = s
	gF = t
	gG = 0
	gH = aw
	goto T
aQ:
	rZ = m.G12
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto db
	}
	ea = c
	eb = 717
	ec = d
	ed = e
	ee = v
	ef = rZ
	eg = 0
	goto j
c5:
	rT = m.Env.PyObject_GetAttr(m, l0, hU)
	a = m.M
	bQ = rT
	goto c6
c7:
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hX {
		goto a2
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY
	if hY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a2:
	rV = m.G5
	if bQ != rV {
		goto aQ
	}
	e7 = 0
	rW = m.G52
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn9271(m, rX, e7, e7)
	a = m.M
	rY = m.G12
	ea = c
	eb = hW
	ec = d
	ed = e
	ee = v
	ef = rY
	eg = e7
	goto j
db:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hZ
	r0 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[223])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if h1 == hZ {
		goto dc
	}
	r2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, l0, h0)
	a = m.M
	H = r2
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	c7 = 719
	e8 = 0
	r4 = m.G12
	if H != 0 {
		goto de
	}
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = r4
	c1 = f
	c2 = e8
	goto e
dc:
	r3 = m.Env.PyObject_GetAttr(m, l0, h0)
	a = m.M
	H = r3
	goto dd
de:
	r5 = m.G5
	if H == r5 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = h2 + 14935
		r6 = m.G4
		r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
		r8 = m.Env.PyErr_Format(m, r7, h2+104551, b+48)
		a = m.M
		r9 = m.G12
		cV = c
		cW = c7
		cX = d
		cY = e
		cZ = v
		c0 = r9
		c1 = f
		c2 = e8
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sa = m.G10
	sb = m.G1
	if h3 == sa {
		goto df
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[224])))
	sc = m.G38
	if h3 != sc {
		goto dg
	}
df:
	h5 = m.Env.PyDict_Size(m, H)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if h6 <= 1073741823 {
		goto dh
	}
	ch = H
	fb = h5
	fc = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	sh = m.G12
	if ch != 0 {
		L = ch
		id = fb
		ie = fc
		goto a4
	}
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = sh
	c1 = f
	c2 = e8
	goto e
a4:
	ig = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ig {
		goto a5
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ih
	if ih != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	fd = b + 68
	ii = b + 64 | 4
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	x = ba
	y = ba
	i = ba
	l = ba
	j = ba
	g = ba
i:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	si = Fn9392(m, L, id, b+100, b+108, b+104, ie)
	a = m.M
	switch si + 1 {
	case 0:
		dS = Y
		dT = Y
		dU = Y
		dV = 719
		dW = Y
		dX = f
		dY = x
		dZ = y
		d0 = i
		d1 = l
		d2 = j
		d3 = g
		d4 = Y
		d5 = Y
		d6 = Y
		b9 = L
		d7 = Y
		d8 = Y
		goto l
	case 1:
		goto di
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto Z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ij {
		goto Z
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ik
	if ik != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = il
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == il {
		goto aa
	}
	im = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < im {
		goto aa
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = in
	if in != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	io = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[215])))
	fe = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[225])))
	sk = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fe, sk)
	a = m.M
	if ci == 0 {
		goto dj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ip {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = ci
dl:
	da = 0
	is = m.Env.PyObject_IsInstance(m, ac, cj)
	a = m.M
	if is != -1 {
		goto dm
	}
	gj = 720
	goto W
a6:
	L = a9
	id = 0
	ie = h8
	goto a4
dg:
	if h4 == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	h8 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), h8)
	a = m.M
	if a9 != 0 {
		goto do
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h9
	sd = m.G12
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = sd
	c1 = f
	c2 = h9
	goto e
dh:
	h7 = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = h6 + h7
	ch = H
	fb = h5
	fc = h7
	goto a3
o:
	ch = c8
	fb = c9
	fc = 0
	goto a3
dn:
	sg = m.Env.PyObject_GetIter(m, H)
	a = m.M
	c8 = sg
	c9 = 0
	goto o
do:
	ia = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	se = m.G32
	if ia == se {
		goto a6
	}
	sf = m.G37
	if ia == sf {
		goto a6
	}
	e9 = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	fa = 0
	ib = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ib {
		c8 = e9
		c9 = fa
		goto o
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ic
	if ic != 0 {
		c8 = e9
		c9 = fa
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	c8 = e9
	c9 = fa
	goto o
a7:
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
	x = N
	y = w
	i = lm
	l = lo
	j = ll
	g = lp
	goto i
dp:
	tQ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[226])))
	tR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if kM == 0 {
		goto dq
	}
	tS = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, w, kL)
	a = m.M
	Q = tS
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q != 0 {
		goto ds
	}
	cH = 732
	cI = cp
	goto h
di:
	kx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kx {
		goto a8
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ky
	if ky != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a8:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto dt
	}
	oS = c
	oT = 741
	oU = d
	oV = e
	oW = v
	oX = ab
	oY = f
	oZ = x
	o0 = y
	o1 = i
	o2 = l
	o3 = j
	o4 = g
	goto aC
dm:
	iu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iu {
		goto a9
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iv
	if iv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a9:
	if is != 0 {
		goto du
	}
	N = ac
dv:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iD
	iE = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[215])))
	fj = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[227])))
	sw = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, sv, fj, sw)
	a = m.M
	if ck == iD {
		goto dw
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iF {
		W = ck
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iF + 1
	W = ck
ba:
	iI = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[215])))
	fk = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[228])))
	sB = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sA, fk, sB)
	a = m.M
	if cl == 0 {
		goto dx
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iJ {
		ad = cl
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iJ + 1
	ad = cl
bb:
	sF = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[226])))
	sG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if iN == 0 {
		goto dy
	}
	sH = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, w, iM)
	a = m.M
	bR = sH
dz:
	dc = 723
	if bR == 0 {
		cJ = W
		cK = dc
		cL = da
		cM = ad
		goto g
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	sK = m.G22
	if sJ == sK {
		goto dA
	}
	iS = fd
	iT = -2147483647
	bS = 0
	cm = ad
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	cn = Fn9244(m, cm, iS, iT)
	a = m.M
	if bS == 0 {
		goto ab
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iU {
		goto ab
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iV
	if iV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	iW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iW {
		goto bc
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iX
	if iX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bc:
	iY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iY {
		goto bd
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iZ
	if iZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bd:
	if cn != 0 {
		goto dC
	}
	i0 = 0
	cJ = W
	cK = dc
	cL = i0
	cM = i0
	goto g
be:
	bj = 720
	bk = f
	bl = ac
	bm = w
	bn = i
	bo = l
	bp = j
	bq = g
	br = it
	bs = L
	goto c
dj:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bf
	}
	sl = m.G17
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.Env.PyErr_GivenExceptionMatches(m, iq, sm)
	a = m.M
	if sn != 0 {
		goto dD
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ir
	it = ir
	goto be
bf:
	ff = Fn9237(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff
	if ff == 0 {
		it = Y
		goto be
	}
	cj = ff
	goto dl
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
du:
	so = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[229])))
	sp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(sp)+72))
	if ix == 0 {
		goto dE
	}
	sq = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, ac, iw)
	a = m.M
	V = sq
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	iy = 721
	if V == 0 {
		gj = iy
		goto W
	}
	ss = *(*int32)(unsafe.Add(a, uint32(V)+4))
	st = m.G25
	if ss != st {
		goto dG
	}
	fg = *(*int32)(unsafe.Add(a, uint32(V)))
	if fg <= 1073741823 {
		goto dH
	}
	db = fg
	fi = V
bg:
	if 1073741823 < db {
		goto bh
	}
	iA = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	iB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iB {
		goto bi
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iC
	if iC != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = fi
	goto dv
dE:
	sr = m.Env.PyObject_GetAttr(m, ac, iw)
	a = m.M
	V = sr
	goto dF
dG:
	fh = m.Env.PyObject_Str(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	if fh == 0 {
		gj = iy
		goto W
	}
	su = *(*int32)(unsafe.Add(a, uint32(V)))
	db = su
	fi = fh
	goto bg
dH:
	iz = fg + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	db = iz
	fi = V
	goto bg
dw:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto dI
	}
	sx = m.G17
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, iG, sy)
	a = m.M
	if sz == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	iH = Fn9237(m, fj)
	a = m.M
	if iH == 0 {
		goto aT
	}
	W = iH
	goto ba
dx:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto dJ
	}
	sC = m.G17
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, iK, sD)
	a = m.M
	if sE == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iL = Fn9237(m, fk)
	a = m.M
	if iL == 0 {
		goto aU
	}
	ad = iL
	goto bb
dy:
	sI = m.Env.PyObject_GetAttr(m, w, iM)
	a = m.M
	bR = sI
	goto dz
dA:
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iO {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iO + 1
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < iP {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = iP + 1
dL:
	iQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iQ {
		goto bj
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iR
	if iR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bj:
	iS = b + 64
	iT = 2
	bS = fm
	cm = fl
	goto dB
dC:
	sL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	sM = m.G22
	if sL == sM {
		goto dM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i5 = sN
	co = W
	i6 = fd
	i7 = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i5
	sO = Fn9244(m, co, i6, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sO
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == 0 {
		goto ac
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i8 {
		goto ac
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = i9
	if i9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ja {
		goto bk
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jb
	if jb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bk:
	jc = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jc {
		goto bl
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jd
	if jd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bl:
	cp = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == cp {
		cH = dc
		cI = cp
		goto h
	}
	sP = m.G12
	if ax == sP {
		goto bm
	}
	sQ = m.G11
	if ax == sQ {
		goto bm
	}
	sR = m.G5
	if ax != sR {
		goto dO
	}
bm:
	sS = m.G12
	jg = base.B2i32(ax == sS)
dP:
	jh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jh {
		goto bn
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ji
	if ji != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bn:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jj
	if jg == jj {
		goto dp
	}
	jk = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[215])))
	fo = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[230])))
	sU = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, sT, fo, sU)
	a = m.M
	if cq == 0 {
		goto dQ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jl {
		ae = cq
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jl + 1
	ae = cq
bo:
	sY = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[226])))
	sZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if jq == 0 {
		goto dR
	}
	s0 = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, w, jp)
	a = m.M
	df = s0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	jr = 724
	if df != 0 {
		goto dT
	}
	js = 0
	oh = ae
	oi = js
	oj = jr
	ok = cp
	ol = js
	goto aS
dM:
	dd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	fn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < i1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = i1 + 1
dU:
	i2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < i2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = i2 + 1
dV:
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i3 {
		goto bp
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i4
	if i4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	i5 = dd
	co = fn
	i6 = b + 64
	i7 = 2
	goto dN
dQ:
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto dW
	}
	sV = m.G17
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, jn, sW)
	a = m.M
	if sX == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	jo = Fn9237(m, fo)
	a = m.M
	if jo == 0 {
		goto aV
	}
	ae = jo
	goto bo
dX:
	jm = 0
	cJ = jm
	cK = dc
	cL = jm
	cM = je
	goto g
dO:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if jf < je {
		goto dX
	}
	jg = jf
	goto dP
dR:
	s1 = m.Env.PyObject_GetAttr(m, w, jp)
	a = m.M
	df = s1
	goto dS
dT:
	s2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s3 = m.G22
	if s2 == s3 {
		goto dY
	}
	cr = ae
	bT = 0
	jx = fd
	jy = -2147483647
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	s4 = Fn9244(m, cr, jx, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s4
	if bT == 0 {
		goto ad
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jz {
		goto ad
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jA
	if jA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jB = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < jB {
		goto bq
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = jC
	if jC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jD {
		goto br
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jE
	if jE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
br:
	cs = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == cs {
		cH = jr
		cI = cs
		goto h
	}
	if i == 0 {
		goto ae
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jF {
		goto ae
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jG
	if jG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fs
	if fs == 0 {
		od = cs
		goto aX
	}
	jH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s5 = m.G37
	if jH == s5 {
		goto d0
	}
	s6 = m.G32
	if jH != s6 {
		goto d1
	}
d0:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jJ {
		J = Z
		dh = jI
		ft = jI
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jJ + 1
	jK = 0
	J = Z
	dh = jK
	ft = jK
bs:
	O = 0
	ay = ft
	bb = fs
af:
	if dh != 0 {
		goto d2
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	s9 = m.G37
	jN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if s8 != s9 {
		goto d3
	}
	if jN <= ay {
		goto p
	}
	ta = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ta+ay<<2)))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jO < 1073741824 {
		jQ = jO
		fw = fu
		goto bt
	}
	di = fu
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	P = di
	dj = ay + 1
d4:
	if O == 0 {
		goto ag
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j1 {
		goto ag
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j2
	if j2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+52))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j6 == j3 {
		goto bv
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	if j7 == 0 {
		goto bv
	}
	tf = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, l2, P)
	a = m.M
	dk = tf
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dk
	fz = 726
	fA = 0
	if dk == fA {
		goto X
	}
	j8 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[215])))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[231])))
	tk = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, tj, fB, tk)
	a = m.M
	if ct == 0 {
		goto d5
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j9 {
		af = ct
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = j9 + 1
	af = ct
bx:
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+52))
	ke = *(*int32)(unsafe.Add(a, uint32(kc)+56))
	if ke == 0 {
		goto by
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	if kf == 0 {
		goto by
	}
	to = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l2, P)
	a = m.M
	bc = to
bz:
	if bc != 0 {
		goto d6
	}
	n7 = fA
	n8 = 727
	n9 = af
	goto aY
dY:
	fp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < jt {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = jt + 1
d7:
	ju = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ju {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ju + 1
d8:
	jv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jv {
		goto bA
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw
	if jw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	cr = fp
	bT = fq
	jx = b + 64
	jy = 2
	goto dZ
d1:
	jL = 729
	dg = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if dg == 0 {
		oe = jL
		of = cs
		goto aW
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	if jM == 0 {
		goto c9
	}
	J = dg
	dh = jM
	ft = -1
	goto bs
d9:
	fy = 0
	jZ = 729
	if O != 0 {
		b0 = fy
		b1 = O
		b2 = jZ
		b3 = fy
		goto m
	}
	j0 = 0
	b4 = J
	b5 = fy
	b6 = jZ
	b7 = j0
	b8 = j0
	goto d
p:
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto bB
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bB:
	if O == 0 {
		goto ah
	}
	jU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jU {
		goto ah
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jV
	if jV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	jW = 0
	te = m.Env.PyDict_SetItem(m, f, N, bb)
	a = m.M
	if te < jW {
		od = jW
		goto aX
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jX {
		x = N
		y = w
		i = Z
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jY
	if jY != 0 {
		x = N
		y = w
		i = Z
		goto i
	}
	ll = j
	lm = Z
	ln = bb
	lo = l
	lp = g
	goto a7
d2:
	fx = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	if fx != 0 {
		P = fx
		dj = ay
		goto d4
	}
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto p
	}
	tb = m.G27
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = Fn9259(m, jR, tc)
	a = m.M
	if td == 0 {
		goto d9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bt:
	*(*int32)(unsafe.Add(a, uint32(fw))) = jQ + 1
	di = fw
	goto bu
d3:
	if jN <= ay {
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(J+16+ay<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jP {
		di = fv
		goto bu
	}
	jQ = jP
	fw = fv
	goto bt
bv:
	if j5 == 0 {
		goto ea
	}
	tg = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	if tg != 0 {
		th = Fn9238(m, l2, P)
		a = m.M
		dk = th
		goto bw
	}
ea:
	ti = Fn9239(m, l2, P)
	a = m.M
	dk = ti
	goto bw
d5:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto eb
	}
	tl = m.G17
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = m.Env.PyErr_GivenExceptionMatches(m, ka, tm)
	a = m.M
	if tn == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	kb = Fn9237(m, fB)
	a = m.M
	if kb == 0 {
		goto X
	}
	af = kb
	goto bx
by:
	if kd == 0 {
		goto ec
	}
	tp = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	if tp != 0 {
		tq = Fn9238(m, l2, P)
		a = m.M
		bc = tq
		goto bz
	}
ec:
	tr = Fn9239(m, l2, P)
	a = m.M
	bc = tr
	goto bz
d6:
	ts = *(*int32)(unsafe.Add(a, uint32(af)+4))
	tt = m.G22
	if ts == tt {
		goto ed
	}
	kk = -2147483644
	cu = af
	bU = 0
	kl = ii
ee:
	tu = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = Fn9244(m, cu, kl, kk)
	a = m.M
	if bU == 0 {
		goto ai
	}
	km = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < km {
		goto ai
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kn
	if kn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ai:
	ko = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ko {
		goto bC
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kp
	if kp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bC:
	kq = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kq {
		goto bD
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kr
	if kr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bD:
	ks = 0
	if bV != 0 {
		goto ef
	}
	b0 = 0
	b1 = P
	b2 = fz
	b3 = ks
	goto m
ed:
	fC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kg {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = kg + 1
eg:
	kh = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kh {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kh + 1
eh:
	ki = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ki {
		goto bE
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kj
	if kj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bE:
	kk = 5
	cu = fC
	bU = fD
	kl = b + 64
	goto ee
ef:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tv = m.Env.PyDict_SetItem(m, dl, dm, bV)
	a = m.M
	if tv != 0 {
		n7 = bV
		n8 = fz
		n9 = ks
		goto aY
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kt {
		goto bF
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ku
	if ku != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		O = P
		ay = dj
		bb = dl
		goto af
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		O = P
		ay = dj
		bb = dl
		goto af
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	O = P
	ay = dj
	bb = dl
	goto af
dt:
	tw = m.G12
	if l1 == tw {
		goto bG
	}
	tx = m.G11
	if l1 == tx {
		goto bG
	}
	ty = m.G5
	if l1 != ty {
		goto ei
	}
bG:
	tz = m.G12
	kB = base.B2i32(l1 == tz)
ej:
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if kB == 0 {
		goto ek
	}
	tB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[232])))
	if dn == 0 {
		goto el
	}
	tC = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	fE = tC
em:
	if fE != 0 {
		fG = fE
		goto bH
	}
en:
	bj = 741
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = 0
	bs = X
	goto c
ei:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ej
	}
	bj = 741
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = kz
	bs = X
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG
	kE = 0
	kF = 741
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[233])))
	tJ = m.Env.PyDict_SetItem(m, X, tI, fG)
	a = m.M
	if tJ < kE {
		bj = kF
		bk = f
		bl = x
		bm = y
		bn = i
		bo = l
		bp = j
		bq = g
		br = kE
		bs = X
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kG = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < kG {
		goto bI
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = kH
	if kH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bI:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fI
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[234])))
	tM = m.Env.PyDict_SetItem(m, X, tL, f)
	a = m.M
	if tM < fI {
		bj = kF
		bk = f
		bl = x
		bm = y
		bn = i
		bo = l
		bp = j
		bq = g
		br = fI
		bs = X
		goto c
	}
	kI = 0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[235])))
	tP = m.Env.PyDict_SetItem(m, v, tO, X)
	a = m.M
	if kI <= tP {
		goto eo
	}
	bj = 740
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = kI
	bs = X
	goto c
ek:
	tE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[221])))
	if dn == 0 {
		goto ep
	}
	tF = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, l0, kD)
	a = m.M
	fF = tF
eq:
	if fF == 0 {
		goto en
	}
	fG = fF
	goto bH
el:
	tD = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	fE = tD
	goto em
ep:
	tG = m.Env.PyObject_GetAttr(m, l0, kD)
	a = m.M
	fF = tG
	goto eq
eo:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		n = f
		o = x
		p = y
		q = i
		r = l
		s = j
		t = g
		goto k
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		n = f
		o = x
		p = y
		q = i
		r = l
		s = j
		t = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	n = f
	o = x
	p = y
	q = i
	r = l
	s = j
	t = g
	goto k
dq:
	tT = m.Env.PyObject_GetAttr(m, w, kL)
	a = m.M
	Q = tT
	goto dr
ds:
	if l == 0 {
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		goto aj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kO
	if kO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[236])))
	tW = m.Env.PyObject_HasAttrWithError(m, Q, tV)
	a = m.M
	switch tW + 1 {
	case 0:
		aO = R
		aP = R
		aQ = R
		aR = 733
		aS = R
		aT = f
		aU = N
		aV = i
		aW = j
		aX = g
		aY = R
		aZ = Q
		a0 = L
		a1 = R
		a2 = R
		a3 = w
		a4 = R
		a5 = R
		goto b
	case 1:
		az = Q
		goto bJ
	default:
	}
	tX = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[236])))
	tY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kQ == 0 {
		goto er
	}
	tZ = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, Q, kP)
	a = m.M
	do = tZ
es:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = do
	if do != 0 {
		goto et
	}
	n5 = 734
	n6 = Q
	goto aZ
bJ:
	kT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(kT)+56))
	if kV == 0 {
		goto bK
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	if kW == 0 {
		goto bK
	}
	t1 = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, l2, az)
	a = m.M
	aA = t1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	if aA != 0 {
		goto eu
	}
	n5 = 736
	n6 = az
	goto aZ
er:
	t0 = m.Env.PyObject_GetAttr(m, Q, kP)
	a = m.M
	do = t0
	goto es
et:
	kR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kR {
		goto bM
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kS
	if kS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = do
	goto bJ
bK:
	if kU == 0 {
		goto ev
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	if t2 != 0 {
		t3 = Fn9238(m, l2, az)
		a = m.M
		aA = t3
		goto bL
	}
ev:
	t4 = Fn9239(m, l2, az)
	a = m.M
	aA = t4
	goto bL
eu:
	if j == 0 {
		goto ak
	}
	kX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kX {
		goto ak
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kY
	if kY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kZ
	k0 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[215])))
	fJ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[231])))
	t6 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, t5, fJ, t6)
	a = m.M
	if cv == kZ {
		goto ew
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < k1 {
		aB = cv
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = k1 + 1
	aB = cv
bN:
	ua = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ub = m.G22
	if ua == ub {
		goto ex
	}
	cw = aB
	bW = 0
	k8 = -2147483644
	k9 = ii
ey:
	uc = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	ud = Fn9244(m, cw, k9, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ud
	if bW == 0 {
		goto al
	}
	la = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < la {
		goto al
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lb
	if lb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
al:
	lc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lc {
		goto bO
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ld
	if ld != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bO:
	fM = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == fM {
		gg = fM
		goto Y
	}
	if g == 0 {
		goto am
	}
	le = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < le {
		goto am
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lf
	if lf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	lg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ue = m.G10
	uf = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[237])))
	if lg == ue {
		goto ez
	}
	ug = m.G38
	if lg != ug {
		goto eA
	}
ez:
	uh = Fn9223(m, aI, lh)
	a = m.M
	bd = uh
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd == 0 {
		nT = fM
		goto a1
	}
	li = 0
	uj = m.Env.PyDict_SetItem(m, f, N, bd)
	a = m.M
	if uj < li {
		nT = li
		goto a1
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lj {
		x = N
		y = w
		l = az
		j = aA
		g = aI
		goto i
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lk
	if lk != 0 {
		x = N
		y = w
		l = az
		j = aA
		g = aI
		goto i
	}
	ll = aA
	lm = i
	ln = bd
	lo = az
	lp = aI
	goto a7
ew:
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto eC
	}
	t7 = m.G17
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, k2, t8)
	a = m.M
	if t9 == 0 {
		gg = R
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	k3 = Fn9237(m, fJ)
	a = m.M
	if k3 == 0 {
		gg = R
		goto Y
	}
	aB = k3
	goto bN
ex:
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < k4 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = k4 + 1
eD:
	k5 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < k5 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = k5 + 1
eE:
	k6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k6 {
		goto bP
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k7
	if k7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bP:
	cw = fK
	bW = fL
	k8 = 5
	k9 = b + 64
	goto ey
eA:
	ui = m.Env.PyObject_GetItem(m, aI, lh)
	a = m.M
	bd = ui
	goto eB
da:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uk = m.G37
	if lq == uk {
		goto eF
	}
	ul = m.G32
	if lq != ul {
		goto eG
	}
eF:
	lr = 0
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ls {
		fN = lr
		k = c
		dq = lr
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ls + 1
	lt = 0
	fN = lt
	k = c
	dq = lt
bQ:
	un = m.G5
	uo = m.G11
	up = m.G12
	lv = base.B2i32(l4 == up)
	dr = 0
	be = fN
	A = dr
	aC = dr
	B = dr
	C = dr
eH:
	if dq != 0 {
		goto eI
	}
	uq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ur = m.G37
	lw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uq != ur {
		goto eJ
	}
	if lw <= be {
		goto q
	}
	us = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(us+be<<2)))
	lx = *(*int32)(unsafe.Add(a, uint32(fO)))
	if lx < 1073741824 {
		lz = lx
		fQ = fO
		goto bR
	}
	ds = fO
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	lV = be + 1
	G = ds
eK:
	if aC == 0 {
		goto an
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lW {
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lX
	if lX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[215])))
	fU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[220])))
	uz = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, uy, fU, uz)
	a = m.M
	if cz == lY {
		goto eL
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < l7 {
		aD = cz
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = l7 + 1
	aD = cz
bT:
	uD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	uE = m.G22
	if uD == uE {
		goto eM
	}
	bX = aD
	bf = 0
	me = -2147483647
	mf = b + 64 | 4
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	uF = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	if cA == 0 {
		mo = bX
		mp = bf
		goto eO
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = mg + 1
eP:
	uG = m.Env.PyObject_Vectorcall(m, bX, mf, me, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uG
	if bf == 0 {
		goto ao
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mh {
		goto ao
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mi
	if mi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ao:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mj = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < mj {
		goto bU
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = mk
	if mk != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ml {
		goto bV
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mm
	if mm != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bV:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D != 0 {
		goto eQ
	}
	mn = 0
	mo = mn
	mp = mn
eO:
	ag = mo
	ah = mp
	ai = A
	aj = 747
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
eG:
	dp = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if dp == 0 {
		gt = c
		gu = 746
		gv = d
		gw = e
		gx = v
		gy = ab
		gz = n
		gA = o
		gB = p
		gC = q
		gD = r
		gE = s
		gF = t
		gG = h
		gH = aw
		goto T
	}
	um = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(um)+112))
	if lu != 0 {
		fN = -1
		k = dp
		dq = lu
		goto bQ
	}
	bj = 746
	bk = n
	bl = o
	bm = p
	bn = q
	bo = r
	bp = s
	bq = t
	br = h
	bs = dp
	goto c
bW:
	dE = A
	dF = 747
	dG = n
	dH = o
	dI = p
	dJ = q
	dK = r
	dL = s
	dM = t
	dN = h
	dO = B
	dP = C
	dQ = k
	dR = G
	goto n
ap:
	nO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nO {
		goto bX
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nP
	if nP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bX:
	nQ = 0
	vq = Fn9383(m)
	a = m.M
	if vq != 0 {
		ag = bg
		ah = nQ
		ai = A
		aj = dv
		ak = n
		al = o
		am = p
		an = q
		ao = r
		ap = s
		aq = t
		ar = h
		as = B
		at = C
		au = k
		av = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	vr = m.G1
	vs = m.G26
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_Format(m, vt, vr+41674, b+32)
	a = m.M
	ag = bg
	ah = nQ
	ai = A
	aj = dv
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
r:
	ag = 0
	ah = dB
	ai = T
	aj = dC
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
bY:
	dB = nN
	dC = 757
	goto r
s:
	ag = dA
	ah = bi
	ai = u
	aj = nd
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
bZ:
	aO = nD
	aP = nE
	aQ = nF
	aR = nG
	aS = nH
	aT = n
	aU = o
	aV = q
	aW = s
	aX = t
	aY = h
	aZ = r
	a0 = nI
	a1 = nJ
	a2 = nK
	a3 = p
	a4 = nL
	a5 = nM
	goto b
b0:
	nD = 0
	nE = nz
	nF = u
	nG = nA
	nH = nB
	nI = k
	nJ = nC
	nK = G
	nL = aE
	nM = bY
	goto bZ
eR:
	ny = 0
	nz = ny
	nA = gc
	nB = gd
	nC = ny
	goto b0
q:
	lC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lC {
		goto b1
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lD
	if lD != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b1:
	uw = m.G5
	if aH == uw {
		goto eS
	}
	lE = m.G1
	lF = lE + 880832
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[239])))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	if lH < 1073741824 {
		lM = lF
		lN = lG
		lO = lH
		goto b2
	}
	fS = lF
b3:
	lP = 0
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	ux = m.Env.PyDict_SetItem(m, v, cx, h)
	a = m.M
	if lP <= ux {
		goto eT
	}
	fT = 0
	nD = fT
	nE = fT
	nF = A
	nG = 768
	nH = lP
	nI = cx
	nJ = fT
	nK = aC
	nL = C
	nM = B
	goto bZ
eI:
	fR = m.T0[dq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fR
	if fR != 0 {
		lV = be
		G = fR
		goto eK
	}
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto q
	}
	ut = m.G27
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = Fn9259(m, lA, uu)
	a = m.M
	if uv != 0 {
		goto eU
	}
	lB = 0
	ag = lB
	ah = lB
	ai = A
	aj = 746
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = aC
	goto a
bR:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = lz + 1
	ds = fQ
	goto bS
eJ:
	if lw <= be {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(k+16+be<<2)))
	ly = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < ly {
		ds = fP
		goto bS
	}
	lz = ly
	fQ = fP
	goto bR
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b2:
	*(*int32)(unsafe.Add(a, uint32(lN))) = lO + 1
	fS = lM
	goto b3
eS:
	lI = m.G1
	lJ = lI + 880136
	lK = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[240])))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < lL {
		fS = lJ
		goto b3
	}
	lM = lJ
	lN = lK
	lO = lL
	goto b2
eT:
	lQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lQ {
		goto b4
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lR
	if lR != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b4:
	cy = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cy == 0 {
		o6 = A
		o7 = c
		o8 = 769
		o9 = d
		pa = e
		pb = v
		pc = ab
		pd = n
		pe = o
		pf = p
		pg = q
		ph = r
		pi = s
		pj = t
		pk = h
		pl = aC
		pm = B
		pn = C
		goto aB
	}
	lS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lS {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lS + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = v
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lT {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lT + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(cy)+20)) = d
	lU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lU {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lU + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(cy)+24)) = e
	gJ = b
	gK = cy
	gL = A
	gM = c
	gN = d
	gO = e
	gP = v
	gQ = ab
	gR = n
	gS = o
	gT = p
	gU = q
	gV = r
	gW = s
	gX = t
	gY = h
	gZ = aC
	g0 = B
	g1 = C
	goto cA
eL:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto eY
	}
	uA = m.G17
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, l8, uB)
	a = m.M
	if uC == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	l9 = Fn9237(m, fU)
	a = m.M
	if l9 == 0 {
		goto bW
	}
	aD = l9
	goto bT
eM:
	fV = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ma {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = ma + 1
eZ:
	mb = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < mb {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = mb + 1
e0:
	mc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mc {
		goto b5
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = md
	if md != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b5:
	bX = fV
	bf = fW
	me = 2
	mf = b + 64
	goto eN
eQ:
	mq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uH = m.G32
	if mq == uH {
		goto e1
	}
	uI = m.G37
	if mq != uI {
		goto e2
	}
	mr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mr != 3 {
		cB = mr
		goto b6
	}
	ms = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		fY = ms
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
	uJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fY = uJ
e3:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < mu {
		mv = fY
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = mu + 1
	uK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	mv = uK
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if mw <= 1073741823 {
		mE = dt
		mF = mw
		f4 = f0
		goto b7
	}
	f5 = dt
	f6 = f0
b8:
	mG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mG {
		goto b9
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mH
	if mH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	T = f5
	aE = f6
aq:
	if A == 0 {
		goto ar
	}
	mP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mP {
		goto ar
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mQ
	if mQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto as
	}
	mR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mR {
		goto as
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mS
	if mS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mT
	if C == mT {
		goto at
	}
	mU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mU {
		goto at
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mV
	if mV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	uY = m.G1
	cD = Fn9382(m, uY+879296, d, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	if cD != 0 {
		goto e5
	}
	dB = 0
	dC = 756
	goto r
e2:
	dv = 747
	S = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if S == 0 {
		dE = A
		dF = dv
		dG = n
		dH = o
		dI = p
		dJ = q
		dK = r
		dL = s
		dM = t
		dN = h
		dO = B
		dP = C
		dQ = k
		dR = G
		goto n
	}
	mI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mI {
		goto ca
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mJ
	if mJ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ca:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mK
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(uT)+112))
	bg = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bg != 0 {
		goto e6
	}
	ge = uS + 21106
	gf = mK
	goto ap
b7:
	*(*int32)(unsafe.Add(a, uint32(f4))) = mF + 1
	f5 = mE
	f6 = f4
	goto b8
e7:
	du = *(*int32)(unsafe.Add(a, uint32(D)+16))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
e8:
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f2
	mC = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mC {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = mC + 1
e9:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	mD = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741824 <= mD {
		f5 = du
		f6 = f3
		goto b8
	}
	mE = du
	mF = mD
	f4 = f3
	goto b7
b6:
	if cB < 4 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	uL = m.G1
	uM = m.G26
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = m.Env.PyErr_Format(m, uN, uL+104471, b)
	a = m.M
	dE = A
	dF = 747
	dG = n
	dH = o
	dI = p
	dJ = q
	dK = r
	dL = s
	dM = t
	dN = h
	dO = B
	dP = C
	dQ = k
	dR = G
	goto n
e1:
	mx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mx == 3 {
		goto e7
	}
	cB = mx
	goto b6
fa:
	f1 = 0
	my = 747
	if !(f1 <= cB) {
		ag = f1
		ah = 0
		ai = A
		aj = my
		ak = n
		al = o
		am = p
		an = q
		ao = r
		ap = s
		aq = t
		ar = h
		as = B
		at = C
		au = k
		av = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	mz = m.G1
	if cB == 1 {
		goto fb
	}
	mA = 21106
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mz + mA
	uP = m.G26
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = m.Env.PyErr_Format(m, uQ, mz+41674, b+16)
	a = m.M
	ag = f1
	ah = 0
	ai = A
	aj = my
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
fb:
	mA = 104795
	goto fc
e6:
	mL = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mL
	uU = m.G1
	if mL == 0 {
		ge = uU + 104795
		gf = 1
		goto ap
	}
	uV = m.G1
	cC = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if cC == 0 {
		ge = uV + 21106
		gf = 2
		goto ap
	}
	mM = 0
	uW = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	uX = Fn9381(m, uW, 3)
	a = m.M
	if !(mM <= uX) {
		dS = bg
		dT = cC
		dU = A
		dV = dv
		dW = S
		dX = n
		dY = o
		dZ = p
		d0 = q
		d1 = r
		d2 = s
		d3 = t
		d4 = h
		d5 = B
		d6 = C
		b9 = k
		d7 = mM
		d8 = G
		goto l
	}
	mN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mN {
		T = bg
		aE = cC
		goto aq
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mO
	if mO != 0 {
		T = bg
		aE = cC
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = bg
	aE = cC
	goto aq
e5:
	mW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mW {
		goto cb
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mX
	if mX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if lv|(base.B2i32(l4 == uo)|base.B2i32(l4 == un)) != 0 {
		m0 = lv
		goto fd
	}
	mY = 0
	mZ = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mZ < mY {
		nN = mY
		goto bY
	}
	m0 = mZ
fd:
	if m0 != 0 {
		goto fe
	}
	u = T
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m9 {
		bZ = u
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = m9 + 1
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = u6
ff:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	u7 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[241])))
	bi = m.Env.PyObject_VectorcallMethod(m, u8, b+64, int32(-2147483647), f8)
	a = m.M
	if bZ == f8 {
		goto au
	}
	na = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < na {
		goto au
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nb
	if nb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
au:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nc
	nd = 763
	if bi != 0 {
		goto fg
	}
	ag = nc
	ah = 0
	ai = u
	aj = nd
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
fe:
	f7 = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[242])))
	m1 = m.Env.PySequence_Contains(m, T, u0)
	a = m.M
	if m1 < f7 {
		nN = f7
		goto bY
	}
	if m1 != 1 {
		u = T
		goto t
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u1 = m.G10
	u2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[242])))
	if m2 == u1 {
		goto fh
	}
	u3 = m.G38
	if m2 != u3 {
		goto fi
	}
fh:
	u4 = Fn9223(m, T, m3)
	a = m.M
	bh = u4
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	m4 = 761
	if bh == 0 {
		dB = f7
		dC = m4
		goto r
	}
	dx = 0
	dy = Fn9369(m, bh, dx, dx)
	a = m.M
	if dy == dx {
		dB = dx
		dC = m4
		goto r
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m5 {
		goto cc
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = m6
	if m6 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < m7 {
		u = dy
		goto t
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = m8
	if m8 != 0 {
		u = dy
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	u = dy
	goto t
fi:
	u5 = m.Env.PyObject_GetItem(m, T, m3)
	a = m.M
	bh = u5
	goto fj
fg:
	f9 = 0
	aJ = m.Env.PySet_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ == f9 {
		dA = f9
		goto s
	}
	ne = 0
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[235])))
	vb = m.Env.PySet_Add(m, aJ, va)
	a = m.M
	if vb < ne {
		dA = ne
		goto s
	}
	ga = 0
	vc = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[239])))
	ve = m.Env.PySet_Add(m, aJ, vd)
	a = m.M
	if ve < ga {
		dA = ga
		goto s
	}
	aF = m.Env.PyObject_RichCompare(m, bi, aJ, int32(2))
	a = m.M
	if aF == 0 {
		dA = ga
		goto s
	}
	vf = m.G12
	if aF == vf {
		goto cd
	}
	vg = m.G11
	if aF == vg {
		goto cd
	}
	vh = m.G5
	if aF != vh {
		goto fk
	}
cd:
	vi = m.G12
	gb = base.B2i32(aF == vi)
fl:
	nf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ce:
	nh = 0
	if nh <= gb {
		goto fm
	}
	nz = bi
	nA = 763
	nB = nh
	nC = 0
	goto b0
fk:
	vj = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	gb = vj
	goto fl
fm:
	ni = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cf:
	nk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nk {
		goto cg
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nl
	if nl != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cg:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nm
	if gb == nm {
		goto ch
	}
	nn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nn {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nn + 1
fn:
	no = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	np = m.Env.PyObject_VectorcallMethod(m, vl, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nq {
		cE = np
		goto fo
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nr
	if nr != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
fp:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = vm
fo:
	if cE != 0 {
		goto fq
	}
	gc = 765
	gd = 0
ci:
	goto eR
ch:
	nu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if nu <= dz {
		goto cj
	}
	if dz <= nu>>1 {
		goto cj
	}
	nv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nv {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nv + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dz + 1
	vn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+dz<<2))) = u
fs:
	vp = m.G1
	cF = Fn9382(m, vp+879316, e, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if cF != 0 {
		goto ft
	}
	gc = 767
	gd = 0
	goto ci
fq:
	ns = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ns {
		goto ck
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nt
	if nt != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ch
cj:
	vo = m.Env.PyList_Append(m, h, u)
	a = m.M
	if vo != -1 {
		goto fs
	}
	gc = 766
	gd = 0
	goto ci
ft:
	nw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nw {
		goto cl
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = nx
	if nx != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	be = lV
	A = u
	aC = G
	B = bY
	C = aE
	goto eH
cV:
	vv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	vw = m.G22
	if vv == vw {
		goto fu
	}
	bt = 0
	os = b + 64 | 4
	cO = a6
	ot = -2147483647
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	vx = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	if a7 == 0 {
		oG = bt
		oH = ca
		goto fw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ou {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ou + 1
fx:
	ov = m.Env.PyObject_Vectorcall(m, cO, os, ot, a7)
	a = m.M
	if bt == 0 {
		goto av
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ow {
		goto av
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ox
	if ox != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
av:
	oy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < oy {
		goto cm
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oz
	if oz != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cm:
	oA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oA {
		goto cn
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oB
	if oB != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cn:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oD {
		goto co
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = oE
	if oE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
co:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oF
	if ov != 0 {
		goto cK
	}
	oG = oF
	oH = oC
fw:
	oI = oG
	oJ = oH
	oK = c
	oL = 701
	oM = d
	oN = e
	goto cH
fu:
	d9 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oo {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = oo + 1
fy:
	op = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < op {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = op + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	oq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oq {
		goto cp
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = or
	if or != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cp:
	bt = gl
	os = b + 64
	cO = d9
	ot = 2
	goto fv
}
