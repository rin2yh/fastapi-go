//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p87"
	"unsafe"
)

func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 28168
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 20997
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, J+99579, b)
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
	Fn1806(m, ch+28145, 169, ch+1136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 28168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 20997
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, W+99579, b+32)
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
	Fn1806(m, b2+28145, d, b2+1136)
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
	cp = Fn1933(m, l3, ay, b+64, b+80, l2, I, co+28168)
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
	ck = Fn1933(m, l3, ay, b+64, b+80, l2, I, cj+28168)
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
	cO = m.G10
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
	c1 = m.G23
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
	f = Fn1802(m, w, a3, a4)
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
	c2 = m.G10
	L = 174
	if f == 0 {
		c = c2
		d = L
		goto a
	}
	c3 = m.G9
	if f == c3 {
		goto z
	}
	c4 = m.G10
	if f == c4 {
		goto z
	}
	c5 = m.G5
	if f != c5 {
		goto av
	}
z:
	c6 = m.G9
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
	di = m.G10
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
	dD = m.G10
	if 1073741823 < O {
		c = dD
		d = N
		goto a
	}
	bX = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	bY = m.G10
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
	dC = m.G10
	if K <= 1073741823 {
		goto aC
	}
	c = dC
	d = 174
	goto a
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	dB = m.G10
	if 1073741823 < bQ {
		c = dB
		d = L
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	bS = m.G10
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
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G10
	cU = m.Env.PyErr_GivenExceptionMatches(m, aU, cS)
	a = m.M
	if cU != 0 {
		goto aD
	}
	c = cT
	d = 174
	goto a
F:
	cV = m.G10
	aV = Fn1809(m, an)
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
	ds = m.G10
	N = 175
	k = Fn1799(m, dr)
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
	dy = m.G23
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
	A = Fn1802(m, z, bG, bH)
	a = m.M
	Fn1782(m, av)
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
	dz = m.G10
	if A == 0 {
		c = dz
		d = N
		goto a
	}
	bK = 0
	Fn1843(m, A, bK, bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	dA = m.G10
	if 1073741823 < bL {
		c = dA
		d = N
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	bN = m.G10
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
	c9 = m.G18
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.G10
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
	dd = m.G10
	bg = Fn1809(m, aq)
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
	dk = m.G23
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
	g = Fn1802(m, y, bp, bq)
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
	dl = m.G10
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
	dm = m.G9
	if g == dm {
		goto M
	}
	dn = m.G10
	if g == dn {
		goto M
	}
	do = m.G5
	if g != do {
		goto aQ
	}
M:
	dp = m.G9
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
	bV = m.G10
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
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 68581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 20997
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, P+99579, b)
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
	Fn2362(m, cr+68555, 1431, cr+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 68581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 20997
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ab+99579, b+32)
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
	Fn2362(m, bT+68555, d, bT+2486)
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
	dp = m.G23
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
	cv = Fn2467(m, l3, l1+l2<<2, b+96, ao, b+64, l2, al, cu+68581, ao)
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
	cW = m.G18
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a8, cX)
	a = m.M
	if cY != 0 {
		goto aB
	}
	d = 1470
	goto a
K:
	a9 = Fn2378(m, at)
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
	c4 = m.G23
	if c3 == c4 {
		goto aC
	}
	g = f
	c = 0
	bi = b + 96 | 4
	bj = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	c5 = m.G48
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
	dl = m.G18
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, by, dm)
	a = m.M
	if dn != 0 {
		goto aJ
	}
	d = 1476
	goto a
P:
	bz = Fn2378(m, az)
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
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43044
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	cT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	a7 = t + 4790
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto W
	}
	a8 = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, t+99579, b)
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
	Fn2794(m, cA+43006, 681, cA+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 43044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 20997
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, V+99579, b+32)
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
	cE = Fn2901(m, l3, l1+l2<<2, b+64, b+96, l2, ac, cD+43044)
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
	a7 = t + 5543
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
	Fn2794(m, cd+43006, aC, cd+779)
	a = m.M
	r = 0
	n = c
	goto b
r:
	cc = m.G1
	Fn2794(m, cc+43006, 697, cc+779)
	a = m.M
	r = 0
	n = j
	goto b
a:
	cb = m.G1
	Fn2794(m, cb+43006, 694, cb+779)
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
	dd = m.G23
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
	c = Fn2784(m, w, bt, bu, bv)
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
	bC = Fn2976(m, i, o)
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
	c9 = m.G18
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bn, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn2797(m, at)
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
	dl = m.G23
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
	O = Fn2784(m, l, L, N, aA)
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
	dj = m.G23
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
	K = Fn2784(m, k, I, J, bL)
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
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 44211
	cS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a3 = x + 4790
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
	a5 = x + 20997
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, x+99579, b)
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
	Fn3208(m, a8+44204, 153, a8+2168)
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
	Fn3208(m, cs+44204, z, cs+2168)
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
	Fn3208(m, cq+44204, as, cq+2168)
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
	dp = m.G23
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
	Fn3208(m, b0+44204, f, b0+2168)
	a = m.M
	h = 0
	goto b
q:
	by = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	ac = 156
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[38])))
	i = Fn3205(m, dc, b+64, 1)
	a = m.M
	if i == 0 {
		f = ac
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[37])))
	c = Fn3206(m, i, de)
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
	dg = m.G23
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
	y = Fn3214(m, p, ad, ae)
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
	c8 = m.G23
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
	cW = m.G18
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
	cG = Fn3264(m, l3, l1+l2<<2, b+64, b+56, l2, av, cF+44211)
	a = m.M
	if cG < 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS != 0 {
		ay = aS
		goto az
	}
	cH = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aT {
		goto aA
	}
	cI = m.G10
	*(*int32)(unsafe.Add(a, uint32(cI))) = aT + 1
aA:
	aU = m.G10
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 44211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 100125
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, W+99579, b+32)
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
	cN = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aZ {
		goto aE
	}
	cO = m.G10
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ + 1
aE:
	a0 = m.G10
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
	a3 = x + 5543
	goto Z
aa:
	a4 = 1
	goto ab
ac:
	a5 = x + 100125
	goto ad
O:
	aD = Fn3222(m, aC)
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
	c4 = m.G18
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, be, c5)
	a = m.M
	if c6 != 0 {
		goto aH
	}
	f = 155
	goto a
Q:
	bf = Fn3222(m, aF)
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
	di = m.G23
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
	d = Fn3214(m, q, af, ag)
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
	dl = m.G18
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
	bX = Fn3222(m, aM)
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
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cg, b, ch, ai, aj, aM, ci, cj, v, Q, ck, cl, cm, R, aN int32
	var d, S, cn, co, aO, T, cp, cq, cr, aP, aQ, y, cs, ak, w, ct int32
	var aR, al, aS, am, aT, cu, z, i, j, aU, aV, cv, cw, f, aW, aX int32
	var cx, cy, aY, aZ, a0, an, U, ao, a1, x, ap, a2, a3, a4, a5, a6 int32
	var a7, a8, V, aq, cz, o, p, cA, a9, cB, cC, cD, cE, cF, ar, ba int32
	var as, bb, cG, bc, at, bd, cH, cI, au, cJ, av, cK, q, cL, r, cM int32
	var be, cN, cO, cP, cQ, cR, aw, bf, ax, bg, cS, bh, ay, bi, cT, cU int32
	var az, cV, cW, cX, aA, A, bj, cY, cZ, s, bk, bl, bm, bn, c0, c1 int32
	var bo, c2, c3, c4, c5, bp, c6, c7, G, bq, br, W, c8, bs, bt, H int32
	var B, C, bu, X, bv, bw, bx, by, I, bz, bA, bB, c, c9, k, da int32
	var bC, db, aB, dc, bD, bE, l, dd, de, df, dg, dh, Y, bF, bG, di int32
	var J, aC, bH, aD, bI, bJ, bK, bL, K, bM, aE, aF, aG, dj, dk, aH int32
	var bN, dl, dm, L, bO, dn, do, N, bP, Z, bQ, dp, D, bR, dq, dr int32
	var t, bS, bT, aa, aI, bU, ds, dt, bV, du, dv, dw, dx, ab, dy, dz int32
	var E, bW, bX, bY, bZ, b0, b1, g, h, e, ac, b2, b3, ad, b4, b5 int32
	var ae, b6, b7, b8, b9, ca, dA, cb, cc, aJ, aK, af, ag, cd, u, n int32
	var ah, ce, cf, O, P int32
	var dB int64
	var F float64
	_, _, _, _ = cm, cr, c5, dx
	aL = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	ch = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aL {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 63648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 100125
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, T+99579, b+32)
	a = m.M
d:
	bB = m.G1
	Fn3764(m, bB+63638, 21, bB+1116)
	a = m.M
	O = 0
	P = b
h:
	m.G0 = P + 112
	return O
f:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if ah == 0 {
		O = u
		P = n
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ce {
		O = u
		P = n
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf
	if cf != 0 {
		O = u
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = u
	P = n
	goto h
C:
	if 1073741823 < aK {
		u = af
		n = ag
		goto f
	}
	cd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd
	if cd != 0 {
		u = af
		n = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	u = af
	n = ag
	goto f
c:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb <= 1073741823 {
		goto U
	}
	u = c
	n = b
	goto f
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ca = m.G1
	Fn3764(m, ca+63638, h, ca+1116)
	a = m.M
	if g != 0 {
		goto V
	}
	u = 0
	n = b
	goto f
e:
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	da = m.G5
	if k == da {
		goto D
	}
	if c == k {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = m.G34
	if bC != db {
		goto W
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(aB) {
		goto X
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_lt(F, base.F64_convert_i32_s(dc*(1-aB&3))) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[44])))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	t = m.Env.PyObject_VectorcallMethod(m, dr, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	aa = 42
	aI = 0
	if t == aI {
		g = c
		h = aa
		e = aI
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = m.G14
	if bU == ds {
		goto F
	}
	dt = m.G5
	if t == dt {
		goto F
	}
	bV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bV+20768, b+16)
	a = m.M
	g = c
	h = aa
	e = aI
	goto a
Z:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = cs
aa:
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	if w == 0 {
		goto ab
	}
	ct = m.G5
	if w != ct {
		goto ac
	}
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aR != 0 {
		ak = aR
		goto aa
	}
	al = 0
	z = al
	i = al
	j = al
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
ae:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cw, b+88, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if f == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G12
	if cx != cy {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto ag
	}
	x = f
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	if i == ap {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if j == 0 {
		c = x
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		c = x
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		c = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = x
	goto e
ah:
	if v == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+87)))
	if co&1 == S {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	c = d
	goto e
A:
	if l2 != 1 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	d = R
	goto w
B:
	ci = m.G1
	cj = Fn3804(m, l3, l1+l2<<2, b+88, b+84, l2, ai, ci+63648)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj < 0 {
		goto ah
	}
	if l2 != 0 {
		d = v
		goto w
	}
	if v != 0 {
		d = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q + 63648
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+99579, b+64)
	a = m.M
	goto d
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto B
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
ak:
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aT + 1
al:
	cu = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	i = am
	j = cu
	goto ad
j:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aq = *(*int32)(unsafe.Add(a, uint32(y)+88))
	cz = m.G4
	if aq == V {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cz)))
	if o == p {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	if a9&67108864 == 0 {
		goto am
	}
	cB = Fn3805(m, o, p)
	a = m.M
	au = cB
H:
	if au != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	av = cJ
an:
	if av == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q = cK
ao:
	cL = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(cL)))
	if q == r {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if be&67108864 == 0 {
		goto ap
	}
	cN = Fn3805(m, q, r)
	a = m.M
	az = cN
I:
	if az != 0 {
		goto b
	}
k:
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn3806(m, y, cW)
	a = m.M
	if cX != 0 {
		goto b
	}
	B = 37
	C = V
J:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	if X == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	I = 0
	if j == I {
		g = I
		h = B
		e = C
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		g = I
		h = B
		e = C
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		g = I
		h = B
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = I
	h = B
	e = C
	goto a
aq:
	if 1073741823 < an {
		goto j
	}
	a8 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
K:
	if 1073741823 < ao {
		x = U
		goto t
	}
	a1 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		x = U
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = U
	goto t
af:
	a0 = m.Env.PyNumber_Long(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if a0 == 0 {
		goto aq
	}
	U = a0
	ao = an
	goto K
ag:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	U = f
	ao = aZ
	goto K
b:
	aA = m.G1
	Fn3764(m, aA+63638, 37, aA+1116)
	a = m.M
	Fn3807(m, y, b+104, b+108, b+100)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	s = m.Env.PyObject_VectorcallMethod(m, cZ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bm = 40
	if s == 0 {
		H = bm
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c0 = m.G14
	if bn == c0 {
		goto M
	}
	c1 = m.G5
	if s == c1 {
		goto M
	}
	bo = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+20768, b)
	a = m.M
	B = bm
	C = s
	goto J
am:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+84))
	if -1 < cD {
		goto l
	}
	if -1 < a9 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cE&1073741824 == 0 {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cF&64 == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ar == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if ba < 1 {
		q = o
		goto ao
	}
	as = ar + 16
	bb = ba
at:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if cG == p {
		goto b
	}
	bc = bb + -1
	if bc == 0 {
		av = aq
		goto an
	}
	as = as + 4
	bb = bc
	goto at
l:
	cI = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	au = cI
	goto H
as:
	at = o
au:
	if at == 0 {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bd == p {
		goto b
	}
	at = bd
	goto au
av:
	cH = m.G21
	au = base.B2i32(p == cH)
	goto H
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	if -1 < cP {
		goto m
	}
	if -1 < be {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cQ&1073741824 == 0 {
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if cR&64 == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aw == 0 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bf < 1 {
		goto k
	}
	ax = aw + 16
	bg = bf
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cS == r {
		goto b
	}
	bh = bg + -1
	if bh == 0 {
		goto k
	}
	ax = ax + 4
	bg = bh
	goto ax
m:
	cU = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	az = cU
	goto I
aw:
	ay = q
ay:
	if ay == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bi == r {
		goto b
	}
	ay = bi
	goto ay
az:
	cT = m.G21
	az = base.B2i32(r == cT)
	goto I
g:
	B = H
	C = 0
	goto J
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c6 = m.G26
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	G = Fn3757(m, c7, b+92, -2147483647, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	W = 39
	if G == 0 {
		H = W
		goto g
	}
	c8 = m.G5
	Fn3808(m, G, c8)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		H = W
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		H = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = W
	goto g
O:
	if bQ == 0 {
		goto c
	}
	goto i
n:
	bQ = int32(uint32(Z) >> 31)
	goto O
z:
	if N == 0 {
		goto c
	}
	if J&2 != 0 {
		goto aA
	}
	bP = N
aB:
	Z = bP
	goto n
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = dn - do
	goto z
o:
	bO = 0
	if bO <= L {
		bQ = L
		goto O
	}
	g = c
	h = 41
	e = bO
	goto a
D:
	dl = m.Env.PyObject_RichCompare(m, c, k, int32(0))
	a = m.M
	dm = Fn3809(m, dl)
	a = m.M
	L = dm
	goto o
W:
	di = m.G12
	if bC != di {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J != aC {
		goto aD
	}
	K = int32(uint32(J) >> 3)
aE:
	if K == 0 {
		goto c
	}
	if K == 1 {
		goto aC
	}
	bM = K<<2 + 8
	aE = c + bM
	aF = K
	aG = k + bM
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = dj - dk
	if uint32(aF) < 2 {
		N = aH
		goto z
	}
	bN = -4
	if aH == 0 {
		aE = aE + bN
		aF = aF + -1
		aG = aG + bN
		goto aF
	}
	N = aH
	goto z
X:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aG
	}
	if base.F64_lt(F, float64(0)) == 0 {
		goto c
	}
	goto i
aG:
	bD = aB & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bD) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto i
	}
aI:
	bE = 0
	l = m.Env.PyObject_RichCompare(m, c, k, bE)
	a = m.M
	if l != 0 {
		goto aJ
	}
	g = c
	h = 41
	e = bE
	goto a
aH:
	if bD == 0 {
		goto i
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	dd = m.G9
	if l == dd {
		goto P
	}
	de = m.G10
	if l == de {
		goto P
	}
	df = m.G5
	if l != df {
		goto aK
	}
P:
	dg = m.G9
	Y = base.B2i32(l == dg)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		L = Y
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		L = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = Y
	goto o
aK:
	dh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dh
	goto aL
aD:
	bH = 3
	aD = J & bH
	bI = aC & bH
	if !(uint32(aD) <= uint32(bI)) {
		Z = -1
		goto n
	}
	if !(uint32(bI) <= uint32(aD)) {
		Z = 1
		goto n
	}
	bJ = 3
	bK = int32(uint32(J) >> (uint(bJ) % 32))
	bL = (bK - int32(uint32(aC)>>(uint(bJ)%32))) * (1 - aD)
	if bL != 0 {
		Z = bL
		goto n
	}
	K = bK
	goto aE
aA:
	bP = 0 - N
	goto aB
F:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	dy = m.G26
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	E = Fn3757(m, dz, b+92, -2147483647, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if E == bY {
		g = c
		h = aa
		e = ab
		goto a
	}
	bZ = 0
	Fn3808(m, E, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = aa
	e = bZ
	goto a
V:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = g
	aK = dA
	af = 0
	ag = b
	goto C
U:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	aJ = c
	aK = cc
	af = c
	ag = b
	goto C
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dR = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 33579
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 20997
	c2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	a4 = y + 4790
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto ad
	}
	a5 = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, y+99579, b)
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
	Fn5423(m, cS+33544, 354, cS+1681)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 33579
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 20997
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ah+99579, b+80)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[50])))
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
	Fn5423(m, cE+33544, w, cE+1681)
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
	cV = Fn5541(m, l3, l1+l2<<2, b+112, aq, b+128, l2, am, cU+33579, aq)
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
	a4 = y + 5543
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
	df = m.G31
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
	du = m.G32
	if bJ == du {
		goto aw
	}
	dv = m.G31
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
	ca = Fn5627(m, i, a6)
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
	da = m.G31
	if bb == da {
		goto aD
	}
	db = m.G32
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
	dK = Fn5550(m)
	a = m.M
	if dK != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	ci = m.G1
	if v != 0 {
		goto aI
	}
	cj = 20997
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci + cj
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ci+42843, b+64)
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
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[50])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[51])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[52])))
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
	dh = m.G27
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn5458(m, bo, di)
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
	dy = m.G26
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+99663, b+32)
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
	bR = 20997
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ + bR
	dB = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bQ+42843, b+48)
	a = m.M
	Z = aF
	goto i
aW:
	bR = 100125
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
	dG = Fn5547(m, dF, 2)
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
	cj = 100125
	goto aJ
}
func Fn5920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dT = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 62279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 100125
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, P+99579, b)
	a = m.M
c:
	cp = m.G1
	Fn5784(m, cp+62182, 176, cp+1243)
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
	Fn5784(m, cm+62182, v, cm+1243)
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
	aG = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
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
	ct = Fn5888(m, l3, l1+l2<<2, b+56, b+52, l2, ad, cs+62279)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 62279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 100125
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+99579, b+32)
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
	aK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[55])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[56])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[54])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[59])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[60])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[61])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[54])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[62])))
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
	cX = m.G18
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a0, cY)
	a = m.M
	if cZ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a1 = Fn5795(m, af)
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
	c9 = m.G23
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
	ai = Fn5791(m, H, bc, bd)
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
	db = m.G31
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[57])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[54])))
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
	do = m.G31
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
	bF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[58])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[57])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[54])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[59])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[54])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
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
	dO = m.G31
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[57])))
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
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b5, d, b6, j, b7, au, b8, b9, ca, cb, cc, cd, ce, r, cf, av int32
	var aw, ax, cg, ch, ay, ci, az, ab, cj, aA, ck, cl, b, cm, aB, aC int32
	var cn, co, cp, cq, cr, aD, ac, cs, aE, aF, ct, cu, cv, cw, aG, cx int32
	var u, aH, aI, aJ, cy, ad, cz, v, aK, aL, aM, aN, cA, ae, cB, w int32
	var aO, aP, cC, cD, cE, aQ, aR, cF, cG, cH, aS, f, cI, aT, af, cJ int32
	var aU, cK, cL, h, aV, aW, aX, cM, aY, ag, cN, aZ, cO, cP, k, cQ int32
	var cR, ah, ai, a0, a1, a2, a3, s, a4, a5, l, cS, n, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, Q, bi, bj, bk, bl, e, cT int32
	var bm, aj, cU, bn, cV, cW, g, cX, bo, ak, cY, bp, cZ, c0, i, c1 int32
	var bq, al, c2, br, c3, c4, o, c5, c6, am, an, bs, bt, bu, bv, p int32
	var bw, bx, t, c7, q, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, x, bM, bN, bO, bP, bQ, ao, ap, aq, ar, as, y, bR int32
	var bS, z, A, B, C, D, bT, bU, E, F, G, H, R, S, T, U int32
	var bV, bW, I, J, K, V, W, X, bX, bY, L, N, Y, Z, bZ, b0 int32
	var O, P, b1, b2, c, at, c8, b3, aa, b4 int32
	var c9, da float64
	b5 = m.G0
	d = b5 - 16
	m.G0 = d
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b6 != 0 {
		b4 = 0
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b7 = m.G5
	if l2 == b7 {
		goto K
	}
	au = 65
	if l2 == 0 {
		c = au
		goto a
	}
	b8 = m.G1
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+54604)
	a = m.M
	c = au
a:
	at = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c8 == at {
		aa = at
		goto g
	}
	b3 = m.G1
	Fn6611(m)
	a = m.M
	Fn6495(m, b3+36035, c, b3+1380)
	a = m.M
	aa = at
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6505(m, l0)
	a = m.M
	b4 = aa
J:
	m.G0 = d + 16
	return b4
K:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[63])))
	if cc == 0 {
		goto n
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[70])))
	r = Fn6604(m, ce)
	a = m.M
	if r != 0 {
		goto L
	}
	c = 66
	goto a
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		c = P
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = P
	goto a
n:
	ci = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aA == 0 {
		goto M
	}
	ck = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ab, az)
	a = m.M
	b = ck
N:
	if b != 0 {
		goto O
	}
	c = 67
	goto a
L:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = m.Env.PyObject_IsInstance(m, cf, r)
	a = m.M
	if av == -1 {
		O = r
		P = 66
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if av != 0 {
		goto n
	}
	cg = m.G37
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ay = 0
	Fn6527(m, ch, ay, ay)
	a = m.M
	c = 66
	goto a
M:
	cl = m.Env.PyObject_GetAttr(m, ab, az)
	a = m.M
	b = cl
	goto N
O:
	cm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[65])))
	if b == aB {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G12
	if aC != cn {
		goto P
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co&-6 != 8 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = base.B2i32(cp == 204)
q:
	if ac != 0 {
		goto p
	}
Q:
	cs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[71])))
	if b != aE {
		goto R
	}
	u = 1
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if u != 0 {
		goto c
	}
	aJ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[66])))
	ad = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ad, cz)
	a = m.M
	if v == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		e = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	e = v
s:
	cT = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[73])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bn == 0 {
		goto T
	}
	cV = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, aj, bm)
	a = m.M
	g = cV
U:
	if g != 0 {
		goto V
	}
	Y = 69
	Z = e
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		c = Y
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = Y
	goto a
d:
	if N == 0 {
		c = L
		goto a
	}
	Y = L
	Z = N
	goto W
t:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		L = V
		N = W
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		L = V
		N = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = V
	N = W
	goto d
e:
	if K == 0 {
		L = I
		N = J
		goto d
	}
	V = I
	W = J
	X = K
	goto t
u:
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		I = R
		J = T
		K = U
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		I = R
		J = T
		K = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = R
	J = T
	K = U
	goto e
f:
	if F == 0 {
		I = E
		J = G
		K = H
		goto e
	}
	R = E
	S = F
	T = G
	U = H
	goto u
i:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		E = A
		F = B
		G = C
		H = D
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		E = A
		F = B
		G = C
		H = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = A
	F = B
	G = C
	H = D
	goto f
v:
	if y == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if ao == 0 {
		E = ap
		F = aq
		G = ar
		H = as
		goto f
	}
	z = ao
	A = ap
	B = aq
	C = ar
	D = as
	goto i
k:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aU == 0 {
		goto X
	}
	cK = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, af, aT)
	a = m.M
	h = cK
Y:
	aV = 0
	aW = 68
	if h != 0 {
		goto Z
	}
	aX = 0
	z = f
	A = aW
	B = aX
	C = aV
	D = aX
	goto i
S:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto w
	}
	cF = m.G18
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aR, cG)
	a = m.M
	if cH != 0 {
		goto aa
	}
	c = 69
	goto a
c:
	aN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ae, cB)
	a = m.M
	if w == 0 {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		f = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	f = w
	goto k
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
P:
	cq = m.G34
	if aC == cq {
		c9 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		ac = base.F64_eq(c9, float64(204))
		goto q
	}
	cr = m.Env.PyObject_RichCompare(m, b, aB, int32(2))
	a = m.M
	aD = Fn6614(m, cr)
	a = m.M
	if 0 <= aD {
		ac = aD
		goto q
	}
	O = b
	P = 67
	goto h
R:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = m.G12
	if aF != ct {
		goto ac
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cu&-6 != 8 {
		u = 0
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = base.B2i32(cx == 304)
	goto b
ac:
	cv = m.G34
	if aF == cv {
		da = *(*float64)(unsafe.Add(a, uint32(b)+8))
		u = base.F64_eq(da, float64(304))
		goto b
	}
	cw = m.Env.PyObject_RichCompare(m, b, aE, int32(2))
	a = m.M
	aG = Fn6614(m, cw)
	a = m.M
	if 0 <= aG {
		u = aG
		goto b
	}
	O = b
	P = 67
	goto h
ab:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto x
	}
	cC = m.G18
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aP, cD)
	a = m.M
	if cE != 0 {
		goto ad
	}
	c = 68
	goto a
x:
	aQ = Fn6537(m, ae)
	a = m.M
	if aQ != 0 {
		f = aQ
		goto k
	}
	c = 68
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
w:
	aS = Fn6537(m, ad)
	a = m.M
	if aS != 0 {
		e = aS
		goto s
	}
	c = 69
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
X:
	cL = m.Env.PyObject_GetAttr(m, af, aT)
	a = m.M
	h = cL
	goto Y
Z:
	cM = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aZ == 0 {
		goto ae
	}
	cO = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, ag, aY)
	a = m.M
	k = cO
af:
	if k != 0 {
		goto ag
	}
	z = f
	A = aW
	B = h
	C = aV
	D = 0
	goto i
ae:
	cP = m.Env.PyObject_GetAttr(m, ag, aY)
	a = m.M
	k = cP
	goto af
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G23
	if cQ == cR {
		goto ah
	}
	s = f
	a4 = d + 4
	a5 = -2147483648
	l = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	cS = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[69])))
	if n == 0 {
		bi = s
		bj = h
		bk = k
		bl = l
		goto aj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
ak:
	a7 = m.Env.PyObject_Vectorcall(m, s, a4, a5, n)
	a = m.M
	if l == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if a7 != 0 {
		aa = a7
		goto g
	}
	Q = 0
	bi = Q
	bj = Q
	bk = Q
	bl = Q
aj:
	ao = bi
	ap = 68
	aq = bj
	ar = 0
	as = bk
	y = bl
	goto v
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	s = ah
	a4 = d
	a5 = 1
	l = ai
	goto ai
T:
	cW = m.Env.PyObject_GetAttr(m, aj, bm)
	a = m.M
	g = cW
	goto U
V:
	cX = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[64])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bp == 0 {
		goto an
	}
	cZ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, ak, bo)
	a = m.M
	i = cZ
ao:
	if i != 0 {
		goto ap
	}
	V = 69
	W = e
	X = g
	goto t
an:
	c0 = m.Env.PyObject_GetAttr(m, ak, bo)
	a = m.M
	i = c0
	goto ao
ap:
	c1 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[68])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if br == 0 {
		goto aq
	}
	c3 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, al, bq)
	a = m.M
	o = c3
ar:
	if o != 0 {
		goto as
	}
	R = 69
	S = i
	T = e
	U = g
	goto u
aq:
	c4 = m.Env.PyObject_GetAttr(m, al, bq)
	a = m.M
	o = c4
	goto ar
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c6 = m.G23
	if c5 == c6 {
		goto at
	}
	p = 0
	bw = d | 4
	bx = -2147483647
	t = e
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	c7 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[69])))
	if q == 0 {
		bM = p
		bN = i
		bO = t
		bP = g
		bQ = o
		goto av
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
aw:
	bz = m.Env.PyObject_Vectorcall(m, t, bw, bx, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if bz != 0 {
		aa = bz
		goto g
	}
	x = 0
	bM = x
	bN = x
	bO = x
	bP = x
	bQ = x
av:
	ao = bM
	ap = 69
	aq = bN
	ar = bO
	as = bP
	y = bQ
	goto v
at:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	p = an
	bw = d
	bx = 2
	t = am
	goto au
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, x, cq, Y, Z, av, aa, aw, ab, ax, ac, ay, ad, az, ae int32
	var aA, cr, cs, aB, ct, y, aC, z, aD, cu, aE, cv, aF, A, aG, cw int32
	var aH, cx, aI, B, aJ, cy, aK, cz, aL, C, cA, af, cB, e, D, aM int32
	var aN, E, aO, aP, aQ, F, aR, aS, aT, aU, G, aV, ag, ah, ai, aj int32
	var ak, aW, al, aX, cC, H, aY, am, cD, aZ, cE, a0, an, cF, a1, cG int32
	var a2, ao, cH, a3, cI, a4, p, cJ, a5, a6, cK, cL, cM, k, f, q int32
	var l, a7, I, c, cN, ap, cO, r, a8, a9, cP, cQ, cR, ba, i, bb int32
	var bc, bd, cS, be, cT, bf, cU, cV, bg, bh, cW, aq, cX, s, bi, bj int32
	var cY, cZ, c0, bk, g, c1, c2, ar, as, bl, bm, bn, bo, bp, t, n int32
	var bq, j, br, bs, bt, bu, c3, bv, c4, bw, c5, c6, bx, by, bz, c7 int32
	var bA, c8, bB, c9, da, bC, db, dc, bD, dd, bE, de, df, at, bF, h int32
	var dg, bG, dh, bH, di, dj, bI, bJ, bK, dk, bL, dl, bM, dm, dn, bN int32
	var bO, do, dp, J, bP, bQ, bR, bS, bT, bU, bV, u, v, bW, bX, d int32
	var bY, o, K, bZ, b0, L, b1, b2, N, b3, b4, O, b5, b6, P, b7 int32
	var b8, Q, b9, ca, cb, R, dq, dr, ds, S, cc, cd, T, ce, cf, U int32
	var cg, ch, V, ci, cj, W, ck, cl, X, cm, cn, co, w int32
	var au, dt, du, dv int64
	_, _, _ = cJ, cM, ds
	cp = m.G0
	b = cp - 128
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	dt = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	if l3 == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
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
		goto y
	case 6:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	cJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	a5 = p + 4790
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 2 {
		goto U
	}
	a6 = 6
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, p+99579, b)
	a = m.M
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	co = m.G1
	Fn7374(m, co+74907, 230, co+1651)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, R+99579, b+32)
	a = m.M
	goto e
b:
	a7 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ap, cO)
	a = m.M
	if r == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		i = r
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a8 + 1
	i = r
A:
	bb = m.Env.PyObject_IsInstance(m, I, i)
	a = m.M
	if bb != -1 {
		goto X
	}
	u = i
	v = 238
B:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		d = v
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = v
a:
	bY = m.G1
	Fn7374(m, bY+74907, d, bY+1651)
	a = m.M
	o = 0
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		w = o
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		w = o
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = o
	goto d
s:
	e = 0
	switch l2 + -2 {
	case 0:
		ag = e
		ah = e
		ai = e
		aj = e
		goto D
	case 1:
		aS = e
		aT = e
		aU = e
		goto E
	case 2:
		aP = e
		aQ = e
		goto F
	case 3:
		aN = e
		goto G
	case 4:
		goto Y
	default:
		goto R
	}
t:
	cr = m.G1
	cs = Fn7584(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cr+76841)
	a = m.M
	if cs < 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		z = aB
		goto Z
	}
	ct = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[78])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	z = y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD != 0 {
		A = aD
		goto ab
	}
	cu = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aE {
		goto ac
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aE + 1
ac:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	A = aF
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG != 0 {
		B = aG
		goto ad
	}
	cw = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aH {
		goto ae
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aH + 1
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	B = aI
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != 0 {
		C = aJ
		goto af
	}
	cy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aK {
		goto ag
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aK + 1
ag:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	C = aL
af:
	if 1 < uint32(l2) {
		k = z
		f = B
		q = A
		l = C
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cA == 0 {
		cb = l2
		goto z
	}
	af = l2 + 1
	if af == 2 {
		k = z
		f = B
		q = A
		l = C
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cB == 0 {
		cb = af
		goto z
	}
	k = z
	f = B
	q = A
	l = C
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto t
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto w
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto x
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto y
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ag != 0 {
		am = ag
		goto ap
	}
	cC = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[78])))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	am = H
ap:
	if ai != 0 {
		an = ai
		goto ar
	}
	cD = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aZ {
		goto as
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aZ + 1
as:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	an = a0
ar:
	if ah != 0 {
		ao = ah
		goto at
	}
	cF = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < a1 {
		goto au
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = a1 + 1
au:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	ao = a2
at:
	if aj != 0 {
		k = am
		f = ao
		q = an
		l = aj
		goto b
	}
	cH = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a3 {
		goto av
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = a3 + 1
av:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	k = am
	f = ao
	q = an
	l = a4
	goto b
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	ag = G
	ah = aU
	ai = aS
	aj = aT
	goto D
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aS = F
	aT = aP
	aU = aQ
	goto E
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aP = aN
	aQ = E
	goto F
Y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aN = D
	goto G
S:
	a5 = p + 5543
	goto T
U:
	a6 = 2
	goto V
W:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto H
	}
	cP = m.G18
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a9, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	d = 238
	goto a
H:
	ba = Fn7381(m, ap)
	a = m.M
	if ba != 0 {
		i = ba
		goto A
	}
	d = 238
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
X:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bb == 0 {
		goto aB
	}
	cS = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[82])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bf == 0 {
		goto aC
	}
	cU = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, I)
	a = m.M
	bg = cU
aD:
	if !(0 <= bg) {
		d = 239
		goto a
	}
p:
	c7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[83])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bB == 0 {
		goto aE
	}
	c9 = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, k)
	a = m.M
	bC = c9
aF:
	if 0 <= bC {
		goto aG
	}
	d = 242
	goto a
aB:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[79])))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cW, aq, cX)
	a = m.M
	if s == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		g = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
	g = s
J:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = m.G23
	if c1 == c2 {
		goto aI
	}
	bp = b + 68
	t = g
	n = 0
	bq = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	j = Fn7365(m, t, bp, bq)
	a = m.M
	if n == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if j != 0 {
		goto aK
	}
	d = 241
	goto a
aC:
	cV = m.Env.PyObject_SetAttr(m, c, be, I)
	a = m.M
	bg = cV
	goto aD
aH:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto L
	}
	cY = m.G18
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 != 0 {
		goto aL
	}
	d = 241
	goto a
L:
	bk = Fn7381(m, aq)
	a = m.M
	if bk != 0 {
		g = bk
		goto J
	}
	d = 241
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bl + 1
aM:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bp = b + 64
	t = ar
	n = as
	bq = 2
	goto aJ
aK:
	c3 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[82])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if bw == 0 {
		goto aO
	}
	c5 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, j)
	a = m.M
	bx = c5
aP:
	if 0 <= bx {
		goto aQ
	}
	u = j
	v = 241
	goto B
aO:
	c6 = m.Env.PyObject_SetAttr(m, c, bv, j)
	a = m.M
	bx = c6
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto p
aE:
	da = m.Env.PyObject_SetAttr(m, c, bA, k)
	a = m.M
	bC = da
	goto aF
aG:
	db = m.G5
	if f != db {
		goto aR
	}
	dc = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[84])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bE == 0 {
		goto aS
	}
	de = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	at = de
aT:
	if at != 0 {
		h = at
		goto r
	}
	d = 243
	goto a
r:
	dg = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[84])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bH == 0 {
		goto aU
	}
	di = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, h)
	a = m.M
	bI = di
aV:
	if 0 <= bI {
		goto aW
	}
	u = h
	v = 243
	goto B
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		h = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bF + 1
	h = f
	goto r
aS:
	df = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	at = df
	goto aT
aU:
	dj = m.Env.PyObject_SetAttr(m, c, bG, h)
	a = m.M
	bI = dj
	goto aV
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dk = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[85])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bM == 0 {
		goto aX
	}
	dm = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, l)
	a = m.M
	bN = dm
aY:
	if 0 <= bN {
		goto aZ
	}
	d = 244
	goto a
aX:
	dn = m.Env.PyObject_SetAttr(m, c, bL, l)
	a = m.M
	bN = dn
	goto aY
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		d = 245
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		o = bT
		goto C
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	o = bV
	goto C
}
func Fn8750(m *base.Module) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	O = Fn8769(m, b+124, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	D = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	Q = Fn8769(m, b+120, b+128, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	S = Fn8769(m, b+116, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	T = Fn8769(m, b+112, b+128, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	U = Fn8769(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	V = Fn8769(m, b+104, b+128, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))) = V
	if V == 0 {
		goto a
	}
	h = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	W = Fn8769(m, b+100, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = W
	if W == 0 {
		goto a
	}
	i = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	X = Fn8769(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))) = X
	if X == 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	E = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139])))
	Z = Fn8769(m, b+92, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140]))) = Z
	if Z == Y {
		goto a
	}
	s = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	aa = Fn8769(m, b+88, b+128, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144]))) = aa
	if aa == 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	F = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	ac = Fn8769(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[148]))) = ac
	if ac == ab {
		goto a
	}
	t = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	ad = Fn8769(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154]))) = ad
	if ad == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	ae = Fn8769(m, b+76, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[166])))
	af = Fn8769(m, b+72, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	ag = Fn8769(m, b+68, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	ah = Fn8769(m, b+64, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176]))) = ah
	if ah == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	ai = Fn8769(m, b+60, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180]))) = ai
	if ai == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	aj = Fn8769(m, b+56, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	ak = Fn8769(m, b+52, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	al = Fn8769(m, b+48, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208]))) = al
	if al == 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	G = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[211])))
	an = Fn8769(m, b+44, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212]))) = an
	if an == am {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	H = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[215])))
	ap = Fn8769(m, b+40, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216]))) = ap
	if ap == ao {
		goto a
	}
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	aq = Fn8769(m, b+36, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	ar = Fn8769(m, b+32, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225]))) = ar
	if ar == 0 {
		goto a
	}
	f = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do
	as = Fn8769(m, b+28, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	at = Fn8769(m, b+24, b+128, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	au = Fn8769(m, b+20, b+128, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	av = Fn8769(m, b+16, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	I = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	ax = Fn8769(m, b+12, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262]))) = ax
	if ax == aw {
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	J = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265])))
	az = Fn8769(m, b+8, b+128, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[266]))) = az
	if az == ay {
		goto a
	}
	g = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
	ee = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed
	aA = Fn8769(m, b+4, b+128, ec, eb, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274]))) = aA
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
func Fn9498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	di = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[276])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29082
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	aN = E + 4790
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto X
	}
	aO = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, E+99579, b)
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
	Fn9343(m, cq+29062, 380, cq+2269)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 29082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 20997
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+99579, b+32)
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
	cH = m.G23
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
	aX = Fn9355(m, t, Q, R)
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
	Fn9343(m, b6+29062, j, b6+2269)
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
	ct = Fn9435(m, l3, l1+l2<<2, b+64, am, b+80, l2, ai, cs+29082, am)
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
	aN = E + 5543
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
	cK = m.G9
	if c == cK {
		goto D
	}
	cL = m.G10
	if c == cL {
		goto D
	}
	cM = m.G5
	if c != cM {
		goto aq
	}
D:
	cN = m.G9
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[277])))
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
	c4 = m.G23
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
	v = Fn9355(m, J, bA, bz)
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
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[278])))
	S = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[279])))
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
	c0 = m.G23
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
	u = Fn9355(m, H, bh, bg)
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
	I = Fn9499(m, f, u)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[280])))
	br = Fn9496(m, I, c2)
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
	cR = m.G18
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
	a8 = Fn9362(m, S)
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
	cW = m.G18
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
	bb = Fn9362(m, S)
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
	U = Fn9500(m, v, d, bH)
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
	dc = m.G23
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
	Z = Fn9355(m, w, Y, X)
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
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b8, b, b9, U, V, ao, W, ca, cb, r, I, cc, cd, ce, J int32
	var ap, c, cf, cg, K, ch, ci, cj, aq, ar, ck, as, cl, at, cm, cn int32
	var e, au, co, cp, cq, cr, av, aw, ax, ay, az, cs, ct, cu, cv, aA int32
	var cw, X, aB, cx, cy, aC, cz, aD, cA, aE, cB, cC, f, aF, aG, aH int32
	var cD, cE, j, aI, Y, aJ, aK, aL, cF, cG, cH, cI, aM, aN, aO, aP int32
	var aQ, cJ, Z, aR, cK, cL, aS, aa, aT, aU, cM, aV, cN, aW, cO, cP int32
	var g, aX, aY, aZ, cQ, cR, k, a0, ab, a1, a2, a3, cS, cT, cU, cV int32
	var a4, a5, a6, a7, a8, cW, ac, a9, cX, cY, ba, ad, bb, bc, cZ, bd int32
	var c0, be, c1, c2, h, c3, c4, c5, c6, bf, bg, bh, bi, bj, c7, c8 int32
	var bk, ae, bl, bm, c9, bn, da, bo, db, dc, x, bp, bq, dd, de, br int32
	var df, bs, dg, dh, l, di, af, dj, bt, dk, dl, dm, dn, s, bu, bv int32
	var bw, bx, by, ag, bz, bA, do, bB, dp, bC, dq, dr, n, ds, bD, dt int32
	var bE, du, dv, o, bF, bG, dw, ah, bH, L, dx, dy, dz, bI, i, bJ int32
	var bK, dA, bL, dB, bM, dC, dD, p, N, ai, dE, O, dF, dG, dH, bN int32
	var q, bO, bP, aj, P, dI, dJ, dK, dL, bQ, Q, dM, dN, dO, bR, ak int32
	var al, am, bS, R, bT, bU, bV, bW, y, z, A, B, t, C, D, bX int32
	var bY, E, F, G, bZ, b0, u, v, b1, b2, d, b3, w, S, b4, b5 int32
	var T, b6, b7, H int32
	var dP int64
	_, _ = ce, cj
	an = 0
	b8 = m.G0
	b = b8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b9 = m.G1
	dP = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	if l3 == an {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 100125
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, K+99579, b)
	a = m.M
b:
	aA = m.G1
	Fn9343(m, aA+83964, 1099, aA+2269)
	a = m.M
	H = 0
e:
	m.G0 = b + 96
	return H
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		H = w
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		H = w
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		H = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = w
	goto e
a:
	b3 = m.G1
	Fn9343(m, b3+83964, d, b3+2269)
	a = m.M
	w = 0
	goto f
g:
	if v == 0 {
		d = u
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		d = u
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = u
	goto a
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		u = F
		v = G
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		u = F
		v = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = F
	v = G
	goto g
d:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if B == 0 {
		u = C
		v = D
		goto g
	}
	E = B
	F = C
	G = D
	goto h
c:
	B = y
	t = z
	C = A
	D = 0
	goto d
t:
	cw = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[284])))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		aC = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[284])))
	aC = cy
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	cz = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[285])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aE == 0 {
		goto N
	}
	cB = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = cB
O:
	aF = 1102
	if f == 0 {
		d = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cE, b+64, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	Y = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		aK = Y
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
Q:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if j == 0 {
		d = aF
		goto a
	}
	cF = m.G9
	if j == cF {
		goto u
	}
	cG = m.G10
	if j == cG {
		goto u
	}
	cH = m.G5
	if j != cH {
		goto R
	}
u:
	cI = m.G9
	aO = base.B2i32(j == cI)
S:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aO == 0 {
		goto m
	}
	cJ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[287])))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		aS = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[287])))
	aS = cL
T:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	cM = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[288])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aW == 0 {
		goto U
	}
	cO = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	g = cO
V:
	aX = 1104
	if g == 0 {
		d = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
W:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto n
	}
	ab = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		a2 = ab
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1
X:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		d = aX
		goto a
	}
	cS = m.G9
	if k == cS {
		goto w
	}
	cT = m.G10
	if k == cT {
		goto w
	}
	cU = m.G5
	if k != cU {
		goto Y
	}
w:
	cV = m.G9
	a6 = base.B2i32(k == cV)
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if a6 == 0 {
		goto o
	}
	cW = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[290])))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		ba = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9 + 1
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[290])))
	ba = cY
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[291])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto ab
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	h = c1
ac:
	if h != 0 {
		goto ad
	}
	d = 1106
	goto a
ae:
	ck = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[283])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if at == 0 {
		goto af
	}
	cm = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	e = cm
ag:
	au = 1100
	if e == 0 {
		d = au
		goto a
	}
	co = m.G9
	if e == co {
		goto y
	}
	cp = m.G10
	if e == cp {
		goto y
	}
	cq = m.G5
	if e != cq {
		goto ah
	}
y:
	cr = m.G9
	ax = base.B2i32(e == cr)
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if ax != 0 {
		goto t
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[292])))
	cu = m.G37
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	Fn9469(m, cv, ct)
	a = m.M
	d = au
	goto a
aj:
	if r == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[282])))
	if cg != 0 {
		goto ae
	}
	goto t
q:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	c = J
	goto p
r:
	W = 0
	ca = m.G1
	cb = Fn9435(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, ca+84038, W)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cb < W {
		goto aj
	}
	if l2 != 0 {
		c = r
		goto p
	}
	if r != 0 {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 100125
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, I+99579, b+32)
	a = m.M
	goto b
K:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto r
af:
	cn = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	e = cn
	goto ag
ah:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if av <= aw {
		ax = aw
		goto ai
	}
	y = av
	z = e
	A = 1100
	goto c
N:
	cC = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = cC
	goto O
R:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aM <= aN {
		aO = aN
		goto S
	}
	y = aM
	z = j
	A = 1102
	goto c
U:
	cP = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	g = cP
	goto V
Y:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto Z
	}
	y = a4
	z = k
	A = 1104
	goto c
ab:
	c2 = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	h = c2
	goto ac
ad:
	c3 = m.G9
	if h == c3 {
		goto A
	}
	c4 = m.G10
	if h == c4 {
		goto A
	}
	c5 = m.G5
	if h != c5 {
		goto am
	}
A:
	c6 = m.G9
	bh = base.B2i32(h == c6)
an:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if bh == 0 {
		goto i
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[293])))
	bk = Fn9562(m, b+92, c8)
	a = m.M
	if bk != 0 {
		goto ao
	}
	d = 1107
	goto a
am:
	bf = 0
	bg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bf <= bg {
		bh = bg
		goto an
	}
	y = bf
	z = h
	A = 1106
	goto c
i:
	c9 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[294])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bo == 0 {
		goto ap
	}
	db = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	x = db
aq:
	if x != 0 {
		goto ar
	}
	d = 1108
	goto a
ao:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto i
ap:
	dc = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	x = dc
	goto aq
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	dd = m.G5
	if x == dd {
		goto j
	}
	de = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[294])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bs == 0 {
		goto as
	}
	dg = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	l = dg
at:
	if l != 0 {
		goto au
	}
	d = 1109
	goto a
j:
	do = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[295])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bC == 0 {
		goto av
	}
	dq = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	n = dq
aw:
	if n != 0 {
		goto ax
	}
	d = 1110
	goto a
as:
	dh = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	l = dh
	goto at
au:
	di = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[296])))
	dj = m.G5
	if af == dj {
		goto ay
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	dl = m.G14
	if bt == dl {
		goto D
	}
	if dk&268435456 == 0 {
		goto D
	}
ay:
	dm = m.Env.PyNumber_Remainder(m, af, l)
	a = m.M
	s = dm
az:
	if s != 0 {
		goto aA
	}
	y = 0
	z = l
	A = 1109
	goto c
D:
	dn = m.Env.PyUnicode_Format(m, af, l)
	a = m.M
	s = dn
	goto az
aA:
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
	bw = Fn9562(m, b+92, s)
	a = m.M
	if bw == 0 {
		E = s
		F = 1109
		G = 0
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto j
av:
	dr = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	n = dr
	goto aw
ax:
	ds = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[297])))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bE == 0 {
		goto aB
	}
	du = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, n, bD)
	a = m.M
	o = du
aC:
	if o != 0 {
		goto aD
	}
	y = 0
	z = n
	A = 1110
	goto c
aB:
	dv = m.Env.PyObject_GetAttr(m, n, bD)
	a = m.M
	o = dv
	goto aC
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	dw = m.G1
	ah = 0
	bH = 1110
	L = m.Env.PyObject_Str(m, o)
	a = m.M
	if L == ah {
		E = o
		F = bH
		G = ah
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[298])))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dz = m.G14
	if dy == dz {
		i = L
		goto aE
	}
	bI = Fn9451(m, L, dx)
	a = m.M
	if bI == 0 {
		E = o
		F = bH
		G = ah
		goto h
	}
	i = bI
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto H
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	dA = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[299])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bM == 0 {
		goto aF
	}
	dC = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	p = dC
aG:
	N = 1110
	ai = 0
	if p != 0 {
		goto aH
	}
	B = 0
	t = i
	C = N
	D = ai
	goto d
aF:
	dD = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	p = dD
	goto aG
aH:
	dE = m.G1
	O = m.Env.PyObject_Str(m, p)
	a = m.M
	if O == 0 {
		B = p
		t = i
		C = N
		D = ai
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[298])))
	dG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dH = m.G14
	if dG == dH {
		q = O
		goto aI
	}
	bN = Fn9451(m, O, dF)
	a = m.M
	if bN == 0 {
		B = p
		t = i
		C = N
		D = ai
		goto d
	}
	q = bN
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	P = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	Q = 7
	dM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ak = 25
	al = 31
	am = 2
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	R = Fn9453(m, b+64, Q, dM+dN+dO+6, bR<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bR)>>(uint(am)%32))&Q|(bQ<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bQ)>>(uint(am)%32))&Q)|(bS<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bS)>>(uint(am)%32))&Q))
	a = m.M
	if R == 0 {
		B = 0
		t = i
		C = N
		D = q
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		w = R
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		w = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = R
	goto f
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dH = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[304])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 65406
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 100125
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, X+99579, c)
	a = m.M
d:
	at = m.G1
	Fn9973(m, at+65393, 509, at+2323)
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
	Fn9973(m, cs+65393, cr, cs+2323)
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
	Fn9973(m, ck+65393, v, ck+2323)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[306])))
	aI = 0
	e = Fn9952(m, cQ, aI, aI)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[305])))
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
	cL = m.G9
	if w == cL {
		goto w
	}
	cM = m.G10
	if w == cM {
		goto w
	}
	cN = m.G5
	if w != cN {
		goto aa
	}
w:
	cO = m.G9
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
	cC = m.G9
	if i == cC {
		goto x
	}
	cD = m.G10
	if i == cD {
		goto x
	}
	cE = m.G5
	if i != cE {
		goto ac
	}
x:
	cF = m.G9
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
	cy = Fn10103(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, cx+65406, ah)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + 65406
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V + 100125
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+99579, c+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[307])))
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
	Fn9973(m, cb+65393, h, cb+2323)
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
	dF = m.G19
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+41256)
	a = m.M
	cf = cc
	cg = cd
	ch = ce
	goto y
ai:
	cV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[308])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if aN == 0 {
		goto aj
	}
	cX = m.G1
	cY = m.Env.Py_EnterRecursiveCall(m, cX+10430)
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
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[307])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[309])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c5)+64))
	if aY == 0 {
		goto ap
	}
	c6 = m.G1
	c7 = m.Env.Py_EnterRecursiveCall(m, c6+10430)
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
	dC = m.G19
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+41256)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[307])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[310])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+64))
	if a9 == 0 {
		goto au
	}
	df = m.G1
	dg = m.Env.Py_EnterRecursiveCall(m, df+10430)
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
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[307])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[311])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+64))
	if bm == 0 {
		goto az
	}
	do = m.G1
	dp = m.Env.Py_EnterRecursiveCall(m, do+10430)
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
	dr = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[313])))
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
	by = Fn10149(m, d, b)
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[314])))
	G = m.Env.PyNumber_Add(m, du, i)
	a = m.M
	if G == 0 {
		f = d
		g = b
		h = R
		goto a
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[315])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[316])))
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
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	T = Fn9963(m, dA, c+68, -2147483647)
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
	Fn10006(m, T, aj, aj, aj)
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
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[318])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 70215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 20997
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+99579, b+16)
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
	Fn10624(m, cH+70149, 151, cH+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 70215
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 20997
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+99579, b+48)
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
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[320])))
	w = Fn10611(m, cY, b+88, 1)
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
	Fn10624(m, co+70149, cl, co+2289)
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
	cQ = Fn10751(m, l3, aX, b+88, aD, b+80, l2, ab, cP+70215, aD)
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
	cL = Fn10751(m, l3, aX, b+88, aA, b+80, l2, ab, cK+70215, aA)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[319])))
	j = Fn10612(m, w, c0)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[321])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[322])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[320])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 15672
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+99830, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G11
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[323])))
	dg = m.G33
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
	dk = Fn10790(m, k, bB, b+108, b+100, b+104, bC)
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
	dm = m.G23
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
	s = Fn10622(m, r, ai, ah, aT)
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
	dh = m.G32
	if by == dh {
		goto L
	}
	di = m.G31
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
	dp = m.G23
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
	z = Fn10622(m, t, ak, aj, b0)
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
func Fn10810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dG = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[325])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7727
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 20997
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = B + 4790
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, B+99579, b)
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
	Fn10624(m, cB+7602, 224, cB+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 7727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 20997
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+99579, b+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[322])))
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
	c1 = m.G23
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
	o = Fn10622(m, w, T, S, aA)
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
	cE = Fn10751(m, l3, l1+l2<<2, b+80, aq, b+64, l2, am, cD+7727, aq)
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
	aW = B + 5543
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
	Fn10624(m, cl+7602, h, cl+2289)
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
	bR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[326])))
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
	ds = m.G23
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
	r = Fn10622(m, y, Y, Z, bX)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[322])))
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
	di = m.G18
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
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[327])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[328])))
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
	c3 = m.G38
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
		cY = Fn10777(m, e, C)
		a = m.M
		f = cY
		goto H
	}
aJ:
	cZ = Fn10778(m, e, C)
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
	c5 = Fn10760(m, x, p)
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
	db = m.G21
	aE = base.B2i32(p == db)
	goto V
U:
	dm = m.G5
	bQ = Fn10627(m, aF)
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
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[318])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 70215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 20997
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+99579, b+16)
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
	Fn10624(m, cH+70110, 347, cH+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 70215
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 20997
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+99579, b+48)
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
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[320])))
	w = Fn10611(m, cY, b+88, 1)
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
	Fn10624(m, co+70110, cl, co+2289)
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
	cQ = Fn10751(m, l3, aX, b+88, aD, b+80, l2, ab, cP+70215, aD)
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
	cL = Fn10751(m, l3, aX, b+88, aA, b+80, l2, ab, cK+70215, aA)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[319])))
	j = Fn10612(m, w, c0)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[321])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[322])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[320])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 15672
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+99830, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G11
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[323])))
	dg = m.G33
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
	dk = Fn10790(m, k, bB, b+108, b+100, b+104, bC)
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
	dm = m.G23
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
	s = Fn10622(m, r, ai, ah, aT)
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
	dh = m.G32
	if by == dh {
		goto L
	}
	di = m.G31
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
	dp = m.G23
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
	z = Fn10622(m, t, ak, aj, b0)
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
func Fn11235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ds = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[330])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 55410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 20997
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+99579, b)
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
	Fn10885(m, cm+55394, 1903, cm+2805)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 55410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 20997
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+99579, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[331])))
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
	Fn10885(m, b3+55394, j, b3+2805)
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
	cu = Fn11038(m, l3, at, b+64, b+80, l2, P, ct+55410)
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
	cp = Fn11038(m, l3, at, b+64, b+80, l2, P, co+55410)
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
	cE = m.G9
	if d == cE {
		goto v
	}
	cF = m.G10
	if d == cF {
		goto v
	}
	cG = m.G5
	if d != cG {
		goto al
	}
v:
	cH = m.G9
	aJ = base.B2i32(d == cH)
am:
	if aJ != 0 {
		l = d
		o = 0
		goto w
	}
	cI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[332])))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		p = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[332])))
	p = cK
an:
	cL = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < al {
		aM = al
		goto ao
	}
	cM = m.G14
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
	an = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[333])))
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
	cR = m.G14
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ao = cS
ap:
	if 1073741823 < ao {
		goto y
	}
	aP = m.G14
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
	Fn10885(m, bL+24685, bK, bL+2805)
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
	di = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[334])))
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[335])))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[336])))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337])))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[338])))
	J = Fn11051(m, di, dh+6086, dj, t, dk, dl, dm)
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[339])))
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
	Fn10885(m, bv+24685, bu, bv+2805)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[334])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[340])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[336])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[337])))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[338])))
	f = Fn11051(m, c9, c8+6085, da, r, db, dc, dd)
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
	S = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[341])))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[342])))
	if br < 1 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if de != 28 {
		goto G
	}
	bs = m.G1
	bt = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[342]))) = bt
	s = *(*int32)(unsafe.Add(a, uint32(bs+931188+bt<<2)+uint32(_consts[343])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[344])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[331])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[345])))
	aS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	F = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto N
	}
	cV = m.G14
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU
	if aU != 0 {
		goto N
	}
	cW = m.G14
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
	cQ = Fn11236(m, an, am)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[346])))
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
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[347])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[348])))
	if bb < 1 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c5 == 28 {
		bc = m.G1
		bd = bb + -1
		*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[348]))) = bd
		q = *(*int32)(unsafe.Add(a, uint32(bc+931188+bd<<2)+uint32(_consts[349])))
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
