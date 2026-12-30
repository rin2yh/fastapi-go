//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p91"
	"unsafe"
)

func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, ae, u, v, d, f, k, w, x, l, af, ag, y, z, A int32
	var n, o, p, B, C, q, D, r, ah, E, F, ai, aj, s, G, t int32
	var H, I, ak, al, e, J, K, L, N, O, P, Q, R, g, S, c int32
	var am, an, T, h, ao, ap, aq, U, V, W, X, i, ar, as, at, j int32
	var Y, Z, aa, ab, ac int32
	var au int64
	_, _ = aq, at
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	d = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
l:
	x = 1
	if l2 < x {
		goto n
	}
	l = x
o:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 == 0 {
		goto p
	}
	y = 2
	z = l1 + l2<<(uint(y)%32)
	A = l << (uint(y) % 32)
	n = b + 64 + A
	o = 0
q:
	p = o << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+p)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == 0 {
		goto r
	}
	q = n + 4
	D = C
	r = b + 72 + A
s:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if ah == B {
		goto t
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		q = q + E
		D = F
		r = r + E
		goto s
	}
r:
	ai = m.G1
	aj = Fn534(m, B, b+64, n, b+76, ai+59474)
	a = m.M
	switch aj + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto u
	}
g:
	I = o + 1
	if I != f {
		o = I
		goto q
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < l2 {
		c = e
		goto c
	}
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto w
	}
	K = l2
	L = J
x:
	if e == 0 {
		goto h
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto x
	}
	P = N
w:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	Q = P + -1
y:
	if e == 0 {
		goto h
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto y
	}
	c = e
c:
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn533(m, an)
	a = m.M
	T = m.G1
	Fn487(m, T+59393, 30, T+1194)
	a = m.M
	if c != 0 {
		goto z
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	m.G0 = b + 80
	return 0
j:
	v = l2
	goto k
a:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ac = m.G1
	Fn487(m, ac+59393, 29, ac+1194)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 59474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, i+122245, b+32)
	a = m.M
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, h+122245, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
	goto c
n:
	l = l2
	goto o
p:
	ak = m.G1
	al = Fn535(m, l3, b+64, b+72, l, f, ak+59474, 1)
	a = m.M
	if al < 0 {
		goto b
	}
	goto v
u:
	t = *(*int32)(unsafe.Add(a, uint32(z+p)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(z+p)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	goto g
}
func Fn616(m *base.Module, l0 int32) int32 {
	a := m.M
	var ca, i, cb, av, cc, cd, ce, aw, ax, E, F, ay, az, aA, aB, aC int32
	var aD, T, cf, cg, ch, ci, U, aE, V, aF, cj, aG, W, ck, X, cl int32
	var aH, Y, aI, aJ, Z, aK, aL, y, aM, cm, aN, cn, G, aa, aO, co int32
	var aP, aQ, aR, aS, cp, aT, e, f, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ab, dk, dl, dm, dn, ac, do, dp, aU, dq, dr, h, aV, ds, aW, dt int32
	var aX, du, aY, dv, aZ, dw, a0, dx, a1, dy, a2, dz, a3, dA, a4, dB int32
	var a5, dC, a6, dD, a7, dE, a8, dF, a9, dG, ba, dH, bb, dI, bc, dJ int32
	var dK, dL, u, bd, dM, dN, dO, be, bf, v, bg, dP, dQ, dR, bh, bi int32
	var H, I, bj, bk, k, c, b, dS, dT, dU, dV, dW, z, A, dX, J int32
	var bl, dY, K, ad, B, ae, af, ag, dZ, d0, d1, d2, d3, bm, bn, ah int32
	var bo, d4, L, bp, l, ai, p, bq, j, br, bs, aj, bt, bu, bv, bw int32
	var bx, by, d5, d6, bz, bA, bB, w, d, x, N, bC, bD, bE, bF, bG int32
	var bH, d7, q, O, bI, bJ, d8, n, bK, d9, P, ak, C, al, am, an int32
	var ea, bL, bM, D, ao, eb, ap, bN, bO, bP, r, ec, ed, bQ, aq, ar int32
	var ee, o, Q, as, R, bR, bS, at, s, bT, bU, bV, bW, bX, ef, eg int32
	var bY, eh, bZ, b0, g, ei, ej, b1, t, ek, b2, b3, b4, b5, b6, el int32
	var S, em, b7, b8, en, eo, b9, au int32
	var ep, eq, er, es, et int64
	_, _, _ = cj, d6, ek
	ca = m.G0
	i = ca - 240
	m.G0 = i
	cb = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	if av == 0 {
		goto u
	}
	if av != l0 {
		goto v
	}
	au = 0
m:
	m.G0 = i + 240
	return au
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw + 1
w:
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2]))) = E
	F = 0
	if E == F {
		k = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
x:
	az = m.G1
	aA = m.Env.PyImport_AddModuleRef(m, az+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3]))) = aA
	if aA == 0 {
		k = F
		goto b
	}
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = aC
	if aC == 0 {
		k = F
		goto b
	}
	aD = 0
	T = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	ch = m.Env.PyObject_SetAttrString(m, cf, T+93996, cg)
	a = m.M
	if ch < aD {
		k = aD
		goto b
	}
	ci = m.G7
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	if U&-65536 == 51314688 {
		goto y
	}
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(i+aE))) = int32(uint32(U) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(U)>>(uint(aE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V + 24768
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 53884
	aF = i + 32
	cj = m.Env.PyOS_snprintf(m, aF, int32(200), V+71310, i)
	a = m.M
	aG = 1
	W = 0
	ck = m.Env.PyErr_WarnEx(m, W, aF, aG)
	a = m.M
	if ck < W {
		c = W
		b = aG
		goto a
	}
y:
	X = 0
	cl = m.G1
	aH = m.Env.PyTuple_New(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5]))) = aH
	if aH == X {
		k = X
		goto b
	}
	Y = 0
	aI = m.G1
	aJ = m.Env.PyBytes_FromStringAndSize(m, aI+122704, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6]))) = aJ
	if aJ == Y {
		k = Y
		goto b
	}
	Z = 0
	aK = m.G1
	aL = m.Env.PyUnicode_FromStringAndSize(m, aK+122704, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7]))) = aL
	if aL == Z {
		c = Z
		b = 1
		goto a
	}
	y = 0
	aM = 1
	cm = m.G1
	aN = m.Env.PyUnicode_DecodeUTF8(m, cm+132336, aM, y)
	a = m.M
	if aN == y {
		k = y
		goto b
	}
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[8]))) = aN
	G = 28
	aa = aM
z:
	aO = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aO+132256+G+-24))))
	aP = co & 31
	aQ = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, aO+132336+aa, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aR
	if aR == aQ {
		k = y
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aS == 0 {
		k = y
		goto b
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp+902036+G))) = aS
	aT = G + 4
	if aT != 96 {
		G = aT
		aa = aa + aP
		goto z
	}
	e = 1
	f = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[8])))
	cs = m.Env.PyObject_Hash(m, cr)
	a = m.M
	if cs == -1 {
		c = f
		b = e
		goto a
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[9])))
	cv = m.Env.PyObject_Hash(m, cu)
	a = m.M
	if cv == -1 {
		c = f
		b = e
		goto a
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	cy = m.Env.PyObject_Hash(m, cx)
	a = m.M
	if cy == -1 {
		c = f
		b = e
		goto a
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[11])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		c = f
		b = e
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[12])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		c = f
		b = e
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		c = f
		b = e
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		c = f
		b = e
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[15])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		c = f
		b = e
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[16])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		c = f
		b = e
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[17])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		c = f
		b = e
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[18])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		c = f
		b = e
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		c = f
		b = e
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[20])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		c = f
		b = e
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[21])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		c = f
		b = e
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[22])))
	c8 = m.Env.PyObject_Hash(m, c7)
	a = m.M
	if c8 == -1 {
		c = f
		b = e
		goto a
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[23])))
	db = m.Env.PyObject_Hash(m, da)
	a = m.M
	if db == -1 {
		c = f
		b = e
		goto a
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[24])))
	de = m.Env.PyObject_Hash(m, dd)
	a = m.M
	if de == -1 {
		c = f
		b = e
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[25])))
	dh = m.Env.PyObject_Hash(m, dg)
	a = m.M
	if dh == -1 {
		c = f
		b = e
		goto a
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[26])))
	if dj == 0 {
		goto A
	}
	ab = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	dn = m.Env.PyObject_SetAttr(m, dk, dl, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
A:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	do = m.G1
	dp = m.Env.PyDict_GetItemString(m, ac, do+24768)
	a = m.M
	if dp != 0 {
		goto B
	}
	aU = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	dr = m.Env.PyDict_SetItemString(m, ac, aU+24768, dq)
	a = m.M
	if dr < 0 {
		goto f
	}
B:
	h = 1
	aV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
	dt = m.Env.PyDict_SetItem(m, ds, aW, aW)
	a = m.M
	if 0 <= dt {
		goto C
	}
	c = h
	b = 4
a:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	if dT == 0 {
		goto D
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[2])))
	if c^1|base.B2i32(dV == 0) != 0 {
		goto d
	}
	dW = m.G1
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[27])))
	if A == 0 {
		goto g
	}
	dX = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[28])))
	if J < 1 {
		goto n
	}
	bl = J + -1
	dY = *(*int32)(unsafe.Add(a, uint32(A+bl<<3)+4))
	if dY < b {
		goto g
	}
	if J == 1 {
		goto n
	}
	K = 0
	ad = bl
E:
	B = int32(uint32(ad-K)>>1) + K
	ae = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+4))
	if b < ae {
		af = K
		ag = B
		goto F
	}
	if b <= ae {
		ah = B
		goto G
	}
	af = B + 1
	ag = ad
F:
	if af < ag {
		K = af
		ad = ag
		goto E
	}
	bm = B
	bn = ae
H:
	ah = bm + base.B2i32(bn < b)
G:
	if J <= ah {
		goto g
	}
	bo = A + ah<<3
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if d4 != b {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		g = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	g = L
c:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[2])))
	b1 = 0
	t = m.Env.PyFrame_New(m, z, g, ej, b1)
	a = m.M
	if t == b1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	ek = m.Env.PyTraceBack_Here(m, t)
	a = m.M
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if t == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto d
	}
	b6 = t
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
d:
	el = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	if S == 0 {
		goto e
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1]))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	if eo != 0 {
		goto K
	}
	b9 = -1
L:
	au = b9
	goto m
v:
	cc = m.G1
	cd = m.G6
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+118532)
	a = m.M
	au = -1
	goto m
b:
	c = k
	b = 1
	goto a
f:
	k = 1
	goto b
C:
	aX = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	dv = m.Env.PyDict_SetItem(m, du, aY, aY)
	a = m.M
	if !(0 <= dv) {
		c = h
		b = 10
		goto a
	}
	aZ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	dx = m.Env.PyDict_SetItem(m, dw, a0, a0)
	a = m.M
	if !(0 <= dx) {
		c = h
		b = 39
		goto a
	}
	a1 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	dz = m.Env.PyDict_SetItem(m, dy, a2, a2)
	a = m.M
	if !(0 <= dz) {
		c = h
		b = 44
		goto a
	}
	a3 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	dB = m.Env.PyDict_SetItem(m, dA, a4, a4)
	a = m.M
	if !(0 <= dB) {
		c = h
		b = 49
		goto a
	}
	a5 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	dD = m.Env.PyDict_SetItem(m, dC, a6, a6)
	a = m.M
	if !(0 <= dD) {
		c = h
		b = 54
		goto a
	}
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	dF = m.Env.PyDict_SetItem(m, dE, a8, a8)
	a = m.M
	if !(0 <= dF) {
		c = h
		b = 59
		goto a
	}
	a9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[15])))
	dH = m.Env.PyDict_SetItem(m, dG, ba, ba)
	a = m.M
	if !(0 <= dH) {
		c = h
		b = 64
		goto a
	}
	bb = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[14])))
	dJ = m.Env.PyDict_SetItem(m, dI, bc, bc)
	a = m.M
	if !(0 <= dJ) {
		c = h
		b = 69
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[14])))
	u = Fn617(m, dL)
	a = m.M
	if u == 0 {
		c = h
		b = 74
		goto a
	}
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, u)
	a = m.M
	if 0 <= dO {
		goto M
	}
	H = 74
	I = u
N:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		c = h
		b = H
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		c = h
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = h
	b = H
	goto a
M:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto f
	}
	bg = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	dQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	dR = m.Env.PyDict_SetItem(m, dP, dQ, v)
	a = m.M
	if !(0 <= dR) {
		H = 1
		I = v
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(z)+88))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = ai
	if l == ai {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
P:
	j = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if j == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
q:
	bs = m.G1
	aj = m.Env.PyCode_NewEmpty(m, bs+3704, bs+24763, b)
	a = m.M
	if aj != 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if j == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by == 0 {
		b6 = j
		goto J
	}
	goto d
n:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = 0
	bn = d3
	goto H
D:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.G3
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	m.Env.PyErr_SetString(m, d2, d0+24763)
	a = m.M
	goto e
h:
	N = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = l
	if N == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	d7 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[27])))
	if q != 0 {
		goto R
	}
	O = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if O == 0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[27]))) = O
	*(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[28]))) = 274877906945
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	g = d
	goto c
O:
	bz = 0
	bA = m.G1
	bB = m.Env.PyCode_NewEmpty(m, bA+3704, bA+24763, b)
	a = m.M
	if bB == bz {
		goto d
	}
	w = bz
	d = bB
	x = ai
	goto h
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d5 == j {
		w = j
		d = aj
		x = p
		goto h
	}
	d6 = m.Env.PyException_SetTraceback(m, l, j)
	a = m.M
	w = j
	d = aj
	x = p
	goto h
R:
	d8 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[28])))
	if n < 1 {
		goto t
	}
	bK = n + -1
	d9 = *(*int32)(unsafe.Add(a, uint32(q+bK<<3)+4))
	if d9 < b {
		r = n
		goto l
	}
	if n == 1 {
		goto t
	}
	P = 0
	ak = bK
S:
	C = int32(uint32(ak-P)>>1) + P
	al = *(*int32)(unsafe.Add(a, uint32(q+C<<3)+4))
	if b < al {
		am = P
		an = C
		goto T
	}
	if b <= al {
		D = C
		goto U
	}
	am = C + 1
	an = ak
T:
	if am < an {
		P = am
		ak = an
		goto S
	}
	bL = C
	bM = al
V:
	D = bL + base.B2i32(bM < b)
U:
	if n <= D {
		r = D
		goto l
	}
	ao = q + D<<3
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if eb != b {
		r = D
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
W:
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		g = d
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP
	if bP != 0 {
		g = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = d
	goto c
l:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[29])))
	if n != ed {
		o = n
		Q = q
		goto X
	}
	bQ = n + 64
	aq = m.Env.PyMem_Realloc(m, q, bQ<<3)
	a = m.M
	if aq == 0 {
		g = d
		goto c
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27]))) = aq
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[28])))
	o = ee
	Q = aq
X:
	if o <= r {
		bY = o
		goto Y
	}
	as = (o - r) & 3
	if as == 0 {
		at = o
		goto Z
	}
	R = o<<3 + Q + -8
	bR = as
aa:
	ep = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = ep
	bS = bR + -1
	if bS != 0 {
		R = R + -8
		bR = bS
		goto aa
	}
	at = o - as
Z:
	if 4294967292 < uint32(r-o) {
		goto ab
	}
	s = at<<3 + Q + -32
	bT = at
ac:
	bU = s + 24
	eq = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(s+32))) = eq
	bV = s + 16
	er = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = s + 8
	es = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = es
	*(*int64)(unsafe.Add(a, uint32(bU))) = er
	et = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = et
	bX = bT + -4
	if r < bX {
		s = s + -32
		bT = bX
		goto ac
	}
ab:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	bY = eg
Y:
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28]))) = bY + 1
	bZ = Q + r<<3
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	g = d
	goto c
t:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = 0
	bM = ea
	goto V
K:
	b9 = 0
	goto L
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cC, b, l, aF, v, N, aG, O, aH, P, aI, Q, aJ, R, aK int32
	var S, aL, T, aM, U, aN, V, aO, W, aP, cD, cE, X, aQ, Y, Z int32
	var aa, aR, aS, aT, ab, ac, cF, aU, aV, cG, cH, ad, aW, ae, aX, cI int32
	var aY, cJ, cK, cL, cM, aZ, cN, cO, a0, w, a1, x, a2, cP, a3, cQ int32
	var a4, y, a5, cR, a6, cS, a7, z, a8, cT, a9, cU, ba, A, bb, cV int32
	var bc, cW, bd, B, be, cX, bf, cY, bg, C, bh, cZ, bi, c0, bj, D int32
	var bk, c1, bl, c2, bm, E, bn, af, bo, ag, c3, bp, bq, ah, n, o int32
	var c4, c5, c6, c7, br, ai, bs, aj, bt, ak, bu, al, bv, am, bw, an int32
	var bx, ao, by, ap, bz, aq, bA, ar, bB, c8, c9, bC, da, db, bD, F int32
	var bE, as, bF, dc, bG, dd, bH, at, bI, de, bJ, df, bK, au, bL, dg int32
	var bM, dh, bN, av, bO, di, bP, dj, bQ, aw, bR, dk, bS, dl, bT, ax int32
	var bU, dm, bV, dn, bW, ay, bX, do, bY, dp, bZ, d, e, f, g, h int32
	var i, j, k, b0, G, az, aA, aB, b1, dq, b2, b3, H, dr, p, ds int32
	var b4, b5, dt, du, dv, dw, b6, b7, b8, b9, c, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, dx, q, dy, dz, dA, dB, dC, I, cm int32
	var cn, r, co, cp, cq, cr, cs, ct, s, aC, J, cu, cv, cw, t, K int32
	var dD, dE, dF, aD, L, cx, cy, cz, cA, cB int32
	var u, dG, dH, dI, dJ, dK, dL int64
	_, _, _, _ = dr, ds, dv, dF
	aE = 0
	cC = m.G0
	b = cC - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	l = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aE {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 49894
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	ds = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	b4 = p + 6388
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 2 {
		goto I
	}
	b5 = 10
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, p+122245, b)
	a = m.M
d:
	aD = 0
K:
	L = *(*int32)(unsafe.Add(a, uint32(b+112+aD)))
	if L == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	cz = aD + 4
	if cz != 44 {
		aD = cz
		goto K
	}
	cA = m.G1
	Fn1351(m, cA+49814, 503, cA+4081)
	a = m.M
	cB = 0
L:
	m.G0 = b + 160
	return cB
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 49894
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27185
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, K+122245, b+32)
	a = m.M
	goto d
M:
	t = o + 2
	goto a
N:
	t = o + 3
	goto a
b:
	aC = 0
O:
	J = *(*int32)(unsafe.Add(a, uint32(b+112+aC)))
	if J == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	cw = aC + 4
	if cw != 44 {
		aC = cw
		goto O
	}
	cB = s
	goto L
s:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	s = cs
	goto b
g:
	co = m.G1
	Fn1351(m, co+49814, 503, co+4081)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		s = 0
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	cr = 0
	if cq != 0 {
		s = cr
		goto b
	}
	cs = cr
	ct = r
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cb + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cc {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cc + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cf + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cg + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ci + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ck + 1
Z:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	dx = m.G2
	q = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	dz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	I = Fn1477(m, dy, dx+643, dz, c, dA, dB, dC)
	a = m.M
	if I == cl {
		r = c
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		s = I
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn == 0 {
		cs = I
		ct = c
		goto s
	}
	s = I
	goto b
u:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+152))
	b6 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if b6 != 0 {
		c = b6
		goto t
	}
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		r = b7
		goto g
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	r = b9
	goto g
c:
	b0 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[41])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	if b1 < 1 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if dq != 76 {
		goto u
	}
	b2 = m.G1
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[42]))) = b3
	H = *(*int32)(unsafe.Add(a, uint32(b2+908596+b3<<2)+1264))
	base.MemoryFill(m, H, int32(0), int32(76))
	dr = m.Env.PyObject_Init(m, H, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, H)
	a = m.M
	c = H
	goto t
h:
	switch l2 + -2 {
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
		goto aa
	default:
		goto F
	}
i:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 == 0 {
		goto ab
	}
	X = l2 << 2
	aQ = l1 + X
	Y = b + 64 + X
	Z = 0
ac:
	aa = Z << 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3+16+aa)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS == 0 {
		goto ad
	}
	aT = aS
	ab = b + 112 + X
	ac = Y + 4
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cF == aR {
		goto af
	}
	aU = 4
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aV != 0 {
		aT = aV
		ab = ab + aU
		ac = ac + aU
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cG = m.G1
	cH = Fn1454(m, aR, b+64, Y, b+156, cG+49894)
	a = m.M
	switch cH + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ag
	}
D:
	aY = Z + 1
	if aY != v {
		Z = aY
		goto ac
	}
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL != 0 {
		goto ai
	}
	cM = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aj
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aj:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 != 0 {
		x = a0
		goto ak
	}
	w = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	x = w
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a2 != 0 {
		y = a2
		goto am
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
an:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	y = a4
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 != 0 {
		z = a5
		goto ao
	}
	cR = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a6 {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a6 + 1
ap:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	z = a7
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a8 != 0 {
		A = a8
		goto aq
	}
	cT = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a9 {
		goto ar
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9 + 1
ar:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	A = ba
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		B = bb
		goto as
	}
	cV = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bc {
		goto at
	}
	cW = m.G22
	*(*int32)(unsafe.Add(a, uint32(cW))) = bc + 1
at:
	bd = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	B = bd
as:
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		C = be
		goto au
	}
	cX = m.G22
	bf = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bf {
		goto av
	}
	cY = m.G22
	*(*int32)(unsafe.Add(a, uint32(cY))) = bf + 1
av:
	bg = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	C = bg
au:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bh != 0 {
		D = bh
		goto aw
	}
	cZ = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bi {
		goto ax
	}
	c0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(c0))) = bi + 1
ax:
	bj = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	D = bj
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk != 0 {
		E = bk
		goto ay
	}
	c1 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bl {
		goto az
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bl + 1
az:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	E = bm
ay:
	if 1 < l2 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	bn = (2 - l2) & 3
	if bn == 0 {
		ah = l2
		goto aA
	}
	af = b + 112 + l2<<2
	bo = bn
	ag = l2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c3 == 0 {
		t = ag
		goto a
	}
	bp = ag + 1
	bq = bo + -1
	if bq != 0 {
		af = af + 4
		bo = bq
		ag = bp
		goto aB
	}
	ah = bp
aA:
	if uint32(l2+1) < 3 {
		d = x
		e = B
		f = D
		g = C
		h = A
		i = E
		j = y
		k = z
		goto c
	}
	n = b + 112 + ah<<2
	o = ah
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c4 == 0 {
		t = o
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if c5 != 0 {
		goto aD
	}
	t = o + 1
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto j
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	goto k
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto l
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	goto m
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	goto q
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	goto r
ab:
	cJ = m.G1
	cK = Fn1456(m, l3, b+64, b+112, l2, v, cJ+49894, 1)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto ah
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cI<<2))) = ae
	goto D
af:
	ad = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto D
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if c6 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if c7 == 0 {
		goto N
	}
	br = o + 4
	if br != 2 {
		n = n + 16
		o = br
		goto aC
	}
	d = x
	e = B
	f = D
	g = C
	h = A
	i = E
	j = y
	k = z
	goto c
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 != 0 {
		goto aS
	}
	c9 = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bC {
		goto aT
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = bC + 1
aT:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD != 0 {
		as = bD
		goto aU
	}
	F = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	as = F
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		at = bF
		goto aW
	}
	dc = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bG {
		goto aX
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bG + 1
aX:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	at = bH
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		au = bI
		goto aY
	}
	de = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bJ {
		goto aZ
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bJ + 1
aZ:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	au = bK
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		av = bL
		goto a0
	}
	dg = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bM {
		goto a1
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bM + 1
a1:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	av = bN
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		aw = bO
		goto a2
	}
	di = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < bP {
		goto a3
	}
	dj = m.G22
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP + 1
a3:
	bQ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	aw = bQ
a2:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bR != 0 {
		ax = bR
		goto a4
	}
	dk = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bS {
		goto a5
	}
	dl = m.G22
	*(*int32)(unsafe.Add(a, uint32(dl))) = bS + 1
a5:
	bT = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	ax = bT
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		ay = bU
		goto a6
	}
	dm = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bV {
		goto a7
	}
	dn = m.G22
	*(*int32)(unsafe.Add(a, uint32(dn))) = bV + 1
a7:
	bW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	ay = bW
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX != 0 {
		d = as
		e = aw
		f = ay
		g = ax
		h = av
		i = bX
		j = at
		k = au
		goto c
	}
	do = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bY {
		goto a8
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bY + 1
a8:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	d = as
	e = aw
	f = ay
	g = ax
	h = av
	i = bZ
	j = at
	k = au
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto v
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto w
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto B
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	goto C
G:
	b4 = p + 6849
	goto H
I:
	b5 = 2
	goto J
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, as, cf, K, at, X, au, Y, av, cg, ch, Z, aw, aa, ax int32
	var L, ci, cj, ck, cl, cm, ay, ab, ac, az, cn, aA, aB, ad, s, t int32
	var co, cp, cq, cr, aC, aD, N, ae, af, aE, cs, aF, aG, z, ct, cu int32
	var aH, aI, aJ, aK, aL, c, aM, aN, aO, cv, ag, cw, A, aP, aQ, cx int32
	var cy, cz, aR, j, cA, aS, cB, aT, cC, cD, l, O, aU, cE, cF, ah int32
	var ai, aV, aW, aX, aY, aZ, u, B, a0, cG, g, a1, a2, a3, a4, P int32
	var cH, cI, cJ, cK, a5, a6, a7, a8, a9, cL, aj, cM, C, ba, bb, cN int32
	var cO, cP, bc, r, cQ, cR, cS, bd, cT, be, bf, Q, ak, cU, cV, cW int32
	var bg, bh, cX, cY, h, bi, bj, bk, bl, cZ, c0, c1, bm, bn, al, bo int32
	var bp, bq, br, bs, am, bt, k, c2, bu, c3, bv, c4, c5, n, R, bw int32
	var c6, c7, an, ao, bx, by, bz, bA, v, bB, D, bC, c8, i, bD, bE int32
	var bF, bG, w, f, bH, c9, da, db, bI, dc, dd, de, bJ, df, dg, dh int32
	var E, di, dj, dk, dl, x, F, dm, dn, ap, aq, bK, bL, bM, bN, y int32
	var bO, G, bP, o, bQ, bR, bS, bT, bU, bV, H, bW, bX, bY, bZ, ar int32
	var b0, d, e, b1, p, q, b2, b3, S, b4, b5, T, b6, b7, I, U int32
	var do, dp, dq, V, b8, b9, W, ca, cb, cc, J int32
	var dr, cd int64
	_, _, _ = ck, ct, dq
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	as = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	dr = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27185
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+122245, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	cc = m.G1
	Fn2115(m, cc+101086, 48, cc+2373)
	a = m.M
	J = 0
g:
	m.G0 = b + 80
	return J
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, U+122245, b+32)
	a = m.M
	goto e
P:
	I = s + 2
	goto b
Q:
	I = s + 3
	goto b
h:
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[46])))
	if aE < 1 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if cs != 16 {
		goto r
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[46]))) = aG
	z = *(*int32)(unsafe.Add(a, uint32(aF+914132+aG<<2)+476))
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(z))) = cd
	ct = m.Env.PyObject_Init(m, z, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	c = z
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
T:
	aO = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[47])))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[48])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if A == 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		j = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	j = A
s:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto V
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	l = cC
W:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto X
	}
	if 1073741823 < O {
		goto t
	}
	aU = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G27
	if cE == cF {
		goto Y
	}
	aZ = b + 68
	u = 0
	B = l
	a0 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	g = Fn2107(m, B, aZ, a0)
	a = m.M
	if u == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	P = 49
	if g == 0 {
		d = c
		e = P
		goto a
	}
	cH = m.G22
	if g == cH {
		goto v
	}
	cI = m.G21
	if g == cI {
		goto v
	}
	cJ = m.G5
	if g != cJ {
		goto aa
	}
v:
	cK = m.G22
	a6 = base.B2i32(g == cK)
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a6 == 0 {
		goto ac
	}
	a9 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	cM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, aj, cM)
	a = m.M
	if C == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba + 1
	k = C
x:
	c2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[51])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bv == 0 {
		goto ae
	}
	c4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, bu)
	a = m.M
	n = c4
af:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto ag
	}
	if 1073741823 < R {
		goto y
	}
	bw = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G27
	if c6 == c7 {
		goto ah
	}
	v = 0
	bB = b + 68
	D = n
	bC = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	i = Fn2107(m, D, bB, bC)
	a = m.M
	if v == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	w = 51
	if i == 0 {
		d = c
		e = w
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto c
	}
	bH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[52])))
	da = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
	db = m.Env.PyDict_SetItem(m, f, c9, da)
	a = m.M
	if db < 0 {
		goto c
	}
	bI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	de = m.Env.PyDict_SetItem(m, f, dc, dd)
	a = m.M
	if de < 0 {
		goto c
	}
	bJ = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[56])))
	dg = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	dh = m.Env.PyDict_SetItem(m, f, df, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
	E = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	x = Fn2112(m, E+762548, 8, di, c, dj, dk, dl)
	a = m.M
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = m.G27
	if dm == dn {
		goto aj
	}
	y = 0
	bO = b + 68
	G = i
	bP = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	o = Fn2107(m, G, bO, bP)
	a = m.M
	if y == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if o == 0 {
		d = c
		e = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= H {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	if H == 1073741823 {
		p = o
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		p = o
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = o
	q = c
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		J = p
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		J = p
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		J = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	J = p
	goto g
D:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto al
	}
	ab = l2
	ac = b + 56 + l2<<2
	az = ay
am:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn == 0 {
		I = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto am
	}
	ad = aA
al:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = ad
	t = b + 56 + ad<<2
an:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if co == 0 {
		I = s
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cp != 0 {
		goto ao
	}
	I = s + 1
	goto b
M:
	cl = m.G1
	cm = Fn2223(m, l3, at, b+64, b+56, l2, K, cl+102021)
	a = m.M
	if cm < 0 {
		goto e
	}
	goto D
p:
	if l2 != 2 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto h
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cg = m.G1
	ch = Fn2223(m, l3, at, b+64, b+56, l2, K, cg+102021)
	a = m.M
	if ch < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto D
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cq == 0 {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cr == 0 {
		goto Q
	}
	aC = s + 4
	if aC != 2 {
		s = aC
		t = t + 16
		goto an
	}
	goto h
a:
	b1 = m.G1
	Fn2115(m, b1+101086, e, b1+2373)
	a = m.M
	p = 0
	q = d
	goto d
r:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aH != 0 {
		c = aH
		goto R
	}
	aI = 48
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		d = aJ
		e = aI
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	d = aL
	e = aI
	goto a
U:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto E
	}
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aQ, cy)
	a = m.M
	if cz != 0 {
		goto at
	}
	d = c
	e = 49
	goto a
E:
	aR = Fn2118(m, ag)
	a = m.M
	if aR != 0 {
		j = aR
		goto s
	}
	d = c
	e = 49
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
V:
	cD = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	l = cD
	goto W
X:
	am = 49
	if 1073741823 < O {
		d = c
		e = am
		goto a
	}
	bt = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		d = c
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = am
	goto a
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aZ = b + 64
	u = ai
	B = ah
	a0 = 2
	goto Z
aw:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		d = c
		e = P
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		d = c
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = P
	goto a
aa:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a5 < 0 {
		goto aw
	}
	a6 = a5
	goto ab
ac:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	cQ = m.G1
	cR = m.G6
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+50908)
	a = m.M
	d = c
	e = 57
	goto a
ad:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto G
	}
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, bb, cO)
	a = m.M
	if cP != 0 {
		goto ay
	}
	d = c
	e = 51
	goto a
G:
	bc = Fn2118(m, aj)
	a = m.M
	if bc != 0 {
		k = bc
		goto x
	}
	d = c
	e = 51
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	be = b + 68
	bf = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[62])))
	if ak != cU {
		goto aA
	}
	bg = 24
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(Q+bg)))
	if bh == 0 {
		goto H
	}
	cX = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, be, -2147483646, 0)
	a = m.M
	h = cX
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bk = 57
	if h == 0 {
		d = c
		e = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + 1
aD:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bm = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto o
	}
	al = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bp = al
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo
aE:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bm == 0 {
		d = c
		e = bk
		goto a
	}
	p = bm
	q = c
	goto d
H:
	cY = m.Env.PyObject_VectorcallDict(m, Q, be, int32(-2147483646), int32(0))
	a = m.M
	h = cY
	goto aC
aA:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cV&8 == 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bg = cW
	goto aB
ae:
	c5 = m.Env.PyObject_GetAttr(m, k, bu)
	a = m.M
	n = c5
	goto af
ag:
	ar = 51
	if 1073741823 < R {
		d = c
		e = ar
		goto a
	}
	b0 = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		d = c
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = ar
	goto a
ah:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aF:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	v = ao
	bB = b + 64
	D = an
	bC = 2
	goto ai
c:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if f == 0 {
		d = c
		e = w
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		d = c
		e = w
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	y = aq
	bO = b + 64
	G = ap
	bP = 2
	goto ak
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, co, b, cp, ac, ad, aC, cq, cr, o, I, cs, ct, cu, J, aD int32
	var c, ae, aE, cv, af, cw, B, aF, K, cx, cy, cz, aG, aH, aI, cA int32
	var cB, cC, aJ, ag, aK, aL, l, aM, aN, cD, cE, aO, r, aP, aQ, i int32
	var cF, cG, L, ah, aR, aS, aT, aU, C, s, aV, aW, cH, cI, e, aX int32
	var aY, aZ, a0, N, a1, a2, a3, a4, cJ, cK, a5, cL, ai, a6, a7, aj int32
	var cM, cN, cO, cP, a8, a9, ba, cQ, cR, cS, ak, bb, bc, al, D, bd int32
	var be, g, bf, bg, am, cT, bh, an, ao, cU, cV, bi, bj, d, O, cW int32
	var ap, p, cX, bk, aq, bl, bm, bn, cY, bo, bp, cZ, c0, c1, bq, ar int32
	var br, c2, t, u, v, c3, bs, c4, bt, c5, c6, h, w, bu, bv, bw int32
	var bx, c7, c8, c9, da, f, db, by, bz, bA, dc, dd, bB, P, bC, de int32
	var bD, df, dg, dh, bE, Q, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, R, S, as, di, dj, dk, dl, bU, at, dm, bV int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, T, q, dy, dz, au int32
	var bW, bX, dA, dB, n, dC, dD, av, aw, bY, bZ, b0, b1, b2, E, ax int32
	var b3, F, b4, b5, G, dE, b6, b7, U, V, W, X, j, k, b8, ay int32
	var az, x, aA, Y, b9, ca, cb, cc, Z, cd, ce, aa, cf, cg, ch, y int32
	var z, A, ci, cj, ck, cl, ab, cm, cn, H int32
	var dF int64
	_, _, _, _, _ = cu, cz, cP, cS, c1
	aB = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	cp = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aB {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 11252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 122704
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+122245, b+48)
	a = m.M
b:
	aL = m.G1
	Fn3370(m, aL+11234, 1768, aL+3301)
	a = m.M
	H = 0
c:
	m.G0 = b + 128
	return H
e:
	if A == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		H = y
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		H = y
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		H = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = y
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ch = m.G1
	Fn3370(m, ch+11234, aA, ch+3301)
	a = m.M
	y = 0
	z = ay
	A = az
	goto e
a:
	b8 = 0
	ay = b8
	az = b8
	x = j
	aA = k
	goto h
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
V:
	aN = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aO = 0
	r = m.Env.PyObject_VectorcallMethod(m, cE, b+104, int32(-2147483646), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	i = 1769
	if r == 0 {
		j = aO
		k = i
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cG = m.G27
	if cF == cG {
		goto W
	}
	C = l
	s = 0
	aV = b + 108
	aW = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	e = Fn3379(m, C, aV, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if s == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if e == a3 {
		j = N
		k = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G29
	if a4 == cJ {
		goto Y
	}
	cK = m.G28
	if a4 != cK {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 != 1 {
		aj = a5
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a6 <= 1073741823 {
		bc = a6
		al = ai
		goto C
	}
	D = ai
D:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		d = D
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		d = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = D
n:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ap = cW
aa:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ab
	}
	cX = m.G5
	if p != cX {
		goto ac
	}
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bk != 0 {
		ap = bk
		goto aa
	}
	aq = 0
	t = aq
	u = aq
	v = aq
ad:
	c3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bt == 0 {
		goto ae
	}
	c5 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	h = c5
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	w = 0
	if h == w {
		R = w
		S = w
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	if bw == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if bx == 0 {
		goto E
	}
	c7 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	f = c7
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = 0
	S = db
o:
	Fn3355(m, S)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	Fn3355(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3355(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	dj = m.G39
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = Fn3369(m, O, dk)
	a = m.M
	if dl != 0 {
		goto ah
	}
	V = w
	W = 0
	X = 1771
p:
	Fn3372(m, O, u, t, v)
	a = m.M
	ay = V
	az = d
	x = W
	aA = X
	goto h
ai:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto G
	}
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aI, cB)
	a = m.M
	if cC != 0 {
		goto aj
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = aJ
ak:
	j = aK
	k = 1769
	goto a
al:
	if o == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	aE = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[69])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[70])))
	cw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, af, cw)
	a = m.M
	if B == ae {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	l = B
	goto x
v:
	if l2 != 1 {
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	c = J
	goto q
w:
	cq = m.G1
	cr = Fn3462(m, l3, l1+l2<<2, b+104, b+100, l2, ac, cq+11252)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cr < 0 {
		goto al
	}
	if l2 != 0 {
		c = o
		goto q
	}
	if o != 0 {
		c = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 11252
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 122704
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, I+122245, b+80)
	a = m.M
	goto b
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
G:
	ag = Fn3383(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	if ag != 0 {
		l = ag
		goto x
	}
	aK = 0
	goto ak
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
W:
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	C = L
	s = ah
	aV = b + 104
	aW = 3
	goto X
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + 1
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
as:
	c2 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	t = p
	u = ar
	v = c2
	goto ad
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	cY = Fn3511(m)
	a = m.M
	if cY != 0 {
		j = bn
		k = i
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 27185
	cZ = m.G17
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, bp+52540, b+32)
	a = m.M
	j = bo
	k = i
	goto a
Z:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if g == 0 {
		j = N
		k = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	an = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an == am {
		goto at
	}
	ao = 0
	cU = m.T0[bh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cV = Fn3516(m, cU, 1)
	a = m.M
	if cV < ao {
		ay = ao
		az = ao
		x = am
		aA = i
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = an
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	D = al
	goto D
au:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= bb {
		D = ak
		goto D
	}
	bc = bb
	al = ak
	goto C
B:
	if aj < 2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cM = m.G1
	cN = m.G17
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+122329, b)
	a = m.M
	j = N
	k = i
	goto a
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 1 {
		goto au
	}
	aj = a7
	goto B
av:
	a8 = 0
	if aj < a8 {
		j = a8
		k = i
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 27185
	cQ = m.G17
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ba+52540, b+16)
	a = m.M
	j = a9
	k = i
	goto a
ae:
	c6 = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	h = c6
	goto af
E:
	if bv == 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if c8 != 0 {
		c9 = Fn3507(m, h, d)
		a = m.M
		f = c9
		goto F
	}
aw:
	da = Fn3508(m, h, d)
	a = m.M
	f = da
	goto F
ag:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = m.G28
	if dc != dd {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB <= P {
		goto M
	}
	if P <= bB>>1 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(de+P<<2))) = f
d:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if u == bJ {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		y = bR
		z = bQ
		A = d
		goto e
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	y = bT
	z = bQ
	A = d
	goto e
ax:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483646), bE)
	a = m.M
	if Q == bE {
		R = f
		S = bA
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
M:
	bD = 0
	df = m.Env.PyList_Append(m, c, f)
	a = m.M
	if df < bD {
		R = f
		S = bD
		goto o
	}
	goto d
ah:
	bU = m.G1
	Fn3370(m, bU+11234, 1771, bU+3301)
	a = m.M
	Fn3371(m, O, b+120, b+124, b+116)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G26
	if at != dm {
		goto az
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		q = d
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	q = d
O:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[72])))
	au = m.Env.PyUnicode_Concat(m, dz, q)
	a = m.M
	if au != 0 {
		goto aA
	}
	V = w
	W = q
	X = 1773
	goto p
az:
	dn = m.G24
	if at != dn {
		goto aB
	}
	do = m.G24
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = dq
P:
	if T != 0 {
		q = T
		goto O
	}
	V = w
	W = 0
	X = 1773
	goto p
aB:
	dr = m.G25
	if at == dr {
		ds = m.G25
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = du
		goto P
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	dx = m.Env.PyObject_Format(m, d, dw)
	a = m.M
	T = dx
	goto P
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[74])))
	n = Fn3367(m, dB)
	a = m.M
	if n == 0 {
		goto aC
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = m.G27
	if dC == dD {
		goto aD
	}
	b2 = -2147483647
	E = n
	ax = 0
	b3 = b + 108
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	F = Fn3379(m, E, b3, b2)
	a = m.M
	Fn3355(m, ax)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F != 0 {
		goto aF
	}
aC:
	U = 0
u:
	V = au
	W = U
	X = 1774
	goto p
aF:
	G = 0
	dE = m.G5
	Fn3418(m, F, G, G, dE)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		U = G
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		U = G
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	U = G
	goto u
aD:
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
aG:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b2 = 2
	E = av
	ax = aw
	b3 = b + 104
	goto aE
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, dD, b, dE, aK, aL, bo, dF, dG, v, ag, dH, dI, dJ, ah, bp int32
	var K, aM, l, ai, dK, dL, dM, bq, br, bs, dN, bt, dO, bu, dP, dQ int32
	var c, dR, bv, dS, dT, dU, dV, A, bw, dW, dX, bx, dY, by, bz, bA int32
	var bB, w, bC, bD, dZ, d0, aN, aO, bE, bF, d1, aj, ak, aP, aQ, L int32
	var bG, bH, N, bI, bJ, n, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS int32
	var bT, aR, O, aS, P, bU, aT, bV, aU, bW, aV, h, i, d, d2, o int32
	var bX, bY, d3, bZ, d4, b0, d5, d6, j, b1, d7, b2, d8, b3, d9, ea int32
	var f, b4, b5, b6, eb, ec, b7, b8, b9, ca, aW, ed, cb, ee, al, aX int32
	var am, cc, an, Q, x, k, p, ef, eg, cd, eh, aY, ce, aZ, cf, a0 int32
	var cg, a1, ch, ci, ei, ej, ek, cj, ck, cl, e, cm, cn, co, cp, el int32
	var em, en, eo, ep, eq, er, es, cq, cr, C, cs, ct, cu, cv, cw, cx int32
	var et, a2, eu, R, cy, cz, ev, ew, ex, cA, g, ey, cB, ao, ez, eA int32
	var eB, cC, q, cD, eC, eD, eE, cE, D, cF, cG, eF, eG, a3, a4, cH int32
	var cI, cJ, cK, cL, E, y, cM, cN, eH, z, cO, S, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ap, cX, cY, cZ, c0, c1, a5, c2, c3, eI, c4, c5 int32
	var c6, c7, c8, F, G, c9, a6, a7, a8, a9, da, db, dc, ba, bb, bc int32
	var bd, be, bf, bg, aq, bh, bi, bj, bk, bl, bm, bn, ar, as, at, au int32
	var av, aw, ax, ay, dd, de, T, U, V, W, X, Y, Z, aa, az, aA int32
	var aB, aC, aD, aE, aF, aG, df, dg, dh, di, dj, ab, r, ac, ad, s int32
	var t, ae, u, aH, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, H int32
	var I, J, dv, dw, dx, dy, dz, dA, aI, dB, dC, af int32
	var eJ int64
	_, _, _ = dJ, dM, dU
	aJ = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	dE = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	if l3 == aJ {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto a
	}
	if aK == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 59909
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai + 122704
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ai+122245, b+16)
	a = m.M
a:
	dh = m.G1
	Fn4266(m, dh+59598, 511, dh+1361)
	a = m.M
	af = 0
d:
	m.G0 = b + 112
	return af
g:
	if l == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if H == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dA
	if dA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		af = I
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		af = I
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		af = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	af = I
	goto d
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	du = m.G1
	Fn4266(m, du+59598, ae, du+1361)
	a = m.M
	H = ac
	I = 0
	J = ad
	goto g
y:
	ab = 0
	r = ab
	ac = ab
	ad = ab
	s = ab
	t = di
	ae = dj
	u = ab
	goto b
ad:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[76])))
	dO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bu == bs {
		goto ae
	}
	dP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, K, bt)
	a = m.M
	c = dP
af:
	if c != 0 {
		goto ag
	}
	di = 0
	dj = 513
	goto y
ah:
	if v == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
p:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	l = m.Env.PySet_New(m, aM)
	a = m.M
	if l != 0 {
		goto ad
	}
	di = aM
	dj = 512
	goto y
w:
	if l2 != 1 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	K = ah
	goto p
x:
	dF = m.G1
	dG = Fn4368(m, l3, l1+l2<<2, b+88, b+72, l2, aK, dF+59909)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dG < 0 {
		goto ah
	}
	if l2 != 0 {
		K = v
		goto p
	}
	if v != 0 {
		K = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 59909
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 122704
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+122245, b+48)
	a = m.M
	goto a
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	goto x
ae:
	dQ = m.Env.PyObject_GetAttr(m, K, bt)
	a = m.M
	c = dQ
	goto af
ag:
	dR = m.G5
	if c != dR {
		goto ak
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 22721
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bv+122409, b)
	a = m.M
	dV = m.G5
	A = 0
	az = A
	aA = A
	aB = dV
	aC = A
	aD = A
	aE = A
	aF = 513
	aG = A
al:
	df = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < df {
		r = az
		ac = aA
		ad = aC
		s = aD
		t = aE
		ae = aF
		u = aG
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg
	if dg != 0 {
		r = az
		ac = aA
		ad = aC
		s = aD
		t = aE
		ae = aF
		u = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	r = az
	ac = aA
	ad = aC
	s = aD
	t = aE
	ae = aF
	u = aG
	goto b
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G9
	dX = m.G1
	if bw == dW {
		goto am
	}
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[77])))
	dY = m.G33
	if bw != dY {
		goto an
	}
am:
	by = m.Env.PyDict_Size(m, c)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto ao
	}
	aP = by
	aQ = 1
	L = c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L != 0 {
		bI = aP
		bJ = aQ
		n = L
		goto A
	}
	bG = 0
	bH = 513
ap:
	N = 0
	T = N
	U = bG
	V = c
	W = N
	X = N
	Y = N
	Z = bH
	aa = N
q:
	if V == 0 {
		r = T
		ac = U
		ad = W
		s = X
		t = Y
		ae = Z
		u = aa
		goto b
	}
	az = T
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	aF = Z
	aG = aa
	goto al
A:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		bN = bK
		bO = bK
		bP = aJ
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	B = 0
	if bM != 0 {
		bN = B
		bO = B
		bP = B
		goto B
	}
	bQ = 0
	bR = B
	bS = B
	bT = B
aq:
	O = bQ
	P = bR
	aT = c
	aU = bS
	aV = bT
	aR = O
	aS = P
	bU = aT
	bV = aU
	bW = aV
C:
	switch aR {
	case 0:
		goto ar
	default:
	}
	h = aS
	i = bV
D:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	d2 = Fn4399(m, n, bI, b+108, d, b+104, bJ)
	a = m.M
	switch d2 + 1 {
	case 0:
		ar = d
		as = h
		at = d
		au = i
		av = d
		aw = d
		ax = 513
		ay = d
		goto as
	case 1:
		goto at
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	d3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[78])))
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if b0 == 0 {
		goto au
	}
	d5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, o, bZ)
	a = m.M
	j = d5
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	b1 = 514
	if j == 0 {
		bg = i
		goto s
	}
	d7 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[79])))
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if b3 == 0 {
		goto aw
	}
	d9 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, j, b2)
	a = m.M
	f = d9
ax:
	if f == 0 {
		bg = i
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G28
	if b6 == eb {
		goto ay
	}
	ec = m.G29
	if b6 != ec {
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		an = b7
		Q = b7
		goto t
	}
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	ca = 0
	al = ca
	aX = b9
	am = ca
aA:
	if 1073741823 < aX {
		an = al
		Q = am
		goto t
	}
	cc = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		an = al
		Q = am
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = al
	Q = am
t:
	x = an
	k = i
aB:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		goto aC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eg = m.G28
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ef != eg {
		goto aD
	}
	if cd <= x {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eh+x<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ce < 1073741824 {
		a0 = aY
		cg = ce
		goto F
	}
	a1 = aY
G:
	cl = x + 1
	e = a1
aE:
	if k == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	co = m.Env.PySet_Contains(m, l, e)
	a = m.M
	if -1 < co {
		cw = co
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = m.G53
	if cp == el {
		goto I
	}
	em = m.G53
	en = m.Env.PyType_IsSubtype(m, cp, em)
	a = m.M
	if en != 0 {
		goto I
	}
	F = d
	G = 515
c:
	c9 = 0
	a6 = c9
	a7 = c9
	a8 = F
	a9 = G
J:
	ba = a6
	bb = a7
	bc = a8
	bd = a9
	be = 0
K:
	bh = ba
	bi = 0
	bj = e
	bk = bb
	bl = bc
	bm = bd
	bn = be
L:
	ar = bh
	as = o
	at = bi
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
as:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		T = ar
		U = as
		V = at
		W = au
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		T = ar
		U = as
		V = at
		W = au
		X = av
		Y = aw
		Z = ax
		aa = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	T = ar
	U = as
	V = at
	W = au
	X = av
	Y = aw
	Z = ax
	aa = ay
	goto q
M:
	bI = 0
	bJ = bB
	n = w
	goto A
an:
	if bx == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bB = 0
	w = m.Env.PyObject_VectorcallMethod(m, bx, b+88, int32(-2147483647), bB)
	a = m.M
	if w != 0 {
		goto aG
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bG = bC
	bH = 513
	goto ap
ao:
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + bA
	aP = by
	aQ = bA
	L = c
	goto z
f:
	aP = aj
	aQ = 0
	L = ak
	goto z
aF:
	d1 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aj = 0
	ak = d1
	goto f
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dZ = m.G29
	if bD == dZ {
		goto M
	}
	d0 = m.G28
	if bD == d0 {
		goto M
	}
	aN = m.Env.PyObject_GetIter(m, w)
	a = m.M
	aO = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		aj = aO
		ak = aN
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		aj = aO
		ak = aN
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aj = aO
	ak = aN
	goto f
B:
	bQ = 1
	bR = bN
	bS = bO
	bT = bP
	goto aq
s:
	aq = 0
	bh = aq
	bi = aq
	bj = bg
	bk = aq
	bl = d
	bm = b1
	bn = aq
	goto L
N:
	bf = 0
	bh = bf
	bi = f
	bj = i
	bk = bf
	bl = d
	bm = b1
	bn = bf
	goto L
O:
	dc = 0
	ba = dc
	bb = da
	bc = db
	bd = 515
	be = dc
	goto K
P:
	da = 0
	db = d
	goto O
Q:
	F = d
	G = 516
	goto c
R:
	a6 = 0
	a7 = g
	a8 = d
	a9 = cB
	goto J
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		H = h
		I = c6
		J = i
		goto g
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	H = h
	I = c8
	J = i
	goto g
aH:
	F = d
	G = 520
	goto c
ar:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	O = 1
	P = bW
	aR = O
	aS = P
	goto C
au:
	d6 = m.Env.PyObject_GetAttr(m, o, bZ)
	a = m.M
	j = d6
	goto av
aw:
	ea = m.Env.PyObject_GetAttr(m, j, b2)
	a = m.M
	f = ea
	goto ax
az:
	aW = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	if aW == 0 {
		goto N
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if cb == 0 {
		goto N
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	al = -1
	aX = ee
	am = cb
	goto aA
e:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		h = o
		i = k
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		h = o
		i = k
		goto D
	}
	O = 0
	P = o
	aT = p
	aU = k
	aV = o
	aR = O
	aS = P
	bU = aT
	bV = aU
	bW = aV
	goto C
aC:
	ch = m.T0[Q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ch != 0 {
		cl = x
		e = ch
		goto aE
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto e
	}
	ei = m.G18
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn4290(m, ci, ej)
	a = m.M
	if ek == 0 {
		bg = k
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg + 1
	a1 = a0
	goto G
aD:
	if cd <= x {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p+x<<2+16)))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cf {
		a1 = aZ
		goto G
	}
	a0 = aZ
	cg = cf
	goto F
H:
	if cw != 1 {
		goto aI
	}
	cx = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[81])))
	eu = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, et, a2, eu)
	a = m.M
	if R == 0 {
		goto aJ
	}
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		g = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cy + 1
	g = R
T:
	ey = m.G1
	cB = 517
	ao = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ao == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[82])))
	eA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eB = m.G26
	if eA == eB {
		q = ao
		goto aK
	}
	cC = Fn4407(m, ao, ez)
	a = m.M
	if cC == 0 {
		goto R
	}
	q = cC
aK:
	cD = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	eE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = Fn4393(m, b+88, 3, eE+81, cE<<25>>31+int32(uint32(cE)>>2)&7)
	a = m.M
	if D == 0 {
		a6 = q
		a7 = g
		a8 = d
		a9 = cB
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	eF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eG = m.G27
	if eF == eG {
		goto aL
	}
	cL = -2147483647
	E = g
	y = 0
	cM = b + 80
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[86])))
	if z == 0 {
		cY = E
		cZ = y
		c0 = D
		goto aN
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cO + 1
aO:
	S = m.Env.PyObject_Vectorcall(m, E, cM, cL, z)
	a = m.M
	if y == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto V
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	ap = 0
	if S != 0 {
		goto aP
	}
	cX = 0
	cY = cX
	cZ = ap
	c0 = cX
aN:
	ba = 0
	bb = cY
	bc = cZ
	bd = 516
	be = c0
	goto K
I:
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_ExceptionMatches(m, ep)
	a = m.M
	if eq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	es = m.G40
	if er != es {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		C = e
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	C = e
Y:
	cs = m.Env.PySet_Contains(m, l, C)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	cv = 0
	if cv <= cs {
		cw = cs
		goto H
	}
	da = cv
	db = 0
	goto O
aQ:
	cr = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if cr == 0 {
		goto P
	}
	C = cr
	goto Y
aI:
	eI = m.Env.PySet_Add(m, l, e)
	a = m.M
	if eI != -1 {
		x = cl
		k = e
		goto aB
	}
	goto aH
aJ:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aR
	}
	ev = m.G13
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cz, ew)
	a = m.M
	if ex == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	cA = Fn4269(m, a2)
	a = m.M
	if cA == 0 {
		goto Q
	}
	g = cA
	goto T
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cH + 1
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cI + 1
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cL = 2
	E = a3
	y = a4
	cM = b + 76
	goto aM
aP:
	c1 = 0
	Fn4301(m, S, c1, c1)
	a = m.M
	a5 = 516
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		F = ap
		G = a5
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		F = ap
		G = a5
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = ap
	G = a5
	goto c
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aJ, cH, ah, aK, ar, aL, as, aM, cI, cJ, at, aN, au, aO int32
	var ai, cK, cL, cM, cN, cO, aP, av, aw, aQ, cP, aR, aS, ax, u, v int32
	var cQ, cR, cS, cT, aT, cU, aU, c, h, cV, aV, cW, cX, i, aW, cY int32
	var ay, cZ, C, aX, aY, c0, c1, c2, aZ, j, c3, a0, c4, a1, c5, c6 int32
	var s, a2, a3, a4, a5, a6, a7, a8, a9, c7, ba, c8, bb, c9, da, k int32
	var db, bc, dc, bd, dd, de, w, be, bf, df, dg, bg, bh, dh, bi, di int32
	var bj, dj, dk, q, bk, dl, az, dm, D, bl, bm, dn, do, dp, bn, l int32
	var dq, bo, dr, bp, ds, dt, x, bq, br, bs, bt, bu, bv, bw, du, aA int32
	var dv, E, bx, by, dw, dx, dy, bz, n, dz, bA, dA, bB, dB, dC, d int32
	var bC, bD, dD, bE, dE, bF, dF, dG, o, dH, bG, dI, bH, dJ, dK, y int32
	var bI, bJ, dL, dM, aB, aC, bK, bL, bM, bN, z, F, bO, bP, p, bQ int32
	var bR, bS, bT, bU, bV, dN, bW, dO, bX, dP, dQ, e, dR, dS, dT, dU int32
	var bY, bZ, b0, b1, b2, dV, b3, dW, b4, dX, dY, r, dZ, b5, d0, b6 int32
	var d1, d2, t, b7, b8, d3, b9, ca, cb, cc, d4, cd, d5, ce, d6, d7 int32
	var d8, d9, cf, cg, ch, ci, aD, cj, ck, cl, aE, aF, aG, G, H, I int32
	var J, aH, cm, cn, K, L, N, O, aI, P, Q, R, S, T, co, cp int32
	var U, V, W, X, Y, Z, aa, ab, cq, cr, ac, ad, ae, aj, ak, al int32
	var cs, ct, f, g, cu, A, B, cv, cw, am, cx, cy, an, cz, cA, af int32
	var ao, ea, eb, ec, ap, cB, cC, aq, cD, cE, cF, ag int32
	var ed int64
	_, _ = cM, ec
	cG = m.G0
	b = cG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	ed = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
	if l3 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 35557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27185
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, ai+122245, b)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	cF = m.G1
	Fn4561(m, cF+35504, 29, cF+2802)
	a = m.M
	ag = 0
e:
	m.G0 = b + 80
	return ag
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 35557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ao+122245, b+32)
	a = m.M
	goto c
X:
	af = u + 2
	goto b
Y:
	af = u + 3
	goto b
f:
	cU = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aV == 0 {
		goto Z
	}
	cW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	i = cW
aa:
	if i != 0 {
		goto ab
	}
	f = 0
	g = 31
a:
	cu = m.G1
	Fn4561(m, cu+35504, g, cu+2802)
	a = m.M
	A = 0
	B = f
t:
	if B == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		ag = A
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		ag = A
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		ag = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ag = A
	goto e
u:
	aP = (2 - l2) & 3
	if aP == 0 {
		ax = l2
		goto ac
	}
	av = l2
	aw = b + 72 + l2<<2
	aQ = aP
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cP == 0 {
		af = av
		goto b
	}
	aR = av + 1
	aS = aQ + -1
	if aS != 0 {
		av = aR
		aw = aw + 4
		aQ = aS
		goto ad
	}
	ax = aR
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = ax
	v = b + 72 + ax<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cQ == 0 {
		af = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cR != 0 {
		goto af
	}
	af = u + 1
	goto b
U:
	cN = m.G1
	cO = Fn4602(m, l3, aK, b+56, b+72, l2, ah, cN+35557)
	a = m.M
	if cO < 0 {
		goto c
	}
	goto u
r:
	if l2 != 2 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto f
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	cI = m.G1
	cJ = Fn4602(m, l3, aK, b+56, b+72, l2, ah, cI+35557)
	a = m.M
	if cJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto s
af:
	cS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cT == 0 {
		goto Y
	}
	aT = u + 4
	if aT != 2 {
		u = aT
		v = v + 16
		goto ae
	}
	goto f
Z:
	cX = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	i = cX
	goto aa
ab:
	aW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	ay = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[91])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ay, cZ)
	a = m.M
	if C == 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		j = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	j = C
v:
	c3 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92])))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a1 == 0 {
		goto al
	}
	c5 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	s = c5
am:
	a2 = 31
	if s == 0 {
		aE = j
		aF = i
		aG = a2
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	a5 = m.Env.PyObject_IsInstance(m, i, s)
	a = m.M
	if a5 != -1 {
		goto an
	}
	G = 0
	H = s
	I = i
	J = a2
x:
	aH = 0
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		K = G
		L = H
		N = aH
		O = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = G
	L = H
	N = aH
	O = J
l:
	aI = 0
	if K == aI {
		U = L
		V = aI
		W = N
		X = O
		goto m
	}
	P = K
	Q = L
	R = aI
	S = N
	T = O
y:
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		U = Q
		V = R
		W = S
		X = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	U = Q
	V = R
	W = S
	X = T
m:
	if U == 0 {
		ac = V
		ad = W
		ae = X
		goto n
	}
	Y = U
	Z = V
	aa = W
	ab = X
z:
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		ac = Z
		ad = aa
		ae = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ac = Z
	ad = aa
	ae = ab
n:
	if ac == 0 {
		f = ad
		g = ae
		goto a
	}
	aj = ac
	ak = ad
	al = ae
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		f = ak
		g = al
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		f = ak
		g = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	f = ak
	g = al
	goto a
k:
	G = aE
	H = 0
	I = aF
	J = aG
	goto x
A:
	aE = 0
	aF = i
	aG = 31
	goto k
ak:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn4563(m, ay)
	a = m.M
	if aZ == 0 {
		goto A
	}
	j = aZ
	goto v
al:
	c6 = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	s = c6
	goto am
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if a5 == 0 {
		goto o
	}
	c7 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[89])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bb == 0 {
		goto aq
	}
	c9 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, h, ba)
	a = m.M
	k = c9
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 32
	goto a
D:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		A = cj
		B = aD
		goto t
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	A = cl
	B = aD
	goto t
o:
	aD = 0
	goto D
aq:
	da = m.Env.PyObject_GetAttr(m, h, ba)
	a = m.M
	k = da
	goto ar
as:
	db = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bd == 0 {
		goto at
	}
	dd = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	w = dd
au:
	if w != 0 {
		goto av
	}
	cg = k
	ch = 32
aw:
	ci = 0
	Y = cg
	Z = ci
	aa = ci
	ab = ch
	goto z
at:
	de = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	w = de
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if dg&268435456 == 0 {
		goto o
	}
	dh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[93])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bj == 0 {
		goto ax
	}
	dj = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = dj
ay:
	if q != 0 {
		goto az
	}
	f = 0
	g = 33
	goto a
ax:
	dk = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = dk
	goto ay
az:
	bk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[90])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[91])))
	dm = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, az, dm)
	a = m.M
	if D == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		l = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
	l = D
G:
	dq = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[94])))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bp == 0 {
		goto aB
	}
	ds = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l, bo)
	a = m.M
	x = ds
aC:
	if x != 0 {
		goto aD
	}
	G = 0
	H = l
	I = q
	J = 33
	goto x
H:
	aE = 0
	aF = q
	aG = 33
	goto k
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bm, do)
	a = m.M
	if dp == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn4563(m, az)
	a = m.M
	if bn == 0 {
		goto H
	}
	l = bn
	goto G
aB:
	dt = m.Env.PyObject_GetAttr(m, l, bo)
	a = m.M
	x = dt
	goto aC
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if q != x {
		goto o
	}
	bw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[90])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	dv = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aA, dv)
	a = m.M
	if E == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		n = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	n = E
L:
	dz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[96])))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bB == 0 {
		goto aG
	}
	dB = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	d = dB
aH:
	if d != 0 {
		goto aI
	}
	cg = n
	ch = 35
	goto aw
p:
	f = 0
	g = 35
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aJ
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, by, dx)
	a = m.M
	if dy == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bz = Fn4563(m, aA)
	a = m.M
	if bz == 0 {
		goto p
	}
	n = bz
	goto L
aG:
	dC = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	d = dC
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[89])))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bF == 0 {
		goto aK
	}
	dF = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	o = dF
aL:
	if o != 0 {
		goto aM
	}
	aj = d
	ak = 0
	al = 35
	goto ao
aK:
	dG = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	o = dG
	goto aL
aM:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[89])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto aN
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	y = dJ
aO:
	if y != 0 {
		goto aP
	}
	Y = o
	Z = d
	aa = 0
	ab = 35
	goto z
aN:
	dK = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	y = dK
	goto aO
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G27
	if dL == dM {
		goto aQ
	}
	z = 0
	F = d
	bO = b + 60
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	p = Fn4564(m, F, bO, bP)
	a = m.M
	if z == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	if p == 0 {
		goto p
	}
	dN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[97])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bX == 0 {
		goto aS
	}
	dP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	e = dP
aT:
	if e != 0 {
		goto aU
	}
	f = p
	g = 36
	goto a
aQ:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	z = aC
	F = aB
	bO = b + 56
	bP = 2
	goto aR
aS:
	dQ = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	e = dQ
	goto aT
aU:
	dR = m.G22
	if e == dR {
		goto R
	}
	dS = m.G21
	if e == dS {
		goto R
	}
	dT = m.G5
	if e != dT {
		goto aX
	}
R:
	dU = m.G22
	b0 = base.B2i32(e == dU)
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if b0 == 0 {
		goto g
	}
	dV = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[98])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b4 == 0 {
		goto aZ
	}
	dX = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	r = dX
a0:
	if r != 0 {
		goto a1
	}
	f = p
	g = 37
	goto a
aX:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aY
	}
	K = e
	L = bY
	N = p
	O = 36
	goto l
g:
	d4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[97])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ce == 0 {
		goto a2
	}
	d6 = m.G5
	d7 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, d6)
	a = m.M
	cf = d7
a3:
	if 0 <= cf {
		aD = p
		goto D
	}
	f = p
	g = 38
	goto a
aZ:
	dY = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	r = dY
	goto a0
a1:
	dZ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[97])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b6 == 0 {
		goto a4
	}
	d1 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	t = d1
a5:
	b7 = 37
	b8 = 0
	if t != 0 {
		goto a6
	}
	P = r
	Q = b8
	R = 0
	S = p
	T = b7
	goto y
a4:
	d2 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	t = d2
	goto a5
a6:
	d3 = m.Env.PyObject_SetItem(m, r, t, p)
	a = m.M
	if d3 < 0 {
		P = r
		Q = b8
		R = t
		S = p
		T = b7
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
a2:
	d8 = m.G5
	d9 = m.Env.PyObject_SetAttr(m, c, cd, d8)
	a = m.M
	cf = d9
	goto a3
}
func Fn4828(m *base.Module, l0 int32) int32 {
	a := m.M
	var cf, e, cg, al, ch, ci, cj, am, an, G, Q, ao, ap, aq, ar, as int32
	var at, R, ck, cl, cm, cn, S, au, T, av, co, aw, U, cp, ax, cq int32
	var ay, az, aA, aB, V, aC, aD, W, H, X, Y, aE, cr, aF, aG, I int32
	var cs, J, ct, aH, aI, aJ, Z, aK, K, y, cu, aL, aM, cv, aN, aa int32
	var cw, cx, cy, aO, cz, cA, aP, z, aQ, aR, aS, aT, cB, cC, aU, cD int32
	var cE, cF, cG, ab, cH, cI, cJ, cK, ac, cL, cM, aV, cN, cO, cP, cQ int32
	var cR, aW, cS, r, cT, s, aX, cU, aY, u, aZ, cV, cW, cX, a0, a1 int32
	var a2, a3, a4, cY, cZ, t, a5, c0, a6, v, a7, c1, c2, c3, a8, a9 int32
	var ba, bb, bc, c4, c5, b, A, j, bd, be, c6, c7, c8, c9, da, db int32
	var bf, dc, dd, bg, bh, bi, bj, de, df, bk, bl, bm, dg, dh, bn, ad int32
	var bo, bp, ae, di, bq, dj, dk, o, dl, dm, dn, br, do, dp, bs, bt int32
	var bu, bv, k, bw, af, bx, dq, dr, ds, B, dt, du, dv, dw, l, dx int32
	var C, dy, dz, dA, by, dB, dC, bz, bA, bB, bC, D, dD, dE, dF, dG int32
	var p, bD, dH, dI, dJ, dK, bE, dL, dM, bF, bG, bH, bI, E, dN, dO int32
	var dP, dQ, q, bJ, dR, dS, dT, dU, bK, dV, dW, bL, bM, bN, bO, ag int32
	var bP, dX, dY, n, dZ, d0, d1, F, w, bQ, bR, bS, d2, d3, d4, bT int32
	var bU, bV, bW, bX, bY, x, bZ, b0, d5, d6, d7, b1, b2, ah, ai, L int32
	var N, O, i, f, g, h, b3, b4, b5, b6, b7, b8, b9, c, d, d8 int32
	var ca, d9, ea, aj, cb, P, eb, cc, cd, ec, ed, ee, ef, eg, eh, ce int32
	var ak int32
	_, _, _, _, _ = co, dx, dH, dR, dZ
	cf = m.G0
	e = cf - 256
	m.G0 = e
	cg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[99])))
	if al == 0 {
		goto z
	}
	if al != l0 {
		goto A
	}
	ak = 0
i:
	m.G0 = e + 256
	return ak
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
B:
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99]))) = l0
	G = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100]))) = G
	Q = 0
	if G != 0 {
		goto C
	}
	c = Q
	d = 1
a:
	d8 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[99])))
	if ca == 0 {
		goto D
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[100])))
	if c^1|base.B2i32(ea == 0) != 0 {
		P = ca
		goto E
	}
	aj = m.G1
	Fn4840(m, aj+57191, d, aj+3136)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	if cb == 0 {
		goto d
	}
	P = cb
E:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[99]))) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[99])))
	if eh != 0 {
		goto F
	}
	ce = -1
G:
	ak = ce
	goto i
A:
	ch = m.G1
	ci = m.G6
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+120766)
	a = m.M
	ak = -1
	goto i
C:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
H:
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[101]))) = aq
	if aq == 0 {
		c = Q
		d = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102]))) = as
	if as == 0 {
		c = Q
		d = 1
		goto a
	}
	at = 0
	R = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	cm = m.Env.PyObject_SetAttrString(m, ck, R+93996, cl)
	a = m.M
	if !(at <= cm) {
		c = at
		d = 1
		goto a
	}
	cn = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(cn)))
	if S&-65536 == 51314688 {
		goto I
	}
	au = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(S)>>(uint(au)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T + 57196
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T + 53884
	av = e + 48
	co = m.Env.PyOS_snprintf(m, av, int32(200), T+71310, e+au)
	a = m.M
	aw = 1
	U = 0
	cp = m.Env.PyErr_WarnEx(m, U, av, aw)
	a = m.M
	if cp < U {
		c = U
		d = aw
		goto a
	}
I:
	ax = 0
	cq = m.G1
	ay = m.Env.PyTuple_New(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103]))) = ay
	if ay == 0 {
		c = ax
		d = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+122704, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[104]))) = aB
	if aB == 0 {
		c = az
		d = 1
		goto a
	}
	V = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+122704, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105]))) = aD
	if aD == V {
		c = V
		d = 1
		goto a
	}
	W = 0
	H = W
	X = W
	Y = W
J:
	aE = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+345040+H))))
	aF = cr & 63
	aG = 0
	I = m.Env.PyUnicode_DecodeUTF8(m, aE+345216+X, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = I
	if I == aG {
		J = I
		goto j
	}
	if uint32(Y) < 3 {
		J = I
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	J = cs
j:
	if J != 0 {
		goto K
	}
	c = 0
	d = 1
	goto a
L:
	aJ = m.G1
	Z = aJ + 345216 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, Z, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106]))) = aK
	K = 1
	y = 0
	if aK == y {
		c = y
		d = K
		goto a
	}
	cu = m.G1
	aL = 13
	aM = m.Env.PyBytes_FromStringAndSize(m, Z+aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[107]))) = aM
	if aM == 0 {
		c = y
		d = K
		goto a
	}
	cv = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, Z+26, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[108]))) = aN
	if aN == 0 {
		c = y
		d = K
		goto a
	}
	aa = 96
M:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw+939972+aa)))
	cy = m.Env.PyObject_Hash(m, cx)
	a = m.M
	if cy == -1 {
		c = y
		d = K
		goto a
	}
	aO = aa + 4
	if aO != 280 {
		aa = aO
		goto M
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz != 0 {
		goto c
	}
	cA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	aP = 1
	z = m.Env.PyTuple_Pack(m, aP, e)
	a = m.M
	if z == 0 {
		goto N
	}
	aQ = m.G1
	aR = Fn4829(m, 0, aQ+798608, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		aU = aR
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[109])))
	aU = cC
O:
	if aU != 0 {
		goto k
	}
N:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto k
	}
	c = aP
	d = 1
	goto a
K:
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(ct+939972+H+96))) = J
	aH = X + aF
	aI = Y + 1
	if aI != 43 {
		H = H + 4
		X = aH
		Y = aI
		goto J
	}
	goto L
c:
	b9 = 1
	c = b9
	d = b9
	goto a
k:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE != 0 {
		goto c
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[110])))
	if cG == 0 {
		goto Q
	}
	ab = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[111])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	cK = m.Env.PyObject_SetAttr(m, cH, cI, cJ)
	a = m.M
	if cK < 0 {
		goto c
	}
Q:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto c
	}
	cL = m.G1
	cM = m.Env.PyDict_GetItemString(m, ac, cL+57196)
	a = m.M
	if cM != 0 {
		goto R
	}
	aV = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[99])))
	cO = m.Env.PyDict_SetItemString(m, ac, aV+57196, cN)
	a = m.M
	if cO < 0 {
		goto c
	}
R:
	cP = Fn4830(m)
	a = m.M
	if cP < 0 {
		goto c
	}
	cQ = Fn4831(m)
	a = m.M
	if cQ < 0 {
		goto c
	}
	cR = Fn4832(m)
	a = m.M
	if cR < 0 {
		goto c
	}
	aW = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cS
	r = 1
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	s = Fn4833(m, cT, e+48)
	a = m.M
	if s == 0 {
		c = r
		d = 3
		goto a
	}
	aX = 3
	cU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113])))
	u = Fn4834(m, s, aY)
	a = m.M
	if u == 0 {
		ah = s
		ai = aX
		goto f
	}
	aZ = 0
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[100])))
	cX = m.Env.PyDict_SetItem(m, cW, aY, u)
	a = m.M
	if cX < aZ {
		i = s
		f = aX
		g = u
		h = aZ
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[116])))
	t = Fn4833(m, cZ, e+48)
	a = m.M
	if t != 0 {
		goto S
	}
	c = r
	d = 4
	goto a
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		c = r
		d = f
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		c = r
		d = f
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		c = r
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = r
	d = f
	goto a
e:
	i = L
	f = N
	g = O
	h = 0
	goto b
f:
	L = ah
	N = ai
	O = 0
	goto e
S:
	a5 = 4
	c0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[115])))
	v = Fn4834(m, t, a6)
	a = m.M
	if v == 0 {
		ah = t
		ai = a5
		goto f
	}
	a7 = 0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[100])))
	c3 = m.Env.PyDict_SetItem(m, c2, a6, v)
	a = m.M
	if c3 < a7 {
		i = t
		f = a5
		g = v
		h = a7
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bc = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[117])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[118])))
	b = Fn4835(m, c4, c5)
	a = m.M
	if b == 0 {
		c = r
		d = 8
		goto a
	}
	A = 8
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		ah = b
		ai = A
		goto f
	}
	bd = 0
	be = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[119])))
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	c8 = m.Env.PyDict_SetItem(m, j, c6, c7)
	a = m.M
	if c8 < bd {
		i = b
		f = A
		g = j
		h = bd
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = m.G9
	db = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[121])))
	if c9 != da {
		goto T
	}
	dc = m.Env.PyDict_SetItem(m, b, bf, j)
	a = m.M
	bg = dc
U:
	bh = 0
	if bg < bh {
		i = b
		f = A
		g = j
		h = bh
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = m.G9
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	if de != df {
		goto V
	}
	dg = m.Env.PyDict_SetItem(m, b, bm, bl)
	a = m.M
	bn = dg
W:
	ad = 0
	if ad <= bn {
		goto X
	}
	L = b
	N = 11
	O = ad
	goto e
T:
	dd = m.Env.PyObject_SetItem(m, b, bf, j)
	a = m.M
	bg = dd
	goto U
V:
	dh = m.Env.PyObject_SetItem(m, b, bm, bl)
	a = m.M
	bn = dh
	goto W
X:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[122])))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	di = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto Y
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, ae, bp)
	a = m.M
	o = dj
Z:
	if o != 0 {
		goto aa
	}
	i = b
	f = 12
	g = ad
	h = 0
	goto b
Y:
	dk = m.Env.PyObject_GetAttr(m, ae, bp)
	a = m.M
	o = dk
	goto Z
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = m.G9
	dn = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[122])))
	if dl != dm {
		goto ab
	}
	do = m.Env.PyDict_SetItem(m, b, br, o)
	a = m.M
	bs = do
ac:
	bt = 0
	if bt <= bs {
		goto ad
	}
	i = b
	f = 12
	g = o
	h = bt
	goto b
ab:
	dp = m.Env.PyObject_SetItem(m, b, br, o)
	a = m.M
	bs = dp
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bw = 0
		i = b
		f = 14
		g = bw
		h = bw
		goto b
	}
	af = 0
	bx = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	ds = m.Env.PyDict_SetItem(m, k, dq, dr)
	a = m.M
	if !(af <= ds) {
		i = b
		f = 14
		g = k
		h = af
		goto b
	}
	B = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[118])))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	l = Fn4836(m, B+798560, dt, du, dv, dw)
	a = m.M
	if l == 0 {
		i = b
		f = 14
		g = k
		h = af
		goto b
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = k
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	if C == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = m.G9
	dA = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[128])))
	if dy != dz {
		goto ae
	}
	dB = m.Env.PyDict_SetItem(m, b, by, l)
	a = m.M
	bz = dB
af:
	bA = 0
	if bA <= bz {
		goto ag
	}
	i = b
	f = 14
	g = bA
	h = l
	goto b
ae:
	dC = m.Env.PyObject_SetItem(m, b, by, l)
	a = m.M
	bz = dC
	goto af
ag:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	D = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[100])))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	p = Fn4836(m, D+798576, dD, dE, dF, dG)
	a = m.M
	if p == 0 {
		bD = 0
		i = b
		f = 19
		g = bD
		h = bD
		goto b
	}
	dH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = m.G9
	dK = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[131])))
	if dI != dJ {
		goto ah
	}
	dL = m.Env.PyDict_SetItem(m, b, bE, p)
	a = m.M
	bF = dL
ai:
	bG = 0
	if bG <= bF {
		goto aj
	}
	i = b
	f = 19
	g = bG
	h = p
	goto b
ah:
	dM = m.Env.PyObject_SetItem(m, b, bE, p)
	a = m.M
	bF = dM
	goto ai
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	E = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[132])))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	dP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	q = Fn4836(m, E+798592, dN, dO, dP, dQ)
	a = m.M
	if q == 0 {
		bJ = 0
		i = b
		f = 22
		g = bJ
		h = bJ
		goto b
	}
	dR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = m.G9
	dU = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[134])))
	if dS != dT {
		goto ak
	}
	dV = m.Env.PyDict_SetItem(m, b, bK, q)
	a = m.M
	bL = dV
al:
	bM = 0
	if bM <= bL {
		goto am
	}
	i = b
	f = 22
	g = bM
	h = q
	goto b
ak:
	dW = m.Env.PyObject_SetItem(m, b, bK, q)
	a = m.M
	bL = dW
	goto al
am:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ag = 0
	bP = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[117])))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	n = Fn4837(m, dX, dY, b)
	a = m.M
	if n == ag {
		L = b
		N = A
		O = ag
		goto e
	}
	dZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[113])))
	F = Fn4838(m, d1)
	a = m.M
	if F == 0 {
		i = b
		f = 7
		g = ag
		h = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	w = Fn4839(m, F, e+52, -2147483647)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if w == 0 {
		i = b
		f = 7
		g = 0
		h = n
		goto b
	}
	bS = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[100])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[117])))
	d4 = m.Env.PyDict_SetItem(m, d2, d3, w)
	a = m.M
	if d4 < 0 {
		i = b
		f = A
		g = w
		h = n
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		goto c
	}
	bZ = 0
	b0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[135])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, x)
	a = m.M
	if !(bZ <= d7) {
		L = x
		N = 1
		O = bZ
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
D:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto d
	}
	ed = m.G1
	ee = m.G3
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+57191)
	a = m.M
	goto d
F:
	ce = 0
	goto G
}
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, cl, b, cm, Z, aa, aq, cn, co, t, Q, cp, cq, cr, R, ar int32
	var d, c, S, cs, ct, cu, as, at, cv, au, cw, av, cx, cy, u, B int32
	var aw, cz, cA, cB, ax, ay, cC, az, cD, aA, cE, cF, v, aB, cG, cH int32
	var cI, aC, aD, cJ, aE, cK, aF, cL, cM, i, aG, cN, cO, cP, cQ, aH int32
	var aI, ab, aJ, aK, cR, cS, ac, ad, aL, s, cT, aM, cU, cV, aN, cW int32
	var aO, cX, cY, h, cZ, C, c0, c1, c2, c3, aP, aQ, c4, ae, c5, c6 int32
	var c7, c8, c9, da, db, dc, aR, aS, e, aT, aU, dd, de, df, dg, aV int32
	var aW, aX, w, aY, aZ, a0, a1, af, g, a2, dh, di, dj, a3, a4, a5 int32
	var dk, ag, dl, D, a6, a7, dm, dn, do, a8, p, dp, a9, dq, ba, dr int32
	var ds, x, dt, du, ah, ai, bb, bc, bd, be, y, E, bf, bg, z, bh int32
	var bi, bj, bk, bl, bm, bn, dv, dw, dx, bo, bp, f, bq, br, bs, dy int32
	var bt, q, r, dz, aj, bu, dA, F, ak, bv, dB, A, bw, bx, by, bz int32
	var dC, dD, dE, bA, bB, dF, dG, dH, G, H, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, dI, dJ, dK, dL, bO, bP, bQ, bR, bS, al int32
	var bT, bU, am, I, dM, bV, dN, bW, dO, dP, T, bX, bY, U, bZ, b0 int32
	var b1, b2, b3, b4, an, ao, j, k, l, n, o, b5, J, K, b6, L int32
	var V, b7, b8, b9, ca, cb, cc, cd, ce, W, X, cf, N, O, cg, ch int32
	var Y, ci, cj, ck, P int32
	var dQ int64
	_, _ = cr, cu
	ap = 0
	cl = m.G0
	b = cl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	cm = m.G1
	dQ = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == ap {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 46170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 122704
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, S+122245, b)
	a = m.M
c:
	ck = m.G1
	Fn4944(m, ck+46134, 302, ck+3579)
	a = m.M
	P = 0
d:
	m.G0 = b + 80
	return P
v:
	if N == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = O
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		P = O
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = O
	goto d
e:
	cf = m.G1
	Fn4944(m, cf+46134, W, cf+3579)
	a = m.M
	N = X
	O = 0
	goto v
Z:
	cv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[137])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if av == 0 {
		goto aa
	}
	cx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	u = cx
ab:
	B = 306
	if u == 0 {
		an = B
		goto i
	}
	aw = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[137])))
	cB = m.Env.PyDict_SetItem(m, c, cA, u)
	a = m.M
	if aw <= cB {
		goto ac
	}
	j = 0
	k = aw
	l = B
	n = u
	o = c
a:
	b5 = j
	J = k
	K = 0
	b6 = l
	L = n
	V = o
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if L == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	W = b6
	X = b5
	goto e
ae:
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto Z
	}
	W = 306
	X = 0
	goto e
t:
	if l2 != 1 {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto m
u:
	cn = m.G1
	co = Fn5146(m, l3, l1+l2<<2, b+64, b+60, l2, Z, cn+46170)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co < 0 {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto m
	}
	if t != 0 {
		d = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 46170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 122704
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, Q+122245, b+32)
	a = m.M
	goto c
X:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto u
aa:
	cy = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	u = cy
	goto ab
i:
	ao = 0
	j = ao
	k = ao
	l = an
	n = ao
	o = c
	goto a
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	cC = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[138])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aA == 0 {
		goto ah
	}
	cE = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	v = cE
ai:
	if v != 0 {
		goto aj
	}
	an = 307
	goto i
ah:
	cF = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	v = cF
	goto ai
aj:
	aB = 0
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[138])))
	cI = m.Env.PyDict_SetItem(m, c, cH, v)
	a = m.M
	if !(aB <= cI) {
		j = 0
		k = aB
		l = B
		n = v
		o = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	cJ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[139])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aF == 0 {
		goto ak
	}
	cL = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	i = cL
al:
	aG = 0
	if i == aG {
		goto z
	}
	cN = m.G22
	if i == cN {
		goto A
	}
	cO = m.G21
	if i == cO {
		goto A
	}
	cP = m.G5
	if i != cP {
		goto am
	}
A:
	cQ = m.G22
	ab = base.B2i32(i == cQ)
an:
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
	cR = m.G21
	cS = m.G22
	if ab != 0 {
		goto ao
	}
	ac = cR
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		s = ad
		goto aq
	}
	aL = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	s = aL
aq:
	if ab != 0 {
		goto ar
	}
	if 1073741823 < s {
		goto C
	}
	cT = m.G21
	aM = s + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = aM
	if aM != 0 {
		goto C
	}
	cU = m.G21
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
C:
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[139])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto as
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	h = cX
at:
	if h == 0 {
		goto z
	}
	cZ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[140])))
	c0 = m.G5
	if C != c0 {
		goto au
	}
	c1 = m.G5
	c2 = m.G22
	if h != c1 {
		goto f
	}
	e = c2
g:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dd = m.G22
	if e == dd {
		goto E
	}
	de = m.G21
	if e == de {
		goto E
	}
	df = m.G5
	if e != df {
		goto av
	}
E:
	dg = m.G22
	aX = base.B2i32(e == dg)
aw:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX != 0 {
		goto ax
	}
	if 1073741823 < w {
		goto F
	}
	aY = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		g = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	g = a1
b:
	a2 = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[139])))
	dj = m.Env.PyDict_SetItem(m, c, di, g)
	a = m.M
	if a2 <= dj {
		goto ay
	}
	j = 0
	k = a2
	l = B
	n = g
	o = c
	goto a
ak:
	cM = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	i = cM
	goto al
G:
	j = aG
	k = b4
	l = 308
	n = 0
	o = c
	goto a
z:
	b4 = 0
	goto G
H:
	b3 = 0
	b5 = b3
	J = b1
	K = b2
	b6 = 308
	L = b3
	V = c
	goto ad
am:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aI < aH {
		b1 = i
		b2 = aH
		goto H
	}
	ab = aI
	goto an
ao:
	ac = cS
	goto ap
I:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = af
	goto b
f:
	aS = m.Env.PyObject_RichCompare(m, h, C, int32(2))
	a = m.M
	if aS == 0 {
		b4 = h
		goto G
	}
	e = aS
	goto g
au:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c5 = m.G25
	if ae == c5 {
		goto f
	}
	c6 = m.G24
	if ae != c6 {
		goto az
	}
	c7 = m.G22
	if h == C {
		e = c7
		goto g
	}
	goto f
ar:
	c3 = m.G22
	if 1073741823 < s {
		g = c3
		goto b
	}
	aP = m.G22
	*(*int32)(unsafe.Add(a, uint32(aP))) = s + 1
	if s == 1073741823 {
		g = aP
		goto b
	}
	aQ = m.G22
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	if s != 0 {
		g = aQ
		goto b
	}
	c4 = m.G22
	af = c4
	goto I
as:
	cY = m.Env.PyObject_GetAttr(m, d, aN)
	a = m.M
	h = cY
	goto at
az:
	c8 = m.G26
	if ae != c8 {
		goto f
	}
	c9 = m.G22
	if h == C {
		e = c9
		goto g
	}
	da = m.G21
	db = m.G22
	dc = m.Env.PyUnicode_Equal(m, h, C)
	a = m.M
	if dc != 0 {
		goto aA
	}
	aR = da
aB:
	e = aR
	goto g
aA:
	aR = db
	goto aB
av:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW < aV {
		b1 = aV
		b2 = e
		goto H
	}
	aX = aW
	goto aw
ax:
	if 1073741823 < w {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = e
		goto b
	}
	af = e
	goto I
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a5 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[141])))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[142])))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ag, dl)
	a = m.M
	if D == 0 {
		goto aC
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		p = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	p = D
K:
	dp = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[143])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if ba == 0 {
		goto aD
	}
	dr = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	x = dr
aE:
	if x == 0 {
		bZ = p
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	du = m.G27
	if dt == du {
		goto aG
	}
	y = 0
	E = p
	bf = b + 68
	bg = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = Fn4931(m, E, bf, bg)
	a = m.M
	if y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if z != 0 {
		goto aI
	}
	bZ = 0
aF:
	b0 = 0
	j = b0
	k = bZ
	l = 309
	n = b0
	o = c
	goto a
N:
	an = 309
	goto i
aC:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aJ
	}
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, a7, dn)
	a = m.M
	if do == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	a8 = Fn4947(m, ag)
	a = m.M
	if a8 == 0 {
		goto N
	}
	p = a8
	goto K
aD:
	ds = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	x = ds
	goto aE
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	y = ai
	E = ah
	bf = b + 64
	bg = 2
	goto aH
aI:
	bn = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[143])))
	dx = m.Env.PyDict_SetItem(m, c, dw, z)
	a = m.M
	if !(bn <= dx) {
		j = 0
		k = bn
		l = B
		n = z
		o = c
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		W = 311
		X = c
		goto e
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = m.Env.PyDict_Size(m, c)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aM:
	dy = m.Env.PyDict_Size(m, c)
	a = m.M
	if br != dy {
		bA = 0
		bB = bq
		goto aN
	}
	bt = 0
	q = bt
	r = bt
aO:
	dz = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if dz == 0 {
		goto aP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		F = aj
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = dA
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		A = ak
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = dB
aR:
	if q == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	dC = m.G5
	if A == dC {
		goto aS
	}
	dD = m.Env.PyDict_SetItem(m, f, F, A)
	a = m.M
	if dD != 0 {
		G = F
		H = A
		goto aT
	}
aS:
	dE = m.Env.PyDict_Size(m, c)
	a = m.M
	if br == dE {
		q = F
		r = A
		goto aO
	}
	bA = F
	bB = A
aN:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+48271)
	a = m.M
	G = bA
	H = bB
aT:
	if G == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bE = 311
	bF = 0
	if H != 0 {
		goto aU
	}
Q:
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
R:
	if bR == 0 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS < 1073741824 {
		bU = bS
		am = f
		goto S
	}
	I = f
T:
	dM = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[144])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bW == 0 {
		goto aW
	}
	dO = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, bV)
	a = m.M
	T = dO
aX:
	bX = 312
	bY = 0
	if T != 0 {
		goto aY
	}
	j = f
	k = bY
	l = bX
	n = 0
	o = I
	goto a
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto U
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if q == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	dI = m.G22
	if f == dI {
		goto W
	}
	dJ = m.G21
	if f == dJ {
		goto W
	}
	dK = m.G5
	if f != dK {
		goto aZ
	}
W:
	dL = m.G22
	bR = base.B2i32(f == dL)
	goto R
aZ:
	bO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bO {
		bR = bO
		goto R
	}
	W = 312
	X = f
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(am))) = bU + 1
	I = am
	goto T
aV:
	al = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		I = al
		goto T
	}
	bU = bT
	am = al
	goto S
aW:
	dP = m.Env.PyObject_GetAttr(m, d, bV)
	a = m.M
	T = dP
	goto aX
aY:
	U = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if U == 0 {
		j = f
		k = bY
		l = bX
		n = T
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = I
	N = f
	O = U
	goto v
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aO, cP, k, aP, K, aQ, aB, cQ, cR, cS, cT, aC, cU, aR int32
	var aS, cV, af, cW, cX, cY, aT, aD, cZ, aE, ag, aU, ah, c0, e, aV int32
	var aW, c1, aX, c2, aY, c3, c4, g, ai, aj, c5, aZ, c6, c7, c8, a0 int32
	var c9, da, a1, db, a2, a3, a4, a5, x, a6, a7, dc, dd, aF, aG, a8 int32
	var a9, de, ak, al, aH, aI, L, ba, bb, t, bc, bd, n, h, i, c int32
	var df, B, be, bf, bg, d, bh, bi, dg, bj, dh, bk, di, dj, o, bl int32
	var dk, dl, dm, dn, bm, bn, bo, bp, bq, br, do, dp, u, dq, dr, N int32
	var O, bs, bt, aJ, aK, bu, bv, y, P, am, an, ds, dt, bw, ao, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, du, bG, dv, bH, dw, dx, j, Q int32
	var dy, dz, dA, dB, dC, dD, dE, dF, ap, bI, bJ, aL, dG, aq, bK, bL int32
	var bM, l, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, R, dS, z int32
	var bN, dT, dU, dV, bO, bP, bQ, bR, bS, bT, S, bU, bV, bW, bX, dW int32
	var dX, A, bY, dY, dZ, C, bZ, b0, b1, b2, b3, b4, b5, b6, f, b7 int32
	var d0, aM, d1, T, b8, b9, ca, d2, d3, d4, cb, ar, d5, aN, U, cc int32
	var cd, d6, ce, cf, V, W, X, Y, cg, ch, ci, cj, p, q, r, s int32
	var as, at, au, av, aw, ax, ck, cl, D, E, F, cm, cn, co, cp, cq int32
	var cr, cs, Z, aa, ab, v, ac, ad, w, ay, ct, cu, az, cv, cw, cx int32
	var cy, cz, cA, cB, G, H, I, ae, J, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, aA int32
	_, _, _ = cY, c8, dQ
	cO = m.G0
	b = cO - 96
	m.G0 = b
	if l3 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto y
	}
	if aO == 0 {
		goto x
	}
	cP = m.G1
	Fn5922(m, cP+23474, l3)
	a = m.M
y:
	aT = m.G1
	Fn5788(m, aT+23435, 361, aT+2753)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	if H == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if I == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if J == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		aA = ae
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		aA = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aA = ae
	goto i
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	cB = m.G1
	Fn5788(m, cB+23435, ac, cB+2753)
	a = m.M
	G = Z
	H = aa
	I = ab
	ae = 0
	J = ad
	goto j
A:
	cs = 0
	Z = cn
	aa = co
	ab = cp
	v = cs
	ac = cq
	ad = cr
	w = cs
	goto d
c:
	cm = 0
	cn = D
	co = E
	cp = cm
	cq = F
	cr = cm
	goto A
B:
	if 1073741823 < aE {
		goto C
	}
	aU = aE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	ah = 0
	c0 = m.G5
	if ag != c0 {
		V = ah
		W = ah
		X = ah
		Y = ah
		goto f
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto X
	}
	aV = 0
	D = aV
	E = aV
	F = 371
	goto c
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD != 0 {
		goto Z
	}
	D = 0
	E = aB
	F = 370
	goto c
x:
	if l2 != 2 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ab:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
ac:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[145])))
	cS = m.Env.PyObject_GetOptionalAttr(m, k, cR, b+64)
	a = m.M
	if cS != 0 {
		goto Y
	}
	cT = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aC {
		aS = aC
		goto ad
	}
	cU = m.G5
	aR = aC + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	aS = aR
ad:
	cV = m.G5
	aE = aS
	ag = cV
	goto B
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 23474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27185
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, af+122245, b+32)
	a = m.M
	goto y
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cZ
	ag = aD
	goto B
D:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		Z = as
		aa = e
		ab = at
		v = au
		ac = av
		ad = aw
		w = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = as
	aa = e
	ab = at
	v = au
	ac = av
	ad = aw
	w = ax
	goto d
a:
	as = B
	at = d
	au = p
	av = q
	aw = r
	ax = s
	goto D
E:
	p = 0
	q = cj
	r = c
	s = n
	goto a
F:
	p = 0
	q = Q
	r = c
	s = j
	goto a
f:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		G = V
		H = W
		I = X
		ae = cg
		J = Y
		goto j
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	G = V
	H = W
	I = X
	ae = ci
	J = Y
	goto j
X:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	c1 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[146])))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aY == aW {
		goto ae
	}
	c3 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = c3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	ai = 372
	aj = 0
	if g == aj {
		D = aj
		E = e
		F = ai
		goto c
	}
	c5 = m.G5
	if g != c5 {
		goto ag
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 19817
	c6 = m.G4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aZ+122409, b)
	a = m.M
	D = aj
	E = e
	F = ai
	goto c
ae:
	c4 = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = c4
	goto af
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G9
	da = m.G1
	if a0 == c9 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[147])))
	db = m.G33
	if a0 != db {
		goto ai
	}
ah:
	a2 = m.Env.PyDict_Size(m, g)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 <= 1073741823 {
		goto aj
	}
	aH = a2
	aI = 1
	L = g
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	if L == 0 {
		D = aj
		E = e
		F = ai
		goto c
	}
	ba = aH
	bb = aI
	t = L
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	h = n
	i = n
	c = n
g:
	df = Fn5906(m, t, ba, b+92, b+84, b+88, bb)
	a = m.M
	switch df + 1 {
	case 0:
		as = h
		at = i
		au = 0
		av = 372
		aw = c
		ax = n
		goto D
	case 1:
		goto al
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[148])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bk == 0 {
		goto am
	}
	di = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = di
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 374
	if o == 0 {
		cj = bl
		goto E
	}
	dk = m.G22
	if o == dk {
		goto I
	}
	dl = m.G21
	if o == dl {
		goto I
	}
	dm = m.G5
	if o != dm {
		goto ao
	}
I:
	dn = m.G22
	bB = base.B2i32(o == dn)
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	if bB == bE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
ar:
	du = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[149])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bH == 0 {
		goto as
	}
	dw = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	j = dw
at:
	Q = 376
	if j == 0 {
		cj = Q
		goto E
	}
	dy = m.G5
	if j != dy {
		goto au
	}
	dz = m.G1
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+61584)
	a = m.M
	dC = m.G5
	p = 0
	q = Q
	r = c
	s = dC
	goto a
K:
	ba = 0
	bb = a5
	t = x
	goto ak
ai:
	if a1 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a5 = 0
	x = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), a5)
	a = m.M
	if x != 0 {
		goto aw
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	D = a6
	E = e
	F = ai
	goto c
aj:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + a4
	aH = a2
	aI = a4
	L = g
	goto G
h:
	aH = ak
	aI = 0
	L = al
	goto G
av:
	de = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ak = 0
	al = de
	goto h
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = m.G29
	if a7 == dc {
		goto K
	}
	dd = m.G28
	if a7 == dd {
		goto K
	}
	aF = m.Env.PyObject_GetIter(m, x)
	a = m.M
	aG = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		ak = aG
		al = aF
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		ak = aG
		al = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ak = aG
	al = aF
	goto h
L:
	p = ce
	q = cf
	r = f
	s = 0
	goto a
ax:
	ce = cd
	cf = 381
	goto L
al:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = 382
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[150])))
	u = Fn5778(m, dp)
	a = m.M
	if u != 0 {
		goto ay
	}
	Z = h
	aa = e
	ab = i
	v = 0
	ac = br
	ad = c
	w = bq
	goto d
am:
	dj = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = dj
	goto an
ao:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bm <= bn {
		bB = bn
		goto ap
	}
	p = bm
	q = bl
	r = c
	s = 0
	goto a
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dr = m.G27
	if dq == dr {
		goto az
	}
	y = u
	P = 0
	am = b + 64 | 4
	an = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	bw = 0
	ao = Fn5779(m, y, am, an, bw)
	a = m.M
	Fn5764(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ao == 0 {
		cn = h
		co = e
		cp = i
		cq = br
		cr = c
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA
	if bA != 0 {
		V = h
		W = e
		X = i
		Y = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = h
	W = e
	X = i
	Y = c
	goto f
az:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bt + 1
aB:
	aJ = 4
	aK = b + 64
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		y = N
		P = O
		am = aK
		an = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = N
	P = O
	am = aK
	an = aJ
	goto u
b:
	b7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[151])))
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[152])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if T == 0 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b8 < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == T {
		h = B
		i = d
		c = f
		goto g
	}
v:
	cd = 0
	d6 = m.Env.PyDict_SetItem(m, e, B, f)
	a = m.M
	if cd <= d6 {
		h = B
		i = d
		c = f
		goto g
	}
	goto ax
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = b6
	goto b
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
aE:
	dW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[153])))
	if A != 0 {
		goto aF
	}
	b3 = d
aG:
	p = 0
	q = 379
	r = c
	s = b3
	goto a
as:
	dx = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	j = dx
	goto at
au:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dE = m.G9
	if dD != dE {
		goto aH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if dF != 1 {
		goto aI
	}
	l = j
e:
	dH = m.Env.PyDict_Update(m, l, e)
	a = m.M
	if -1 < dH {
		goto aJ
	}
	dI = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_ExceptionMatches(m, dJ)
	a = m.M
	if dK == 0 {
		p = l
		q = Q
		r = c
		s = n
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = m.G1
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+54983, b+16)
	a = m.M
	p = l
	q = Q
	r = c
	s = n
	goto a
P:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = bM
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dG = m.G9
	aq = Fn5779(m, dG, b+68, -2147483647, aL)
	a = m.M
	if aq == aL {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		l = aq
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		l = aq
		goto e
	}
	bM = aq
	goto P
aI:
	ap = m.Env.PyDict_Copy(m, j)
	a = m.M
	if ap == 0 {
		goto F
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		l = ap
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ == 0 {
		bM = ap
		goto P
	}
	l = ap
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	dR = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[154])))
	if z == 0 {
		bU = l
		goto aK
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aL:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[155])))
	dV = m.Env.PyObject_VectorcallMethod(m, dU, b+64, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if R == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		goto aM
	}
	bU = 0
aK:
	p = bU
	q = 375
	r = c
	s = n
	goto a
aM:
	if c == 0 {
		f = S
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		f = S
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW == 0 {
		b6 = S
		goto O
	}
	f = S
	goto b
aN:
	if c == 0 {
		f = C
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		f = C
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		f = C
		goto b
	}
	b6 = C
	goto O
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bY + 1
aO:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[155])))
	C = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if C != 0 {
		goto aN
	}
	b3 = 0
	goto aG
U:
	if 1073741823 < aN {
		goto V
	}
	cc = aN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
aC:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto W
	}
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ca, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	ce = cb
	cf = 380
	goto L
aD:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	aN = b9
	U = T
	goto U
W:
	ar = Fn5791(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ar != 0 {
		goto aQ
	}
	p = 0
	q = 380
	r = f
	s = n
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	aN = d5
	U = ar
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if f == U {
		h = B
		i = d
		c = f
		goto g
	}
	goto v
	goto v
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cN, b, cO, aq, ar, aQ, as, cP, cQ, r, T, cR, cS, cT, U int32
	var aR, l, at, V, au, A, cU, av, s, cV, aS, aw, W, cW, cX, cY int32
	var aT, aU, aV, ax, aW, cZ, X, c, d, Y, aX, c0, c1, c2, aY, c3 int32
	var g, c4, aZ, c5, a0, c6, c7, t, c8, c9, B, F, a1, a2, ay, az int32
	var a3, a4, n, u, Z, aa, a5, C, a6, a7, a8, a9, aA, ba, bb, bc int32
	var bd, be, bf, G, bg, ab, bh, bi, bj, bk, bl, bm, v, ac, bn, bo int32
	var bp, bq, br, H, ad, bs, bt, bu, bv, da, ae, w, o, db, bw, dc int32
	var dd, de, df, dg, aB, bx, by, aC, dh, bz, aD, bA, di, dj, aE, bB int32
	var af, bC, dk, dl, dm, bD, dn, e, bE, do, aF, dp, I, bF, bG, dq int32
	var dr, ds, bH, h, dt, bI, du, bJ, dv, dw, D, J, dx, dy, K, L int32
	var bK, bL, aG, aH, bM, bN, p, x, ag, ah, bO, N, bP, bQ, bR, bS int32
	var bT, bU, bV, dz, dA, O, P, bW, bX, aI, aJ, bY, bZ, q, y, ai int32
	var aj, b0, E, b1, b2, b3, b4, b5, b6, aK, b7, b8, b9, ca, aL, Q int32
	var aM, cb, cc, aN, cd, ce, aO, cf, cg, ch, ak, ci, cj, ck, cl, cm int32
	var cn, co, R, cp, i, j, k, z, cq, al, cr, cs, ct, cu, cv, cw int32
	var am, cx, cy, cz, cA, an, cB, cC, ao, cD, cE, cF, cG, cH, cI, cJ int32
	var f, ap, cK, cL, cM, S int32
	var dB int64
	_, _, _, _ = cT, cY, c2, dm
	aP = 0
	cN = m.G0
	b = cN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	cO = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aP {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 72058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 122704
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, W+122245, b+32)
	a = m.M
b:
	cM = m.G1
	Fn5788(m, cM+72004, 515, cM+2753)
	a = m.M
	S = 0
d:
	m.G0 = b + 112
	return S
H:
	Y = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if Y != 0 {
		goto Z
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 39328
	c0 = m.G11
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, aX+61685, b+16)
	a = m.M
	v = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if v == bp {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == H {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(A)+88))
	da = m.G39
	ae = 517
	if bv == bu {
		R = ae
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	o = *(*int32)(unsafe.Add(a, uint32(da)))
	if w == o {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if bw&67108864 == 0 {
		goto aa
	}
	dc = Fn5955(m, w, o)
	a = m.M
	aE = dc
I:
	if aE == 0 {
		R = ae
		goto f
	}
k:
	bB = m.G1
	Fn5788(m, bB+72004, 517, bB+2753)
	a = m.M
	Fn5920(m, A, b+108, b+104, b+100)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if af != 0 {
		goto ab
	}
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 39328
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bC+61685, b)
	a = m.M
	R = 523
f:
	cp = 0
	i = cp
	j = cp
	k = H
	z = R
c:
	cq = *(*int32)(unsafe.Add(a, uint32(A)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = X
	if al == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cJ = m.G1
	Fn5788(m, cJ+72004, z, cJ+2753)
	a = m.M
	f = 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		S = f
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		S = f
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		S = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = f
	goto d
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
ae:
	cZ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	X = s
	c = ax
	d = cZ
	goto H
af:
	if r == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = b + 92
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(A)+92))
	av = cU
ag:
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if s == 0 {
		goto ah
	}
	cV = m.G5
	if s != cV {
		goto ac
	}
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aS != 0 {
		av = aS
		goto ag
	}
	aw = 0
	X = aw
	c = aw
	d = aw
	goto H
F:
	if l2 != 1 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	l = U
	goto u
G:
	as = 0
	cP = m.G1
	cQ = Fn5889(m, l3, l1+l2<<2, b+88, as, b+84, l2, aq, cP+72058, as)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cQ < as {
		goto af
	}
	if l2 != 0 {
		l = r
		goto u
	}
	if r != 0 {
		l = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T + 72058
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T + 122704
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, T+122245, b+64)
	a = m.M
	goto b
X:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto G
J:
	i = e
	j = 0
	k = H
	z = 523
	goto c
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = co
	goto a
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		g = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	g = c3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[149])))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a0 == 0 {
		goto al
	}
	c6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	t = c6
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if t == 0 {
		v = g
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = m.G27
	if c8 == c9 {
		goto an
	}
	n = 0
	u = g
	Z = au
	aa = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	a5 = 0
	C = Fn5779(m, u, Z, aa, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if n == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	if C == bc {
		v = aA
		goto h
	}
	bd = m.Env.PyObject_Hash(m, C)
	a = m.M
	if bd == -1 {
		v = aA
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto N
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	G = m.Env.PyLong_FromSsize_t(m, bd)
	a = m.M
	if G != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto e
al:
	c7 = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	t = c7
	goto am
an:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ay = 2
	az = b + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		n = F
		u = B
		Z = az
		aa = ay
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = F
	u = B
	Z = az
	aa = ay
	goto v
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	if ab == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = G
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		f = G
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		co = G
		goto K
	}
	f = G
	goto a
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto g
	}
	if -1 < bw {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if df&1073741824 == 0 {
		goto g
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dg&64 == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aB == 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bx < 1 {
		R = ae
		goto f
	}
	by = bx
	aC = aB + 16
as:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dh == o {
		goto k
	}
	bz = by + -1
	if bz == 0 {
		R = ae
		goto f
	}
	by = bz
	aC = aC + 4
	goto as
g:
	dj = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	aE = dj
	goto I
ar:
	aD = w
at:
	if aD == 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bA != o {
		aD = bA
		goto at
	}
	goto k
au:
	di = m.G15
	aE = base.B2i32(o == di)
	goto I
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		e = af
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e = dn
av:
	bE = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[151])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[157])))
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, do, aF, dp)
	a = m.M
	if I == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		h = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	h = I
O:
	dt = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[149])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bJ == 0 {
		goto ax
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	D = dv
ay:
	J = 523
	if D == 0 {
		i = e
		j = h
		k = H
		z = J
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G27
	if dx == dy {
		goto az
	}
	p = 0
	x = h
	ag = -2147483647
	ah = au
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	bO = 0
	N = Fn5779(m, x, ah, ag, bO)
	a = m.M
	if p == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if N != 0 {
		goto aA
	}
	bV = 0
	i = e
	j = bV
	k = bV
	z = J
	goto c
aw:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aB
	}
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bG, dr)
	a = m.M
	if ds == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bH = Fn5791(m, aF)
	a = m.M
	if bH == 0 {
		goto J
	}
	h = bH
	goto O
ax:
	dw = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	D = dw
	goto ay
az:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
aD:
	aG = 2
	aH = b + 88
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		p = L
		x = K
		ag = aG
		ah = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = L
	x = K
	ag = aG
	ah = aH
	goto z
aA:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G27
	if dz == dA {
		goto aE
	}
	q = 0
	y = e
	ai = -2147483647
	aj = au
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	b0 = 0
	E = Fn5779(m, y, aj, ai, b0)
	a = m.M
	if q == b0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	aK = 0
	if E != 0 {
		goto aF
	}
	b7 = 0
	i = b7
	j = aK
	k = b7
	z = J
	goto c
aE:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bW + 1
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
aH:
	aI = 2
	aJ = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		q = P
		y = O
		ai = aI
		aj = aJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = P
	y = O
	ai = aI
	aj = aJ
	goto B
aF:
	b8 = m.Env.PyObject_Hash(m, E)
	a = m.M
	if b8 == -1 {
		i = 0
		j = aK
		k = E
		z = J
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	aL = 0
	Q = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if Q == aL {
		i = aL
		j = aK
		k = aL
		z = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	ch = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = X
	if ak == 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = Q
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = Q
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		f = Q
		goto a
	}
	co = Q
	goto K
}
func Fn7130(m *base.Module) int32 {
	a := m.M
	var aH, b, S, c, w, aI, aJ, aK, aL, aM, T, x, aN, aO, aP, aQ int32
	var aR, U, y, aS, aT, aU, aV, aW, V, z, aX, aY, aZ, a0, a1, W int32
	var A, a2, a3, a4, a5, a6, X, B, a7, a8, a9, ba, bb, Y, C, bc int32
	var bd, be, bf, bg, Z, D, bh, bi, bj, bk, bl, aa, g, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, s, bv, bw, bx, by, bz, bA, ac, t int32
	var bB, bC, bD, bE, bF, bG, ad, k, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var ae, E, bP, bQ, bR, bS, bT, af, l, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, ag, n, b2, b3, ah, b4, N, b5, b6, b7, ai, F, b8, b9, ca int32
	var cb, cc, aj, f, cd, ce, cf, cg, ch, ak, ci, cj, ck, cl, al, h int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, am, i, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, an, G, cE, cF, cG, cH, cI, ao, p, cJ, cK, cL int32
	var cM, cN, cO, cP, ap, q, cQ, cR, cS, cT, cU, cV, cW, aq, H, cX int32
	var cY, cZ, c0, c1, ar, I, c2, c3, c4, c5, c6, as, u, c7, c8, c9 int32
	var da, db, dc, at, J, dd, de, df, dg, dh, au, j, di, dj, dk, dl int32
	var O, dm, dn, do, dp, av, e, dq, dr, ds, dt, du, dv, dw, P, dx int32
	var dy, dz, dA, aw, o, dB, dC, dD, dE, dF, dG, dH, dI, ax, r, dJ int32
	var dK, dL, dM, dN, dO, dP, ay, v, dQ, dR, dS, dT, dU, dV, az, d int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aA, K, d9 int32
	var ea, eb, ec, ed, aB, aC, aD, Q, aE, R, aF, aG, L int32
	var ee, ef int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		L = S
		goto b
	}
	w = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	T = Fn7160(m, b+140, b+144, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[163]))) = T
	if T == 0 {
		goto a
	}
	x = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[166])))
	U = Fn7160(m, b+136, b+144, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167]))) = U
	if U == 0 {
		goto a
	}
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	V = Fn7160(m, b+132, b+144, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170]))) = V
	if V == 0 {
		goto a
	}
	z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	W = Fn7160(m, b+128, b+144, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173]))) = W
	if W == 0 {
		goto a
	}
	A = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	X = Fn7160(m, b+124, b+144, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176]))) = X
	if X == 0 {
		goto a
	}
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	Y = Fn7160(m, b+120, b+144, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	Z = Fn7160(m, b+116, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181]))) = Z
	if Z == 0 {
		goto a
	}
	D = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	aa = Fn7160(m, b+112, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	ab = Fn7160(m, b+108, b+144, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	ac = Fn7160(m, b+104, b+144, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	ad = Fn7160(m, b+100, b+144, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	ae = Fn7160(m, b+96, b+144, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	af = Fn7160(m, b+92, b+144, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213]))) = af
	if af == 0 {
		goto a
	}
	l = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	ag = Fn7160(m, b+88, b+144, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220]))) = ag
	if ag == 0 {
		goto a
	}
	n = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	ai = Fn7160(m, b+84, b+144, b6, ah, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[227])))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	aj = Fn7160(m, b+80, b+144, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	al = Fn7160(m, b+76, b+144, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	am = Fn7160(m, b+72, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	an = Fn7160(m, b+68, b+144, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246]))) = an
	if an == 0 {
		goto a
	}
	G = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[249])))
	ao = Fn7160(m, b+64, b+144, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[250]))) = ao
	if ao == 0 {
		goto a
	}
	p = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	ap = Fn7160(m, b+60, b+144, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255]))) = ap
	if ap == 0 {
		goto a
	}
	q = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	aq = Fn7160(m, b+56, b+144, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	ar = Fn7160(m, b+52, b+144, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[267])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[268])))
	as = Fn7160(m, b+48, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	at = Fn7160(m, b+44, b+144, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[274]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	au = Fn7160(m, b+40, b+144, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	av = Fn7160(m, b+36, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	aw = Fn7160(m, b+32, b+144, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	ax = Fn7160(m, b+28, b+144, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[295])))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	ay = Fn7160(m, b+24, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[297]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300])))
	az = Fn7160(m, b+20, b+144, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	aA = Fn7160(m, b+16, b+144, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310]))) = aA
	if aA == 0 {
		goto a
	}
	K = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[312])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[313])))
	aB = Fn7160(m, b+12, b+144, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[314]))) = aB
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		L = 0
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	Q = 0
	if aD == Q {
		aG = Q
		goto c
	}
	L = Q
b:
	m.G0 = b + 192
	return L
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = aG
	goto b
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		L = S
		goto b
	}
	R = -1
	aF = aE + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		L = R
		goto b
	}
	aG = R
	goto c
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cT, b, an, aH, aI, cU, cV, aJ, ao, aK, cW, ap, cX, N, aL, aM int32
	var cY, cZ, c0, aN, p, aO, c1, c2, aP, c3, c4, c5, C, O, c6, c7 int32
	var aq, ar, aQ, aR, aS, aT, P, aU, D, aV, i, aW, aX, aY, aZ, a0 int32
	var a1, as, v, a2, c8, c9, da, a3, db, dc, at, e, a4, a5, a6, a7 int32
	var a8, dd, de, a9, ba, ag, bb, df, bc, au, bd, be, Q, dg, dh, di int32
	var dj, av, bf, bg, bh, dk, dl, dm, ah, bi, aw, bj, bk, ax, bl, R int32
	var S, bm, bn, g, bo, bp, dn, ay, s, T, bq, do, dp, ai, br, bs int32
	var bt, bu, d, c, bv, dq, az, dr, U, bw, bx, ds, dt, du, by, q int32
	var bz, dv, dw, bA, dx, dy, dz, E, bB, dA, dB, aA, aB, bC, bD, bE int32
	var bF, F, bG, bH, V, f, bI, bJ, bK, bL, bM, bN, dC, bO, dD, bP int32
	var dE, dF, h, dG, bQ, dH, bR, aC, dI, dJ, bS, dK, dL, dM, dN, bT int32
	var G, bU, bV, bW, bX, bY, bZ, aj, b0, dO, dP, dQ, dR, b1, dS, b2 int32
	var dT, dU, w, b3, dV, b4, b5, ak, b6, dW, dX, dY, dZ, b7, d0, b8 int32
	var d1, d2, j, b9, ca, d3, d4, d5, al, cb, aD, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, W, cm, cn, co, cp, cq, cr, cs, ct, d6, cu int32
	var cv, d7, d8, d9, t, cw, u, H, I, J, K, L, r, cx, cy, cz int32
	var cA, aE, aF, cB, x, y, z, A, B, cC, cD, k, l, n, o, cE int32
	var cF, cG, aG, X, Y, Z, aa, ab, cH, ac, am, cI, ad, ae, af, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	_, _, _, _, _, _ = da, dj, dm, dQ, dY, d9
	cT = m.G0
	b = cT - 112
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + 1
R:
	aI = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[315])))
	aJ = m.Env.PySequence_Contains(m, l1, cV)
	a = m.M
	if aI <= aJ {
		goto S
	}
	cF = 475
	cG = 0
T:
	aG = 0
	X = aG
	Y = cF
	Z = cG
	aa = aG
	ab = aG
d:
	cH = m.G1
	Fn8000(m, cH+22170, Y, cH+3548)
	a = m.M
	ac = X
	am = l2
	cI = aI
	ad = Z
	ae = aa
	af = ab
U:
	if ac == 0 {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	if af == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	if ae == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	if ad == 0 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	m.G0 = b + 112
	return cI
S:
	if aJ == 1 {
		goto V
	}
	ao = 0
	ck = ao
	cl = ao
	W = l2
	cm = 0
	cn = ao
W:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = co + 1
X:
	ac = cl
	am = W
	cI = W
	ad = cm
	ae = cn
	af = ck
	goto U
q:
	cF = 476
	cG = cE
	goto T
r:
	cE = 0
	goto q
a:
	X = i
	Y = l
	Z = n
	aa = o
	ab = k
	goto d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		k = x
		l = y
		n = z
		o = A
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		k = x
		l = y
		n = z
		o = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = x
	l = y
	n = z
	o = A
	goto a
k:
	cB = 0
	x = aE
	y = aF
	z = cB
	A = cB
	B = e
	goto c
b:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if r == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	X = H
	Y = J
	Z = L
	aa = I
	ab = K
	goto d
t:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	d6 = Fn8160(m)
	a = m.M
	if d6 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cu = m.G1
	if s != 0 {
		goto Z
	}
	cv = 27185
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu + cv
	d7 = m.G17
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, cu+52540, b+80)
	a = m.M
Y:
	t = 0
	cw = 477
	if s == t {
		X = i
		Y = cw
		Z = t
		aa = t
		ab = t
		goto d
	}
	u = s
	H = i
	I = t
	J = cw
	K = t
	L = t
	r = t
	goto b
v:
	k = d
	l = 478
	n = at
	o = c
	goto a
ab:
	if 1073741823 < ai {
		goto w
	}
	cp = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cq = 0
	u = s
	H = i
	I = cq
	J = 477
	K = bq
	L = cq
	r = T
	goto b
V:
	aK = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[316])))
	ap = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[317])))
	cX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ap, cX)
	a = m.M
	if N == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		p = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	p = N
x:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = m.G9
	c2 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[315])))
	if aO == c1 {
		goto ad
	}
	c3 = m.G33
	if aO != c3 {
		goto ae
	}
ad:
	c4 = Fn8158(m, l1, aP)
	a = m.M
	C = c4
af:
	if C != 0 {
		goto ag
	}
	O = 0
	u = p
	H = O
	I = O
	J = 476
	K = O
	L = O
	r = O
	goto b
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	cY = m.G13
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aM, cZ)
	a = m.M
	if c0 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn8003(m, ap)
	a = m.M
	if aN == 0 {
		goto r
	}
	p = aN
	goto x
ae:
	c5 = m.Env.PyObject_GetItem(m, l1, aP)
	a = m.M
	C = c5
	goto af
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c7 = m.G27
	if c6 == c7 {
		goto ai
	}
	P = p
	aU = b + 104
	D = 0
	aV = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	i = Fn7993(m, P, aU, aV)
	a = m.M
	if D == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	as = 0
	if i == as {
		cE = as
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if v != 0 {
		goto ak
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 56383
	c8 = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, a2+61685, b)
	a = m.M
	a6 = as
al:
	a7 = 0
	X = i
	Y = 477
	Z = a6
	aa = a7
	ab = a7
	goto d
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	P = aq
	aU = b + 100
	D = ar
	aV = 2
	goto aj
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G29
	if a8 == dd {
		goto ap
	}
	de = m.G28
	if a8 != de {
		goto aq
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		Q = a9
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bb {
		bc = ba
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb + 1
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = df
ar:
	au = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd <= 1073741823 {
		bk = ag
		ax = au
		bl = bd
		goto C
	}
	R = ag
	S = au
D:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		d = R
		c = S
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bs = R
		bt = S
		bu = e
		goto E
	}
	d = R
	c = S
e:
	bv = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[316])))
	az = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[318])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dq, az, dr)
	a = m.M
	if U == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		q = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bw + 1
	q = U
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G9
	dw = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[319])))
	if bz == dv {
		goto at
	}
	dx = m.G33
	if bz != dx {
		goto au
	}
at:
	dy = Fn8158(m, c, bA)
	a = m.M
	E = dy
av:
	if E != 0 {
		goto aw
	}
	bB = 0
	u = q
	H = i
	I = c
	J = 478
	K = d
	L = bB
	r = bB
	goto b
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	at = 0
	e = m.Env.PyObject_VectorcallMethod(m, dc, b+100, int32(-2147483646), at)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	if e != 0 {
		goto ao
	}
	a6 = at
	goto al
E:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bs
	c = bt
	goto e
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s != 0 {
		goto az
	}
	cr = 0
	goto t
I:
	aE = 0
	aF = 477
	goto k
aq:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto ay
	}
	goto I
C:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
	R = bk
	S = ax
	goto D
aA:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
aB:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bj {
		R = ah
		S = aw
		goto D
	}
	bk = ah
	ax = aw
	bl = bj
	goto C
B:
	if Q < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	dg = m.G1
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+122329, b+48)
	a = m.M
	goto I
ap:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto aA
	}
	Q = be
	goto B
aC:
	av = 0
	bf = 477
	if Q < av {
		aE = av
		aF = bf
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bg = m.G1
	if Q == 1 {
		goto aD
	}
	bh = 27185
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg + bh
	dk = m.G17
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bg+52540, b+64)
	a = m.M
	aE = av
	aF = bf
	goto k
aD:
	bh = 122704
	goto aE
az:
	T = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		cr = 1
		goto t
	}
	bq = 0
	do = m.T0[ay].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dp = Fn8164(m, do, 2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp < bq {
		goto ab
	}
	if 1073741823 < ai {
		d = s
		c = T
		goto e
	}
	br = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		d = s
		c = T
		goto e
	}
	bs = s
	bt = T
	bu = g
	goto E
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aF
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bx, dt)
	a = m.M
	if du == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	by = Fn8003(m, az)
	a = m.M
	if by == 0 {
		goto v
	}
	q = by
	goto F
au:
	dz = m.Env.PyObject_GetItem(m, c, bA)
	a = m.M
	E = dz
	goto av
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dB = m.G27
	if dA == dB {
		goto aG
	}
	F = 0
	bG = b + 104
	bH = -2147483647
	V = q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	f = Fn7993(m, V, bG, bH)
	a = m.M
	if F == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
K:
	if f != 0 {
		goto aI
	}
	k = d
	l = 478
	n = 0
	o = c
	goto a
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	F = aB
	bG = b + 100
	bH = 2
	V = aA
	goto aH
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[321])))
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bP == 0 {
		goto aL
	}
	dE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, l2, bO)
	a = m.M
	h = dE
aM:
	if h != 0 {
		goto aN
	}
	k = d
	l = 482
	n = f
	o = c
	goto a
aL:
	dF = m.Env.PyObject_GetAttr(m, l2, bO)
	a = m.M
	h = dF
	goto aM
aN:
	dG = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[322])))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if bR == 0 {
		goto aO
	}
	aC = 482
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+12537)
	a = m.M
	if dJ != 0 {
		x = d
		y = aC
		z = f
		A = c
		B = h
		goto c
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		G = bS
		goto M
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		x = d
		y = aC
		z = f
		A = c
		B = h
		goto c
	}
	dL = m.G1
	dM = m.G16
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+50997)
	a = m.M
	x = d
	y = aC
	z = f
	A = c
	B = h
	goto c
M:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bW = 0
	bX = Fn8187(m, G, f)
	a = m.M
	if bW <= bX {
		goto aP
	}
	u = G
	H = i
	I = c
	J = 482
	K = d
	L = f
	r = bW
	goto b
aO:
	bT = m.Env.PyObject_Call(m, h, bQ, int32(0))
	a = m.M
	if bT != 0 {
		G = bT
		goto M
	}
	x = d
	y = 482
	z = f
	A = c
	B = h
	goto c
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if bX == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if aj != 0 {
		goto aQ
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0 + 56383
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, b0+61685, b+16)
	a = m.M
	k = d
	l = 483
	n = f
	o = c
	goto a
f:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
P:
	ck = d
	cl = i
	W = c
	cm = f
	cn = c
	goto W
aQ:
	dR = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[323])))
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b2 == 0 {
		goto aS
	}
	dT = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, aj, b1)
	a = m.M
	w = dT
aT:
	if w != 0 {
		goto aU
	}
	k = d
	l = 483
	n = f
	o = c
	goto a
aS:
	dU = m.Env.PyObject_GetAttr(m, aj, b1)
	a = m.M
	w = dU
	goto aT
aU:
	b3 = 0
	dV = m.Env.PyObject_SetItem(m, w, d, l2)
	a = m.M
	if !(b3 <= dV) {
		u = w
		H = i
		I = c
		J = 483
		K = d
		L = f
		r = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if ak == 0 {
		b6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6 + 56383
		dW = m.G11
		dX = *(*int32)(unsafe.Add(a, uint32(dW)))
		dY = m.Env.PyErr_Format(m, dX, b6+61685, b+32)
		a = m.M
		k = d
		l = 484
		n = f
		o = c
		goto a
	}
	dZ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[324])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if b8 == 0 {
		goto aV
	}
	d1 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ak, b7)
	a = m.M
	j = d1
aW:
	b9 = 484
	if j == 0 {
		k = d
		l = b9
		n = f
		o = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ca + 1
aX:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	al = m.Env.PyObject_VectorcallMethod(m, d5, b+100, int32(-2147483645), int32(0))
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto o
	}
	aD = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		cd = aD
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc
aY:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if al == 0 {
		k = d
		l = b9
		n = f
		o = c
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
aV:
	d2 = m.Env.PyObject_GetAttr(m, ak, b7)
	a = m.M
	j = d2
	goto aW
Z:
	cv = 122704
	goto aa
}
func Fn8866(m *base.Module) int32 {
	a := m.M
	var bg, b, i, bh, bi, bj, bk, G, h, bl, bm, bn, bo, bp, H, d int32
	var bq, br, bs, bt, bu, bv, bw, bx, I, J, by, K, L, bz, N, p int32
	var bA, bB, O, j, bC, bD, bE, P, q, bF, bG, Q, bH, R, bI, S int32
	var r, bJ, bK, T, s, bL, bM, U, t, bN, bO, V, u, bP, bQ, W int32
	var v, bR, bS, X, w, bT, bU, Y, x, bV, bW, Z, y, bX, bY, aa int32
	var k, bZ, b0, b1, ab, l, b2, b3, b4, ac, ad, b5, ae, n, b6, b7 int32
	var b8, af, ag, b9, ah, ai, ca, aj, ak, al, cb, am, an, o, cc, cd int32
	var ce, ao, z, cf, cg, ap, A, ch, ci, aq, ar, cj, as, at, au, ck int32
	var av, aw, cl, ax, ay, az, aA, cm, aB, B, cn, co, aC, f, cp, cq int32
	var cr, cs, ct, cu, aD, g, cv, cw, cx, cy, cz, cA, aE, aF, cB, aG int32
	var aH, cC, aI, C, cD, cE, aJ, aK, cF, aL, aM, cG, aN, aO, cH, aP int32
	var e, cI, cJ, cK, cL, cM, cN, cO, aQ, D, cP, cQ, aR, E, cR, cS int32
	var aS, c, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aT, aU, dN, aV, aW, dO int32
	var aX, aY, dP, aZ, a0, dQ, a1, a2, dR, a3, a4, dS, a5, dT, a6, dU int32
	var a7, a8, a9, ba, dV, bb, F, dW, dX, bc, bd, be, bf int32
	var dY, dZ, d0, d1, d2, d3, d4 int64
	bg = m.G0
	b = bg - 256
	m.G0 = b
	i = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	I = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[342]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[344]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[347]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[352]))) = Q
	if Q == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	R = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[354]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[357]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[358]))) = U
	if U == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[361]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[364]))) = W
	if W == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[367]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370]))) = Y
	if Y == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[373]))) = Z
	if Z == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[375]))) = aa
	if aa == 0 {
		goto a
	}
	k = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	ab = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[378]))) = ab
	if ab == 0 {
		goto a
	}
	l = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	ac = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[382]))) = ae
	if ae == 0 {
		goto a
	}
	n = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	af = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[386]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[388]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[389])))
	aj = m.G5
	ak = m.Env.PySlice_New(m, aj, ca, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[390]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[391])))
	am = m.G5
	an = m.Env.PySlice_New(m, cb, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[392]))) = an
	if an == 0 {
		goto a
	}
	o = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[393]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[396]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[399]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[400])))
	as = m.G5
	at = m.Env.PySlice_New(m, as, cj, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[401]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[402]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[403]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(dY, int64(32))
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[405]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[407]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[410]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	aD = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[417]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	aE = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[423]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[425]))) = aG
	if aG == 0 {
		goto a
	}
	aH = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	aI = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[427]))) = aI
	if aI == 0 {
		goto a
	}
	C = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[430]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[432]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[433]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[435]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	aQ = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438]))) = aQ
	if aQ == 0 {
		goto a
	}
	D = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[439]))) = aR
	if aR == 0 {
		goto a
	}
	E = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	aS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[441]))) = aS
	if aS == 0 {
		goto a
	}
	c = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dM
	aT = m.Env.PyTuple_FromArray(m, b, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[502]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[504]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	aX = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[506]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	aZ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[508]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	a1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[510]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a3 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[511]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[513]))) = a5
	if a5 == 0 {
		goto a
	}
	dT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	a6 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	a7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[515]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[517]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dV
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[519]))) = bb
	if bb == 0 {
		goto a
	}
	F = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	bc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[520]))) = bc
	if bc == 0 {
		goto a
	}
	bd = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	be = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[522]))) = be
	if be != 0 {
		bf = 0
		goto b
	}
a:
	bf = -1
b:
	m.G0 = b + 256
	return bf
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cb, b, aD, H, aE, Y, aF, Z, aG, aa, aH, cc, cd, ab, aI int32
	var ac, aJ, ad, aK, I, ce, cf, cg, ch, ci, aL, aM, ae, af, cj, ag int32
	var ah, r, s, ck, cl, cm, cn, aN, n, d, c, y, co, aO, cp, cq int32
	var ai, cr, aP, i, cs, ct, cu, cv, cw, J, aQ, aR, cx, aS, cy, K int32
	var aj, aT, aU, aV, aW, z, aX, ak, al, am, cz, cA, an, aY, cB, ao int32
	var cC, aZ, j, cD, cE, cF, cG, cH, L, a0, a1, cI, cJ, cK, cL, cM int32
	var a2, cN, ap, cO, cP, cQ, a3, cR, cS, cT, cU, a4, cV, cW, cX, cY int32
	var k, cZ, c0, c1, c2, c3, N, a5, a6, aq, ar, o, c4, c5, a7, as int32
	var a8, c6, at, c7, A, a9, c8, ba, c9, da, bb, db, dc, dd, bc, e int32
	var au, de, bd, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, O, g int32
	var av, dq, be, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, P, bf int32
	var bg, l, aw, dC, dD, dE, bh, dF, dG, bi, bj, bk, bl, bm, t, bn int32
	var bo, bp, bq, dH, dI, ax, ay, br, bs, bt, bu, bv, u, bw, h, bx int32
	var dJ, p, by, B, bz, bA, bB, bC, bD, bE, bF, bG, az, bH, bI, bJ int32
	var bK, bL, bM, v, w, C, x, bN, bO, bP, bQ, bR, bS, aA, bT, bU int32
	var bV, f, bW, aB, bX, Q, R, bY, bZ, q, S, b0, b1, T, b2, b3 int32
	var D, U, dK, dL, dM, V, b4, b5, W, b6, b7, X, b8, b9, ca, E int32
	var dN, dO int64
	var dP, dQ, F, G float64
	_, _ = cg, dM
	aC = 0
	cb = m.G0
	b = cb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	if l3 == aC {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto w
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 61093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27185
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+122245, b)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ca = m.G1
	Fn8890(m, ca+61078, 2236, ca+2197)
	a = m.M
	E = 0
i:
	m.G0 = b + 112
	return E
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 61093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, U+122245, b+32)
	a = m.M
	goto g
U:
	D = s + 2
	goto f
V:
	D = s + 3
	goto f
W:
	D = l2 + af
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G25
	if y != co {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G25
	if aO != cp {
		goto Y
	}
	dP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(dP, dQ) != 0 {
		goto a
	}
b:
	c8 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ba {
		goto Z
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba + 1
Z:
	da = m.G5
	Q = c
	R = da
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		q = R
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		q = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		E = q
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		E = q
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		E = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = q
	goto i
z:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ah = l2
		goto ab
	}
	ae = b + 56 + l2<<2
	af = 0
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cj == 0 {
		goto W
	}
	ag = af + 1
	if aM^ag != 3 {
		ae = ae + 4
		af = ag
		goto ac
	}
	ah = l2 + ag
ab:
	if uint32(l2) < 3 {
		goto j
	}
	r = b + 56 + ah<<2
	s = ah
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if ck == 0 {
		D = s
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cl != 0 {
		goto ae
	}
	D = s + 1
	goto f
R:
	ch = m.G1
	ci = Fn8994(m, l3, aE, b+80, b+56, l2, H, ch+61093)
	a = m.M
	if ci < 0 {
		goto g
	}
	goto z
w:
	if l2 != 3 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto j
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cc = m.G1
	cd = Fn8994(m, l3, aE, b+80, b+56, l2, H, cc+61093)
	a = m.M
	if cd < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto z
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto y
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cm == 0 {
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cn == 0 {
		goto V
	}
	aN = s + 4
	if aN != 3 {
		r = r + 16
		s = aN
		goto ad
	}
	goto j
c:
	bW = m.G1
	Fn8890(m, bW+61078, f, bW+2197)
	a = m.M
	aB = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == aB {
		q = aB
		goto m
	}
	Q = bX
	R = aB
	goto aa
o:
	f = 2238
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = m.G26
	if au != de {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		g = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bd + 1
	g = n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = m.G26
	if av != dq {
		goto am
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		l = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	l = c
B:
	aw = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = 25
	bk = 31
	bl = 2
	bm = 7
	t = Fn9015(m, b+80, 5, dF+dG+22, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
	a = m.M
	if t != 0 {
		goto an
	}
	v = l
	w = g
	C = e
	x = 0
C:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if w == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aA = 2238
	if x == 0 {
		f = aA
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		f = aA
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		f = aA
		goto c
	}
	bV = x
ao:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto o
ap:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aq
	}
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bb, dc)
	a = m.M
	if dd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bc = Fn8893(m, at)
	a = m.M
	if bc == 0 {
		goto o
	}
	e = bc
	goto p
a:
	a8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[528])))
	at = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[529])))
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c6, at, c7)
	a = m.M
	if A == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		e = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	e = A
	goto p
s:
	if as == 0 {
		goto b
	}
	goto a
E:
	if a7 != 0 {
		goto a
	}
	goto b
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = c4 - c5
	goto s
d:
	if 0 <= o {
		a7 = o
		goto E
	}
	f = 2237
	goto c
t:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	o = ar
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k != 0 {
		goto as
	}
	f = 2237
	goto c
X:
	cx = m.G24
	if y != cx {
		goto at
	}
	if c == d {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G24
	if aS != cy {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aj {
		goto av
	}
	z = int32(uint32(K) >> 3)
aw:
	if z == 0 {
		goto b
	}
	if z == 1 {
		goto ar
	}
	aX = z<<2 + 8
	ak = d + aX
	al = z
	am = c + aX
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = cz - cA
	if uint32(al) < 2 {
		as = an
		goto s
	}
	aY = -4
	if an == 0 {
		ak = ak + aY
		al = al + -1
		am = am + aY
		goto ax
	}
	as = an
	goto s
Y:
	cq = m.G24
	if aO != cq {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ai) {
		goto ay
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(cr*(1-ai&3))) != 0 {
		goto a
	}
	goto b
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	aP = ai & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(aP) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aA:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if i != 0 {
		goto aB
	}
	f = 2237
	goto c
az:
	if aP == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aA
aB:
	cs = m.G22
	if i == cs {
		goto F
	}
	ct = m.G21
	if i == ct {
		goto F
	}
	cu = m.G5
	if i != cu {
		goto aC
	}
F:
	cv = m.G22
	J = base.B2i32(i == cv)
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		o = J
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR == 0 {
		aq = i
		ar = J
		goto t
	}
	o = J
	goto d
aC:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = cw
	goto aD
at:
	cI = m.G26
	if y != cI {
		goto aE
	}
	if c == d {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G26
	if cJ != cK {
		goto e
	}
	cL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cL == 0 {
		goto a
	}
	goto b
au:
	cB = m.G25
	if aS != cB {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aF
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(G, base.F64_convert_i32_s(cC*(1-ao&3))) != 0 {
		goto b
	}
	goto a
av:
	aT = 3
	aU = K & aT
	if aU != aj&aT {
		goto a
	}
	aV = 3
	aW = int32(uint32(K) >> (uint(aV) % 32))
	if base.B2i32(aW-int32(uint32(aj)>>(uint(aV)%32)) != 0)&base.B2i32(aU != 1) != 0 {
		goto a
	}
	z = aW
	goto aw
aF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	aZ = ao & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(aZ) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aH:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if j != 0 {
		goto aI
	}
	f = 2237
	goto c
aG:
	if aZ == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cD = m.G22
	if j == cD {
		goto G
	}
	cE = m.G21
	if j == cE {
		goto G
	}
	cF = m.G5
	if j != cF {
		goto aJ
	}
G:
	cG = m.G22
	L = base.B2i32(j == cG)
aK:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		o = L
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 == 0 {
		aq = j
		ar = L
		goto t
	}
	o = L
	goto d
aJ:
	cH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	L = cH
	goto aK
aE:
	cM = m.G30
	if y != cM {
		goto aL
	}
	if c == d {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G30
	if a2 != cN {
		goto aM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != cO {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cP != cQ {
		goto a
	}
	if ap == 1 {
		goto b
	}
	a3 = 16
	cR = m.Env.Memcmp(m, c+a3, d+a3, ap)
	a = m.M
	if cR != 0 {
		goto a
	}
	goto b
aL:
	cU = m.G31
	if y != cU {
		goto e
	}
	if c == d {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G31
	if a4 != cV {
		goto aN
	}
	cW = Fn9105(m, c, d)
	a = m.M
	if cW != 0 {
		goto a
	}
	goto b
aM:
	cS = m.G31
	if a2 != cS {
		goto e
	}
	cT = Fn9104(m, c, d)
	a = m.M
	if cT != 0 {
		goto a
	}
	goto b
aN:
	cX = m.G30
	if a4 != cX {
		goto e
	}
	cY = Fn9106(m, c, d)
	a = m.M
	a7 = cY
	goto E
as:
	cZ = m.G22
	if k == cZ {
		goto H
	}
	c0 = m.G21
	if k == c0 {
		goto H
	}
	c1 = m.G5
	if k != c1 {
		goto aO
	}
H:
	c2 = m.G22
	N = base.B2i32(k == c2)
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		o = N
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		o = N
		goto d
	}
	aq = k
	ar = N
	goto t
aO:
	c3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = c3
	goto aP
I:
	bg = 0
	v = bg
	w = bf
	C = e
	x = bg
	goto C
al:
	df = m.G24
	if au != df {
		goto aQ
	}
	dg = m.G24
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	O = di
J:
	if O != 0 {
		g = O
		goto A
	}
	bf = 0
	goto I
aQ:
	dj = m.G25
	if au == dj {
		dk = m.G25
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		O = dm
		goto J
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[530])))
	dp = m.Env.PyObject_Format(m, n, do)
	a = m.M
	O = dp
	goto J
am:
	dr = m.G24
	if av != dr {
		goto aR
	}
	ds = m.G24
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = du
K:
	if P != 0 {
		l = P
		goto B
	}
	bf = g
	goto I
aR:
	dv = m.G25
	if av == dv {
		dw = m.G25
		dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
		dy = m.T0[dx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dy
		goto K
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[530])))
	dB = m.Env.PyObject_Format(m, c, dA)
	a = m.M
	P = dB
	goto K
an:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dI = m.G27
	if dH == dI {
		goto aS
	}
	bv = b + 72
	u = e
	bw = -2147483647
	h = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[342])))
	if p == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = by + 1
aV:
	B = m.Env.PyObject_Vectorcall(m, u, bv, bw, p)
	a = m.M
	if h == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	az = 2238
	if B == 0 {
		f = az
		goto c
	}
	bH = 0
	Fn8931(m, B, bH, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		f = az
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ == 0 {
		bV = B
		goto ao
	}
	f = az
	goto c
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bv = b + 68
	u = ax
	bw = 2
	h = ay
	goto aT
aU:
	bK = 0
	if h == bK {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	v = 0
	w = bK
	C = u
	x = t
	goto C
}
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, co, b, aC, N, aD, ae, aE, af, aF, ag, aG, cp, cq, ah, aH int32
	var ai, aI, aj, aJ, O, cr, cs, ct, cu, cv, aK, aL, ak, al, cw, am int32
	var an, w, x, cx, cy, cz, cA, aM, cB, aN, c, P, f, cC, aO, cD int32
	var cE, y, cF, cG, aP, aQ, aR, cH, Q, cI, ao, j, cJ, cK, d, B int32
	var aS, aT, aU, aV, cL, ap, cM, C, aW, aX, cN, cO, cP, aY, e, aZ int32
	var cQ, a0, cR, a1, cS, cT, s, aq, cU, cV, D, E, a2, a3, ar, as int32
	var a4, a5, k, R, i, S, cW, t, a6, at, a7, a8, a9, ba, bb, bc int32
	var bd, be, au, bf, bg, bh, g, av, bi, bj, bk, bl, bm, cX, cY, cZ int32
	var c0, u, aw, bn, bo, bp, bq, c1, c2, ax, ay, br, bs, bt, bu, bv int32
	var F, z, bw, bx, by, bz, bA, bB, bC, bD, bE, c3, c4, G, H, bF int32
	var bG, az, aA, bH, bI, l, v, T, U, I, bJ, bK, bL, bM, bN, c5 int32
	var c6, V, bO, bP, bQ, bR, bS, bT, bU, A, bV, J, n, o, p, q int32
	var r, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, W, b9 int32
	var ca, h, X, cb, cc, Y, cd, ce, Z, cf, cg, K, aa, c7, c8, c9 int32
	var ab, ch, ci, ac, cj, ck, ad, cl, cm, cn, L int32
	var da, db int64
	_, _ = ct, c9
	aB = 0
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	if l3 == aB {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto x
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27185
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+122245, b)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cn = m.G1
	Fn8890(m, cn+105874, 3108, cn+2197)
	a = m.M
	L = 0
h:
	m.G0 = b + 96
	return L
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aa+122245, b+32)
	a = m.M
	goto f
W:
	K = x + 2
	goto b
X:
	K = x + 3
	goto b
Y:
	K = l2 + al
	goto b
i:
	cB = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[434])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aO == 0 {
		goto Z
	}
	cD = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	y = cD
aa:
	if y != 0 {
		goto ab
	}
	A = 3109
c:
	bV = m.G1
	Fn8890(m, bV+105874, A, bV+2197)
	a = m.M
	h = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		L = h
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		L = h
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		L = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = h
	goto h
A:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		an = l2
		goto ac
	}
	ak = b + 80 + l2<<2
	al = 0
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cw == 0 {
		goto Y
	}
	am = al + 1
	if aL^am != 3 {
		ak = ak + 4
		al = am
		goto ad
	}
	an = l2 + am
ac:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 80 + an<<2
	x = an
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if cx == 0 {
		K = x
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cy != 0 {
		goto af
	}
	K = x + 1
	goto b
T:
	cu = m.G1
	cv = Fn8994(m, l3, aD, b+64, b+80, l2, N, cu+107534)
	a = m.M
	if cv < 0 {
		goto f
	}
	goto A
x:
	if l2 != 3 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	cp = m.G1
	cq = Fn8994(m, l3, aD, b+64, b+80, l2, N, cp+107534)
	a = m.M
	if cq < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto A
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto y
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto z
af:
	cz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cz == 0 {
		goto W
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cA == 0 {
		goto X
	}
	aM = x + 4
	if aM != 3 {
		w = w + 16
		x = aM
		goto ae
	}
	goto i
Z:
	cE = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	y = cE
	goto aa
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		h = W
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		h = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = W
	goto a
d:
	b8 = m.G1
	Fn8890(m, b8+105874, 3112, b8+2197)
	a = m.M
	W = 0
	goto B
e:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if o == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if p == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
D:
	J = 0
	n = J
	o = J
	p = J
	q = J
	r = J
	goto e
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if cG&268435456 == 0 {
		goto am
	}
	aR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	Q = 3110
	cI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[535])))
	ao = 0
	j = Fn8873(m, cI, b+64, 1, ao, ao)
	a = m.M
	if j == ao {
		A = Q
		goto c
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[534])))
	d = Fn8874(m, j, cK)
	a = m.M
	if d == 0 {
		goto an
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	if B == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ao:
	aV = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[528])))
	ap = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[536])))
	cM = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ap, cM)
	a = m.M
	if C == 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		e = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	e = C
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
aq:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[434])))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto ar
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, f, a0)
	a = m.M
	s = cS
as:
	if s != 0 {
		goto at
	}
	aq = 0
	n = d
	o = e
	p = aq
	q = aq
	r = aq
	goto e
an:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		A = Q
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		A = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = Q
	goto c
am:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = m.G27
	if c3 == c4 {
		goto av
	}
	l = 0
	v = c
	T = b + 68
	U = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	I = Fn8876(m, v, T, U)
	a = m.M
	if l == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if I != 0 {
		goto aw
	}
	A = 3114
	goto c
ap:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ax
	}
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aX, cO)
	a = m.M
	if cP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aY = Fn8893(m, ap)
	a = m.M
	if aY == 0 {
		goto D
	}
	e = aY
	goto G
ar:
	cT = m.Env.PyObject_GetAttr(m, f, a0)
	a = m.M
	s = cT
	goto as
at:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G27
	if cU == cV {
		goto ay
	}
	k = d
	R = b + 68
	i = 0
	S = -2147483648
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[435])))
	if t == 0 {
		bf = k
		bg = s
		bh = i
		goto az
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a6 + 1
aA:
	at = m.Env.PyObject_Vectorcall(m, k, R, S, t)
	a = m.M
	if i == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if at != 0 {
		goto aB
	}
	au = 0
	bf = au
	bg = au
	bh = au
az:
	n = bf
	o = e
	p = bg
	q = 0
	r = bh
	goto e
ay:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
aD:
	ar = 1
	as = b + 64
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		k = D
		R = as
		i = E
		S = ar
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		k = D
		R = as
		i = E
		S = ar
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = D
	R = as
	i = E
	S = ar
	goto u
aB:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		av = 0
		n = av
		o = e
		p = av
		q = at
		r = av
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bl == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bm == 0 {
		goto L
	}
	cX = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	u = cX
M:
	if u != 0 {
		goto aF
	}
	aw = 0
	n = g
	o = e
	p = aw
	q = aw
	r = aw
	goto e
L:
	if bk == 0 {
		goto aG
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if cY != 0 {
		cZ = Fn8898(m, e, g)
		a = m.M
		u = cZ
		goto M
	}
aG:
	c0 = Fn8899(m, e, g)
	a = m.M
	u = c0
	goto M
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G27
	if c1 == c2 {
		goto aH
	}
	bv = b + 68
	F = c
	z = 0
	bw = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bx = Fn8876(m, F, bv, bw)
	a = m.M
	if z == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	if bx != 0 {
		W = bx
		goto B
	}
	goto d
aH:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bv = b + 64
	F = ax
	z = ay
	bw = 2
	goto aI
av:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
aM:
	az = 2
	aA = b + 64
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		l = H
		v = G
		T = aA
		U = az
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		l = H
		v = G
		T = aA
		U = az
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = H
	v = G
	T = aA
	U = az
	goto s
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	V = m.Env.PyObject_VectorcallMethod(m, c6, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if V != 0 {
		goto aO
	}
	bQ = m.G1
	Fn8890(m, bQ+105874, 3115, bQ+2197)
	a = m.M
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		h = V
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		h = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = V
	goto a
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aN, cH, Q, aO, al, aP, am, aQ, cI, cJ, an, aR, ao, aS int32
	var R, cK, cL, cM, cN, cO, aT, ap, aq, aU, cP, aV, aW, ar, y, z int32
	var cQ, cR, cS, cT, aX, S, H, as, cU, aY, cV, aZ, cW, cX, f, a0 int32
	var cY, a1, cZ, a2, c0, c1, h, at, a3, a4, a5, a6, a7, c2, c3, c4 int32
	var c5, c6, a8, c7, c8, e, a9, ba, bb, bc, c9, da, bd, be, bf, T int32
	var bg, db, bh, dc, au, U, V, W, bi, X, c, I, bj, bk, i, p int32
	var dd, de, bl, df, av, bm, aw, bn, bo, ax, Y, ay, bp, dg, dh, di int32
	var bq, br, bs, bt, dj, az, dk, J, bu, bv, dl, dm, dn, bw, aA, j int32
	var do, dp, Z, aa, bx, by, bz, bA, bB, A, K, bC, bD, bE, bF, aB int32
	var bG, bH, aC, bI, g, bJ, bK, L, dq, aD, q, dr, bL, aE, bM, aF int32
	var bN, ds, r, s, t, bO, bP, bQ, bR, dt, du, dv, dw, d, dx, dy int32
	var dz, bS, aG, bT, bU, aH, bV, bW, bX, dA, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, dB, dC, B, C, b6, b7, aI, aJ, b8, b9, k, ab, u, ac int32
	var N, ca, cb, cc, cd, aK, aL, ce, cf, ad, aM, cg, ch, ci, cj, ck int32
	var cl, D, E, F, G, cm, cn, v, w, x, ae, co, cp, af, cq, cr int32
	var cs, l, n, o, ct, cu, cv, cw, ag, cx, cy, ah, cz, cA, O, ai int32
	var dD, dE, dF, aj, cB, cC, ak, cD, cE, cF, P int32
	var dG int64
	_, _, _ = cM, c6, dF
	cG = m.G0
	b = cG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
	dG = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	if l3 == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto x
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto y
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 43152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 27185
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, R+122245, b+16)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cF = m.G1
	Fn11008(m, cF+43135, 93, cF+2726)
	a = m.M
	P = 0
e:
	m.G0 = b + 112
	return P
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 43152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 27185
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ai+122245, b+48)
	a = m.M
	goto c
W:
	O = y + 2
	goto b
X:
	O = y + 3
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	cU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[540])))
	cV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aZ == as {
		goto Y
	}
	cW = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, H, aY)
	a = m.M
	f = cW
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if f != 0 {
		goto aa
	}
	a0 = 0
	v = a0
	w = a0
	x = 95
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	cs = m.G1
	Fn11008(m, cs+43135, x, cs+2726)
	a = m.M
	l = v
	n = 0
	o = w
g:
	if l == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		P = n
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cz {
		P = n
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	if cA != 0 {
		P = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = n
	goto e
z:
	aT = (2 - l2) & 3
	if aT == 0 {
		ar = l2
		goto ab
	}
	ap = l2
	aq = b + 88 + l2<<2
	aU = aT
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cP == 0 {
		O = ap
		goto b
	}
	aV = ap + 1
	aW = aU + -1
	if aW != 0 {
		ap = aV
		aq = aq + 4
		aU = aW
		goto ac
	}
	ar = aV
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = ar
	z = b + 88 + ar<<2
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if cQ == 0 {
		O = y
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cR != 0 {
		goto ae
	}
	O = y + 1
	goto b
T:
	cN = m.G1
	cO = Fn11049(m, l3, aO, b+72, b+88, l2, Q, cN+43152)
	a = m.M
	if cO < 0 {
		goto c
	}
	goto z
x:
	if l2 != 2 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	goto f
y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	cI = m.G1
	cJ = Fn11049(m, l3, aO, b+72, b+88, l2, Q, cI+43152)
	a = m.M
	if cJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
U:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto y
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cS == 0 {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cT == 0 {
		goto X
	}
	aX = y + 4
	if aX != 2 {
		y = aX
		z = z + 16
		goto ad
	}
	goto f
Y:
	cX = m.Env.PyObject_GetAttr(m, H, aY)
	a = m.M
	f = cX
	goto Z
aa:
	cY = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[541])))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a2 == 0 {
		goto aj
	}
	c0 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = c0
ak:
	at = 0
	if h == at {
		bg = f
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a6 == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if a7 != 0 {
		goto am
	}
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = m.G1
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+64768, b)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	ck = a8
	cl = 95
an:
	D = 0
	E = ck
	F = h
	G = cl
p:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		v = D
		w = E
		x = G
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		v = D
		w = E
		x = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = D
	w = E
	x = G
	goto a
aj:
	c1 = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = c1
	goto ak
C:
	cg = 95
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto D
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	cj = 0
	if aM != 0 {
		D = at
		E = cj
		F = aM
		G = cg
		goto p
	}
	v = at
	w = cj
	x = cg
	goto a
h:
	bj = b + 76
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	i = bk
	p = X
ao:
	if I != 0 {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G28
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd != de {
		goto aq
	}
	if bl <= p {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(df+p<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if bm < 1073741824 {
		bo = bm
		ax = av
		goto E
	}
	Y = av
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	bI = p + 1
	g = Y
ar:
	if i == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aD = dq
as:
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if q == 0 {
		goto at
	}
	dr = m.G5
	if q != dr {
		goto au
	}
at:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bL != 0 {
		aD = bL
		goto as
	}
	aE = 0
	r = aE
	s = aE
	t = aE
av:
	bO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+56))
	if bQ == 0 {
		goto G
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto G
	}
	dt = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, S, g)
	a = m.M
	d = dt
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto aw
	}
	dx = m.G39
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn11071(m, L, dy)
	a = m.M
	if dz == 0 {
		goto ax
	}
	bS = m.G1
	Fn11008(m, bS+43135, 97, bS+2726)
	a = m.M
	Fn11072(m, L, b+108, b+104, b+100)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU
	if bU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10998(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	Fn11073(m, L, s, r, t)
	a = m.M
	i = g
	p = bI
	goto ao
K:
	if 1073741823 < au {
		X = U
		c = V
		I = W
		goto h
	}
	bi = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		X = U
		c = V
		I = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = U
	c = V
	I = W
	goto h
ay:
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bh == 0 {
		ad = e
		aM = T
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	au = dc
	U = -1
	V = T
	W = bh
	goto K
A:
	ad = bg
	aM = 0
	goto C
am:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[542])))
	e = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, h, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	a9 = 95
	if e == 0 {
		ck = 0
		cl = a9
		goto an
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = m.G28
	if bc == c9 {
		goto az
	}
	da = m.G29
	if bc != da {
		goto aA
	}
az:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd <= 1073741823 {
		goto aB
	}
	X = 0
	c = e
	I = 0
	goto h
aA:
	T = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if T != 0 {
		goto ay
	}
	bg = e
	goto A
aB:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	bf = 0
	au = be
	U = bf
	V = e
	W = bf
	goto K
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce <= 1073741823 {
		goto aD
	}
	l = g
	n = N
	o = d
	goto g
M:
	if c != 0 {
		D = g
		E = aK
		F = c
		G = aL
		goto p
	}
	v = g
	w = aK
	x = aL
	goto a
ax:
	Fn11073(m, L, s, r, t)
	a = m.M
	aK = 0
	aL = 97
	goto M
aw:
	if s == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = m.G27
	if dB != dC {
		k = b4
		ab = -2147483647
		u = d
		ac = bj
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b6 + 1
aF:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	aI = 2
	aJ = b + 72
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		k = B
		ab = aI
		u = C
		ac = aJ
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		k = B
		ab = aI
		u = C
		ac = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = B
	ab = aI
	u = C
	ac = aJ
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	N = Fn11029(m, u, ac, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if k == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if N != 0 {
		goto aC
	}
	aK = d
	aL = 101
	goto M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[543])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[544])))
	dk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dj, az, dk)
	a = m.M
	if J == bs {
		goto aH
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	j = J
aJ:
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = m.G27
	if do == dp {
		goto aK
	}
	bB = -2147483647
	A = 0
	K = j
	bC = bj
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	bD = Fn11029(m, K, bC, bB)
	a = m.M
	if A == 0 {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bD != 0 {
		l = i
		n = bD
		o = aB
		goto g
	}
	aC = aB
Q:
	v = i
	w = aC
	x = 103
	goto a
ap:
	ay = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	if ay != 0 {
		bI = p
		g = ay
		goto ar
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto i
	}
	dg = m.G18
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn11066(m, bp, dh)
	a = m.M
	if di != 0 {
		goto aM
	}
	D = i
	E = 0
	F = c
	G = a9
	goto p
E:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
	Y = ax
	goto F
aq:
	if bl <= p {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16+p<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bn {
		Y = aw
		goto F
	}
	bo = bn
	ax = aw
	goto E
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aH:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto R
	}
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bv, dm)
	a = m.M
	if dn != 0 {
		goto aN
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	aC = bw
	goto Q
R:
	aA = Fn11014(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	if aA != 0 {
		j = aA
		goto aJ
	}
	aC = 0
	goto Q
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx + 1
aO:
	by = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = by + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bB = 2
	A = Z
	K = aa
	bC = b + 72
	goto aL
au:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bM + 1
aQ:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
aR:
	ds = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	s = aF
	t = ds
	goto av
G:
	if bP == 0 {
		goto aS
	}
	du = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if du != 0 {
		dv = Fn11069(m, S, g)
		a = m.M
		d = dv
		goto H
	}
aS:
	dw = Fn11070(m, S, g)
	a = m.M
	d = dw
	goto H
aD:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		l = g
		n = N
		o = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = g
	n = N
	o = d
	goto g
}
