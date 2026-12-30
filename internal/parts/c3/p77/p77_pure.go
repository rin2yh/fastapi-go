//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p76"
	"unsafe"
)

func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ci, b, ax, I, ay, aa, az, ab, aA, ac, aB, cj, ck, ad, aC int32
	var ae, aD, af, aE, J, cl, cm, cn, co, cp, aF, aG, ag, ah, cq, ai int32
	var aj, o, p, cr, cs, ct, cu, aH, cv, aI, ak, s, al, cw, aJ, cx int32
	var cy, n, cz, cA, cB, cC, aK, cD, cE, aL, am, aM, aN, cF, cG, aO int32
	var cH, aP, cI, cJ, t, cK, cL, aQ, cM, aR, cN, u, cO, aS, cP, an int32
	var cQ, v, aT, aU, cR, cS, cT, cU, cV, aV, e, cW, aW, cX, aX, cY int32
	var cZ, h, K, aY, c0, c1, ao, ap, aZ, a0, a1, a2, a3, w, q, a4 int32
	var f, a5, a6, a7, a8, c2, L, c3, c4, c5, c6, a9, ba, bb, bc, bd int32
	var c7, aq, c8, x, be, bf, c9, da, db, dc, dd, bg, i, de, bh, df int32
	var bi, dg, dh, j, di, bj, bk, dj, dk, ar, as, bl, bm, bn, bo, bp int32
	var r, y, bq, g, br, bs, bt, bu, dl, dm, dn, do, dp, bv, bw, bx int32
	var by, dq, dr, ds, N, k, dt, bz, du, bA, dv, dw, l, O, bB, dx int32
	var dy, at, au, bC, bD, bE, bF, bG, av, z, bH, A, bI, bJ, dz, bK int32
	var bL, dA, bM, bN, bO, bP, P, bQ, dB, bR, bS, bT, dC, bU, bV, bW int32
	var dD, bX, bY, bZ, Q, R, S, b0, b1, B, C, D, c, d, b2, E int32
	var F, b3, b4, T, b5, b6, U, b7, b8, V, b9, ca, G, W, dE, dF int32
	var dG, X, cb, cc, Y, cd, ce, Z, cf, cg, ch, H int32
	var dH, dI int64
	_, _ = cn, dG
	aw = 0
	ci = m.G0
	b = ci - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aw {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto p
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 24789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, J+88888, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	ch = m.G1
	Fn1227(m, ch+24766, 169, ch+1069)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 24789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 18628
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, W+88888, b+32)
	a = m.M
	goto d
S:
	G = p + 2
	goto b
T:
	G = p + 3
	goto b
U:
	G = l2 + ah
	goto b
g:
	cv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aJ == 0 {
		goto V
	}
	cx = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, al, aI)
	a = m.M
	n = cx
W:
	if n != 0 {
		goto X
	}
	c = 0
	d = 170
a:
	b2 = m.G1
	Fn1227(m, b2+24766, d, b2+1069)
	a = m.M
	E = c
	F = 0
Y:
	if E == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		H = F
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		H = F
		goto f
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = F
	goto f
s:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		aj = l2
		goto Z
	}
	ag = b + 80 + l2<<2
	ah = 0
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cq == 0 {
		goto U
	}
	ai = ah + 1
	if aG^ai != 3 {
		ag = ag + 4
		ah = ai
		goto aa
	}
	aj = l2 + ai
Z:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + aj<<2
	p = aj
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if cr == 0 {
		G = p
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cs != 0 {
		goto ac
	}
	G = p + 1
	goto b
P:
	co = m.G1
	cp = Fn1354(m, l3, ay, b+64, b+80, l2, I, co+24789)
	a = m.M
	if cp < 0 {
		goto d
	}
	goto s
p:
	if l2 != 3 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cj = m.G1
	ck = Fn1354(m, l3, ay, b+64, b+80, l2, I, cj+24789)
	a = m.M
	if ck < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto s
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto q
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto r
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ct == 0 {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cu == 0 {
		goto T
	}
	aH = p + 4
	if aH != 3 {
		o = o + 16
		p = aH
		goto ab
	}
	goto g
V:
	cy = m.Env.PyObject_GetAttr(m, al, aI)
	a = m.M
	n = cy
	goto W
X:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	cB = m.Env.PyObject_GetOptionalAttr(m, n, cA, b+64)
	a = m.M
	if cB != 0 {
		goto aj
	}
	cC = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aK {
		goto ak
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aK + 1
ak:
	cE = m.G5
	am = cE
al:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	cF = m.G5
	if am != cF {
		u = am
		goto h
	}
	cG = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aP == 0 {
		goto am
	}
	cI = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ak, aO)
	a = m.M
	t = cI
an:
	cK = m.G5
	if t != 0 {
		goto ao
	}
	c = cK
	d = 172
	goto a
c:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	d = D
	goto a
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		c = R
		d = S
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		c = R
		d = S
		goto a
	}
	B = Q
	C = R
	D = S
	goto c
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL != 0 {
		am = aL
		goto al
	}
	Q = n
	R = 0
	S = 170
	goto u
h:
	cO = m.G12
	if u != cO {
		goto v
	}
	aS = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	an = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, an, cQ)
	a = m.M
	if v == 0 {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		e = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
	e = v
w:
	cW = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[6])))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aX == 0 {
		goto aq
	}
	cY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, e, aW)
	a = m.M
	h = cY
ar:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto as
	}
	if 1073741823 < K {
		goto x
	}
	aY = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G28
	if c0 == c1 {
		goto at
	}
	a3 = b + 68
	w = h
	q = 0
	a4 = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn1223(m, w, a3, a4)
	a = m.M
	if q == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c2 = m.G12
	L = 174
	if f == 0 {
		c = c2
		d = L
		goto a
	}
	c3 = m.G11
	if f == c3 {
		goto z
	}
	c4 = m.G12
	if f == c4 {
		goto z
	}
	c5 = m.G5
	if f != c5 {
		goto av
	}
z:
	c6 = m.G11
	ba = base.B2i32(f == c6)
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if ba != 0 {
		goto B
	}
	bd = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c7, aq, c8)
	a = m.M
	if x == 0 {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		i = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
	i = x
C:
	de = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[7])))
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bi == 0 {
		goto ay
	}
	dg = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	j = dg
az:
	di = m.G12
	if j != 0 {
		goto aA
	}
	Q = i
	R = di
	S = 174
	goto u
am:
	cJ = m.Env.PyObject_GetAttr(m, ak, aO)
	a = m.M
	t = cJ
	goto an
ao:
	cL = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aQ {
		u = t
		goto h
	}
	cM = m.G5
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aR
	if aR != 0 {
		u = t
		goto h
	}
	cN = m.G5
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	u = t
	goto h
D:
	E = u
	F = s
	goto Y
aB:
	dD = m.G12
	if 1073741823 < O {
		c = dD
		d = N
		goto a
	}
	bX = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	bY = m.G12
	bZ = 175
	if bX != 0 {
		c = bY
		d = bZ
		goto a
	}
	B = k
	C = bY
	D = bZ
	goto c
as:
	dC = m.G12
	if K <= 1073741823 {
		goto aC
	}
	c = dC
	d = 174
	goto a
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	dB = m.G12
	if 1073741823 < bQ {
		c = dB
		d = L
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	bS = m.G12
	bT = 174
	if bR == 0 {
		B = P
		C = bS
		D = bT
		goto c
	}
	c = bS
	d = bT
	goto a
v:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + 1
	goto D
ap:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto F
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G12
	cU = m.Env.PyErr_GivenExceptionMatches(m, aU, cS)
	a = m.M
	if cU != 0 {
		goto aD
	}
	c = cT
	d = 174
	goto a
F:
	cV = m.G12
	aV = Fn1230(m, an)
	a = m.M
	if aV != 0 {
		e = aV
		goto w
	}
	c = cV
	d = 174
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aq:
	cZ = m.Env.PyObject_GetAttr(m, e, aW)
	a = m.M
	h = cZ
	goto ar
at:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a3 = b + 64
	w = ao
	q = ap
	a4 = 2
	goto au
av:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a9 < 0 {
		P = f
		goto E
	}
	ba = a9
	goto aw
B:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[8])))
	ds = m.G12
	N = 175
	k = Fn1220(m, dr)
	a = m.M
	if k == 0 {
		c = ds
		d = N
		goto a
	}
	dt = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[9])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bA == 0 {
		goto aG
	}
	dv = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, k, bz)
	a = m.M
	l = dv
aH:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto aB
	}
	if 1073741823 < O {
		goto H
	}
	bB = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dy = m.G28
	if dx == dy {
		goto aI
	}
	bG = b + 68
	av = 0
	z = l
	bH = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	A = Fn1223(m, z, bG, bH)
	a = m.M
	Fn1203(m, av)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dz = m.G12
	if A == 0 {
		c = dz
		d = N
		goto a
	}
	bK = 0
	Fn1264(m, A, bK, bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	dA = m.G12
	if 1073741823 < bL {
		c = dA
		d = N
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	bN = m.G12
	bO = 175
	if bM == 0 {
		B = A
		C = bN
		D = bO
		goto c
	}
	c = bN
	d = bO
	goto a
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aK
	}
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.G12
	dc = m.Env.PyErr_GivenExceptionMatches(m, bf, da)
	a = m.M
	if dc == 0 {
		c = db
		d = L
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	dd = m.G12
	bg = Fn1230(m, aq)
	a = m.M
	if bg == 0 {
		c = dd
		d = L
		goto a
	}
	i = bg
	goto C
ay:
	dh = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	j = dh
	goto az
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G28
	if dj == dk {
		goto aL
	}
	bp = b + 68
	r = 0
	y = j
	bq = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	g = Fn1223(m, y, bp, bq)
	a = m.M
	if r == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	dl = m.G12
	if g != 0 {
		goto aN
	}
	c = dl
	d = 174
	goto a
aL:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bl + 1
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bp = b + 64
	r = as
	y = ar
	bq = 2
	goto aM
aN:
	dm = m.G11
	if g == dm {
		goto M
	}
	dn = m.G12
	if g == dn {
		goto M
	}
	do = m.G5
	if g != do {
		goto aQ
	}
M:
	dp = m.G11
	bw = base.B2i32(g == dp)
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if bw == 0 {
		goto v
	}
	goto B
aQ:
	bv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bv < 0 {
		P = g
		goto E
	}
	bw = bv
	goto aR
aG:
	dw = m.Env.PyObject_GetAttr(m, k, bz)
	a = m.M
	l = dw
	goto aH
aI:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bD + 1
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bG = b + 64
	av = au
	z = at
	bH = 1
	goto aJ
aC:
	bU = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	bV = m.G12
	bW = 174
	if bU == 0 {
		B = e
		C = bV
		D = bW
		goto c
	}
	c = bV
	d = bW
	goto a
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, r, ct, al, am, aE, an, aF, ao, cu, cv, aG, cw, aH, cx int32
	var aI, s, aJ, cy, aK, cz, aL, t, aM, cA, aN, cB, aO, u, aP, cC int32
	var aQ, cD, aR, v, aS, cE, aT, cF, aU, w, aV, cG, aW, cH, aX, x int32
	var cI, ap, cJ, aY, L, N, O, aq, aZ, ar, a0, cK, p, cL, a1, a2 int32
	var cM, a3, cN, cO, a4, as, cP, cQ, a5, P, cR, cS, cT, a6, cU, at int32
	var cV, y, a7, a8, cW, cX, cY, a9, e, cZ, ba, c0, bb, c1, c2, f int32
	var bc, bd, c3, c4, au, av, be, bf, bg, bh, g, c, bi, bj, c5, c6 int32
	var aw, c7, c8, i, bk, Q, bl, bm, bn, bo, bp, bq, br, bs, R, bt int32
	var bu, c9, da, ax, db, dc, bv, dd, de, ay, df, dg, j, dh, di, z int32
	var A, B, C, D, E, F, G, H, bw, dj, az, dk, I, bx, by, dl int32
	var dm, dn, bz, h, do, dp, aA, aB, bA, bB, bC, bD, k, q, bE, bF int32
	var bG, dq, l, bH, bI, bJ, bK, bL, bM, bN, bO, aC, aD, S, bP, bQ int32
	var n, o, bR, bS, d, bT, J, T, bU, bV, U, bW, bX, V, bY, bZ int32
	var W, b0, b1, X, b2, b3, Y, b4, b5, Z, b6, b7, aa, b8, b9, ca int32
	var ab, dr, ds, dt, ac, cb, cc, ad, cd, ce, ae, cf, cg, af, ch, ci int32
	var ag, cj, ck, ah, cl, cm, ai, cn, co, aj, cp, cq, cr, K int32
	var ak, du, dv, dw, dx int64
	_, _ = cT, dt
	cs = m.G0
	b = cs - 144
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	du = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 61101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 18628
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, P+88888, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	cr = m.G1
	Fn1783(m, cr+61075, 1431, cr+2303)
	a = m.M
	K = 0
e:
	m.G0 = b + 144
	return K
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 61101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 18628
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ab+88888, b+32)
	a = m.M
	goto f
A:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		K = J
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		K = J
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		K = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = J
	goto e
a:
	bT = m.G1
	Fn1783(m, bT+61075, d, bT+2303)
	a = m.M
	J = 0
	goto A
b:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		d = o
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = o
	goto a
B:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	if aC == 0 {
		d = aD
		goto a
	}
	n = aC
	o = aD
	goto b
c:
	bw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[16])))
	dk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dj, az, dk)
	a = m.M
	if I == 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		h = I
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bx + 1
	h = I
D:
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = m.G28
	if do == dp {
		goto U
	}
	k = 0
	q = h
	bE = H
	bF = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	bG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	l = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[18])))
	if l == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
X:
	bI = m.Env.PyObject_Vectorcall(m, q, bE, bF, l)
	a = m.M
	if k == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if bI != 0 {
		J = bI
		goto A
	}
	d = 1476
	goto a
G:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	if 1073741823 < ax {
		goto Y
	}
	dc = m.G5
	bv = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	ay = bv
Z:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	if 1073741823 < ay {
		goto aa
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ay + 1
aa:
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = j
	A = j
	B = j
	C = j
	D = j
	E = j
	F = di
	G = dh
	H = b + 96 | 4
	goto c
H:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ax = da
	goto G
ab:
	a6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	cV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cU, at, cV)
	a = m.M
	if y == 0 {
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		e = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	e = y
I:
	cZ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[20])))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bb == 0 {
		goto ad
	}
	c1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	f = c1
ae:
	if f != 0 {
		goto af
	}
	aC = 0
	aD = 1470
	S = e
	goto B
w:
	if l2 != 2 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	cK = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(cK)))
	if p < 1073741824 {
		goto ai
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
aj:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	as = cM
ak:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	if 1073741823 < as {
		goto H
	}
	cQ = m.G5
	a5 = as + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a5
	ax = a5
	goto G
x:
	ao = 0
	cu = m.G1
	cv = Fn1888(m, l3, l1+l2<<2, b+96, ao, b+64, l2, al, cu+61101, ao)
	a = m.M
	if cv < ao {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		s = aG
		goto al
	}
	cw = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aH {
		goto am
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	s = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ != 0 {
		t = aJ
		goto an
	}
	cy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aK {
		goto ao
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	t = aL
an:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aM != 0 {
		u = aM
		goto ap
	}
	cA = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aN {
		goto aq
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN + 1
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	u = aO
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP != 0 {
		v = aP
		goto ar
	}
	cC = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aQ {
		goto as
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aQ + 1
as:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	v = aR
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS != 0 {
		w = aS
		goto at
	}
	cE = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aT {
		goto au
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aT + 1
au:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	w = aU
at:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV != 0 {
		x = aV
		goto av
	}
	cG = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aW {
		goto aw
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aW + 1
aw:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	x = aX
av:
	if 1 < uint32(l2) {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cI == 0 {
		ca = l2
		goto z
	}
	ap = l2 + 1
	if ap == 2 {
		goto J
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+64+ap<<2)))
	if cJ == 0 {
		ca = ap
		goto z
	}
J:
	aY = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = b + 96 | 4
	if t != aY {
		goto ab
	}
	z = aY
	A = s
	B = u
	C = v
	D = w
	E = x
	F = L
	G = N
	H = O
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto x
R:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto y
az:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	if p < 1073741822 {
		goto aA
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	goto H
ai:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if p != 1073741823 {
		goto az
	}
	goto aj
aA:
	cO = m.G5
	a4 = p + 3
	*(*int32)(unsafe.Add(a, uint32(cO))) = a4
	as = a4
	goto ak
ac:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto K
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a8, cX)
	a = m.M
	if cY != 0 {
		goto aB
	}
	d = 1470
	goto a
K:
	a9 = Fn1799(m, at)
	a = m.M
	if a9 != 0 {
		e = a9
		goto I
	}
	d = 1470
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ad:
	c2 = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	f = c2
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G28
	if c3 == c4 {
		goto aC
	}
	g = f
	c = 0
	bi = b + 96 | 4
	bj = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	c5 = m.G44
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	aw = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	i = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	if i == 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bk + 1
aF:
	Q = m.Env.PyObject_Vectorcall(m, g, bi, bj, i)
	a = m.M
	if c == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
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
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if Q != 0 {
		goto aG
	}
	d = 1470
	goto a
aC:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = be + 1
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto O
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	g = au
	c = av
	bi = b + 96
	bj = 3
	goto aD
aE:
	R = 1470
	if c == 0 {
		n = g
		o = R
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		n = g
		o = R
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		n = g
		o = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	o = R
	goto b
aG:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		z = t
		A = s
		B = u
		C = v
		D = w
		E = x
		F = L
		G = N
		H = O
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		z = t
		A = s
		B = u
		C = v
		D = w
		E = x
		F = L
		G = N
		H = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = t
	A = s
	B = u
	C = v
	D = w
	E = x
	F = L
	G = N
	H = O
	goto c
Y:
	dd = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ay = de
	goto Z
T:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, by, dm)
	a = m.M
	if dn != 0 {
		goto aJ
	}
	d = 1476
	goto a
P:
	bz = Fn1799(m, az)
	a = m.M
	if bz != 0 {
		h = bz
		goto D
	}
	d = 1476
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
U:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aK:
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	k = aB
	q = aA
	bE = b + 96
	bF = 1
	goto V
W:
	aC = k
	aD = 1476
	S = q
	goto B
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cC, b, ab, ac, ad, aF, ae, aG, af, aH, ag, aI, ah, aJ, cD int32
	var cE, aK, cF, aL, cG, aM, C, aN, cH, aO, cI, aP, D, aQ, cJ, aR int32
	var cK, aS, E, cL, ai, cM, aj, F, aT, aU, G, aV, aW, aX, H, aY int32
	var ak, al, am, an, aZ, ao, a0, cN, a1, cO, a2, ap, cP, a3, cQ, a4 int32
	var aq, cR, a5, cS, a6, t, cT, a7, a8, cU, cV, cW, o, p, i, cX int32
	var a9, cY, ar, cZ, ba, c0, c1, d, bb, c2, c3, u, c4, c5, j, bc int32
	var bd, be, bf, bg, bh, c6, bi, bj, as, bk, bl, c7, at, c8, v, bm int32
	var bn, c9, da, db, bo, e, dc, dd, au, av, bp, bq, br, bs, w, bt int32
	var q, bu, de, df, bv, c, bw, bx, by, bz, bA, bB, dg, dh, bC, bD int32
	var bE, bF, bG, di, dj, x, y, bH, bI, aw, ax, bJ, bK, I, f, k int32
	var J, bL, K, bM, bN, bO, bP, bQ, bR, bS, dk, dl, z, A, bT, bU int32
	var ay, az, bV, bW, L, l, N, g, aA, O, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, aB, b8, b9, ca, cb, cc, aC, cd, r, n, dm int32
	var P, aD, aE, ce, h, Q, cf, cg, R, ch, ci, S, cj, ck, T, cl int32
	var cm, U, cn, co, cp, V, dn, do, dp, W, cq, cr, X, cs, ct, Y int32
	var cu, cv, Z, cw, cx, aa, cy, cz, cA, B int32
	var cB, dq, dr, ds int64
	_, _, _ = cT, cW, dp
	s = 0
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	ab = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == s {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto h
	}
	if ac == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 38193
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	cT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	a7 = t + 4318
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto W
	}
	a8 = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, t+88888, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	cA = m.G1
	Fn2215(m, cA+38155, 681, cA+741)
	a = m.M
	B = 0
f:
	m.G0 = b + 128
	return B
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 38193
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 18628
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, V+88888, b+32)
	a = m.M
	goto h
c:
	cX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27])))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if ba == 0 {
		goto Y
	}
	c0 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ar, a9)
	a = m.M
	d = c0
Z:
	if d == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
aa:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[28])))
	u = m.Env.PyNumber_Add(m, c3, cY)
	a = m.M
	if u == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if j == 0 {
		goto a
	}
	c6 = m.G5
	if j != c6 {
		goto ac
	}
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		h = bi
		goto g
	}
	as = m.G5
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	P = as
	aD = as
	aE = bk
ad:
	if 1073741823 < aE {
		h = P
		goto g
	}
	ce = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce
	if ce != 0 {
		h = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	h = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		B = h
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		B = h
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = h
	goto f
x:
	aj = 0
	switch l2 + -2 {
	case 0:
		ak = s
		al = aj
		am = aj
		goto H
	case 1:
		aW = aj
		aX = s
		goto I
	case 2:
		aU = s
		goto J
	case 3:
		goto ae
	default:
		goto T
	}
y:
	cD = m.G1
	cE = Fn2322(m, l3, l1+l2<<2, b+64, b+96, l2, ac, cD+38193)
	a = m.M
	if cE < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		C = aK
		goto af
	}
	cF = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aL {
		goto ag
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aL + 1
ag:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	C = aM
af:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		D = aN
		goto ah
	}
	cH = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aO {
		goto ai
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	D = aP
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		E = aQ
		goto aj
	}
	cJ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aR {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aR + 1
ak:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	E = aS
aj:
	if 1 < uint32(l2) {
		o = E
		p = C
		i = D
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cp = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		o = E
		p = C
		i = D
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+ai<<2)))
	if cM == 0 {
		cp = ai
		goto D
	}
	o = E
	p = C
	i = D
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto A
C:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto B
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto C
H:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if al != 0 {
		ap = al
		goto as
	}
	cN = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a1 {
		goto at
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a1 + 1
at:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	ap = a2
as:
	if am != 0 {
		aq = am
		goto au
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
av:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	aq = a4
au:
	if ak != 0 {
		o = ak
		p = ap
		i = aq
		goto c
	}
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aw
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	o = a6
	p = ap
	i = aq
	goto c
I:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ak = aX
	al = H
	am = aW
	goto H
J:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	aW = G
	aX = aU
	goto I
ae:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	aU = F
	goto J
U:
	a7 = t + 5029
	goto V
W:
	a8 = 2
	goto X
Y:
	c1 = m.Env.PyObject_GetAttr(m, ar, a9)
	a = m.M
	d = c1
	goto Z
b:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	P = r
	aD = n
	aE = dm
	goto ad
q:
	cd = m.G1
	Fn2215(m, cd+38155, aC, cd+741)
	a = m.M
	r = 0
	n = c
	goto b
r:
	cc = m.G1
	Fn2215(m, cc+38155, 697, cc+741)
	a = m.M
	r = 0
	n = j
	goto b
a:
	cb = m.G1
	Fn2215(m, cb+38155, 694, cb+741)
	a = m.M
	h = 0
	goto g
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto a
	}
	aB = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		b9 = aB
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
aA:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ac:
	bl = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c7, at, c8)
	a = m.M
	if v == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		e = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
	e = v
K:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G28
	if dc == dd {
		goto aC
	}
	w = e
	bt = b + 68
	q = 0
	bu = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	bv = 0
	c = Fn2205(m, w, bt, bu, bv)
	a = m.M
	if q == bv {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if c == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dg = m.G5
	if p == dg {
		goto aE
	}
	dh = m.G5
	if i == dh {
		goto N
	}
	bC = Fn2397(m, i, o)
	a = m.M
	if 0 <= bC {
		goto aF
	}
	aC = 701
	goto q
aB:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bn, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn2218(m, at)
	a = m.M
	if bo == 0 {
		goto r
	}
	e = bo
	goto K
aC:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aI:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	w = au
	bt = b + 64
	q = av
	bu = 3
	goto aD
d:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		r = b4
		n = c
		goto b
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	r = b6
	n = c
	goto b
P:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto d
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G28
	if dk == dl {
		goto aK
	}
	L = b + 68
	l = c
	N = -2147483648
	g = 0
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = Fn2205(m, l, L, N, aA)
	a = m.M
	if g == aA {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if O != 0 {
		goto aL
	}
	aC = 705
	goto q
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aM:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G28
	if di == dj {
		goto aN
	}
	I = b + 64 | 4
	f = 0
	k = c
	J = -2147483645
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bL = 0
	K = Fn2205(m, k, I, J, bL)
	a = m.M
	if f == bL {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if K != 0 {
		goto aO
	}
	aC = 703
	goto q
aF:
	if bC == 0 {
		goto N
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = bD
		n = c
		goto b
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = bF
	n = c
	goto b
aN:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bH + 1
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + 1
aQ:
	aw = 4
	ax = b + 64
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = ax
	f = y
	k = x
	J = aw
	goto v
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR == 0 {
		b3 = K
		goto P
	}
	goto d
aK:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bT + 1
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bU + 1
aS:
	ay = 1
	az = b + 64
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = az
	l = z
	N = ay
	g = A
	goto t
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto d
	}
	b3 = O
	goto P
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aP, cE, av, aw, aQ, ax, aR, cF, cG, aS, cH, aT, cI, aU int32
	var ay, cJ, W, cK, cL, cM, X, aV, aW, Y, aX, az, aA, aY, cN, aZ int32
	var cO, a0, w, a1, aB, cP, aC, cQ, B, a2, cR, x, cS, a3, a4, a5 int32
	var cT, cU, cV, Z, a6, a7, a8, a9, ba, cW, cX, cY, aD, cZ, aE, C int32
	var bb, c0, c1, bc, c2, aF, c3, D, bd, be, c4, c5, c6, bf, e, c7 int32
	var c8, aa, n, bg, bh, bi, bj, c9, bk, aG, da, bl, bm, o, bn, E int32
	var F, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, aH, by, db, ac int32
	var dc, i, dd, de, c, G, bz, bA, bB, df, dg, H, I, bC, bD, aI int32
	var aJ, bE, bF, p, j, ad, ae, y, bG, bH, bI, bJ, bK, dh, di, J int32
	var K, bL, bM, aK, aL, bN, bO, k, q, af, ag, bP, d, bQ, bR, bS int32
	var bT, bU, dj, aM, dk, L, bV, bW, dl, dm, dn, bX, bY, bZ, f, b0 int32
	var g, do, dp, aN, aO, b1, b2, b3, b4, l, r, b5, b6, dq, s, b7 int32
	var ah, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, dr, ds, ci, cj, ck int32
	var cl, N, ai, aj, ak, al, am, cm, cn, an, ao, ap, aq, ar, co, cp int32
	var as, O, P, Q, cq, cr, z, A, cs, R, S, T, U, ct, cu, t int32
	var u, v, cv, cw, cx, cy, h, at, cz, cA, au, cB, cC, V int32
	var dt int64
	_, _, _ = cM, cS, cV
	cD = m.G0
	b = cD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	dt = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto i
	}
	if av == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 39289
	cS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a3 = x + 4318
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 1 {
		goto aa
	}
	a4 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if l2 < 1 {
		goto ac
	}
	a5 = x + 18628
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, x+88888, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	a8 = m.G1
	Fn2629(m, a8+39282, 153, a8+2013)
	a = m.M
	V = 0
e:
	m.G0 = b + 80
	return V
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		V = h
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		V = h
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		V = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	V = h
	goto e
f:
	if v == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if u == 0 {
		h = t
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		h = t
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		h = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto b
m:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		t = R
		u = T
		v = U
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		t = R
		u = T
		v = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	t = R
	u = T
	v = U
	goto f
c:
	cs = m.G1
	Fn2629(m, cs+39282, z, cs+2013)
	a = m.M
	R = 0
	S = c
	T = A
	U = y
	goto m
ae:
	z = 160
	A = d
	goto c
g:
	cq = m.G1
	Fn2629(m, cq+39282, as, cq+2013)
	a = m.M
	cr = 0
	if O != 0 {
		R = cr
		S = O
		T = P
		U = Q
		goto m
	}
	t = cr
	u = P
	v = Q
	goto f
C:
	co = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < co {
		as = an
		O = ao
		P = aq
		Q = ar
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cp
	if cp != 0 {
		as = an
		O = ao
		P = aq
		Q = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	as = an
	O = ao
	P = aq
	Q = ar
	goto g
n:
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if ak == 0 {
		as = ai
		O = aj
		P = al
		Q = am
		goto g
	}
	an = ai
	ao = aj
	ap = ak
	aq = al
	ar = am
	goto C
o:
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G28
	if do == dp {
		goto af
	}
	l = 0
	r = g
	b5 = b + 64 | 4
	b6 = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	dq = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[39])))
	if s == 0 {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b7 + 1
ai:
	ah = m.Env.PyObject_Vectorcall(m, r, b5, b6, s)
	a = m.M
	if l == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if ah != 0 {
		goto aj
	}
	z = 159
	A = d
	goto c
a:
	b0 = m.G1
	Fn2629(m, b0+39282, f, b0+2013)
	a = m.M
	h = 0
	goto b
q:
	by = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	ac = 156
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[38])))
	i = Fn2626(m, dc, b+64, 1)
	a = m.M
	if i == 0 {
		f = ac
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[37])))
	c = Fn2627(m, i, de)
	a = m.M
	if c == 0 {
		goto ak
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
al:
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = m.G28
	if df == dg {
		goto am
	}
	p = c
	j = 0
	ad = b + 68
	ae = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	y = Fn2635(m, p, ad, ae)
	a = m.M
	if j == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if y != 0 {
		goto an
	}
	z = 157
	A = 0
	goto c
u:
	bc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	aF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aF, c3)
	a = m.M
	if D == 0 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	e = D
I:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = m.G28
	if c7 != c8 {
		goto ap
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
ar:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[39])))
	if bk == 0 {
		goto as
	}
	bm = b + 64
	o = bk
	bn = 2
	E = aa
	F = n
at:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
au:
	bp = m.Env.PyObject_Vectorcall(m, E, bm, bn, o)
	a = m.M
	if F == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if bp != 0 {
		h = bp
		goto b
	}
	f = 155
	goto a
M:
	if 1073741823 < aE {
		goto N
	}
	bb = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c0 = m.G5
	if C == c0 {
		goto q
	}
	goto u
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto O
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, ba, cX)
	a = m.M
	if cY != 0 {
		goto aw
	}
	f = 154
	goto a
ax:
	a9 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	aE = a9
	C = B
	goto M
h:
	a1 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[35])))
	aC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[36])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aC, cQ)
	a = m.M
	if B == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2 < 1073741824 {
		goto ax
	}
	cR = m.G5
	if B != cR {
		goto u
	}
	goto q
z:
	switch l2 + -1 {
	case 0:
		az = 0
		goto P
	case 1:
		goto ay
	default:
		goto X
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
A:
	cF = m.G1
	cG = Fn2685(m, l3, l1+l2<<2, b+64, b+56, l2, av, cF+39289)
	a = m.M
	if cG < 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS != 0 {
		ay = aS
		goto az
	}
	cH = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aT {
		goto aA
	}
	cI = m.G12
	*(*int32)(unsafe.Add(a, uint32(cI))) = aT + 1
aA:
	aU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ay = aU
az:
	if l2 != 0 {
		w = ay
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cJ != 0 {
		w = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 39289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 89434
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, W+88888, b+32)
	a = m.M
	goto i
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	goto A
W:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto B
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	if az != 0 {
		w = az
		goto h
	}
	cN = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aZ {
		goto aE
	}
	cO = m.G12
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ + 1
aE:
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	w = a0
	goto h
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	az = Y
	goto P
Y:
	a3 = x + 5029
	goto Z
aa:
	a4 = 1
	goto ab
ac:
	a5 = x + 89434
	goto ad
O:
	aD = Fn2643(m, aC)
	a = m.M
	if aD != 0 {
		goto aG
	}
	f = 154
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cZ
	C = aD
	goto M
N:
	c1 = m.G5
	if C == c1 {
		goto q
	}
	goto u
ao:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto Q
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, be, c5)
	a = m.M
	if c6 != 0 {
		goto aH
	}
	f = 155
	goto a
Q:
	bf = Fn2643(m, aF)
	a = m.M
	if bf != 0 {
		e = bf
		goto I
	}
	f = 155
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
w:
	aH = 0
	N = aa
	ai = 155
	aj = 0
	ak = aH
	al = aH
	am = aH
	goto n
aI:
	ab = 0
	N = e
	ai = 155
	aj = ab
	ak = ab
	al = ab
	am = ab
	goto n
as:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto w
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	da = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[39])))
	if bl == aG {
		goto aI
	}
	bm = b + 68
	o = bl
	bn = -2147483647
	E = e
	F = aG
	goto at
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		f = ac
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		f = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ac
	goto a
am:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
aK:
	aI = 2
	aJ = b + 64
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		p = H
		j = I
		ad = aJ
		ae = aI
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		p = H
		j = I
		ad = aJ
		ae = aI
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = H
	j = I
	ad = aJ
	ae = aI
	goto s
an:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G28
	if dh == di {
		goto aM
	}
	k = 0
	q = c
	af = b + 68
	ag = -2147483648
x:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = Fn2635(m, q, af, ag)
	a = m.M
	if k == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if d != 0 {
		goto aN
	}
	z = 158
	A = 0
	goto c
aM:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bM + 1
aP:
	aK = 1
	aL = b + 64
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		k = K
		q = J
		af = aL
		ag = aK
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		k = K
		q = J
		af = aL
		ag = aK
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = K
	q = J
	af = aL
	ag = aK
	goto x
aN:
	bU = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	dk = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aM, dk)
	a = m.M
	if L == 0 {
		goto aQ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		g = L
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bV + 1
	g = L
	goto o
aQ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto S
	}
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bW, dm)
	a = m.M
	if dn != 0 {
		goto aR
	}
	z = 159
	A = d
	goto c
S:
	bX = Fn2643(m, aM)
	a = m.M
	if bX != 0 {
		g = bX
		goto o
	}
	z = 159
	A = d
	goto c
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
af:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b1 + 1
aS:
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	l = aO
	r = aN
	b5 = b + 64
	b6 = 3
	goto ag
ah:
	cl = 159
	if l == 0 {
		an = cl
		ao = c
		ap = r
		aq = d
		ar = y
		goto C
	}
	N = l
	ai = cl
	aj = c
	ak = r
	al = d
	am = y
	goto n
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
aU:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ci = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), ch)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if ci == 0 {
		goto ae
	}
	R = ci
	S = c
	T = d
	U = y
	goto m
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cT, b, aS, am, an, aT, ao, aU, ap, aV, aq, cU, cV, aW, cW int32
	var aX, cX, aY, P, cY, ar, cZ, Q, aZ, as, at, a0, au, a1, c0, a2 int32
	var c1, a3, y, c2, a4, a5, c3, c4, c5, z, a6, n, A, a7, e, c6 int32
	var a8, c7, a9, c8, c9, f, ba, bb, da, db, bc, bd, be, R, dc, bf int32
	var av, aw, bg, dd, ax, S, T, U, bh, V, d, B, bi, o, g, h int32
	var de, df, bj, dg, ay, bk, az, bl, bm, aA, aB, bn, bo, dh, di, dj int32
	var aC, bp, bq, br, bs, bt, bu, dk, bv, dl, bw, dm, dn, bx, x, by int32
	var bz, do, bA, dp, bB, dq, dr, l, bC, bD, ds, dt, bE, bF, aD, bG int32
	var bH, bI, c, W, bJ, du, dv, bK, bL, X, bM, dw, bN, aE, bO, bP int32
	var C, dx, dy, dz, dA, aF, bQ, bR, dB, dC, dD, Y, bS, aG, bT, bU int32
	var aH, bV, D, E, bW, bX, j, bY, bZ, dE, aI, v, F, b0, dF, dG int32
	var b1, b2, b3, b4, b5, i, k, b6, b7, b8, b9, aJ, ca, p, cb, cc int32
	var dH, aK, dI, dJ, cd, ce, aL, aM, cf, cg, ch, dK, ci, cj, dL, dM int32
	var dN, Z, ck, cl, cm, cn, aa, ab, ac, ad, G, aN, aO, aP, aQ, aR int32
	var co, cp, H, I, J, K, L, cq, cr, q, r, s, t, u, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, w, cE, N, ae, cF, cG int32
	var af, cH, cI, ag, cJ, cK, cL, ah, dO, dP, dQ, ai, cM, cN, aj, cO int32
	var cP, ak, cQ, cR, cS, O int32
	var dR, dS int64
	_, _, _, _, _, _ = c2, c5, dA, dD, dN, dQ
	al = 0
	cT = m.G0
	b = cT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aS = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dS
	if l3 == al {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto j
	}
	if am == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 18628
	c2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	a4 = y + 4318
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto ad
	}
	a5 = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, y+88888, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak == 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	cS = m.G1
	Fn4649(m, cS+29680, 354, cS+1526)
	a = m.M
	O = 0
e:
	m.G0 = b + 144
	return O
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 18628
	dO = m.G13
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ah+88888, b+80)
	a = m.M
	goto j
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	A = 355
	a7 = 0
	e = m.Env.PyList_New(m, a7)
	a = m.M
	if e == a7 {
		w = A
		goto a
	}
	c6 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[44])))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a9 == 0 {
		goto af
	}
	c8 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, a8)
	a = m.M
	f = c8
ag:
	if f != 0 {
		goto ah
	}
	ba = 0
	av = ba
	aw = ba
F:
	bg = 0
	q = av
	r = 0
	s = aw
	t = bg
	u = bg
c:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if q == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		w = A
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		w = A
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		w = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = A
a:
	cE = m.G1
	Fn4649(m, cE+29680, w, cE+1526)
	a = m.M
	N = 0
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		O = N
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		O = N
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		O = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	O = N
	goto e
A:
	switch l2 + -2 {
	case 0:
		as = al
		goto H
	case 1:
		goto aj
	default:
		goto aa
	}
B:
	aq = 0
	cU = m.G1
	cV = Fn4767(m, l3, l1+l2<<2, b+112, aq, b+128, l2, am, cU+29715, aq)
	a = m.M
	if cV < aq {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != 0 {
		P = aW
		goto ak
	}
	cW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aX {
		goto al
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX + 1
al:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	P = aY
ak:
	if 1 < uint32(l2) {
		z = P
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cY == 0 {
		cL = l2
		goto E
	}
	ar = l2 + 1
	if ar == 2 {
		z = P
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+128+ar<<2)))
	if cZ == 0 {
		cL = ar
		goto E
	}
	z = P
	goto b
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	goto C
Z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	goto D
H:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	if as != 0 {
		z = as
		goto b
	}
	c0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < a2 {
		goto ar
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = a2 + 1
ar:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	z = a3
	goto b
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	as = Q
	goto H
ab:
	a4 = y + 5029
	goto ac
ad:
	a5 = 2
	goto ae
af:
	c9 = m.Env.PyObject_GetAttr(m, n, a8)
	a = m.M
	f = c9
	goto ag
f:
	bi = 0
	o = V
	g = bi
	h = bi
s:
	if B != 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de != df {
		goto au
	}
	if bj <= o {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(dg+o<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		bm = bk
		aA = ay
		goto I
	}
	aB = ay
J:
	c = aB
	W = o + 1
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G21
	if bJ == du {
		goto aw
	}
	dv = m.G20
	if bJ != dv {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK != 2 {
		C = bK
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bN = bL
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = dw
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bO <= 1073741823 {
		bU = X
		aH = aE
		bV = bO
		goto L
	}
	D = X
	E = aE
M:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		i = D
		k = E
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX == 0 {
		b3 = D
		b4 = c
		b5 = E
		goto N
	}
	i = D
	k = E
h:
	if h == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aJ = 0
	ca = Fn4853(m, i, a6)
	a = m.M
	if ca < aJ {
		goto O
	}
	if ca == 0 {
		o = W
		g = k
		h = i
		goto s
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
az:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH <= aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dI+aK<<2))) = p
	o = W
	g = k
	h = i
	goto s
P:
	if 1073741823 < ax {
		V = S
		d = T
		B = U
		goto f
	}
	bh = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		V = S
		d = T
		B = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	d = T
	B = U
	goto f
aC:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = dd
	S = -1
	T = R
	U = bf
	goto P
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = m.G20
	if bb == da {
		goto aD
	}
	db = m.G21
	if bb != db {
		goto aE
	}
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc <= 1073741823 {
		goto aF
	}
	V = 0
	d = f
	B = 0
	goto f
aE:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto aG
	}
	av = f
	aw = 0
	goto F
aF:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	be = 0
	ax = bd
	S = be
	T = f
	U = be
	goto P
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bf != 0 {
		goto aC
	}
	av = f
	aw = R
	goto F
Q:
	if I == 0 {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	q = H
	r = J
	s = d
	t = K
	u = L
	goto c
v:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	H = aN
	I = aO
	J = aP
	K = aQ
	L = aR
	goto Q
w:
	if h == 0 {
		H = aa
		I = g
		J = ab
		K = ac
		L = ad
		goto Q
	}
	G = h
	aN = aa
	aO = g
	aP = ab
	aQ = ac
	aR = ad
	goto v
S:
	aa = 0
	ab = cl
	ac = cm
	ad = cn
	goto w
i:
	ck = 0
	aa = c
	ab = ck
	ac = ck
	ad = Z
	goto w
T:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	dK = Fn4776(m)
	a = m.M
	if dK != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	ci = m.G1
	if v != 0 {
		goto aI
	}
	cj = 18628
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci + cj
	dL = m.G38
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ci+37992, b+64)
	a = m.M
aH:
	cl = v
	cm = 0
	cn = 0
	goto S
aK:
	aM = 0
	G = i
	aN = aM
	aO = k
	aP = aJ
	aQ = aM
	aR = aM
	goto v
g:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if h == 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bw == 0 {
		goto aL
	}
	dm = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, n, bv, e)
	a = m.M
	bx = dm
aM:
	x = 0
	if bx < x {
		q = x
		r = x
		s = x
		t = x
		u = x
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	do = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[45])))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bB == 0 {
		goto aN
	}
	dq = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	l = dq
aO:
	bC = 356
	if l == 0 {
		w = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bE = m.Env.PyObject_VectorcallMethod(m, dt, b+112, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto z
	}
	aD = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		bH = aD
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG
aQ:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if bE != 0 {
		N = bE
		goto ai
	}
	w = bC
	goto a
at:
	bn = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		c = bn
		W = o
		goto av
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto g
	}
	dh = m.G37
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn4684(m, bo, di)
	a = m.M
	if dj != 0 {
		goto aR
	}
	aC = 0
	cl = aC
	cm = aC
	cn = aC
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto J
au:
	if bj <= o {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto J
	}
	bm = bl
	aA = az
	goto I
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aL:
	dn = m.Env.PyObject_SetAttr(m, n, bv, e)
	a = m.M
	bx = dn
	goto aM
aN:
	dr = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	l = dr
	goto aO
N:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	i = b3
	k = b5
	goto h
ax:
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j != 0 {
		goto aS
	}
	Z = 0
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bV + 1
	D = bU
	E = aH
	goto M
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS + 1
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bT {
		D = Y
		E = aG
		goto M
	}
	bU = Y
	aH = aG
	bV = bT
	goto L
K:
	if C < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dx = m.G1
	dy = m.G38
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+88972, b+32)
	a = m.M
	Z = 0
	goto i
aw:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 2 {
		goto aT
	}
	C = bP
	goto K
aV:
	aF = 0
	if C < aF {
		Z = aF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	bQ = m.G1
	if C == 1 {
		goto aW
	}
	bR = 18628
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ + bR
	dB = m.G38
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bQ+37992, b+48)
	a = m.M
	Z = aF
	goto i
aW:
	bR = 89434
	goto aX
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	v = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v == 0 {
		cf = 0
		goto T
	}
	F = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if F == 0 {
		cf = 1
		goto T
	}
	b0 = 0
	dF = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dG = Fn4773(m, dF, 2)
	a = m.M
	if !(b0 <= dG) {
		aa = b0
		ab = v
		ac = F
		ad = j
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		i = v
		k = F
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		i = v
		k = F
		goto h
	}
	b3 = v
	b4 = j
	b5 = F
	goto N
O:
	goto aK
aB:
	dJ = m.Env.PyList_Append(m, e, p)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto Y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	aL = 0
	if dJ == aL {
		o = W
		g = k
		h = i
		goto s
	}
	G = i
	aN = p
	aO = k
	aP = aJ
	aQ = aL
	aR = aL
	goto v
aI:
	cj = 89434
	goto aJ
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cq, b, cr, ad, ae, aE, cs, ct, w, N, cu, cv, cw, O, aF int32
	var c, cx, aG, cy, aH, cz, P, cA, cB, cC, aI, aJ, cD, q, cE, aK int32
	var cF, aL, cG, cH, B, aM, aN, aO, aP, cI, cJ, Q, cK, aQ, cL, cM int32
	var d, cN, aR, cO, aS, cP, cQ, r, cR, aT, cS, aU, cT, cU, x, aV int32
	var aW, aX, aY, cV, af, cW, G, aZ, a0, cX, cY, cZ, a1, i, c0, a2 int32
	var c1, a3, c2, c3, s, c4, a4, c5, a5, c6, c7, C, a6, a7, c8, c9 int32
	var ag, ah, a8, a9, ba, bb, D, H, bc, bd, ai, be, bf, bg, bh, bi int32
	var bj, g, da, db, bk, R, bl, dc, bm, dd, de, df, aj, S, bn, bo int32
	var bp, bq, br, bs, dg, bt, dh, di, f, dj, bu, dk, bv, dl, dm, j int32
	var dn, do, bw, T, bx, dp, by, dq, dr, ds, ak, U, bz, bA, bB, bC int32
	var bD, bE, dt, bF, du, bG, dv, dw, e, dx, bH, dy, bI, dz, dA, t int32
	var bJ, al, dB, bK, dC, bL, dD, dE, E, bM, bN, dF, bO, dG, bP, dH int32
	var dI, u, am, dJ, bQ, dK, bR, dL, dM, V, bS, bT, h, dN, dO, bU int32
	var W, bV, dP, bW, dQ, dR, dS, an, X, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, ao, ap, aq, cb, ar, as, at, au, av int32
	var aw, ax, ay, az, Y, aA, aB, cc, cd, aC, k, l, n, o, p, ce int32
	var cf, I, J, y, K, cg, ch, Z, aa, ab, ci, cj, z, A, ck, cl int32
	var v, cm, F, ac, cn, co, cp, L int32
	var dT int64
	_, _ = cw, cC
	aD = 0
	cq = m.G0
	b = cq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	cr = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	if l3 == aD {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 55508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 89434
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, P+88888, b)
	a = m.M
c:
	cp = m.G1
	Fn5010(m, cp+55411, 176, cp+1176)
	a = m.M
	L = 0
e:
	m.G0 = b + 64
	return L
q:
	if q != 0 {
		goto U
	}
	v = 177
a:
	cm = m.G1
	Fn5010(m, cm+55411, v, cm+1176)
	a = m.M
	F = 0
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		L = F
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		L = F
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		L = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = F
	goto e
V:
	cD = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	q = cD
	goto q
W:
	if w == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
i:
	cx = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aH == 0 {
		goto V
	}
	cz = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	q = cz
	goto q
o:
	if l2 != 1 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	c = O
	goto i
p:
	cs = m.G1
	ct = Fn5114(m, l3, l1+l2<<2, b+56, b+52, l2, ad, cs+55508)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct < 0 {
		goto W
	}
	if l2 != 0 {
		c = w
		goto i
	}
	if w != 0 {
		c = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 55508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 89434
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+88888, b+32)
	a = m.M
	goto c
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto p
U:
	cE = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[49])))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aL == 0 {
		goto Z
	}
	cG = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, q, aK)
	a = m.M
	B = cG
aa:
	if B != 0 {
		goto ab
	}
	ar = 0
	as = q
	at = 177
s:
	au = ar
	av = as
	aw = 0
	ax = at
t:
	ay = au
	az = 0
	Y = av
	aA = aw
	aB = ax
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	aC = 0
	if ay == aC {
		I = aC
		J = az
		y = aA
		K = aB
		goto j
	}
	k = aC
	l = ay
	n = az
	o = aA
	p = aB
b:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		I = k
		J = n
		y = o
		K = p
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		I = k
		J = n
		y = o
		K = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	I = k
	J = n
	y = o
	K = p
j:
	if y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if J == 0 {
		z = I
		A = K
		goto l
	}
	Z = I
	aa = J
	ab = K
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ci {
		z = Z
		A = ab
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj
	if cj != 0 {
		z = Z
		A = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	z = Z
	A = ab
l:
	if z == 0 {
		v = A
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		v = A
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		v = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = A
	goto a
Z:
	cH = m.Env.PyObject_GetAttr(m, q, aK)
	a = m.M
	B = cH
	goto aa
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if B != cI {
		goto ae
	}
	cK = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[52])))
	if Q == 0 {
		goto af
	}
	cL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	d = cL
ag:
	if d != 0 {
		goto ah
	}
	v = 178
	goto a
m:
	cb = 0
	k = cb
	l = ao
	n = cb
	o = ap
	p = aq
	goto b
x:
	ao = d
	ap = x
	aq = 181
	goto m
y:
	k = 0
	l = d
	n = ca
	o = x
	p = 181
	goto b
z:
	k = 0
	l = d
	n = g
	o = b9
	p = 178
	goto b
A:
	k = 0
	l = j
	n = f
	o = b8
	p = 185
	goto b
B:
	k = 0
	l = e
	n = h
	o = b7
	p = 189
	goto b
d:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		F = b4
		goto r
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	F = b6
	goto r
C:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto d
ae:
	dg = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[50])))
	if Q == 0 {
		goto ai
	}
	dh = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	f = dh
aj:
	if f != 0 {
		goto ak
	}
	v = 185
	goto a
af:
	cM = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	d = cM
	goto ag
ah:
	cN = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aS == 0 {
		goto al
	}
	cP = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	r = cP
am:
	if r != 0 {
		goto an
	}
	ao = d
	ap = 0
	aq = 180
	goto m
al:
	cQ = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	r = cQ
	goto am
an:
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aU == 0 {
		goto ao
	}
	cT = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, r, aT)
	a = m.M
	x = cT
ap:
	aV = 180
	if x == 0 {
		ar = d
		as = r
		at = aV
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	aY = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[54])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[55])))
	cW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cV, af, cW)
	a = m.M
	if G == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		i = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ + 1
	i = G
E:
	c0 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a3 == 0 {
		goto ar
	}
	c2 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	s = c2
as:
	if s == 0 {
		ca = i
		goto y
	}
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[56])))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a5 == 0 {
		goto at
	}
	c6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, s, a4)
	a = m.M
	C = c6
au:
	if C != 0 {
		goto av
	}
	k = s
	l = d
	n = i
	o = x
	p = 181
	goto b
ao:
	cU = m.Env.PyObject_GetAttr(m, r, aT)
	a = m.M
	x = cU
	goto ap
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aw
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a0, cY)
	a = m.M
	if cZ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a1 = Fn5021(m, af)
	a = m.M
	if a1 == 0 {
		goto x
	}
	i = a1
	goto E
ar:
	c3 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	s = c3
	goto as
at:
	c7 = m.Env.PyObject_GetAttr(m, s, a4)
	a = m.M
	C = c7
	goto au
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G28
	if c8 == c9 {
		goto ax
	}
	D = 0
	H = i
	bc = b + 60
	bd = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	ai = Fn5017(m, H, bc, bd)
	a = m.M
	if D == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if ai != 0 {
		goto az
	}
	ca = 0
	goto y
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	D = ah
	H = ag
	bc = b + 56
	bd = 2
	goto ay
az:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		au = d
		av = ai
		aw = x
		ax = aV
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G20
	if da != db {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk <= R {
		goto J
	}
	if R <= bk>>1 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+R<<2))) = g
f:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs == 0 {
		b3 = g
		goto C
	}
	goto d
aC:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aj = 0
	S = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483646), aj)
	a = m.M
	if S == aj {
		b9 = aj
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
J:
	bm = 0
	dd = m.Env.PyList_Append(m, d, g)
	a = m.M
	if bm <= dd {
		goto f
	}
	b9 = bm
	goto z
ai:
	di = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	f = di
	goto aj
ak:
	dj = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[48])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bv == 0 {
		goto aE
	}
	dl = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	j = dl
aF:
	if j != 0 {
		goto aG
	}
	Z = 0
	aa = f
	ab = 185
	goto ad
aE:
	dm = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	j = dm
	goto aF
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G20
	if dn != do {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bw <= T {
		goto L
	}
	if T <= bw>>1 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bx + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 1
	dp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dp+T<<2))) = j
g:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dt = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[52])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bG == 0 {
		goto aJ
	}
	dv = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	e = dv
aK:
	if e != 0 {
		goto aL
	}
	v = 189
	goto a
aH:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = 0
	U = m.Env.PyObject_VectorcallMethod(m, ds, b+56, int32(-2147483646), ak)
	a = m.M
	if U == ak {
		b8 = ak
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto g
L:
	by = 0
	dq = m.Env.PyList_Append(m, f, j)
	a = m.M
	if by <= dq {
		goto g
	}
	b8 = by
	goto A
aJ:
	dw = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	e = dw
	goto aK
aL:
	dx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bI == 0 {
		goto aM
	}
	dz = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	t = dz
aN:
	bJ = 189
	al = 0
	if t == al {
		ao = e
		ap = al
		aq = bJ
		goto m
	}
	dB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[53])))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bL == 0 {
		goto aO
	}
	dD = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, t, bK)
	a = m.M
	E = dD
aP:
	if E != 0 {
		goto aQ
	}
	k = 0
	l = e
	n = t
	o = al
	p = bJ
	goto b
aM:
	dA = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	t = dA
	goto aN
aO:
	dE = m.Env.PyObject_GetAttr(m, t, bK)
	a = m.M
	E = dE
	goto aP
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	dF = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[48])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bP == 0 {
		goto aR
	}
	dH = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	u = dH
aS:
	am = 189
	if u == 0 {
		ar = e
		as = E
		at = am
		goto s
	}
	dJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bR == 0 {
		goto aT
	}
	dL = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, u, bQ)
	a = m.M
	V = dL
aU:
	if V != 0 {
		goto aV
	}
	ay = e
	az = u
	Y = E
	aA = 0
	aB = am
	goto ac
aR:
	dI = m.Env.PyObject_GetAttr(m, c, bO)
	a = m.M
	u = dI
	goto aS
aT:
	dM = m.Env.PyObject_GetAttr(m, u, bQ)
	a = m.M
	V = dM
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		au = e
		av = E
		aw = V
		ax = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = m.G20
	if dN != dO {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bU <= W {
		goto Q
	}
	if W <= bU>>1 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+W<<2))) = h
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto d
	}
	b3 = h
	goto C
aW:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	an = 0
	X = m.Env.PyObject_VectorcallMethod(m, dS, b+56, int32(-2147483646), an)
	a = m.M
	if X == an {
		b7 = an
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto h
Q:
	bW = 0
	dQ = m.Env.PyList_Append(m, e, h)
	a = m.M
	if bW <= dQ {
		goto h
	}
	b7 = bW
	goto B
}
func Fn7332(m *base.Module) int32 {
	a := m.M
	var aG, b, N, c, u, aH, aI, aJ, aK, aL, O, P, D, aM, aN, aO int32
	var aP, Q, n, aQ, aR, R, aS, aT, aU, aV, aW, S, v, aX, aY, aZ int32
	var a0, a1, T, w, a2, a3, a4, a5, a6, U, q, a7, a8, a9, ba, bb int32
	var bc, bd, V, h, be, bf, bg, bh, bi, bj, bk, bl, bm, W, i, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, X, Y, E, bw, bx, by, bz, Z int32
	var s, bA, bB, bC, bD, bE, bF, aa, ab, F, bG, bH, bI, bJ, ac, t int32
	var bK, bL, bM, bN, bO, bP, ad, j, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ae, x, bZ, b0, b1, b2, b3, af, o, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ag, y, cc, cd, ce, cf, cg, ah, z, ch, ci, cj, ck, cl int32
	var ai, k, cm, cn, co, cp, cq, cr, cs, ct, cu, aj, e, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ak, A, cL int32
	var cM, cN, cO, cP, al, am, G, cQ, cR, cS, cT, an, ao, H, cU, cV int32
	var cW, cX, ap, r, cY, cZ, c0, c1, c2, c3, c4, aq, p, c5, c6, c7 int32
	var c8, c9, da, db, dc, ar, f, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, as, l, dp, dq, dr, ds, dt, du, dv, dw, dx, at, B int32
	var dy, dz, dA, dB, dC, au, d, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, av, aw, I, dV, dW, dX, dY int32
	var ax, ay, J, dZ, d0, d1, d2, az, g, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, aA, aB, aC, K, aD, L, aE, aF, C int32
	var ee int64
	aG = m.G0
	b = aG - 192
	m.G0 = b
	N = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = N
		goto b
	}
	u = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	O = Fn7351(m, b+124, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	D = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	Q = Fn7351(m, b+120, b+128, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	S = Fn7351(m, b+116, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	T = Fn7351(m, b+112, b+128, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	U = Fn7351(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	V = Fn7351(m, b+104, b+128, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))) = V
	if V == 0 {
		goto a
	}
	h = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	W = Fn7351(m, b+100, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99]))) = W
	if W == 0 {
		goto a
	}
	i = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	X = Fn7351(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106]))) = X
	if X == 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	E = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	by = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	Z = Fn7351(m, b+92, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110]))) = Z
	if Z == Y {
		goto a
	}
	s = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	aa = Fn7351(m, b+88, b+128, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114]))) = aa
	if aa == 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	F = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	ac = Fn7351(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118]))) = ac
	if ac == ab {
		goto a
	}
	t = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	ad = Fn7351(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124]))) = ad
	if ad == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	ae = Fn7351(m, b+76, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	af = Fn7351(m, b+72, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	ag = Fn7351(m, b+68, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	ah = Fn7351(m, b+64, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146]))) = ah
	if ah == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	ai = Fn7351(m, b+60, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150]))) = ai
	if ai == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	aj = Fn7351(m, b+56, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	ak = Fn7351(m, b+52, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	al = Fn7351(m, b+48, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178]))) = al
	if al == 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	G = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	an = Fn7351(m, b+44, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182]))) = an
	if an == am {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	H = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	ap = Fn7351(m, b+40, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[186]))) = ap
	if ap == ao {
		goto a
	}
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	aq = Fn7351(m, b+36, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	ar = Fn7351(m, b+32, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195]))) = ar
	if ar == 0 {
		goto a
	}
	f = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do
	as = Fn7351(m, b+28, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	at = Fn7351(m, b+24, b+128, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	au = Fn7351(m, b+20, b+128, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	av = Fn7351(m, b+16, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	I = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	ax = Fn7351(m, b+12, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[232]))) = ax
	if ax == aw {
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	J = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	az = Fn7351(m, b+8, b+128, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236]))) = az
	if az == ay {
		goto a
	}
	g = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
	ee = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed
	aA = Fn7351(m, b+4, b+128, ec, eb, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244]))) = aA
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		C = 0
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	K = 0
	if aC == K {
		aF = K
		goto c
	}
	C = K
b:
	m.G0 = b + 192
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = aF
	goto b
a:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		C = N
		goto b
	}
	L = -1
	aE = aD + L
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		C = L
		goto b
	}
	aF = L
	goto c
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, x, cB, Y, Z, aA, aa, aB, ab, aC, ac, aD, ad, aE, ae int32
	var aF, cC, cD, aG, cE, aH, cF, aI, y, aJ, cG, aK, cH, aL, z, aM int32
	var cI, aN, cJ, aO, A, aP, cK, aQ, cL, aR, B, cM, af, cN, d, C int32
	var aS, aT, D, aU, aV, aW, E, aX, aY, aZ, a0, F, a1, ag, ah, ai int32
	var aj, ak, a2, al, a3, cO, a4, cP, a5, am, cQ, a6, cR, a7, an, cS int32
	var a8, cT, a9, ao, cU, ba, cV, bb, r, cW, bc, bd, cX, cY, cZ, j int32
	var h, k, s, be, G, ap, aq, bf, c0, bg, bh, l, c1, c2, bi, bj int32
	var bk, bl, bm, c, bn, bo, bp, bq, br, c3, bs, c4, ar, bt, c5, c6 int32
	var c7, bu, H, bv, bw, t, c8, c9, da, db, p, as, at, bx, dc, au int32
	var by, bz, dd, av, de, u, bA, bB, df, dg, dh, bC, e, di, bD, dj int32
	var bE, dk, dl, g, I, bF, dm, dn, aw, ax, bG, bH, bI, bJ, f, i int32
	var bK, bL, do, dp, dq, n, bM, J, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, v, b6, b7, q, o int32
	var b8, b9, K, ca, cb, L, cc, cd, N, ce, cf, O, cg, ch, P, ci int32
	var cj, Q, ck, cl, cm, R, dr, ds, dt, S, cn, co, T, cp, cq, U int32
	var cr, cs, V, ct, cu, W, cv, cw, X, cx, cy, cz, w int32
	var ay, du, dv, dw, az int64
	_, _, _, _ = cW, cZ, c1, dt
	cA = m.G0
	b = cA - 128
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	du = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52804
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	bc = r + 4318
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto W
	}
	bd = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, r+88888, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	cz = m.G1
	Fn7499(m, cz+52776, 969, cz+2191)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 52804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 18628
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, R+88888, b+32)
	a = m.M
	goto e
a:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[249])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[250])))
	if bf < 1 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c0 != 28 {
		goto C
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[250]))) = bh
	l = *(*int32)(unsafe.Add(a, uint32(bg+817380+bh<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l))) = az
	c1 = m.Env.PyObject_Init(m, l, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		bs = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = c3
ad:
	c4 = m.G5
	if bs != c4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	c5 = m.G5
	if 1073741823 < bt {
		bu = ar
		H = c5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = c6
	H = c7
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	p = Fn7494(m, t+712588, 0, c8, c, c9, da, db)
	a = m.M
	if p != 0 {
		goto af
	}
	as = c
	at = 975
D:
	bx = m.G1
	Fn7499(m, bx+52776, at, bx+2191)
	a = m.M
	q = as
	o = 0
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		w = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		w = o
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = o
	goto c
u:
	d = 0
	switch l2 + -2 {
	case 0:
		ag = d
		ah = d
		ai = d
		aj = d
		goto F
	case 1:
		aY = d
		aZ = d
		a0 = d
		goto G
	case 2:
		aV = d
		aW = d
		goto H
	case 3:
		aT = d
		goto I
	case 4:
		goto ag
	default:
		goto T
	}
v:
	cC = m.G1
	cD = Fn7624(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cC+52804)
	a = m.M
	if cD < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != 0 {
		y = aG
		goto ah
	}
	cE = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aH {
		goto ai
	}
	cF = m.G12
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH + 1
ai:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	y = aI
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		z = aJ
		goto aj
	}
	cG = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aK {
		goto ak
	}
	cH = m.G12
	*(*int32)(unsafe.Add(a, uint32(cH))) = aK + 1
ak:
	aL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	z = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		A = aM
		goto al
	}
	cI = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aN {
		goto am
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	A = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP != 0 {
		B = aP
		goto an
	}
	cK = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aQ {
		goto ao
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	B = aR
an:
	if 1 < uint32(l2) {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cM == 0 {
		cm = l2
		goto B
	}
	af = l2 + 1
	if af == 2 {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cN == 0 {
		cm = af
		goto B
	}
	j = y
	h = B
	k = z
	s = A
	goto a
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto z
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto A
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ag != 0 {
		am = ag
		goto ax
	}
	cO = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a4 {
		goto ay
	}
	cP = m.G12
	*(*int32)(unsafe.Add(a, uint32(cP))) = a4 + 1
ay:
	a5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	am = a5
ax:
	if ai != 0 {
		an = ai
		goto az
	}
	cQ = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < a6 {
		goto aA
	}
	cR = m.G12
	*(*int32)(unsafe.Add(a, uint32(cR))) = a6 + 1
aA:
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	an = a7
az:
	if aj != 0 {
		ao = aj
		goto aB
	}
	cS = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < a8 {
		goto aC
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = a8 + 1
aC:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	ao = a9
aB:
	if ah != 0 {
		j = am
		h = ah
		k = an
		s = ao
		goto a
	}
	cU = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ba {
		goto aD
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = ba + 1
aD:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	j = am
	h = bb
	k = an
	s = ao
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ag = F
	ah = aY
	ai = a0
	aj = aZ
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aY = aV
	aZ = aW
	a0 = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	aV = aT
	aW = D
	goto H
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	aT = C
	goto I
U:
	bc = r + 5029
	goto V
W:
	bd = 2
	goto X
af:
	dc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = au
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = by + 1
aI:
	bz = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[253])))
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[256])))
	de = *(*int32)(unsafe.Add(a, uint32(av)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dd, av, de)
	a = m.M
	if u == 0 {
		goto aJ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		e = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bA + 1
	e = u
J:
	di = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[257])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bE == 0 {
		goto aK
	}
	dk = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	g = dk
aL:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aM
	}
	if 1073741823 < I {
		goto K
	}
	bF = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G28
	if dm == dn {
		goto aN
	}
	f = 0
	i = g
	bK = -2147483647
	bL = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	do = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[258])))
	if n == 0 {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aQ:
	J = m.Env.PyObject_Vectorcall(m, i, bL, bK, n)
	a = m.M
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if J == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		v = bV
		goto O
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	v = bX
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		q = c
		o = v
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		q = c
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = c
	o = v
	goto l
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	bi = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if bi != 0 {
		c = bi
		goto Y
	}
	bj = 969
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		as = bk
		at = bj
		goto D
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	as = bm
	at = bj
	goto D
s:
	v = 0
	goto O
P:
	b5 = m.G1
	Fn7499(m, b5+52776, 1035, b5+2191)
	a = m.M
	goto s
aJ:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aR
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bB, dg)
	a = m.M
	if dh == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bC = Fn7512(m, av)
	a = m.M
	if bC == 0 {
		goto P
	}
	e = bC
	goto J
aK:
	dl = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	g = dl
	goto aL
aM:
	if 1073741823 < I {
		goto Q
	}
	b3 = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b4 = m.G1
	Fn7499(m, b4+52776, 1035, b4+2191)
	a = m.M
	goto s
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + 1
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 1
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	f = ax
	i = aw
	bK = 2
	bL = b + 64
	goto aO
d:
	b2 = m.G1
	Fn7499(m, b2+52776, 1035, b2+2191)
	a = m.M
	goto s
aP:
	if f == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cr, b, aB, ai, aj, aC, ak, aD, al, aE, am, cs, ct, aF, cu int32
	var aG, cv, aH, O, cw, an, cx, P, aI, ao, ap, aJ, aq, aK, cy, aL int32
	var cz, aM, E, cA, aN, aO, cB, cC, cD, q, cE, e, x, aP, cF, aQ int32
	var aR, cG, cH, F, G, aS, aT, ar, as, aU, aV, t, r, Q, R, aW int32
	var aX, aY, aZ, a0, a1, cI, at, cJ, d, c, f, cK, cL, cM, cN, a2 int32
	var a3, a4, cO, a5, cP, S, cQ, k, a6, a7, cR, cS, cT, cU, cV, a8 int32
	var a9, ba, cW, cX, cY, bb, n, cZ, c0, au, av, bc, bd, be, bf, H int32
	var bg, y, bh, bi, u, bj, bk, bl, bm, bn, I, T, bo, bp, bq, c1 int32
	var c2, br, aw, bs, bt, bu, o, c3, c4, ax, ay, bv, bw, bx, by, J int32
	var bz, z, bA, bB, v, bC, bD, bE, bF, c5, bG, bH, U, V, bI, c6 int32
	var bJ, c7, bK, c8, l, p, bL, c9, da, W, bM, bN, bO, bP, bQ, db int32
	var dc, K, L, bR, bS, az, aA, bT, bU, s, w, X, Y, bV, Z, bW int32
	var bX, bY, bZ, b0, b1, dd, b2, de, b3, b4, b5, g, h, i, j, b6 int32
	var A, B, C, D, b7, b8, b9, ca, cb, cc, aa, cd, ce, ab, cf, cg int32
	var ac, ch, ci, cj, ad, df, dg, dh, ae, ck, cl, af, cm, cn, ag, co int32
	var cp, cq, N int32
	var di, dj int64
	_, _, _ = cA, cD, dh
	ah = 0
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == ah {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 25703
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	aN = E + 4318
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto X
	}
	aO = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, E+88888, b)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	cq = m.G1
	Fn7925(m, cq+25683, 380, cq+2114)
	a = m.M
	N = 0
d:
	m.G0 = b + 96
	return N
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 25703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 18628
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+88888, b+32)
	a = m.M
	goto f
b:
	cE = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aP {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aP + 1
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G28
	if cG == cH {
		goto ac
	}
	t = e
	r = 0
	Q = b + 68
	R = -2147483648
i:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = Fn7937(m, t, Q, R)
	a = m.M
	if r == aW {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cI = m.G5
	if aX != 0 {
		goto ad
	}
	g = 0
	h = q
	i = cI
	j = 390
a:
	b6 = m.G1
	Fn7925(m, b6+25683, j, b6+2114)
	a = m.M
	A = g
	B = h
	C = i
	D = 0
B:
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		N = D
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		N = D
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		N = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = D
	goto d
v:
	switch l2 + -2 {
	case 0:
		ao = ah
		goto C
	case 1:
		goto ae
	default:
		goto U
	}
w:
	am = 0
	cs = m.G1
	ct = Fn8017(m, l3, l1+l2<<2, b+64, am, b+80, l2, ai, cs+25703, am)
	a = m.M
	if ct < am {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		O = aF
		goto af
	}
	cu = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto ag
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
ag:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	O = aH
af:
	if 1 < uint32(l2) {
		q = O
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cw == 0 {
		cj = l2
		goto z
	}
	an = l2 + 1
	if an == 2 {
		q = O
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+80+an<<2)))
	if cx == 0 {
		cj = an
		goto z
	}
	q = O
	goto b
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto x
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto y
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		q = ao
		goto b
	}
	cy = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aL {
		goto am
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aL + 1
am:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	q = aM
	goto b
ae:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	ao = P
	goto C
V:
	aN = E + 5029
	goto W
X:
	aO = 2
	goto Y
ac:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ap:
	ar = 1
	as = b + 64
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		t = F
		r = G
		Q = as
		R = ar
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		t = F
		r = G
		Q = as
		R = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = F
	r = G
	Q = as
	R = ar
	goto i
ad:
	at = b + 68
	cJ = m.G5
	d = q
	c = aX
	f = cJ
p:
	cK = m.G11
	if c == cK {
		goto D
	}
	cL = m.G12
	if c == cL {
		goto D
	}
	cM = m.G5
	if c != cM {
		goto aq
	}
D:
	cN = m.G11
	a3 = base.B2i32(c == cN)
ar:
	if a3 != 0 {
		aw = d
		goto E
	}
	a4 = m.G5
	if d != a4 {
		goto as
	}
	l = a4
	p = f
e:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	W = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if W != 0 {
		goto au
	}
	g = c
	h = l
	i = p
	j = 399
	goto a
G:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	g = c
	h = d
	i = f
	j = b5
	goto a
av:
	dd = m.G5
	if V <= 1073741823 {
		goto aw
	}
	g = c
	h = d
	i = dd
	j = bG
	goto a
aq:
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto ar
	}
	g = c
	h = d
	i = f
	j = 391
	goto a
q:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = m.G28
	if c3 == c4 {
		goto ax
	}
	J = o
	bz = -2147483648
	z = 0
	bA = at
ay:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	v = Fn7937(m, J, bA, bz)
	a = m.M
	if z == bB {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	c5 = m.G5
	bG = 394
	if v != 0 {
		goto az
	}
	g = c
	h = d
	i = c5
	j = bG
	goto a
aA:
	if 1073741823 < T {
		g = c
		h = d
		i = f
		j = bn
		goto a
	}
	bt = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	bu = 396
	if bt != 0 {
		g = c
		h = d
		i = f
		j = bu
		goto a
	}
	b4 = u
	b5 = bu
	goto G
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	A = c
	B = aw
	C = f
	D = c
	goto B
aC:
	l = I
	p = f
	goto e
E:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs <= 1073741823 {
		goto aB
	}
	A = c
	B = aw
	C = f
	D = c
	goto B
as:
	cO = m.G5
	a5 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[262])))
	S = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[263])))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cP, S, cQ)
	a = m.M
	if f != cO {
		goto aD
	}
	if k == 0 {
		goto aE
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		o = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
	o = k
	goto q
aD:
	if k == 0 {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		n = k
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
	n = k
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c0 = m.G28
	if cZ == c0 {
		goto aG
	}
	H = n
	bg = -2147483648
	y = 0
	bh = at
aH:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	u = Fn7937(m, H, bh, bg)
	a = m.M
	if y == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	bn = 396
	if u == 0 {
		g = c
		h = d
		i = f
		j = bn
		goto a
	}
	I = Fn8081(m, f, u)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if I == 0 {
		goto aA
	}
	if 1073741823 < T {
		goto K
	}
	bo = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[264])))
	br = Fn8078(m, I, c2)
	a = m.M
	if 0 <= br {
		goto aI
	}
	g = c
	h = I
	i = f
	j = 397
	goto a
aE:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto M
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G5
	cU = m.Env.PyErr_GivenExceptionMatches(m, a7, cS)
	a = m.M
	if cU != 0 {
		goto aJ
	}
	g = c
	h = d
	i = cT
	j = 394
	goto a
M:
	cV = m.G5
	a8 = Fn7944(m, S)
	a = m.M
	if a8 != 0 {
		o = a8
		goto q
	}
	g = c
	h = d
	i = cV
	j = 394
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aF:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto N
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, ba, cX)
	a = m.M
	if cY != 0 {
		goto aK
	}
	g = c
	h = d
	i = f
	j = 396
	goto a
N:
	bb = Fn7944(m, S)
	a = m.M
	if bb != 0 {
		n = bb
		goto I
	}
	g = c
	h = d
	i = f
	j = 396
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bd + 1
aM:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	H = au
	bg = 1
	y = av
	bh = b + 64
	goto aH
aI:
	if br == 0 {
		goto aC
	}
	aw = I
	goto E
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + 1
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	J = ax
	bz = 1
	z = ay
	bA = b + 64
	goto ay
az:
	bH = 0
	U = Fn8082(m, v, d, bH)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if U == bH {
		goto av
	}
	if 1073741823 < V {
		goto Q
	}
	bI = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	c6 = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if !(bJ <= 1073741823) {
		l = d
		p = U
		goto e
	}
	c7 = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = bK
	if bK != 0 {
		l = d
		p = U
		goto e
	}
	c8 = m.G5
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	l = d
	p = U
	goto e
au:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aP:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G28
	if db == dc {
		goto aQ
	}
	s = 0
	w = e
	X = -2147483648
	Y = at
t:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	Z = Fn7937(m, w, Y, X)
	a = m.M
	if s == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if Z != 0 {
		goto aR
	}
	g = c
	h = l
	i = p
	j = 400
	goto a
aQ:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
aT:
	az = 1
	aA = b + 64
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		s = L
		w = K
		X = az
		Y = aA
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		s = L
		w = K
		X = az
		Y = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = L
	w = K
	X = az
	Y = aA
	goto t
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		d = l
		c = Z
		f = p
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		d = l
		c = Z
		f = p
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
	c = Z
	f = p
	goto p
aw:
	b2 = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	de = m.G5
	b3 = 394
	if b2 == 0 {
		b4 = v
		b5 = b3
		goto G
	}
	g = c
	h = d
	i = de
	j = b3
	goto a
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, cv, c, cw, af, ag, ao, ah, cx, cy, F, V, cz, cA, cB, W int32
	var ap, i, cC, cD, cE, cF, X, cG, cH, cI, aq, ar, as, at, au, av int32
	var aw, cJ, cK, w, ax, ay, cL, cM, cN, cO, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, cP, cQ, aI, e, cR, aJ, cS, aK, cT, cU, o, aL, cV int32
	var aM, cW, aN, cX, cY, aO, ai, aP, aQ, cZ, aR, aS, p, aT, aU, c0 int32
	var aV, c1, aW, c2, c3, q, c4, aX, c5, aY, c6, c7, aZ, a0, c8, a1 int32
	var r, a2, a3, a4, a5, c9, a6, da, a7, db, dc, s, dd, a8, de, a9 int32
	var df, dg, ba, bb, bc, dh, bd, be, t, bf, bg, bh, bi, di, bj, dj int32
	var bk, dk, dl, u, dm, bl, dn, bm, do, dp, bn, bo, dq, bp, d, bq int32
	var br, bs, bt, bu, bv, dr, ds, b, bw, bx, by, L, bz, bA, bB, bC int32
	var bD, bE, N, bF, bG, bH, O, bI, bJ, bK, P, bL, bM, bN, Q, bO int32
	var bP, bQ, bR, bS, bT, R, dt, du, G, dv, dw, H, Y, bU, dx, dy int32
	var S, Z, bV, dz, dA, T, bW, bX, aj, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, dB, dC, dD, y, z, A, b8, ak, al, b9, ca, aa, ab int32
	var ac, ad, f, g, h, cb, cc, cd, ce, dE, dF, dG, cf, cg, ch, j int32
	var v, k, l, n, ci, cj, ck, am, B, C, D, E, cl, cm, I, J int32
	var K, cn, co, cp, cq, cr, cs, x, ae, ct, cu, U int32
	var dH int64
	_, _ = cB, cI
	an = 0
	cv = m.G0
	c = cv - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = an
	cw = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dH
	if l3 == an {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto d
	}
	if af == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 58350
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 89434
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, X+88888, c)
	a = m.M
d:
	at = m.G1
	Fn8555(m, at+58337, 509, at+2168)
	a = m.M
	U = 0
h:
	m.G0 = c + 80
	return U
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ae == 0 {
		U = x
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		U = x
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		U = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	U = x
	goto h
o:
	cs = m.G1
	Fn8555(m, cs+58337, cr, cs+2168)
	a = m.M
	x = 0
	goto c
i:
	if J == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if K == 0 {
		x = I
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		x = I
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		x = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = I
	goto c
e:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		I = B
		J = C
		K = D
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		I = B
		J = C
		K = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	I = B
	J = C
	K = D
	goto i
b:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ck = m.G1
	Fn8555(m, ck+58337, v, ck+2168)
	a = m.M
	am = 0
	if n == am {
		I = am
		J = k
		K = l
		goto i
	}
	B = am
	C = k
	D = l
	E = n
	goto e
Y:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[267])))
	aI = 0
	e = Fn8534(m, cQ, aI, aI)
	a = m.M
	if e != 0 {
		goto Z
	}
	cr = 514
	goto o
q:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		x = aF
		goto c
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	x = aH
	goto c
r:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if aC == 0 {
		goto Y
	}
	goto q
aa:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if az <= aA {
		aC = aA
		goto r
	}
	aB = 0
	j = w
	v = 510
	k = az
	l = aB
	n = aB
	goto b
t:
	cr = 510
	goto o
u:
	if au == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
ab:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aw
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	w = m.Env.PyObject_VectorcallMethod(m, cK, c+64, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if w == 0 {
		goto t
	}
	cL = m.G11
	if w == cL {
		goto w
	}
	cM = m.G12
	if w == cM {
		goto w
	}
	cN = m.G5
	if w != cN {
		goto aa
	}
w:
	cO = m.G11
	aC = base.B2i32(w == cO)
	goto r
ac:
	as = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= as {
		au = as
		goto u
	}
	goto t
ad:
	if F == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
l:
	cC = m.G11
	if i == cC {
		goto x
	}
	cD = m.G12
	if i == cD {
		goto x
	}
	cE = m.G5
	if i != cE {
		goto ac
	}
x:
	cF = m.G11
	au = base.B2i32(i == cF)
	goto u
m:
	if l2 != 1 {
		goto X
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	i = W
	goto l
n:
	ah = 0
	cx = m.G1
	cy = Fn8685(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, cx+58350, ah)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cy < ah {
		goto ad
	}
	if l2 != 0 {
		i = F
		goto l
	}
	if F != 0 {
		i = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + 58350
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V + 89434
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+88888, c+32)
	a = m.M
	goto d
W:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto n
Z:
	cR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[268])))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aK == 0 {
		goto ag
	}
	cT = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	o = cT
ah:
	if o != 0 {
		goto ai
	}
	aL = 0
	f = aL
	g = aL
	h = 515
a:
	cb = m.G1
	Fn8555(m, cb+58337, h, cb+2168)
	a = m.M
	B = 0
	C = f
	D = g
	E = e
	goto e
ag:
	cU = m.Env.PyObject_GetAttr(m, i, aJ)
	a = m.M
	o = cU
	goto ah
y:
	j = cf
	v = cg
	k = ch
	l = 0
	n = e
	goto b
z:
	dE = m.G1
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+36487)
	a = m.M
	cf = cc
	cg = cd
	ch = ce
	goto y
ai:
	cV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[269])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if aN == 0 {
		goto aj
	}
	cX = m.G1
	cY = m.Env.Py_EnterRecursiveCall(m, cX+9520)
	a = m.M
	if cY == 0 {
		goto ak
	}
	aO = 0
	j = o
	v = 515
	k = aO
	l = aO
	n = e
	goto b
A:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	c0 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[268])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aW == 0 {
		goto al
	}
	c2 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, p, aV)
	a = m.M
	q = c2
am:
	if q != 0 {
		goto an
	}
	ak = p
	al = 516
C:
	f = ak
	g = 0
	h = al
	goto a
aj:
	aR = 0
	aS = m.Env.PyObject_Call(m, o, aM, aR)
	a = m.M
	if aS != 0 {
		p = aS
		goto A
	}
	j = o
	v = 515
	k = aR
	l = 0
	n = e
	goto b
ak:
	ai = 0
	aP = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, o, aM, ai)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aP != 0 {
		p = aP
		goto A
	}
	aQ = 515
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		cf = o
		cg = aQ
		ch = ai
		goto y
	}
	cc = o
	cd = aQ
	ce = ai
	goto z
al:
	c3 = m.Env.PyObject_GetAttr(m, p, aV)
	a = m.M
	q = c3
	goto am
j:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = ab
	g = ac
	h = ad
	goto a
ao:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	ca = 0
	if b9 != 0 {
		f = z
		g = ca
		h = A
		goto a
	}
	aa = y
	ab = z
	ac = ca
	ad = A
	goto j
an:
	c4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[270])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c5)+64))
	if aY == 0 {
		goto ap
	}
	c6 = m.G1
	c7 = m.Env.Py_EnterRecursiveCall(m, c6+9520)
	a = m.M
	if c7 == 0 {
		goto aq
	}
	y = q
	z = p
	A = 516
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b8 <= 1073741823 {
		goto ao
	}
	ak = z
	al = A
	goto C
D:
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+36487)
	a = m.M
	y = b5
	z = b6
	A = b7
	goto f
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	c9 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[268])))
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if a7 == 0 {
		goto ar
	}
	db = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, a6)
	a = m.M
	s = db
as:
	if s != 0 {
		goto at
	}
	f = r
	g = 0
	h = 517
	goto a
ap:
	a1 = m.Env.PyObject_Call(m, q, aX, int32(0))
	a = m.M
	if a1 != 0 {
		r = a1
		goto E
	}
	y = q
	z = p
	A = 516
	goto f
aq:
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, q, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		r = aZ
		goto E
	}
	a0 = 516
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		y = q
		z = p
		A = a0
		goto f
	}
	b5 = q
	b6 = p
	b7 = a0
	goto D
ar:
	dc = m.Env.PyObject_GetAttr(m, r, a6)
	a = m.M
	s = dc
	goto as
at:
	dd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[271])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+64))
	if a9 == 0 {
		goto au
	}
	df = m.G1
	dg = m.Env.Py_EnterRecursiveCall(m, df+9520)
	a = m.M
	if dg == 0 {
		goto av
	}
	j = s
	v = 517
	k = r
	l = 0
	n = e
	goto b
H:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	di = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[268])))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bk == 0 {
		goto aw
	}
	dk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, t, bj)
	a = m.M
	u = dk
ax:
	if u != 0 {
		goto ay
	}
	ak = t
	al = 518
	goto C
au:
	bd = 0
	be = m.Env.PyObject_Call(m, s, a8, bd)
	a = m.M
	if be != 0 {
		t = be
		goto H
	}
	j = s
	v = 517
	k = r
	l = bd
	n = e
	goto b
av:
	ba = 0
	bb = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, s, a8, ba)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb != 0 {
		t = bb
		goto H
	}
	bc = 517
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		cc = s
		cd = bc
		ce = r
		goto z
	}
	j = s
	v = bc
	k = r
	l = ba
	n = e
	goto b
aw:
	dl = m.Env.PyObject_GetAttr(m, t, bj)
	a = m.M
	u = dl
	goto ax
ay:
	dm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[272])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+64))
	if bm == 0 {
		goto az
	}
	do = m.G1
	dp = m.Env.Py_EnterRecursiveCall(m, do+9520)
	a = m.M
	if dp == 0 {
		goto aA
	}
	y = u
	z = t
	A = 518
	goto f
K:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	bv = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	b = m.Env.PyObject_VectorcallMethod(m, ds, c+64, int32(-2147483645), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if b != 0 {
		goto aC
	}
	f = d
	g = 0
	h = 519
	goto a
az:
	bp = m.Env.PyObject_Call(m, u, bl, int32(0))
	a = m.M
	if bp != 0 {
		d = bp
		goto K
	}
	y = u
	z = t
	A = 518
	goto f
aA:
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, u, bl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bn != 0 {
		d = bn
		goto K
	}
	bo = 518
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		b5 = u
		b6 = t
		b7 = bo
		goto D
	}
	y = u
	z = t
	A = bo
	goto f
aC:
	by = Fn8731(m, d, b)
	a = m.M
	if !(0 <= by) {
		f = d
		g = b
		h = 520
		goto a
	}
	if by != 0 {
		goto aD
	}
	L = m.Env.PyUnicode_FromOrdinal(m, int32(47))
	a = m.M
	if L == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bC = m.Env.PySequence_Contains(m, b, L)
	a = m.M
	if 0 <= bC {
		goto aE
	}
	j = L
	v = 523
	k = d
	l = b
	n = e
	goto b
aD:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		B = bz
		C = d
		D = b
		E = e
		goto e
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	B = bB
	C = d
	D = b
	E = e
	goto e
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if bC == 1 {
		goto g
	}
	N = m.Env.PyUnicode_FromOrdinal(m, int32(63))
	a = m.M
	if N != 0 {
		goto aF
	}
	f = d
	g = b
	h = 523
	goto a
g:
	R = 524
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[275])))
	G = m.Env.PyNumber_Add(m, du, i)
	a = m.M
	if G == 0 {
		f = d
		g = b
		h = R
		goto a
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[276])))
	H = m.Env.PyNumber_Add(m, G, dw)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto aG
	}
	if 1073741823 < Y {
		goto P
	}
	bU = Y + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[277])))
	S = m.Env.PyNumber_Add(m, H, dy)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if S == 0 {
		goto aH
	}
	if 1073741823 < Z {
		goto Q
	}
	bV = Z + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	dz = m.G38
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	T = Fn8545(m, dA, c+68, -2147483647)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if T == 0 {
		f = d
		g = b
		h = R
		goto a
	}
	aj = 0
	Fn8588(m, T, aj, aj, aj)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		f = d
		g = b
		h = R
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	b0 = 524
	if bZ == 0 {
		aa = T
		ab = d
		ac = b
		ad = b0
		goto j
	}
	f = d
	g = b
	h = b0
	goto a
aF:
	bF = m.Env.PySequence_Contains(m, b, N)
	a = m.M
	if !(0 <= bF) {
		j = N
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if bF == 1 {
		goto g
	}
	O = m.Env.PyUnicode_FromOrdinal(m, int32(35))
	a = m.M
	if O == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bI = m.Env.PySequence_Contains(m, b, O)
	a = m.M
	if !(0 <= bI) {
		j = O
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if bI == 1 {
		goto g
	}
	P = m.Env.PyUnicode_FromOrdinal(m, int32(64))
	a = m.M
	if P == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bL = m.Env.PySequence_Contains(m, b, P)
	a = m.M
	if !(0 <= bL) {
		j = P
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if bL == 1 {
		goto g
	}
	Q = m.Env.PyUnicode_FromOrdinal(m, int32(58))
	a = m.M
	if Q == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bO = m.Env.PySequence_Contains(m, b, Q)
	a = m.M
	if !(0 <= bO) {
		j = Q
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if bO == 1 {
		goto g
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= bS {
		B = bR
		C = d
		D = b
		E = e
		goto e
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	B = bT
	C = d
	D = b
	E = e
	goto e
aH:
	if 1073741823 < Z {
		f = d
		g = b
		h = R
		goto a
	}
	b3 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	b4 = 524
	if b3 != 0 {
		f = d
		g = b
		h = b4
		goto a
	}
	aa = H
	ab = d
	ac = b
	ad = b4
	goto j
aG:
	if 1073741823 < Y {
		f = d
		g = b
		h = R
		goto a
	}
	b1 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	b2 = 524
	if b1 == 0 {
		aa = G
		ab = d
		ac = b
		ad = b2
		goto j
	}
	f = d
	g = b
	h = b2
	goto a
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ad, ba, A, ae, L, af, N, ag, bb, bc, O, ah, P, ai int32
	var B, bd, be, bf, bg, bh, aj, Q, R, ak, bi, al, am, S, i, j int32
	var bj, bk, bl, bm, an, ao, C, f, bn, T, bo, q, ap, aq, bp, bq int32
	var br, ar, g, as, at, au, bs, av, bt, aw, bu, bv, d, U, D, bw int32
	var ax, bx, ay, by, bz, c, r, bA, az, bB, bC, bD, V, bE, bF, bG int32
	var aA, bH, bI, bJ, aB, bK, s, W, bL, aC, X, aD, aE, aF, aG, t int32
	var aH, Y, Z, aa, bM, bN, ab, aI, bO, ac, bP, bQ, bR, aJ, bS, bT int32
	var bU, bV, bW, aK, bX, bY, aL, bZ, b0, b1, b2, b3, aM, b4, b5, b6 int32
	var b7, b8, b9, aN, ca, E, aO, cb, cc, aP, cd, u, aQ, aR, ce, cf int32
	var k, aS, e, aT, aU, aV, aW, aX, aY, v, w, x, aZ, cg, F, G int32
	var l, n, a0, a1, h, H, a2, a3, y, I, ch, ci, cj, J, a4, a5 int32
	var K, a6, a7, a8, z int32
	var ck int64
	var cl, cm, o, p float64
	_, _ = bf, cj
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	ck = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 62978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+88888, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	a8 = m.G1
	Fn8860(m, a8+62968, 299, a8+2241)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 62978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+88888, b+32)
	a = m.M
	goto e
D:
	y = i + 2
	goto d
E:
	y = i + 3
	goto d
h:
	ao = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[280])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[281])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bn, T, bo)
	a = m.M
	if q == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	g = q
r:
	as = m.Env.PyObject_IsInstance(m, C, g)
	a = m.M
	if as != -1 {
		goto G
	}
	v = g
	w = 0
	x = 300
i:
	Fn8835(m, v)
	a = m.M
	Fn8835(m, w)
	a = m.M
	aZ = m.G1
	Fn8860(m, aZ+62968, x, aZ+2241)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = cg
	G = 0
s:
	if F == 0 {
		h = G
		goto l
	}
	l = F
	n = G
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		h = n
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		h = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = h
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		z = h
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = h
	goto g
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 72 + l2<<2
	ak = aj
I:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi == 0 {
		y = Q
		goto d
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto I
	}
	S = al
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = S
	j = b + 72 + S<<2
J:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		y = i
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto K
	}
	y = i + 1
	goto d
A:
	bg = m.G1
	bh = Fn8960(m, l3, ae, b+56, b+72, l2, A, bg+62978)
	a = m.M
	if bh < 0 {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto h
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bb = m.G1
	bc = Fn8960(m, l3, ae, b+56, b+72, l2, A, bb+62978)
	a = m.M
	if bc < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
K:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	an = i + 4
	if an != 2 {
		i = an
		j = j + 16
		goto J
	}
	goto h
u:
	v = 0
	w = aX
	x = aY
	goto i
v:
	aX = 0
	aY = 300
	goto u
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto P
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn8866(m, T)
	a = m.M
	if ar == 0 {
		goto v
	}
	g = ar
	goto r
G:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if as == 0 {
		goto Q
	}
	bs = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[282])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aw == 0 {
		goto R
	}
	bu = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bu
S:
	U = 0
	D = 301
	if d == U {
		aX = U
		aY = D
		goto u
	}
	bw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[282])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ay == 0 {
		goto T
	}
	by = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, C, ax)
	a = m.M
	c = by
U:
	if c == 0 {
		v = d
		w = U
		x = D
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G27
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G27
	if az != bB {
		goto W
	}
	cl = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G11
	if base.F64_lt(cm, cl) == 0 {
		goto b
	}
	e = bC
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		l = f
		n = e
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		l = f
		n = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto m
n:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aS + 1
	e = k
	goto a
j:
	cf = m.G12
	k = cf
	goto n
y:
	ce = m.G11
	if aR < 0 {
		k = ce
		goto n
	}
	goto j
o:
	if u == 0 {
		goto j
	}
	if s&2 != 0 {
		goto X
	}
	aQ = u
Y:
	aR = aQ
	goto y
b:
	cd = m.G12
	e = cd
	goto a
c:
	aP = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if aP != 0 {
		e = aP
		goto a
	}
	v = d
	w = c
	x = D
	goto i
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cb - cc
	goto o
Q:
	ca = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[283])))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		F = f
		G = E
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	F = f
	G = E
	goto s
R:
	bv = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bv
	goto S
T:
	bz = m.Env.PyObject_GetAttr(m, C, ax)
	a = m.M
	c = bz
	goto U
V:
	bJ = m.G26
	if r != bJ {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G26
	if aB != bK {
		goto ab
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != W {
		goto ac
	}
	t = int32(uint32(s) >> 3)
ad:
	if t == 0 {
		goto j
	}
	if t == 1 {
		goto Z
	}
	aH = t<<2 + 8
	Y = t
	Z = d + aH
	aa = c + aH
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bM - bN
	if uint32(Y) < 2 {
		u = ab
		goto o
	}
	aI = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aI
		aa = aa + aI
		goto ae
	}
	u = ab
	goto o
W:
	bD = m.G26
	if az != bD {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G11
	if base.F64_lt(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto b
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G11
	if base.F64_lt(o, float64(0)) == 0 {
		goto b
	}
	e = bG
	goto a
ag:
	aA = V & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aA) {
		goto b
	}
	bH = m.G11
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bH
	goto a
ah:
	bI = m.G11
	if aA == 0 {
		e = bI
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	bU = m.G10
	if r != bU {
		goto ai
	}
	if d == c {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G10
	if bV != bW {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto z
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto z
	}
	v = d
	w = c
	x = D
	goto i
ab:
	bO = m.G27
	if aB != bO {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = m.G11
	if base.F64_gt(p, base.F64_convert_i32_s(bP*(1-ac&3))) != 0 {
		e = bQ
		goto a
	}
	goto b
ac:
	bL = m.G11
	aC = 3
	X = s & aC
	aD = W & aC
	if uint32(aD) < uint32(X) {
		k = bL
		goto n
	}
	if uint32(X) < uint32(aD) {
		goto j
	}
	aE = 3
	aF = int32(uint32(s) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(W)>>(uint(aE)%32))) * (1 - X)
	if aG != 0 {
		aR = aG
		goto y
	}
	t = aF
	goto ad
aj:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	bR = m.G11
	if base.F64_gt(p, float64(0)) == 0 {
		goto b
	}
	e = bR
	goto a
ak:
	aJ = ac & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	bS = m.G11
	if 1 < uint32(aJ) {
		e = bS
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
al:
	if aJ == 0 {
		goto b
	}
	bT = m.G11
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bT
	goto a
z:
	b8 = m.G12
	b9 = m.G11
	if aK < 0 {
		goto am
	}
	aN = b8
an:
	e = aN
	goto a
ai:
	bY = m.G32
	if r != bY {
		goto ao
	}
	if d == c {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G32
	if aL != bZ {
		goto ap
	}
	b0 = Fn9009(m, d, c)
	a = m.M
	e = b0
	goto a
ao:
	b3 = m.G41
	if r != b3 {
		goto c
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G41
	if aM != b4 {
		goto aq
	}
	b5 = Fn9011(m, d, c)
	a = m.M
	e = b5
	goto a
ap:
	b1 = m.G41
	if aL != b1 {
		goto c
	}
	b2 = Fn9010(m, d, c)
	a = m.M
	e = b2
	goto a
aq:
	b6 = m.G32
	if aM != b6 {
		goto c
	}
	b7 = Fn9012(m, d, c)
	a = m.M
	e = b7
	goto a
am:
	aN = b9
	goto an
X:
	aQ = 0 - u
	goto Y
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, b, ay, cx, U, az, ae, aA, af, aB, cy, cz, ag, aC, ah, aD int32
	var V, cA, cB, cC, cD, cE, aE, ai, aj, aF, cF, aG, aH, ak, C, D int32
	var cG, cH, cI, cJ, aI, i, aJ, al, cK, cL, aK, cM, aL, cN, cO, am int32
	var cP, cQ, aM, cR, aN, cS, cT, cU, cV, H, aO, aP, E, cW, cX, aQ int32
	var g, aR, cY, aS, cZ, aT, c0, c1, o, aU, F, aV, aW, aX, c2, c3 int32
	var p, aY, c4, c5, c, aZ, a0, a1, a2, a3, a4, a5, c6, a6, c7, a7 int32
	var I, c8, c9, l, a8, a9, da, an, ba, bb, bc, db, dc, dd, de, df int32
	var dg, dh, di, dj, J, bd, be, dk, dl, bf, h, bg, dm, bh, dn, bi int32
	var bj, bk, do, ao, dp, K, bl, bm, dq, dr, ds, bn, bo, bp, bq, br int32
	var bs, n, q, W, bt, bu, bv, bw, dt, ap, du, L, bx, by, dv, dw int32
	var dx, bz, r, s, bA, bB, bC, bD, bE, bF, dy, aq, dz, N, bG, bH int32
	var dA, dB, dC, bI, ar, as, at, au, av, X, bJ, bK, bL, bM, j, dD int32
	var bN, dE, bO, dF, dG, k, bP, bQ, dH, dI, aw, ax, bR, bS, bT, bU int32
	var bV, O, G, bW, bX, bY, bZ, b0, b1, t, u, v, w, x, b2, b3 int32
	var y, z, A, B, b4, b5, b6, b7, b8, b9, d, e, f, ca, cb, P int32
	var Q, cc, cd, ce, cf, cg, ch, ci, cj, ck, R, Y, cl, cm, Z, cn int32
	var co, aa, cp, cq, S, ab, dJ, dK, dL, ac, cr, cs, ad, ct, cu, cv int32
	var T int32
	var dM int64
	_, _, _ = cC, df, dL
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	dM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	if l3 == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto q
	}
	az = l1 + l2<<2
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
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 81943
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 18628
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+88888, b+16)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	cv = m.G1
	Fn8860(m, cv+81938, 782, cv+2241)
	a = m.M
	T = 0
e:
	m.G0 = b + 96
	return T
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 81943
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 18628
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ab+88888, b+48)
	a = m.M
	goto c
T:
	S = C + 2
	goto b
U:
	S = C + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 != 0 {
		goto W
	}
	E = i
i:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[286])))
	aQ = 0
	g = Fn8846(m, cX, aQ, aQ)
	a = m.M
	if g != 0 {
		goto X
	}
	ci = 786
	cj = E
Y:
	ck = m.G1
	Fn8860(m, ck+81938, ci, ck+2241)
	a = m.M
	R = 0
	Y = cj
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		T = R
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		T = R
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		T = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	T = R
	goto e
t:
	aE = (2 - l2) & 3
	if aE == 0 {
		ak = l2
		goto aa
	}
	ai = l2
	aj = b + 72 + l2<<2
	aF = aE
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cF == 0 {
		S = ai
		goto b
	}
	aG = ai + 1
	aH = aF + -1
	if aH != 0 {
		ai = aG
		aj = aj + 4
		aF = aH
		goto ab
	}
	ak = aG
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = ak
	D = b + 72 + ak<<2
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if cG == 0 {
		S = C
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cH != 0 {
		goto ad
	}
	S = C + 1
	goto b
Q:
	cD = m.G1
	cE = Fn8960(m, l3, az, b+80, b+72, l2, U, cD+81943)
	a = m.M
	if cE < 0 {
		goto c
	}
	goto t
q:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto f
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	cy = m.G1
	cz = Fn8960(m, l3, az, b+80, b+72, l2, U, cy+81943)
	a = m.M
	if cz < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto r
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cI == 0 {
		goto T
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if cJ == 0 {
		goto U
	}
	aI = C + 4
	if aI != 2 {
		C = aI
		D = D + 16
		goto ac
	}
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	aL = b + 84
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[288])))
	cO = m.G32
	am = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cN != am {
		goto ai
	}
	aM = 24
aj:
	cR = m.G32
	aN = *(*int32)(unsafe.Add(a, uint32(cR+aM)))
	if aN == 0 {
		goto u
	}
	cS = m.G32
	cT = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, cS, aL, -2147483646, 0)
	a = m.M
	H = cT
ak:
	if H != 0 {
		goto al
	}
	ci = 785
	cj = i
	goto Y
u:
	cU = m.G32
	cV = m.Env.PyObject_VectorcallDict(m, cU, aL, int32(-2147483646), int32(0))
	a = m.M
	H = cV
	goto ak
ai:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+85)))
	if cP&8 == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+28))
	aM = cQ
	goto aj
al:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		E = H
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		E = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = H
	goto i
X:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
am:
	cY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[289])))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aT == 0 {
		goto an
	}
	c0 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, al, aS)
	a = m.M
	o = c0
ao:
	if o != 0 {
		goto ap
	}
	aU = 0
	bo = aU
	bp = aU
aq:
	bq = 0
	br = bo
	bs = bp
ar:
	ar = bq
	as = br
	at = 0
	au = bs
	av = 787
	X = g
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if ar == 0 {
		y = as
		z = at
		A = au
		B = av
		goto k
	}
	t = ar
	u = as
	v = at
	w = au
	x = av
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = u
	z = v
	A = w
	B = x
k:
	if y == 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		d = z
		e = A
		f = B
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b6 = y
	b7 = z
	b8 = A
	b9 = B
at:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	d = b7
	e = b8
	f = b9
a:
	ca = m.G1
	Fn8860(m, ca+81938, f, ca+2241)
	a = m.M
	cb = 0
	P = d
	Q = e
au:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if P == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = cb
	Y = E
	goto Z
an:
	c1 = m.Env.PyObject_GetAttr(m, al, aS)
	a = m.M
	o = c1
	goto ao
x:
	d = c
	e = q
	f = 790
	goto a
n:
	dD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[290])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bO == 0 {
		goto av
	}
	dF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	k = dF
aw:
	if k != 0 {
		goto ax
	}
	t = j
	u = 0
	v = c
	w = s
	x = 791
	goto g
ay:
	bL = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	bM = 789
	if bL != 0 {
		d = c
		e = h
		f = bM
		goto a
	}
	b6 = n
	b7 = c
	b8 = h
	b9 = bM
	goto at
o:
	q = Fn8977(m, h, n, 1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto az
	}
	if 1073741823 < W {
		goto y
	}
	bt = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bw = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[280])))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[291])))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ap, du)
	a = m.M
	if L == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		r = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	r = L
A:
	s = Fn8974(m, q, r, 1)
	a = m.M
	if s != 0 {
		goto aB
	}
	bA = 0
	ar = bA
	as = bA
	at = c
	au = q
	av = 790
	X = r
	goto as
ap:
	F = Fn8967(m, o, E)
	a = m.M
	if F == 0 {
		aV = 0
		bq = o
		br = aV
		bs = aV
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	c2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[292])))
	if p == 0 {
		goto aC
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aD:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[293])))
	c = m.Env.PyObject_VectorcallMethod(m, c5, b+80, int32(-2147483646), p)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if c != 0 {
		goto aE
	}
	a5 = 0
	d = a5
	e = a5
	f = 787
	goto a
aC:
	bo = F
	bp = 0
	goto aq
aE:
	c6 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a6 {
		goto aF
	}
	c7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c7))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aG:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	l = m.Env.PyObject_VectorcallMethod(m, c9, b+80, int32(-2147483647), I)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	da = m.G26
	an = 788
	if l == 0 {
		t = da
		u = 0
		v = c
		w = I
		x = an
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto aI
	}
aH:
	db = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = m.G1
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+52105, b)
	a = m.M
	dg = m.G26
	t = dg
	u = l
	v = c
	w = I
	x = an
	goto g
aI:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[295])))
	dj = m.G26
	J = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, di)
	a = m.M
	if J == 0 {
		t = dj
		u = l
		v = c
		w = I
		x = an
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[296])))
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	h = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		goto H
	}
	dm = m.G26
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bh
	if bh != 0 {
		goto H
	}
	dn = m.G26
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if h == 0 {
		d = c
		e = 0
		f = 788
		goto a
	}
	bk = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[280])))
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[297])))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, ao, dp)
	a = m.M
	if K == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		n = K
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bl + 1
	n = K
	goto o
aJ:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto J
	}
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bm, dr)
	a = m.M
	if ds != 0 {
		goto aK
	}
	d = c
	e = h
	f = 789
	goto a
J:
	bn = Fn8866(m, ao)
	a = m.M
	if bn != 0 {
		n = bn
		goto o
	}
	d = c
	e = h
	f = 789
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
az:
	if W <= 1073741823 {
		goto ay
	}
	d = c
	e = h
	f = 789
	goto a
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aL
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, by, dw)
	a = m.M
	if dx == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bz = Fn8866(m, ap)
	a = m.M
	if bz == 0 {
		goto x
	}
	r = bz
	goto A
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[280])))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[281])))
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aq, dz)
	a = m.M
	if N == 0 {
		goto aM
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		j = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bG + 1
	j = N
	goto n
aM:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto M
	}
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC != 0 {
		goto aN
	}
	d = c
	e = s
	f = 791
	goto a
M:
	bI = Fn8866(m, aq)
	a = m.M
	if bI != 0 {
		j = bI
		goto n
	}
	d = c
	e = s
	f = 791
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	dG = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	k = dG
	goto aw
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G28
	if dH == dI {
		goto aO
	}
	bV = b + 84
	O = k
	G = 0
	bW = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bX = Fn8850(m, O, bV, bW)
	a = m.M
	if G == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if bX != 0 {
		cb = bX
		P = c
		Q = s
		goto au
	}
	d = c
	e = s
	f = 791
	goto a
aO:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aR:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bV = b + 80
	O = aw
	G = ax
	bW = 2
	goto aP
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, ab, aX, ay, aY, az, aZ, aA, cK, cL, aB, a0, aC int32
	var a1, ac, cM, cN, cO, aD, cP, cQ, a2, aE, aF, a3, cR, a4, a5, aG int32
	var u, v, cS, cT, cU, cV, a6, cW, h, aH, a7, cX, cY, w, a8, a9 int32
	var cZ, c0, j, ad, aI, c1, ba, aJ, ae, bb, c, bc, bd, be, aK, c2 int32
	var c3, d, bf, bg, aL, bh, c4, bi, c5, bj, c6, c7, g, L, bk, N int32
	var c8, c9, e, bl, aM, bm, bn, bo, bp, da, bq, db, dc, dd, br, de int32
	var df, bs, dg, bt, bu, bv, bw, q, bx, by, dh, di, aN, aO, bz, bA int32
	var dj, af, ag, O, aP, aQ, k, bB, bC, bD, bE, bF, P, i, l, n int32
	var dk, Q, bG, bH, f, bI, bJ, bK, dl, dm, x, R, bL, bM, aR, aS int32
	var bN, bO, o, r, ah, ai, aT, s, bP, bQ, bR, bS, bT, bU, dn, bV int32
	var do, dp, y, S, bW, bX, aU, aV, bY, bZ, p, aj, t, ak, b0, z int32
	var b1, b2, b3, b4, b5, dq, b6, b7, b8, b9, ca, A, B, C, D, cb int32
	var E, F, G, H, I, J, K, cc, cd, al, am, an, ao, ap, aq, ar int32
	var ce, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, co, T, U, V, W int32
	var X, Y, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, at, cz, cA, au int32
	var cB, cC, Z, av, dr, ds, dt, aw, cD, cE, ax, cF, cG, cH, aa int32
	var du int64
	_, _, _ = cO, dd, dt
	cI = m.G0
	b = cI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	if l3 == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto c
	}
	if ab == 0 {
		goto B
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto C
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 18628
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+88888, b+16)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	cH = m.G1
	Fn9206(m, cH+62481, 151, cH+2134)
	a = m.M
	aa = 0
e:
	m.G0 = b + 112
	return aa
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 18628
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+88888, b+48)
	a = m.M
	goto c
T:
	Z = u + 2
	goto a
U:
	Z = u + 3
	goto a
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[301])))
	w = Fn9193(m, cY, b+88, 1)
	a = m.M
	if w != 0 {
		goto V
	}
	a8 = 0
	A = a8
	B = aH
	C = a8
	D = 152
b:
	cb = 0
	al = A
	am = cb
	an = B
	ao = C
	ap = cb
	aq = D
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cg = am
	ch = an
	ci = ao
	cj = al
	ck = ap
	cl = aq
W:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	co = m.G1
	Fn9206(m, co+62481, cl, co+2134)
	a = m.M
	T = 0
	U = cg
	V = ch
	W = ci
	X = cj
	Y = ck
X:
	if V == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if W == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		aa = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		aa = T
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		aa = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aa = T
	goto e
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aG = l2
		goto Y
	}
	aE = l2
	aF = b + 80 + l2<<2
	a3 = a2
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cR == 0 {
		Z = aE
		goto a
	}
	a4 = aE + 1
	a5 = a3 + -1
	if a5 != 0 {
		aE = a4
		aF = aF + 4
		a3 = a5
		goto Z
	}
	aG = a4
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 80 + aG<<2
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if cS == 0 {
		Z = u
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cT != 0 {
		goto ab
	}
	Z = u + 1
	goto a
Q:
	aD = 0
	cP = m.G1
	cQ = Fn9333(m, l3, aX, b+88, aD, b+80, l2, ab, cP+62547, aD)
	a = m.M
	if cQ < aD {
		goto c
	}
	goto D
B:
	if l2 != 2 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto f
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = 0
	cK = m.G1
	cL = Fn9333(m, l3, aX, b+88, aA, b+80, l2, ab, cK+62547, aA)
	a = m.M
	if cL < aA {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto C
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cU == 0 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cV == 0 {
		goto U
	}
	a6 = u + 4
	if a6 != 2 {
		u = a6
		v = v + 16
		goto aa
	}
	goto f
g:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = E
	am = F
	an = G
	ao = H
	ap = J
	aq = K
	goto j
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[300])))
	j = Fn9194(m, w, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		ad = 0
		E = ad
		F = ad
		G = a9
		H = ad
		I = w
		J = ad
		K = 152
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c1 != 0 {
		aJ = aI
		ae = 0
		goto E
	}
	if aI <= 1073741823 {
		goto ag
	}
	c = j
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
ah:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = m.Env.PyObject_VectorcallMethod(m, c3, b+88, int32(-2147483647), aK)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto ai
	}
	aL = 0
	cg = aK
	ch = c
	ci = aL
	cj = aL
	ck = aL
	cl = 153
	goto W
E:
	if 1073741823 < aJ {
		c = ae
		goto s
	}
	bb = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		c = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto s
ag:
	ba = aI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	aJ = ba
	ae = j
	goto E
ai:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	c4 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[303])))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bj == bh {
		goto aj
	}
	c6 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	g = c6
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	L = 154
	if g != 0 {
		goto al
	}
	A = d
	B = c
	C = 0
	D = L
	goto b
aj:
	c7 = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	g = c7
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
am:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	e = m.Env.PyObject_VectorcallMethod(m, c9, b+88, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto t
	}
	aM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bn = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm
an:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if e == bp {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	da = m.G5
	if e == da {
		bq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 13808
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+89139, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[304])))
	dg = m.G22
	if br != dg {
		goto ap
	}
ao:
	bt = m.Env.PyDict_Size(m, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu <= 1073741823 {
		goto aq
	}
	O = e
	aP = bt
	aQ = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	k = O
	bB = aP
	bC = aQ
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bF = b + 92
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	i = P
	l = P
	n = P
J:
	dk = Fn9372(m, k, bB, b+108, b+100, b+104, bC)
	a = m.M
	switch dk + 1 {
	case 0:
		E = d
		F = i
		G = c
		H = l
		I = k
		J = n
		K = 154
		goto g
	case 1:
		goto as
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK + 1
at:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = m.G28
	if dl == dm {
		goto au
	}
	o = 0
	r = f
	ah = -2147483648
	ai = bF
w:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	s = Fn9204(m, r, ai, ah, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if o == aT {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if s != 0 {
		goto av
	}
	E = d
	F = i
	G = c
	H = Q
	I = k
	J = f
	K = 155
	goto g
L:
	k = q
	bB = 0
	bC = bw
	goto ar
ap:
	if bs == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+88, int32(-2147483647), bw)
	a = m.M
	if q != 0 {
		goto ax
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	A = d
	B = c
	C = bx
	D = L
	goto b
aq:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + bv
	O = e
	aP = bt
	aQ = bv
	goto H
h:
	O = af
	aP = ag
	aQ = 0
	goto H
aw:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	af = dj
	ag = 0
	goto h
ax:
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = m.G21
	if by == dh {
		goto L
	}
	di = m.G20
	if by == di {
		goto L
	}
	aN = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aO = 0
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		af = aN
		ag = aO
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		af = aN
		ag = aO
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	af = aN
	ag = aO
	goto h
M:
	E = d
	F = s
	G = c
	H = Q
	I = k
	J = f
	K = 157
	goto g
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
ay:
	T = d
	U = i
	V = c
	W = l
	X = d
	Y = n
	goto X
au:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
az:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bM + 1
aA:
	aR = 1
	aS = b + 88
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = x
	r = R
	ah = aR
	ai = aS
	goto w
av:
	if i == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dn = m.G5
	if s == dn {
		i = s
		l = Q
		n = f
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G28
	if do == dp {
		goto aC
	}
	p = 0
	aj = -2147483646
	t = c
	ak = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	b0 = 0
	z = Fn9204(m, t, ak, aj, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if p == b0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	if z == b5 {
		goto M
	}
	dq = m.Env.PyObject_SetItem(m, d, z, s)
	a = m.M
	if dq < 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i = s
	l = Q
	n = f
	goto J
aC:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bW + 1
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aU = 3
	aV = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = S
	aj = aU
	t = y
	ak = aV
	goto z
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cC, b, aK, am, an, aL, ao, aM, ap, aN, aq, cD, cE, aO, cF int32
	var aP, cG, aQ, P, cH, ar, cI, Q, aR, as, at, aS, au, aT, cJ, aU int32
	var cK, aV, B, cL, aW, aX, cM, cN, cO, k, C, l, t, cP, av, u int32
	var cQ, aY, aw, aZ, ax, a0, cR, v, c, d, cS, a1, cT, a2, cU, cV int32
	var e, a3, a4, a5, a6, cW, cX, cY, cZ, f, R, a7, c0, c1, D, E int32
	var a8, a9, ay, az, ba, bb, S, n, T, w, aA, o, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, c2, bm, bn, F, c3, x, p, c4, bo, c5 int32
	var c6, c7, c8, c9, aB, bp, aC, bq, da, br, aD, bs, db, dc, aE, dd int32
	var U, bt, V, bu, bv, de, bw, df, bx, W, by, bz, bA, bB, bC, bD int32
	var bE, dg, aF, dh, G, bF, bG, X, bH, bI, bJ, bK, bL, aG, bM, bN int32
	var bO, aH, bP, di, dj, dk, dl, dm, bQ, g, dn, bR, do, bS, dp, dq int32
	var A, dr, ds, H, I, bT, bU, aI, aJ, bV, bW, q, y, Y, Z, bX int32
	var r, bY, bZ, b0, b1, b2, b3, b4, dt, du, b5, dv, b6, dw, dx, s int32
	var dy, b7, b8, b9, ca, cb, dz, dA, cc, cd, dB, aa, ce, dC, cf, cg int32
	var ch, ci, cj, ck, h, i, cl, ab, ac, ad, J, K, L, cm, cn, j int32
	var z, ae, co, cp, af, cq, cr, ag, cs, ct, cu, ah, dD, dE, dF, ai int32
	var cv, cw, aj, cx, cy, ak, cz, cA, cB, N, O int32
	var dG, dH int64
	_, _, _ = cL, cO, dF
	al = 0
	cC = m.G0
	b = cC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == al {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto i
	}
	if am == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = B + 4318
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, B+88888, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	cB = m.G1
	Fn9206(m, cB+6849, 224, cB+2134)
	a = m.M
	N = b
	O = 0
f:
	m.G0 = N + 96
	return O
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 6974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 18628
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+88888, b+32)
	a = m.M
	goto i
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(t)+92))
	av = cP
ae:
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	if u == 0 {
		goto af
	}
	cQ = m.G5
	if u != cQ {
		goto ag
	}
af:
	aY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aY != 0 {
		av = aY
		goto ae
	}
	aw = 0
	v = aw
	c = aw
	d = aw
ah:
	cS = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[303])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a2 == 0 {
		goto ai
	}
	cU = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	e = cU
aj:
	if e == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	if a5 == 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto G
	}
	cW = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, e, C)
	a = m.M
	f = cW
H:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto ak
	}
	if 1073741823 < R {
		goto I
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = m.G28
	if c0 == c1 {
		goto al
	}
	S = -2147483648
	n = 0
	T = b + 84
	w = f
l:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	o = Fn9204(m, w, T, S, aA)
	a = m.M
	if n == aA {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	if o == 0 {
		goto c
	}
	if d == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	c2 = m.G5
	if o == c2 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm <= 1073741823 {
		goto am
	}
	ab = o
	ac = b
	ad = o
K:
	if ab == 0 {
		j = ac
		z = ad
		goto q
	}
	J = ab
	K = ac
	L = ad
L:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		j = K
		z = L
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		j = K
		z = L
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = K
	z = L
q:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if ae == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if af == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if ag == 0 {
		N = j
		O = z
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		N = j
		O = z
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		N = j
		O = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = j
	O = z
	goto f
B:
	switch l2 + -2 {
	case 0:
		as = al
		goto M
	case 1:
		goto an
	default:
		goto Z
	}
C:
	aq = 0
	cD = m.G1
	cE = Fn9333(m, l3, l1+l2<<2, b+80, aq, b+64, l2, am, cD+6974, aq)
	a = m.M
	if cE < aq {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		P = aO
		goto ao
	}
	cF = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aP {
		goto ap
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	P = aQ
ao:
	if 1 < uint32(l2) {
		k = P
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cH == 0 {
		cu = l2
		goto F
	}
	ar = l2 + 1
	if ar == 2 {
		k = P
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+64+ar<<2)))
	if cI == 0 {
		cu = ar
		goto F
	}
	k = P
	goto b
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto C
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto D
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	goto E
M:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if as != 0 {
		k = as
		goto b
	}
	cJ = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aU {
		goto av
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aU + 1
av:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	k = aV
	goto b
an:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	as = Q
	goto M
aa:
	aW = B + 5029
	goto ab
ac:
	aX = 2
	goto ad
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
ay:
	cR = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	c = cR
	d = ax
	goto ah
ai:
	cV = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	e = cV
	goto aj
a:
	cl = m.G1
	Fn9206(m, cl+6849, h, cl+2134)
	a = m.M
	ab = i
	ac = b
	ad = 0
	goto K
N:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	h = ci
	i = cj
	goto a
t:
	dn = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[307])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bS == 0 {
		goto az
	}
	dp = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l, bR)
	a = m.M
	A = dp
aA:
	if A == 0 {
		aa = g
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ds = m.G28
	if dr == ds {
		goto aB
	}
	q = 0
	y = g
	Y = b + 80 | 4
	Z = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bX = 0
	r = Fn9204(m, y, Y, Z, bX)
	a = m.M
	if q == bX {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b4 = 230
	dt = m.G5
	if r == 0 {
		h = b4
		i = dt
		goto a
	}
	du = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[303])))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if b6 == 0 {
		goto aC
	}
	dw = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l, b5)
	a = m.M
	s = dw
aD:
	if s == 0 {
		goto R
	}
	dy = m.Env.PyObject_SetItem(m, s, C, r)
	a = m.M
	if dy < 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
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
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	dz = m.G5
	if 1073741823 < cb {
		J = dz
		K = b
		L = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cb + 1
	dA = m.G5
	J = dA
	K = b
	L = k
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = bm + 1
	ab = o
	ac = b
	ad = o
	goto K
aE:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto U
	}
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.G5
	dl = m.Env.PyErr_GivenExceptionMatches(m, bP, dj)
	a = m.M
	if dl != 0 {
		goto aF
	}
	h = 230
	i = dk
	goto a
g:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = v
	if X == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bL = 226
	aG = 0
	if c == aG {
		h = bL
		i = aG
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		h = bL
		i = aG
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	bO = 226
	aH = 0
	if bN == aH {
		ci = bO
		cj = aH
		ck = c
		goto N
	}
	h = bO
	i = aH
	goto a
d:
	bE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[308])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[309])))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aF, dh)
	a = m.M
	if G == 0 {
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		g = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	g = G
	goto t
c:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	c3 = m.G46
	if F == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c3)))
	if x != p {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	V = F
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	de = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bw {
		goto aI
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	if W == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if c == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
G:
	if a4 == 0 {
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if cX != 0 {
		cY = Fn9359(m, e, C)
		a = m.M
		f = cY
		goto H
	}
aJ:
	cZ = Fn9360(m, e, C)
	a = m.M
	f = cZ
	goto H
ak:
	if 1073741823 < R {
		goto c
	}
	bn = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
al:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
aL:
	ay = 1
	az = b + 80
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		S = ay
		n = E
		T = az
		w = D
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		S = ay
		n = E
		T = az
		w = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = ay
	n = E
	T = az
	w = D
	goto l
aG:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bo&67108864 == 0 {
		goto aM
	}
	c5 = Fn9342(m, x, p)
	a = m.M
	aE = c5
V:
	if aE == 0 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+88))
	U = dd
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = bt
	if U == bt {
		goto y
	}
	V = U
	goto aH
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto h
	}
	if -1 < bo {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if c8&1073741824 == 0 {
		goto h
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if c9&64 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aB == 0 {
		goto aN
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bp < 1 {
		goto g
	}
	aC = aB + 16
	bq = bp
aO:
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if da == p {
		U = F
		goto W
	}
	br = bq + -1
	if br == 0 {
		goto g
	}
	aC = aC + 4
	bq = br
	goto aO
h:
	dc = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aE = dc
	goto V
aN:
	aD = x
aP:
	if aD == 0 {
		goto aQ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bs != p {
		aD = bs
		goto aP
	}
	U = F
	goto W
aQ:
	db = m.G18
	aE = base.B2i32(p == db)
	goto V
U:
	dm = m.G5
	bQ = Fn9209(m, aF)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto t
	}
	h = 230
	i = dm
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
az:
	dq = m.Env.PyObject_GetAttr(m, l, bR)
	a = m.M
	A = dq
	goto aA
O:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	dC = m.G5
	if ce <= 1073741823 {
		goto aR
	}
	h = 230
	i = dC
	goto a
aB:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
aS:
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
aT:
	aI = 4
	aJ = b + 80
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		q = I
		y = H
		Y = aJ
		Z = aI
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		q = I
		y = H
		Y = aJ
		Z = aI
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = I
	y = H
	Y = aJ
	Z = aI
	goto u
aC:
	dx = m.Env.PyObject_GetAttr(m, l, b5)
	a = m.M
	s = dx
	goto aD
R:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	dB = m.G5
	if s == 0 {
		h = b4
		i = dB
		goto a
	}
	aa = s
	goto O
aR:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	cg = 230
	ch = m.G5
	if cf != 0 {
		h = cg
		i = ch
		goto a
	}
	ci = cg
	cj = ch
	ck = aa
	goto N
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, ab, aX, ay, aY, az, aZ, aA, cK, cL, aB, a0, aC int32
	var a1, ac, cM, cN, cO, aD, cP, cQ, a2, aE, aF, a3, cR, a4, a5, aG int32
	var u, v, cS, cT, cU, cV, a6, cW, h, aH, a7, cX, cY, w, a8, a9 int32
	var cZ, c0, j, ad, aI, c1, ba, aJ, ae, bb, c, bc, bd, be, aK, c2 int32
	var c3, d, bf, bg, aL, bh, c4, bi, c5, bj, c6, c7, g, L, bk, N int32
	var c8, c9, e, bl, aM, bm, bn, bo, bp, da, bq, db, dc, dd, br, de int32
	var df, bs, dg, bt, bu, bv, bw, q, bx, by, dh, di, aN, aO, bz, bA int32
	var dj, af, ag, O, aP, aQ, k, bB, bC, bD, bE, bF, P, i, l, n int32
	var dk, f, bG, bH, Q, bI, bJ, bK, dl, dm, x, R, bL, bM, aR, aS int32
	var bN, bO, o, r, ah, ai, aT, s, bP, bQ, bR, bS, bT, bU, dn, bV int32
	var do, dp, y, S, bW, bX, aU, aV, bY, bZ, p, aj, t, ak, b0, z int32
	var b1, b2, b3, b4, b5, dq, b6, b7, b8, b9, ca, A, B, C, D, cb int32
	var E, F, G, H, I, J, K, cc, cd, al, am, an, ao, ap, aq, ar int32
	var ce, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, co, T, U, V, W int32
	var X, Y, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, at, cz, cA, au int32
	var cB, cC, Z, av, dr, ds, dt, aw, cD, cE, ax, cF, cG, cH, aa int32
	var du int64
	_, _, _ = cO, dd, dt
	cI = m.G0
	b = cI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	if l3 == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto c
	}
	if ab == 0 {
		goto B
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto C
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 18628
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+88888, b+16)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	cH = m.G1
	Fn9206(m, cH+62442, 347, cH+2134)
	a = m.M
	aa = 0
e:
	m.G0 = b + 112
	return aa
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 62547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 18628
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+88888, b+48)
	a = m.M
	goto c
T:
	Z = u + 2
	goto a
U:
	Z = u + 3
	goto a
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[301])))
	w = Fn9193(m, cY, b+88, 1)
	a = m.M
	if w != 0 {
		goto V
	}
	a8 = 0
	A = a8
	B = aH
	C = a8
	D = 348
b:
	cb = 0
	al = A
	am = cb
	an = B
	ao = C
	ap = cb
	aq = D
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cg = am
	ch = an
	ci = ao
	cj = al
	ck = ap
	cl = aq
W:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	co = m.G1
	Fn9206(m, co+62442, cl, co+2134)
	a = m.M
	T = 0
	U = cg
	V = ch
	W = ci
	X = cj
	Y = ck
X:
	if V == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if W == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		aa = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		aa = T
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		aa = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aa = T
	goto e
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aG = l2
		goto Y
	}
	aE = l2
	aF = b + 80 + l2<<2
	a3 = a2
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cR == 0 {
		Z = aE
		goto a
	}
	a4 = aE + 1
	a5 = a3 + -1
	if a5 != 0 {
		aE = a4
		aF = aF + 4
		a3 = a5
		goto Z
	}
	aG = a4
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 80 + aG<<2
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if cS == 0 {
		Z = u
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cT != 0 {
		goto ab
	}
	Z = u + 1
	goto a
Q:
	aD = 0
	cP = m.G1
	cQ = Fn9333(m, l3, aX, b+88, aD, b+80, l2, ab, cP+62547, aD)
	a = m.M
	if cQ < aD {
		goto c
	}
	goto D
B:
	if l2 != 2 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto f
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = 0
	cK = m.G1
	cL = Fn9333(m, l3, aX, b+88, aA, b+80, l2, ab, cK+62547, aA)
	a = m.M
	if cL < aA {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto C
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cU == 0 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cV == 0 {
		goto U
	}
	a6 = u + 4
	if a6 != 2 {
		u = a6
		v = v + 16
		goto aa
	}
	goto f
g:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = E
	am = F
	an = G
	ao = H
	ap = J
	aq = K
	goto j
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[300])))
	j = Fn9194(m, w, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		ad = 0
		E = ad
		F = ad
		G = a9
		H = ad
		I = w
		J = ad
		K = 348
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c1 != 0 {
		aJ = aI
		ae = 0
		goto E
	}
	if aI <= 1073741823 {
		goto ag
	}
	c = j
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
ah:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = m.Env.PyObject_VectorcallMethod(m, c3, b+88, int32(-2147483647), aK)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto ai
	}
	aL = 0
	cg = aK
	ch = c
	ci = aL
	cj = aL
	ck = aL
	cl = 349
	goto W
E:
	if 1073741823 < aJ {
		c = ae
		goto s
	}
	bb = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		c = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto s
ag:
	ba = aI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	aJ = ba
	ae = j
	goto E
ai:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	c4 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[303])))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bj == bh {
		goto aj
	}
	c6 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	g = c6
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	L = 350
	if g != 0 {
		goto al
	}
	A = d
	B = c
	C = 0
	D = L
	goto b
aj:
	c7 = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	g = c7
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
am:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	e = m.Env.PyObject_VectorcallMethod(m, c9, b+88, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto t
	}
	aM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bn = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm
an:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if e == bp {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	da = m.G5
	if e == da {
		bq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 13808
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+89139, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[304])))
	dg = m.G22
	if br != dg {
		goto ap
	}
ao:
	bt = m.Env.PyDict_Size(m, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu <= 1073741823 {
		goto aq
	}
	O = e
	aP = bt
	aQ = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	k = O
	bB = aP
	bC = aQ
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bF = b + 92
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	i = P
	l = P
	n = P
J:
	dk = Fn9372(m, k, bB, b+108, b+100, b+104, bC)
	a = m.M
	switch dk + 1 {
	case 0:
		E = d
		F = i
		G = c
		H = l
		I = k
		J = n
		K = 350
		goto g
	case 1:
		goto as
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK + 1
at:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = m.G28
	if dl == dm {
		goto au
	}
	o = 0
	r = f
	ah = -2147483648
	ai = bF
w:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	s = Fn9204(m, r, ai, ah, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if o == aT {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if s != 0 {
		goto av
	}
	E = d
	F = i
	G = c
	H = f
	I = k
	J = Q
	K = 351
	goto g
L:
	k = q
	bB = 0
	bC = bw
	goto ar
ap:
	if bs == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+88, int32(-2147483647), bw)
	a = m.M
	if q != 0 {
		goto ax
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	A = d
	B = c
	C = bx
	D = L
	goto b
aq:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + bv
	O = e
	aP = bt
	aQ = bv
	goto H
h:
	O = af
	aP = ag
	aQ = 0
	goto H
aw:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	af = dj
	ag = 0
	goto h
ax:
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = m.G21
	if by == dh {
		goto L
	}
	di = m.G20
	if by == di {
		goto L
	}
	aN = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aO = 0
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		af = aN
		ag = aO
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		af = aN
		ag = aO
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	af = aN
	ag = aO
	goto h
M:
	E = d
	F = s
	G = c
	H = f
	I = k
	J = Q
	K = 353
	goto g
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
ay:
	T = d
	U = i
	V = c
	W = l
	X = d
	Y = n
	goto X
au:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
az:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bM + 1
aA:
	aR = 1
	aS = b + 88
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = x
	r = R
	ah = aR
	ai = aS
	goto w
av:
	if i == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dn = m.G5
	if s == dn {
		i = s
		l = f
		n = Q
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G28
	if do == dp {
		goto aC
	}
	p = 0
	aj = -2147483646
	t = c
	ak = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	b0 = 0
	z = Fn9204(m, t, ak, aj, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if p == b0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	if z == b5 {
		goto M
	}
	dq = m.Env.PyObject_SetItem(m, d, s, z)
	a = m.M
	if dq < 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i = s
	l = f
	n = Q
	goto J
aC:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bW + 1
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aU = 3
	aV = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = S
	aj = aU
	t = y
	ak = aV
	goto z
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cn, b, as, P, at, aa, au, ab, av, ac, aw, co, cp, ad, ax int32
	var ae, ay, af, az, Q, cq, cr, cs, ct, cu, aA, aB, ag, ah, cv, ai int32
	var aj, y, z, cw, cx, cy, cz, aC, A, c, aD, k, cA, aE, cB, aF int32
	var cC, cD, d, aG, cE, cF, cG, cH, aH, aI, aJ, cI, ak, aK, cJ, cK int32
	var p, cL, al, cM, aL, aM, am, cN, an, cO, aN, aO, cP, cQ, B, cR int32
	var cS, ao, aP, aQ, aR, cT, cU, aS, F, aT, cV, aU, cW, aV, aW, aX int32
	var aY, cX, aZ, cY, a0, cZ, c0, a1, l, o, a2, c1, c2, e, a3, a4 int32
	var a5, a6, a7, c3, c4, n, a8, a9, ba, R, bb, c5, bc, bd, q, c6 int32
	var c7, be, bf, bg, bh, r, bi, c8, G, c9, da, db, dc, dd, f, bj int32
	var bk, bl, bm, bn, bo, bp, bq, S, br, de, bs, bt, s, df, H, bu int32
	var bv, bw, bx, by, dg, bz, bA, bB, bC, t, bD, dh, I, di, dj, dk int32
	var dl, dm, J, bE, bF, dn, do, u, bG, bH, bI, bJ, K, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, w, x, bW, bX, bY, bZ int32
	var b0, b1, b2, g, h, i, j, b3, C, L, D, E, b4, b5, b6, b7 int32
	var b8, b9, T, ca, cb, U, cc, cd, V, ce, cf, N, W, dp, dq, dr int32
	var X, cg, ch, Y, ci, cj, Z, ck, cl, cm, O int32
	var ds, dt, ap, aq int64
	_, _, _, _ = cs, c6, df, dr
	ar = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == ar {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 49623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+88888, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	cm = m.G1
	Fn9467(m, cm+49607, 1903, cm+2593)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 49623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 18628
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+88888, b+32)
	a = m.M
	goto d
U:
	N = z + 2
	goto b
V:
	N = z + 3
	goto b
W:
	N = l2 + ah
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
X:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[312])))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aF == 0 {
		goto Y
	}
	cC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, A, aE)
	a = m.M
	d = cC
Z:
	if d != 0 {
		goto aa
	}
	aG = 0
	g = aG
	h = c
	i = aG
	j = 1906
a:
	b3 = m.G1
	Fn9467(m, b3+49607, j, b3+2593)
	a = m.M
	C = g
	L = h
	D = i
	E = 0
s:
	if C == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		O = E
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		O = E
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		O = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = E
	goto f
u:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		aj = l2
		goto ab
	}
	ag = b + 80 + l2<<2
	ah = 0
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cv == 0 {
		goto W
	}
	ai = ah + 1
	if aB^ai != 3 {
		ag = ag + 4
		ah = ai
		goto ac
	}
	aj = l2 + ai
ab:
	if uint32(l2) < 3 {
		goto g
	}
	y = b + 80 + aj<<2
	z = aj
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if cw == 0 {
		N = z
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cx != 0 {
		goto ae
	}
	N = z + 1
	goto b
R:
	ct = m.G1
	cu = Fn9620(m, l3, at, b+64, b+80, l2, P, ct+49623)
	a = m.M
	if cu < 0 {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	co = m.G1
	cp = Fn9620(m, l3, at, b+64, b+80, l2, P, co+49623)
	a = m.M
	if cp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto q
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto r
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cz == 0 {
		goto V
	}
	aC = z + 4
	if aC != 3 {
		y = y + 16
		z = aC
		goto ad
	}
	goto g
Y:
	cD = m.Env.PyObject_GetAttr(m, A, aE)
	a = m.M
	d = cD
	goto Z
aa:
	cE = m.G11
	if d == cE {
		goto v
	}
	cF = m.G12
	if d == cF {
		goto v
	}
	cG = m.G5
	if d != cG {
		goto al
	}
v:
	cH = m.G11
	aJ = base.B2i32(d == cH)
am:
	if aJ != 0 {
		l = d
		o = 0
		goto w
	}
	cI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[313])))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		p = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[313])))
	p = cK
an:
	cL = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < al {
		aM = al
		goto ao
	}
	cM = m.G10
	aL = al + 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL
	aM = aL
ao:
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if am == -1 {
		ao = aM
		goto ap
	}
	cN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[314])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cO)+52))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO == 0 {
		goto x
	}
	cP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, an, am)
	a = m.M
	B = cP
aq:
	if B != 0 {
		goto ar
	}
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ao = cS
ap:
	if 1073741823 < ao {
		goto y
	}
	aP = m.G10
	aQ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = 1909
	if aQ == 0 {
		bY = d
		bZ = c
		b0 = p
		b1 = aP
		b2 = aR
		goto z
	}
	g = d
	h = c
	i = p
	j = aR
	goto a
al:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto am
	}
	g = d
	h = c
	i = aH
	j = 1907
	goto a
z:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	g = bY
	h = bZ
	i = b0
	j = b2
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bY = l
	bZ = v
	b0 = o
	b1 = w
	b2 = x
	goto z
A:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	v = bT
	w = bU
	x = bV
	goto c
as:
	bQ = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	bR = 1915
	if bQ != 0 {
		v = f
		w = k
		x = bR
		goto c
	}
	bS = K
	bT = f
	bU = k
	bV = bR
	goto A
at:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP <= 1073741823 {
		goto au
	}
	C = l
	L = u
	D = o
	E = u
	goto s
n:
	bK = 1915
	bL = m.G1
	Fn9467(m, bL+21508, bK, bL+2593)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if bM <= 1073741823 {
		goto as
	}
	v = f
	w = k
	x = bK
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
av:
	dh = m.G2
	I = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[315])))
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[316])))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[317])))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[318])))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[319])))
	J = Fn9633(m, di, dh+5239, dj, t, dk, dl, dm)
	a = m.M
	if J == 0 {
		K = t
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if u != 0 {
		goto at
	}
	g = l
	h = f
	i = o
	j = 1915
	goto a
G:
	dg = *(*int32)(unsafe.Add(a, uint32(S)+152))
	bz = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, S, 0)
	a = m.M
	if bz != 0 {
		t = bz
		goto C
	}
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		K = bA
		goto n
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	K = bC
	goto n
o:
	bu = 1913
	bv = m.G1
	Fn9467(m, bv+21508, bu, bv+2593)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		v = e
		w = n
		x = bu
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	by = 1913
	if bx == 0 {
		bS = H
		bT = e
		bU = n
		bV = by
		goto A
	}
	v = e
	w = n
	x = by
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aw:
	c8 = m.G2
	G = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[315])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[321])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[317])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[318])))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[319])))
	f = Fn9633(m, c9, c8+5238, da, r, db, dc, dd)
	a = m.M
	if f == 0 {
		H = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ax:
	bq = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[322])))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[323])))
	if br < 1 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if de != 28 {
		goto G
	}
	bs = m.G1
	bt = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[323]))) = bt
	s = *(*int32)(unsafe.Add(a, uint32(bs+836212+bt<<2)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(s))) = aq
	df = m.Env.PyObject_Init(m, s, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	t = s
	goto C
ay:
	g = F
	h = c
	i = p
	j = 1910
	goto a
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if e != 0 {
		goto aA
	}
	g = l
	h = c
	i = o
	j = 1911
	goto a
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[312])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if a0 == 0 {
		goto aC
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, A, aZ, F)
	a = m.M
	a1 = cZ
aD:
	if a1 < 0 {
		goto ay
	}
	l = F
	o = p
	goto w
y:
	g = d
	h = c
	i = p
	j = 1909
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[326])))
	aS = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	F = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto N
	}
	cV = m.G10
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU
	if aU != 0 {
		goto N
	}
	cW = m.G10
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto O
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if F != 0 {
		goto aB
	}
	goto y
x:
	cQ = Fn9818(m, an, am)
	a = m.M
	B = cQ
	goto aq
aC:
	c0 = m.Env.PyObject_SetAttr(m, A, aZ, F)
	a = m.M
	a1 = c0
	goto aD
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if n == 0 {
		g = l
		h = e
		i = o
		j = 1913
		goto a
	}
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[328])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[329])))
	if bb < 1 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c5 == 28 {
		bc = m.G1
		bd = bb + -1
		*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[329]))) = bd
		q = *(*int32)(unsafe.Add(a, uint32(bc+836212+bd<<2)+uint32(_consts[330])))
		*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = ap
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(q))) = ap
		c6 = m.Env.PyObject_Init(m, q, R)
		a = m.M
		m.Env.PyObject_GC_Track(m, q)
		a = m.M
		r = q
		goto H
	}
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+152))
	be = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if be != 0 {
		r = be
		goto H
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		H = bf
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	H = bh
	goto o
au:
	*(*int32)(unsafe.Add(a, uint32(u))) = bP + 1
	C = l
	L = u
	D = o
	E = u
	goto s
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ax, ch, P, ay, ac, az, ad, aA, ci, cj, ae, aB, af, aC int32
	var Q, ck, cl, cm, cn, co, aD, ag, ah, aE, cp, aF, aG, ai, x, y int32
	var cq, cr, cs, ct, aH, c, aI, aj, aJ, cu, cv, g, aK, aL, cw, s int32
	var cx, cy, ak, cz, cA, cB, aM, al, cC, cD, cE, aN, aO, cF, k, cG int32
	var cH, cI, cJ, cK, am, aP, aQ, aR, aS, aT, z, aU, aV, aW, cL, cM int32
	var R, cN, cO, D, aX, aY, aZ, a0, a1, cP, cQ, f, a2, a3, a4, cR int32
	var cS, a5, cT, an, a6, cU, cV, cW, cX, a7, a8, d, a9, ba, cY, cZ int32
	var ao, S, bb, bc, bd, be, l, bf, bg, c0, ap, c1, E, bh, bi, c2 int32
	var c3, c4, bj, i, c5, bk, c6, bl, c7, c8, j, T, bm, bn, bo, c9 int32
	var da, F, bp, bq, db, dc, aq, ar, br, bs, bt, bu, bv, A, G, bw int32
	var dd, de, B, bx, by, bz, bA, bB, bC, e, U, as, at, au, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, df, dg, bM, bN, av, bO, h, dh, bP int32
	var aw, di, dj, bQ, dk, dl, dm, dn, bR, V, bS, bT, H, I, t, bU int32
	var bV, bW, W, bX, bY, J, K, L, bZ, n, o, p, q, b0, b1, u int32
	var v, w, b2, b3, b4, b5, C, b6, r, X, b7, b8, Y, b9, ca, N int32
	var Z, do, dp, dq, aa, cb, cc, ab, cd, ce, cf, O int32
	var dr int64
	_, _ = cm, dq
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	dr = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto w
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+88888, b)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	cf = m.G1
	Fn10295(m, cf+51013, 150, cf+1741)
	a = m.M
	O = 0
i:
	m.G0 = b + 80
	return O
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto h
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 18628
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Z+88888, b+32)
	a = m.M
	goto g
W:
	N = x + 2
	goto b
X:
	N = x + 3
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if g != 0 {
		goto Z
	}
	C = 153
c:
	b6 = m.G1
	Fn10295(m, b6+51013, C, b6+1741)
	a = m.M
	r = 0
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		O = r
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		O = r
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = r
	goto i
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		ai = l2
		goto aa
	}
	ag = l2
	ah = b + 56 + l2<<2
	aE = aD
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cp == 0 {
		N = ag
		goto b
	}
	aF = ag + 1
	aG = aE + -1
	if aG != 0 {
		ag = aF
		ah = ah + 4
		aE = aG
		goto ab
	}
	ai = aF
aa:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ai
	y = b + 56 + ai<<2
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		N = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cr != 0 {
		goto ad
	}
	N = x + 1
	goto b
T:
	cn = m.G1
	co = Fn10385(m, l3, ay, b+64, b+56, l2, P, cn+51068)
	a = m.M
	if co < 0 {
		goto g
	}
	goto z
w:
	if l2 != 2 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ci = m.G1
	cj = Fn10385(m, l3, ay, b+64, b+56, l2, P, ci+51068)
	a = m.M
	if cj < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
U:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto x
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if ct == 0 {
		goto X
	}
	aH = x + 4
	if aH != 2 {
		x = aH
		y = y + 16
		goto ac
	}
	goto j
Z:
	cw = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[335])))
	cx = m.G5
	if s != cx {
		goto ai
	}
	cy = m.G5
	if g != cy {
		goto l
	}
r:
	z = 0
d:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if z == 0 {
		goto aj
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	R = 154
	cN = m.G38
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	D = Fn10302(m, cO, b+68, -2147483647)
	a = m.M
	if D == aW {
		C = R
		goto c
	}
	aX = 0
	Fn10329(m, D, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		C = R
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		C = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	C = R
	goto c
m:
	if v == 0 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto s
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if w == 0 {
		r = u
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		r = u
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		r = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = u
	goto k
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		u = n
		v = p
		w = q
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		u = n
		v = p
		w = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = n
	v = p
	w = q
	goto m
e:
	bZ = m.G1
	Fn10295(m, bZ+51013, J, bZ+1741)
	a = m.M
	n = a4
	o = f
	p = K
	q = L
	goto a
B:
	bY = 0
	J = bX
	K = bY
	L = bY
	goto e
n:
	J = W
	K = d
	L = l
	goto e
t:
	W = 166
	goto n
f:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	bW = m.G1
	Fn10295(m, bW+51013, H, bW+1741)
	a = m.M
	n = 0
	o = f
	p = d
	q = I
	goto a
u:
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if bP == 0 {
		goto ak
	}
	aw = 168
	di = m.G1
	dj = m.Env.Py_EnterRecursiveCall(m, di+9520)
	a = m.M
	if dj != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, aj, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		V = bQ
		goto D
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	dl = m.G1
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+36487)
	a = m.M
	H = aw
	I = e
	t = h
	goto f
al:
	av = 166
	if 1073741823 < T {
		W = av
		goto n
	}
	bO = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		W = av
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = av
	goto n
am:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = m.G21
	if df != dg {
		goto an
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		h = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	h = e
	goto u
G:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	bG = m.G1
	Fn10295(m, bG+51013, bD, bG+1741)
	a = m.M
	bH = 0
	if as != 0 {
		n = bH
		o = as
		p = at
		q = au
		goto a
	}
	u = bH
	v = at
	w = au
	goto m
l:
	k = m.Env.PyObject_RichCompare(m, g, s, int32(3))
	a = m.M
	if k != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = 0
	U = g
	as = aS
	at = aT
	au = aT
	bD = 153
	goto G
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G27
	if ak == cz {
		goto l
	}
	cA = m.G26
	if ak != cA {
		goto aq
	}
	if g == s {
		goto r
	}
	goto l
aq:
	cB = m.G32
	if ak != cB {
		goto l
	}
	if g == s {
		z = 0
		goto d
	}
	aM = 1
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if al != cC {
		z = aM
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cD != cE {
		z = aM
		goto d
	}
	aN = 1
	if al == aN {
		goto r
	}
	aO = 16
	cF = m.Env.Memcmp(m, g+aO, s+aO, al)
	a = m.M
	if cF != 0 {
		z = aN
		goto d
	}
	goto r
ao:
	cG = m.G11
	if k == cG {
		goto I
	}
	cH = m.G12
	if k == cH {
		goto I
	}
	cI = m.G5
	if k != cI {
		goto ar
	}
I:
	cJ = m.G11
	am = base.B2i32(k == cJ)
as:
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
	if aR <= am {
		z = am
		goto d
	}
	aS = aR
	goto ap
ar:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	am = cK
	goto as
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		C = 156
		goto c
	}
	a4 = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[338])))
	a5 = Fn10411(m, f, cS)
	a = m.M
	if !(a4 <= a5) {
		bX = 157
		goto B
	}
	if a5 == 0 {
		goto au
	}
	cT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[337])))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		d = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[337])))
	d = cV
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
av:
	ba = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ao = 0
	S = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), ao)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if S != 0 {
		goto aw
	}
	J = 161
	K = d
	L = ao
	goto e
au:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = m.G26
	if cW != cX {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		d = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
	d = f
	goto o
ax:
	a8 = m.Env.PyNumber_Long(m, f)
	a = m.M
	if a8 != 0 {
		d = a8
		goto o
	}
	bX = 160
	goto B
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		J = 163
		K = d
		L = ao
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[340])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[341])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		i = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	i = E
N:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[342])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, i, bk)
	a = m.M
	j = c7
aB:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto al
	}
	if 1073741823 < T {
		goto O
	}
	bm = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aC:
	bo = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if F != 0 {
		goto aD
	}
	H = 166
	I = l
	t = j
	goto f
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aE
	}
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bj = Fn10320(m, ap)
	a = m.M
	if bj == 0 {
		goto t
	}
	i = bj
	goto N
aA:
	c8 = m.Env.PyObject_GetAttr(m, i, bk)
	a = m.M
	j = c8
	goto aB
aD:
	db = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dc = m.G28
	if db == dc {
		goto aF
	}
	bv = b + 68
	A = 0
	G = j
	bw = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	B = Fn10302(m, G, bv, bw)
	a = m.M
	if A == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if B == 0 {
		goto t
	}
	e = m.Env.PyNumber_Add(m, l, B)
	a = m.M
	if e != 0 {
		goto am
	}
	U = B
	as = f
	at = d
	au = l
	bD = 166
	goto G
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bv = b + 64
	A = ar
	G = aq
	bw = 3
	goto aG
an:
	bN = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if bN != 0 {
		h = bN
		goto u
	}
	J = 168
	K = d
	L = e
	goto e
D:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = V
	o = f
	p = d
	q = e
	goto a
ak:
	bR = m.Env.PyObject_Call(m, aj, h, int32(0))
	a = m.M
	if bR != 0 {
		V = bR
		goto D
	}
	H = 168
	I = e
	t = h
	goto f
}
