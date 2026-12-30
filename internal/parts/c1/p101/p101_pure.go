//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p100"
	"unsafe"
)

func Fn454(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, aT, b, aU, Q, aV, aW, aX, R, S, s, i, T, U, V, W int32
	var X, Y, B, aY, aZ, a0, a1, C, Z, D, aa, a2, E, a3, ab, a4 int32
	var ac, ad, ae, af, ag, ah, ai, F, aj, a5, ak, a6, t, G, al, a7 int32
	var am, an, ao, ap, a8, aq, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, H, b7, b8, b9, ca, cb, I, cc, cd, ce, cf, J, cg int32
	var ch, ar, ci, cj, j, ck, cl, cm, as, o, at, cn, co, k, cp, au int32
	var av, u, cq, cr, cs, aw, ct, cu, cv, v, cw, cx, l, cy, ax, ay int32
	var cz, K, cA, cB, cC, cD, cE, L, N, cF, cG, cH, cI, n, az, aA int32
	var cJ, cK, cL, aB, aC, cM, p, q, r, cN, cO, cP, w, aD, aE, x int32
	var aF, aG, c, aH, f, e, g, y, aI, aJ, z, aK, aL, aM, aN, cQ int32
	var aO, cR, cS, O, aP, A, cT, aQ, aR, cU, cV, cW, cX, cY, cZ, aS int32
	var P int32
	var c0, c1, c2 int64
	_ = a2
	h = 0
	aT = m.G0
	b = aT - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	if Q == h {
		goto q
	}
	if Q == l0 {
		P = h
		goto i
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+96803)
	a = m.M
	P = -1
i:
	m.G0 = b + 256
	return P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
r:
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1]))) = s
	i = 1
	if s == 0 {
		c = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
s:
	U = m.G1
	V = m.Env.PyImport_AddModuleRef(m, U+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = V
	if V == 0 {
		c = i
		goto a
	}
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = X
	if X == 0 {
		c = i
		goto a
	}
	Y = 0
	B = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	a0 = m.Env.PyObject_SetAttrString(m, aY, B+79331, aZ)
	a = m.M
	if Y <= a0 {
		goto t
	}
	f = Y
	e = 0
	g = i
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	cQ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[0])))
	if aO == 0 {
		goto u
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	if f^1|base.B2i32(cS == 0) != 0 {
		A = aO
		goto v
	}
	O = m.G1
	Fn459(m, O+60640, g, O+2961)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	if aP == 0 {
		goto c
	}
	A = aP
v:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[0]))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
c:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[0])))
	if cZ != 0 {
		goto w
	}
	aS = -1
x:
	P = aS
	goto i
a:
	aH = 0
	f = aH
	e = aH
	g = c
	goto b
t:
	a1 = m.G7
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C&-65536 == 51314688 {
		goto y
	}
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = int32(uint32(C) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(C)>>(uint(Z)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + 60645
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 50919
	aa = b + 48
	a2 = m.Env.PyOS_snprintf(m, aa, int32(200), D+70480, b)
	a = m.M
	E = 0
	a3 = m.Env.PyErr_WarnEx(m, E, aa, int32(1))
	a = m.M
	if a3 < E {
		aG = E
		goto j
	}
y:
	ab = 0
	a4 = m.G1
	ac = m.Env.PyTuple_New(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))) = ac
	if ac != 0 {
		goto z
	}
	f = ab
	e = 0
	g = i
	goto b
j:
	f = aG
	e = 0
	g = 1
	goto b
z:
	ad = 0
	ae = m.G1
	af = m.Env.PyBytes_FromStringAndSize(m, ae+99017, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5]))) = af
	if af == 0 {
		f = ad
		e = 0
		g = i
		goto b
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyUnicode_FromStringAndSize(m, ah+99017, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6]))) = ai
	if ai == 0 {
		f = ag
		e = 0
		g = i
		goto b
	}
	F = 0
	aj = 1
	a5 = m.G1
	ak = m.Env.PyUnicode_DecodeUTF8(m, a5+107232, aj, F)
	a = m.M
	if ak == F {
		goto h
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7]))) = ak
	t = 32
	G = aj
A:
	al = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+107136+t+-28))))
	am = a7 & 31
	an = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, al+107232+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	if ao == an {
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap == 0 {
		goto h
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8+878836+t))) = ap
	aq = t + 4
	if aq != 112 {
		t = aq
		G = G + am
		goto A
	}
	d = 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	bb = m.Env.PyObject_Hash(m, ba)
	a = m.M
	if bb == -1 {
		c = d
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	be = m.Env.PyObject_Hash(m, bd)
	a = m.M
	if be == -1 {
		c = d
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[9])))
	bh = m.Env.PyObject_Hash(m, bg)
	a = m.M
	if bh == -1 {
		c = d
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[10])))
	bk = m.Env.PyObject_Hash(m, bj)
	a = m.M
	if bk == -1 {
		c = d
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[11])))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = d
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	bq = m.Env.PyObject_Hash(m, bp)
	a = m.M
	if bq == -1 {
		c = d
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[13])))
	bt = m.Env.PyObject_Hash(m, bs)
	a = m.M
	if bt == -1 {
		c = d
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14])))
	bw = m.Env.PyObject_Hash(m, bv)
	a = m.M
	if bw == -1 {
		c = d
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	bz = m.Env.PyObject_Hash(m, by)
	a = m.M
	if bz == -1 {
		c = d
		goto a
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	bC = m.Env.PyObject_Hash(m, bB)
	a = m.M
	if bC == -1 {
		c = d
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[17])))
	bF = m.Env.PyObject_Hash(m, bE)
	a = m.M
	if bF == -1 {
		c = d
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[18])))
	bI = m.Env.PyObject_Hash(m, bH)
	a = m.M
	if bI == -1 {
		c = d
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	bL = m.Env.PyObject_Hash(m, bK)
	a = m.M
	if bL == -1 {
		c = d
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[20])))
	bO = m.Env.PyObject_Hash(m, bN)
	a = m.M
	if bO == -1 {
		c = d
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[21])))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		c = d
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[22])))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = d
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		c = d
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[24])))
	b0 = m.Env.PyObject_Hash(m, bZ)
	a = m.M
	if b0 == -1 {
		c = d
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[25])))
	b3 = m.Env.PyObject_Hash(m, b2)
	a = m.M
	if b3 == -1 {
		c = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[26])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		c = d
		goto a
	}
	H = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 != -1 {
		goto B
	}
	f = 0
	e = H
	g = d
	goto b
k:
	aG = 1
	goto j
d:
	aF = 1
	f = aF
	e = x
	g = aF
	goto b
h:
	f = F
	e = 0
	g = 1
	goto b
B:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	if cb == 0 {
		goto C
	}
	I = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	ce = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	cf = m.Env.PyObject_SetAttr(m, cc, cd, ce)
	a = m.M
	if cf < 0 {
		goto k
	}
C:
	J = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if J == 0 {
		x = H
		goto d
	}
	cg = m.G1
	ch = m.Env.PyDict_GetItemString(m, J, cg+60645)
	a = m.M
	if ch != 0 {
		goto D
	}
	ar = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	cj = m.Env.PyDict_SetItemString(m, J, ar+60645, ci)
	a = m.M
	if cj < 0 {
		goto k
	}
D:
	j = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	as = m.Env.PyTuple_FromArray(m, b+48, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = as
	if as == 0 {
		x = H
		goto d
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn455(m, o, b+44, b+40, b+36)
	a = m.M
	at = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	k = Fn456(m, co, b+48)
	a = m.M
	if k == 0 {
		goto l
	}
	cp = Fn457(m, k)
	a = m.M
	if cp < 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn453(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn453(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn453(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
E:
	L = 0
	N = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	cI = m.Env.PyDict_SetItem(m, cF, cG, cH)
	a = m.M
	if L <= cI {
		goto F
	}
	f = 1
	e = L
	g = 12
	goto b
n:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn461(m, o, cN, cO, cP)
	a = m.M
	w = 1
	if r == 0 {
		f = w
		e = p
		g = q
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = w
		e = p
		g = q
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		f = w
		e = p
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = w
	e = p
	g = q
	goto b
o:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = l
	q = 10
	r = cM
	goto n
l:
	Fn453(m, k)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ct = m.G3
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = Fn458(m, o, cu)
	a = m.M
	if cv == 0 {
		p = aw
		q = 8
		r = 0
		goto n
	}
	v = m.G1
	Fn459(m, v+60645, 8, v+2961)
	a = m.M
	Fn460(m, o, b+32, b+28, b+24)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	l = Fn456(m, cx, b+48)
	a = m.M
	if l == 0 {
		goto o
	}
	cy = Fn457(m, l)
	a = m.M
	if cy < 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn453(m, cz)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn453(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn453(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn461(m, o, cC, cD, cE)
	a = m.M
	goto E
F:
	n = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		x = L
		goto d
	}
	az = 0
	aA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	cL = m.Env.PyDict_SetItem(m, cJ, cK, n)
	a = m.M
	if cL < az {
		x = az
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
u:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		goto c
	}
	cV = m.G1
	cW = m.G3
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+60640)
	a = m.M
	goto c
w:
	aS = 0
	goto x
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, o, bW, O, P, an, Q, ao, R, ap, S, aq, T, ar, U int32
	var as, V, bX, bY, at, bZ, au, b0, av, W, aw, b1, p, ax, X, ay int32
	var b2, az, b3, aA, Y, aB, b4, aC, b5, aD, Z, aE, b6, aF, b7, aG int32
	var aa, b8, q, b9, ca, cb, r, aH, aI, c, s, aJ, aK, t, aL, aM int32
	var aN, u, aO, aP, aQ, aR, v, aS, aT, aU, aV, aW, w, aX, ab, ac int32
	var ad, ae, af, ag, aY, cc, aZ, cd, a0, ah, ce, x, a1, ai, cf, a2 int32
	var cg, a3, aj, ch, a4, ci, a5, ak, cj, a6, ck, a7, f, g, h, i int32
	var j, a8, y, al, a9, cl, ba, bb, z, cm, k, cn, bc, bd, be, co int32
	var cp, cq, A, bf, bg, B, bh, bi, C, bj, bk, D, bl, bm, E, bn int32
	var bo, bp, cr, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, cs, F int32
	var ct, cu, bA, cv, G, bB, bC, l, bD, bE, bF, bG, bH, bI, e, H int32
	var bJ, bK, I, bL, bM, J, bN, bO, K, bP, bQ, L, bR, bS, N, bT int32
	var bU, n int32
	var am, cw, cx, cy int64
	_, _, _, _ = cb, cm, cn, cq
	bV = m.G0
	b = bV - 128
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	o = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cw = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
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
		goto v
	case 5:
		goto w
	case 6:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22190
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = k + 7019
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = k + 26280
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, k+98397, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bp = m.G1
	Fn508(m, bp+22186, 766, bp+2099)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		n = e
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		n = e
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = e
	goto c
x:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
p:
	bD = m.G1
	Fn508(m, bD+22186, 766, bD+2099)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		e = 0
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	bG = 0
	if bF != 0 {
		e = bG
		goto a
	}
	bH = l
	bI = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
S:
	cs = m.G2
	F = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	G = Fn697(m, ct, cs+131, cu, d, bA, bA, cv)
	a = m.M
	if G == 0 {
		l = d
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		e = G
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC == 0 {
		bH = d
		bI = G
		goto x
	}
	e = G
	goto a
z:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+152))
	bq = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		l = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	l = bt
	goto p
d:
	a8 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
	if a9 < 1 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cl != 120 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36]))) = bb
	z = *(*int32)(unsafe.Add(a, uint32(ba+878996+bb<<2)+3088))
	base.MemoryFill(m, z, int32(0), int32(120))
	cm = m.Env.PyObject_Init(m, z, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	d = z
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		ab = c
		ac = c
		ad = c
		ae = c
		af = c
		goto A
	case 1:
		aT = c
		aU = c
		aV = c
		aW = c
		goto B
	case 2:
		aP = c
		aQ = c
		aR = c
		goto C
	case 3:
		aM = c
		aN = c
		goto D
	case 4:
		aK = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
r:
	V = 0
	bX = m.G1
	bY = Fn641(m, l3, l1+l2<<2, b+64, V, b+96, l2, O, bX+22190, V)
	a = m.M
	if bY < V {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at != 0 {
		W = at
		goto U
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto V
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	W = av
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		X = aw
		goto W
	}
	b1 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[34])))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	X = p
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		Y = ay
		goto Y
	}
	b2 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		Z = aB
		goto aa
	}
	b4 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aC {
		goto ab
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC + 1
ab:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	Z = aD
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE != 0 {
		aa = aE
		goto ac
	}
	b6 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aF {
		goto ad
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
ad:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aa = aG
ac:
	if l2 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, q+98397, b+32)
	a = m.M
	goto e
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto v
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto w
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ac != 0 {
		ah = ac
		goto al
	}
	cc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aZ {
		goto am
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	ah = a0
al:
	if ab != 0 {
		ai = ab
		goto an
	}
	ce = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	ai = x
an:
	if ad != 0 {
		aj = ad
		goto ap
	}
	cf = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a2 {
		goto aq
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	aj = a3
ap:
	if ae != 0 {
		ak = ae
		goto ar
	}
	ch = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a4 {
		goto as
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	ak = a5
ar:
	if af != 0 {
		f = ai
		g = ah
		h = aj
		i = ak
		j = af
		goto d
	}
	cj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < a6 {
		goto at
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	f = ai
	g = ah
	h = aj
	i = ak
	j = a7
	goto d
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	ab = aW
	ac = w
	ad = aV
	ae = aU
	af = aT
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aT = aP
	aU = aQ
	aV = aR
	aW = v
	goto B
D:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aP = aM
	aQ = aN
	aR = u
	goto C
E:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aM = aK
	aN = t
	goto D
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	aK = s
	goto E
H:
	bc = k + 7679
	goto I
J:
	bd = 1
	goto K
L:
	be = k + 99017
	goto M
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, l, n, r, o, H, I, e, g, J, K, L, h int32
	var s, d, N, t, O, u, P, i, Q, R, S, v, w, T, c, U int32
	var V, W, x, y, z, X, j, p, A, B, f, C, D, E, k int32
	var Y int64
	_, _ = L, S
	q = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	G = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == q {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	Q = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+98397, b)
	a = m.M
a:
	E = m.G1
	Fn1009(m, E+16078, 923, E+2354)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = m.G22
	if U != V {
		goto i
	}
	W = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if W == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto m
	}
	f = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = f
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
n:
	T = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = T
	goto g
o:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if u == 0 {
		goto n
	}
	P = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = P
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	d = h
	goto c
f:
	o = 0
	H = m.G1
	I = Fn1155(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+16114, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto o
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 16114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	J = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+98397, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn975(m, c)
	a = m.M
	B = m.G1
	Fn1009(m, B+16078, 925, B+2354)
	a = m.M
	f = 0
	goto b
j:
	if 1073741823 < p {
		f = j
		goto b
	}
	A = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
i:
	z = m.Env.PySequence_List(m, c)
	a = m.M
	if z == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z
	p = X
	goto j
m:
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	j = c
	p = y
	goto j
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aq, bK, E, ar, Y, as, Z, at, bL, bM, aa, au, ab, av int32
	var F, bN, bO, bP, bQ, bR, aw, ac, ad, ax, bS, ay, az, ae, p, q int32
	var bT, bU, bV, bW, aA, aB, af, ag, bX, ah, bY, v, aC, aD, bZ, b0 int32
	var b1, aE, j, b2, b3, ai, aj, aF, aG, aH, aI, r, aJ, w, aK, b4 int32
	var g, aL, aM, aN, aO, b5, aP, b6, aQ, b7, b8, e, aR, b9, ca, aS int32
	var aT, aU, aV, aW, G, cb, aX, cc, ak, H, I, J, aY, K, c, x int32
	var h, i, cd, ce, aZ, cf, al, a0, am, a1, an, a2, ao, a3, a4, cg int32
	var ch, ci, a5, a6, a7, a8, d, y, a9, ba, cj, bb, ck, bc, cl, cm int32
	var l, bd, be, bf, cn, bg, co, bh, cp, cq, f, cr, cs, bi, L, bj int32
	var ct, cu, cv, cw, bk, N, bl, bm, bn, bo, bp, bq, br, O, z, P int32
	var Q, bs, bt, s, t, u, bu, bv, A, B, bw, cx, R, ap, S, bx int32
	var n, o, by, bz, k, T, bA, bB, U, bC, bD, C, V, cy, cz, cA int32
	var W, bE, bF, X, bG, bH, bI, D int32
	var cB int64
	_, _ = bP, cA
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	cB = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto u
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 26280
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+98397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bI = m.G1
	Fn1421(m, bI+87903, 546, bI+2539)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 26280
	cy = m.G26
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, V+98397, b+32)
	a = m.M
	goto b
L:
	C = p + 2
	goto a
M:
	C = p + 3
	goto a
e:
	aB = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ah, bY)
	a = m.M
	if v == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	j = v
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = m.G32
	if b2 == b3 {
		goto O
	}
	r = 0
	aJ = b + 60
	w = j
	aK = -2147483647
P:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	g = Fn1428(m, w, aJ, aK)
	a = m.M
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	b5 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aQ == 0 {
		goto Q
	}
	b7 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	e = b7
R:
	if e != 0 {
		goto S
	}
	A = 0
	B = 549
f:
	bw = m.G1
	Fn1421(m, bw+87903, B, bw+2539)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	R = A
	ap = cx
	S = 0
T:
	if 1073741823 < ap {
		n = R
		o = S
		goto o
	}
	bx = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		n = R
		o = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = R
	o = S
o:
	if n == 0 {
		k = o
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		k = o
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		k = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = o
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		D = k
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		D = k
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		D = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = k
	goto d
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto U
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
V:
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bS == 0 {
		C = ac
		goto a
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto V
	}
	ae = ay
U:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = ae
	q = b + 72 + ae<<2
W:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if bT == 0 {
		C = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bU != 0 {
		goto X
	}
	C = p + 1
	goto a
I:
	bQ = m.G1
	bR = Fn1462(m, l3, ar, b+56, b+72, l2, E, bQ+87963)
	a = m.M
	if bR < 0 {
		goto b
	}
	goto y
u:
	if l2 != 2 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto e
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bL = m.G1
	bM = Fn1462(m, l3, ar, b+56, b+72, l2, E, bL+87963)
	a = m.M
	if bM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bW == 0 {
		goto M
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto W
	}
	goto e
h:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		A = s
		B = t
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		A = s
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = s
	B = t
	goto f
q:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if Q == 0 {
		A = O
		B = P
		goto f
	}
	s = O
	t = P
	u = Q
	goto h
A:
	O = d
	z = bq
	P = br
	Q = c
	goto q
r:
	bq = f
	br = 551
	goto A
n:
	bp = m.G1
	Fn1421(m, bp+87903, 548, bp+2539)
	a = m.M
	k = 0
	goto g
N:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ac
	}
	bZ = m.G8
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aD, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aE = Fn1427(m, ah)
	a = m.M
	if aE == 0 {
		goto n
	}
	j = aE
	goto w
O:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	r = aj
	aJ = b + 56
	w = ai
	aK = 2
	goto P
Q:
	b8 = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	e = b8
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G22
	if aR == b9 {
		goto af
	}
	ca = m.G16
	if aR != ca {
		goto ag
	}
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ah
	}
	K = 0
	c = e
	x = 0
s:
	h = 0
	i = K
i:
	if x != 0 {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd != ce {
		goto aj
	}
	if aZ <= i {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cf+i<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a0 < 1073741824 {
		an = al
		a2 = a0
		goto C
	}
	ao = al
D:
	d = ao
	y = i + 1
ak:
	if h == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[47])))
	ck = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if bc == 0 {
		goto al
	}
	cl = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, af, bb)
	a = m.M
	l = cl
am:
	if l != 0 {
		goto an
	}
	s = d
	t = 550
	u = c
	goto h
E:
	if 1073741823 < ak {
		K = H
		c = I
		x = J
		goto s
	}
	aY = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		K = H
		c = I
		x = J
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = H
	c = I
	x = J
	goto s
ag:
	aV = 0
	aW = 549
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ao
	}
	O = aV
	z = e
	P = aW
	Q = 0
	goto q
ah:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aU = 0
	ak = aT
	H = aU
	I = e
	J = aU
	goto E
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	if aX == 0 {
		O = aV
		z = e
		P = aW
		Q = G
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = cc
	H = -1
	I = G
	J = aX
	goto E
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7 <= 1073741823 {
		goto ap
	}
	n = h
	o = g
	goto o
ai:
	a3 = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a3 != 0 {
		d = a3
		y = i
		goto ak
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto j
	}
	cg = m.G37
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn1500(m, a4, ch)
	a = m.M
	if ci != 0 {
		goto aq
	}
	s = h
	t = 549
	u = c
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
	ao = an
	goto D
aj:
	if aZ <= i {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		ao = am
		goto D
	}
	an = am
	a2 = a1
	goto C
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ap:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	R = h
	ap = a8
	S = g
	goto T
al:
	cm = m.Env.PyObject_GetAttr(m, af, bb)
	a = m.M
	l = cm
	goto am
an:
	bd = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	if !(0 <= bd) {
		bq = l
		br = 550
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if bd != 0 {
		h = d
		i = y
		goto i
	}
	cn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[47])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bh == 0 {
		goto ar
	}
	cp = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	f = cp
as:
	if f != 0 {
		goto at
	}
	s = d
	t = 551
	u = c
	goto h
ar:
	cq = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	f = cq
	goto as
at:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G22
	if cr != cs {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi <= L {
		goto H
	}
	if L <= bi>>1 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L + 1
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ct+L<<2))) = d
k:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		h = d
		i = y
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		h = d
		i = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = d
	i = y
	goto i
au:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bk = 0
	N = m.Env.PyObject_VectorcallMethod(m, cw, b+56, int32(-2147483646), bk)
	a = m.M
	if N == bk {
		goto r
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
	goto k
H:
	cu = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= cu {
		goto k
	}
	goto r
	goto r
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bD, b, bE, ad, ae, as, af, bF, bG, k, K, bH, bI, bJ, L int32
	var at, i, ag, c, au, N, bK, bL, bM, av, aw, ax, bN, ay, bO, az int32
	var bP, bQ, d, O, bR, aA, bS, bT, bU, aB, bV, bW, aC, bX, aD, aE int32
	var aF, aG, l, aH, aI, bY, bZ, ah, ai, aJ, aK, b0, P, Q, z, aj int32
	var ak, f, aL, aM, aN, aO, R, n, o, b1, al, aP, aQ, am, aR, aS int32
	var b2, p, aT, b3, b4, e, aU, aV, aW, aX, b5, b6, aY, b7, b8, b9 int32
	var ca, cb, an, aZ, cc, cd, a0, a1, a2, a3, ce, g, a4, cf, a5, cg int32
	var a6, ch, ci, h, ao, cj, a7, ck, a8, cl, cm, q, a9, ba, cn, co int32
	var r, cp, cq, A, bb, bc, bd, be, bf, bg, bh, cr, bi, bj, cs, ct int32
	var cu, cv, B, C, D, bk, bl, S, bm, bn, s, t, u, v, T, U int32
	var V, W, X, bo, bp, E, F, G, w, x, y, bq, br, Y, Z, aa int32
	var bs, bt, ap, bu, ab, bv, bw, bx, aq, H, I, by, bz, j, ac, bA int32
	var bB, bC, J int32
	var cw int64
	_, _, _, _, _ = bJ, bM, bU, ca, cv
	ar = 0
	bD = m.G0
	b = bD - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	bE = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	if l3 == ar {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 99017
	bK = m.G26
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, N+98397, b+48)
	a = m.M
a:
	bC = m.G1
	Fn1560(m, bC+81331, 64, bC+2901)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		J = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		J = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		J = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = j
	goto c
G:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == ax {
		goto H
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	d = bP
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	O = 0
	if d == O {
		T = O
		goto f
	}
	bR = m.G5
	if d != bR {
		goto J
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 19215
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aA+98657, b)
	a = m.M
	T = O
f:
	U = 0
	V = c
	W = 66
	X = T
K:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		E = U
		F = W
		G = X
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		E = U
		F = W
		G = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = U
	F = W
	G = X
g:
	if E == 0 {
		Y = F
		Z = G
		goto h
	}
	w = E
	x = F
	y = G
i:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		Y = x
		Z = y
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		Y = x
		Z = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = x
	Z = y
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ap = Z
	bu = Y
L:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bx = m.G1
	Fn1560(m, bx+81331, bu, bx+2901)
	a = m.M
	aq = 0
	if ap == aq {
		j = aq
		goto b
	}
	H = ap
	I = aq
r:
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		j = I
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = I
	goto b
M:
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	c = m.Env.PyList_New(m, ag)
	a = m.M
	if c != 0 {
		goto G
	}
	au = m.G1
	Fn1560(m, au+81331, 65, au+2901)
	a = m.M
	j = ag
	goto b
p:
	if l2 != 1 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	i = L
	goto l
q:
	af = 0
	bF = m.G1
	bG = Fn1635(m, l3, l1+l2<<2, b+104, af, b+100, l2, ad, bF+81553, af)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG < af {
		goto M
	}
	if l2 != 0 {
		i = k
		goto l
	}
	if k != 0 {
		i = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 99017
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, K+98397, b+80)
	a = m.M
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	goto q
H:
	bQ = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	d = bQ
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G23
	bW = m.G1
	if aB == bV {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[51])))
	bX = m.G18
	if aB != bX {
		goto Q
	}
P:
	aD = m.Env.PyDict_Size(m, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE <= 1073741823 {
		goto R
	}
	z = d
	aj = 1
	ak = aD
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	if z == 0 {
		T = O
		goto f
	}
	f = z
	aL = aj
	aM = ak
S:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	n = R
	o = R
T:
	b1 = Fn1643(m, f, aM, b+124, b+116, b+120, aL)
	a = m.M
	switch b1 + 1 {
	case 0:
		B = n
		C = 66
		D = o
		goto U
	case 1:
		goto V
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	b2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	e = m.Env.PyObject_VectorcallMethod(m, b4, b+104, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	if e == aW {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G15
	if aX == b5 {
		goto w
	}
	b6 = m.G5
	if e == b6 {
		goto w
	}
	aY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aY+26051, b+16)
	a = m.M
v:
	B = am
	C = 65
	D = al
U:
	if D == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	S = 0
	if B != 0 {
		goto X
	}
	s = f
	t = c
	u = C
	v = S
d:
	if t == 0 {
		E = s
		F = u
		G = v
		goto g
	}
	U = s
	V = t
	W = u
	X = v
	goto K
x:
	f = l
	aL = aG
	aM = 0
	goto S
Q:
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aG = 0
	l = m.Env.PyObject_VectorcallMethod(m, aC, b+104, int32(-2147483647), aG)
	a = m.M
	if l != 0 {
		goto Z
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	T = aH
	goto f
R:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + aF
	z = d
	aj = aF
	ak = aD
	goto s
e:
	z = P
	aj = 0
	ak = Q
	goto s
Y:
	b0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	P = b0
	Q = 0
	goto e
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = m.G16
	if aI == bY {
		goto x
	}
	bZ = m.G22
	if aI == bZ {
		goto x
	}
	ah = m.Env.PyObject_GetIter(m, l)
	a = m.M
	ai = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		P = ah
		Q = ai
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		P = ah
		Q = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = ah
	Q = ai
	goto e
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	Fn1542(m, o)
	a = m.M
	Fn1542(m, n)
	a = m.M
	ce = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aa:
	cf = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a6 == 0 {
		goto ab
	}
	ch = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	h = ch
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ao = 67
	if h != 0 {
		goto ad
	}
	w = g
	x = ao
	y = c
	goto i
w:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= an {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+an<<2))) = e
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = am
	o = al
	goto T
ae:
	cd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cd != 0 {
		goto v
	}
	goto ag
ab:
	ci = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	h = ci
	goto ac
ad:
	cj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a8 == 0 {
		goto ah
	}
	cl = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	q = cl
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q != 0 {
		goto aj
	}
	w = g
	x = ao
	y = c
	goto i
ah:
	cm = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	q = cm
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[57])))
	r = m.Env.PyUnicode_Join(m, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r == 0 {
		w = g
		x = ao
		y = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if A == 0 {
		ap = c
		bu = 67
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = m.G15
	if bh == cr {
		H = c
		I = A
		goto r
	}
	bi = m.G5
	if A == bi {
		H = c
		I = bi
		goto r
	}
	bj = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	ct = m.G26
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, bj+26051, b+32)
	a = m.M
	s = 0
	t = A
	u = 67
	v = c
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(bm <= 1073741823) {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	t = c
	u = C
	v = S
	goto d
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, aj, bJ, T, U, ak, V, al, bK, bL, am, bM, E, an, W int32
	var bN, F, bO, bP, bQ, G, ao, ap, H, aq, X, Y, ar, bR, I, as int32
	var r, c, at, bS, bT, bU, bV, n, bW, au, av, aw, bX, bY, bZ, J int32
	var ax, ay, az, aA, aB, aC, b0, Z, aD, b1, b2, b3, b4, aE, b5, b6 int32
	var aF, K, aG, aH, aI, aJ, j, aK, b7, aa, b8, s, aL, aM, b9, ca int32
	var cb, aN, g, cc, cd, ab, ac, aO, aP, aQ, aR, aS, t, o, aT, e int32
	var aU, aV, aW, aX, aY, aZ, ce, cf, L, a0, ad, a1, a2, a3, cg, N int32
	var ch, ci, cj, a4, f, ck, ae, O, cl, cm, cn, a5, k, P, co, cp int32
	var cq, a6, cr, cs, af, a7, a8, a9, ba, bb, bc, bd, ag, ct, h, Q int32
	var be, bf, cu, bg, bh, bi, p, ah, u, v, ai, bj, cv, bk, bl, bm int32
	var cw, bn, bo, bp, bq, br, bs, cx, cy, cz, bt, bu, q, bv, bw, bx int32
	var by, w, x, y, bz, z, A, B, bA, bB, l, d, i, bC, bD, R int32
	var bE, bF, S, bG, bH, C, D int32
	var cA int64
	_, _, _ = bQ, bW, bZ
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64611
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	au = n + 7019
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto M
	}
	av = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto O
	}
	aw = n + 26280
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+98397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	az = m.G1
	Fn1690(m, az+64594, 59, az+2980)
	a = m.M
	C = b
	D = 0
e:
	m.G0 = C + 96
	return D
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if R == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if S == 0 {
		C = d
		D = i
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		C = d
		D = i
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		C = d
		D = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = d
	D = i
	goto e
t:
	if B == 0 {
		l = z
		d = b
		i = A
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		l = z
		d = b
		i = A
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		l = z
		d = b
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = z
	d = b
	i = A
	goto a
c:
	bz = m.G1
	Fn1690(m, bz+64594, y, bz+2980)
	a = m.M
	z = w
	A = 0
	B = x
	goto t
u:
	if aC != 0 {
		goto Q
	}
	b0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[60])))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		l = c
		d = b
		i = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[60])))
	l = c
	d = b
	i = b2
	goto a
R:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aC = aB
		goto u
	}
	w = c
	x = aA
	y = 65
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
S:
	bS = m.G33
	if c == bS {
		goto v
	}
	bT = m.G34
	if c == bT {
		goto v
	}
	bU = m.G5
	if c != bU {
		goto R
	}
v:
	bV = m.G33
	aC = base.B2i32(c == bV)
	goto u
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto w
	case 1:
		goto T
	default:
		goto J
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	bK = m.G1
	bL = Fn1737(m, l3, l1+l2<<2, b+64, b+56, l2, T, bK+64611)
	a = m.M
	if bL < 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		W = am
		goto U
	}
	bM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[61])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = E
U:
	if l2 != 0 {
		r = W
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		r = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 64611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 99017
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+98397, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto r
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	if X != 0 {
		r = X
		goto f
	}
	bR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	r = I
	goto f
T:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	X = H
	goto w
K:
	au = n + 7679
	goto L
M:
	av = 1
	goto N
O:
	aw = n + 99017
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&16 != 0 {
		goto ab
	}
	j = c
k:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if s == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		g = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	g = s
x:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto ad
	}
	aS = b + 68
	t = g
	o = 0
	aT = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	e = Fn1717(m, t, aS, aT)
	a = m.M
	if o == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
af:
	aZ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto m
	}
	ad = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		a2 = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1
ag:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if L == 0 {
		goto z
	}
	cg = m.G1
	N = m.Env.PyObject_Str(m, r)
	a = m.M
	if N == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[66])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = m.G15
	if ci == cj {
		f = N
		goto ah
	}
	a4 = Fn1744(m, N, ch)
	a = m.M
	if a4 == 0 {
		goto b
	}
	f = a4
ah:
	ck = m.G1
	ae = 0
	O = m.Env.PyObject_Str(m, L)
	a = m.M
	if O == ae {
		q = ae
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[66])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = m.G15
	if cm == cn {
		k = O
		goto ai
	}
	a5 = Fn1744(m, O, cl)
	a = m.M
	if a5 == 0 {
		q = ae
		goto n
	}
	k = a5
ai:
	P = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = 7
	a7 = cr + cs + af
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = a8<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a8)>>(uint(bb)%32))&af | (a6<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a6)>>(uint(bb)%32))&af)
	bd = 4
	if bc < bd {
		goto aj
	}
	ag = bd
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(P+185568+ag<<2)))
	h = m.Env.PyUnicode_New(m, a7, ct)
	a = m.M
	if h == 0 {
		goto g
	}
	Q = ag >> 1
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be&32 == 0 {
		goto al
	}
	if be&64 != 0 {
		goto am
	}
	bf = 28
an:
	bg = h + bf
ao:
	bh = int32(base.Ui32(int32(2147483647)) >> (uint(Q) % 32))
	if bh < a7 {
		goto A
	}
	bi = 0
	p = bi
	ah = bi
ap:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+ah)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		bn = p
		goto aq
	}
	if bh-v < p {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ai&32 == 0 {
		goto ar
	}
	if ai&64 != 0 {
		goto as
	}
	bj = 28
at:
	bk = u + bj
au:
	if int32(uint32(ai)>>2)&7 != int32(1)<<(uint(Q)%32) {
		goto av
	}
	bl = v << (uint(Q) % 32)
	if bl == 0 {
		goto o
	}
	base.MemoryCopy(m, int32(int64(bg)+int64(p<<(uint(Q)%32))), bk, bl)
o:
	bn = v + p
aq:
	bo = ah + 4
	if bo != 20 {
		p = bn
		ah = bo
		goto ap
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = j
	A = h
	B = L
	goto t
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	K = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if K == 0 {
		w = c
		x = aF
		y = 68
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		j = K
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		j = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	goto k
E:
	w = j
	x = 0
	y = 69
	goto c
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ax
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aN = Fn1696(m, aa)
	a = m.M
	if aN == 0 {
		goto E
	}
	g = aN
	goto x
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aS = b + 64
	t = ab
	o = ac
	aT = 2
	goto ae
z:
	w = j
	x = 0
	y = 69
	goto c
b:
	w = j
	x = L
	y = 70
	goto c
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if q == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	q = k
	goto n
aj:
	ag = bc
	goto ak
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = cu
	goto ao
am:
	bf = 20
	goto an
H:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
A:
	cx = m.G1
	cy = m.G35
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+51833)
	a = m.M
	goto H
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bk = cv
	goto au
as:
	bj = 20
	goto at
av:
	bm = 0
	cw = m.Env.PyUnicode_CopyCharacters(m, h, p, u, bm, v)
	a = m.M
	if cw < bm {
		goto H
	}
	goto o
	goto o
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bz, b, G, t, aa, H, ab, I, ac, J, ad, K, ae, L, af int32
	var bA, bB, N, ag, O, ah, P, ai, Q, aj, R, ak, u, bC, bD, bE int32
	var bF, bG, al, S, am, T, bH, an, ao, U, i, j, bI, bJ, bK, bL int32
	var ap, bM, aq, ar, V, as, bN, c, bO, at, bP, bQ, au, av, bR, aw int32
	var bS, ax, bT, bU, ay, az, aA, f, bV, aB, bW, aC, bX, bY, aD, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, g, b3, aJ, b4, aK, b5, b6, aL int32
	var aM, aN, aO, b7, W, b8, n, aP, aQ, b9, ca, cb, aR, e, cc, cd int32
	var X, Y, aS, aT, aU, aV, o, aW, k, aX, h, aY, aZ, a0, a1, ce int32
	var a2, cf, a3, cg, ch, a4, a5, a6, a7, a8, a9, p, q, ba, bb, d int32
	var bc, l, v, bd, be, w, bf, bg, x, bh, bi, y, bj, bk, z, bl int32
	var bm, r, A, ci, cj, ck, B, bn, bo, C, bp, bq, D, br, bs, E int32
	var bt, bu, F, bv, bw, bx, s int32
	var by, cl, cm, cn int64
	_, _ = bE, ck
	Z = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	G = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == Z {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	bC = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, u+98397, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bx = m.G1
	Fn2297(m, bx+75382, 418, bx+2516)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	ci = m.G26
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+98397, b+32)
	a = m.M
	goto c
H:
	r = j + 2
	goto b
I:
	r = j + 3
	goto b
f:
	bM = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if at == 0 {
		goto J
	}
	bP = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, as)
	a = m.M
	au = bP
K:
	av = 0
	if av <= au {
		goto L
	}
	d = 419
a:
	bc = m.G1
	Fn2297(m, bc+75382, d, bc+2516)
	a = m.M
	l = av
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		s = l
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		s = l
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
v:
	al = (1 - l2) & 3
	if al == 0 {
		U = l2
		goto M
	}
	S = b + 96 + l2<<2
	am = al
	T = l2
N:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		r = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		S = S + 4
		am = ao
		T = an
		goto N
	}
	U = an
M:
	if uint32(l2+-2) < 3 {
		goto f
	}
	i = b + 96 + U<<2
	j = U
O:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI == 0 {
		r = j
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bJ != 0 {
		goto P
	}
	r = j + 1
	goto b
E:
	bF = m.G1
	bG = Fn2386(m, l3, aa, b+64, b+96, l2, t, bF+77850)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto v
p:
	if l2 != 5 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bA = m.G1
	bB = Fn2386(m, l3, aa, b+64, b+96, l2, t, bA+77850)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto v
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto t
P:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bK == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bL == 0 {
		goto I
	}
	ap = j + 4
	if ap != 5 {
		i = i + 16
		j = ap
		goto O
	}
	goto f
J:
	bQ = m.Env.PyObject_SetAttr(m, c, aq, as)
	a = m.M
	au = bQ
	goto K
L:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[75])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto aa
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, V)
	a = m.M
	ay = bT
ab:
	if 0 <= ay {
		goto ac
	}
	d = 420
	goto a
aa:
	bU = m.Env.PyObject_SetAttr(m, c, aw, V)
	a = m.M
	ay = bU
	goto ab
ac:
	az = 421
	aA = m.Env.PyObject_Size(m, V)
	a = m.M
	if aA == -1 {
		d = az
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if f == 0 {
		d = az
		goto a
	}
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[76])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aC == 0 {
		goto ad
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, f)
	a = m.M
	aD = bX
ae:
	if 0 <= aD {
		goto af
	}
	p = 421
	q = f
w:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		d = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
ad:
	bY = m.Env.PyObject_SetAttr(m, c, aB, f)
	a = m.M
	aD = bY
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto ag
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, ar)
	a = m.M
	aI = b1
ah:
	if 0 <= aI {
		goto ai
	}
	d = 422
	goto a
ag:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, ar)
	a = m.M
	aI = b2
	goto ah
ai:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 423
		goto a
	}
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[78])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto aj
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, g)
	a = m.M
	aL = b5
ak:
	if 0 <= aL {
		goto al
	}
	p = 423
	q = g
	goto w
aj:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, g)
	a = m.M
	aL = b6
	goto ak
al:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if n == 0 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		e = n
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
z:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G32
	if cc == cd {
		goto an
	}
	o = e
	aW = b + 68
	k = 0
	aX = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn2289(m, o, aW, aX)
	a = m.M
	if k == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if h != 0 {
		goto ap
	}
	d = 424
	goto a
am:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto aq
	}
	d = 424
	goto a
B:
	aR = Fn2300(m, W)
	a = m.M
	if aR != 0 {
		e = aR
		goto z
	}
	d = 424
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = X
	aW = b + 64
	k = Y
	aX = 2
	goto ao
ap:
	ce = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[81])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if a3 == 0 {
		goto at
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, h)
	a = m.M
	a4 = cg
au:
	if 0 <= a4 {
		goto av
	}
	p = 424
	q = h
	goto w
at:
	ch = m.Env.PyObject_SetAttr(m, c, a2, h)
	a = m.M
	a4 = ch
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		l = a7
		goto u
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	l = a9
	goto u
}
func Fn2651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, by, b, d, S, T, i, U, V, bz, L, N, W, X, Y, bA int32
	var bB, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, bC int32
	var bD, bE, g, q, bF, bG, bH, ak, al, am, D, O, bI, bJ, bK, an int32
	var ao, bL, bM, k, ap, aq, bN, ar, bO, as, bP, bQ, e, at, au, av int32
	var h, bR, aw, bS, bT, ax, bU, bV, bW, bX, ay, E, az, aA, aB, aC int32
	var aD, aE, aF, bY, P, bZ, w, aG, aH, b0, b1, b2, aI, l, b3, aJ int32
	var b4, aK, b5, b6, f, aL, aM, b7, aN, b8, aO, b9, ca, n, cb, aP int32
	var cc, aQ, cd, ce, t, aR, aS, cf, cg, Q, R, aT, aU, aV, aW, aX int32
	var u, x, aY, aZ, o, a0, a1, a2, a3, a4, a5, F, ch, a6, ci, a7 int32
	var cj, ck, a8, G, a9, ba, bb, bc, bd, r, be, bf, bg, y, v, z int32
	var bh, bi, H, I, bj, bk, c, bl, A, J, bm, bn, bo, bp, bq, br int32
	var bs, K, cl, cm, cn, bt, bu, bv, bw, bx, s int32
	var co int64
	_, _ = bE, cn
	p = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		s = p
		goto c
	}
	S = 1
	if S < l2 {
		goto G
	}
	T = S
H:
	i = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if i != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		s = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		bs = p
		goto i
	}
	s = p
c:
	m.G0 = b + 80
	return s
b:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bx = m.G1
	Fn2491(m, bx+10728, 514, bx+843)
	a = m.M
	s = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 99017
	cl = m.G26
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, K+98397, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto c
I:
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto m
	}
	if l2 == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
J:
	X = 1
	if l2 < X {
		goto L
	}
	Y = X
M:
	bA = m.G1
	bB = Fn2580(m, l3, l1+l2<<2, b+64, d, b+60, Y, L, bA+10947, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bB < 0 {
		goto N
	}
	if 0 < l2 {
		g = j
		goto e
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto O
	}
	aa = l2
	ab = Z
P:
	if j == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto P
	}
	ae = ac
O:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	af = ae + -1
Q:
	if j == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto Q
	}
	g = j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto R
	}
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+46945)
	a = m.M
	c = 515
a:
	bl = m.G1
	Fn2491(m, bl+10728, c, bl+843)
	a = m.M
	A = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		s = A
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		s = A
		goto c
	}
	bs = A
	goto i
G:
	T = l2
	goto H
m:
	if l2 < 1 {
		goto S
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = B
	goto e
L:
	Y = l2
	goto M
N:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	bC = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+98397, b)
	a = m.M
	goto b
R:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	al = b + 68
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[83])))
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	if O != bI {
		goto V
	}
	an = 24
W:
	ao = *(*int32)(unsafe.Add(a, uint32(D+an)))
	if ao == 0 {
		goto p
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, al, -2147483646, 0)
	a = m.M
	k = bL
X:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if k != 0 {
		goto Y
	}
	c = 515
	goto a
p:
	bM = m.Env.PyObject_VectorcallDict(m, D, al, int32(-2147483646), int32(0))
	a = m.M
	k = bM
	goto X
V:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bJ&8 == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+28))
	an = bK
	goto W
Y:
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto Z
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bP
aa:
	if e == 0 {
		r = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	av = 0
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h != 0 {
		goto ab
	}
	y = av
	v = e
	z = 515
g:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if y == 0 {
		c = z
		goto a
	}
	H = y
	I = z
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		c = I
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = I
	goto a
Z:
	bQ = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bQ
	goto aa
d:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bg = 515
	if e == 0 {
		c = bg
		goto a
	}
	y = 0
	v = e
	z = bg
	goto g
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aw == 0 {
		goto ad
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12836)
	a = m.M
	if bT != 0 {
		r = h
		goto d
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		E = ax
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		r = h
		goto d
	}
	bV = m.G1
	bW = m.G28
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+47128)
	a = m.M
	r = h
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[86])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[87])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, P, bZ)
	a = m.M
	if w == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	l = w
y:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aK == 0 {
		goto af
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	f = b5
ag:
	if f != 0 {
		goto ah
	}
	y = av
	v = l
	z = 516
	goto g
ad:
	ay = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if ay == 0 {
		r = h
		goto d
	}
	E = ay
	goto u
ae:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	b0 = m.G8
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	c = 516
	goto a
z:
	aI = Fn2498(m, P)
	a = m.M
	if aI != 0 {
		l = aI
		goto y
	}
	c = 516
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	b6 = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	f = b6
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	b7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aO == 0 {
		goto aj
	}
	b9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	n = b9
ak:
	if n != 0 {
		goto al
	}
	H = f
	I = 516
	goto ac
aj:
	ca = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	n = ca
	goto ak
al:
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[90])))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aQ == 0 {
		goto am
	}
	cd = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, aP)
	a = m.M
	t = cd
an:
	if t != 0 {
		goto ao
	}
	y = f
	v = n
	z = 516
	goto g
am:
	ce = m.Env.PyObject_GetAttr(m, n, aP)
	a = m.M
	t = ce
	goto an
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = m.G32
	if cf == cg {
		goto ap
	}
	aX = -2147483647
	u = 0
	x = f
	aY = b + 68
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aZ = 0
	o = Fn2482(m, x, aY, aX, aZ)
	a = m.M
	if u == aZ {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	F = 516
	if o == 0 {
		c = F
		goto a
	}
	ch = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a7 == 0 {
		goto ar
	}
	cj = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, g, a6, o)
	a = m.M
	a8 = cj
as:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 < 0 {
		goto at
	}
	if 1073741823 < G {
		goto E
	}
	a9 = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		A = ba
		goto n
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	A = bc
	goto n
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aX = 2
	u = R
	x = Q
	aY = b + 64
	goto aq
ar:
	ck = m.Env.PyObject_SetAttr(m, g, a6, o)
	a = m.M
	a8 = ck
	goto as
at:
	if 1073741823 < G {
		c = F
		goto a
	}
	bd = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = F
	goto a
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bF, b, ag, P, Q, ah, R, ai, S, aj, bG, bH, ak, bI, al int32
	var bJ, am, T, an, bK, ao, bL, ap, U, bM, z, bN, bO, bP, A, aq int32
	var ar, B, as, at, C, au, V, W, X, av, bQ, aw, bR, ax, Y, bS int32
	var ay, bT, az, n, o, aA, aB, bU, Z, bV, p, aC, k, bW, aD, aE int32
	var aF, bX, bY, bZ, D, aG, aH, E, aI, aJ, aK, aL, b0, b1, b2, aM int32
	var h, b3, b4, b5, b6, aN, b7, b8, aO, aP, c, aQ, aR, b9, aS, ca int32
	var cb, q, r, aT, aU, aa, ab, aV, aW, i, f, F, G, aX, j, aY int32
	var aZ, a0, a1, ac, H, I, a2, a3, cc, ad, cd, s, a4, a5, ce, cf int32
	var cg, a6, a7, a8, d, ch, a9, ci, ba, cj, ck, e, cl, bb, bc, cm int32
	var cn, ae, af, bd, be, bf, bg, l, bh, t, bi, bj, bk, bl, bm, bn int32
	var bo, co, J, bp, u, bq, K, br, bs, bt, bu, bv, bw, v, w, bx int32
	var by, g, L, bz, bA, N, bB, bC, O, bD, bE, x int32
	var cp, cq int64
	_, _, _ = bP, bW, bZ
	y = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	if l3 == y {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52559
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aD = k + 7019
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto M
	}
	aE = 3
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto O
	}
	aF = k + 26280
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, k+98397, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aK = m.G1
	Fn3770(m, aK+52540, 43, aK+3699)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		x = g
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		x = g
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = g
	goto c
k:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = w
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bv = m.G1
	Fn3770(m, bv+52540, bs, bv+3699)
	a = m.M
	bw = 0
	if br != 0 {
		g = bw
		goto a
	}
	v = bq
	w = bw
	goto k
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	b9 = m.G5
	if c == b9 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G32
	if ca == cb {
		goto S
	}
	i = c
	f = 0
	F = b + 80 | 4
	G = -2147483645
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aX = 0
	j = Fn3766(m, i, F, G, aX)
	a = m.M
	if f == aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j != 0 {
		goto T
	}
	J = 51
n:
	bp = m.G1
	Fn3770(m, bp+52540, J, bp+3699)
	a = m.M
	u = 0
d:
	v = c
	w = u
	goto k
A:
	aP = m.G1
	Fn3770(m, aP+52540, 49, aP+3699)
	a = m.M
	g = 0
	goto a
o:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[96])))
	b5 = m.Env.PyObject_GetOptionalAttr(m, h, b4, b+80)
	a = m.M
	if b5 != 0 {
		goto U
	}
	b6 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aN {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aN + 1
V:
	b8 = m.G5
	c = b8
	goto x
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto X
	}
	b0 = m.G8
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aL, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aM = Fn3773(m, Z)
	a = m.M
	if aM == 0 {
		goto A
	}
	h = aM
	goto o
e:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Z, bV)
	a = m.M
	if p == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		h = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	h = p
	goto o
r:
	switch l2 + -1 {
	case 0:
		V = y
		W = 0
		goto B
	case 1:
		at = y
		goto C
	case 2:
		goto Y
	default:
		goto J
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
s:
	bG = m.G1
	bH = Fn3867(m, l3, l1+l2<<2, b+80, b+64, l2, P, bG+52559)
	a = m.M
	if bH < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak != 0 {
		T = ak
		goto Z
	}
	bI = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < al {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	T = am
Z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		U = an
		goto ab
	}
	bK = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
ac:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	U = ap
ab:
	if l2 != 0 {
		n = U
		o = T
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		n = U
		o = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+98397, b+32)
	a = m.M
	goto f
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto t
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	if W != 0 {
		Y = W
		goto ah
	}
	bQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aw {
		goto ai
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aw + 1
ai:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	Y = ax
ah:
	if V != 0 {
		n = V
		o = Y
		goto e
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
aj:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	n = az
	o = Y
	goto e
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	V = at
	W = C
	goto B
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	at = B
	goto C
K:
	aD = k + 7679
	goto L
M:
	aE = 1
	goto N
O:
	aF = k + 99017
	goto P
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO != 0 {
		c = aO
		goto x
	}
	bq = 0
	K = h
	br = 1
	bs = 49
	goto v
p:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[97])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if ba == 0 {
		goto am
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = cj
an:
	cl = m.G5
	if e != 0 {
		goto ao
	}
	bq = cl
	K = d
	br = 0
	bs = 52
	goto v
ap:
	if 1073741823 < I {
		goto D
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a8 = m.G1
	Fn3770(m, a8+52540, 51, a8+3699)
	a = m.M
	u = 0
	goto d
Q:
	a3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[95])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ad, cd)
	a = m.M
	if s == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
	goto p
S:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
as:
	aa = 4
	ab = b + 80
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	f = r
	F = ab
	G = aa
	goto l
T:
	ac = 0
	H = Fn3868(m, j, ac, ac)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == ac {
		goto ap
	}
	if 1073741823 < I {
		u = H
		goto d
	}
	a2 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		u = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = H
	goto d
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto E
	}
	ce = m.G8
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a5, cf)
	a = m.M
	if cg != 0 {
		goto at
	}
	J = 52
	goto n
E:
	a6 = Fn3773(m, ad)
	a = m.M
	if a6 != 0 {
		d = a6
		goto p
	}
	J = 52
	goto n
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
am:
	ck = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = ck
	goto an
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G32
	if cm == cn {
		goto au
	}
	l = 0
	bh = b + 80 | 4
	t = e
	bi = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bj = 0
	bk = Fn3766(m, t, bh, bi, bj)
	a = m.M
	if l == bj {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	co = m.G5
	if bk != 0 {
		v = co
		w = bk
		goto k
	}
	J = 52
	goto n
au:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aw:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	l = af
	bh = b + 80
	t = ae
	bi = 4
	goto av
}
func Fn4712(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+2404 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[98])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[98]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+914436+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 99017
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+98397, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn6274(m, aq+76911, 72, aq+2582)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[103])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 80
a:
	bh = m.G1
	Fn6274(m, bh+76911, e, bh+2582)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 99017
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+98397, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 77850
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G26
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+88246, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn6379(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+77850)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G33
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G33
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G26
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+88246, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 80
	goto a
w:
	au = Fn6277(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 80
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[106])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 81
	goto y
ae:
	s = g
	t = 80
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 80
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[107])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 80
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G33
	if f == b5 {
		goto C
	}
	b6 = m.G34
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G33
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 81
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[108])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 81
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[109])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 81
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[110])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 82
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 99017
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+98397, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn6574(m, aq+74609, 22, aq+2648)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[117])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 74
a:
	bh = m.G1
	Fn6574(m, bh+74609, e, bh+2648)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 99017
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+98397, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 77850
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G26
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+88246, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn6661(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+77850)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G33
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G33
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G26
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+88246, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 74
	goto a
w:
	au = Fn6576(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 74
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[118])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 77
	goto y
ae:
	s = g
	t = 74
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 74
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[117])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[119])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 74
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G33
	if f == b5 {
		goto C
	}
	b6 = m.G34
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G33
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 77
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[120])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 77
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[121])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 77
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 78
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 46507
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 99017
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, G+98397, b+48)
	a = m.M
c:
	bX = m.G1
	Fn6677(m, bX+46484, 1, bX+1880)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + 46507
	cH = m.G26
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bU+98973, b+112)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 46507
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 99017
	cE = m.G26
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+98397, b+80)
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
	Fn6677(m, bR+46484, bQ, bR+1880)
	a = m.M
	g = 0
	goto a
r:
	if aN != 0 {
		goto L
	}
	cb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[124])))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		g = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[124])))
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
	b4 = m.G33
	if d == b4 {
		goto s
	}
	b5 = m.G34
	if d == b5 {
		goto s
	}
	b6 = m.G5
	if d != b6 {
		goto M
	}
s:
	b7 = m.G33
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
	az = Fn6715(m, Y, b+136, V, b+132)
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
	b3 = Fn6716(m, l3, b+136, b+128, l2, E)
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
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[126])))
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
	cg = m.G16
	if aT == cg {
		goto ad
	}
	ch = m.G22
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[127])))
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
	Fn6677(m, bp+46484, 7, bp+1880)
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
	Fn6677(m, bJ+46484, bG, bJ+1880)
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
	Fn6677(m, bE+46484, 6, bE+1880)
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
	cz = Fn6718(m)
	a = m.M
	if cz != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	cA = m.G1
	cB = m.G39
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+49410, b+32)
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
	ak = cr + 26280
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
	cl = m.G39
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, ck+98481, b)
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
	a3 = 26280
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	co = m.G39
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a2+49410, b+16)
	a = m.M
	am = ag
	an = a1
	goto i
aq:
	a3 = 99017
	goto ar
al:
	ct = m.G1
	o = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		ak = ct + 99017
		O = 0
		al = 1
		goto m
	}
	cu = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ak = cu + 26280
		O = o
		al = 2
		goto m
	}
	cv = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cw = Fn6717(m, cv)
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
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, am, bL, F, an, Q, ao, R, ap, bM, bN, S, aq, T, ar int32
	var G, bO, bP, bQ, bR, bS, as, U, V, at, bT, au, av, W, k, l int32
	var bU, bV, bW, bX, aw, d, w, ax, bY, bZ, ay, az, H, b0, aA, aB int32
	var aC, c, X, f, h, b1, b2, aD, b3, Y, aE, Z, aF, aa, aG, ab int32
	var aH, aI, b4, b5, b6, aJ, aK, aL, aM, aN, g, I, aO, aP, aQ, aR int32
	var b7, ac, b8, x, aS, aT, b9, ca, cb, aU, i, cc, aV, cd, aW, ce int32
	var cf, e, ad, aX, aY, cg, aZ, ch, a0, ci, cj, j, n, a1, ck, cl int32
	var ae, af, a2, a3, a4, a5, y, a6, o, a7, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, cm, cn, J, bh, bi, bj, bk, bl, bm, ag, ah, bn int32
	var bo, ai, aj, ak, al, bp, p, q, r, s, A, t, bq, br, bs, bt int32
	var bu, bv, bw, bx, B, C, by, u, v, bz, bA, K, bB, bC, L, bD int32
	var bE, D, N, co, cp, cq, O, bF, bG, P, bH, bI, bJ, E int32
	var cr int64
	_, _ = bQ, cq
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cr = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 26280
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+98397, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bJ = m.G1
	Fn7271(m, bJ+14540, 70, bJ+1091)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 14565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 26280
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+98397, b+32)
	a = m.M
	goto b
N:
	D = k + 2
	goto a
O:
	D = k + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = m.G22
	if ax == bY {
		goto P
	}
	bZ = m.G16
	if ax != bZ {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	az = 0
R:
	aC = 0
	c = w
	X = az
S:
	f = 0
	h = aC
i:
	if X != 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 != b2 {
		goto U
	}
	if aD <= h {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aE < 1073741824 {
		aa = Y
		aG = aE
		goto s
	}
	ab = Y
t:
	g = ab
	I = h + 1
V:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
W:
	aR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[130])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[131])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ac, b8)
	a = m.M
	if x == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
u:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[132])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto Y
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	e = ce
Z:
	ad = 72
	if e != 0 {
		goto aa
	}
	ag = i
	ah = 0
v:
	p = d
	q = ag
	r = ah
	s = g
	A = c
	t = ad
w:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if p == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		B = s
		C = t
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		B = s
		C = t
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		B = s
		C = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = s
	C = t
g:
	by = m.G1
	Fn7271(m, by+14540, C, by+1091)
	a = m.M
	u = 0
	v = B
y:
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = u
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		E = u
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = u
	goto d
z:
	as = (2 - l2) & 3
	if as == 0 {
		W = l2
		goto ab
	}
	U = l2
	V = b + 56 + l2<<2
	at = as
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if bT == 0 {
		D = U
		goto a
	}
	au = U + 1
	av = at + -1
	if av != 0 {
		U = au
		V = V + 4
		at = av
		goto ac
	}
	W = au
ab:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = W
	l = b + 56 + W<<2
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if bU == 0 {
		D = k
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bV != 0 {
		goto ae
	}
	D = k + 1
	goto a
K:
	bR = m.G1
	bS = Fn7424(m, l3, an, b+64, b+56, l2, F, bR+14565)
	a = m.M
	if bS < 0 {
		goto b
	}
	goto z
q:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bM = m.G1
	bN = Fn7424(m, l3, an, b+64, b+56, l2, F, bM+14565)
	a = m.M
	if bN < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bX == 0 {
		goto O
	}
	aw = k + 4
	if aw != 2 {
		k = aw
		l = l + 16
		goto ad
	}
	goto e
o:
	bp = 0
	p = bp
	q = bp
	r = ai
	s = aj
	A = ak
	t = al
	goto w
Q:
	H = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if H == 0 {
		B = 0
		C = 71
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if aA != 0 {
		aC = -1
		c = H
		X = aA
		goto S
	}
	aB = 0
	ai = aB
	aj = aB
	ak = H
	al = 71
	goto o
A:
	p = d
	q = 0
	r = bn
	s = g
	A = c
	t = bo
	goto w
B:
	bn = 0
	bo = 72
	goto A
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		u = aL
		v = f
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	u = aN
	v = f
	goto y
T:
	aH = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		g = aH
		I = h
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto f
	}
	b4 = m.G37
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn7305(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto aj
	}
	ai = 0
	aj = f
	ak = c
	al = 71
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
	ab = aa
	goto t
U:
	if aD <= h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		ab = Z
		goto t
	}
	aa = Z
	aG = aF
	goto s
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
X:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aT, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn7274(m, ac)
	a = m.M
	if aU == 0 {
		goto B
	}
	i = aU
	goto u
Y:
	cf = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	e = cf
	goto Z
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[133])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto al
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	j = ci
am:
	if j != 0 {
		goto an
	}
	ag = 0
	ah = e
	goto v
al:
	cj = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	j = cj
	goto am
an:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		ag = j
		ah = e
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G32
	if ck == cl {
		goto ap
	}
	y = e
	a6 = -2147483645
	o = 0
	a7 = b + 64 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a8 = 0
	z = Fn7264(m, y, a7, a6, a8)
	a = m.M
	if o == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if z != 0 {
		goto ar
	}
	bn = 0
	bo = ad
	goto A
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	y = ae
	a6 = 4
	o = af
	a7 = b + 64
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if J == 0 {
		ai = 0
		aj = g
		ak = c
		al = ad
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		f = g
		h = I
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		f = g
		h = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = g
	h = I
	goto i
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, ad, S, T, ae, U, af, bH, bI, ag, C, ah, V int32
	var bJ, D, bK, bL, bM, E, ai, aj, F, ak, W, X, al, G, am, c int32
	var bN, an, d, bO, ao, bP, p, bQ, ap, aq, ar, bR, bS, bT, H, as int32
	var at, au, bU, h, av, bV, bW, aw, I, ax, J, bX, ay, bY, az, bZ int32
	var b0, i, aA, j, aB, aC, aD, b1, aE, b2, aF, b3, b4, k, q, aG int32
	var aH, aI, aJ, u, aK, aL, b5, b6, Y, Z, aM, aN, aO, aP, r, aQ int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, b7, aZ, b8, a0, b9, ca, e int32
	var cb, a1, cc, a2, cd, ce, f, w, a3, a4, a5, a6, cf, cg, aa, ab int32
	var a7, a8, a9, ba, bb, s, bc, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, y, z, A, bp, bq, br, L, N, O, P, bs int32
	var bt, l, n, o, bu, bv, bw, bx, by, bz, g, bA, t, Q, bB, bC int32
	var R, bD, bE, B int32
	var ch int64
	_, _, _ = bM, bQ, bT
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 73284
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	ap = p + 7019
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto M
	}
	aq = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto O
	}
	ar = p + 26280
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bR = m.G26
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+98397, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	au = m.G1
	Fn7660(m, au+73240, 947, au+1735)
	a = m.M
	B = 0
c:
	m.G0 = b + 80
	return B
q:
	av = 949
	if h == 0 {
		g = av
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[138])))
	aw = Fn7790(m, h, bW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw < 0 {
		goto Q
	}
	if 1073741823 < I {
		goto r
	}
	ax = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto R
	}
	if 1073741823 < J {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
S:
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto T
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bZ
U:
	aA = 0
	if i != 0 {
		goto V
	}
	bo = 0
W:
	y = bo
	z = 0
	A = aA
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	br = 950
	if A == 0 {
		l = y
		n = z
		o = br
		goto i
	}
	L = y
	N = z
	O = br
	P = A
X:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		l = L
		n = N
		o = O
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		l = L
		n = N
		o = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = L
	n = N
	o = O
i:
	if n == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		g = o
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		g = o
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		g = o
		goto a
	}
	by = l
	bz = o
Y:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	g = bz
a:
	bA = m.G1
	Fn7660(m, bA+73240, g, bA+1735)
	a = m.M
	t = 0
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		B = t
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		B = t
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = t
	goto c
Z:
	bU = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	h = bU
	goto q
d:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[137])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto Z
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	h = bP
	goto q
n:
	switch l2 + -1 {
	case 0:
		W = 0
		goto u
	case 1:
		goto aa
	default:
		goto J
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bH = m.G1
	bI = Fn7760(m, l3, l1+l2<<2, b+56, b+72, l2, S, bH+73284)
	a = m.M
	if bI < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		V = ag
		goto ab
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	V = C
ab:
	if l2 != 0 {
		c = V
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ != 0 {
		c = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 73284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 99017
	bK = m.G26
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+98397, b+32)
	a = m.M
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	goto o
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W != 0 {
		c = W
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto d
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	W = F
	goto u
K:
	ap = p + 7679
	goto L
M:
	aq = 1
	goto N
O:
	ar = p + 99017
	goto P
e:
	L = K
	N = 0
	O = 952
	P = c
	goto X
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		K = f
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = f
	goto e
Q:
	if 1073741823 < I {
		g = av
		goto a
	}
	bk = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 949
	if bk == 0 {
		by = h
		bz = bl
		goto Y
	}
	g = bl
	goto a
R:
	if 1073741823 < J {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
ai:
	b7 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[137])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a0 == 0 {
		goto aj
	}
	b9 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	e = b9
ak:
	if e != 0 {
		goto al
	}
	K = 0
	goto e
T:
	b0 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = b0
	goto U
V:
	j = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if j == 0 {
		aB = 0
		y = aB
		z = aB
		A = i
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[139])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto am
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = b3
an:
	if k != 0 {
		goto ao
	}
	y = 0
	z = j
	A = aA
	goto h
am:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = b4
	goto an
ao:
	q = m.Env.PyNumber_FloorDivide(m, j, k)
	a = m.M
	if q == 0 {
		y = 0
		z = j
		A = k
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	u = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if u == 0 {
		bo = q
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G32
	if b5 == b6 {
		goto ap
	}
	r = 0
	aQ = b + 60
	v = c
	aR = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = Fn7646(m, v, aQ, aR)
	a = m.M
	if r == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if aS != 0 {
		t = aS
		goto t
	}
	g = 950
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
as:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	r = Z
	aQ = b + 56
	v = Y
	aR = 2
	goto aq
aj:
	ca = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	e = ca
	goto ak
al:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[139])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto at
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	f = cd
au:
	if f == 0 {
		goto v
	}
	w = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if w == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G32
	if cf == cg {
		goto av
	}
	bb = -2147483647
	s = 0
	bc = b + 60
	x = c
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bd = Fn7646(m, x, bc, bb)
	a = m.M
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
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
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bd != 0 {
		t = bd
		goto t
	}
	g = 952
	goto a
at:
	ce = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	f = ce
	goto au
av:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bb = 2
	s = ab
	bc = b + 56
	x = aa
	goto aw
}
func Fn9761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, y, ac, L, ad, N, ae, bl, bm, O, af, P, ag int32
	var z, bn, bo, bp, bq, br, ah, Q, R, ai, bs, aj, ak, S, n, o int32
	var bt, bu, bv, bw, al, bx, by, f, p, bz, d, T, am, an, bA, bB int32
	var U, bC, bD, j, ao, bE, bF, A, ap, aq, ar, as, at, au, bG, av int32
	var bH, aw, bI, bJ, g, bK, ax, bL, ay, bM, bN, e, az, aA, aB, bO int32
	var V, bP, t, aC, aD, bQ, bR, bS, aE, aF, h, bT, aG, bU, aH, bV int32
	var bW, q, aI, aJ, aK, aL, aM, aN, bX, bY, aO, bZ, b0, i, aP, aQ int32
	var aR, b1, b2, u, b3, b4, b5, b6, v, b7, b8, aS, aT, b9, ca, cb int32
	var cc, cd, c, W, aU, ce, cf, aV, aW, aX, cg, B, X, aY, C, aZ int32
	var a0, a1, r, s, a2, a3, D, a4, E, Y, Z, a5, F, a6, aa, a7 int32
	var k, a8, a9, l, G, ba, bb, H, bc, bd, w, I, ch, ci, cj, J int32
	var be, bf, K, bg, bh, bi, x int32
	var ck int64
	_, _ = bp, cj
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto p
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 60470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 26280
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+98397, b+16)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bi = m.G1
	Fn9687(m, bi+60443, 220, bi+3170)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 60470
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 26280
	ch = m.G26
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+98397, b+48)
	a = m.M
	goto c
L:
	w = n + 2
	goto a
M:
	w = n + 3
	goto a
f:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 0
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[142])))
	d = Fn9683(m, bz, p, p, p, p)
	a = m.M
	if d == p {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		an = T
		goto O
	}
	am = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bA = m.G52
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	U = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	j = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	if j == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
Q:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	A = m.Env.PyObject_VectorcallMethod(m, bF, b+80, int32(-2147483645), j)
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A != 0 {
		goto R
	}
	F = 223
k:
	a6 = m.G1
	Fn9687(m, a6+60443, F, a6+3170)
	a = m.M
t:
	k = 0
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		l = k
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		l = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		x = l
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		x = l
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = l
	goto e
u:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto S
	}
	Q = l2
	R = b + 72 + l2<<2
	ai = ah
T:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if bs == 0 {
		w = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto T
	}
	S = aj
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = S
	o = b + 72 + S<<2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		w = n
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto V
	}
	w = n + 1
	goto a
I:
	bq = m.G1
	br = Fn9743(m, l3, ac, b+80, b+72, l2, y, bq+60470)
	a = m.M
	if br < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bl = m.G1
	bm = Fn9743(m, l3, ac, b+80, b+72, l2, y, bl+60470)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto M
	}
	al = n + 4
	if al != 2 {
		n = al
		o = o + 16
		goto U
	}
	goto f
n:
	a7 = m.G1
	Fn9687(m, a7+60443, aa, a7+3170)
	a = m.M
	goto t
v:
	if 1073741823 < Z {
		F = E
		goto k
	}
	a5 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		F = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = E
	goto k
h:
	a4 = m.G1
	Fn9687(m, a4+60443, D, a4+3170)
	a = m.M
	goto t
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		D = s
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		D = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = s
	goto h
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a1 = 226
	if e == 0 {
		D = a1
		goto h
	}
	r = e
	s = a1
	goto i
o:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[147])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto aa
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bV
ab:
	if q == 0 {
		C = h
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if e != q {
		goto ac
	}
	bX = m.G74
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Fn9754(m, bY)
	a = m.M
	aa = 227
	goto n
N:
	aF = m.G1
	Fn9687(m, aF+60443, 222, aF+3170)
	a = m.M
	l = p
	goto l
P:
	E = 223
	Y = d
	Z = an
	goto v
R:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto B
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[147])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ad
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bI
ae:
	if g != 0 {
		goto af
	}
	aa = 226
	goto n
ad:
	bJ = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bJ
	goto ae
af:
	bK = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[148])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ay == 0 {
		goto ag
	}
	bM = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	e = bM
ah:
	if e == 0 {
		C = g
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[149])))
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[150])))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, V, bP)
	a = m.M
	if t == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	h = t
	goto o
ag:
	bN = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	e = bN
	goto ah
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto D
	}
	bQ = m.G8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aD, bR)
	a = m.M
	if bS != 0 {
		goto aj
	}
	r = e
	s = 226
	goto i
D:
	aE = Fn9704(m, V)
	a = m.M
	if aE != 0 {
		h = aE
		goto o
	}
	r = e
	s = 226
	goto i
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aa:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bW
	goto ab
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	i = m.Env.PyObject_VectorcallMethod(m, b0, b+80, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i == 0 {
		aa = 228
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G23
	b2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[151])))
	if aR == b1 {
		goto al
	}
	b3 = m.G18
	if aR != b3 {
		goto am
	}
al:
	b4 = m.Env.PyDict_GetItemRef(m, i, u, b+80)
	a = m.M
	if b4 != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&4 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if v == 0 {
		goto b
	}
	b7 = m.G38
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetObject(m, b8, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = b9
F:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto ao
	}
	E = 228
	Y = i
	Z = W
	goto v
am:
	cd = m.Env.PyObject_GetItem(m, i, u)
	a = m.M
	c = cd
	goto F
b:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cc
	goto F
an:
	ca = m.G38
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetObject(m, cb, u)
	a = m.M
	goto b
ao:
	if 1073741823 < W {
		goto G
	}
	aU = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G11
	if ce != cf {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto aq
	}
	k = c
	goto g
H:
	if 1073741823 < X {
		k = B
		goto g
	}
	aY = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		k = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = B
	goto g
ap:
	aX = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aX != 0 {
		goto ar
	}
	r = c
	s = 228
	goto i
aq:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	B = c
	X = aW
	goto H
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aX
	X = cg
	goto H
}
func Fn10634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, X, bw, y, Y, J, Z, K, aa, bx, by, L, ab, N, ac int32
	var z, bz, bA, bB, bC, bD, ad, O, P, ae, bE, af, ag, Q, q, r int32
	var bF, bG, bH, bI, ah, k, c, ai, bJ, bK, d, aj, ak, bL, bM, bN int32
	var bO, al, am, an, ao, ap, aq, ar, s, bP, R, l, bQ, as, S, at int32
	var T, au, bR, n, g, h, av, aw, ax, ay, bS, bT, bU, bV, j, az int32
	var aA, o, aB, aC, bW, aD, bX, aE, bY, bZ, i, U, aF, aG, aH, aI int32
	var b0, b1, b2, b3, e, aJ, aK, aL, b4, b5, aM, A, aN, V, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, a2, B, a3, a4, a5, ce, a6, cf, cg, a7, a8, a9 int32
	var p, t, C, ba, D, bb, bc, bd, be, bf, bg, bh, bi, bj, W, u int32
	var v, bk, bl, f, E, bm, bn, F, bo, bp, w, G, ch, ci, cj, H int32
	var bq, br, I, bs, bt, bu, x int32
	var ck int64
	_, _, _ = bB, ca, cj
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	X = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	ck = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	if l3 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto u
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 79555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 26280
	bz = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+98397, b+16)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bu = m.G1
	Fn10523(m, bu+79344, 120, bu+1780)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 79555
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 26280
	ch = m.G26
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+98397, b+48)
	a = m.M
	goto c
L:
	w = q + 2
	goto b
M:
	w = q + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+72, int32(-2147483646), int32(0))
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
	if d == 0 {
		goto g
	}
	bL = m.G33
	if d == bL {
		goto x
	}
	bM = m.G34
	if d == bM {
		goto x
	}
	bN = m.G5
	if d != bN {
		goto O
	}
x:
	bO = m.G33
	am = base.B2i32(d == bO)
P:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if am != 0 {
		goto Q
	}
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto a
	}
	ar = m.G34
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = f
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		x = f
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto e
z:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto R
	}
	O = l2
	P = b + 88 + l2<<2
	ae = ad
S:
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		w = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto S
	}
	Q = af
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Q
	r = b + 88 + Q<<2
T:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		w = q
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto U
	}
	w = q + 1
	goto b
I:
	bC = m.G1
	bD = Fn10618(m, l3, Y, b+72, b+88, l2, y, bC+79555)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto z
u:
	if l2 != 2 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto f
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bx = m.G1
	by = Fn10618(m, l3, Y, b+72, b+88, l2, y, bx+79555)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	goto v
U:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto M
	}
	ah = q + 4
	if ah != 2 {
		q = ah
		r = r + 16
		goto T
	}
	goto f
k:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = u
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = u
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	if D == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bj = m.G1
	Fn10523(m, bj+79344, C, bj+1780)
	a = m.M
	W = 0
	if t == W {
		f = W
		goto a
	}
	u = W
	v = t
	goto k
g:
	a9 = m.G1
	Fn10523(m, a9+79344, 121, a9+1780)
	a = m.M
	f = 0
	goto a
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
O:
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if al < 0 {
		goto Z
	}
	am = al
	goto P
Q:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(s)+92))
	R = bP
aa:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto ab
	}
	bQ = m.G5
	if l != bQ {
		goto ac
	}
ab:
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as != 0 {
		R = as
		goto aa
	}
	S = 0
	n = S
	g = S
	h = S
ad:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto A
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	j = bS
B:
	if j == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	if aA == 0 {
		goto ae
	}
	o = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if o != 0 {
		goto af
	}
	Fn10637(m)
	a = m.M
C:
	Fn10508(m, j)
	a = m.M
	cb = m.G37
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn10629(m, s, cc)
	a = m.M
	if cd != 0 {
		goto ag
	}
	a2 = 0
	p = a2
	t = a2
	C = 125
	goto h
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
ah:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ai:
	bR = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	g = T
	h = bR
	goto ad
A:
	if aw == 0 {
		goto aj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bT != 0 {
		bU = Fn10635(m, c, k)
		a = m.M
		j = bU
		goto B
	}
aj:
	bV = Fn10636(m, c, k)
	a = m.M
	j = bV
	goto B
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+35421, b)
	a = m.M
	goto C
af:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bW = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[155])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aE == 0 {
		goto ak
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	i = bY
al:
	U = 129
	if i != 0 {
		goto am
	}
	p = 0
	t = o
	C = U
	goto h
ak:
	bZ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	i = bZ
	goto al
am:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if aH == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto E
	}
	b0 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, k)
	a = m.M
	e = b0
F:
	if e == 0 {
		p = i
		t = o
		C = U
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aM = 0
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+72, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto p
	}
	V = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aP = V
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO
ao:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if A == 0 {
		p = aM
		t = o
		C = U
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if g == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aZ = m.G33
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		u = aZ
		v = o
		goto k
	}
	a1 = m.G33
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	u = a1
	v = o
	goto k
E:
	if aG == 0 {
		goto ap
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if b1 != 0 {
		b2 = Fn10635(m, i, k)
		a = m.M
		e = b2
		goto F
	}
ap:
	b3 = Fn10636(m, i, k)
	a = m.M
	e = b3
	goto F
ag:
	B = *(*int32)(unsafe.Add(a, uint32(s)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = a3
	if B == a3 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ce = m.G34
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a6 {
		goto aq
	}
	cf = m.G34
	*(*int32)(unsafe.Add(a, uint32(cf))) = a6 + 1
aq:
	Fn10630(m, s, g, n, h)
	a = m.M
	cg = m.G34
	f = cg
	goto a
}
func Fn11156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, at, bX, G, au, T, av, U, aw, bY, bZ, V, ax, W, ay int32
	var H, b0, b1, b2, b3, b4, az, X, Y, aA, b5, aB, aC, Z, t, u int32
	var b6, b7, b8, b9, aD, aE, d, c, ca, aa, cb, w, aF, aG, cc, cd int32
	var ce, aH, p, aI, aJ, aK, cf, I, aL, cg, aM, ch, aN, ci, cj, h int32
	var ab, ac, ck, aO, cl, aP, cm, cn, q, aQ, aR, aS, ad, aT, aU, aV int32
	var aW, aX, aY, aZ, co, a0, J, K, cp, cq, cr, a1, e, cs, L, ct int32
	var cu, cv, a2, i, a3, cw, cx, a4, x, cy, cz, a5, a6, a7, a8, a9 int32
	var y, ba, bb, bc, bd, be, cA, cB, z, bf, bg, v, bh, bi, cC, bj int32
	var cD, bk, cE, cF, j, ae, af, cG, bl, cH, bm, cI, cJ, r, bn, bo int32
	var bp, bq, br, bs, bt, cK, bu, cL, bv, cM, cN, k, ag, N, cO, bw int32
	var cP, bx, cQ, cR, s, O, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, l, n, bK, A, B, C, D, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, bL, as, bM, f, g, bN, bO, o, P, bP, bQ, E int32
	var Q, cS, cT, cU, R, bR, bS, S, bT, bU, bV, F int32
	var cV int64
	_, _ = b2, cU
	bW = m.G0
	b = bW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto l
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 26280
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98397, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bV = m.G1
	Fn10864(m, bV+73329, 576, bV+1359)
	a = m.M
	F = 0
g:
	m.G0 = b + 96
	return F
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 26280
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, Q+98397, b+32)
	a = m.M
	goto e
G:
	E = t + 2
	goto c
H:
	E = t + 3
	goto c
h:
	aE = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[159])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[160])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, aa, cb)
	a = m.M
	if w == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
n:
	aI = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if aI != -1 {
		goto J
	}
	aQ = p
	aR = 0
	aS = 577
K:
	ad = 0
	am = ad
	an = aQ
	ao = ad
	ap = ad
	aq = aR
	ar = aS
o:
	Fn10823(m, an)
	a = m.M
	Fn10823(m, am)
	a = m.M
	Fn10823(m, ao)
	a = m.M
	Fn10823(m, aq)
	a = m.M
	Fn10823(m, ap)
	a = m.M
	bL = m.G1
	Fn10864(m, bL+73329, ar, bL+1359)
	a = m.M
	as = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == as {
		o = as
		goto i
	}
	f = as
	g = bM
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		o = f
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		o = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = o
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		F = o
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		F = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = o
	goto g
p:
	az = (2 - l2) & 3
	if az == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 64 + l2<<2
	aA = az
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b5 == 0 {
		E = X
		goto c
	}
	aB = X + 1
	aC = aA + -1
	if aC != 0 {
		X = aB
		Y = Y + 4
		aA = aC
		goto M
	}
	Z = aB
L:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = Z
	u = b + 64 + Z<<2
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 == 0 {
		E = t
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b7 != 0 {
		goto O
	}
	E = t + 1
	goto c
D:
	b3 = m.G1
	b4 = Fn11049(m, l3, au, b+80, b+64, l2, G, b3+73563)
	a = m.M
	if b4 < 0 {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bY = m.G1
	bZ = Fn11049(m, l3, au, b+80, b+64, l2, G, bY+73563)
	a = m.M
	if bZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto m
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b8 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b9 == 0 {
		goto H
	}
	aD = t + 4
	if aD != 2 {
		t = aD
		u = u + 16
		goto N
	}
	goto h
k:
	am = ah
	an = 0
	ao = ai
	ap = aj
	aq = ak
	ar = al
	goto o
d:
	ah = 0
	ai = A
	aj = B
	ak = C
	al = D
	goto k
a:
	bK = 0
	A = bK
	B = bK
	C = l
	D = n
	goto d
q:
	l = 0
	n = 577
	goto a
I:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto T
	}
	cc = m.G8
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aG, cd)
	a = m.M
	if ce == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aH = Fn10871(m, aa)
	a = m.M
	if aH == 0 {
		goto q
	}
	p = aH
	goto n
U:
	aT = 0
	aU = Fn11070(m, h, q)
	a = m.M
	if aT <= aU {
		goto V
	}
	aV = 0
	am = q
	an = h
	ao = aV
	ap = aV
	aq = aT
	ar = ab
	goto o
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aI != 0 {
		goto W
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[161])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
X:
	if c != 0 {
		f = I
		g = c
		goto b
	}
	o = I
	goto i
W:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[162])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	h = ci
Z:
	ab = 579
	ac = 0
	if h == ac {
		l = ac
		n = ab
		goto a
	}
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[162])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto aa
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	q = cm
ab:
	if q != 0 {
		goto U
	}
	aQ = h
	aR = ac
	aS = ab
	goto K
Y:
	cj = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	h = cj
	goto Z
aa:
	cn = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	q = cn
	goto ab
V:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aU == 0 {
		goto ac
	}
	co = m.G1
	a0 = 581
	J = 0
	K = m.Env.PyObject_Str(m, c)
	a = m.M
	if K == J {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[163])))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = m.G15
	if cq == cr {
		e = K
		goto ad
	}
	a1 = Fn11050(m, K, cp)
	a = m.M
	if a1 == 0 {
		goto u
	}
	e = a1
ad:
	cs = m.G1
	L = m.Env.PyObject_Str(m, d)
	a = m.M
	if L == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[163])))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = m.G15
	if cu == cv {
		i = L
		goto ae
	}
	a2 = Fn11050(m, L, ct)
	a = m.M
	if a2 == 0 {
		goto v
	}
	i = a2
ae:
	a3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	x = 580
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	y = Fn11093(m, b+80, 4, cy+cz+33, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if y == 0 {
		A = e
		B = J
		C = i
		D = x
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cA = m.G26
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn10857(m, cB, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		l = be
		n = x
		goto a
	}
	v = 0
	Fn10898(m, z, v, v, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		l = v
		n = x
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		l = v
		n = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	n = x
	goto a
u:
	bJ = 0
	A = bJ
	B = J
	C = bJ
	D = a0
	goto d
v:
	A = e
	B = J
	C = 0
	D = a0
	goto d
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[166])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto af
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cE
ag:
	ae = 582
	af = 0
	if j == af {
		l = af
		n = ae
		goto a
	}
	cG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[166])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bm == 0 {
		goto ah
	}
	cI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	r = cI
ai:
	if r != 0 {
		goto aj
	}
	bn = 0
	ah = j
	ai = bn
	aj = bn
	ak = af
	al = ae
	goto k
af:
	cF = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cF
	goto ag
ah:
	cJ = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	r = cJ
	goto ai
aj:
	bo = 0
	bp = Fn11070(m, j, r)
	a = m.M
	if bp < bo {
		bF = j
		bG = r
		bH = bo
		bI = ae
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bp == 0 {
		goto ak
	}
	cK = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[166])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bv == 0 {
		goto al
	}
	cM = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = cM
am:
	ag = 583
	N = 0
	if k == N {
		l = N
		n = ag
		goto a
	}
	cO = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[166])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bx == 0 {
		goto an
	}
	cQ = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	s = cQ
ao:
	if s != 0 {
		goto ap
	}
	A = 0
	B = k
	C = N
	D = ag
	goto d
z:
	ah = bF
	ai = 0
	aj = bG
	ak = bH
	al = bI
	goto k
ak:
	bC = m.G34
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		f = bC
		g = c
		goto b
	}
	bE = m.G34
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	f = bE
	g = c
	goto b
al:
	cN = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = cN
	goto am
an:
	cR = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	s = cR
	goto ao
ap:
	O = Fn11157(m, k, s)
	a = m.M
	if O == 0 {
		bF = s
		bG = k
		bH = N
		bI = ag
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		f = O
		g = c
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		f = O
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	g = c
	goto b
}
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cA = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 55731
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 99017
	bF = m.G26
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, K+98397, c)
	a = m.M
c:
	at = m.G1
	Fn10864(m, at+55675, 1320, at+1359)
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
	Fn10823(m, f)
	a = m.M
	Fn10823(m, g)
	a = m.M
	bp = m.G1
	Fn10864(m, bp+55675, h, bp+1359)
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
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[170])))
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
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[168])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[169])))
	if aj < 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bD != 12 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169]))) = al
	z = *(*int32)(unsafe.Add(a, uint32(ak+985892+al<<2)+uint32(_consts[179])))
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
	bz = Fn11049(m, l3, l1+l2<<2, c+64, c+76, l2, U, by+55731)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 55731
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 99017
	bA = m.G26
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, H+98397, c+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[171])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	if aD < 1 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 20 {
		goto o
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[173]))) = aF
	x = *(*int32)(unsafe.Add(a, uint32(aE+985892+aF<<2)+uint32(_consts[180])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	l = Fn11068(m, bW, bV+5985, bX, r, bY, bZ, b0)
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
	b4 = m.G39
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetString(m, b5, b3+51096)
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
	b7 = Fn10880(m, l, b6, c+64)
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
	b8 = m.G33
	if d == b8 {
		goto s
	}
	b9 = m.G34
	if d == b9 {
		goto s
	}
	ca = m.G5
	if d != ca {
		goto P
	}
s:
	cb = m.G33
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[170])))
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
	Fn10864(m, aQ+33417, O, aQ+1359)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[181])))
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
	R = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[182])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[183])))
	if a6 < 1 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ck != 20 {
		goto w
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[183]))) = a8
	y = *(*int32)(unsafe.Add(a, uint32(a7+985892+a8<<2)+uint32(_consts[184])))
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
	co = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	n = Fn11068(m, co, cn+5986, cp, s, cq, cr, cs)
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
		cw = m.G39
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		m.Env.PyErr_SetString(m, cx, cv+51096)
		a = m.M
		e = b
		f = aa
		g = n
		h = P
		goto a
	}
	cy = m.G5
	cz = Fn10880(m, n, cy, c+64)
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
	Fn10864(m, bj+33417, S, bj+1359)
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
func Fn11297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bJ, b, bK, Y, Z, ap, bL, bM, l, P, bN, bO, bP, Q, aq int32
	var e, bQ, ar, bR, as, bS, R, bT, bU, bV, at, au, bW, n, bX, bY int32
	var f, aa, av, aw, bZ, ax, ay, b0, b1, b2, az, b3, aA, b4, B, aB int32
	var aC, aD, aE, aF, aG, b5, ab, b6, C, aH, aI, b7, b8, b9, aJ, c int32
	var ca, aK, cb, aL, cc, cd, o, ac, ad, aM, ce, cf, v, aN, aO, cg int32
	var ch, D, aP, aQ, ci, cj, ae, af, aR, aS, aT, aU, w, aV, E, aW int32
	var j, aX, aY, aZ, a0, a1, a2, a3, ck, ag, cl, F, a4, a5, cm, cn int32
	var co, a6, d, cp, a7, cq, a8, cr, cs, p, ah, a9, x, ba, bb, ct int32
	var cu, G, bc, bd, cv, cw, ai, aj, be, bf, bg, bh, y, H, bi, bj int32
	var ak, bk, bl, bm, bn, bo, bp, bq, S, al, am, an, br, z, I, J int32
	var K, L, bs, bt, N, T, U, V, W, bu, bv, bw, q, A, r, s int32
	var t, bx, by, bz, bA, g, h, i, bB, bC, bD, bE, k, bF, u, X int32
	var bG, bH, bI, O int32
	var cx int64
	var cy float64
	_, _ = bP, bV
	ao = 0
	bJ = m.G0
	b = bJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ao {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto b
	}
	if Y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 42313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 99017
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, R+98397, b)
	a = m.M
b:
	bI = m.G1
	Fn10864(m, bI+42291, 2178, bI+1359)
	a = m.M
	O = 0
d:
	m.G0 = b + 64
	return O
p:
	if n != 0 {
		goto M
	}
	k = 2188
a:
	bF = m.G1
	Fn10864(m, bF+42291, k, bF+1359)
	a = m.M
	u = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		O = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		O = u
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	O = u
	goto d
N:
	bW = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	n = bW
	goto p
O:
	if l == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	n = bS
	goto p
n:
	if l2 != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	e = Q
	goto g
o:
	bL = m.G1
	bM = Fn11049(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bL+42313)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		e = l
		goto g
	}
	if l != 0 {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 42313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, P+98397, b+32)
	a = m.M
	goto b
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto o
M:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[186])))
	f = m.Env.PyNumber_Rshift(m, n, bY)
	a = m.M
	if f != 0 {
		goto R
	}
	aa = 0
	z = n
	I = aa
	J = aa
	K = aa
	L = 2188
h:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if I == 0 {
		g = J
		h = K
		i = L
		goto c
	}
	N = I
	T = 0
	U = J
	V = K
	W = L
r:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	bw = 0
	if T == bw {
		g = U
		h = V
		i = W
		goto c
	}
	q = bw
	A = T
	r = U
	s = V
	t = W
i:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if q == 0 {
		g = r
		h = s
		i = t
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		g = r
		h = s
		i = t
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		g = r
		h = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = r
	h = s
	i = t
c:
	if g == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		k = i
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		k = i
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		k = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bZ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[187])))
	if f != ax {
		goto S
	}
	B = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if B == 0 {
		goto T
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		u = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	u = aF
	goto f
k:
	br = 0
	N = al
	T = br
	U = br
	V = am
	W = an
	goto r
S:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G11
	if ay != b0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&-6 != 8 {
		B = 1
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = base.B2i32(b4 != 536936448)
	goto e
U:
	b2 = m.G12
	if ay == b2 {
		cy = *(*float64)(unsafe.Add(a, uint32(f)+8))
		B = base.F64_ne(cy, float64(5.36936448e+08))
		goto e
	}
	az = 0
	b3 = m.Env.PyObject_RichCompare(m, f, ax, int32(3))
	a = m.M
	aA = Fn11078(m, b3)
	a = m.M
	if az <= aA {
		B = aA
		goto e
	}
	al = f
	am = az
	an = 2188
	goto k
T:
	aG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[159])))
	ab = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ab, b6)
	a = m.M
	if C == 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	c = C
w:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[166])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aL == 0 {
		goto W
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	o = cc
X:
	ac = 2190
	ad = 0
	if o != 0 {
		goto Y
	}
	aM = 0
	q = aM
	A = c
	r = aM
	s = ad
	t = ac
	goto i
V:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b7 = m.G8
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aI, b8)
	a = m.M
	if b9 != 0 {
		goto Z
	}
	k = 2190
	goto a
x:
	aJ = Fn10871(m, ab)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto w
	}
	k = 2190
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cd = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	o = cd
	goto X
Y:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[189])))
	v = m.Env.PyNumber_Rshift(m, o, cf)
	a = m.M
	if v == 0 {
		q = o
		A = c
		r = 0
		s = ad
		t = ac
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[190])))
	D = Fn11296(m, v, ch)
	a = m.M
	if D == 0 {
		q = 0
		A = c
		r = v
		s = ad
		t = ac
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G32
	if ci == cj {
		goto aa
	}
	w = 0
	aV = b + 60
	E = c
	aW = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = Fn10857(m, E, aV, aW)
	a = m.M
	if w == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if j != 0 {
		goto ac
	}
	k = 2190
	goto a
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = af
	aV = b + 56
	E = ae
	aW = 2
	goto ab
ac:
	a3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[188])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if F == 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		d = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a4 + 1
	d = F
D:
	cp = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[166])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a8 == 0 {
		goto ag
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = cr
ah:
	ah = 2191
	a9 = 0
	if p != 0 {
		goto ai
	}
	z = d
	I = j
	J = a9
	K = 0
	L = ah
	goto h
E:
	al = j
	am = 0
	an = 2191
	goto k
af:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aj
	}
	cm = m.G8
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a5, cn)
	a = m.M
	if co == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a6 = Fn10871(m, ag)
	a = m.M
	if a6 == 0 {
		goto E
	}
	d = a6
	goto D
ag:
	cs = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = cs
	goto ah
ai:
	x = m.Env.PyNumber_Invert(m, p)
	a = m.M
	if x == 0 {
		z = d
		I = j
		J = p
		K = 0
		L = ah
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[190])))
	G = Fn11296(m, x, cu)
	a = m.M
	if G == 0 {
		z = d
		I = j
		J = a9
		K = x
		L = ah
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G32
	if cv == cw {
		goto ak
	}
	y = 0
	H = d
	bi = b + 60
	bj = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	ak = Fn10857(m, H, bi, bj)
	a = m.M
	if y == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	bq = 0
	if ak != 0 {
		goto am
	}
	al = j
	am = bq
	an = 2191
	goto k
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	y = aj
	H = ai
	bi = b + 56
	bj = 2
	goto al
am:
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		N = j
		T = ak
		U = 0
		V = bq
		W = 2190
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	u = S
	goto f
}
func Fn11316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, bR, b, bS, af, ag, aB, bT, bU, o, J, bV, bW, bX, K, aC int32
	var g, bY, s, bZ, b0, L, b1, b2, b3, aD, aE, ah, b4, b5, b6, b7 int32
	var aF, h, b8, b9, ca, cb, cc, ai, aG, aH, aI, aJ, cd, aK, ce, d int32
	var cf, N, cg, aL, ch, ci, aj, cj, ck, cl, ak, aM, t, cm, cn, O int32
	var al, co, aN, cp, am, cq, u, aO, aP, cr, cs, ct, aQ, k, cu, an int32
	var aR, P, cv, cw, cx, aS, i, aT, aU, cy, aV, ao, Q, cz, cA, cB int32
	var aW, l, aX, cC, cD, aY, cE, cF, ap, aZ, a0, a1, a2, v, a3, a4 int32
	var a5, a6, cG, cH, w, a7, a8, a9, aq, ba, bb, bc, bd, be, bf, R int32
	var ar, as, at, c, x, bg, bh, bi, cI, cJ, y, z, bj, bk, au, av int32
	var bl, bm, f, S, j, T, aw, cK, cL, p, bn, U, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, cM, ax, bx, cN, cO, cP, cQ, cR, cS, by, bz int32
	var bA, ay, bB, A, V, W, X, Y, bC, bD, Z, aa, ab, ac, bE, bF int32
	var B, C, D, E, F, G, bG, bH, H, ad, bI, az, q, r, bJ, bK int32
	var bL, bM, e, bN, n, ae, bO, bP, bQ, I int32
	var cT int64
	_, _, _ = bX, b3, cS
	aA = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bS = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	if l3 == aA {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 79888
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 99017
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, L+98397, b+16)
	a = m.M
b:
	bQ = m.G1
	Fn10864(m, bQ+79861, 2425, bQ+1359)
	a = m.M
	I = 0
d:
	m.G0 = b + 96
	return I
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = n
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		I = n
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bP
	if bP != 0 {
		I = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = n
	goto d
a:
	bN = m.G1
	Fn10864(m, bN+79861, e, bN+1359)
	a = m.M
	n = 0
	goto c
s:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	e = bL
	goto a
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		n = r
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
f:
	bI = m.G1
	Fn10864(m, bI+79861, ad, bI+1359)
	a = m.M
	az = 0
	if H == az {
		n = az
		goto c
	}
	q = H
	r = az
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		H = E
		ad = G
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		H = E
		ad = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	ad = G
	goto f
g:
	if C == 0 {
		H = B
		ad = D
		goto f
	}
	E = B
	F = C
	G = D
	goto j
t:
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		B = Z
		C = aa
		D = ac
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		B = Z
		C = aa
		D = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	B = Z
	C = aa
	D = ac
	goto g
k:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if X == 0 {
		B = V
		C = W
		D = Y
		goto g
	}
	Z = V
	aa = W
	ab = X
	ac = Y
	goto t
P:
	ay = 0
	bB = 2429
	if f == ay {
		Z = c
		aa = ay
		ab = j
		ac = bB
		goto t
	}
	A = f
	V = c
	W = ay
	X = j
	Y = bB
	goto k
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cP = m.G1
	cQ = m.G3
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+88282, b)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		e = aK
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = 2427
	if bz == 0 {
		bL = bA
		bM = d
		goto s
	}
	e = bA
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	if x == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G32
	if cI == cJ {
		goto R
	}
	f = 0
	S = b + 84
	j = c
	T = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aw = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[194])))
	if p == 0 {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
S:
	U = m.Env.PyObject_Vectorcall(m, j, S, T, p)
	a = m.M
	if f == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if U != 0 {
		goto T
	}
	bu = m.G1
	Fn10864(m, bu+79861, 2429, bu+1359)
	a = m.M
	q = c
	r = 0
	goto e
o:
	Fn10823(m, at)
	a = m.M
	Fn10823(m, as)
	a = m.M
	Fn10823(m, ar)
	a = m.M
	if R == 0 {
		goto v
	}
	c = R
	goto w
A:
	bf = 0
	R = ak
	ar = be
	as = bf
	at = bf
	goto o
B:
	be = 0
	goto A
U:
	aN = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[195])))
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cp, am, cq)
	a = m.M
	if u == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		k = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	k = u
C:
	cu = m.G1
	an = 0
	aR = 2431
	P = m.Env.PyObject_Repr(m, k)
	a = m.M
	if P == an {
		E = an
		F = k
		G = aR
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[163])))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cx = m.G15
	if cw == cx {
		i = P
		goto W
	}
	aS = Fn11050(m, P, cv)
	a = m.M
	if aS == 0 {
		E = an
		F = k
		G = aR
		goto j
	}
	i = aS
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cy = m.G1
	aV = 2431
	ao = 0
	Q = m.Env.PyObject_Repr(m, g)
	a = m.M
	if Q == ao {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[163])))
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cB = m.G15
	if cA == cB {
		l = Q
		goto X
	}
	aW = Fn11050(m, Q, cz)
	a = m.M
	if aW == 0 {
		goto E
	}
	l = aW
X:
	aX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a0 = 31
	a1 = 2
	a2 = 7
	v = Fn11093(m, b+80, 4, cE+cF+ap, aZ<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aZ)>>(uint(a1)%32))&a2|(aY<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2))
	a = m.M
	if v != 0 {
		goto Y
	}
	A = i
	V = ao
	W = l
	X = 0
	Y = aV
	goto k
h:
	aJ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	aK = 2427
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[199])))
	d = Fn10851(m, ce, b+80, 1)
	a = m.M
	if d == 0 {
		e = aK
		goto a
	}
	cf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[198])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto Z
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	aj = ch
aa:
	if aj != 0 {
		c = aj
		goto w
	}
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_ExceptionMatches(m, ck)
	a = m.M
	if cl == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ak = 0
	aM = m.Env.PyModule_GetName(m, d)
	a = m.M
	if aM == ak {
		goto B
	}
	t = m.Env.PyUnicode_FromString(m, aM)
	a = m.M
	if t == 0 {
		goto B
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[200])))
	O = m.Env.PyUnicode_Concat(m, t, cn)
	a = m.M
	if O == 0 {
		be = t
		goto A
	}
	al = m.Env.PyUnicode_Concat(m, O, N)
	a = m.M
	if al != 0 {
		goto ab
	}
	R = ak
	ar = t
	as = O
	at = 0
	goto o
F:
	if aI == 0 {
		goto U
	}
	goto h
i:
	aF = 2426
	h = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if h == 0 {
		e = aF
		goto a
	}
	b8 = m.G33
	if h == b8 {
		goto G
	}
	b9 = m.G34
	if h == b9 {
		goto G
	}
	ca = m.G5
	if h != ca {
		goto ac
	}
G:
	cb = m.G33
	ai = base.B2i32(h == cb)
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto H
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if ai < 0 {
		e = aF
		goto a
	}
	aI = ai
	goto F
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = m.G12
	if ah == b4 {
		goto i
	}
	b5 = m.G11
	if ah != b5 {
		goto af
	}
	if g == s {
		goto h
	}
	goto i
ag:
	if o == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[192])))
	bZ = m.G5
	if s != bZ {
		goto ae
	}
	b0 = m.G5
	if g != b0 {
		goto i
	}
	goto h
q:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	g = K
	goto p
r:
	bT = m.G1
	bU = Fn11049(m, l3, l1+l2<<2, b+80, b+68, l2, af, bT+79888)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU < 0 {
		goto ag
	}
	if l2 != 0 {
		g = o
		goto p
	}
	if o != 0 {
		g = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 79888
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 99017
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+98397, b+48)
	a = m.M
	goto b
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto r
af:
	b6 = m.G15
	if ah != b6 {
		goto i
	}
	if g == s {
		goto h
	}
	b7 = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	aI = base.B2i32(b7 != 0)
	goto F
ac:
	cc = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ai = cc
	goto ad
Z:
	ci = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	aj = ci
	goto aa
ab:
	co = m.Env.PyImport_GetModule(m, al)
	a = m.M
	R = co
	ar = t
	as = O
	at = al
	goto o
V:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto I
	}
	cr = m.G8
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aP, cs)
	a = m.M
	if ct != 0 {
		goto aj
	}
	e = 2431
	goto a
I:
	aQ = Fn10871(m, am)
	a = m.M
	if aQ != 0 {
		k = aQ
		goto C
	}
	e = 2431
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
E:
	bd = 0
	A = i
	V = ao
	W = bd
	X = bd
	Y = aV
	goto k
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn10857(m, cH, b+76, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	a9 = 2431
	if w == 0 {
		e = a9
		goto a
	}
	aq = 0
	Fn10898(m, w, aq, aq, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	bc = 2431
	if bb != 0 {
		e = bc
		goto a
	}
	bL = bc
	bM = w
	goto s
R:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bj + 1
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
al:
	au = 2
	av = b + 80
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = z
	S = av
	j = y
	T = au
	goto m
T:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	cM = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[201])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bx {
		q = c
		r = ax
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[201])))
	q = c
	r = cO
	goto e
}
func Fn11775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cl = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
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
	bR = Fn11735(m, l3, l1+l2<<2, b+64, b+96, av, R, bQ+13319)
	a = m.M
	if bR < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		u = aw
		goto S
	}
	bS = m.G34
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto T
	}
	bT = m.G34
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
T:
	ay = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	u = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		v = az
		goto U
	}
	bU = m.G34
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aA {
		goto V
	}
	bV = m.G34
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA + 1
V:
	aB = m.G34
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 13319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 26280
	ci = m.G26
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, K+98397, b+32)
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
	Fn11639(m, bM+13312, 181, bM+3007)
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
	Fn11639(m, br+13312, bq, br+3007)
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
	Fn11639(m, bo+13312, E, bo+3007)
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
	cg = m.G32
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
	D = Fn11643(m, r, bf, be)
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
	Fn11639(m, a9+13312, a6, a9+3007)
	a = m.M
	if ah != 0 {
		ak = ah
		goto x
	}
	goto p
h:
	i = Fn11767(m, af, -1, 1)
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
	Fn11639(m, aW+13312, 183, aW+3007)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 13319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 26280
	b6 = m.G26
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, z+98397, b)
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
	b1 = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto at
	}
	b2 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
at:
	aN = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ae = aN
as:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	b3 = m.G34
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto au
	}
	b4 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
au:
	aP = m.G34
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
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[205])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[206])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[207])))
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
	cc = m.G8
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a4, cd)
	a = m.M
	if ce != 0 {
		goto aA
	}
	E = 187
	goto f
E:
	a5 = Fn11659(m, ag)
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
func Fn11798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, Z, bA, I, J, aa, K, ab, bB, bC, ac, bD, ad, bE, ae int32
	var L, bF, z, bG, bH, bI, A, af, ag, B, ah, N, O, ai, bJ, aj int32
	var bK, ak, c, bL, al, bM, bN, bO, bP, k, bQ, am, an, ao, bR, bS int32
	var bT, C, ap, aq, ar, as, at, au, bU, P, bV, p, av, aw, bW, bX int32
	var bY, ax, i, ay, D, az, aA, bZ, Q, b0, q, aB, aC, b1, b2, b3 int32
	var aD, aE, aF, d, aG, b4, R, b5, r, aH, aI, b6, b7, b8, aJ, g int32
	var b9, ca, S, T, aK, aL, aM, aN, s, l, aO, aP, t, aQ, aR, aS int32
	var aT, cb, cc, U, V, aU, aV, aW, aX, n, u, aY, aZ, E, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, j, a8, cd, W, ce, v, a9, ba, cf, cg int32
	var ch, bb, h, ci, cj, X, Y, bc, bd, be, bf, o, bg, w, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, e, f, bs, x, F, bt, bu int32
	var G, bv, bw, H, bx, by, y int32
	var ck int64
	_, _, _ = bI, bQ, bT
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	ck = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63202
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 7019
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto O
	}
	an = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto Q
	}
	ao = k + 26280
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bR = m.G26
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+98397, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	ar = m.G1
	Fn11639(m, ar+63195, 609, ar+3007)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
r:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		y = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		y = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	y = x
	goto c
a:
	bs = m.G1
	Fn11639(m, bs+63195, e, bs+3007)
	a = m.M
	x = 0
	F = f
	goto r
t:
	if at != 0 {
		goto S
	}
	j = c
d:
	a8 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[206])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[213])))
	ce = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cd, W, ce)
	a = m.M
	if v == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		h = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	h = v
u:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = m.G32
	if ci == cj {
		goto U
	}
	o = 0
	bg = b + 68
	w = h
	bh = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bi = Fn11643(m, w, bg, bh)
	a = m.M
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
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if bi == 0 {
		goto j
	}
	x = bi
	F = j
	goto r
W:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= as {
		at = as
		goto t
	}
	e = 621
	f = c
	goto a
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
X:
	bM = m.G33
	if c == bM {
		goto w
	}
	bN = m.G34
	if c == bN {
		goto w
	}
	bO = m.G5
	if c != bO {
		goto W
	}
w:
	bP = m.G33
	at = base.B2i32(c == bP)
	goto t
o:
	switch l2 + -1 {
	case 0:
		N = 0
		goto x
	case 1:
		goto Y
	default:
		goto L
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	bB = m.G1
	bC = Fn11735(m, l3, l1+l2<<2, b+64, b+56, l2, I, bB+63202)
	a = m.M
	if bC < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac != 0 {
		L = ac
		goto Z
	}
	bD = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ad {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ad + 1
aa:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	L = ae
Z:
	if l2 != 0 {
		c = L
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bF != 0 {
		c = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 63202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 99017
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+98397, b+32)
	a = m.M
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto p
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto q
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		c = N
		goto e
	}
	bJ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aj {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj + 1
ae:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	c = ak
	goto e
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	N = B
	goto x
M:
	am = k + 7679
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 99017
	goto R
j:
	e = 624
	f = j
	goto a
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bq
	f = c
	goto a
k:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn <= 1073741823 {
		goto ag
	}
	e = 623
	f = c
	goto a
S:
	au = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[206])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[210])))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, P, bV)
	a = m.M
	if p == 0 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		i = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	i = p
z:
	ay = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay == -1 {
		goto ai
	}
	if 1073741823 < D {
		goto A
	}
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if ay == 0 {
		goto aj
	}
	j = c
	goto d
ah:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto B
	}
	bW = m.G8
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aw, bX)
	a = m.M
	if bY != 0 {
		goto ak
	}
	e = 621
	f = c
	goto a
B:
	ax = Fn11659(m, P)
	a = m.M
	if ax != 0 {
		i = ax
		goto z
	}
	e = 621
	f = c
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
l:
	aG = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[206])))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[212])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b4, R, b5)
	a = m.M
	if r == 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G32
	if b9 == ca {
		goto am
	}
	s = g
	l = 0
	aO = b + 68
	aP = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	t = Fn11643(m, s, aO, aP)
	a = m.M
	if l == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if t == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G32
	if cb == cc {
		goto ao
	}
	n = 0
	u = d
	aY = b + 68
	aZ = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	E = Fn11643(m, u, aY, aZ)
	a = m.M
	if n == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if E != 0 {
		goto aq
	}
	e = 623
	f = c
	goto a
ai:
	if D <= 1073741823 {
		goto ar
	}
	e = 621
	f = c
	goto a
aj:
	aA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[211])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Q, b0)
	a = m.M
	if q == 0 {
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		d = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	d = q
	goto l
as:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto G
	}
	b1 = m.G8
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aC, b2)
	a = m.M
	if b3 != 0 {
		goto at
	}
	e = 623
	f = c
	goto a
G:
	aD = Fn11659(m, Q)
	a = m.M
	if aD != 0 {
		d = aD
		goto l
	}
	e = 623
	f = c
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ar:
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 621
	if aE == 0 {
		bq = aF
		br = i
		goto y
	}
	e = aF
	f = c
	goto a
al:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto au
	}
	b6 = m.G8
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aI, b7)
	a = m.M
	if b8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aJ = Fn11659(m, R)
	a = m.M
	if aJ == 0 {
		goto k
	}
	g = aJ
	goto C
am:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aw:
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
	s = S
	l = T
	aO = b + 64
	aP = 2
	goto an
ao:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	n = V
	u = U
	aY = b + 64
	aZ = 2
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		j = E
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		j = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	goto d
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto az
	}
	cf = m.G8
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, ba, cg)
	a = m.M
	if ch == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bb = Fn11659(m, W)
	a = m.M
	if bb == 0 {
		goto j
	}
	h = bb
	goto u
U:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
aA:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + 1
aB:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	o = Y
	bg = b + 64
	w = X
	bh = 3
	goto V
ag:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	bp = 623
	if bo != 0 {
		e = bp
		f = c
		goto a
	}
	bq = bp
	br = d
	goto y
}
