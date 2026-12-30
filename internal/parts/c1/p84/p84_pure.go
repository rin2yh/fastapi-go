//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p83"
	"unsafe"
)

func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bC, b, bD, aa, ab, an, bE, bF, t, L, bG, bH, bI, N, ao int32
	var q, z, ap, O, bJ, bK, bL, aq, ar, as, bM, ac, bN, A, at, au int32
	var bO, bP, bQ, av, f, aw, bR, bS, ax, ay, az, aA, aB, P, aC, bT int32
	var aD, bU, ad, Q, R, S, aE, T, e, B, aF, k, d, c, bV, bW int32
	var aG, bX, ae, aH, af, aI, ag, aJ, ah, aK, aL, bY, bZ, b0, aM, aN int32
	var l, b1, aO, b2, aP, b3, b4, u, U, b5, b6, b7, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, v, cc, cd, ce, aU, aV, aW, cf, cg, ch, n, C int32
	var aX, aY, aZ, ci, ai, cj, D, a0, a1, ck, cl, cm, a2, r, cn, a3 int32
	var a4, o, a5, a6, a7, a8, a9, co, aj, cp, E, ba, bb, bc, cq, cr int32
	var cs, ak, ct, F, al, bd, be, cu, bf, bg, V, G, W, X, Y, bh int32
	var bi, bj, bk, bl, bm, g, h, i, j, p, bn, bo, bp, bq, br, w int32
	var x, y, bs, H, I, J, bt, bu, bv, bw, bx, by, s, Z, bz, bA int32
	var bB, K int32
	var cv int64
	_, _ = bI, bL
	am = 0
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bD = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == am {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 11915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 95378
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, O+94797, b)
	a = m.M
b:
	bB = m.G1
	Fn969(m, bB+11896, 100, bB+4316)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		K = s
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		K = s
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		K = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = s
	goto e
K:
	as = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	ac = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		f = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	f = A
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G30
	if aw == bR {
		goto M
	}
	bS = m.G31
	if aw != bS {
		goto N
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 1073741823 {
		goto O
	}
	T = 0
	e = f
	B = 0
h:
	aF = 0
	k = T
	d = aF
	c = aF
f:
	if B != 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV != bW {
		goto Q
	}
	if aG <= k {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bX+k<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aH < 1073741824 {
		ag = ae
		aJ = aH
		goto r
	}
	ah = ae
s:
	n = ah
	C = k + 1
R:
	if d == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ai, cj)
	a = m.M
	if D == 0 {
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		r = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	r = D
t:
	cn = m.Env.PyObject_GetOptionalAttr(m, q, n, b+64)
	a = m.M
	if cn != 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
U:
	o = r
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if c == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a9 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, co, aj, cp)
	a = m.M
	if E == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if ba < 1073741824 {
		goto X
	}
	if o == E {
		k = C
		d = n
		c = o
		goto f
	}
k:
	be = 0
	cu = m.Env.PyDict_SetItem(m, z, n, o)
	a = m.M
	if be <= cu {
		k = C
		d = n
		c = o
		goto f
	}
	bf = be
	bg = 105
Y:
	g = bf
	h = bg
	i = n
	j = o
	p = e
a:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if g == 0 {
		w = h
		x = i
		y = j
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		w = h
		x = i
		y = j
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		w = h
		x = i
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = h
	x = i
	y = j
c:
	bs = m.G1
	Fn969(m, bs+11896, w, bs+4316)
	a = m.M
	H = x
	I = y
	J = 0
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if H == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if I == 0 {
		s = J
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		s = J
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		s = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto d
aa:
	if t == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto K
	}
	ap = m.G1
	Fn969(m, ap+11896, 101, ap+4316)
	a = m.M
	s = 0
	goto d
o:
	if l2 != 1 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	q = N
	goto m
p:
	bE = m.G1
	bF = Fn1066(m, l3, l1+l2<<2, b+64, b+76, l2, aa, bE+11915)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bF < 0 {
		goto aa
	}
	if l2 != 0 {
		q = t
		goto m
	}
	if t != 0 {
		q = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 11915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 95378
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, L+94797, b+32)
	a = m.M
	goto b
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto p
x:
	br = 0
	w = 102
	x = br
	y = br
	goto c
L:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, au, bP)
	a = m.M
	if bQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn972(m, ac)
	a = m.M
	if av == 0 {
		goto x
	}
	f = av
	goto q
y:
	g = 0
	h = bk
	i = bj
	j = bl
	p = bm
	goto a
z:
	bj = n
	bk = 103
	bl = c
	bm = e
	goto y
n:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Y != 0 {
		bj = V
		bk = W
		bl = X
		bm = Y
		goto y
	}
	w = W
	x = V
	y = X
	goto c
B:
	if 1073741823 < ad {
		T = Q
		e = R
		B = S
		goto h
	}
	aE = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		T = Q
		e = R
		B = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	T = Q
	e = R
	B = S
	goto h
N:
	aA = 0
	aB = 102
	P = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if P != 0 {
		goto ae
	}
	aC = 0
	V = aC
	G = f
	W = aB
	X = aA
	Y = aC
	goto n
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = 0
	ad = ay
	Q = az
	R = f
	S = az
	goto B
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aD == 0 {
		V = 0
		G = f
		W = aB
		X = aA
		Y = P
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bU
	Q = -1
	R = P
	S = aD
	goto B
C:
	bf = 0
	bg = 104
	goto Y
g:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto af
	}
	w = 107
	x = d
	y = c
	goto c
P:
	aK = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aK != 0 {
		n = aK
		C = k
		goto R
	}
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto g
	}
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn993(m, aL, bZ)
	a = m.M
	if b0 != 0 {
		goto ag
	}
	g = 0
	h = 102
	i = d
	j = c
	p = e
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
	ah = ag
	goto s
Q:
	if aG <= k {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+16+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		ah = af
		goto s
	}
	ag = af
	aJ = aI
	goto r
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
af:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ah
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, q, aO)
	a = m.M
	u = b3
ai:
	U = 107
	if u != 0 {
		goto aj
	}
	g = 0
	h = U
	i = d
	j = c
	p = l
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, q, aO)
	a = m.M
	u = b4
	goto ai
aj:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b7 = m.Env.PyDict_SetItem(m, l, b6, u)
	a = m.M
	if b7 < 0 {
		g = u
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aT == 0 {
		goto ak
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, aS)
	a = m.M
	v = ca
al:
	if v != 0 {
		goto am
	}
	g = 0
	h = 108
	i = d
	j = c
	p = l
	goto a
ak:
	cb = m.Env.PyObject_GetAttr(m, q, aS)
	a = m.M
	v = cb
	goto al
am:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[5])))
	ce = m.Env.PyDict_SetItem(m, l, cd, v)
	a = m.M
	if ce < 0 {
		g = v
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	aW = 0
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[6])))
	ch = m.Env.PyDict_SetItem(m, l, cg, z)
	a = m.M
	if aW <= ch {
		H = d
		I = c
		J = l
		goto Z
	}
	g = aW
	h = U
	i = d
	j = c
	p = l
	goto a
S:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto an
	}
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a1, cl)
	a = m.M
	if cm == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	a2 = Fn972(m, ai)
	a = m.M
	if a2 == 0 {
		goto z
	}
	r = a2
	goto t
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 != 0 {
		o = a4
		goto V
	}
	V = n
	G = r
	W = 103
	X = c
	Y = e
	goto n
G:
	if 1073741823 < al {
		goto H
	}
	bd = al + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
W:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ao
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, bc, cr)
	a = m.M
	if cs == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	ak = Fn972(m, aj)
	a = m.M
	if ak == 0 {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = ak
	al = ct
	goto G
X:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	F = E
	al = bb
	goto G
H:
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
	goto k
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, S, bj, D, E, T, F, U, bk, bl, V, bm, W, bn, X int32
	var G, bo, u, bp, bq, br, v, Y, Z, w, aa, H, I, ab, bs, ac int32
	var bt, ad, c, bu, ae, bv, bw, bx, by, j, bz, af, ag, ah, bA, bB int32
	var bC, x, ai, aj, ak, al, am, an, ao, ap, k, n, bD, J, y, aq int32
	var d, ar, bE, K, bF, o, as, at, bG, bH, bI, au, f, bJ, bK, L int32
	var N, av, aw, ax, ay, l, p, az, aA, aB, q, aC, aD, aE, aF, aG int32
	var bL, O, bM, r, aH, aI, bN, bO, bP, aJ, g, bQ, bR, P, Q, aK int32
	var aL, aM, aN, h, e, aO, aP, bS, i, aQ, z, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var bb, s, A, bc, bd, B, be, bf, C, bg, bh, t int32
	var bT int64
	_, _, _ = br, bz, bC
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 46299
	bz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	af = j + 7248
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto O
	}
	ag = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto Q
	}
	ah = j + 24961
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, j+94797, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	ak = m.G1
	Fn969(m, ak+46280, 500, ak+4316)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
p:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		t = s
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		t = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto b
r:
	bb = m.G1
	Fn969(m, bb+46280, a9, bb+4316)
	a = m.M
	s = 0
	A = ba
	goto p
s:
	a9 = 503
	ba = c
	goto r
t:
	if am == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto T
	}
	d = c
g:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if o == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		f = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	f = o
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G21
	if bJ == bK {
		goto V
	}
	l = 0
	p = f
	az = b + 68
	aA = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aB = 0
	q = Fn965(m, p, az, aA, aB)
	a = m.M
	if l == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto i
	}
	aG = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bL, O, bM)
	a = m.M
	if r == 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = m.G21
	if bQ == bR {
		goto Y
	}
	h = g
	e = 0
	aO = b + 68
	aP = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bS = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[11])))
	if i == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
ab:
	z = m.Env.PyObject_Vectorcall(m, h, aO, aP, i)
	a = m.M
	if e == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if z != 0 {
		goto ac
	}
	aX = m.G1
	Fn969(m, aX+46280, 505, aX+4316)
	a = m.M
z:
	R = 0
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	s = R
	A = d
	goto p
ad:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto s
	}
	am = al
	goto t
c:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
ae:
	bv = m.G12
	if c == bv {
		goto C
	}
	bw = m.G11
	if c == bw {
		goto C
	}
	bx = m.G5
	if c != bx {
		goto ad
	}
C:
	by = m.G12
	am = base.B2i32(c == by)
	goto t
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto D
	case 1:
		goto af
	default:
		goto L
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	bk = m.G1
	bl = Fn1066(m, l3, l1+l2<<2, b+64, b+56, l2, D, bk+46299)
	a = m.M
	if bl < 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		G = V
		goto ag
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto ah
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
ah:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	G = X
ag:
	if l2 != 0 {
		c = G
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo != 0 {
		c = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+94797, b+32)
	a = m.M
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		c = H
		goto c
	}
	bs = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ac {
		goto al
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac + 1
al:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	c = ad
	goto c
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto D
M:
	af = j + 7675
	goto N
O:
	ag = 1
	goto P
Q:
	ah = j + 95378
	goto R
E:
	if 1073741823 < J {
		d = y
		goto g
	}
	aq = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = y
	goto g
S:
	ap = 0
	k = m.Env.PySet_New(m, ap)
	a = m.M
	if k == ap {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
	if n == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bD
	y = k
	goto E
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	J = ao
	y = c
	goto E
i:
	a9 = 504
	ba = d
	goto r
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto an
	}
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	au = Fn972(m, K)
	a = m.M
	if au == 0 {
		goto i
	}
	f = au
	goto u
V:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	l = N
	p = L
	az = b + 64
	aA = 2
	goto W
G:
	a6 = m.G1
	Fn969(m, a6+46280, 505, a6+4316)
	a = m.M
	goto z
X:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto aq
	}
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aI, bO)
	a = m.M
	if bP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aJ = Fn972(m, O)
	a = m.M
	if aJ == 0 {
		goto G
	}
	g = aJ
	goto w
Y:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
as:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	h = P
	e = Q
	aO = b + 64
	aP = 2
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if e == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a5 = m.G1
	Fn969(m, a5+46280, 505, a5+4316)
	a = m.M
	goto z
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		R = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
	R = d
	goto A
}
func Fn1619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, W, a1, t, X, E, Y, F, Z, a2, a3, G, aa, H, ab int32
	var u, a4, a5, a6, a7, a8, ac, I, J, ad, a9, ae, af, K, h, i int32
	var ba, bb, bc, bd, ag, ah, v, L, be, N, bf, k, ai, aj, bg, bh int32
	var bi, ak, g, al, am, an, ao, ap, aq, bj, ar, bk, as, bl, bm, d int32
	var at, bn, au, bo, av, bp, bq, c, l, br, aw, bs, bt, bu, O, bv int32
	var bw, ax, bx, by, ay, bz, w, P, az, aA, aB, aC, n, bA, aD, Q int32
	var R, S, bB, bC, T, aE, bD, U, bE, bF, aF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aG, bO, bP, aH, bQ, bR, bS, bT, bU, bV, aI, bW, bX int32
	var bY, bZ, b0, b1, aJ, V, b2, b3, j, aK, e, aL, aM, aN, aO, o int32
	var aP, x, y, aQ, f, z, aR, aS, A, aT, aU, p, B, b4, b5, b6 int32
	var C, aV, aW, D, aX, aY, aZ, q int32
	var b7 int64
	var b8, b9, r, s float64
	_, _ = a6, b6
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto f
	}
	if t == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+94797, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aZ = m.G1
	Fn1492(m, aZ+78944, 172, aZ+2307)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+94797, b+32)
	a = m.M
	goto f
B:
	p = h + 2
	goto e
C:
	p = h + 3
	goto e
i:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		g = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	g = k
r:
	al = m.Env.PyObject_IsInstance(m, v, g)
	a = m.M
	if al == -1 {
		aP = g
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if al != 0 {
		goto E
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		goto d
	}
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = f
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		q = f
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		q = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = f
	goto h
u:
	ac = (2 - l2) & 3
	if ac == 0 {
		K = l2
		goto F
	}
	I = l2
	J = b + 72 + l2<<2
	ad = ac
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		p = I
		goto e
	}
	ae = I + 1
	af = ad + -1
	if af != 0 {
		I = ae
		J = J + 4
		ad = af
		goto G
	}
	K = ae
F:
	if uint32(l2+1) < 3 {
		goto i
	}
	h = K
	i = b + 72 + K<<2
H:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if ba == 0 {
		p = h
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bb != 0 {
		goto I
	}
	p = h + 1
	goto e
y:
	a7 = m.G1
	a8 = Fn1597(m, l3, X, b+56, b+72, l2, t, a7+79267)
	a = m.M
	if a8 < 0 {
		goto f
	}
	goto u
p:
	if l2 != 2 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto i
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a2 = m.G1
	a3 = Fn1597(m, l3, X, b+56, b+72, l2, t, a2+79267)
	a = m.M
	if a3 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
I:
	bc = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bd == 0 {
		goto C
	}
	ag = h + 4
	if ag != 2 {
		h = ag
		i = i + 16
		goto H
	}
	goto i
j:
	Fn1471(m, x)
	a = m.M
	Fn1471(m, y)
	a = m.M
	aQ = m.G1
	Fn1492(m, aQ+78944, 173, aQ+2307)
	a = m.M
	f = 0
	goto d
s:
	x = aP
	y = 0
	goto j
v:
	aP = 0
	goto s
D:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto N
	}
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ak = Fn1495(m, N)
	a = m.M
	if ak == 0 {
		goto v
	}
	g = ak
	goto r
E:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto O
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, v, ar)
	a = m.M
	d = bl
P:
	at = 0
	if d != 0 {
		goto Q
	}
	x = 0
	y = at
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, v, ar)
	a = m.M
	d = bm
	goto P
Q:
	bn = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[16])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if av == 0 {
		goto R
	}
	bp = m.T0[av].(func(*base.Module, int32, int32) int32)(m, L, au)
	a = m.M
	c = bp
S:
	if c == 0 {
		x = d
		y = at
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G33
	if l != br {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G33
	if aw != bs {
		goto U
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bt = m.G12
	if base.F64_ne(b9, b8) != 0 {
		goto b
	}
	e = bt
a:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
R:
	bq = m.Env.PyObject_GetAttr(m, L, au)
	a = m.M
	c = bq
	goto S
m:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	e = j
	goto a
n:
	b3 = m.G11
	j = b3
	goto m
o:
	b2 = m.G12
	if V == 0 {
		j = b2
		goto m
	}
	goto n
c:
	aJ = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aJ != 0 {
		e = aJ
		goto a
	}
	x = d
	y = c
	goto j
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = b0 - b1
	goto o
W:
	bH = m.G20
	if l != bH {
		goto X
	}
	bI = m.G12
	if d == c {
		e = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G20
	if bJ != bK {
		goto c
	}
	bL = m.G11
	bM = m.G12
	bN = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bN != 0 {
		goto Y
	}
	aG = bL
Z:
	e = aG
	goto a
b:
	bG = m.G11
	e = bG
	goto a
T:
	bx = m.G34
	if l != bx {
		goto W
	}
	by = m.G12
	if d == c {
		e = by
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G34
	if ay != bz {
		goto aa
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != P {
		goto ab
	}
	n = int32(uint32(w) >> 3)
ac:
	bA = m.G12
	if n == 0 {
		j = bA
		goto m
	}
	if n == 1 {
		goto V
	}
	aD = n<<2 + 8
	Q = d + aD
	R = n
	S = c + aD
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bB - bC
	if uint32(R) < 2 {
		V = T
		goto o
	}
	aE = -4
	if T == 0 {
		Q = Q + aE
		R = R + -1
		S = S + aE
		goto ad
	}
	V = T
	goto o
U:
	bu = m.G34
	if aw != bu {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = m.G12
	if base.F64_ne(r, base.F64_convert_i32_s(bv*(1-O&3))) != 0 {
		goto b
	}
	e = bw
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	ax = O & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(ax) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if ax == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bD = m.G33
	if ay != bD {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(U) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = m.G12
	if base.F64_ne(s, base.F64_convert_i32_s(bE*(1-U&3))) != 0 {
		goto b
	}
	e = bF
	goto a
ab:
	az = 3
	aA = w & az
	if aA != P&az {
		goto n
	}
	aB = 3
	aC = int32(uint32(w) >> (uint(aB) % 32))
	if base.B2i32(aC-int32(uint32(P)>>(uint(aB)%32)) != 0)&base.B2i32(aA != 1) != 0 {
		goto n
	}
	n = aC
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(s)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bO = m.G35
	if l != bO {
		goto ai
	}
	bP = m.G12
	if d == c {
		e = bP
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G35
	if aH != bQ {
		goto aj
	}
	bR = Fn1620(m, d, c)
	a = m.M
	e = bR
	goto a
Y:
	aG = bM
	goto Z
ai:
	bU = m.G36
	if l != bU {
		goto c
	}
	bV = m.G12
	if d == c {
		e = bV
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G36
	if aI != bW {
		goto ak
	}
	bX = Fn1622(m, d, c)
	a = m.M
	e = bX
	goto a
aj:
	bS = m.G36
	if aH != bS {
		goto c
	}
	bT = Fn1621(m, d, c)
	a = m.M
	e = bT
	goto a
ak:
	bY = m.G35
	if aI != bY {
		goto c
	}
	bZ = Fn1623(m, d, c)
	a = m.M
	e = bZ
	goto a
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, be, b, c, bf, bg, bh, W, bi, X, I, bj, Y, bk, bl, d int32
	var bm, Z, aa, ab, bn, bo, ac, ad, J, ae, af, ag, bp, i, ah, ai int32
	var bq, br, o, aj, ak, al, am, an, bs, z, ao, ap, aq, A, j, ar int32
	var bt, bu, bv, p, as, at, bw, au, q, av, e, K, bx, aw, ax, L int32
	var ay, r, az, N, by, bz, aA, bA, aB, aC, bB, bC, aD, aE, aF, bD int32
	var B, aG, aH, bE, bF, O, aI, aJ, aK, aL, bG, bH, aM, s, t, u int32
	var k, aN, bI, bJ, bK, v, aO, aP, aQ, aR, aS, P, aT, aU, bL, bM int32
	var bN, bO, bP, C, aV, aW, w, x, aX, aY, y, aZ, a0, D, a1, a2 int32
	var a3, a4, a5, a6, l, E, F, bQ, bR, G, a7, a8, a9, ba, bb, bc int32
	var Q, H, R, S, T, bS, U, bT, bU, bV, f, g, h, bW, bX, bY int32
	var bd int32
	var V int64
	_ = bR
	n = 0
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		bd = n
	}
I:
	m.G0 = b + 32
	return bd
b:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = bY
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	goto b
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bW == 0 {
		goto d
	}
	Fn2095(m, 0)
	a = m.M
	bX = m.G1
	Fn1806(m, bX+20590, g, h)
	a = m.M
	goto d
e:
	Fn2070(m, H, S, T, R)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1763(m, bS)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1763(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1763(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bV = m.G1
	f = H
	g = 1240
	h = bV + 2056
	goto a
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	D = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if y == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bQ == l {
		goto s
	}
	bR = m.Env.PyException_SetTraceback(m, F, l)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = F
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f = w
	g = aX
	h = aY
	goto a
t:
	Fn2066(m, q, b+24, b+20, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
J:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+8, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if v == 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	aQ = Fn2140(m, l0, v, b+28)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aQ == 1 {
		goto K
	}
	if aQ != 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bL = m.G1
	w = q
	x = s
	aX = 1238
	aY = bL + 2056
	y = t
	aZ = u
	goto r
c:
	aM = 0
	s = aM
	t = aM
	u = K
	goto t
L:
	aL = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, aL+56311)
	a = m.M
	f = l1
	g = W
	h = aL + 2056
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	goto d
M:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aK = A
	goto x
H:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bF = m.G1
	if l2 != 0 {
		aK = bE
		goto x
	}
	f = l1
	g = 1240
	h = bF + 2056
	goto a
N:
	aD = Fn2140(m, l0, p, b+28)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bD = m.G1
	if aD == 1 {
		goto O
	}
	if aD == 0 {
		goto M
	}
	f = l1
	g = au
	h = bD + 2056
	goto a
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = V
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = V
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	if l2 == 0 {
		H = l1
		R = aB
		S = aA
		T = aC
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = l1
	x = aB
	aX = bC
	aY = bB
	y = aA
	aZ = aC
	goto r
l:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)+92))
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	if e == K {
		goto P
	}
	bx = m.G5
	if e != bx {
		goto Q
	}
P:
	if e == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
R:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	p = m.Env.PyObject_VectorcallMethod(m, bv, b+8, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bw = m.G1
	au = 1240
	if p != 0 {
		goto N
	}
	f = l1
	g = au
	h = bw + 2056
	goto a
F:
	if l2 == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		A = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	A = l2
	goto m
E:
	bg = m.G5
	if l2 == bg {
		goto S
	}
	bh = m.G1
	W = 1234
	if l2 != 0 {
		goto L
	}
	f = l1
	g = W
	h = bh + 2056
	goto a
S:
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto T
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, I, X)
	a = m.M
	d = bk
U:
	bm = m.G1
	Z = 1236
	if d != 0 {
		goto V
	}
	f = l1
	g = Z
	h = bm + 2056
	goto a
T:
	bl = m.Env.PyObject_GetAttr(m, I, X)
	a = m.M
	d = bl
	goto U
V:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
W:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bo, b+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto n
	}
	J = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		af = J
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae
X:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bp = m.G1
	if ac == 0 {
		f = l1
		g = Z
		h = bp + 2056
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	o = m.Env.PyObject_VectorcallMethod(m, br, b+8, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if o == 0 {
		goto l
	}
	al = Fn2140(m, l0, o, b+28)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto C
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if al == 1 {
		goto Z
	}
	if al != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = bs
	goto m
Z:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto b
Q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
aa:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto ab
	}
	N = 0
D:
	s = N
	t = L
	u = e
	goto t
ab:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		N = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	N = r
	goto D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1238
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP + 2056
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto b
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 95378
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+94797, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn3327(m, am+69560, 87, am+838)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45664)
	a = m.M
	h = 134
a:
	a1 = m.G1
	Fn3327(m, a1+69560, h, a1+838)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+94797, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 74495
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+84514, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn3427(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+74495)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+84514, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 134
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 135
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 135
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn3330(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[30])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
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
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 134
	j = f
	k = 0
	goto u
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 95378
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+94797, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn3327(m, am+72018, 179, am+838)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45664)
	a = m.M
	h = 222
a:
	a1 = m.G1
	Fn3327(m, a1+72018, h, a1+838)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+94797, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 74495
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+84514, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn3427(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+74495)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+84514, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 222
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 223
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 223
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn3330(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[30])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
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
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 222
	j = f
	k = 0
	goto u
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 95378
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+94797, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn3327(m, am+73775, 267, am+838)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45664)
	a = m.M
	h = 310
a:
	a1 = m.G1
	Fn3327(m, a1+73775, h, a1+838)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+94797, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 74495
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+84514, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn3427(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+74495)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+84514, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 310
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 311
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 311
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn3330(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[30])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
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
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 310
	j = f
	k = 0
	goto u
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bo, b, bp, S, T, ai, U, bq, br, h, D, bs, bt, bu, E int32
	var aj, n, ak, bv, V, bw, al, am, W, bx, f, X, F, Y, an, ao int32
	var ap, aq, c, p, G, q, Z, r, by, bz, bA, bB, ar, bC, bD, as int32
	var g, at, bE, H, bF, s, au, av, bG, bH, bI, bJ, bK, bL, aw, i int32
	var ax, ay, az, aA, aB, bM, aC, bN, aD, bO, aE, bP, bQ, bR, bS, bT int32
	var t, aF, aG, aH, bU, u, aI, aJ, aa, ab, d, aK, bV, I, bW, v int32
	var aL, aM, bX, bY, bZ, b0, b1, b2, aN, aO, b3, b4, b5, b6, b7, j int32
	var aP, aQ, aR, b8, ac, b9, ca, cb, aS, cc, cd, w, aT, aU, aV, ce int32
	var ad, cf, x, aW, aX, cg, ch, ci, aY, e, cj, ck, ae, af, aZ, a0 int32
	var a1, a2, o, y, a3, a4, z, a5, a6, a7, a8, a9, ba, cl, ag, J int32
	var bb, A, K, L, N, bc, bd, k, l, be, O, B, P, bf, bg, bh int32
	var bi, Q, bj, bk, bl, bm, R, cm, cn, co, bn, C int32
	var cp int64
	_, _, _, _, _, _ = bu, bL, bT, b2, b7, co
	ah = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	bp = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	if l3 == ah {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 61646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 95378
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, R+94797, b+32)
	a = m.M
a:
	bn = m.G1
	Fn5134(m, bn+61636, 505, bn+2003)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
H:
	if h == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
I:
	bv = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < V {
		am = V
		goto J
	}
	bw = m.G5
	al = V + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	am = al
J:
	W = m.G5
	if n == W {
		ag = am
		J = W
		bb = W
		goto m
	}
	bx = m.G5
	X = n
	Y = bx
	f = X
	F = Y
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		goto n
	}
	aq = 0
M:
	p = f
	q = F
	r = aq
	c = p
	G = q
	Z = r
o:
	switch Z {
	case 0:
		goto N
	default:
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35])))
	bA = m.Env.PyObject_GetOptionalAttr(m, c, bz, b+88)
	a = m.M
	if bA != 0 {
		goto O
	}
	bB = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto P
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
P:
	bD = m.G5
	g = bD
Q:
	at = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[36])))
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, H, bF)
	a = m.M
	if s == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		i = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	i = s
p:
	ax = m.Env.PyObject_IsInstance(m, g, i)
	a = m.M
	if ax == -1 {
		t = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ax == 0 {
		goto S
	}
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[35])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto T
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	u = bO
U:
	if u != 0 {
		goto V
	}
	k = c
	l = 510
b:
	be = m.G1
	Fn5134(m, be+61636, l, be+2003)
	a = m.M
	O = k
	B = 0
	P = f
W:
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		C = B
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		C = B
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = B
	goto d
k:
	if l2 != 1 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	n = E
	goto f
l:
	U = 0
	bq = m.G1
	br = Fn5294(m, l3, l1+l2<<2, b+88, U, b+84, l2, S, bq+61646, U)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if br < U {
		goto H
	}
	if l2 != 0 {
		n = h
		goto f
	}
	if h != 0 {
		n = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 61646
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 95378
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+94797, b+64)
	a = m.M
	goto a
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto l
u:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		k = K
		l = N
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		k = K
		l = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = K
	l = N
	goto b
c:
	k = d
	l = A
	goto b
g:
	A = 513
	goto c
m:
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
Z:
	O = J
	B = J
	P = bb
	goto W
n:
	aq = 1
	goto M
aa:
	p = u
	q = c
	r = 0
	c = p
	G = q
	Z = r
	goto o
S:
	d = c
h:
	aK = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[37])))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bV, I, bW)
	a = m.M
	if v == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	j = v
v:
	aP = m.Env.PyObject_IsInstance(m, d, j)
	a = m.M
	if aP != -1 {
		goto ac
	}
	K = d
	L = j
	N = 511
	goto u
i:
	p = aa
	q = ab
	r = 1
	c = p
	G = q
	Z = r
	goto o
N:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aa = c
	ab = G
	goto i
T:
	bU = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	u = bU
	goto U
e:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aH = 509
	if t == 0 {
		k = c
		l = aH
		goto b
	}
	K = c
	L = t
	N = aH
	goto u
ad:
	aE = 0
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		t = aE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bQ = m.G1
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, bQ+64208, b)
	a = m.M
	t = aE
	goto e
R:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, av, bH)
	a = m.M
	if bI != 0 {
		goto ae
	}
	t = 0
	goto e
af:
	k = c
	l = 509
	goto b
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == 0 {
		goto af
	}
	g = as
	goto Q
x:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38])))
	bL = m.Env.PyObject_GetOptionalAttr(m, bK, H, b+88)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto ad
	}
	i = aw
	goto p
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		aa = u
		ab = c
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ == 0 {
		goto aa
	}
	aa = u
	ab = c
	goto i
ag:
	aV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if x == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		e = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	e = x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G21
	if cj == ck {
		goto ai
	}
	o = 0
	y = e
	a3 = -2147483647
	a4 = b + 92
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	z = Fn5122(m, y, a4, a3)
	a = m.M
	if o == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if z != f {
		X = z
		Y = f
		f = X
		F = Y
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = cl
	J = z
	bb = f
	goto m
ab:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto B
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aM, bY)
	a = m.M
	if bZ != 0 {
		goto ak
	}
	A = 511
	goto c
B:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[38])))
	b2 = m.Env.PyObject_GetOptionalAttr(m, b1, I, b+88)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN != 0 {
		j = aN
		goto v
	}
	aO = 511
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		A = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	b4 = m.G1
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+64208, b+16)
	a = m.M
	A = aO
	goto c
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aP == 0 {
		goto ag
	}
	b8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&16 == 0 {
		goto D
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aS == 0 {
		goto D
	}
	cc = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	w = cc
al:
	if w != 0 {
		goto am
	}
	A = 512
	goto c
D:
	cd = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	w = cd
	goto al
am:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		d = w
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		d = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = w
	goto h
ah:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto an
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aX, ch)
	a = m.M
	if ci == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aY = Fn5132(m, ad)
	a = m.M
	if aY == 0 {
		goto g
	}
	e = aY
	goto y
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	o = af
	y = ae
	a3 = 2
	a4 = b + 88
	goto aj
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bk, b, ae, u, af, L, ag, N, ah, O, ai, P, bl, bm, Q int32
	var aj, R, ak, S, al, v, bn, bo, bp, T, bq, br, am, an, U, V int32
	var bs, W, X, j, k, bt, bu, bv, bw, ao, bx, ap, w, d, by, aq int32
	var bz, bA, l, ar, as, bB, bC, x, at, au, bD, bE, av, aw, bF, bG int32
	var f, ax, ay, y, az, bH, aA, bI, aB, bJ, bK, g, bL, aC, z, bM int32
	var bN, bO, aD, e, aE, aF, bP, aG, A, bQ, bR, bS, aH, h, Y, bT int32
	var bU, bV, aI, bW, bX, aJ, aK, aL, aM, aN, n, o, B, C, aO, aP int32
	var p, q, aQ, aR, aS, aT, aU, aV, bY, bZ, r, aW, aX, aY, Z, aZ int32
	var a0, a1, b0, a2, b1, b2, a3, a4, aa, ab, c, a5, ac, a6, D, E int32
	var a7, a8, i, F, a9, ba, G, bb, bc, s, H, b3, b4, b5, I, bd int32
	var be, J, bf, bg, K, bh, bi, bj, t int32
	var b6, b7 int64
	_, _ = bp, b5
	ad = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ad {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 83149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+94797, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bj = m.G1
	Fn5134(m, bj+83123, 1144, bj+2003)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 83149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+94797, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
F:
	s = l2 + V
	goto b
f:
	bx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aq == 0 {
		goto G
	}
	bz = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	l = bz
H:
	if l != 0 {
		goto I
	}
	c = 1145
a:
	a5 = m.G1
	Fn5134(m, a5+83123, c, a5+2003)
	a = m.M
	ac = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == ac {
		i = ac
		goto i
	}
	D = a6
	E = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		i = E
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		i = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = E
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = i
	goto e
o:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto K
	}
	U = b + 56 + l2<<2
	V = 0
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		goto F
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto L
	}
	X = l2 + W
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + X<<2
	k = X
M:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		s = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto N
	}
	s = k + 1
	goto b
A:
	T = 0
	bq = m.G1
	br = Fn5294(m, l3, af, b+80, T, b+56, l2, u, bq+83149, T)
	a = m.M
	if br < T {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bl = m.G1
	bm = Fn5294(m, l3, af, b+80, P, b+56, l2, u, bl+83149, P)
	a = m.M
	if bm < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto E
	}
	ao = k + 4
	if ao != 3 {
		j = j + 16
		k = ao
		goto M
	}
	goto f
G:
	bA = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	l = bA
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bB = m.G5
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[43])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != bB {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if au == 0 {
		goto V
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, x, w)
	a = m.M
	av = bD
W:
	if 0 <= av {
		goto q
	}
	c = 1146
	goto a
k:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
	goto a
X:
	if 1073741823 < y {
		c = ax
		goto a
	}
	a3 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	a4 = 1147
	if a3 != 0 {
		c = a4
		goto a
	}
	aa = f
	ab = a4
	goto k
q:
	b0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < a2 {
		goto Y
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a2 + 1
Y:
	b2 = m.G5
	D = d
	E = b2
	goto J
U:
	aw = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if aw == 0 {
		goto Z
	}
	bF = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	f = bF
aa:
	ax = 1147
	if f == 0 {
		c = ax
		goto a
	}
	ay = Fn5407(m, w, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay < 0 {
		goto X
	}
	if 1073741823 < y {
		goto r
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ay == 0 {
		goto q
	}
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aB == 0 {
		goto ab
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	g = bJ
ac:
	if g != 0 {
		goto ad
	}
	c = 1150
	goto a
V:
	bE = m.Env.PyObject_SetAttr(m, d, x, w)
	a = m.M
	av = bE
	goto W
Z:
	bG = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	f = bG
	goto aa
ab:
	bK = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	g = bK
	goto ac
ad:
	bL = m.G1
	aC = 1150
	z = m.Env.PyObject_Repr(m, g)
	a = m.M
	if z != 0 {
		goto ae
	}
	o = g
	B = 0
	C = aC
s:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if B == 0 {
		c = C
		goto a
	}
	p = B
	q = C
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR == 0 {
		aa = p
		ab = q
		goto k
	}
	c = q
	goto a
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = Fn5122(m, bZ, b+76, -2147483647)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aY = 1148
	if r == 0 {
		c = aY
		goto a
	}
	Z = 0
	Fn5167(m, r, Z, Z, Z)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		c = aY
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	a1 = 1148
	if a0 == 0 {
		aa = r
		ab = a1
		goto k
	}
	c = a1
	goto a
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = m.G20
	if bN == bO {
		e = z
		goto y
	}
	aD = Fn5356(m, z, bM)
	a = m.M
	if aD != 0 {
		e = aD
		goto y
	}
	o = g
	B = 0
	C = aC
	goto s
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bP = m.G1
	aG = 1150
	A = m.Env.PyObject_Repr(m, w)
	a = m.M
	if A == 0 {
		p = e
		q = aG
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = m.G20
	if bR == bS {
		h = A
		goto ag
	}
	aH = Fn5356(m, A, bQ)
	a = m.M
	if aH == 0 {
		p = e
		q = aG
		goto u
	}
	h = aH
ag:
	Y = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = 25
	aL = 31
	aM = 2
	aN = 7
	n = Fn5348(m, b+80, 5, bW+bX+70, aJ<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aJ)>>(uint(aM)%32))&aN|(aI<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aI)>>(uint(aM)%32))&aN))
	a = m.M
	if n != 0 {
		goto af
	}
	o = h
	B = e
	C = 1149
	goto s
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, J, bn, K, L, aa, N, ab, O, ac, P, ad, bo, bp, ae int32
	var bq, af, br, ag, p, ah, bs, q, ai, r, bt, Q, bu, R, s, aj int32
	var ak, t, al, S, T, U, am, V, an, bv, ao, bw, ap, W, bx, u int32
	var aq, i, by, ar, as, bz, bA, bB, j, d, g, X, Y, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, at, Z, bL, au, bM, bN, e, av, bO, v int32
	var bP, bQ, bR, aw, f, ax, ay, bS, bT, k, w, az, bU, bV, l, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, bW, bX int32
	var aP, bY, bZ, n, aQ, aR, aS, aT, aU, b0, b1, x, aV, aW, aX, aY int32
	var aZ, a0, a1, y, z, c, a2, h, A, a3, a4, B, a5, a6, C, a7 int32
	var a8, D, a9, ba, bb, E, b2, b3, b4, F, bc, bd, G, be, bf, H int32
	var bg, bh, I, bi, bj, bk, o int32
	var bl, b5, b6 int64
	_, _, _ = by, bB, b4
	bm = m.G0
	b = bm - 112
	m.G0 = b
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	J = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	b5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
	}
	if K == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ar = i + 7248
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 2 {
		goto H
	}
	as = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, i+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bk = m.G1
	Fn5971(m, bk+74445, 87, bk+3376)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, E+94797, b+32)
	a = m.M
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	bD = m.G36
	if Y == bD {
		goto s
	}
	if bC&134217728 != 0 {
		goto s
	}
	bE = m.G36
	bF = m.Env.PyType_IsSubtype(m, Y, bE)
	a = m.M
	if bF == 0 {
		goto J
	}
s:
	bG = m.G12
	if d == bG {
		goto t
	}
	bH = m.G11
	if d == bH {
		goto t
	}
	bI = m.G5
	if d != bI {
		goto K
	}
t:
	bJ = m.G12
	aN = base.B2i32(d == bJ)
L:
	if aN != 0 {
		goto M
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	aP = 106
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn5976(m, bZ, b+68, -2147483647)
	a = m.M
	if n == aO {
		c = aP
		goto a
	}
	aQ = 0
	Fn6017(m, n, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		c = aP
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	aT = 106
	if aS == 0 {
		y = n
		z = aT
		goto e
	}
	c = aT
a:
	a2 = m.G1
	Fn5971(m, a2+74445, c, a2+3376)
	a = m.M
	h = 0
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		o = h
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		o = h
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = h
	goto d
m:
	R = 0
	switch l2 + -2 {
	case 0:
		S = R
		T = R
		goto v
	case 1:
		ak = R
		goto w
	case 2:
		goto N
	default:
		goto E
	}
n:
	bo = m.G1
	bp = Fn6072(m, l3, l1+l2<<2, b+64, b+96, l2, K, bo+74495)
	a = m.M
	if bp < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		p = ae
		goto O
	}
	bq = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < af {
		goto P
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = af + 1
P:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	p = ag
O:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		r = ah
		goto Q
	}
	bs = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
Q:
	if 1 < uint32(l2) {
		j = p
		d = r
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt == 0 {
		bb = l2
		goto r
	}
	Q = l2 + 1
	if Q == 2 {
		j = p
		d = r
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bu == 0 {
		bb = Q
		goto r
	}
	j = p
	d = r
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto n
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto o
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto p
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto q
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if S != 0 {
		W = S
		goto Y
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto Z
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	W = ap
Y:
	if T != 0 {
		j = W
		d = T
		goto b
	}
	bx = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[51])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	j = W
	d = u
	goto b
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	S = t
	T = ak
	goto v
N:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	ak = s
	goto w
F:
	ar = i + 7675
	goto G
H:
	as = 2
	goto I
e:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
ad:
	if w <= 1073741823 {
		goto ae
	}
	c = 102
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		c = av
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 103
	if aJ == 0 {
		y = e
		z = aK
		goto e
	}
	c = aK
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aH {
		aN = aH
		goto L
	}
	c = 105
	goto a
J:
	bK = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[54])))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if au == 0 {
		goto af
	}
	bM = m.T0[au].(func(*base.Module, int32, int32) int32)(m, Z, at)
	a = m.M
	e = bM
ag:
	av = 103
	if e == 0 {
		c = av
		goto a
	}
	bO = m.G1
	v = m.Env.PyObject_Repr(m, e)
	a = m.M
	if v == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[55])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bR = m.G20
	if bQ == bR {
		f = v
		goto ah
	}
	aw = Fn6084(m, v, bP)
	a = m.M
	if aw == 0 {
		goto x
	}
	f = aw
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	k = m.Env.PyUnicode_Concat(m, bT, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < w {
		goto z
	}
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	l = Fn5976(m, bV, b+68, -2147483647)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aC = 102
	if l == 0 {
		c = aC
		goto a
	}
	aD = 0
	Fn6017(m, l, aD, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		c = aC
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	aG = 102
	if aF == 0 {
		y = l
		z = aG
		goto e
	}
	c = aG
	goto a
af:
	bN = m.Env.PyObject_GetAttr(m, Z, at)
	a = m.M
	e = bN
	goto ag
ae:
	aL = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	aM = 102
	if aL != 0 {
		c = aM
		goto a
	}
	y = f
	z = aM
	goto e
M:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	x = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if x == 0 {
		c = 108
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto u
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto u
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, R, aX, u, S, z, T, A, U, B, aY, aZ, C, V, D int32
	var W, v, a0, a1, a2, E, a3, a4, X, F, G, Y, a5, Z, aa, H int32
	var i, j, a6, a7, a8, a9, ab, g, ac, f, ad, ba, bb, d, ae, af int32
	var ag, ah, bc, bd, c, ai, aj, o, be, ak, bf, bg, bh, I, bi, bj int32
	var bk, al, bl, bm, bn, am, bo, p, J, bp, an, K, ao, ap, aq, ar int32
	var q, as, L, N, O, bq, br, P, at, bs, Q, bt, bu, bv, au, bw int32
	var bx, by, bz, bA, av, bB, bC, bD, aw, bE, ax, bF, bG, bH, bI, bJ int32
	var ay, bK, bL, bM, bN, bO, bP, az, aA, bQ, r, aB, aC, bR, bS, k int32
	var aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var s, w, bT, bU, bV, x, aR, aS, y, aT, aU, aV, t int32
	var bW int64
	var bX, bY, l, n float64
	_, _ = a2, bV
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+94797, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aV = m.G1
	Fn7008(m, aV+68817, 298, aV+4278)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+94797, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G33
	if o != be {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G33
	if ak != bf {
		goto G
	}
	bX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bg = m.G12
	if base.F64_lt(bY, bX) == 0 {
		goto b
	}
	e = bg
a:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		h = e
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		t = h
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 == 0 {
		s = F
		goto d
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto I
	}
	H = Z
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = H
	j = b + 72 + H<<2
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	E = 0
	a3 = m.G1
	a4 = Fn7196(m, l3, S, b+56, E, b+72, l2, u, a3+69088, E)
	a = m.M
	if a4 < E {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aY = m.G1
	aZ = Fn7196(m, l3, S, b+56, B, b+72, l2, u, aY+69088, B)
	a = m.M
	if aZ < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto C
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto J
	}
	goto i
e:
	aM = m.G1
	Fn7008(m, aM+68817, 299, aM+4278)
	a = m.M
	h = 0
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	e = k
	goto a
j:
	bS = m.G11
	k = bS
	goto n
x:
	bR = m.G12
	if aC < 0 {
		k = bR
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	aB = r
Q:
	aC = aB
	goto x
b:
	bQ = m.G11
	e = bQ
	goto a
c:
	az = 0
	aA = m.Env.PyObject_RichCompare(m, d, c, az)
	a = m.M
	if aA == az {
		goto l
	}
	e = aA
	goto a
F:
	bn = m.G34
	if o != bn {
		goto R
	}
	if d == c {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G34
	if am != bo {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != J {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	as = q<<2 + 8
	L = q
	N = d + as
	O = c + as
W:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bq - br
	if uint32(L) < 2 {
		r = P
		goto o
	}
	at = -4
	if P == 0 {
		L = L + -1
		N = N + at
		O = O + at
		goto W
	}
	r = P
	goto o
G:
	bh = m.G34
	if ak != bh {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = m.G12
	if base.F64_lt(l, base.F64_convert_i32_s(bi*(1-I&3))) == 0 {
		goto b
	}
	e = bj
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bk = m.G12
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bk
	goto a
Y:
	al = I & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(al) {
		goto b
	}
	bl = m.G12
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bl
	goto a
Z:
	bm = m.G12
	if al == 0 {
		e = bm
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bO - bP
	goto o
R:
	by = m.G20
	if o != by {
		goto aa
	}
	if d == c {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G20
	if bz != bA {
		goto c
	}
	av = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if av != -1 {
		goto ab
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		goto l
	}
ab:
	bC = m.G11
	bD = m.G12
	if av < 0 {
		goto ac
	}
	aw = bC
ad:
	e = aw
	goto a
S:
	bs = m.G33
	if am != bs {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = m.G12
	if base.F64_gt(n, base.F64_convert_i32_s(bt*(1-Q&3))) != 0 {
		e = bu
		goto a
	}
	goto b
T:
	bp = m.G12
	an = 3
	K = p & an
	ao = J & an
	if uint32(ao) < uint32(K) {
		k = bp
		goto n
	}
	if uint32(K) < uint32(ao) {
		goto j
	}
	ap = 3
	aq = int32(uint32(p) >> (uint(ap) % 32))
	ar = (aq - int32(uint32(J)>>(uint(ap)%32))) * (1 - K)
	if ar != 0 {
		aC = ar
		goto x
	}
	q = aq
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bv = m.G12
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bv
	goto a
af:
	au = Q & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bw = m.G12
	if 1 < uint32(au) {
		e = bw
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if au == 0 {
		goto b
	}
	bx = m.G12
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bx
	goto a
aa:
	bE = m.G35
	if o != bE {
		goto ah
	}
	if d == c {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G35
	if ax != bF {
		goto ai
	}
	bG = Fn7228(m, d, c)
	a = m.M
	e = bG
	goto a
ac:
	aw = bD
	goto ad
ah:
	bJ = m.G36
	if o != bJ {
		goto c
	}
	if d == c {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G36
	if ay != bK {
		goto aj
	}
	bL = Fn7230(m, d, c)
	a = m.M
	e = bL
	goto a
ai:
	bH = m.G36
	if ax != bH {
		goto c
	}
	bI = Fn7229(m, d, c)
	a = m.M
	e = bI
	goto a
aj:
	bM = m.G35
	if ay != bM {
		goto c
	}
	bN = Fn7231(m, d, c)
	a = m.M
	e = bN
	goto a
P:
	aB = 0 - r
	goto Q
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, Z, bk, J, K, aa, L, ab, N, bl, bm, ac, bn, ad, bo int32
	var ae, O, bp, z, bq, br, bs, A, af, ag, B, ah, P, Q, ai, bt int32
	var aj, bu, ak, j, al, C, R, am, bv, an, ao, s, bw, o, bx, ap int32
	var aq, ar, by, bz, bA, D, as, at, au, bB, av, aw, ax, ay, az, c int32
	var aA, aB, bC, p, bD, bE, bF, bG, aC, aD, S, aE, bH, aF, bI, T int32
	var bJ, t, aG, aH, bK, bL, bM, aI, e, bN, aJ, bO, aK, bP, bQ, f int32
	var E, aL, bR, bS, U, V, aM, aN, aO, aP, u, aQ, q, aR, aS, g int32
	var aT, aU, aV, aW, v, r, W, aX, aY, w, bT, bU, bV, bW, d, X int32
	var x, bX, bY, bZ, b0, h, b1, aZ, b2, a0, b3, b4, a1, F, a2, a3 int32
	var a4, a5, a6, b5, a7, a8, G, Y, a9, k, l, ba, bb, i, n, bc int32
	var bd, H, be, bf, I, bg, bh, y int32
	var b6, bi int64
	_, _, _, _ = bs, bw, bx, bA
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b6 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58940
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	ap = o + 7248
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto H
	}
	aq = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto J
	}
	ar = o + 24961
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, o+94797, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	au = m.G1
	Fn7631(m, au+58910, 8, au+1963)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
b:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		y = i
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		y = i
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
p:
	i = 0
	n = bb
	goto b
a:
	ba = m.G1
	Fn7631(m, ba+58910, k, ba+1963)
	a = m.M
	bb = l
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		p = j
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bC
M:
	bD = m.G12
	if p == bD {
		goto r
	}
	bE = m.G11
	if p == bE {
		goto r
	}
	bF = m.G5
	if p != bF {
		goto N
	}
r:
	bG = m.G12
	aD = base.B2i32(p == bG)
O:
	if aD == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		r = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = bH
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	d = Fn7628(m, w+751512, bT, c, bU, bV, bW)
	a = m.M
	if d != 0 {
		goto Q
	}
	k = 77
	l = c
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(C)+152))
	av = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if av != 0 {
		c = av
		goto q
	}
	aw = 8
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = aw
		l = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = aw
	l = az
	goto a
f:
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[63])))
	if am < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bv != 16 {
		goto t
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[63]))) = ao
	s = *(*int32)(unsafe.Add(a, uint32(an+895124+ao<<2)+444))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(s))) = bi
	bw = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto q
l:
	switch l2 + -1 {
	case 0:
		P = 0
		goto u
	case 1:
		goto R
	default:
		goto E
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	N = 0
	bl = m.G1
	bm = Fn7692(m, l3, l1+l2<<2, b+56, N, b+72, l2, J, bl+58940, N)
	a = m.M
	if bm < N {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		O = ac
		goto S
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
T:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	O = ae
S:
	if l2 != 0 {
		j = O
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bp != 0 {
		j = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+94797, b+32)
	a = m.M
	goto h
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto m
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto n
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if P != 0 {
		j = P
		goto f
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
X:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	j = ak
	goto f
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	P = B
	goto u
F:
	ap = o + 7675
	goto G
H:
	aq = 1
	goto I
J:
	ar = o + 95378
	goto K
N:
	aC = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto O
	}
	k = 75
	l = c
	goto a
v:
	if 1073741823 < Y {
		i = G
		n = c
		goto b
	}
	a9 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		i = G
		n = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = G
	n = c
	goto b
Z:
	if 1073741823 < E {
		goto w
	}
	a7 = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	a8 = m.G1
	Fn7631(m, a8+58910, 75, a8+1963)
	a = m.M
	bb = c
	goto p
P:
	aF = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[65])))
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, T, bJ)
	a = m.M
	if t == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		e = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
	e = t
x:
	bN = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[66])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aK == 0 {
		goto ab
	}
	bP = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	f = bP
ac:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < E {
		goto y
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G21
	if bR == bS {
		goto ad
	}
	u = f
	aQ = b + 60
	q = 0
	aR = -2147483648
ae:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = Fn7630(m, u, aQ, aR)
	a = m.M
	if q == aS {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if g != 0 {
		goto af
	}
	k = 75
	l = c
	goto a
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aH, bL)
	a = m.M
	if bM != 0 {
		goto ag
	}
	k = 75
	l = c
	goto a
A:
	aI = Fn7638(m, T)
	a = m.M
	if aI != 0 {
		e = aI
		goto x
	}
	k = 75
	l = c
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	bQ = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	f = bQ
	goto ac
ad:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	u = U
	aQ = b + 56
	q = V
	aR = 1
	goto ae
af:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	if v == 1073741823 {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = g
	goto c
Q:
	X = 0
	x = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	h = Fn7628(m, x+751528, bX, X, bY, bZ, b0)
	a = m.M
	if h == X {
		goto g
	}
	b1 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[72])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if a0 == 0 {
		goto aj
	}
	b3 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, h)
	a = m.M
	a1 = b3
ak:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 < 0 {
		goto al
	}
	if 1073741823 < F {
		goto C
	}
	a2 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 <= 1073741823 {
		goto am
	}
	i = d
	n = c
	goto b
g:
	a6 = m.G1
	Fn7631(m, a6+58910, 85, a6+1963)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = X
	Y = b5
	goto v
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aZ, h)
	a = m.M
	a1 = b4
	goto ak
al:
	if 1073741823 < F {
		goto g
	}
	a5 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
am:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	G = d
	Y = a4
	goto v
}
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, P, aU, u, Q, z, R, A, S, aV, aW, B, T, C, U int32
	var v, aX, aY, aZ, a0, a1, V, D, E, W, a2, X, Y, F, i, j int32
	var a3, a4, a5, a6, Z, g, aa, f, ab, a7, a8, d, ac, ad, ae, af int32
	var a9, ba, c, ag, ah, o, bb, ai, bc, bd, be, G, bf, bg, bh, aj int32
	var bi, bj, bk, ak, bl, p, H, al, I, am, bm, an, ao, ap, q, aq int32
	var J, K, L, bn, bo, N, ar, bp, O, bq, br, bs, as, bt, bu, bv int32
	var bw, bx, at, by, bz, bA, au, bB, av, bC, bD, bE, bF, bG, aw, bH int32
	var bI, bJ, bK, bL, bM, bN, ax, r, ay, az, bO, bP, k, aA, e, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, s, w, bQ int32
	var bR, bS, x, aO, aP, y, aQ, aR, aS, t int32
	var bT int64
	var bU, bV, l, n float64
	_, _ = aZ, bS
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bT = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+94797, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aS = m.G1
	Fn7941(m, aS+74540, 70, aS+1111)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, w+94797, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G33
	if o != bb {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G33
	if ai != bc {
		goto G
	}
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bd = m.G12
	if base.F64_gt(bV, bU) == 0 {
		goto b
	}
	e = bd
a:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		h = e
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		t = h
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a2 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		s = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a0 = m.G1
	a1 = Fn7981(m, l3, Q, b+56, b+72, l2, u, a0+74606)
	a = m.M
	if a1 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aV = m.G1
	aW = Fn7981(m, l3, Q, b+56, b+72, l2, u, aV+74606)
	a = m.M
	if aW < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aJ = m.G1
	Fn7941(m, aJ+74540, 71, aJ+1111)
	a = m.M
	h = 0
	goto m
l:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	e = k
	goto a
j:
	bP = m.G11
	k = bP
	goto n
x:
	bO = m.G12
	if 0 < az {
		k = bO
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	ay = r
Q:
	az = ay
	goto x
c:
	ax = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if ax == 0 {
		goto l
	}
	e = ax
	goto a
b:
	bN = m.G11
	e = bN
	goto a
F:
	bk = m.G34
	if o != bk {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G34
	if ak != bl {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bn - bo
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	be = m.G34
	if ai != be {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G12
	if base.F64_gt(l, base.F64_convert_i32_s(bf*(1-G&3))) == 0 {
		goto b
	}
	e = bg
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bh = m.G12
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	e = bh
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	bi = m.G12
	if 1 < uint32(aj) {
		e = bi
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	if aj == 0 {
		goto b
	}
	bj = m.G12
	if base.F64_gt(l, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
V:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bL - bM
	goto o
R:
	bv = m.G20
	if o != bv {
		goto aa
	}
	if d == c {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G20
	if bw != bx {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by != 0 {
		goto l
	}
ab:
	bz = m.G11
	bA = m.G12
	if 0 < at {
		goto ac
	}
	au = bz
ad:
	e = au
	goto a
S:
	bp = m.G33
	if ak != bp {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = m.G12
	if base.F64_lt(n, base.F64_convert_i32_s(bq*(1-O&3))) == 0 {
		goto b
	}
	e = br
	goto a
T:
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		goto j
	}
	bm = m.G12
	if uint32(I) < uint32(am) {
		k = bm
		goto n
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		az = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bs = m.G12
	if base.F64_lt(n, float64(0)) == 0 {
		goto b
	}
	e = bs
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	bt = m.G12
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		e = bt
		goto a
	}
	goto c
ag:
	bu = m.G12
	if as == 0 {
		e = bu
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bB = m.G35
	if o != bB {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G35
	if av != bC {
		goto ai
	}
	bD = Fn7991(m, d, c)
	a = m.M
	e = bD
	goto a
ac:
	au = bA
	goto ad
ah:
	bG = m.G36
	if o != bG {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G36
	if aw != bH {
		goto aj
	}
	bI = Fn7993(m, d, c)
	a = m.M
	e = bI
	goto a
ai:
	bE = m.G36
	if av != bE {
		goto c
	}
	bF = Fn7992(m, d, c)
	a = m.M
	e = bF
	goto a
aj:
	bJ = m.G35
	if aw != bJ {
		goto c
	}
	bK = Fn7994(m, d, c)
	a = m.M
	e = bK
	goto a
P:
	ay = 0 - r
	goto Q
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, j, br, o, Q, R, an, S, ao, T, ap, U, aq, V, ar int32
	var W, as, X, at, Y, au, bs, bt, av, bu, aw, bv, ax, f, ay, p int32
	var az, g, aA, q, aB, h, bw, Z, bx, aa, by, ab, bz, ac, bA, i int32
	var r, aC, aD, s, aE, aF, aG, t, aH, ad, ae, af, ag, aI, ah, aJ int32
	var ai, aK, aj, aL, ak, aM, bB, aN, bC, aO, al, u, aP, am, v, aQ int32
	var k, bD, aR, aS, bE, bF, bG, c, d, e, bH, bI, bJ, bK, bL, w int32
	var x, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0, B, a1, a2, C int32
	var a3, a4, D, a5, a6, E, a7, a8, l, F, bM, bN, bO, G, a9, ba int32
	var H, bb, bc, I, bd, be, J, bf, bg, K, bh, bi, L, bj, bk, N int32
	var bl, bm, O, bn, bo, bp, n int32
	var P, bP, bQ, bR, bS int64
	_, _, _ = bD, bG, bO
	bq = m.G0
	b = bq - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	bP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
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
		goto B
	case 8:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 12894
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	bD = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto H
	}
	aR = k + 7248
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 5 {
		goto J
	}
	aS = 8
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, k+94797, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bp = m.G1
	Fn8610(m, bp+12881, 137, bp+2627)
	a = m.M
	n = 0
d:
	m.G0 = b + 144
	return n
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 12894
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+94797, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	w = Fn8715(m, bH, bI, bJ, bK, bL, e, d, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		n = w
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		n = w
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		n = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = w
	goto d
t:
	i = 0
	switch l2 + -5 {
	case 0:
		ad = i
		ae = i
		af = i
		goto C
	case 1:
		aF = i
		aG = i
		goto D
	case 2:
		aD = i
		goto E
	case 3:
		goto L
	default:
		goto G
	}
u:
	bs = m.G1
	bt = Fn8688(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bs+12894)
	a = m.M
	if bt < 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		f = av
		goto M
	}
	bu = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aw {
		goto N
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw + 1
N:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	f = ax
M:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		g = ay
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	g = p
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		h = aA
		goto Q
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	h = q
Q:
	if 4 < uint32(l2) {
		c = h
		d = g
		e = f
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bw != 0 {
		goto S
	}
	l = l2
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto x
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto y
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto z
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	goto A
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	goto B
S:
	Z = l2 + 1
	if Z == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bx == 0 {
		l = Z
		goto b
	}
	aa = l2 + 2
	if aa == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+112+aa<<2)))
	if by == 0 {
		l = aa
		goto b
	}
	ab = l2 + 3
	if ab == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if bz == 0 {
		l = ab
		goto b
	}
	ac = l2 + 4
	if ac == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if bA == 0 {
		l = ac
		goto b
	}
	c = h
	d = g
	e = f
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	if af != 0 {
		al = af
		goto ag
	}
	bB = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aN {
		goto ah
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	al = aO
ag:
	if ae != 0 {
		am = ae
		goto ai
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	am = u
ai:
	if ad != 0 {
		c = ad
		d = am
		e = al
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	c = v
	d = am
	e = al
	goto a
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	ad = aF
	ae = aG
	af = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	aF = aD
	aG = s
	goto D
L:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	aD = r
	goto E
H:
	aR = k + 7675
	goto I
J:
	aS = 5
	goto K
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bg, b, Y, F, G, Z, H, aa, I, ab, bh, bi, ac, bj, ad int32
	var bk, ae, t, bl, J, bm, u, af, K, L, ag, N, ah, bn, ai, bo int32
	var aj, i, bp, ak, al, bq, br, bs, j, am, bt, bu, bv, O, bw, k int32
	var an, bx, ao, ap, by, bz, bA, P, bB, Q, l, aq, bC, bD, ar, bE int32
	var R, bF, n, as, at, bG, bH, bI, au, e, bJ, bK, S, T, av, aw int32
	var ax, ay, g, o, az, aA, aB, v, aC, aD, aE, aF, aG, aH, aI, bL int32
	var U, bM, p, aJ, aK, bN, bO, bP, aL, d, bQ, aM, bR, aN, bS, bT int32
	var f, w, aO, bU, bV, V, W, aP, aQ, aR, aS, q, aT, h, aU, aV int32
	var aW, aX, aY, aZ, X, a0, c, a1, r, x, a2, a3, y, a4, a5, z int32
	var a6, a7, a8, A, bW, bX, bY, B, a9, ba, C, bb, bc, D, bd, be int32
	var bf, s int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	E = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == E {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto f
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 55365
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ak = i + 7248
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto J
	}
	al = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+94797, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bf = m.G1
	Fn9023(m, bf+55326, 396, bf+2340)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, A+94797, b+32)
	a = m.M
	goto f
b:
	am = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[83])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if k == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if an < 1073741824 {
		goto M
	}
	bx = m.G5
	if k == bx {
		goto i
	}
c:
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[83])))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[84])))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, U, bM)
	a = m.M
	if p == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		d = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	d = p
s:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aN == 0 {
		goto O
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aM)
	a = m.M
	f = bS
P:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G21
	if bU == bV {
		goto R
	}
	q = f
	aT = b + 80 | 4
	h = 0
	aU = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aV = Fn9033(m, q, aT, aU)
	a = m.M
	if h == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aV != 0 {
		r = aV
		goto T
	}
	c = 410
a:
	a1 = m.G1
	Fn9023(m, a1+55326, c, a1+2340)
	a = m.M
	r = 0
T:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		s = r
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		s = r
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		s = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto e
n:
	switch l2 + -2 {
	case 0:
		K = E
		goto v
	case 1:
		goto U
	default:
		goto G
	}
o:
	bh = m.G1
	bi = Fn9127(m, l3, l1+l2<<2, b+80, b+64, l2, F, bh+55365)
	a = m.M
	if bi < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		t = ac
		goto V
	}
	bj = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ad {
		goto W
	}
	bk = m.G12
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad + 1
W:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	t = ae
V:
	if 1 < uint32(l2) {
		j = t
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto r
	}
	J = l2 + 1
	if J == 2 {
		j = t
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bm == 0 {
		a8 = J
		goto r
	}
	j = t
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto p
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto q
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if K != 0 {
		j = K
		goto b
	}
	bn = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ai {
		goto ac
	}
	bo = m.G12
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai + 1
ac:
	aj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	j = aj
	goto b
U:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	K = u
	goto v
H:
	ak = i + 7675
	goto I
J:
	al = 2
	goto K
i:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[86])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if n == 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		e = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	e = n
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G21
	if bJ == bK {
		goto af
	}
	g = 0
	o = e
	az = b + 84
	aA = -2147483648
ag:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = Fn9033(m, o, az, aA)
	a = m.M
	if g == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if v != 0 {
		goto ah
	}
	c = 409
	goto a
y:
	if 1073741823 < Q {
		goto z
	}
	aq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bC = m.G5
	if l == bC {
		goto i
	}
	goto c
L:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto A
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto ai
	}
	c = 408
	goto a
M:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	Q = ao
	l = k
	goto y
A:
	P = Fn9040(m, O)
	a = m.M
	if P != 0 {
		goto aj
	}
	c = 408
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bB
	l = P
	goto y
z:
	bD = m.G5
	if l != bD {
		goto c
	}
	goto i
ae:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI != 0 {
		goto ak
	}
	c = 409
	goto a
B:
	au = Fn9040(m, R)
	a = m.M
	if au != 0 {
		e = au
		goto w
	}
	c = 409
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	g = T
	o = S
	az = b + 80
	aA = 1
	goto ag
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
N:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto D
	}
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP != 0 {
		goto an
	}
	c = 410
	goto a
D:
	aL = Fn9040(m, U)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	c = 410
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
O:
	bT = m.Env.PyObject_GetAttr(m, d, aM)
	a = m.M
	f = bT
	goto P
Q:
	X = 410
	if 1073741823 < w {
		c = X
		goto a
	}
	a0 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = X
	goto a
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	q = V
	aT = b + 80
	h = W
	aU = 4
	goto S
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10824
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 7248
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 24961
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+94797, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn9972(m, aK+10788, 182, aK+3962)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+94797, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn10019(m, Q, b+64, r, b+156, aQ+10824)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn10020(m, l3, b+64, b+112, l2, j, aT+10824, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7675
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 95378
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn10030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10824
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 7248
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 24961
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+94797, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn9972(m, aK+10743, 248, aK+3962)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+94797, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn10019(m, Q, b+64, r, b+156, aQ+10824)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn10020(m, l3, b+64, b+112, l2, j, aT+10824, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7675
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 95378
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn10150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn10076(m, bh+35240, 331, bh+4010)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+94797, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn10123(m, ah, b+64, G, b+124, bn+35278)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn10124(m, l3, b+64, b+96, l2, k, bq+35278, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7675
	goto C
D:
	a4 = 2
	goto E
}
func Fn10153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn10076(m, bh+59266, 517, bh+4010)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+94797, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn10123(m, ah, b+64, G, b+124, bn+59304)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn10124(m, l3, b+64, b+96, l2, k, bq+59304, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7675
	goto C
D:
	a4 = 2
	goto E
}
func Fn10154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn10076(m, bh+34861, 540, bh+4010)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+94797, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn10123(m, ah, b+64, G, b+124, bn+34899)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn10124(m, l3, b+64, b+96, l2, k, bq+34899, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7675
	goto C
D:
	a4 = 2
	goto E
}
func Fn10308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn10200(m, bn+70451, 214, bn+1213)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+94797, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+45664)
	a = m.M
a:
	a1 = m.G1
	Fn10200(m, a1+70451, 222, a1+1213)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+74495)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7675
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[104])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[105])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, p, ak, q, al, bt, r, am, s, an, bu, ao, bv, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, x, ay, Y, bz, y, az, Z, bA, aA, bB int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn10200(m, bn+72784, 463, bn+1213)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+94797, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+45664)
	a = m.M
a:
	a1 = m.G1
	Fn10200(m, a1+72784, 470, a1+1213)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+74495)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		q = aj
		goto M
	}
	bs = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	q = p
M:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		s = al
		goto O
	}
	bt = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	s = r
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		t = an
		goto Q
	}
	bu = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ao {
		goto R
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	t = ap
Q:
	if 1 < uint32(l2) {
		j = s
		k = t
		d = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = s
		k = t
		d = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = s
	k = t
	d = q
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	Y = x
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bz = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[101])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Z = y
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bA = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aA {
		goto ad
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aA + 1
ad:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	j = Z
	k = aB
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7675
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[105])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn10200(m, bn+73948, 530, bn+1213)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+94797, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+45664)
	a = m.M
a:
	a1 = m.G1
	Fn10200(m, a1+73948, 537, a1+1213)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+74495)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7675
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[104])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[105])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ad, bk, E, ae, P, af, Q, ag, bl, bm, R, ah, S, ai int32
	var F, bn, bo, bp, bq, br, aj, T, U, ak, bs, al, am, V, y, z int32
	var bt, bu, bv, bw, an, ao, h, c, bx, W, by, A, ap, aq, bz, bA int32
	var bB, ar, s, as, at, au, av, aw, ax, X, bC, ay, bD, az, bE, bF int32
	var i, G, H, bG, aA, bH, aB, bI, bJ, t, d, aC, aD, aE, aF, bK int32
	var bL, bM, bN, aG, aH, aI, u, aJ, bO, aK, bP, aL, bQ, bR, j, I int32
	var bS, aM, bT, aN, bU, bV, v, aO, e, aP, aQ, aR, aS, bW, bX, bY int32
	var bZ, aT, aU, aV, w, aW, b0, aX, b1, aY, b2, b3, k, Y, b4, aZ int32
	var b5, a0, b6, b7, x, l, a1, a2, a3, a4, B, J, Z, aa, ab, a5 int32
	var a6, a7, n, o, p, q, a8, ac, a9, f, g, ba, bb, r, K, bc int32
	var bd, C, L, b8, b9, ca, N, be, bf, O, bg, bh, bi, D int32
	var cb int64
	_, _ = bp, ca
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ae = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24961
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+94797, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bi = m.G1
	Fn10351(m, bi+79019, 42, bi+2776)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24961
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+94797, b+32)
	a = m.M
	goto d
F:
	C = y + 2
	goto c
G:
	C = y + 3
	goto c
g:
	ao = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	by = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bx, W, by)
	a = m.M
	if A == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		s = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
	s = A
o:
	as = m.Env.PyObject_IsInstance(m, h, s)
	a = m.M
	if as != -1 {
		goto I
	}
	a5 = s
	a6 = 44
J:
	a7 = 0
	n = a5
	o = a7
	p = a6
	q = a7
b:
	Fn10339(m, n)
	a = m.M
	Fn10339(m, o)
	a = m.M
	Fn10339(m, q)
	a = m.M
	a8 = m.G1
	Fn10351(m, a8+79019, p, a8+2776)
	a = m.M
	ac = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == ac {
		r = ac
		goto h
	}
	f = ac
	g = a9
a:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		r = f
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		r = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		D = r
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		D = r
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto f
p:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		C = T
		goto c
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto L
	}
	V = al
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = V
	z = b + 72 + V<<2
M:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if bt == 0 {
		C = y
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bu != 0 {
		goto N
	}
	C = y + 1
	goto c
C:
	bq = m.G1
	br = Fn10391(m, l3, ae, b+56, b+72, l2, E, bq+79267)
	a = m.M
	if br < 0 {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	bl = m.G1
	bm = Fn10391(m, l3, ae, b+56, b+72, l2, E, bl+79267)
	a = m.M
	if bm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bw == 0 {
		goto G
	}
	an = y + 4
	if an != 2 {
		y = an
		z = z + 16
		goto M
	}
	goto g
q:
	a5 = 0
	a6 = 44
	goto J
H:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto S
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aq, bA)
	a = m.M
	if bB == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ar = Fn10359(m, W)
	a = m.M
	if ar == 0 {
		goto q
	}
	s = ar
	goto o
I:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if as != 0 {
		goto T
	}
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		X = av
		goto U
	}
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	X = ax
U:
	if c != 0 {
		f = X
		g = c
		goto a
	}
	r = X
	goto h
T:
	bC = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if az == 0 {
		goto V
	}
	bE = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	i = bE
W:
	G = 45
	H = 0
	if i == H {
		Z = G
		goto j
	}
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[114])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aB == 0 {
		goto X
	}
	bI = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, h, aA)
	a = m.M
	t = bI
Y:
	if t == 0 {
		aa = i
		ab = G
		goto k
	}
	d = Fn10400(m, i, t)
	a = m.M
	if d == 0 {
		n = i
		o = t
		p = G
		q = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bK = m.G12
	if d == bK {
		goto u
	}
	bL = m.G11
	if d == bL {
		goto u
	}
	bM = m.G5
	if d != bM {
		goto Z
	}
u:
	bN = m.G12
	aI = base.B2i32(d == bN)
aa:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		goto ab
	}
	if 1073741823 < u {
		goto v
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[115])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aL == 0 {
		goto ac
	}
	bQ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	j = bQ
ad:
	I = 46
	if j == 0 {
		Z = I
		goto j
	}
	bS = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[115])))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aN == 0 {
		goto ae
	}
	bU = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	v = bU
af:
	if v != 0 {
		goto ag
	}
	aO = 0
	n = aO
	o = aO
	p = I
	q = j
	goto b
V:
	bF = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	i = bF
	goto W
k:
	n = aa
	o = 0
	p = ab
	q = H
	goto b
j:
	aa = 0
	ab = Z
	goto k
X:
	bJ = m.Env.PyObject_GetAttr(m, h, aA)
	a = m.M
	t = bJ
	goto Y
Z:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aG <= aH {
		aI = aH
		goto aa
	}
	n = aG
	o = 0
	p = G
	q = d
	goto b
l:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = J
	g = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	v = bV
	goto af
ab:
	if 1073741823 < u {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		J = d
		goto l
	}
	f = d
	g = c
	goto a
ac:
	bR = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	j = bR
	goto ad
ag:
	e = Fn10400(m, j, v)
	a = m.M
	if e == 0 {
		n = 0
		o = v
		p = I
		q = j
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bW = m.G12
	if e == bW {
		goto y
	}
	bX = m.G11
	if e == bX {
		goto y
	}
	bY = m.G5
	if e != bY {
		goto ah
	}
y:
	bZ = m.G12
	aV = base.B2i32(e == bZ)
ai:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV == 0 {
		goto aj
	}
	if 1073741823 < w {
		goto z
	}
	aW = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	b0 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[116])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aY == 0 {
		goto ak
	}
	b2 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	k = b2
al:
	Y = 47
	if k == 0 {
		Z = Y
		goto j
	}
	b4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[116])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if a0 == 0 {
		goto am
	}
	b6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	x = b6
an:
	if x == 0 {
		aa = k
		ab = Y
		goto k
	}
	l = Fn10400(m, k, x)
	a = m.M
	if l == 0 {
		n = k
		o = x
		p = Y
		q = H
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	if B == 1073741823 {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		f = l
		g = c
		goto a
	}
	J = l
	goto l
ah:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aT <= aU {
		aV = aU
		goto ai
	}
	n = e
	o = aT
	p = I
	q = 0
	goto b
am:
	b7 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	x = b7
	goto an
aj:
	if 1073741823 < w {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		J = e
		goto l
	}
	f = e
	g = c
	goto a
ak:
	b3 = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	k = b3
	goto al
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, w, U, F, V, G, W, bk, bl, H, X, I, Y int32
	var x, bm, bn, bo, bp, bq, Z, J, K, aa, br, ab, ac, L, i, j int32
	var bs, bt, bu, bv, ad, ae, bw, bx, af, ag, ah, ai, aj, by, N, bz int32
	var n, ak, al, bA, bB, bC, am, e, bD, an, bE, ao, bF, bG, g, y int32
	var ap, bH, bI, O, P, aq, ar, as, at, o, au, k, av, p, aw, ax int32
	var ay, az, aA, aB, bJ, aC, aD, aE, bK, bL, aF, aG, aH, aI, bM, Q int32
	var bN, q, aJ, aK, bO, bP, bQ, aL, aM, aN, f, bR, aO, bS, aP, bT int32
	var bU, h, z, aQ, bV, bW, R, S, aR, aS, aT, aU, r, aV, l, aW int32
	var s, aX, aY, aZ, a0, a1, a2, bX, bY, bZ, t, a3, a4, a5, a6, a7 int32
	var d, a8, c, A, a9, ba, B, bb, bc, u, C, b0, b1, b2, D, bd int32
	var be, E, bf, bg, bh, v int32
	var b3 int64
	_, _ = bo, b2
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b3 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 34106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+94797, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	bh = m.G1
	Fn11033(m, bh+34044, 51, bh+2830)
	a = m.M
	v = 0
f:
	m.G0 = b + 80
	return v
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 34106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24961
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, C+94797, b+32)
	a = m.M
	goto d
E:
	u = i + 2
	goto c
F:
	u = i + 3
	goto c
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+87)))
	if bx&16 != 0 {
		goto G
	}
	af = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		c = af
		goto b
	}
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	c = ah
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		v = c
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		v = c
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		v = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = c
	goto f
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	aa = Z
I:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if br == 0 {
		u = J
		goto c
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto I
	}
	L = ab
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
J:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs == 0 {
		u = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bt != 0 {
		goto K
	}
	u = i + 1
	goto c
B:
	bp = m.G1
	bq = Fn11118(m, l3, U, b+56, b+72, l2, w, bp+34106)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto o
m:
	if l2 != 2 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bk = m.G1
	bl = Fn11118(m, l3, U, b+56, b+72, l2, w, bk+34106)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto n
K:
	bu = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bu == 0 {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bv == 0 {
		goto F
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto g
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[119])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if n == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		e = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	e = n
p:
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ao == 0 {
		goto Q
	}
	bF = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	g = bF
R:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto S
	}
	if 1073741823 < y {
		goto q
	}
	ap = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G21
	if bH == bI {
		goto T
	}
	o = g
	au = b + 60
	k = 0
	av = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	p = Fn11022(m, o, au, av)
	a = m.M
	if k == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p != 0 {
		goto V
	}
	d = 54
a:
	a8 = m.G1
	Fn11033(m, a8+34044, d, a8+2830)
	a = m.M
	c = 0
	goto b
P:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto s
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, al, bB)
	a = m.M
	if bC != 0 {
		goto W
	}
	d = 54
	goto a
s:
	am = Fn11036(m, N)
	a = m.M
	if am != 0 {
		e = am
		goto p
	}
	d = 54
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	bG = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	g = bG
	goto R
t:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	d = a6
	goto a
k:
	bR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aP == 0 {
		goto X
	}
	bT = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	h = bT
Y:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < z {
		goto u
	}
	aQ = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bW = m.G21
	if bV == bW {
		goto aa
	}
	r = h
	aV = -2147483647
	l = 0
	aW = b + 60
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	s = Fn11022(m, r, aW, aV)
	a = m.M
	if l == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if s != 0 {
		goto ac
	}
	d = 56
	goto a
S:
	if y <= 1073741823 {
		goto ad
	}
	d = 54
	goto a
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
af:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	o = O
	au = b + 56
	k = P
	av = 2
	goto U
V:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bJ = m.G5
	if p != bJ {
		goto ag
	}
	aC = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		c = aC
		goto b
	}
	aE = m.G11
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	c = aE
	goto b
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+87)))
	if bL&16 != 0 {
		goto ah
	}
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		c = aF
		goto b
	}
	aH = m.G11
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	c = aH
	goto b
ah:
	aI = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[119])))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[122])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Q, bN)
	a = m.M
	if q == 0 {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		f = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	f = q
	goto k
ai:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto y
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aK, bP)
	a = m.M
	if bQ != 0 {
		goto aj
	}
	d = 56
	goto a
y:
	aL = Fn11036(m, Q)
	a = m.M
	if aL != 0 {
		f = aL
		goto k
	}
	d = 56
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ad:
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = 54
	if aM != 0 {
		d = aN
		goto a
	}
	a6 = aN
	a7 = e
	goto t
X:
	bU = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	h = bU
	goto Y
Z:
	if z <= 1073741823 {
		goto ak
	}
	d = 56
	goto a
aa:
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aS + 1
am:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	r = R
	aV = 2
	l = S
	aW = b + 56
	goto ab
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bX = m.G5
	bY = m.G12
	bZ = m.G11
	if s == bX {
		goto an
	}
	t = bY
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		c = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	c = t
	goto b
an:
	t = bZ
	goto ao
ak:
	a4 = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	a5 = 56
	if a4 != 0 {
		d = a5
		goto a
	}
	a6 = a5
	a7 = f
	goto t
}
