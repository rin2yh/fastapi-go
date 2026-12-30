//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p79"
	"unsafe"
)

func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bY, b, bZ, E, T, at, b0, b1, U, au, V, W, X, Y, av int32
	var Z, aw, aa, b2, ax, ay, az, ab, aA, ac, aB, aC, b3, p, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, F, aL, d, b4, b5, b6, b7, G, b8, b9 int32
	var ca, aM, aN, cb, ad, aO, cc, cd, aP, aQ, ce, cf, c, aR, aS, aT int32
	var cg, ch, aU, aV, H, aW, ci, ae, I, aX, cj, aY, af, aZ, a0, q int32
	var ck, cl, cm, cn, ag, a1, a2, a3, co, cp, cq, J, a4, K, a5, ah int32
	var a6, a7, ai, a8, a9, r, s, t, ba, bb, e, bc, bd, cr, cs, L int32
	var i, be, ct, o, cu, u, cv, cw, bf, bg, bh, bi, bj, bk, f, h int32
	var j, bl, bm, cx, cy, aj, bn, bo, bp, N, bq, ak, O, al, br, bs int32
	var cz, cA, cB, cC, cD, v, bt, bu, bv, bw, bx, w, x, y, by, bz int32
	var bA, bB, bC, bD, bE, am, an, bF, P, ao, ap, aq, bG, bH, bI, bJ int32
	var ar, z, A, B, C, bK, bL, k, l, n, bM, bN, bO, bP, bQ, bR int32
	var g, Q, bS, bT, R, cE, cF, cG, bU, cH, cI, cJ, S, bV, bW, bX int32
	var D int32
	var cK int64
	_, _, _, _, _, _ = ca, cn, cq, cD, cG, cJ
	as = 0
	bY = m.G0
	b = bY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	bZ = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	if l3 == as {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 45122
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 95378
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, G+94797, b+48)
	a = m.M
c:
	bX = m.G1
	Fn3876(m, bX+45099, 1, bX+2023)
	a = m.M
	D = 0
d:
	m.G0 = b + 144
	return D
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + 45122
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bU+95334, b+112)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 45122
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 95378
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+94797, b+80)
	a = m.M
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		D = g
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		D = g
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		D = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = g
	goto d
q:
	bR = m.G1
	Fn3876(m, bR+45099, bQ, bR+2023)
	a = m.M
	g = 0
	goto a
r:
	if aN != 0 {
		goto L
	}
	cb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		g = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	g = cd
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aN = aM
		goto r
	}
	bQ = 4
	goto q
N:
	if az != -1 {
		goto K
	}
	goto b
e:
	b4 = m.G12
	if d == b4 {
		goto s
	}
	b5 = m.G11
	if d == b5 {
		goto s
	}
	b6 = m.G5
	if d != b6 {
		goto M
	}
s:
	b7 = m.G12
	aN = base.B2i32(d == b7)
	goto r
n:
	if l2 != 1 {
		goto J
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	goto e
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if b1&4 == 0 {
		goto P
	}
	U = l2 << 2
	au = l1 + U
	V = b + 136 + U
	W = 0
Q:
	X = W << 2
	Y = *(*int32)(unsafe.Add(a, uint32(l3+16+X)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av == 0 {
		goto R
	}
	Z = V + 4
	aw = av
	aa = b + 128 + U
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b2 == Y {
		goto T
	}
	ax = 4
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay != 0 {
		Z = Z + ax
		aw = ay
		aa = aa + ax
		goto S
	}
R:
	az = Fn3914(m, Y, b+136, V, b+132)
	a = m.M
	if az != 1 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
V:
	aC = W + 1
	if aC != E {
		W = aC
		goto Q
	}
W:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 0 < l2 {
		d = p
		goto e
	}
	aD = (1 - l2) & 7
	if aD == 0 {
		aI = l2
		goto X
	}
	aE = l2
	aF = aD
Y:
	if p == 0 {
		goto p
	}
	aG = aE + 1
	aH = aF + -1
	if aH != 0 {
		aE = aG
		aF = aH
		goto Y
	}
	aI = aG
X:
	if uint32(l2+6) < 7 {
		d = p
		goto e
	}
	aJ = aI + -1
Z:
	if p == 0 {
		goto p
	}
	aK = aJ + 8
	if aK != 0 {
		aJ = aK
		goto Z
	}
	d = p
	goto e
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto o
P:
	b3 = Fn3915(m, l3, b+136, b+128, l2, E)
	a = m.M
	if b3 < 0 {
		goto b
	}
	goto W
T:
	ac = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
	goto V
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ac:
	aQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+136, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		bQ = 6
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G31
	if aT == cg {
		goto ad
	}
	ch = m.G30
	if aT != ch {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU != 3 {
		q = aU
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		ae = aV
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		aY = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cj
ag:
	af = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ <= 1073741823 {
		a7 = aZ
		ai = af
		a8 = H
		a9 = I
		goto v
	}
	r = af
	s = H
	t = I
w:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		f = r
		h = s
		j = t
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb == 0 {
		bh = c
		bi = r
		bj = s
		bk = t
		goto x
	}
	f = r
	h = s
	j = t
f:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ah:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aj = m.Env.PyObject_VectorcallMethod(m, cy, b+136, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aj != 0 {
		goto ai
	}
	bp = m.G1
	Fn3876(m, bp+45099, 7, bp+2023)
	a = m.M
	z = 0
	A = f
	B = h
	C = j
z:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		k = z
		l = A
		n = C
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		k = z
		l = A
		n = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = z
	l = A
	n = C
g:
	if n == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		g = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		g = k
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto a
A:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	bJ = m.G1
	Fn3876(m, bJ+45099, bG, bJ+2023)
	a = m.M
	ar = 0
	if ap == ar {
		k = ar
		l = ao
		n = aq
		goto g
	}
	z = ar
	A = ao
	B = ap
	C = aq
	goto z
i:
	bF = 0
	P = c
	ao = bF
	ap = am
	aq = bF
	bG = an
	goto A
C:
	if y == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bE = m.G1
	Fn3876(m, bE+45099, 6, bE+2023)
	a = m.M
	g = 0
	goto a
D:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = bt
	x = bu
	y = bv
	goto C
m:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cz = Fn3917(m)
	a = m.M
	if cz != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	cA = m.G1
	cB = m.G24
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+48057, b+32)
	a = m.M
aj:
	v = 0
	if i == v {
		w = v
		x = v
		y = O
		goto C
	}
	bt = v
	bu = v
	bv = O
	goto D
x:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	f = bi
	h = bj
	j = bk
	goto f
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	i = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto al
	}
	be = 0
	ak = cr + 24961
	O = be
	al = be
	goto m
H:
	am = 0
	an = 6
	goto i
ae:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto ak
	}
	goto H
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	r = ai
	s = a8
	t = a9
	goto w
am:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
an:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= a6 {
		r = ah
		s = J
		t = K
		goto w
	}
	a7 = a6
	ai = ah
	a8 = J
	a9 = K
	goto v
u:
	if q < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ck = m.G1
	cl = m.G24
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, ck+94881, b)
	a = m.M
	goto H
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 3 {
		goto am
	}
	q = a0
	goto u
ap:
	ag = 0
	a1 = 6
	if q < ag {
		am = ag
		an = a1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a2 = m.G1
	if q == 1 {
		goto aq
	}
	a3 = 24961
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	co = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a2+48057, b+16)
	a = m.M
	am = ag
	an = a1
	goto i
aq:
	a3 = 95378
	goto ar
al:
	ct = m.G1
	o = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		ak = ct + 95378
		O = 0
		al = 1
		goto m
	}
	cu = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ak = cu + 24961
		O = o
		al = 2
		goto m
	}
	cv = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cw = Fn3916(m, cv)
	a = m.M
	if cw < 0 {
		bt = e
		bu = u
		bv = o
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		f = u
		h = i
		j = o
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		f = u
		h = i
		j = o
		goto f
	}
	bh = e
	bi = u
	bj = i
	bk = o
	goto x
ai:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		P = aj
		ao = f
		ap = h
		aq = j
		bG = 7
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
as:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = h
	z = N
	A = f
	B = h
	C = j
	goto z
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ab, bD, F, ac, Q, ad, R, ae, bE, bF, S, af, T, ag int32
	var G, bG, bH, bI, bJ, bK, ah, U, V, ai, bL, aj, ak, W, u, v int32
	var bM, bN, bO, bP, al, d, c, bQ, bR, am, an, bS, bT, ao, ap, aq int32
	var ar, bU, X, bV, y, as, at, bW, bX, bY, au, i, bZ, av, b0, aw int32
	var b1, b2, s, ax, ay, az, aA, aB, aC, aD, b3, aE, b4, aF, b5, b6 int32
	var t, aG, b7, aH, b8, aI, b9, ca, w, cb, cc, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, ck, cl, aR, cm, aS, cn int32
	var co, e, aT, H, cp, cq, h, aU, aV, x, cr, cs, aW, aX, aY, ct int32
	var Y, I, aZ, g, cu, a0, cv, cw, Z, a1, cx, cy, cz, cA, aa, a2 int32
	var J, a3, a4, a5, a6, a7, cB, cC, a8, cD, cE, z, a9, ba, bb, bc int32
	var j, k, l, n, bd, be, A, B, C, bf, bg, bh, bi, bj, bk, bl int32
	var p, q, r, bm, bn, bo, bp, bq, br, f, bs, o, K, bt, bu, L int32
	var bv, bw, D, N, cF, cG, cH, O, bx, by, P, bz, bA, bB, E int32
	var cI int64
	_, _ = bI, cH
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cI = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 39327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+94797, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bB = m.G1
	Fn4859(m, bB+39308, 313, bB+1878)
	a = m.M
	E = 0
g:
	m.G0 = b + 80
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 39327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, N+94797, b+32)
	a = m.M
	goto e
I:
	D = u + 2
	goto c
J:
	D = u + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G34
	if bQ != bR {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	an = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ao != 0 {
		o = ao
		goto d
	}
	f = 321
a:
	bs = m.G1
	Fn4859(m, bs+39308, f, bs+1878)
	a = m.M
	o = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = o
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		E = o
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		E = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = o
	goto g
q:
	ah = (2 - l2) & 3
	if ah == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 56 + l2<<2
	ai = ah
N:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if bL == 0 {
		D = U
		goto c
	}
	aj = U + 1
	ak = ai + -1
	if ak != 0 {
		U = aj
		V = V + 4
		ai = ak
		goto N
	}
	W = aj
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = W
	v = b + 56 + W<<2
O:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if bM == 0 {
		D = u
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bN != 0 {
		goto P
	}
	D = u + 1
	goto c
F:
	bJ = m.G1
	bK = Fn4959(m, l3, ac, b+64, b+56, l2, F, bJ+39327)
	a = m.M
	if bK < 0 {
		goto e
	}
	goto q
n:
	if l2 != 2 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto h
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bE = m.G1
	bF = Fn4959(m, l3, ac, b+64, b+56, l2, F, bE+39327)
	a = m.M
	if bF < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto q
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
P:
	bO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bP == 0 {
		goto J
	}
	al = u + 4
	if al != 2 {
		u = al
		v = v + 16
		goto O
	}
	goto h
K:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	bV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, X, bV)
	a = m.M
	if y == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		i = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	i = y
r:
	bZ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[11])))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aw == 0 {
		goto V
	}
	b1 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = b1
W:
	if s != 0 {
		goto X
	}
	A = i
	B = 0
	C = 323
s:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		p = B
		q = C
		r = 0
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	bh = 0
	if bg != 0 {
		p = B
		q = C
		r = bh
		goto i
	}
	bi = A
	bj = B
	bk = C
	bl = bh
Y:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	p = bj
	q = bk
	r = bl
i:
	if p == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		f = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		f = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		f = q
		goto a
	}
	bq = q
	br = r
Z:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	f = bq
	goto a
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY != 0 {
		goto aa
	}
	f = 323
	goto a
t:
	au = Fn4855(m, X)
	a = m.M
	if au != 0 {
		i = au
		goto r
	}
	f = 323
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
V:
	b2 = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = b2
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	az = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	if az != -1 {
		goto ab
	}
	aA = 0
	j = s
	k = aA
	l = 323
	n = aA
b:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		p = k
		q = l
		r = n
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		p = k
		q = l
		r = n
		goto i
	}
	bi = j
	bj = k
	bk = l
	bl = n
	goto Y
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if az == 0 {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
ad:
	b3 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aF == 0 {
		goto ae
	}
	b5 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	t = b5
af:
	aG = 324
	if t != 0 {
		goto ag
	}
	A = d
	B = 0
	C = aG
	goto s
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G33
	if aQ == cd {
		goto w
	}
	ce = m.G33
	cf = m.Env.PyType_IsSubtype(m, aQ, ce)
	a = m.M
	if cf != 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if ch < 0 {
		goto x
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[13])))
	ck = m.Env.PyObject_HasAttrWithError(m, c, cj)
	a = m.M
	switch ck + 1 {
	case 0:
		f = 328
		goto a
	case 1:
		goto x
	default:
	}
w:
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[8])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto ah
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	e = cn
ai:
	if e != 0 {
		goto aj
	}
	f = 329
	goto a
ae:
	b6 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	t = b6
	goto af
ag:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[14])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ak
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	w = b9
al:
	if w != 0 {
		goto am
	}
	A = d
	B = t
	C = aG
	goto s
ak:
	ca = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	w = ca
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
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
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aJ != 0 {
		o = aJ
		goto d
	}
	f = 324
	goto a
x:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	a8 = 332
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	z = Fn4845(m, cE, b+68, -2147483647)
	a = m.M
	if z == a7 {
		f = a8
		goto a
	}
	a9 = 0
	Fn4891(m, z, a9, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		f = a8
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	bc = 332
	if bb != 0 {
		f = bc
		goto a
	}
	bq = bc
	br = z
	goto Z
ah:
	co = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	e = co
	goto ai
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
an:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), H)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	x = 329
	if h == 0 {
		j = e
		k = 0
		l = x
		n = H
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = m.G31
	if cr != cs {
		goto ao
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW <= 1073741823 {
		goto ap
	}
	g = h
m:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a0 == 0 {
		goto aq
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+12646)
	a = m.M
	if cw != 0 {
		j = e
		k = g
		l = x
		n = H
		goto b
	}
	Z = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, g, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		J = a1
		goto C
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		j = e
		k = g
		l = x
		n = Z
		goto b
	}
	cy = m.G1
	cz = m.G14
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+45831)
	a = m.M
	j = e
	k = g
	l = x
	n = Z
	goto b
D:
	if 1073741823 < Y {
		g = I
		goto m
	}
	aZ = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		g = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = I
	goto m
ao:
	aY = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if aY != 0 {
		goto ar
	}
	j = e
	k = 0
	l = x
	n = h
	goto b
ap:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	Y = aX
	I = h
	goto D
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = ct
	I = aY
	goto D
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		o = J
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		o = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = J
	goto d
aq:
	aa = 0
	a2 = m.Env.PyObject_Call(m, e, g, aa)
	a = m.M
	if a2 == aa {
		j = e
		k = g
		l = x
		n = aa
		goto b
	}
	J = a2
	goto C
}
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, b, D, T, bB, bC, bD, U, V, s, W, c, E, X, bE, bF int32
	var bG, Y, bH, e, bI, bJ, bK, I, J, Z, aa, ab, ac, B, ad, t int32
	var ae, bL, u, af, ag, ah, ai, F, aj, bM, bN, bO, ak, bP, f, bQ int32
	var bR, bS, K, L, al, am, an, ao, C, v, ap, aq, bT, d, ar, as int32
	var at, au, av, aw, bU, bV, bW, g, ax, bX, bY, bZ, ay, b0, b1, w int32
	var N, az, aA, aB, aC, b2, b3, b4, aD, b5, aE, aF, h, aG, b6, b7 int32
	var b8, aH, b9, ca, x, O, aI, aJ, aK, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aL, cj, ck, cl, P, aM, aN, aO, aP, aQ, aR, cm, cn, co, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, cp, y, Q, G, a0, a1, cq, a2, cr int32
	var cs, ct, i, R, cu, a3, cv, cw, a4, cx, cy, cz, cA, a5, l, a6 int32
	var a7, a8, a9, S, ba, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, bd int32
	var be, bf, bg, bh, z, A, bi, n, H, bj, bk, bl, j, k, bm, o int32
	var p, bn, bo, bp, bq, br, q, bs, bt, bu, bv, r int32
	var cJ, cK, bw, bx, cL, cM, by, bz int64
	var cN, cO float64
	_, _, _, _, _, _, _, _, _ = bG, bO, bW, bZ, b8, cl, co, ct, cD
	bA = m.G0
	b = bA - 160
	m.G0 = b
	if l2 == 0 {
		goto q
	}
	D = 0
	T = m.Env.PyDict_Size(m, l2)
	a = m.M
	if T < D {
		r = D
		goto c
	}
	if T == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if bC&4 != 0 {
		goto B
	}
	bD = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if bD == 0 {
		r = D
		goto c
	}
B:
	U = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if U == 0 {
		r = D
		goto c
	}
	s = U
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E != 0 {
		goto E
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 4697
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, X+55760, b)
	a = m.M
F:
	br = m.G1
	Fn5134(m, br+36224, 638, br+2003)
	a = m.M
G:
	q = 0
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		r = q
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = q
c:
	m.G0 = b + 160
	return r
q:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		s = V
		goto C
	}
	r = 0
	goto c
E:
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		e = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = bH
H:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bI == 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G21
	if bJ == bK {
		goto J
	}
	B = e
	ad = -2147483645
	t = 0
	ae = b + 144 | 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	bL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bL
	u = Fn5122(m, B, ae, ad)
	a = m.M
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if u == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F != 0 {
		goto L
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 11618
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aj+55760, b+32)
	a = m.M
M:
	j = 639
	k = 0
a:
	bm = m.G1
	Fn5134(m, bm+36224, j, bm+2003)
	a = m.M
	o = 0
	p = k
i:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if p == 0 {
		q = o
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		q = o
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		q = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto g
d:
	j = 641
	k = d
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	if H == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
N:
	o = d
	p = d
	goto i
e:
	bi = m.G1
	Fn5134(m, bi+36224, z, bi+2003)
	a = m.M
	o = 0
	p = A
	goto i
u:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	z = bg
	A = bh
	goto e
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	if G == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cq != 0 {
		goto O
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 42016
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a2+55760, b+96)
	a = m.M
	j = 644
	k = d
	goto a
f:
	if y != 0 {
		Q = y
		goto k
	}
	j = 643
	k = d
	goto a
P:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ != 0 {
		goto Q
	}
	aZ = aY
R:
	cp = m.Env.PyLong_FromLong(m, aZ+1)
	a = m.M
	y = cp
	goto f
S:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA != 0 {
		goto T
	}
	aW = aV
U:
	aX = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	if aX == 0 {
		goto d
	}
	n = aX
	goto b
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 64134
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aR+55760, b+16)
	a = m.M
	if e == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aU = m.G1
	Fn5134(m, aU+36224, 638, aU+2003)
	a = m.M
	goto G
J:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	B = I
	ad = 4
	t = J
	ae = b + 144
	goto K
X:
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 46026
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, aL+55760, b+48)
	a = m.M
	P = 0
	aM = 639
	if f == P {
		z = aM
		A = P
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		z = aM
		A = P
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	aP = 0
	aQ = 639
	if aO != 0 {
		z = aQ
		A = aP
		goto e
	}
	bf = f
	bg = aQ
	bh = aP
	goto u
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if av != 0 {
		goto Z
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw + 46026
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aw+55760, b+64)
	a = m.M
	j = 640
	k = d
	goto a
L:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		f = F
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = bP
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bQ == 0 {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G21
	if bR == bS {
		goto ab
	}
	C = f
	v = 0
	ap = b + 148
	aq = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	bT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	d = Fn5122(m, C, ap, aq)
	a = m.M
	if v == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d != 0 {
		goto Y
	}
	goto M
ab:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ae:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	C = K
	v = L
	ap = b + 144
	aq = 3
	goto ac
Z:
	if d == av {
		goto af
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g != 0 {
		goto ag
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax + 15614
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, ax+55760, b+128)
	a = m.M
	goto d
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 21108
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+55760, b+80)
	a = m.M
	j = 643
	k = d
	goto a
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G34
	b1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	if ay != b0 {
		goto ai
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N&1 == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		n = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
	n = w
	goto b
ai:
	b5 = m.G33
	if ay != b5 {
		goto ak
	}
	cN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_add(cN, float64(1)))
	a = m.M
	if aE == 0 {
		goto d
	}
	n = aE
	goto b
aj:
	aA = N & 2
	aB = int32(uint32(N) >> 3)
	if aB == 1 {
		goto S
	}
	if aB != 2 {
		goto al
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bw = cJ<<30 | cK
	if aA != 0 {
		goto am
	}
	bx = bw
an:
	aC = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	if aC == 0 {
		goto d
	}
	n = aC
	goto b
al:
	b2 = m.G34
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	if aD == 0 {
		goto d
	}
	n = aD
	goto b
am:
	bx = 0 - bw
	goto an
ak:
	aF = m.Env.PyNumber_InPlaceAdd(m, g, w)
	a = m.M
	if aF == 0 {
		goto d
	}
	n = aF
	goto b
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G34
	ca = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	if aH != b9 {
		goto ao
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if O&1 == 0 {
		goto ap
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		Q = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	Q = x
	goto k
ao:
	cg = m.G33
	if aH != cg {
		goto aq
	}
	cO = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ch = m.Env.PyFloat_FromDouble(m, base.F64_add(cO, float64(1)))
	a = m.M
	y = ch
	goto f
ap:
	aJ = O & 2
	aK = int32(uint32(O) >> 3)
	if aK == 1 {
		goto P
	}
	if aK != 2 {
		goto ar
	}
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	by = cL<<30 | cM
	if aJ != 0 {
		goto as
	}
	bz = by
at:
	cb = m.Env.PyLong_FromLongLong(m, bz+1)
	a = m.M
	y = cb
	goto f
ar:
	cc = m.G34
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	y = cf
	goto f
as:
	bz = 0 - by
	goto at
aq:
	ci = m.Env.PyNumber_InPlaceAdd(m, h, x)
	a = m.M
	y = ci
	goto f
T:
	aW = 0 - aV
	goto U
Q:
	aZ = 0 - aY
	goto R
O:
	i = m.Env.PyDict_Copy(m, s)
	a = m.M
	if i == 0 {
		j = 644
		k = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a3 == 0 {
		goto au
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+12646)
	a = m.M
	if cw != 0 {
		goto o
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, R, l1, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto y
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		goto o
	}
	cy = m.G1
	cz = m.G14
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+45831)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		z = 644
		A = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = 644
	if bd != 0 {
		z = be
		A = d
		goto e
	}
	bf = i
	bg = be
	bh = d
	goto u
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != 0 {
		goto av
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 58963
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, ba+55760, b+112)
	a = m.M
p:
	j = 645
	k = l
	goto a
au:
	a5 = m.Env.PyObject_Call(m, R, l1, i)
	a = m.M
	if a5 == 0 {
		goto o
	}
	l = a5
	goto y
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
ax:
	o = l
	p = l
	goto i
av:
	cE = m.G5
	if S == cE {
		cF = m.G1
		cG = m.G10
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		m.Env.PyErr_SetString(m, cH, cF+58113)
		a = m.M
		goto p
	}
	cI = m.Env.PyDict_SetItem(m, S, u, l)
	a = m.M
	if 0 <= cI {
		goto aw
	}
	goto p
	goto p
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bq, b, br, Q, R, af, S, bs, bt, g, E, bu, bv, bw, F int32
	var ag, d, s, y, bx, T, h, by, ah, U, G, bz, bA, bB, ai, aj int32
	var ak, V, al, bC, i, j, k, bD, am, bE, an, bF, bG, t, bH, bI int32
	var bJ, ao, ap, aq, ar, as, at, W, u, au, bK, av, bL, bM, X, bN int32
	var bO, bP, H, aw, ax, ay, bQ, Y, az, bR, bS, aA, bT, bU, bV, bW int32
	var Z, bX, bY, aB, bZ, aC, b0, b1, b2, b3, b4, aD, c, b5, aE, b6 int32
	var aF, b7, b8, l, aG, aH, b9, v, ca, aI, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, z, cm, aJ, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, A, n, aK, cy, cz, cA, aL, aM, aN, aO, aP, aQ, aR int32
	var o, cB, aS, cC, aT, cD, cE, p, aU, cF, B, cG, cH, cI, aa, I int32
	var aV, aW, ab, cJ, cK, cL, aX, cM, cN, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, ac, a6, a7, a8, a9, ba, bb, bc, w, C, bd, cO, e, f, J int32
	var be, bf, q, x, K, bg, bh, L, bi, bj, bk, ad, N, O, bl, bm int32
	var r, P, bn, bo, bp, D int32
	var cP int64
	_, _ = bw, bB
	ae = 0
	bq = m.G0
	b = bq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	br = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == ae {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, G+94797, b)
	a = m.M
a:
	bp = m.G1
	Fn5134(m, bp+77223, 1077, bp+2003)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
p:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if an == 0 {
		goto y
	}
	bF = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	t = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if t != 0 {
		goto A
	}
	bH = m.G4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn5124(m, y, bI)
	a = m.M
	if bJ != 0 {
		goto B
	}
	aD = 1079
C:
	Fn5125(m, y, j, i, k)
	a = m.M
	e = 0
	f = aD
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		q = e
		x = f
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		q = e
		x = f
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		q = e
		x = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = e
	x = f
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bk = m.G1
	Fn5134(m, bk+77223, x, bk+2003)
	a = m.M
	ad = 0
	if q == ad {
		r = ad
		goto i
	}
	N = ad
	O = q
D:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		r = N
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	if bm != 0 {
		r = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	r = N
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		D = r
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		D = r
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = r
	goto f
E:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
G:
	bC = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	i = h
	j = V
	k = bC
	goto p
H:
	if g == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(y)+92))
	T = bx
I:
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	if h == 0 {
		goto J
	}
	by = m.G5
	if h != by {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ah != 0 {
		T = ah
		goto I
	}
	U = 0
	i = U
	j = U
	k = U
	goto p
n:
	if l2 != 1 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	d = F
	goto j
o:
	S = 0
	bs = m.G1
	bt = Fn5294(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bs+77959, S)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt < S {
		goto H
	}
	if l2 != 0 {
		d = g
		goto j
	}
	if g != 0 {
		d = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, E+94797, b+32)
	a = m.M
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto o
y:
	bG = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	t = bG
	goto z
d:
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[19])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto M
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	l = b7
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	if l != 0 {
		goto O
	}
	e = c
	f = 1085
	goto b
B:
	W = m.G1
	Fn5134(m, W+77223, 1079, W+2003)
	a = m.M
	Fn5345(m, y, b+108, b+104, b+100)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, u, b+96, b+92, b+88)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if av == 0 {
		goto P
	}
	bL = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	X = bL
Q:
	if X != 0 {
		goto R
	}
	bN = m.G4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn5124(m, u, bO)
	a = m.M
	if bP == 0 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aw
	if H == aw {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[21])))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		aA = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21])))
	aA = bS
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5125(m, u, bT, bU, bV)
	a = m.M
	aB = aA
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5093(m, bZ)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5093(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5093(m, b1)
	a = m.M
	Fn5125(m, y, j, i, k)
	a = m.M
	c = aB
	goto d
A:
	if j == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if k == 0 {
		c = t
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		c = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		c = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = t
	goto d
P:
	bM = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	X = bM
	goto Q
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5125(m, u, b2, b3, b4)
	a = m.M
	aD = 1082
	goto C
R:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn5093(m, bW)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5093(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5093(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aB = X
	goto U
M:
	b8 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	l = b8
	goto N
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b9 = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == b9 {
		goto V
	}
	ca = m.G20
	if v != ca {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	o = c
Y:
	cB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[19])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aT == 0 {
		goto Z
	}
	cD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	p = cD
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aU = 1086
	if p == 0 {
		e = c
		f = aU
		goto b
	}
	cF = m.G1
	B = m.Env.PyObject_Repr(m, p)
	a = m.M
	if B != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
ac:
	q = c
	x = 1086
	goto c
e:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	N = cO
	O = c
	goto D
r:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	w = ba
	C = bc
	goto e
V:
	cm = m.G20
	if v != cm {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = c
af:
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = 25
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = Fn5348(m, b+64, 3, cA+aL, aM<<(uint(aL)%32)>>31+int32(uint32(aM)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	if aN != 0 {
		goto ag
	}
	q = c
	x = 1088
	goto c
W:
	cb = m.G34
	if v != cb {
		goto ah
	}
	cc = m.G34
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = ce
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	if z != 0 {
		o = z
		goto Y
	}
	e = c
	f = 1086
	goto b
ah:
	cf = m.G33
	if v == cf {
		cg = m.G33
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		z = ci
		goto s
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[24])))
	cl = m.Env.PyObject_Format(m, c, ck)
	a = m.M
	z = cl
	goto s
ad:
	cn = m.G34
	if v != cn {
		goto ai
	}
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = cq
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A != 0 {
		n = A
		goto af
	}
	e = c
	f = 1088
	goto b
ai:
	cr = m.G33
	if v == cr {
		cs = m.G33
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = cu
		goto t
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	A = cx
	goto t
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aO <= 1073741823) {
		w = b + 108
		C = b + 104
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	aQ = b + 108
	aR = b + 104
	if aP != 0 {
		w = aQ
		C = aR
		goto e
	}
	ba = aQ
	bb = n
	bc = aR
	goto r
Z:
	cE = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	p = cE
	goto aa
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cI = m.G20
	if cH != cI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	I = B
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	ab = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aX = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aY = 25
	aZ = 31
	a0 = 2
	a1 = 7
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a3 = Fn5348(m, b+64, 5, cM+cN+35, aX<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(aX)>>(uint(a0)%32))&a1|(a2<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(a2)>>(uint(a0)%32))&a1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	if a3 == 0 {
		e = c
		f = aU
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 <= 1073741823 {
		goto al
	}
	w = b + 104
	C = b + 108
	goto e
aj:
	aa = Fn5356(m, B, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	if aa == 0 {
		goto ac
	}
	I = aa
	goto ak
al:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7
	a8 = b + 104
	a9 = b + 108
	if a7 != 0 {
		w = a8
		C = a9
		goto e
	}
	ba = a8
	bb = ac
	bc = a9
	goto r
}
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, c, ai, bh, D, aj, K, ak, L, al, N, bi, bj, O, am, P int32
	var an, E, bk, bl, bm, Q, bn, bo, ao, R, S, ap, bp, aq, ar, T int32
	var p, q, bq, br, bs, bt, as, b, at, r, bu, u, bv, bw, U, bx int32
	var by, bz, bA, au, g, bB, bC, bD, bE, bF, V, av, aw, ax, ay, bG int32
	var v, bH, bI, W, bJ, bK, bL, bM, az, h, bN, bO, bP, bQ, bR, X int32
	var aA, aB, aC, aD, bS, w, bT, bU, Y, bV, bW, bX, bY, aE, i, bZ int32
	var b0, b1, b2, b3, Z, aF, aG, aH, aI, b4, x, b5, b6, aa, b7, b8 int32
	var b9, ca, aJ, j, cb, cc, cd, ce, cf, ab, aK, aL, aM, aN, cg, y int32
	var ch, ci, ac, cj, ck, cl, aO, k, cm, cn, co, cp, cq, ad, aP, aQ int32
	var aR, cr, z, aS, aT, F, cs, ct, aU, aV, cu, aW, cv, aX, cw, cx int32
	var l, ae, cy, aY, cz, aZ, cA, cB, n, a0, a1, cC, cD, cE, a2, cF int32
	var cG, A, a3, a4, af, ag, d, e, f, a5, ah, a6, s, t, a7, a8 int32
	var o, G, a9, ba, B, H, cH, cI, cJ, I, bb, bc, J, bd, be, bf int32
	var C int32
	var cK int64
	_, _ = bm, cJ
	bg = m.G0
	c = bg - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	cK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto s
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 76770
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 24961
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, E+94797, c)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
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
	bf = m.G1
	Fn5134(m, bf+76695, 1114, bf+2003)
	a = m.M
	C = 0
f:
	m.G0 = c + 80
	return C
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if I == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 76770
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 24961
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, H+94797, c+32)
	a = m.M
	goto d
P:
	B = p + 2
	goto c
Q:
	B = p + 3
	goto c
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
R:
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bu = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	bv = m.G5
	if u != bv {
		goto S
	}
	bw = m.G5
	if b != bw {
		goto h
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[29])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto T
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, r, aW)
	a = m.M
	l = cw
U:
	ae = 1120
	if l != 0 {
		goto V
	}
	af = 0
	ag = ae
t:
	d = af
	e = 0
	f = ag
b:
	Fn5093(m, e)
	a = m.M
	Fn5093(m, d)
	a = m.M
	a5 = m.G1
	Fn5134(m, a5+76695, f, a5+2003)
	a = m.M
	ah = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a6 == ah {
		o = ah
		goto m
	}
	s = a6
	t = ah
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		o = t
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		o = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		C = o
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		C = o
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		C = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	C = o
	goto f
u:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto W
	}
	R = l2
	S = c + 72 + l2<<2
	ap = ao
X:
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if bp == 0 {
		B = R
		goto c
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto X
	}
	T = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = T
	q = c + 72 + T<<2
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if bq == 0 {
		B = p
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if br != 0 {
		goto Z
	}
	B = p + 1
	goto c
M:
	Q = 0
	bn = m.G1
	bo = Fn5294(m, l3, aj, c+56, Q, c+72, l2, D, bn+76770, Q)
	a = m.M
	if bo < Q {
		goto d
	}
	goto u
r:
	if l2 != 2 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	N = 0
	bi = m.G1
	bj = Fn5294(m, l3, aj, c+56, N, c+72, l2, D, bi+76770, N)
	a = m.M
	if bj < N {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto s
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bs == 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bt == 0 {
		goto Q
	}
	as = p + 4
	if as != 2 {
		p = as
		q = q + 16
		goto Y
	}
	goto g
v:
	if ay == 0 {
		goto a
	}
	bG = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[18])))
	bH = m.G5
	if v != bH {
		goto ae
	}
	bI = m.G5
	if b == bI {
		goto a
	}
o:
	az = 1117
	h = m.Env.PyObject_RichCompare(m, b, v, int32(3))
	a = m.M
	if h != 0 {
		goto af
	}
	d = 0
	e = b
	f = az
	goto b
h:
	au = 1117
	g = m.Env.PyObject_RichCompare(m, b, u, int32(3))
	a = m.M
	if g != 0 {
		goto ag
	}
	d = 0
	e = b
	f = au
	goto b
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G33
	if U == bx {
		goto h
	}
	by = m.G34
	if U != by {
		goto ah
	}
	if b == u {
		goto a
	}
	goto h
ah:
	bz = m.G20
	if U != bz {
		goto h
	}
	if b == u {
		goto a
	}
	bA = m.Env.PyUnicode_Equal(m, b, u)
	a = m.M
	ay = base.B2i32(bA == 0)
	goto v
ag:
	bB = m.G12
	if g == bB {
		goto w
	}
	bC = m.G11
	if g == bC {
		goto w
	}
	bD = m.G5
	if g != bD {
		goto ai
	}
w:
	bE = m.G12
	V = base.B2i32(g == bE)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ax = 0
	if V < ax {
		d = ax
		e = b
		f = au
		goto b
	}
	ay = V
	goto v
ai:
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bF
	goto aj
y:
	if aD == 0 {
		goto a
	}
	bS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[30])))
	bT = m.G5
	if w != bT {
		goto ak
	}
	bU = m.G5
	if b == bU {
		goto a
	}
p:
	aE = 1117
	i = m.Env.PyObject_RichCompare(m, b, w, int32(3))
	a = m.M
	if i != 0 {
		goto al
	}
	d = 0
	e = b
	f = aE
	goto b
ae:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = m.G33
	if W == bJ {
		goto o
	}
	bK = m.G34
	if W != bK {
		goto am
	}
	if b == v {
		goto a
	}
	goto o
am:
	bL = m.G20
	if W != bL {
		goto o
	}
	if b == v {
		goto a
	}
	bM = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aD = base.B2i32(bM == 0)
	goto y
af:
	bN = m.G12
	if h == bN {
		goto z
	}
	bO = m.G11
	if h == bO {
		goto z
	}
	bP = m.G5
	if h != bP {
		goto an
	}
z:
	bQ = m.G12
	X = base.B2i32(h == bQ)
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aC = 0
	if X < aC {
		d = aC
		e = b
		f = az
		goto b
	}
	aD = X
	goto y
an:
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	X = bR
	goto ao
B:
	if aI == 0 {
		goto a
	}
	b4 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[31])))
	b5 = m.G5
	if x != b5 {
		goto ap
	}
	b6 = m.G5
	if b == b6 {
		goto a
	}
q:
	aJ = 1117
	j = m.Env.PyObject_RichCompare(m, b, x, int32(3))
	a = m.M
	if j != 0 {
		goto aq
	}
	d = 0
	e = b
	f = aJ
	goto b
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G33
	if Y == bV {
		goto p
	}
	bW = m.G34
	if Y != bW {
		goto ar
	}
	if b == w {
		goto a
	}
	goto p
ar:
	bX = m.G20
	if Y != bX {
		goto p
	}
	if b == w {
		goto a
	}
	bY = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	aI = base.B2i32(bY == 0)
	goto B
al:
	bZ = m.G12
	if i == bZ {
		goto C
	}
	b0 = m.G11
	if i == b0 {
		goto C
	}
	b1 = m.G5
	if i != b1 {
		goto as
	}
C:
	b2 = m.G12
	Z = base.B2i32(i == b2)
at:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aH = 0
	if Z < aH {
		d = aH
		e = b
		f = aE
		goto b
	}
	aI = Z
	goto B
as:
	b3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Z = b3
	goto at
E:
	if aN == 0 {
		goto a
	}
	cg = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[32])))
	ch = m.G5
	if y != ch {
		goto au
	}
	ci = m.G5
	if b != ci {
		goto i
	}
	z = 0
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if z == 0 {
		goto l
	}
	F = 0
	cs = m.G4
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn5167(m, ct, F, F, F)
	a = m.M
	af = F
	ag = 1119
	goto t
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G33
	if aa == b7 {
		goto q
	}
	b8 = m.G34
	if aa != b8 {
		goto av
	}
	if b == x {
		goto a
	}
	goto q
av:
	b9 = m.G20
	if aa != b9 {
		goto q
	}
	if b == x {
		goto a
	}
	ca = m.Env.PyUnicode_Equal(m, b, x)
	a = m.M
	aN = base.B2i32(ca == 0)
	goto E
aq:
	cb = m.G12
	if j == cb {
		goto G
	}
	cc = m.G11
	if j == cc {
		goto G
	}
	cd = m.G5
	if j != cd {
		goto aw
	}
G:
	ce = m.G12
	ab = base.B2i32(j == ce)
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	aM = 0
	if ab < aM {
		d = aM
		e = b
		f = aJ
		goto b
	}
	aN = ab
	goto E
aw:
	cf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = cf
	goto ax
ay:
	cr = m.Env.PyUnicode_Equal(m, b, y)
	a = m.M
	z = base.B2i32(cr == 0)
	goto j
i:
	aO = 1117
	k = m.Env.PyObject_RichCompare(m, b, y, int32(3))
	a = m.M
	if k != 0 {
		goto az
	}
	d = 0
	e = b
	f = aO
	goto b
au:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = m.G33
	if ac == cj {
		goto i
	}
	ck = m.G34
	if ac != ck {
		goto aA
	}
	if b != y {
		goto i
	}
	z = 0
	goto j
aA:
	cl = m.G20
	if ac != cl {
		goto i
	}
	if b != y {
		goto ay
	}
	z = 0
	goto j
az:
	cm = m.G12
	if k == cm {
		goto I
	}
	cn = m.G11
	if k == cn {
		goto I
	}
	co = m.G5
	if k != co {
		goto aB
	}
I:
	cp = m.G12
	ad = base.B2i32(k == cp)
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aR = 0
	if aR <= ad {
		z = ad
		goto j
	}
	d = aR
	e = b
	f = aO
	goto b
aB:
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ad = cq
	goto aC
T:
	cx = m.Env.PyObject_GetAttr(m, r, aW)
	a = m.M
	l = cx
	goto U
V:
	cy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aZ == 0 {
		goto aD
	}
	cA = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l, aY)
	a = m.M
	n = cA
aE:
	if n != 0 {
		goto aF
	}
	d = 0
	e = l
	f = ae
	goto b
aD:
	cB = m.Env.PyObject_GetAttr(m, l, aY)
	a = m.M
	n = cB
	goto aE
aF:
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
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if a2 == 0 {
		goto L
	}
	cF = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, n, b)
	a = m.M
	A = cF
aG:
	if A == 0 {
		af = n
		ag = ae
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		s = r
		t = A
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		s = r
		t = A
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = r
	t = A
	goto n
L:
	cG = m.Env.PyObject_GetAttr(m, n, b)
	a = m.M
	A = cG
	goto aG
}
func Fn6445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bB, b, bC, K, L, aa, N, bD, bE, k, t, bF, bG, bH, u int32
	var ab, c, O, l, bI, bJ, bK, v, bL, bM, bN, ac, ad, ae, af, ag int32
	var w, P, bO, bP, bQ, ah, ai, bR, bS, d, aj, ak, al, am, bT, bU int32
	var x, an, Q, ao, ap, aq, ar, as, bV, at, bW, au, bX, bY, e, bZ int32
	var b0, b1, b2, av, aw, ax, ay, az, aA, b3, b4, y, aB, aC, aD, aE int32
	var b5, aF, b6, b7, aG, n, aH, g, R, b8, aI, aJ, S, aK, p, aL int32
	var T, aM, h, i, U, b9, aN, ca, aO, cb, cc, f, aP, cd, ce, cf int32
	var cg, aQ, aR, aS, aT, aU, V, ch, ci, z, aV, aW, aX, aY, aZ, A int32
	var a0, a1, a2, a3, a4, a5, o, B, C, cj, ck, D, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, W, X, be, E, bf, bg, bh, bi, bj, bk, F, bl int32
	var bm, bn, G, bo, bp, bq, H, br, bs, q, r, bt, bu, bv, bw, j int32
	var bx, Y, by, I, J, bz, bA, s int32
	var cl int64
	_, _, _ = bH, bN, ck
	Z = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bC = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == Z {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 54467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+94797, b)
	a = m.M
b:
	aG = m.G1
	Fn6298(m, aG+54402, 454, aG+1266)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
w:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		s = J
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		s = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto c
a:
	bx = m.G1
	Fn6298(m, bx+54402, j, bx+1266)
	a = m.M
	Y = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if by == Y {
		s = Y
		goto c
	}
	I = by
	J = Y
	goto w
x:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	j = bw
	goto a
y:
	if q == 0 {
		j = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		j = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		j = r
		goto a
	}
	bv = q
	bw = r
	goto x
f:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)+92))
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	if g == R {
		goto N
	}
	b8 = m.G5
	if g != b8 {
		goto O
	}
N:
	if g == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aM = 0
	h = aM
	i = aM
	U = R
P:
	Fn6399(m, n, b+76, b+72, b+68)
	a = m.M
	b9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aO == 0 {
		goto Q
	}
	cb = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = cb
R:
	aP = 458
	if f != 0 {
		goto S
	}
	W = 0
	X = aP
z:
	be = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = U
	if E == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == bn {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == bq {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	q = W
	r = X
	goto y
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	af = b + 60
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	if P != bO {
		goto V
	}
	ah = 24
W:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto A
	}
	bR = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	d = bR
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if d == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
Y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto n
	}
	Q = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		ap = Q
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao
Z:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto C
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	bV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if au == 0 {
		goto aa
	}
	bX = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bX
ab:
	if e != 0 {
		goto ac
	}
	j = 458
	goto a
ad:
	if k == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto T
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+45664)
	a = m.M
	goto f
u:
	if l2 != 1 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto o
v:
	N = 0
	bD = m.G1
	bE = Fn6398(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, bD+54467, N)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < N {
		goto ad
	}
	if l2 != 0 {
		c = k
		goto o
	}
	if k != 0 {
		c = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, t+94797, b+32)
	a = m.M
	goto b
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto v
A:
	bS = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto X
V:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if bP&8 == 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ah = bQ
	goto W
aa:
	bY = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bY
	goto ab
ac:
	bZ = m.G12
	if e == bZ {
		goto D
	}
	b0 = m.G11
	if e == b0 {
		goto D
	}
	b1 = m.G5
	if e != b1 {
		goto ag
	}
D:
	b2 = m.G12
	aw = base.B2i32(e == b2)
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto E
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if aw == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ai:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if y != 0 {
		goto aj
	}
	j = 459
	goto a
ag:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= av {
		aw = av
		goto ah
	}
	q = e
	r = 458
	goto y
d:
	b5 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aF {
		goto ak
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aF + 1
ak:
	b7 = m.G5
	I = c
	J = b7
	goto w
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
O:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
al:
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p != 0 {
		goto am
	}
	T = 0
G:
	h = T
	i = S
	U = g
	goto P
am:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		T = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	T = p
	goto G
Q:
	cc = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = cc
	goto R
S:
	cd = m.G12
	if f == cd {
		goto H
	}
	ce = m.G11
	if f == ce {
		goto H
	}
	cf = m.G5
	if f != cf {
		goto an
	}
H:
	cg = m.G12
	aR = base.B2i32(f == cg)
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto I
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if aR == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ap:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), V)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if z != 0 {
		goto aq
	}
	W = V
	X = 459
	goto z
an:
	aQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aQ < 0 {
		W = f
		X = aP
		goto z
	}
	aR = aQ
	goto ao
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	if A == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cj == o {
		goto K
	}
	ck = m.Env.PyException_SetTraceback(m, C, o)
	a = m.M
K:
	D = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = C
	if D == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ba = 456
	if o == 0 {
		j = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		j = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = 456
	if bc != 0 {
		j = bd
		goto a
	}
	bv = o
	bw = bd
	goto x
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn6819(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, d, bB, ac, bC, bD, bE, ad, ae, z, K, af, ag, ah, ai, aj int32
	var ak, L, bF, bG, bH, bI, N, al, O, am, bJ, an, P, bK, ao, bL int32
	var ap, aq, ar, as, Q, at, au, R, A, S, T, av, bM, aw, ax, B int32
	var bN, C, bO, ay, az, aA, aB, U, aC, V, bP, bQ, bR, aD, bS, aE int32
	var x, aF, aG, aH, aI, bT, bU, aJ, bV, bW, bX, bY, W, bZ, b0, b1 int32
	var b2, X, b3, b4, aK, b5, b6, l, Y, b7, b8, Z, b9, n, ca, cb int32
	var s, aL, cc, aM, u, aN, aO, cd, ce, cf, aP, aQ, aR, aS, p, cg int32
	var ch, v, aT, ci, cj, ck, aU, aV, e, y, cl, cm, q, aW, aX, aY int32
	var cn, aZ, co, a0, cp, cq, f, a1, a2, D, cr, a3, cs, ct, g, E int32
	var cu, cv, cw, cx, r, cy, cz, cA, cB, a4, cC, cD, a5, a6, a7, a8 int32
	var cE, cF, t, cG, a9, cH, cI, cJ, ba, bb, bc, bd, be, bf, bg, bh int32
	var w, bi, bj, cK, cL, cM, bk, bl, F, G, H, I, o, h, i, j int32
	var k, bm, bn, bo, bp, bq, br, bs, bt, bu, b, c, cN, bv, cO, cP int32
	var aa, bw, J, cQ, bx, by, cR, cS, cT, cU, cV, cW, bz, ab int32
	_, _, _ = bJ, cy, cG
	bA = m.G0
	d = bA - 256
	m.G0 = d
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40])))
	if ac == 0 {
		goto u
	}
	if ac != l0 {
		goto v
	}
	ab = 0
h:
	m.G0 = d + 256
	return ab
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
w:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41]))) = z
	K = 0
	if z != 0 {
		goto x
	}
	b = K
	c = 1
a:
	cN = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[40])))
	if bv == 0 {
		goto y
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[41])))
	if b^1|base.B2i32(cP == 0) != 0 {
		J = bv
		goto z
	}
	aa = m.G1
	Fn6829(m, aa+66753, c, aa+3327)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	if bw == 0 {
		goto b
	}
	J = bw
z:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[40]))) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[40])))
	if cW != 0 {
		goto A
	}
	bz = -1
B:
	ab = bz
	goto h
v:
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+93927)
	a = m.M
	ab = -1
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
C:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[42]))) = ah
	if ah == 0 {
		b = K
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43]))) = aj
	if aj == 0 {
		b = K
		c = 1
		goto a
	}
	ak = 0
	L = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	bH = m.Env.PyObject_SetAttrString(m, bF, L+76223, bG)
	a = m.M
	if !(ak <= bH) {
		b = ak
		c = 1
		goto a
	}
	bI = m.G7
	N = *(*int32)(unsafe.Add(a, uint32(bI)))
	if N&-65536 == 51314688 {
		goto D
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(N) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(N)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 66758
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O + 49329
	am = d + 48
	bJ = m.Env.PyOS_snprintf(m, am, int32(200), O+66380, d+al)
	a = m.M
	an = 1
	P = 0
	bK = m.Env.PyErr_WarnEx(m, P, am, an)
	a = m.M
	if bK < P {
		b = P
		c = an
		goto a
	}
D:
	ao = 0
	bL = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+95378, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	Q = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+95378, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46]))) = au
	if au == Q {
		b = Q
		c = 1
		goto a
	}
	R = 0
	A = R
	S = R
	T = R
E:
	av = m.G1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av+370544+A))))
	aw = bM & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+370688+S, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	if B == ax {
		C = B
		goto i
	}
	if uint32(T) < 5 {
		C = B
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = bN
i:
	if C != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+370688+ay, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47]))) = aB
	U = 0
	aC = 1
	if aB == U {
		b = U
		c = aC
		goto a
	}
	V = 88
H:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+888196+V)))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		b = U
		c = aC
		goto a
	}
	aD = V + 4
	if aD != 224 {
		V = aD
		goto H
	}
	bS = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	aE = 1
	x = m.Env.PyTuple_Pack(m, aE, d)
	a = m.M
	if x == 0 {
		goto I
	}
	aF = m.G1
	aG = Fn6820(m, 0, aF+736528, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		aJ = aG
		goto J
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[48])))
	aJ = bU
J:
	if aJ != 0 {
		goto j
	}
I:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto j
	}
	b = 1
	c = aE
	goto a
F:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+888196+A+88))) = C
	ay = S + aw
	az = T + 1
	if az != 33 {
		A = A + 4
		S = ay
		T = az
		goto E
	}
	goto G
j:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		goto c
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[49])))
	if bY == 0 {
		goto L
	}
	W = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[51])))
	b2 = m.Env.PyObject_SetAttr(m, bZ, b0, b1)
	a = m.M
	if b2 < 0 {
		goto c
	}
L:
	X = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if X == 0 {
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyDict_GetItemString(m, X, b3+66758)
	a = m.M
	if b4 != 0 {
		goto M
	}
	aK = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[40])))
	b6 = m.Env.PyDict_SetItemString(m, X, aK+66758, b5)
	a = m.M
	if b6 < 0 {
		goto c
	}
M:
	l = m.G1
	Y = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55]))) = l + 888412
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))) = l + 888396
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = l + 888392
	b7 = Fn6821(m)
	a = m.M
	if b7 < 0 {
		goto c
	}
	b8 = Fn6822(m)
	a = m.M
	if b8 < 0 {
		goto c
	}
	Z = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b9
	n = 1
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	s = Fn6823(m, ca, d+48, n, cb, n)
	a = m.M
	if s != 0 {
		goto N
	}
	b = n
	c = 2
	goto a
c:
	bu = 1
	b = bu
	c = bu
	goto a
N:
	aL = 2
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[58])))
	u = Fn6824(m, s, aM)
	a = m.M
	if u != 0 {
		goto O
	}
	aN = 0
	F = s
	G = aL
	H = aN
	I = aN
e:
	o = F
	h = G
	i = H
	j = I
	k = 0
d:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if i == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if k == 0 {
		b = n
		c = h
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		b = n
		c = h
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		b = n
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = n
	c = h
	goto a
O:
	aO = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[41])))
	cf = m.Env.PyDict_SetItem(m, ce, aM, u)
	a = m.M
	if cf < aO {
		F = s
		G = aL
		H = u
		I = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	p = 0
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[61])))
	v = Fn6823(m, ch, p, p, p, p)
	a = m.M
	if v == 0 {
		b = n
		c = 3
		goto a
	}
	aT = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41])))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[61])))
	ck = m.Env.PyDict_SetItem(m, ci, cj, v)
	a = m.M
	if 0 <= ck {
		goto P
	}
	aW = v
	aX = 3
Q:
	aY = 0
	o = aW
	h = aX
	i = aY
	j = aY
	k = p
	goto d
R:
	cn = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[62])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a0 == 0 {
		goto S
	}
	cp = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, q, aZ)
	a = m.M
	f = cp
T:
	if f != 0 {
		goto U
	}
	o = e
	h = y
	i = q
	j = 0
	k = p
	goto d
P:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		b = n
		c = 6
		goto a
	}
	y = 6
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	q = Fn6825(m, cm)
	a = m.M
	if q != 0 {
		goto R
	}
	aW = e
	aX = y
	goto Q
S:
	cq = m.Env.PyObject_GetAttr(m, q, aZ)
	a = m.M
	f = cq
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	D = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	g = Fn6826(m, f, cr, a3, a3, e, cs, ct)
	a = m.M
	if g == 0 {
		o = e
		h = y
		i = 0
		j = f
		k = p
		goto d
	}
	E = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	r = Fn6827(m, cu, cv, cw, cx)
	a = m.M
	if r == 0 {
		o = e
		h = 10
		i = g
		j = f
		k = p
		goto d
	}
	cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G9
	cB = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[68])))
	if cz != cA {
		goto V
	}
	cC = m.Env.PyDict_SetItem(m, g, a4, r)
	a = m.M
	a5 = cC
W:
	if 0 <= a5 {
		goto X
	}
	o = e
	h = 10
	i = g
	j = f
	k = r
	goto d
V:
	cD = m.Env.PyObject_SetItem(m, g, a4, r)
	a = m.M
	a5 = cD
	goto W
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[63])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	t = Fn6828(m, f, cE, cF, g, e)
	a = m.M
	if t == 0 {
		F = e
		G = y
		H = g
		I = f
		goto e
	}
	cG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	a9 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[41])))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[63])))
	cJ = m.Env.PyDict_SetItem(m, cH, cI, t)
	a = m.M
	if cJ < 0 {
		o = e
		h = y
		i = g
		j = f
		k = t
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto c
	}
	bi = 0
	bj = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[41])))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	cM = m.Env.PyDict_SetItem(m, cK, cL, w)
	a = m.M
	if !(bi <= cM) {
		F = w
		G = 1
		H = bi
		I = 0
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
y:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto b
	}
	cS = m.G1
	cT = m.G3
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+66753)
	a = m.M
	goto b
A:
	bz = 0
	goto B
}
func Fn6961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, P, aR, t, Q, D, R, E, S, aS, aT, F, T, G, U int32
	var u, aU, aV, aW, aX, aY, V, H, I, W, aZ, X, Y, J, j, k int32
	var a0, a1, a2, a3, Z, a4, aa, a5, c, a6, ab, a7, a8, d, a9, ac int32
	var ba, ad, bb, bc, f, ae, af, ag, bd, K, be, q, ah, ai, bf, bg int32
	var bh, aj, e, bi, ak, bj, al, bk, bl, l, am, an, ao, ap, aq, ar int32
	var bm, bn, h, as, bo, bp, n, at, au, bq, br, bs, av, aw, v, ax int32
	var ay, az, aA, w, L, N, aB, aC, x, y, aD, aE, g, aF, O, aG int32
	var o, p, aH, aI, i, z, aJ, aK, r, A, bt, bu, bv, B, aL, aM int32
	var C, aN, aO, aP, s int32
	var bw int64
	_, _ = aW, bv
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 15813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+94797, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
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
g:
	aP = m.G1
	Fn6886(m, aP+15786, 230, aP+3352)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 15813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, A+94797, b+32)
	a = m.M
	goto c
C:
	r = j + 2
	goto b
D:
	r = j + 3
	goto b
f:
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == 0 {
		goto E
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
F:
	if d != 0 {
		goto G
	}
	g = 237
a:
	aF = m.G1
	Fn6886(m, aF+15786, g, aF+3352)
	a = m.M
	O = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == O {
		i = O
		goto h
	}
	o = O
	p = aG
i:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		i = o
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = i
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		s = i
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = i
	goto e
l:
	V = (2 - l2) & 3
	if V == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 72 + l2<<2
	W = V
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aZ == 0 {
		r = H
		goto b
	}
	X = H + 1
	Y = W + -1
	if Y != 0 {
		H = X
		I = I + 4
		W = Y
		goto I
	}
	J = X
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = J
	k = b + 72 + J<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a0 == 0 {
		r = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a1 != 0 {
		goto K
	}
	r = j + 1
	goto b
z:
	aX = m.G1
	aY = Fn6942(m, l3, Q, b+56, b+72, l2, t, aX+15813)
	a = m.M
	if aY < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aS = m.G1
	aT = Fn6942(m, l3, Q, b+56, b+72, l2, t, aS+15813)
	a = m.M
	if aT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a2 == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a3 == 0 {
		goto D
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto J
	}
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto F
G:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[73])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto P
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
Q:
	if f == 0 {
		v = d
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ag = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if q == 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	e = q
o:
	bi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[72])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if al == 0 {
		goto S
	}
	bk = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	l = bk
T:
	if l == 0 {
		v = e
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if f != l {
		goto U
	}
	bm = m.G67
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Fn6953(m, bn)
	a = m.M
	g = 238
	goto a
P:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto Q
s:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		g = y
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = y
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if L == 0 {
		g = N
		goto a
	}
	x = L
	y = N
	goto s
v:
	w = f
	L = 0
	N = aA
	goto t
w:
	aA = 237
	goto v
m:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	az = 237
	if f == 0 {
		g = az
		goto a
	}
	aA = az
	goto v
R:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto V
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ai, bg)
	a = m.M
	if bh == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aj = Fn6903(m, K)
	a = m.M
	if aj == 0 {
		goto w
	}
	e = aj
	goto o
S:
	bl = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	l = bl
	goto T
U:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		g = 239
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if n == 0 {
		x = h
		y = 239
		goto s
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	bs = m.Env.PyDict_SetItem(m, h, br, n)
	a = m.M
	if !(0 <= bs) {
		w = n
		L = h
		N = 239
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		o = h
		p = c
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		o = h
		p = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = h
	p = c
	goto i
}
func Fn7214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bK, b, bL, O, P, ag, Q, bM, bN, n, F, bO, bP, bQ, G int32
	var ah, k, ai, bR, R, bS, u, aj, H, bT, bU, bV, ak, al, am, bW int32
	var bX, bY, an, i, bZ, ao, b0, ap, b1, b2, r, aq, b3, b4, S, T int32
	var ar, as, at, au, v, s, av, aw, ax, w, ay, az, aA, aB, aC, aD int32
	var b5, aE, b6, aF, b7, b8, c, I, b9, ca, cb, cc, aG, aH, aI, o int32
	var aJ, cd, U, aK, ce, cf, aL, J, aM, aN, V, e, aO, cg, ch, aP int32
	var x, aQ, W, aR, aS, aT, ci, aU, aV, K, X, cj, ck, cl, aW, aX int32
	var cm, cn, f, aY, aZ, a0, co, Y, cp, y, a1, a2, cq, cr, cs, a3 int32
	var a4, a5, Z, a6, a7, j, ct, a8, cu, a9, cv, cw, d, ba, bb, bc int32
	var cx, bd, cy, z, cz, cA, cB, cC, cD, be, cE, cF, aa, ab, bf, bg int32
	var bh, bi, t, A, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, g, h, by, ac, L, bz, ad, bA, bB, bC, ae, B, C int32
	var D, bD, bE, p, q, bF, bG, l, N, bH, bI, bJ, E int32
	var cG int64
	_, _, _, _ = bQ, bV, cy, cD
	af = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bL = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	if l3 == af {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 95378
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+94797, b+16)
	a = m.M
b:
	bJ = m.G1
	Fn7008(m, bJ+65993, 218, bJ+4278)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		E = l
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		E = l
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		E = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto d
e:
	if p == 0 {
		l = q
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		l = q
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	goto c
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		p = B
		q = C
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		p = B
		q = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = B
	q = C
	goto e
q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bC = m.G1
	Fn7008(m, bC+65993, bz, bC+4278)
	a = m.M
	ae = 0
	if ad == ae {
		p = ac
		q = ae
		goto e
	}
	B = ac
	C = ae
	D = ad
	goto g
a:
	by = m.G1
	Fn7008(m, by+65993, h, by+4278)
	a = m.M
	B = g
	C = 0
	D = w
	goto g
s:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	g = bv
	h = bx
	goto a
h:
	ct = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[81])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a9 == 0 {
		goto H
	}
	cv = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	d = cv
I:
	if d != 0 {
		goto J
	}
	ac = f
	L = j
	bz = 225
	ad = w
	goto q
i:
	a7 = m.G1
	Fn7008(m, a7+65993, 223, a7+4278)
	a = m.M
	l = 0
	goto c
j:
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[80])))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ap == 0 {
		goto K
	}
	b1 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	r = b1
L:
	if r != 0 {
		goto M
	}
	aq = 0
	ac = aq
	L = i
	bz = 223
	ad = aq
	goto q
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto O
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, am, bX)
	a = m.M
	if bY == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	an = Fn7015(m, R)
	a = m.M
	if an == 0 {
		goto i
	}
	i = an
	goto j
P:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	ai = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[79])))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bR, R, bS)
	a = m.M
	if u == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		i = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	i = u
	goto j
o:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	k = G
	goto k
p:
	Q = 0
	bM = m.G1
	bN = Fn7196(m, l3, l1+l2<<2, b+80, Q, b+76, l2, O, bM+66062, Q)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bN < Q {
		goto P
	}
	if l2 != 0 {
		k = n
		goto k
	}
	if n != 0 {
		k = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 95378
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+94797, b+48)
	a = m.M
	goto b
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto p
K:
	b2 = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	r = b2
	goto L
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G21
	if b3 == b4 {
		goto S
	}
	v = i
	s = 0
	av = b + 84
	aw = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ax = 0
	w = Fn7000(m, v, av, aw, ax)
	a = m.M
	if s == ax {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto i
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[82])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto U
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	c = b7
V:
	I = 224
	if c != 0 {
		goto W
	}
	g = 0
	h = I
	goto a
S:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
Y:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	v = S
	s = T
	av = b + 80
	aw = 2
	goto T
U:
	b8 = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	c = b8
	goto V
W:
	b9 = m.G12
	if c == b9 {
		goto w
	}
	ca = m.G11
	if c == ca {
		goto w
	}
	cb = m.G5
	if c != cb {
		goto Z
	}
w:
	cc = m.G12
	aI = base.B2i32(c == cc)
aa:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 0 {
		goto ab
	}
	if 1073741823 < o {
		goto x
	}
	aJ = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	cd = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		e = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
	J = cf
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		e = J
		goto f
	}
	aN = aM + 1
	V = J
ad:
	*(*int32)(unsafe.Add(a, uint32(V))) = aN
	e = V
f:
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aP = 0
	x = m.Env.PyObject_VectorcallMethod(m, ch, b+80, int32(-2147483646), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto m
	}
	W = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		aS = W
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR
ae:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if x == 0 {
		g = aP
		h = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = b + 84
	aV = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	if X != cj {
		goto af
	}
	aW = 24
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(K+aW)))
	if aX == 0 {
		goto y
	}
	cm = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aU, -2147483646, 0)
	a = m.M
	f = cm
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if f != 0 {
		goto ai
	}
	g = 0
	h = I
	goto a
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		g = aG
		h = I
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	Z = 0
	a6 = 224
	if a5 == Z {
		bv = Z
		bw = c
		bx = a6
		goto s
	}
	g = Z
	h = a6
	goto a
Z:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aH < aG {
		goto aj
	}
	aI = aH
	goto aa
ab:
	if 1073741823 < o {
		e = c
		goto f
	}
	aL = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if o == 1073741823 {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		aN = aL
		V = c
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = c
	goto ac
y:
	cn = m.Env.PyObject_VectorcallDict(m, K, aU, int32(-2147483646), int32(0))
	a = m.M
	f = cn
	goto ah
af:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if ck&8 == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aW = cl
	goto ag
ai:
	a0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[78])))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, co, Y, cp)
	a = m.M
	if y == 0 {
		goto ak
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		j = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
	j = y
	goto h
ak:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto A
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a2, cr)
	a = m.M
	if cs != 0 {
		goto al
	}
	g = f
	h = 225
	goto a
A:
	a3 = Fn7015(m, Y)
	a = m.M
	if a3 != 0 {
		j = a3
		goto h
	}
	g = f
	h = 225
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
H:
	cw = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	d = cw
	goto I
J:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[89])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[90])))
	cy = m.Env.PyObject_GetOptionalAttr(m, cx, bd, b+80)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z != 0 {
		goto am
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	cA = m.G1
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+64208, b)
	a = m.M
an:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(be <= 1073741823) {
		g = f
		h = 225
		goto a
	}
	bt = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	bu = 225
	if bt != 0 {
		g = f
		h = bu
		goto a
	}
	bv = f
	bw = d
	bx = bu
	goto s
am:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G21
	if cE == cF {
		goto ao
	}
	t = 0
	A = d
	bj = b + 80 | 4
	bk = -2147483645
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bl = 0
	bm = Fn7000(m, A, bj, bk, bl)
	a = m.M
	if t == bl {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if bm == 0 {
		goto aq
	}
	B = f
	C = bm
	D = w
	goto g
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
as:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	t = ab
	A = aa
	bj = b + 80
	bk = 4
	goto ap
aq:
	g = f
	h = 225
	goto a
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, I, bz, J, K, aa, L, ab, N, ac, O, ad, bA, bB, ae int32
	var bC, af, bD, ag, o, bE, P, bF, Q, bG, y, ah, R, S, ai, T int32
	var aj, U, ak, bH, al, bI, am, p, bJ, an, ao, bK, bL, bM, c, ap int32
	var d, bN, i, bO, aq, bP, ar, bQ, bR, as, at, au, bS, av, bT, aw int32
	var bU, bV, ax, ay, bW, V, bX, q, az, aA, bY, bZ, b0, aB, e, aC int32
	var b1, W, b2, r, aD, aE, b3, b4, b5, aF, k, b6, b7, X, Y, aG int32
	var aH, aI, aJ, s, l, aK, aL, j, aM, aN, aO, aP, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, aU, aV, aW, cc, cd, ce, cf, aX, aY, aZ, a0, a1 int32
	var a2, t, cg, ch, ci, cj, h, u, g, ck, a3, cl, a4, cm, cn, a5 int32
	var a6, a7, a8, a9, ba, v, w, bb, bc, bd, be, f, bf, n, z, bg int32
	var bh, A, bi, bj, B, bk, bl, C, bm, bn, Z, D, co, cp, cq, E int32
	var bo, bp, F, bq, br, G, bs, bt, H, bu, bv, bw, x int32
	var bx, cr, cs int64
	_, _, _ = bJ, bM, cq
	by = m.G0
	b = by - 112
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	I = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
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
		goto r
	case 3:
		goto s
	case 4:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	an = p + 7248
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto M
	}
	ao = 4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, p+94797, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bw = m.G1
	Fn7722(m, bw+70192, 114, bw+1923)
	a = m.M
	x = 0
e:
	m.G0 = b + 112
	return x
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, D+94797, b+32)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = m.Env.PyObject_GetIter(m, bN)
	a = m.M
	if i != 0 {
		goto O
	}
	f = 115
a:
	bf = m.G1
	Fn7722(m, bf+70192, f, bf+1923)
	a = m.M
	n = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		x = n
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		x = n
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = n
	goto e
o:
	switch l2 + -3 {
	case 0:
		R = 0
		goto u
	case 1:
		goto P
	default:
		goto J
	}
p:
	bA = m.G1
	bB = Fn7817(m, l3, l1+l2<<2, b+64, b+96, l2, J, bA+74495)
	a = m.M
	if bB < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		o = ae
		goto Q
	}
	bC = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < af {
		goto R
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	o = ag
Q:
	if 2 < uint32(l2) {
		c = o
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto S
	}
	Z = l2
	goto j
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
S:
	P = l2 + 1
	if P == 3 {
		c = o
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bF == 0 {
		Z = P
		goto j
	}
	Q = l2 + 2
	if Q == 3 {
		c = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bG == 0 {
		Z = Q
		goto j
	}
	c = o
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		c = R
		goto b
	}
	bH = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < al {
		goto aa
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	c = am
	goto b
P:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	R = y
	goto u
K:
	an = p + 7675
	goto L
M:
	ao = 3
	goto N
O:
	bO = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if ar == 0 {
		goto ac
	}
	bQ = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, i)
	a = m.M
	as = bQ
ad:
	if 0 <= as {
		goto ae
	}
	v = i
	w = 115
v:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		f = w
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		f = w
		goto a
	}
	bd = v
	be = w
af:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	f = be
	goto a
ac:
	bR = m.Env.PyObject_SetAttr(m, d, aq, i)
	a = m.M
	as = bR
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bS = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aw == 0 {
		goto ag
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, av, ap)
	a = m.M
	ax = bU
ah:
	if 0 <= ax {
		goto ai
	}
	f = 116
	goto a
ag:
	bV = m.Env.PyObject_SetAttr(m, d, av, ap)
	a = m.M
	ax = bV
	goto ah
ai:
	ay = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	V = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bW, V, bX)
	a = m.M
	if q == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	e = q
x:
	aC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[98])))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b1, W, b2)
	a = m.M
	if r == 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		k = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	k = r
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G21
	if b6 == b7 {
		goto al
	}
	s = e
	l = 0
	aK = b + 68
	aL = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = Fn7744(m, s, aK, aL)
	a = m.M
	if l == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if j != 0 {
		goto an
	}
	f = 117
	goto a
aj:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto B
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aA, bZ)
	a = m.M
	if b0 != 0 {
		goto ao
	}
	f = 117
	goto a
B:
	aB = Fn7745(m, V)
	a = m.M
	if aB != 0 {
		e = aB
		goto x
	}
	f = 117
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
C:
	if a1 == 0 {
		goto ap
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	g = c
c:
	ck = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[103])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a4 == 0 {
		goto aq
	}
	cm = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, a3, g)
	a = m.M
	a5 = cm
ar:
	if 0 <= a5 {
		goto as
	}
	v = g
	w = 118
	goto v
D:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY <= 1073741823 {
		goto at
	}
	f = 117
	goto a
ak:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto au
	}
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aE, b4)
	a = m.M
	if b5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aF = Fn7745(m, W)
	a = m.M
	if aF == 0 {
		goto D
	}
	k = aF
	goto y
al:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
av:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	s = X
	l = Y
	aK = b + 64
	aL = 2
	goto am
an:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aT == 0 {
		goto ax
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, d, aS, j)
	a = m.M
	aU = ca
ay:
	if 0 <= aU {
		goto az
	}
	v = j
	w = 117
	goto v
ax:
	cb = m.Env.PyObject_SetAttr(m, d, aS, j)
	a = m.M
	aU = cb
	goto ay
az:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cc = m.G12
	if c == cc {
		goto G
	}
	cd = m.G11
	if c == cd {
		goto G
	}
	ce = m.G5
	if c != ce {
		goto aA
	}
G:
	cf = m.G12
	a1 = base.B2i32(c == cf)
	goto C
aA:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aX {
		a1 = aX
		goto C
	}
	f = 118
	goto a
at:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = 117
	if aZ != 0 {
		f = a0
		goto a
	}
	bd = e
	be = a0
	goto af
ap:
	t = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	h = Fn7718(m, t+753812, cg, ch, ci, cj)
	a = m.M
	if h == 0 {
		f = 118
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	if u == 1073741823 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto c
aq:
	cn = m.Env.PyObject_SetAttr(m, d, a3, g)
	a = m.M
	a5 = cn
	goto ar
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto t
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto t
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, aG, ca, R, aH, ac, aI, ad, aJ, cb, cc, ae, aK, af, aL int32
	var S, cd, ce, cf, cg, ch, aM, ag, ah, aN, ci, aO, aP, ai, p, q int32
	var cj, ck, cl, cm, aQ, cn, c, B, k, co, aR, cp, aj, aS, cq, cr int32
	var g, r, cs, ct, e, cu, aT, cv, aU, cw, cx, T, l, aV, C, aW int32
	var aX, aY, cy, cz, ak, al, aZ, a0, a1, a2, a3, am, D, a4, E, a5 int32
	var a6, a7, a8, F, a9, ba, bb, G, cA, bc, cB, bd, cC, cD, n, be int32
	var bf, o, bg, bh, H, bi, bj, cE, an, bk, cF, cG, f, s, I, cH int32
	var cI, d, bl, bm, bn, cJ, bo, cK, bp, cL, cM, J, bq, br, bs, bt int32
	var cN, bu, cO, bv, cP, cQ, U, h, bw, K, ao, bx, by, cR, cS, ap int32
	var aq, bz, bA, bB, bC, bD, ar, bE, L, N, bF, bG, bH, bI, O, bJ int32
	var bK, bL, t, bM, bN, bO, bP, bQ, bR, V, W, as, at, au, bS, bT int32
	var bU, bV, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, bW, u, v int32
	var i, w, x, y, z, A, bX, bY, bZ, j, X, b0, b1, Y, b2, b3 int32
	var P, Z, cT, cU, cV, aa, b4, b5, ab, b6, b7, b8, Q int32
	var cW int64
	_, _ = cf, cV
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	cW = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto n
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 15905
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 24961
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, S+94797, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	b8 = m.G1
	Fn8063(m, b8+15880, 407, b8+1558)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 15905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24961
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Z+94797, b+32)
	a = m.M
	goto d
G:
	P = p + 2
	goto a
H:
	P = p + 3
	goto a
g:
	cn = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	aR = Fn8332(m, k, co)
	a = m.M
	if B <= aR {
		goto I
	}
	bf = 408
J:
	o = 0
	u = o
	v = o
	i = o
	w = o
	x = bf
	y = o
	z = o
	A = o
b:
	Fn8022(m, u)
	a = m.M
	Fn8022(m, z)
	a = m.M
	Fn8022(m, w)
	a = m.M
	Fn8022(m, y)
	a = m.M
	Fn8022(m, v)
	a = m.M
	Fn8022(m, A)
	a = m.M
	bX = m.G1
	Fn8063(m, bX+15880, x, bX+1558)
	a = m.M
	if i == 0 {
		j = B
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		j = B
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		j = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = B
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		Q = j
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		Q = j
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		Q = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = j
	goto f
p:
	aM = (2 - l2) & 3
	if aM == 0 {
		ai = l2
		goto K
	}
	ag = l2
	ah = b + 72 + l2<<2
	aN = aM
L:
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ci == 0 {
		P = ag
		goto a
	}
	aO = ag + 1
	aP = aN + -1
	if aP != 0 {
		ag = aO
		ah = ah + 4
		aN = aP
		goto L
	}
	ai = aO
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ai
	q = b + 72 + ai<<2
M:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj == 0 {
		P = p
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ck != 0 {
		goto N
	}
	P = p + 1
	goto a
D:
	cg = m.G1
	ch = Fn8248(m, l3, aH, b+56, b+72, l2, R, cg+15905)
	a = m.M
	if ch < 0 {
		goto d
	}
	goto p
n:
	if l2 != 2 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto g
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cb = m.G1
	cc = Fn8248(m, l3, aH, b+56, b+72, l2, R, cb+15905)
	a = m.M
	if cc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
E:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto o
N:
	cl = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cl == 0 {
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cm == 0 {
		goto H
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto M
	}
	goto g
k:
	bW = 0
	u = bW
	v = aA
	i = aB
	w = aC
	x = aD
	y = aE
	z = aF
	A = bW
	goto b
l:
	aA = 0
	aB = av
	aC = aw
	aD = ax
	aE = ay
	aF = az
	goto k
q:
	av = bS
	aw = bT
	ax = bU
	ay = 0
	az = bV
	goto l
m:
	bS = as
	bT = 0
	bU = at
	bV = au
	goto q
h:
	as = V
	at = W
	au = 0
	goto m
r:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	V = bQ
	W = bR
	goto h
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		j = bM
		goto c
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	j = bO
	goto c
T:
	cN = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bv == 0 {
		goto U
	}
	cP = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	U = cP
V:
	if U != 0 {
		goto W
	}
	av = f
	aw = I
	ax = 414
	ay = d
	az = J
	goto l
s:
	av = bq
	aw = br
	ax = bs
	ay = bt
	az = 0
	goto l
X:
	cJ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[108])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bp == 0 {
		goto Y
	}
	cL = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	J = cL
Z:
	if J != 0 {
		goto T
	}
	bq = f
	br = I
	bs = s
	bt = d
	goto s
t:
	bS = bl
	bT = bm
	bU = bn
	bV = 0
	goto q
aa:
	bg = 0
	bh = Fn8293(m, k, n)
	a = m.M
	if bg <= bh {
		goto ab
	}
	H = 0
	u = n
	v = H
	i = H
	w = bg
	x = be
	y = H
	z = H
	A = H
	goto b
I:
	if aR == 0 {
		goto ac
	}
	cp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[109])))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		g = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[109])))
	g = cr
ad:
	r = 410
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	e = Fn8058(m, ct)
	a = m.M
	if e == 0 {
		V = g
		W = r
		goto h
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[107])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aU == 0 {
		goto ae
	}
	cw = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	T = cw
af:
	if T == 0 {
		bl = g
		bm = e
		bn = r
		goto t
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bq = g
		br = e
		bs = r
		bt = T
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	C = m.Env.PyUnicode_Format(m, g, l)
	a = m.M
	if C != 0 {
		goto ah
	}
	aW = 0
	aA = l
	aB = g
	aC = e
	aD = r
	aE = aW
	aF = aW
	goto k
ac:
	cA = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bd == 0 {
		goto ai
	}
	cC = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	n = cC
aj:
	be = 411
	if n != 0 {
		goto aa
	}
	bf = be
	goto J
ae:
	cx = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	T = cx
	goto af
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G21
	if cy == cz {
		goto ak
	}
	a3 = b + 60
	am = 0
	D = e
	a4 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	E = Fn8056(m, D, a3, a4)
	a = m.M
	Fn8022(m, am)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		V = g
		W = r
		goto h
	}
	F = 0
	Fn8097(m, E, F, F, F)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		as = g
		at = r
		au = F
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bb = 410
	G = 0
	if ba != 0 {
		u = G
		v = G
		i = g
		w = G
		x = bb
		y = G
		z = F
		A = G
		goto b
	}
	bP = E
	bQ = g
	bR = bb
	goto r
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	a3 = b + 56
	am = al
	D = ak
	a4 = 2
	goto al
ai:
	cD = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	n = cD
	goto aj
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bh == 0 {
		goto S
	}
	cE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112])))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		f = an
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[112])))
	f = cG
ao:
	s = 413
	I = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[110])))
	d = Fn8058(m, cI)
	a = m.M
	if d != 0 {
		goto X
	}
	bl = f
	bm = I
	bn = s
	goto t
Y:
	cM = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	J = cM
	goto Z
U:
	cQ = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	U = cQ
	goto V
W:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h == 0 {
		aA = U
		aB = f
		aC = I
		aD = s
		aE = d
		aF = J
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	K = m.Env.PyUnicode_Format(m, f, h)
	a = m.M
	if K == 0 {
		ao = 0
		u = ao
		v = ao
		i = f
		w = I
		x = s
		y = d
		z = ao
		A = h
		goto b
	}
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
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G21
	if cR == cS {
		goto aq
	}
	bD = b + 60
	ar = 0
	bE = -2147483647
	L = d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	N = Fn8056(m, L, bD, bE)
	a = m.M
	Fn8022(m, ar)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if N == 0 {
		V = f
		W = s
		goto h
	}
	O = 0
	Fn8097(m, N, O, O, O)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		as = f
		at = s
		au = O
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	bL = 413
	t = 0
	if bK == t {
		bP = N
		bQ = f
		bR = bL
		goto r
	}
	u = t
	v = t
	i = f
	w = t
	x = bL
	y = t
	z = O
	A = t
	goto b
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
as:
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
at:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bD = b + 56
	ar = aq
	bE = 2
	L = ap
	goto ar
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, by, c, bz, S, T, ae, bA, bB, u, G, bC, bD, bE, H, af int32
	var w, ag, I, ah, bF, ai, aj, z, bG, J, bH, bI, bJ, ak, al, U int32
	var bK, am, an, ao, ap, aq, ar, b, as, bL, K, bM, at, bN, au, bO int32
	var bP, o, av, aw, bQ, ax, bR, ay, bS, bT, i, az, aA, aB, L, aC int32
	var bU, aD, aE, x, bV, bW, aF, aG, aH, aI, r, aJ, aK, bX, A, bY int32
	var bZ, b0, b1, b2, l, aL, aM, aN, aO, b3, b4, V, b5, b6, b7, B int32
	var N, aP, aQ, aR, b8, b9, W, aS, d, aT, aU, ca, cb, cc, cd, aV int32
	var aW, aX, v, aY, ce, aZ, X, cf, a0, cg, ch, p, a1, O, ci, a2 int32
	var cj, a3, ck, cl, j, a4, a5, a6, P, a7, cm, a8, a9, y, cn, co int32
	var ba, bb, bc, bd, s, be, bf, cp, C, cq, cr, cs, ct, cu, q, bg int32
	var bh, bi, bj, cv, cw, Y, cx, cy, cz, D, Q, bk, bl, bm, cA, cB int32
	var bn, t, bo, bp, bq, E, Z, aa, ab, ac, e, f, g, h, br, k int32
	var n, bs, bt, R, bu, bv, F int32
	var cC, bw, bx int64
	_, _, _, _, _, _, _ = bE, bG, bJ, bV, b9, cn, cB
	ad = 0
	by = m.G0
	c = by - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	bz = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cC
	if l3 == ad {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 95378
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+94797, c)
	a = m.M
c:
	ar = m.G1
	Fn8063(m, ar+53213, 1070, ar+1558)
	a = m.M
	F = 0
d:
	m.G0 = c + 80
	return F
b:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if R == 0 {
		F = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		F = k
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = k
	goto d
a:
	Fn8022(m, f)
	a = m.M
	Fn8022(m, g)
	a = m.M
	br = m.G1
	Fn8063(m, br+53213, h, br+1558)
	a = m.M
	k = 0
	n = e
	goto b
e:
	e = aa
	f = ab
	g = 0
	h = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		K = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bL
C:
	bM = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if au == 0 {
		goto D
	}
	bO = m.T0[au].(func(*base.Module, int32, int32) int32)(m, K, at)
	a = m.M
	o = bO
E:
	av = 1081
	if o != 0 {
		goto F
	}
	aw = 0
	e = b
	f = aw
	g = aw
	h = av
	goto a
m:
	U = 0
	bK = *(*int32)(unsafe.Add(a, uint32(I)+152))
	am = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, I, U)
	a = m.M
	if am != 0 {
		b = am
		goto l
	}
	an = 1070
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		aa = ao
		ab = U
		ac = an
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	aa = aq
	ab = U
	ac = an
	goto e
G:
	if u == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ag = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[114])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	if ah < 1 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bF != 12 {
		goto m
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115]))) = aj
	z = *(*int32)(unsafe.Add(a, uint32(ai+897540+aj<<2)+4072))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bG = m.Env.PyObject_Init(m, z, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	w = H
	goto f
j:
	bA = m.G1
	bB = Fn8248(m, l3, l1+l2<<2, c+64, c+76, l2, S, bA+53236)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bB < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 95378
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, G+94797, c+32)
	a = m.M
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	goto j
D:
	bP = m.Env.PyObject_GetAttr(m, K, at)
	a = m.M
	o = bP
	goto E
F:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto J
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, ax)
	a = m.M
	i = bS
K:
	if i == 0 {
		aa = b
		ab = o
		ac = av
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[119])))
	if aC < 1 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bU != 20 {
		goto o
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[119]))) = aE
	x = *(*int32)(unsafe.Add(a, uint32(aD+897540+aE<<2)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(x))) = bw
	bV = m.Env.PyObject_Init(m, x, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
N:
	bX = m.G2
	A = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	l = Fn8267(m, bY, bX+4452, bZ, r, b0, b1, b2)
	a = m.M
	if l == 0 {
		B = r
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b4)
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	if b3 == V {
		goto O
	}
	b5 = m.G1
	b6 = m.G24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+49784)
	a = m.M
	e = b
	f = l
	g = V
	h = 1079
	goto a
J:
	bT = m.Env.PyObject_GetAttr(m, o, ax)
	a = m.M
	i = bT
	goto K
O:
	b8 = m.G5
	b9 = Fn8079(m, l, b8, c+64)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(W)
	aS = 1079
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == W {
		e = b
		f = l
		g = W
		h = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ca = m.G12
	if d == ca {
		goto s
	}
	cb = m.G11
	if d == cb {
		goto s
	}
	cc = m.G5
	if d != cc {
		goto P
	}
s:
	cd = m.G12
	aX = base.B2i32(d == cd)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[116])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto S
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	p = cg
T:
	a1 = 1084
	O = 0
	if p != 0 {
		goto U
	}
	e = b
	f = 0
	g = O
	h = a1
	goto a
g:
	N = 1079
	aP = m.G1
	Fn8063(m, aP+31022, N, aP+1558)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = N
	goto a
o:
	bW = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		r = aF
		goto L
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		B = aG
		goto g
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	B = aI
	goto g
V:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		e = b
		f = 0
		g = i
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = b
	f = 0
	g = i
	h = N
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = aS
	goto a
u:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = Z
	n = b
	goto b
U:
	ci = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126])))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a3 == 0 {
		goto W
	}
	ck = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, a2)
	a = m.M
	j = ck
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = p
	h = a1
	goto a
R:
	if 1073741823 < v {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		Z = d
		goto u
	}
	k = d
	n = b
	goto b
S:
	ch = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	p = ch
	goto T
W:
	cl = m.Env.PyObject_GetAttr(m, p, a2)
	a = m.M
	j = cl
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[127])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
	if a7 < 1 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 20 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[128]))) = a9
	y = *(*int32)(unsafe.Add(a, uint32(a8+897540+a9<<2)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(y))) = bx
	cn = m.Env.PyObject_Init(m, y, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
ab:
	cp = m.G2
	C = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	q = Fn8267(m, cq, cp+4453, cr, s, cs, ct, cu)
	a = m.M
	if q == 0 {
		D = s
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(cw)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	if cv == Y {
		goto ac
	}
	cx = m.G1
	cy = m.G24
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+49784)
	a = m.M
	bo = Y
ad:
	e = b
	f = bo
	g = q
	h = 1082
	goto a
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	if E == 1073741823 {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	if E != 0 {
		k = t
		n = b
		goto b
	}
	Z = t
	goto u
ac:
	cA = m.G5
	cB = Fn8079(m, q, cA, c+64)
	a = m.M
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(bn)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ae
	}
	bo = bn
	goto ad
h:
	Q = 1082
	bk = m.G1
	Fn8063(m, bk+31022, Q, bk+1558)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = b
	f = j
	g = O
	h = Q
	goto a
w:
	co = *(*int32)(unsafe.Add(a, uint32(P)+152))
	ba = m.T0[co].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if ba != 0 {
		s = ba
		goto Z
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		D = bb
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	D = bd
	goto h
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bw, c, bx, U, V, ag, by, bz, u, H, bA, bB, bC, I, ah int32
	var w, ai, J, aj, bD, ak, al, z, bE, K, bF, bG, bH, am, an, W int32
	var bI, ao, ap, aq, ar, as, at, b, au, bJ, L, bK, av, bL, aw, bM int32
	var bN, p, A, ax, bO, ay, bP, az, bQ, bR, i, aA, aB, aC, N, aD int32
	var bS, aE, aF, x, bT, bU, aG, aH, aI, aJ, r, aK, aL, bV, B, bW int32
	var bX, bY, bZ, b0, l, aM, aN, aO, aP, b1, b2, X, b3, b4, b5, C int32
	var O, aQ, aR, aS, b6, b7, Y, d, aT, aU, b8, b9, ca, cb, aV, aW int32
	var aX, v, aY, cc, aZ, Z, cd, a0, ce, cf, q, P, Q, cg, a1, ch int32
	var a2, ci, cj, j, a3, a4, a5, R, a6, ck, a7, a8, y, cl, cm, a9 int32
	var ba, bb, bc, s, bd, be, cn, D, co, cp, cq, cr, cs, n, bf, bg int32
	var bh, bi, ct, cu, aa, cv, cw, cx, E, S, bj, bk, bl, cy, cz, bm int32
	var t, bn, bo, F, ab, ac, ad, ae, e, f, g, h, bp, k, o, bq int32
	var br, T, bs, bt, G int32
	var cA, bu, bv int64
	_, _, _, _, _, _, _ = bC, bE, bH, bT, b7, cl, cz
	af = 0
	bw = m.G0
	c = bw - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	bx = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cA
	if l3 == af {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 95378
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, K+94797, c)
	a = m.M
c:
	at = m.G1
	Fn8063(m, at+53180, 1320, at+1558)
	a = m.M
	G = 0
d:
	m.G0 = c + 80
	return G
b:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if T == 0 {
		G = k
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		G = k
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = k
	goto d
a:
	Fn8022(m, f)
	a = m.M
	Fn8022(m, g)
	a = m.M
	bp = m.G1
	Fn8063(m, bp+53180, h, bp+1558)
	a = m.M
	k = 0
	o = e
	goto b
e:
	e = ac
	f = ad
	g = 0
	h = ae
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		L = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = bJ
C:
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto D
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, L, av)
	a = m.M
	p = bM
E:
	A = 1338
	if p != 0 {
		goto F
	}
	ax = 0
	e = b
	f = ax
	g = ax
	h = A
	goto a
m:
	W = 0
	bI = *(*int32)(unsafe.Add(a, uint32(J)+152))
	ao = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, J, W)
	a = m.M
	if ao != 0 {
		b = ao
		goto l
	}
	ap = 1320
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		ac = aq
		ad = W
		ae = ap
		goto e
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	ac = as
	ad = W
	ae = ap
	goto e
G:
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ai = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	if aj < 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bD != 12 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132]))) = al
	z = *(*int32)(unsafe.Add(a, uint32(ak+897540+al<<2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bE = m.Env.PyObject_Init(m, z, J)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	w = I
	goto f
j:
	by = m.G1
	bz = Fn8248(m, l3, l1+l2<<2, c+64, c+76, l2, U, by+53236)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bz < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 53236
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 95378
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, H+94797, c+32)
	a = m.M
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	goto j
D:
	bN = m.Env.PyObject_GetAttr(m, L, av)
	a = m.M
	p = bN
	goto E
F:
	bO = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[117])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if az == 0 {
		goto J
	}
	bQ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, p, ay)
	a = m.M
	i = bQ
K:
	if i == 0 {
		ac = b
		ad = p
		ae = A
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[133])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[134])))
	if aD < 1 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 20 {
		goto o
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[134]))) = aF
	x = *(*int32)(unsafe.Add(a, uint32(aE+897540+aF<<2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(x))) = bu
	bT = m.Env.PyObject_Init(m, x, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
N:
	bV = m.G2
	B = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	l = Fn8267(m, bW, bV+4454, bX, r, bY, bZ, b0)
	a = m.M
	if l == 0 {
		C = r
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b2)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	if b1 == X {
		goto O
	}
	b3 = m.G1
	b4 = m.G24
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetString(m, b5, b3+49784)
	a = m.M
	e = b
	f = l
	g = X
	h = A
	goto a
J:
	bR = m.Env.PyObject_GetAttr(m, p, ay)
	a = m.M
	i = bR
	goto K
O:
	b6 = m.G5
	b7 = Fn8079(m, l, b6, c+64)
	a = m.M
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(Y)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == Y {
		e = b
		f = l
		g = Y
		h = A
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	b8 = m.G12
	if d == b8 {
		goto s
	}
	b9 = m.G11
	if d == b9 {
		goto s
	}
	ca = m.G5
	if d != ca {
		goto P
	}
s:
	cb = m.G12
	aX = base.B2i32(d == cb)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cc = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[116])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if a0 == 0 {
		goto S
	}
	ce = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, Z, aZ)
	a = m.M
	q = ce
T:
	P = 1339
	Q = 0
	if q != 0 {
		goto U
	}
	e = b
	f = 0
	g = Q
	h = P
	goto a
g:
	O = 1338
	aQ = m.G1
	Fn8063(m, aQ+30981, O, aQ+1558)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = O
	goto a
o:
	bU = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aG != 0 {
		r = aG
		goto L
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		C = aH
		goto g
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	C = aJ
	goto g
V:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		e = b
		f = 0
		g = i
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = b
	f = 0
	g = i
	h = O
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = A
	goto a
u:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	k = ab
	o = b
	goto b
U:
	cg = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a2 == 0 {
		goto W
	}
	ci = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, q, a1)
	a = m.M
	j = ci
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = q
	h = P
	goto a
R:
	if 1073741823 < v {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		ab = d
		goto u
	}
	k = d
	o = b
	goto b
S:
	cf = m.Env.PyObject_GetAttr(m, Z, aZ)
	a = m.M
	q = cf
	goto T
W:
	cj = m.Env.PyObject_GetAttr(m, q, a1)
	a = m.M
	j = cj
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	a5 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[139])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
	if a6 < 1 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ck != 20 {
		goto w
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[140]))) = a8
	y = *(*int32)(unsafe.Add(a, uint32(a7+897540+a8<<2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(y))) = bv
	cl = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
ab:
	cn = m.G2
	D = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	n = Fn8267(m, co, cn+4455, cp, s, cq, cr, cs)
	a = m.M
	if n == 0 {
		E = s
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(cu)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	if ct != aa {
		cv = m.G1
		cw = m.G24
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		m.Env.PyErr_SetString(m, cx, cv+49784)
		a = m.M
		e = b
		f = aa
		g = n
		h = P
		goto a
	}
	cy = m.G5
	cz = Fn8079(m, n, cy, c+64)
	a = m.M
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(bm)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ac
	}
	e = b
	f = bm
	g = n
	h = P
	goto a
h:
	S = 1339
	bj = m.G1
	Fn8063(m, bj+30981, S, bj+1558)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = b
	f = j
	g = Q
	h = S
	goto a
w:
	cm = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a9 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a9 != 0 {
		s = a9
		goto Z
	}
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		E = ba
		goto h
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	E = bc
	goto h
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	if F == 1073741823 {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	if F != 0 {
		k = t
		o = b
		goto b
	}
	ab = t
	goto u
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, at, bU, X, Y, au, Z, av, bV, bW, aw, bX, ax, bY, ay int32
	var aa, bZ, F, b0, b1, b2, G, az, aA, H, aB, ab, ac, aC, b3, aD int32
	var b4, aE, l, f, aF, b5, b6, aG, b7, aH, b8, v, b9, aI, aJ, aK int32
	var ca, cb, cc, I, aL, aM, aN, cd, g, ce, aO, cf, cg, aP, aQ, ch int32
	var aR, aS, ci, J, ad, aT, K, cj, aU, ck, aV, cl, c, cm, aW, cn int32
	var aX, co, cp, n, aY, aZ, a0, a1, a2, ae, cq, cr, a3, cs, ct, x int32
	var L, a4, a5, a6, af, cu, ag, cv, a7, cw, cx, cy, cz, d, a8, a9 int32
	var e, ba, ah, N, O, P, Q, cA, ai, bb, bc, aj, bd, be, cB, bf int32
	var bg, bh, ak, bi, o, bj, cC, cD, cE, al, cF, cG, bk, cH, bl, cI int32
	var cJ, cK, cL, p, bm, bn, cM, cN, q, bo, bp, cO, am, cP, an, bq int32
	var br, R, bs, cQ, cR, S, bt, bu, bv, bw, cS, cT, bx, T, ao, ap int32
	var aq, ar, by, bz, as, r, w, s, t, u, bA, bB, bC, bD, bE, bF int32
	var bG, bH, y, z, A, h, i, j, k, bI, B, C, U, D, bJ, bK int32
	var bL, bM, bN, bO, V, bP, bQ, W, bR, bS, E int32
	var cU int64
	_, _, _ = b2, b9, cc
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	cU = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
	}
	if X == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 8068
	b9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aI = v + 7248
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 1 {
		goto P
	}
	aJ = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	if l2 < 1 {
		goto R
	}
	aK = v + 24961
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+94797, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	aN = m.G1
	Fn8063(m, aN+8012, 1835, aN+1558)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
r:
	if D == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		E = C
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		E = C
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		E = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = C
	goto d
a:
	bI = m.G1
	Fn8063(m, bI+8012, i, bI+1558)
	a = m.M
	B = h
	C = 0
	U = j
	D = k
	goto r
b:
	h = 0
	i = y
	j = z
	k = A
	goto a
t:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	y = bF
	z = bG
	A = bH
	goto b
e:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if r == 0 {
		y = s
		z = t
		A = u
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		y = s
		z = t
		A = u
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		h = 0
		i = s
		j = t
		k = u
		goto a
	}
	bE = r
	bF = s
	bG = t
	bH = u
	goto t
v:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	as = 0
	if ao == as {
		h = as
		i = ap
		j = aq
		k = ar
		goto a
	}
	r = as
	w = ao
	s = ap
	t = aq
	u = ar
	goto e
x:
	cm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aX == 0 {
		goto T
	}
	co = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, aW)
	a = m.M
	n = co
U:
	if n != 0 {
		goto V
	}
	aY = 0
	h = aY
	i = 1852
	j = c
	k = aY
	goto a
y:
	ce = m.G5
	if g != 0 {
		goto W
	}
	aO = 0
	h = aO
	i = 1850
	j = ce
	k = aO
	goto a
X:
	cd = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	g = cd
	goto y
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Y:
	b5 = m.G5
	if l != b5 {
		c = l
		goto x
	}
	b6 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[145])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aH == 0 {
		goto X
	}
	b8 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	g = b8
	goto y
o:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto z
	case 1:
		goto Z
	default:
		goto M
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
p:
	bV = m.G1
	bW = Fn8248(m, l3, l1+l2<<2, b+64, b+56, l2, X, bV+8068)
	a = m.M
	if bW < 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw != 0 {
		aa = aw
		goto aa
	}
	bX = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ax {
		goto ab
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	aa = ay
aa:
	if l2 != 0 {
		l = aa
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bZ != 0 {
		l = aa
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 8068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, F+94797, b+32)
	a = m.M
	goto g
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto p
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto q
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ab != 0 {
		l = ab
		goto f
	}
	b3 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aD {
		goto af
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aD + 1
af:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	l = aE
	goto f
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	ab = H
	goto z
N:
	aI = v + 7675
	goto O
P:
	aJ = 1
	goto Q
R:
	aK = v + 95378
	goto S
W:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G34
	if cf != cg {
		goto ah
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP <= 1073741823 {
		goto ai
	}
	K = g
l:
	cj = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aU {
		goto A
	}
	ck = m.G5
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	if aV != 0 {
		goto A
	}
	cl = m.G5
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	c = K
	goto x
B:
	if 1073741823 < ad {
		K = J
		goto l
	}
	aT = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		K = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	K = J
	goto l
ah:
	ch = m.G5
	aR = m.Env.PyNumber_Long(m, g)
	a = m.M
	if aR != 0 {
		goto aj
	}
	aS = 0
	T = g
	ao = aS
	ap = 1850
	aq = ch
	ar = aS
	goto v
ai:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	J = g
	ad = aQ
	goto B
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aR
	ad = ci
	goto B
T:
	cp = m.Env.PyObject_GetAttr(m, f, aW)
	a = m.M
	n = cp
	goto U
V:
	aZ = 0
	a0 = Fn8293(m, c, n)
	a = m.M
	if !(aZ <= a0) {
		r = aZ
		w = n
		s = 1852
		t = c
		u = 0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if a0 == 0 {
		goto ak
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	a3 = 1853
	cs = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = Fn8056(m, ct, b+68, -2147483647)
	a = m.M
	if x == ae {
		y = a3
		z = c
		A = ae
		goto b
	}
	L = 0
	Fn8097(m, x, L, L, L)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		y = a3
		z = c
		A = L
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	a6 = 1853
	af = 0
	if a5 != 0 {
		h = af
		i = a6
		j = c
		k = af
		goto a
	}
	bE = x
	bF = a6
	bG = c
	bH = af
	goto t
ak:
	cu = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[147])))
	cv = m.G5
	if ag == cv {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	cx = m.G20
	if a7 == cx {
		goto D
	}
	if cw&268435456 == 0 {
		goto D
	}
al:
	cy = m.Env.PyNumber_Remainder(m, ag, c)
	a = m.M
	d = cy
am:
	if d != 0 {
		goto an
	}
	a8 = 0
	h = a8
	i = 1855
	j = c
	k = a8
	goto a
D:
	cz = m.Env.PyUnicode_Format(m, ag, c)
	a = m.M
	d = cz
	goto am
an:
	a9 = 0
	e = m.Env.PyList_New(m, a9)
	a = m.M
	if e == 0 {
		h = a9
		i = 1856
		j = c
		k = d
		goto a
	}
	ba = b + 68
	ah = -4
	N = 0
	O = 4
ao:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = ah + 4
	if Q < P {
		goto ap
	}
	cA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[148])))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= bb {
		o = ai
		goto m
	}
	ak = ai
	bi = bb
aq:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
	o = ak
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bj = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[150])))
	cE = m.G34
	al = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if cD != al {
		goto ar
	}
	bk = 24
as:
	cH = m.G34
	bl = *(*int32)(unsafe.Add(a, uint32(cH+bk)))
	if bl == 0 {
		goto E
	}
	cI = m.G34
	cJ = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, cI, ba, -2147483646, 0)
	a = m.M
	p = cJ
at:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if p == 0 {
		goto G
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[151])))
	q = m.Env.PyUnicode_Format(m, cN, p)
	a = m.M
	if q != 0 {
		goto au
	}
	T = p
	ao = e
	ap = 1856
	aq = c
	ar = d
	goto v
G:
	r = 0
	w = e
	s = 1856
	t = c
	u = d
	goto e
av:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bs + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	S = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if S != 0 {
		goto ax
	}
	h = e
	i = 1858
	j = c
	k = d
	goto a
ay:
	r = q
	w = e
	s = 1856
	t = c
	u = d
	goto e
ap:
	if N != 0 {
		goto I
	}
	if uint32(ah+8) < uint32(P) {
		goto I
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc < 1073741824 {
		ak = d
		bi = bc
		goto aq
	}
	o = d
	goto m
I:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = int32(uint32(aj)>>2) & 7
	if aj&32 == 0 {
		goto az
	}
	if aj&64 != 0 {
		goto aA
	}
	be = 28
aB:
	bf = d + be
aC:
	if P < O {
		goto aD
	}
	bg = O
aE:
	bh = m.Env.PyUnicode_FromKindAndData(m, bd, bf+bd*Q, bg+N)
	a = m.M
	if bh != 0 {
		o = bh
		goto m
	}
	goto G
az:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = cB
	goto aC
aA:
	be = 20
	goto aB
aD:
	bg = P
	goto aE
E:
	cK = m.G34
	cL = m.Env.PyObject_VectorcallDict(m, cK, ba, int32(-2147483646), int32(0))
	a = m.M
	p = cL
	goto at
ar:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if cF&8 == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	bk = cG
	goto as
au:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO <= am {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am + 1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cP+am<<2))) = q
	R = 0
n:
	if R != 0 {
		goto ay
	}
	if 27 < uint32(Q) {
		goto av
	}
	ah = Q
	N = N + -4
	O = O + 4
	goto ao
aF:
	an = m.Env.PyList_Append(m, e, q)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		R = an
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		R = an
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	R = an
	goto n
ax:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[153])))
	bx = m.Env.PyUnicode_Join(m, cT, S)
	a = m.M
	if bx != 0 {
		B = S
		C = bx
		U = c
		D = d
		goto r
	}
	h = S
	i = 1859
	j = c
	k = d
	goto a
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bO, b, ao, ap, d, Q, bP, R, S, aq, T, ar, U, as, V int32
	var at, au, av, bQ, bR, aw, bS, ax, bT, ay, u, az, bU, aA, bV, aB int32
	var v, aC, W, X, aD, bW, aE, aF, Y, k, l, bX, bY, bZ, b0, aG int32
	var Z, w, aH, aI, x, aJ, aa, ab, ac, aK, ad, aL, b1, aM, b2, aN int32
	var ae, b3, aO, b4, aP, o, p, y, af, b5, g, z, b6, b7, b8, aQ int32
	var h, aR, aS, A, B, aT, aU, aV, aW, c, i, b9, aX, aY, aZ, a0 int32
	var a1, a2, ca, ag, cb, q, a3, a4, cc, cd, ce, a5, C, a6, ah, a7 int32
	var a8, a9, e, cf, cg, ai, aj, ba, bb, bc, bd, r, n, be, bf, D int32
	var bg, bh, bi, bj, bk, bl, f, bm, bn, E, bo, ak, ch, al, am, F int32
	var bp, bq, br, j, G, bs, bt, H, bu, bv, I, bw, bx, J, by, bz int32
	var bA, bB, s, K, ci, cj, ck, L, bC, bD, N, bE, bF, O, bG, bH int32
	var P, bI, bJ, bK, bL, bM, t int32
	var bN, cl, cm int64
	_, _ = b8, ck
	an = 0
	bO = m.G0
	b = bO - 112
	m.G0 = b
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	ao = 4
	if ao < l2 {
		goto G
	}
	ap = ao
H:
	d = m.Env.PyTuple_FromArray(m, l1+16, ap+-4)
	a = m.M
	if d == 0 {
		t = an
		goto c
	}
	Q = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cl = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto t
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
L:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
I:
	au = 4
	if l2 < au {
		goto Q
	}
	av = au
R:
	bQ = m.G1
	bR = Fn8934(m, l3, l1+l2<<2, b+64, b+96, av, R, bQ+13383)
	a = m.M
	if bR < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		u = aw
		goto S
	}
	bS = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto T
	}
	bT = m.G11
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
T:
	ay = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	u = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		v = az
		goto U
	}
	bU = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aA {
		goto V
	}
	bV = m.G11
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA + 1
V:
	aB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	v = aB
U:
	if 1 < l2 {
		o = u
		p = v
		goto a
	}
	aC = (2 - l2) & 3
	if aC == 0 {
		Y = l2
		goto W
	}
	W = b + 96 + l2<<2
	X = l2
	aD = aC
X:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW == 0 {
		s = X
		goto d
	}
	aE = X + 1
	aF = aD + -1
	if aF != 0 {
		W = W + 4
		X = aE
		aD = aF
		goto X
	}
	Y = aE
W:
	if uint32(l2+1) < 3 {
		o = u
		p = v
		goto a
	}
	k = b + 96 + Y<<2
	l = Y
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if bX == 0 {
		s = l
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bY != 0 {
		goto Z
	}
	s = l + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 13383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, K+94797, b+32)
	a = m.M
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bM = m.G1
	Fn8838(m, bM+13376, 181, bM+3178)
	a = m.M
	t = an
c:
	m.G0 = b + 112
	return t
G:
	ap = l2
	goto H
aa:
	s = l + 2
	goto d
ab:
	s = l + 3
	goto d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bA {
		t = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = j
	goto c
p:
	j = 0
	goto b
v:
	br = m.G1
	Fn8838(m, br+13376, bq, br+3178)
	a = m.M
	goto p
w:
	if 1073741823 < al {
		j = F
		goto b
	}
	bp = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bp
	if bp != 0 {
		j = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	j = F
	goto b
x:
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ch
	am = ak
	F = 0
	goto w
f:
	bo = m.G1
	Fn8838(m, bo+13376, E, bo+3178)
	a = m.M
	ak = c
	goto x
g:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		j = f
		goto b
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	al = bn
	am = f
	F = f
	goto w
q:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = m.G21
	if cf == cg {
		goto ac
	}
	r = e
	n = 0
	be = -2147483645
	bf = b + 64 | 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	D = Fn8842(m, r, bf, be)
	a = m.M
	if n == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if D != 0 {
		goto ae
	}
	E = 187
	goto f
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a9 = m.G1
	Fn8838(m, a9+13376, a6, a9+3178)
	a = m.M
	if ah != 0 {
		ak = ah
		goto x
	}
	goto p
h:
	i = Fn8966(m, af, -1, 1)
	a = m.M
	if i != 0 {
		goto af
	}
	E = 186
	goto f
ag:
	if 1073741823 < B {
		goto B
	}
	aV = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aW = m.G1
	Fn8838(m, aW+13376, 183, aW+3178)
	a = m.M
	goto p
ah:
	aU = m.Env.PyNumber_Remainder(m, af, y)
	a = m.M
	if aU != 0 {
		c = aU
		goto h
	}
	bq = 185
	goto v
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	h = m.Env.PyNumber_Add(m, g, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	C = g
	a6 = 183
	ah = 0
	goto z
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 13383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, z+94797, b)
	a = m.M
	goto e
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == 0 {
		goto ah
	}
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g != 0 {
		goto ai
	}
	bq = 183
	goto v
s:
	Z = 0
	switch l2 {
	case 0, 1:
		goto al
	case 2:
		aa = Z
		ab = Z
		goto am
	case 3:
		aI = Z
		goto an
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	aI = w
an:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aa = x
	ab = aI
am:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto as
	}
	b1 = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto at
	}
	b2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
at:
	aN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ae = aN
as:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	b3 = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto au
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
au:
	aP = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	o = ae
	p = aP
	goto a
Q:
	av = l2
	goto R
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bZ == 0 {
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b0 == 0 {
		goto ab
	}
	aG = l + 4
	if aG != 2 {
		k = k + 16
		l = aG
		goto Y
	}
	o = u
	p = v
	goto a
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	A = m.Env.PyNumber_Remainder(m, af, h)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == 0 {
		goto ag
	}
	if 1073741823 < B {
		c = A
		goto h
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		c = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = A
	goto h
af:
	b9 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[157])))
	if i != aX {
		goto av
	}
	aZ = 0
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if aZ == 0 {
		goto ax
	}
	f = c
	goto g
ay:
	C = i
	a6 = 186
	ah = c
	goto z
av:
	aY = m.Env.PyUnicode_Contains(m, aX, i)
	a = m.M
	if aY < 0 {
		goto ay
	}
	aZ = base.B2i32(aY != 1)
	goto aw
ax:
	a2 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ag, cb)
	a = m.M
	if q == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		e = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3 + 1
	e = q
	goto q
az:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a4, cd)
	a = m.M
	if ce != 0 {
		goto aA
	}
	E = 187
	goto f
E:
	a5 = Fn8858(m, ag)
	a = m.M
	if a5 != 0 {
		e = a5
		goto q
	}
	E = 187
	goto f
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	r = ai
	n = aj
	be = 4
	bf = b + 64
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		f = D
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		f = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	goto g
}
func Fn9543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, L, N, ad, O, ae, bH, bI, af, bJ, ag, bK, ah int32
	var P, bL, B, bM, bN, bO, C, ai, aj, D, ak, Q, R, al, bP, am int32
	var bQ, an, n, ao, bR, bS, S, bT, q, ap, o, bU, aq, ar, as, bV int32
	var bW, bX, E, at, au, av, aw, bY, bZ, b0, ax, d, b1, b2, F, h int32
	var ay, az, aA, aB, b3, aC, T, b4, aD, r, i, s, aE, aF, aG, e int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, b5, b6, c, aP, U, aQ, aR, aS int32
	var aT, b7, b8, b9, G, aU, aV, aW, aX, aY, ca, V, cb, t, aZ, a0 int32
	var cc, cd, ce, a1, a2, a3, a4, f, a5, cf, W, cg, u, a6, a7, ch int32
	var ci, cj, a8, j, ck, cl, X, Y, a9, ba, bb, bc, p, k, bd, be int32
	var cm, l, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, H, Z, v int32
	var bq, br, bs, bt, bu, w, I, aa, bv, bw, bx, ab, x, by, y, z int32
	var bz, bA, g, J, bB, bC, K, bD, bE, A int32
	var cn int64
	_, _, _ = bO, bU, bX
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cn = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59766
	bU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aq = o + 7248
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 1 {
		goto P
	}
	ar = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	if l2 < 1 {
		goto R
	}
	as = o + 24961
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, o+94797, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	av = m.G1
	Fn9497(m, av+59744, 66, av+4169)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		A = g
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		A = g
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		A = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = g
	goto d
j:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		g = z
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	goto a
b:
	by = m.G1
	Fn9497(m, by+59744, x, by+4169)
	a = m.M
	y = c
	z = 0
	goto j
k:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bx = m.G1
	Fn9497(m, bx+59744, aa, bx+4169)
	a = m.M
	ab = 0
	if I == ab {
		g = ab
		goto a
	}
	y = I
	z = ab
	goto j
l:
	a5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	W = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[165])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cf, W, cg)
	a = m.M
	if u == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		j = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
	j = u
v:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G21
	if ck == cl {
		goto U
	}
	p = f
	k = 0
	bd = -2147483646
	be = b + 64 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cm = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[164])))
	if l == 0 {
		H = p
		Z = j
		v = k
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
W:
	bg = m.Env.PyObject_Vectorcall(m, p, be, bd, l)
	a = m.M
	if k == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if bg != 0 {
		y = c
		z = bg
		goto j
	}
	x = 79
	goto b
e:
	a4 = m.G1
	Fn9497(m, a4+59744, 76, a4+4169)
	a = m.M
	g = 0
	goto a
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G21
	if b1 != b2 {
		goto X
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b3 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[164])))
	if aC == 0 {
		goto aa
	}
	r = F
	i = aC
	s = h
	aE = b + 64
	aF = 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ac:
	e = m.Env.PyObject_Vectorcall(m, r, aE, aF, i)
	a = m.M
	if s == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if e == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
ad:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto p
	}
	U = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aR = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ
ae:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
af:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if G != 0 {
		goto ag
	}
	x = 77
	goto b
ah:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ai
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aw, bZ)
	a = m.M
	if b0 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ax = Fn9494(m, S)
	a = m.M
	if ax == 0 {
		goto e
	}
	d = ax
	goto n
f:
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[162])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[163])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if q == 0 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		d = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	d = q
	goto n
r:
	switch l2 + -1 {
	case 0:
		Q = 0
		goto E
	case 1:
		goto aj
	default:
		goto M
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
s:
	bH = m.G1
	bI = Fn9536(m, l3, l1+l2<<2, b+64, b+56, l2, L, bH+59766)
	a = m.M
	if bI < 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		P = af
		goto ak
	}
	bJ = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ag {
		goto al
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
al:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	P = ah
ak:
	if l2 != 0 {
		n = P
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bL != 0 {
		n = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 59766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+94797, b+32)
	a = m.M
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto t
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if Q != 0 {
		n = Q
		goto f
	}
	bP = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ap
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ap:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	n = an
	goto f
aj:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	Q = D
	goto E
N:
	aq = o + 7675
	goto O
P:
	ar = 1
	goto Q
R:
	as = o + 95378
	goto S
ar:
	w = d
	I = 0
	aa = 76
	goto k
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	w = F
	I = 0
	aa = 76
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	b4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[164])))
	if aD == T {
		goto ar
	}
	r = d
	i = aD
	s = T
	aE = b + 68
	aF = -2147483648
	goto ab
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aY = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[162])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[168])))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ca, V, cb)
	a = m.M
	if t == 0 {
		goto as
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		f = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
	f = t
	goto l
as:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto H
	}
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a0, cd)
	a = m.M
	if ce != 0 {
		goto at
	}
	x = 79
	goto b
H:
	a1 = Fn9494(m, V)
	a = m.M
	if a1 != 0 {
		f = a1
		goto l
	}
	x = 79
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
w:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if v == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bu = 79
	if Z == 0 {
		x = bu
		goto b
	}
	w = Z
	I = c
	aa = bu
	goto k
J:
	bp = 0
	H = f
	Z = bp
	v = bp
	goto w
T:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a7, ci)
	a = m.M
	if cj == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn9494(m, W)
	a = m.M
	if a8 == 0 {
		goto J
	}
	j = a8
	goto v
U:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	p = X
	k = Y
	bd = 3
	be = b + 64
	goto V
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, bK, b, K, L, N, af, O, ag, P, ah, Q, ai, R, aj, bL int32
	var ak, bM, al, bN, am, bO, an, r, ao, bP, ap, bQ, aq, s, ar, bR int32
	var as, bS, at, t, bT, S, bU, T, u, au, av, v, aw, ax, ay, w int32
	var az, U, V, W, X, aA, Y, aB, bV, aC, bW, aD, Z, bX, aE, bY int32
	var aF, aa, bZ, aG, b0, aH, n, b1, aI, aJ, b2, b3, b4, g, h, i int32
	var b5, aK, ab, c, b6, aL, b7, b8, aM, aN, b9, aO, ca, aP, cb, cc int32
	var aQ, cd, aR, ce, aS, cf, cg, aT, ch, aU, ci, aV, cj, ck, aW, cl int32
	var aX, cm, aY, cn, co, cp, cq, aZ, a0, cr, ac, cs, o, a1, a2, ct int32
	var cu, cv, a3, e, cw, cx, ad, ae, a4, a5, a6, a7, j, a8, p, a9 int32
	var f, ba, bb, bc, bd, x, cy, be, cz, bf, cA, cB, bg, y, bh, bi int32
	var bj, bk, bl, d, bm, k, z, bn, bo, A, bp, bq, B, br, bs, C int32
	var bt, bu, D, bv, bw, bx, E, cC, cD, cE, F, by, bz, G, bA, bB int32
	var H, bC, bD, I, bE, bF, J, bG, bH, bI, q int32
	var bJ, cF, cG, cH int64
	_, _, _ = b1, b4, cE
	l = 0
	bK = m.G0
	b = bK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	K = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == l {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aI = n + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 2 {
		goto I
	}
	aJ = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, n+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bI = m.G1
	Fn9972(m, bI+71743, 277, bI+3962)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, E+94797, b+32)
	a = m.M
	goto e
b:
	b5 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[172])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aL == 0 {
		goto K
	}
	b7 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, ab)
	a = m.M
	aM = b7
L:
	aN = 0
	if aN <= aM {
		goto M
	}
	d = 284
a:
	bm = m.G1
	Fn9972(m, bm+71743, d, bm+3962)
	a = m.M
	k = aN
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		q = k
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		q = k
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = k
	goto d
o:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = l
		W = T
		goto w
	case 1:
		ax = l
		ay = T
		goto x
	case 2:
		av = l
		goto y
	case 3:
		goto N
	default:
		goto F
	}
p:
	bL = m.G1
	ak = 0
	bM = Fn10018(m, l3, l1+l2<<2, b+64, b+96, l2, L, bL+74495, ak)
	a = m.M
	if bM < ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		r = al
		goto O
	}
	bN = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < am {
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = am + 1
P:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	r = an
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		s = ao
		goto Q
	}
	bP = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ap {
		goto R
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ap + 1
R:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	s = aq
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != 0 {
		t = ar
		goto S
	}
	bR = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < as {
		goto T
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = as + 1
T:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	t = at
S:
	if 1 < uint32(l2) {
		g = s
		h = t
		i = r
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bx = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		g = s
		h = t
		i = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bU == 0 {
		bx = S
		goto u
	}
	g = s
	h = t
	i = r
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto q
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto s
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto t
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if W != 0 {
		Z = W
		goto ab
	}
	bV = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aC {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	Z = aD
ab:
	if U != 0 {
		aa = U
		goto ad
	}
	bX = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aE {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE + 1
ae:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	aa = aF
ad:
	if V != 0 {
		g = aa
		h = V
		i = Z
		goto b
	}
	bZ = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aG {
		goto af
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG + 1
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	g = aa
	h = aH
	i = Z
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	U = ay
	V = ax
	W = w
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ax = av
	ay = v
	goto x
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	av = u
	goto y
G:
	aI = n + 7675
	goto H
I:
	aJ = 2
	goto J
K:
	b8 = m.Env.PyObject_SetAttr(m, c, aK, ab)
	a = m.M
	aM = b8
	goto L
M:
	b9 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[173])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aP == 0 {
		goto aj
	}
	cb = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, i)
	a = m.M
	aQ = cb
ak:
	if 0 <= aQ {
		goto al
	}
	d = 285
	goto a
aj:
	cc = m.Env.PyObject_SetAttr(m, c, aO, i)
	a = m.M
	aQ = cc
	goto ak
al:
	cd = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aS == 0 {
		goto am
	}
	cf = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, g)
	a = m.M
	aT = cf
an:
	if 0 <= aT {
		goto ao
	}
	d = 286
	goto a
am:
	cg = m.Env.PyObject_SetAttr(m, c, aR, g)
	a = m.M
	aT = cg
	goto an
ao:
	ch = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[175])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aV == 0 {
		goto ap
	}
	cj = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = cj
aq:
	if 0 <= aW {
		goto ar
	}
	d = 287
	goto a
ap:
	ck = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = ck
	goto aq
ar:
	cl = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[176])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aY == 0 {
		goto as
	}
	cn = m.G5
	co = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, cn)
	a = m.M
	aZ = co
at:
	if 0 <= aZ {
		goto au
	}
	d = 288
	goto a
as:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, c, aX, cp)
	a = m.M
	aZ = cq
	goto at
au:
	a0 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[177])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[178])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if o == 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		e = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
	e = o
z:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G21
	if cw == cx {
		goto aw
	}
	j = 0
	a8 = b + 68
	p = e
	a9 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = Fn9965(m, p, a8, a9)
	a = m.M
	if j == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	x = 289
	if f == 0 {
		d = x
		goto a
	}
	cy = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[179])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bf == 0 {
		goto ay
	}
	cA = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, f)
	a = m.M
	bg = cA
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg < 0 {
		goto aA
	}
	if 1073741823 < y {
		goto B
	}
	bh = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		k = bi
		goto v
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	k = bk
	goto v
av:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto C
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv != 0 {
		goto aB
	}
	d = 289
	goto a
C:
	a3 = Fn9974(m, ac)
	a = m.M
	if a3 != 0 {
		e = a3
		goto z
	}
	d = 289
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	j = ae
	a8 = b + 64
	p = ad
	a9 = 2
	goto ax
ay:
	cB = m.Env.PyObject_SetAttr(m, c, be, f)
	a = m.M
	bg = cB
	goto az
aA:
	if 1073741823 < y {
		d = x
		goto a
	}
	bl = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = x
	goto a
}
func Fn10039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bO, b, K, s, L, an, N, ao, O, ap, P, aq, Q, ar, bP int32
	var bQ, R, as, S, T, U, at, au, av, V, W, bR, aw, ax, bS, bT int32
	var X, ay, Y, az, bU, aA, bV, bW, aB, bX, aC, bY, aD, t, aE, bZ int32
	var aF, b0, aG, u, aH, b1, aI, b2, aJ, v, aK, Z, aa, aL, b3, aM int32
	var aN, ab, g, h, b4, b5, b6, b7, aO, ac, w, aP, aQ, x, aR, aS int32
	var aT, y, aU, ad, ae, af, ag, aV, ah, aW, b8, aX, b9, aY, ai, ca int32
	var aZ, cb, a0, aj, cc, a1, cd, a2, j, k, l, a3, ce, cf, ak, cg int32
	var n, a4, o, ch, a5, a6, ci, cj, ck, a7, cl, cm, cn, a8, d, co int32
	var cp, al, am, a9, ba, bb, bc, e, c, bd, be, cq, f, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, p, z, bs, bt, A, bu int32
	var bv, B, bw, bx, C, by, bz, D, bA, bB, q, E, cr, cs, ct, F int32
	var bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, J, bK, bL, bM, r int32
	var bN, cu, cv, cw int64
	_, _, _ = ch, ck, ct
	i = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	K = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == i {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a5 = o + 7248
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 2 {
		goto J
	}
	a6 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, o+94797, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bM = m.G1
	Fn9972(m, bM+37428, 420, bM+3962)
	a = m.M
	r = 0
f:
	m.G0 = b + 128
	return r
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+94797, b+32)
	a = m.M
	goto d
L:
	q = h + 2
	goto b
M:
	q = h + 3
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		r = p
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		r = p
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		r = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = p
	goto f
a:
	br = m.G1
	Fn9972(m, br+37428, 429, br+3962)
	a = m.M
	p = 0
	goto x
o:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G21
	if co == cp {
		goto N
	}
	e = d
	c = 0
	bd = b + 64 | 4
	be = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cq = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[180])))
	if f == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
Q:
	bg = m.Env.PyObject_Vectorcall(m, e, bd, be, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bg == 0 {
		goto a
	}
	p = bg
	goto x
R:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, a7, cm)
	a = m.M
	if cn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a8 = Fn9974(m, ak)
	a = m.M
	if a8 == 0 {
		goto a
	}
	d = a8
	goto o
c:
	a3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[177])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[178])))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cf, ak, cg)
	a = m.M
	if n == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		d = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
	d = n
	goto o
r:
	ac = 0
	switch l2 + -2 {
	case 0:
		ad = i
		ae = ac
		af = ac
		goto A
	case 1:
		aS = ac
		aT = i
		goto B
	case 2:
		aQ = i
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&4 == 0 {
		goto U
	}
	R = l2 << 2
	as = l1 + R
	S = b + 64 + R
	T = 0
V:
	U = T << 2
	at = *(*int32)(unsafe.Add(a, uint32(l3+16+U)))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au == 0 {
		goto W
	}
	av = au
	V = S + 4
	W = b + 96 + R
X:
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if bR == at {
		goto Y
	}
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax != 0 {
		av = ax
		V = V + aw
		W = W + aw
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bS = m.G1
	bT = Fn10019(m, at, b+64, S, b+124, bS+37571)
	a = m.M
	switch bT + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	aA = T + 1
	if aA != s {
		T = aA
		goto V
	}
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		t = aB
		goto ab
	}
	bX = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aC {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	t = aD
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE != 0 {
		u = aE
		goto ad
	}
	bZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aF {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	u = aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		v = aH
		goto af
	}
	b1 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aI {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aI + 1
ag:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	v = aJ
af:
	if 1 < l2 {
		j = v
		k = t
		l = u
		goto c
	}
	aK = (2 - l2) & 3
	if aK == 0 {
		ab = l2
		goto ah
	}
	Z = b + 96 + l2<<2
	aa = l2
	aL = aK
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == 0 {
		q = aa
		goto b
	}
	aM = aa + 1
	aN = aL + -1
	if aN != 0 {
		Z = Z + 4
		aa = aM
		aL = aN
		goto ai
	}
	ab = aM
ah:
	if uint32(l2+1) < 3 {
		j = v
		k = t
		l = u
		goto c
	}
	g = b + 96 + ab<<2
	h = ab
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 == 0 {
		q = h
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b5 != 0 {
		goto ak
	}
	q = h + 1
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
U:
	bV = m.G1
	bW = Fn10020(m, l3, b+64, b+96, l2, s, bV+37571, 1)
	a = m.M
	if bW < 0 {
		goto d
	}
	goto aa
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(as+U)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bU<<2))) = Y
	goto D
Y:
	X = *(*int32)(unsafe.Add(a, uint32(as+U)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto D
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b6 == 0 {
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b7 == 0 {
		goto M
	}
	aO = h + 4
	if aO != 2 {
		g = g + 16
		h = aO
		goto aj
	}
	j = v
	k = t
	l = u
	goto c
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	if ae != 0 {
		ai = ae
		goto au
	}
	b8 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto av
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	ai = aY
au:
	if af != 0 {
		aj = af
		goto aw
	}
	ca = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aZ {
		goto ax
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aZ + 1
ax:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	aj = a0
aw:
	if ad != 0 {
		j = ad
		k = ai
		l = aj
		goto c
	}
	cc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < a1 {
		goto ay
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = a1 + 1
ay:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	j = a2
	k = ai
	l = aj
	goto c
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	ad = aT
	ae = y
	af = aS
	goto A
C:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aS = x
	aT = aQ
	goto B
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aQ = w
	goto C
H:
	a5 = o + 7675
	goto I
J:
	a6 = 2
	goto K
N:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = al
	c = am
	bd = b + 64
	be = 2
	goto O
P:
	if c == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn10128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bJ, b, H, r, I, ak, J, al, K, am, L, an, N, ao, bK int32
	var bL, O, ap, P, Q, R, aq, ar, as, S, T, bM, at, au, bN, bO int32
	var U, av, V, aw, bP, ax, bQ, bR, ay, bS, az, bT, aA, s, aB, bU int32
	var aC, bV, aD, t, bW, bX, aE, bY, bZ, aF, W, X, aG, b0, aH, aI int32
	var Y, g, h, b1, b2, b3, b4, aJ, Z, aa, aK, aL, u, aM, aN, aO int32
	var v, aP, ab, aQ, ac, ad, aR, ae, aS, b5, aT, b6, aU, af, b7, aV int32
	var b8, aW, ag, b9, aX, ca, cb, i, j, aY, cc, cd, ah, ce, k, aZ int32
	var l, cf, a0, a1, cg, ch, ci, a2, cj, ck, cl, a3, d, cm, cn, ai int32
	var aj, a4, a5, a6, a7, e, c, a8, a9, co, f, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, n, w, bn, bo, x, bp, bq, y int32
	var br, bs, z, bt, bu, A, bv, bw, o, B, cp, cq, cr, C, bx, by int32
	var D, bz, bA, E, bB, bC, F, bD, bE, G, bF, bG, bH, p int32
	var bI, cs, ct, cu int64
	_, _, _ = cf, ci, cr
	q = 0
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	H = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == q {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	cf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a0 = l + 7248
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 2 {
		goto J
	}
	a1 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+94797, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	bH = m.G1
	Fn10076(m, bH+35531, 142, bH+4010)
	a = m.M
	p = 0
f:
	m.G0 = b + 128
	return p
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, B+94797, b+32)
	a = m.M
	goto d
L:
	o = h + 2
	goto b
M:
	o = h + 3
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		p = n
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		p = n
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		p = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = n
	goto f
a:
	bm = m.G1
	Fn10076(m, bm+35531, 151, bm+4010)
	a = m.M
	n = 0
	goto x
o:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G21
	if cm == cn {
		goto N
	}
	e = d
	c = 0
	a8 = -2147483647
	a9 = b + 64 | 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	co = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[184])))
	if f == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
Q:
	bb = m.Env.PyObject_Vectorcall(m, e, a9, a8, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bb == 0 {
		goto a
	}
	n = bb
	goto x
R:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto S
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a3 = Fn10078(m, ah)
	a = m.M
	if a3 == 0 {
		goto a
	}
	d = a3
	goto o
c:
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[185])))
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ah, ce)
	a = m.M
	if k == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
	d = k
	goto o
r:
	Z = 1
	switch l2 + -2 {
	case 0:
		ab = q
		aQ = Z
		ac = 0
		goto A
	case 1:
		aN = q
		aO = Z
		goto B
	case 2:
		aL = Z
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+87)))
	if bL&4 == 0 {
		goto U
	}
	O = l2 << 2
	ap = l1 + O
	P = b + 64 + O
	Q = 0
V:
	R = Q << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar == 0 {
		goto W
	}
	as = ar
	S = P + 4
	T = b + 96 + O
X:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if bM == aq {
		goto Y
	}
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au != 0 {
		as = au
		S = S + at
		T = T + at
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bN = m.G1
	bO = Fn10123(m, aq, b+64, P, b+124, bN+35679)
	a = m.M
	switch bO + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	ax = Q + 1
	if ax != r {
		Q = ax
		goto V
	}
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay != 0 {
		s = ay
		goto ab
	}
	bS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < az {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = az + 1
ac:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	s = aA
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		t = aB
		goto ad
	}
	bU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aC {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aC + 1
ae:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	t = aD
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bW != 0 {
		goto af
	}
	bX = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aE {
		goto ag
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE + 1
ag:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
af:
	if 1 < l2 {
		i = t
		j = s
		goto c
	}
	aF = (2 - l2) & 3
	if aF == 0 {
		Y = l2
		goto ah
	}
	W = b + 96 + l2<<2
	X = l2
	aG = aF
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b0 == 0 {
		o = X
		goto b
	}
	aH = X + 1
	aI = aG + -1
	if aI != 0 {
		W = W + 4
		X = aH
		aG = aI
		goto ai
	}
	Y = aH
ah:
	if uint32(l2+1) < 3 {
		i = t
		j = s
		goto c
	}
	g = b + 96 + Y<<2
	h = Y
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b1 == 0 {
		o = h
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b2 != 0 {
		goto ak
	}
	o = h + 1
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto v
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto w
U:
	bQ = m.G1
	bR = Fn10124(m, l3, b+64, b+96, l2, r, bQ+35679, 1)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto aa
Z:
	V = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bP<<2))) = V
	goto D
Y:
	U = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	goto D
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b3 == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b4 == 0 {
		goto M
	}
	aJ = h + 4
	if aJ != 2 {
		g = g + 16
		h = aJ
		goto aj
	}
	i = t
	j = s
	goto c
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ac != 0 {
		af = ac
		goto au
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto av
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
av:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	af = aU
au:
	if ab != 0 {
		ag = ab
		goto aw
	}
	b7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aV {
		goto ax
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV + 1
ax:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	ag = aW
aw:
	if aQ == 0 {
		i = ag
		j = af
		goto c
	}
	b9 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aX {
		goto ay
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aX + 1
ay:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = ag
	j = af
	goto c
B:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	ab = aN
	aQ = aO
	ac = v
	goto A
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aN = u
	aO = aL
	goto B
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aL = 0
	goto C
H:
	a0 = l + 7675
	goto I
J:
	a1 = 2
	goto K
N:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = ai
	c = aj
	a8 = 2
	a9 = b + 64
	goto O
P:
	if c == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, aq, bO, ar, o, as, bP, p, at, q, au, bQ, r, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, aH, bW, aI, aJ int32
	var bX, x, aK, aL, bY, y, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, k, A, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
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
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 7248
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+94797, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	bI = m.G1
	Fn10200(m, bI+70048, 194, bI+1213)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24961
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+94797, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+45664)
	a = m.M
	d = 203
a:
	bi = m.G1
	Fn10200(m, bi+70048, d, bi+1213)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+74495)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		o = ap
		goto O
	}
	bN = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aq {
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq + 1
P:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	o = ar
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		q = as
		goto Q
	}
	bP = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[191])))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
Q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au != 0 {
		s = au
		goto S
	}
	bQ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[191])))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	s = r
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = q
	k = o
	A = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aJ = ab
		goto ad
	}
	bV = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aH {
		goto ae
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH + 1
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
ad:
	if aa != 0 {
		aL = aa
		goto af
	}
	bX = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[191])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aL = x
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bY = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[191])))
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aN = y
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aL
	k = aJ
	A = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 7675
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[192])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[193])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 203
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[194])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[195])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483644), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[196])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 204
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, o, aq, p, ar, bO, q, as, r, at, bP, au, bQ, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, x, aH, aI, bW int32
	var y, aJ, aK, bX, aL, bY, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, A, k, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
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
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 7248
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+94797, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	bI = m.G1
	Fn10200(m, bI+72716, 487, bI+1213)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24961
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+94797, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+45664)
	a = m.M
	d = 496
a:
	bi = m.G1
	Fn10200(m, bi+72716, d, bi+1213)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+74495)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		p = ap
		goto O
	}
	bN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[191])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		r = ar
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[191])))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		s = at
		goto S
	}
	bP = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < au {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	s = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = r
	A = p
	k = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aI = ab
		goto ad
	}
	bV = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[191])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aI = x
ad:
	if aa != 0 {
		aK = aa
		goto af
	}
	bW = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[191])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aK = y
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bX = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aL {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aL + 1
ai:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = aM
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aK
	A = aI
	k = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 7675
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[192])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[193])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 496
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[201])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[195])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[202])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 497
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, bL, b, K, L, N, af, O, ag, P, ah, Q, ai, R, aj, S int32
	var bM, bN, ak, bO, al, bP, am, r, an, bQ, ao, bR, ap, s, aq, bS int32
	var ar, bT, as, t, bU, T, bV, U, u, at, au, v, av, aw, ax, w int32
	var ay, V, W, X, Y, az, Z, aA, bW, aB, bX, aC, aa, bY, aD, bZ int32
	var aE, ab, b0, aF, b1, aG, n, b2, aH, aI, b3, b4, b5, g, h, i int32
	var b6, aJ, aK, c, b7, aL, b8, b9, aM, aN, ca, aO, cb, aP, cc, cd int32
	var aQ, ce, aR, cf, aS, cg, ch, aT, ci, aU, cj, aV, ck, cl, aW, cm int32
	var aX, cn, aY, co, cp, cq, cr, aZ, a0, cs, ac, ct, o, a1, a2, cu int32
	var cv, cw, a3, e, cx, cy, ad, ae, a4, a5, a6, a7, j, a8, p, a9 int32
	var ba, f, bb, bc, bd, be, x, cz, bf, cA, bg, cB, cC, bh, y, bi int32
	var bj, bk, bl, bm, d, bn, k, z, bo, bp, A, bq, br, B, bs, bt int32
	var C, bu, bv, D, bw, bx, by, E, cD, cE, cF, F, bz, bA, G, bB int32
	var bC, H, bD, bE, I, bF, bG, J, bH, bI, bJ, q int32
	var bK, cG, cH, cI int64
	_, _, _ = b2, b5, cF
	l = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	K = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == l {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	b2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aH = n + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 2 {
		goto I
	}
	aI = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, n+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bJ = m.G1
	Fn10677(m, bJ+72096, 431, bJ+4210)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, E+94797, b+32)
	a = m.M
	goto e
b:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[206])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aL == 0 {
		goto K
	}
	b8 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, aK)
	a = m.M
	aM = b8
L:
	aN = 0
	if aN <= aM {
		goto M
	}
	d = 438
a:
	bn = m.G1
	Fn10677(m, bn+72096, d, bn+4210)
	a = m.M
	k = aN
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		q = k
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		q = k
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = k
	goto d
o:
	U = 0
	switch l2 + -2 {
	case 0:
		V = U
		W = l
		X = U
		goto w
	case 1:
		aw = l
		ax = U
		goto x
	case 2:
		au = l
		goto y
	case 3:
		goto N
	default:
		goto F
	}
p:
	S = 0
	bM = m.G1
	bN = Fn10779(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bM+74495, S)
	a = m.M
	if bN < S {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		r = ak
		goto O
	}
	bO = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto P
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	r = am
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		s = an
		goto Q
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto R
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	s = ap
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		t = aq
		goto S
	}
	bS = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto T
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
T:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	t = as
S:
	if 1 < uint32(l2) {
		g = s
		h = t
		i = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		by = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		g = s
		h = t
		i = r
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bV == 0 {
		by = T
		goto u
	}
	g = s
	h = t
	i = r
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto q
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto s
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if X != 0 {
		aa = X
		goto ab
	}
	bW = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aB {
		goto ac
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB + 1
ac:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aa = aC
ab:
	if V != 0 {
		ab = V
		goto ad
	}
	bY = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aD {
		goto ae
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aD + 1
ae:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ab = aE
ad:
	if W != 0 {
		g = ab
		h = W
		i = aa
		goto b
	}
	b0 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aF {
		goto af
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	g = ab
	h = aG
	i = aa
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	V = ax
	W = aw
	X = w
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aw = au
	ax = v
	goto x
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	au = u
	goto y
G:
	aH = n + 7675
	goto H
I:
	aI = 2
	goto J
K:
	b9 = m.Env.PyObject_SetAttr(m, c, aJ, aK)
	a = m.M
	aM = b9
	goto L
M:
	ca = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[207])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aP == 0 {
		goto aj
	}
	cc = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, i)
	a = m.M
	aQ = cc
ak:
	if 0 <= aQ {
		goto al
	}
	d = 439
	goto a
aj:
	cd = m.Env.PyObject_SetAttr(m, c, aO, i)
	a = m.M
	aQ = cd
	goto ak
al:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[208])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aS == 0 {
		goto am
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, g)
	a = m.M
	aT = cg
an:
	if 0 <= aT {
		goto ao
	}
	d = 440
	goto a
am:
	ch = m.Env.PyObject_SetAttr(m, c, aR, g)
	a = m.M
	aT = ch
	goto an
ao:
	ci = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[209])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aV == 0 {
		goto ap
	}
	ck = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = ck
aq:
	if 0 <= aW {
		goto ar
	}
	d = 441
	goto a
ap:
	cl = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = cl
	goto aq
ar:
	cm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[210])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aY == 0 {
		goto as
	}
	co = m.G5
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, co)
	a = m.M
	aZ = cp
at:
	if 0 <= aZ {
		goto au
	}
	d = 442
	goto a
as:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aX, cq)
	a = m.M
	aZ = cr
	goto at
au:
	a0 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[211])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[212])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if o == 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		e = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
	e = o
z:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cy = m.G21
	if cx == cy {
		goto aw
	}
	j = 0
	a8 = b + 68
	p = e
	a9 = -2147483648
ax:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = Fn10663(m, p, a8, a9)
	a = m.M
	if j == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	x = 443
	if f == 0 {
		d = x
		goto a
	}
	cz = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[213])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bg == 0 {
		goto ay
	}
	cB = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, f)
	a = m.M
	bh = cB
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh < 0 {
		goto aA
	}
	if 1073741823 < y {
		goto B
	}
	bi = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		k = bj
		goto v
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	k = bl
	goto v
av:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto C
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, a2, cv)
	a = m.M
	if cw != 0 {
		goto aB
	}
	d = 443
	goto a
C:
	a3 = Fn10680(m, ac)
	a = m.M
	if a3 != 0 {
		e = a3
		goto z
	}
	d = 443
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	j = ae
	a8 = b + 64
	p = ad
	a9 = 1
	goto ax
ay:
	cC = m.Env.PyObject_SetAttr(m, c, bf, f)
	a = m.M
	bh = cC
	goto az
aA:
	if 1073741823 < y {
		d = x
		goto a
	}
	bm = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = x
	goto a
}
