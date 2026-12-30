//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p81"
	"unsafe"
)

func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, O, aJ, ad, aK, ae, aL, cE, cF, af, aM, ag, aN int32
	var P, cG, cH, cI, cJ, cK, aO, ah, ai, aP, cL, aQ, aR, aj, u, v int32
	var cM, cN, cO, cP, aS, c, d, A, cQ, aT, cR, cS, cT, ak, cU, cV int32
	var cW, aU, aV, aW, h, cX, cY, cZ, c0, c1, Q, aX, aY, c2, aZ, c3 int32
	var R, al, c4, a0, a1, c5, a2, a3, B, a4, am, an, ao, c6, c7, a5 int32
	var a6, c8, ap, c9, da, db, a7, a8, a9, i, dc, dd, de, df, dg, S int32
	var ba, bb, dh, di, dj, dk, dl, bc, dm, dn, aq, do, dp, dq, dr, ds int32
	var bd, dt, du, dv, dw, be, dx, dy, dz, dA, j, dB, dC, dD, dE, dF int32
	var T, bf, bg, ar, as, n, dG, dH, p, dI, bh, dJ, at, dK, C, bi int32
	var bj, dL, dM, dN, bk, w, bl, dO, bm, dP, dQ, U, au, dR, dS, bn int32
	var bo, dT, dU, av, bp, bq, e, dV, br, bs, dW, dX, q, bt, bu, bv int32
	var bw, bx, dY, aw, dZ, D, by, bz, d0, d1, d2, bA, bB, bC, bD, x int32
	var bE, d3, bF, d4, d5, V, ax, d6, d7, bG, bH, d8, d9, ay, bI, bJ int32
	var f, bK, ea, az, eb, E, bL, bM, ec, ed, ee, bN, k, ef, eg, aA int32
	var aB, bO, bP, bQ, bR, bS, F, y, bT, r, bU, bV, bW, bX, eh, bY int32
	var ei, bZ, ej, ek, b0, b1, b2, b3, el, aC, em, G, b4, b5, en, eo int32
	var ep, b6, l, eq, er, aD, aE, b7, b8, b9, ca, H, cb, z, cc, s int32
	var cd, ce, cf, cg, es, ch, et, ci, eu, ev, cj, ck, cl, aF, t, cm int32
	var W, I, aG, cn, co, cp, X, aH, cq, cr, o, cs, g, Y, ct, cu int32
	var Z, cv, cw, J, aa, ew, ex, ey, ab, cx, cy, ac, cz, cA, cB, K int32
	var ez int64
	var eA, eB, L, N float64
	_, _ = cI, ey
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto j
	}
	if O == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21106
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, P+104387, b)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	cB = m.G1
	Fn557(m, cB+16340, 264, cB+1090)
	a = m.M
	K = 0
l:
	m.G0 = b + 80
	return K
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 16352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 21106
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aa+104387, b+32)
	a = m.M
	goto j
Z:
	J = u + 2
	goto i
aa:
	J = u + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G23
	if A != cQ {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G23
	if aT != cR {
		goto ac
	}
	eA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.G23
	if base.F64_ne(eB, eA) != 0 {
		e = cS
		goto a
	}
b:
	bh = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	dK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, at, dK)
	a = m.M
	if C == 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		w = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bi + 1
	w = C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	bm = b + 68
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	dQ = m.G41
	U = *(*int32)(unsafe.Add(a, uint32(dQ)))
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dP != au {
		goto ae
	}
	bn = 24
af:
	bo = *(*int32)(unsafe.Add(a, uint32(U+bn)))
	if bo == 0 {
		goto x
	}
	dT = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, bm, -2147483646, 0)
	a = m.M
	av = dT
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if av != 0 {
		f = av
		goto z
	}
	o = 274
c:
	cs = m.G1
	Fn557(m, cs+16340, o, cs+1090)
	a = m.M
	g = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = g
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		K = g
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		K = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = g
	goto l
A:
	aO = (2 - l2) & 3
	if aO == 0 {
		aj = l2
		goto ah
	}
	ah = l2
	ai = b + 56 + l2<<2
	aP = aO
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL == 0 {
		J = ah
		goto i
	}
	aQ = ah + 1
	aR = aP + -1
	if aR != 0 {
		ah = aQ
		ai = ai + 4
		aP = aR
		goto ai
	}
	aj = aQ
ah:
	if uint32(l2+1) < 3 {
		goto m
	}
	u = aj
	v = b + 56 + aj<<2
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = u
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ak
	}
	J = u + 1
	goto i
W:
	cJ = m.G1
	cK = Fn638(m, l3, aJ, b+64, b+56, l2, O, cJ+16352)
	a = m.M
	if cK < 0 {
		goto j
	}
	goto A
u:
	if l2 != 2 {
		goto Y
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cE = m.G1
	cF = Fn638(m, l3, aJ, b+64, b+56, l2, O, cE+16352)
	a = m.M
	if cF < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto A
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto v
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto aa
	}
	aS = u + 4
	if aS != 2 {
		u = aS
		v = v + 16
		goto aj
	}
	goto m
n:
	o = 273
	goto c
B:
	aH = 0
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		g = aH
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		g = aH
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	g = aH
	goto f
q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cp = m.G1
	Fn557(m, cp+16340, aG, cp+1090)
	a = m.M
	if W != 0 {
		X = W
		goto B
	}
	g = 0
	goto f
z:
	bK = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ea, az, eb)
	a = m.M
	if E == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
	k = E
D:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G22
	if ef == eg {
		goto aq
	}
	bS = b + 68
	F = k
	y = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn587(m, F, bS, bT)
	a = m.M
	if y == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if r != 0 {
		goto as
	}
	t = 279
g:
	cm = m.G1
	Fn557(m, cm+16340, t, cm+1090)
	a = m.M
	X = f
	goto B
a:
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bs == 0 {
		goto at
	}
	dW = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	q = dW
au:
	if q != 0 {
		goto av
	}
	o = 275
	goto c
d:
	if p != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = dI
	goto a
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(dG-dH == 0)
	goto d
e:
	if n < 0 {
		goto n
	}
	p = n
	goto d
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	n = ar
	goto e
h:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if j == 0 {
		goto n
	}
	dB = m.G12
	if j == dB {
		goto F
	}
	dC = m.G11
	if j == dC {
		goto F
	}
	dD = m.G5
	if j != dD {
		goto ax
	}
F:
	dE = m.G12
	T = base.B2i32(j == dE)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		n = T
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		n = T
		goto e
	}
	ar = T
	as = j
	goto s
ab:
	c2 = m.G24
	if A != c2 {
		goto az
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G24
	if aZ != c3 {
		goto aA
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != al {
		goto aB
	}
	B = int32(uint32(R) >> 3)
aC:
	if B == 0 {
		goto b
	}
	if B == 1 {
		goto aw
	}
	a4 = B<<2 + 8
	am = d + a4
	an = B
	ao = c + a4
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = c6 - c7
	if uint32(an) < 2 {
		goto aE
	}
	a6 = -4
	if a5 == 0 {
		am = am + a6
		an = an + -1
		ao = ao + a6
		goto aD
	}
aE:
	p = base.B2i32(a5 == 0)
	goto d
ac:
	cT = m.G24
	if aT != cT {
		goto h
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G24
	if base.F64_ne(L, base.F64_convert_i32_s(cU*(1-ak&3))) != 0 {
		e = cV
		goto a
	}
	goto b
aF:
	cW = m.G24
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(L)<<1) {
		e = cW
		goto a
	}
	aU = ak & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aG
	}
	aV = m.G24
	if 1 < uint32(aU) {
		e = aV
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		e = aV
		goto a
	}
aH:
	h = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if h == 0 {
		goto n
	}
	cX = m.G12
	if h == cX {
		goto G
	}
	cY = m.G11
	if h == cY {
		goto G
	}
	cZ = m.G5
	if h != cZ {
		goto aI
	}
G:
	c0 = m.G12
	Q = base.B2i32(h == c0)
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		n = Q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY == 0 {
		ar = Q
		as = h
		goto s
	}
	n = Q
	goto e
aG:
	aW = m.G24
	if aU == 0 {
		e = aW
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		e = aW
		goto a
	}
	goto aH
aI:
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Q = c1
	goto aJ
az:
	dh = m.G25
	if A != dh {
		goto aK
	}
	if d == c {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G25
	if di != dj {
		goto h
	}
	dk = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	p = base.B2i32(dk != 0)
	goto d
aA:
	c8 = m.G23
	if aZ != c8 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	da = m.G23
	if base.F64_eq(N, base.F64_convert_i32_s(c9*(1-ap&3))) != 0 {
		goto b
	}
	e = da
	goto a
aB:
	c4 = m.G24
	a0 = 3
	a1 = R & a0
	if a1 != al&a0 {
		e = c4
		goto a
	}
	c5 = m.G24
	a2 = 3
	a3 = int32(uint32(R) >> (uint(a2) % 32))
	if base.B2i32(a3-int32(uint32(al)>>(uint(a2)%32)) != 0)&base.B2i32(a1 != 1) != 0 {
		e = c5
		goto a
	}
	B = a3
	goto aC
aL:
	db = m.G23
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(N)<<1) {
		e = db
		goto a
	}
	a7 = ap & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto aM
	}
	a8 = m.G23
	if 1 < uint32(a7) {
		e = a8
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		e = a8
		goto a
	}
aN:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if i == 0 {
		goto n
	}
	dc = m.G12
	if i == dc {
		goto H
	}
	dd = m.G11
	if i == dd {
		goto H
	}
	de = m.G5
	if i != de {
		goto aO
	}
H:
	df = m.G12
	S = base.B2i32(i == df)
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		n = S
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb == 0 {
		ar = S
		as = i
		goto s
	}
	n = S
	goto e
aM:
	a9 = m.G23
	if a7 == 0 {
		e = a9
		goto a
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) != 0 {
		e = a9
		goto a
	}
	goto aN
aO:
	dg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = dg
	goto aP
aK:
	dl = m.G39
	if A != dl {
		goto aQ
	}
	if d == c {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G39
	if bc != dm {
		goto aR
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = m.G39
	if aq != dn {
		e = do
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dr = m.G39
	if dq != dp {
		e = dr
		goto a
	}
	if aq == 1 {
		goto b
	}
	ds = m.G39
	bd = 16
	dt = m.Env.Memcmp(m, d+bd, c+bd, aq)
	a = m.M
	if dt != 0 {
		e = ds
		goto a
	}
	goto b
aQ:
	dw = m.G40
	if A != dw {
		goto h
	}
	if d == c {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G40
	if be != dx {
		goto aS
	}
	dy = Fn679(m, d, c)
	a = m.M
	p = dy
	goto d
aR:
	du = m.G40
	if bc != du {
		goto h
	}
	dv = Fn678(m, d, c)
	a = m.M
	p = dv
	goto d
aS:
	dz = m.G39
	if be != dz {
		goto h
	}
	dA = Fn680(m, d, c)
	a = m.M
	p = dA
	goto d
ax:
	dF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	T = dF
	goto ay
ad:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bj, dM)
	a = m.M
	if dN != 0 {
		goto aT
	}
	o = 274
	goto c
I:
	bk = Fn569(m, at)
	a = m.M
	if bk != 0 {
		w = bk
		goto w
	}
	o = 274
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
x:
	dU = m.Env.PyObject_VectorcallDict(m, U, bm, int32(-2147483646), int32(0))
	a = m.M
	av = dU
	goto ag
ae:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dR&8 == 0 {
		goto x
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bn = dS
	goto af
at:
	dX = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	q = dX
	goto au
av:
	bt = 0
	bu = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if !(bt <= bu) {
		W = bt
		I = q
		aG = 275
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bu != 1 {
		goto aU
	}
	bx = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aw, dZ)
	a = m.M
	if D == 0 {
		goto aV
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		x = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	x = D
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	bF = b + 68
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	d5 = m.G41
	V = *(*int32)(unsafe.Add(a, uint32(d5)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if d4 != ax {
		goto aW
	}
	bG = 24
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(V+bG)))
	if bH == 0 {
		goto L
	}
	d8 = m.T0[bH].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bF, -2147483646, 0)
	a = m.M
	ay = d8
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if ay != 0 {
		f = ay
		goto z
	}
	o = 276
	goto c
aU:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		g = bB
		goto f
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	g = bD
	goto f
aV:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto N
	}
	d0 = m.G17
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bz, d1)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	o = 276
	goto c
N:
	bA = Fn569(m, aw)
	a = m.M
	if bA != 0 {
		x = bA
		goto K
	}
	o = 276
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
L:
	d9 = m.Env.PyObject_VectorcallDict(m, V, bF, int32(-2147483646), int32(0))
	a = m.M
	ay = d9
	goto aY
aW:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d6&8 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bG = d7
	goto aX
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto O
	}
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bM, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	t = 279
	goto g
O:
	bN = Fn569(m, az)
	a = m.M
	if bN != 0 {
		k = bN
		goto D
	}
	t = 279
	goto g
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bS = b + 64
	F = aA
	y = aB
	bT = 2
	goto ar
as:
	eh = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[9])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bZ == 0 {
		goto a3
	}
	ej = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, f, bY, r)
	a = m.M
	b0 = ej
a4:
	if 0 <= b0 {
		goto a5
	}
	W = f
	I = r
	aG = 279
	goto q
a3:
	ek = m.Env.PyObject_SetAttr(m, f, bY, r)
	a = m.M
	b0 = ek
	goto a4
a5:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	b3 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[2])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[6])))
	em = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, el, aC, em)
	a = m.M
	if G == 0 {
		goto a6
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		l = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
	l = G
R:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G22
	if eq == er {
		goto a7
	}
	H = l
	cb = b + 68
	z = 0
	cc = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn587(m, H, cb, cc)
	a = m.M
	if z == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	if s != 0 {
		goto a9
	}
	t = 280
	goto g
a6:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto T
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b5, eo)
	a = m.M
	if ep != 0 {
		goto ba
	}
	t = 280
	goto g
T:
	b6 = Fn569(m, aC)
	a = m.M
	if b6 != 0 {
		l = b6
		goto R
	}
	t = 280
	goto g
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	H = aD
	cb = b + 64
	z = aE
	cc = 2
	goto a8
a9:
	es = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[10])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if ci == 0 {
		goto bd
	}
	eu = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, f, ch, s)
	a = m.M
	cj = eu
be:
	if 0 <= cj {
		goto bf
	}
	W = f
	I = s
	aG = 280
	goto q
bd:
	ev = m.Env.PyObject_SetAttr(m, f, ch, s)
	a = m.M
	cj = ev
	goto be
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	aF = 0
	Fn595(m, f, aF, aF, aF)
	a = m.M
	t = 281
	goto g
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c3, b, c4, av, aw, aQ, c5, c6, y, ah, c7, c8, c9, ai, aR int32
	var c, aj, aS, da, db, aT, P, aU, aV, ak, dc, dd, de, aW, aX, aY int32
	var aZ, df, a0, a1, dg, dh, a2, i, a3, a4, Q, di, dj, dk, a5, dl int32
	var ax, dm, R, a6, a7, dn, do, dp, a8, j, a9, dq, ay, dr, S, ba int32
	var bb, ds, dt, du, bc, q, dv, dw, dx, dy, dz, dA, bd, be, dB, bf int32
	var r, dC, dD, dE, dF, dG, dH, dI, dJ, dK, az, aA, bg, bh, bi, bj int32
	var C, bk, bl, T, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var D, E, bx, by, bz, bA, bB, dL, dM, U, bC, bD, dN, bE, bF, dO int32
	var dP, dQ, dR, dS, k, dT, dU, dV, w, dW, dX, dY, dZ, bG, d0, d1 int32
	var d2, bH, bI, d3, bJ, d4, z, bK, d5, d6, d7, d8, d9, ea, eb, aB int32
	var aC, bL, bM, bN, bO, bP, bQ, V, aD, am, bR, bS, bT, bU, bV, bW int32
	var ec, bX, ed, bY, ee, bZ, aE, e, d, ef, b0, eg, b1, eh, ei, l int32
	var ej, b2, ek, b3, el, em, b4, en, eo, ep, eq, b5, b6, o, b7, b8 int32
	var er, es, et, eu, b9, ca, cb, cc, ev, cd, ew, ce, ex, ey, n, ez int32
	var cf, eA, cg, aF, eB, eC, ch, eD, eE, eF, eG, ci, p, cj, ck, eH int32
	var eI, eJ, eK, cl, cm, cn, co, aG, eL, eM, x, eN, eO, aH, aI, cp int32
	var cq, cr, cs, ct, an, F, cu, aJ, eP, eQ, A, cv, W, cw, cx, cy int32
	var cz, aK, cA, cB, cC, ao, ap, aq, ar, as, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, G, H, I, J, K, cL, B, cM, cN, cO, cP, X, Y int32
	var Z, aa, ab, cQ, cR, ac, ad, ae, af, s, t, u, v, cS, cT, aL int32
	var aM, aN, aO, cU, f, g, h, cV, L, N, O, cW, cX, cY, cZ, au int32
	var c0, c1, c2, ag int32
	var eR int64
	_, _ = c9, de
	aP = 0
	c3 = m.G0
	b = c3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	c4 = m.G1
	eR = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
	if l3 == aP {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto c
	}
	if av == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 44584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 104795
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ak+104387, b)
	a = m.M
c:
	c2 = m.G1
	Fn1282(m, c2+44557, 314, c2+2208)
	a = m.M
	ag = 0
f:
	m.G0 = b + 80
	return ag
i:
	if L == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		ag = O
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c0 {
		ag = O
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c1
	if c1 != 0 {
		ag = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = O
	goto f
a:
	cV = m.G1
	Fn1282(m, cV+44557, h, cV+2208)
	a = m.M
	L = f
	N = g
	O = 0
	goto i
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	df = m.G5
	if P == df {
		goto ak
	}
	e = 0
	d = c
g:
	ef = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[13])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b1 == 0 {
		goto al
	}
	eh = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	l = eh
am:
	if l != 0 {
		goto an
	}
	f = e
	g = d
	h = 326
	goto a
ao:
	if y == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	if aj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 2
w:
	aS = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aT = 0
	P = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if P != 0 {
		goto aj
	}
	f = aT
	g = c
	h = 320
	goto a
t:
	if l2 != 1 {
		goto ai
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	c = ai
	goto l
u:
	c5 = m.G1
	c6 = Fn1365(m, l3, l1+l2<<2, b+64, b+60, l2, av, c5+44584)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c6 < 0 {
		goto ao
	}
	if l2 != 0 {
		c = y
		goto l
	}
	if y != 0 {
		c = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 44584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 104795
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ah+104387, b+32)
	a = m.M
	goto c
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto u
y:
	f = cU
	g = c
	h = 324
	goto a
m:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aL
	g = aM
	h = aO
	goto a
b:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		f = s
		g = t
		h = v
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		f = s
		g = t
		h = v
		goto a
	}
	aL = s
	aM = t
	aN = u
	aO = v
	goto m
h:
	if ae == 0 {
		f = ac
		g = ad
		h = af
		goto a
	}
	s = ac
	t = ad
	u = ae
	v = af
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto h
z:
	X = cP
	Y = c
	Z = k
	aa = 324
	ab = w
	goto n
d:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if cM <= 1073741823 {
		goto ar
	}
	f = e
	g = d
	h = 326
	goto a
A:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if cL <= 1073741823 {
		goto as
	}
	L = e
	N = d
	O = d
	goto i
e:
	if K == 0 {
		ac = G
		ad = H
		ae = I
		af = J
		goto h
	}
	X = G
	Y = H
	Z = I
	aa = J
	ab = K
	goto n
B:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	G = cF
	H = cG
	I = cH
	J = cI
	K = cK
	goto e
C:
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cD {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	if cE != 0 {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cF = ao
	cG = ap
	cH = aq
	cI = ar
	cJ = as
	cK = at
	goto B
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = 0
	i = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if i == 0 {
		f = a2
		g = c
		h = 321
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q < 1073741824 {
		goto au
	}
	di = m.G5
	if i != di {
		goto o
	}
E:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
av:
	bB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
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
	dN = m.G5
	if U != 0 {
		goto aw
	}
	f = dN
	g = c
	h = 323
	goto a
p:
	e = i
	d = aE
	goto g
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bZ
	goto p
o:
	a5 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dl, ax, dm)
	a = m.M
	if R == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		j = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	j = R
H:
	a9 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[17])))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ay, dr)
	a = m.M
	if S == 0 {
		goto ay
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		q = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	q = S
I:
	dv = m.G5
	if c != dv {
		goto az
	}
	dw = m.G1
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+49899)
	a = m.M
J:
	D = 0
	E = q
q:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx <= 1073741823 {
		goto aA
	}
	G = i
	H = c
	I = D
	J = 322
	K = E
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dj = m.G5
	if i == dj {
		goto E
	}
	goto o
K:
	dk = m.G5
	if i == dk {
		goto E
	}
	goto o
r:
	f = i
	g = c
	h = 322
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aB
	}
	dn = m.G17
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, a7, do)
	a = m.M
	if dp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a8 = Fn1285(m, ax)
	a = m.M
	if a8 == 0 {
		goto r
	}
	j = a8
	goto H
L:
	bw = 0
	D = bw
	E = bw
	goto q
ay:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aC
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bb, dt)
	a = m.M
	if du == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bc = Fn1285(m, ay)
	a = m.M
	if bc == 0 {
		goto L
	}
	q = bc
	goto I
az:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = m.G10
	if dz != dA {
		goto aD
	}
	bd = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bd == 0 {
		goto J
	}
	r = bd
aE:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[15])))
	dE = m.G12
	dF = m.Env.PyDict_SetItem(m, r, dD, dE)
	a = m.M
	if dF < 0 {
		D = r
		E = q
		goto q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[12])))
	dI = m.Env.PyDict_SetItem(m, r, dH, i)
	a = m.M
	if dI < 0 {
		D = r
		E = q
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G22
	if dJ == dK {
		goto aF
	}
	C = 0
	bk = b + 68
	bl = -2147483646
	T = j
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	al = Fn1281(m, T, bk, bl)
	a = m.M
	if C == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if al == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		aE = al
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		bZ = al
		goto G
	}
	aE = al
	goto p
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	dB = m.G10
	bf = Fn1281(m, dB, b+68, -2147483647)
	a = m.M
	if bf == be {
		goto J
	}
	r = bf
	goto aE
aF:
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bh + 1
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	C = aA
	bk = b + 64
	bl = 3
	T = az
	goto aG
aA:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	bz = 322
	if by != 0 {
		G = i
		H = c
		I = D
		J = bz
		K = E
		goto e
	}
	cF = i
	cG = c
	cH = D
	cI = bz
	cJ = j
	cK = E
	goto B
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	dO = m.G11
	dP = m.G5
	if U != dO {
		e = dP
		d = c
		goto g
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[16])))
	dS = m.G5
	k = Fn1276(m, dR)
	a = m.M
	if k == 0 {
		cU = dS
		goto y
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[17])))
	dV = m.G5
	w = Fn1276(m, dU)
	a = m.M
	if w == 0 {
		s = dV
		t = c
		u = k
		v = 324
		goto b
	}
	dW = m.G5
	if c == dW {
		dX = m.G1
		dY = m.G13
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		m.Env.PyErr_SetString(m, dZ, dX+49899)
		a = m.M
		bG = m.G5
		X = bG
		Y = bG
		Z = k
		aa = 324
		ab = w
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G10
	if d0 != d1 {
		goto aJ
	}
	d2 = m.G5
	bH = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bH != 0 {
		z = bH
		goto R
	}
	cP = d2
	goto z
R:
	bK = 0
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[12])))
	d7 = m.G12
	d8 = m.Env.PyDict_SetItem(m, z, d6, d7)
	a = m.M
	d9 = m.G5
	if bK <= d8 {
		goto aK
	}
	ao = d9
	ap = c
	aq = k
	ar = 324
	as = z
	at = w
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d3 = m.G10
	bJ = Fn1281(m, d3, b+68, -2147483647)
	a = m.M
	d4 = m.G5
	if bJ == bI {
		cP = d4
		goto z
	}
	z = bJ
	goto R
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = m.G22
	if ea == eb {
		goto aL
	}
	bP = -2147483646
	bQ = b + 68
	V = k
	aD = bK
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	am = Fn1281(m, V, bQ, bP)
	a = m.M
	Fn1265(m, aD)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ec = m.G5
	if am == 0 {
		cU = ec
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = m.G5
	if 1073741823 < bX {
		e = ed
		d = am
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	ee = m.G5
	if bY != 0 {
		e = ee
		d = am
		goto g
	}
	bZ = am
	goto G
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bM + 1
aO:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bP = 3
	bQ = b + 64
	V = aB
	aD = aC
	goto aM
al:
	ei = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	l = ei
	goto am
an:
	ej = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[19])))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	if b3 == 0 {
		goto aP
	}
	el = m.G1
	em = m.Env.Py_EnterRecursiveCall(m, el+8445)
	a = m.M
	if em != 0 {
		B = l
		goto d
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, l, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		o = b4
		goto W
	}
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en != 0 {
		B = l
		goto d
	}
	eo = m.G1
	ep = m.G18
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+40250)
	a = m.M
	B = l
	goto d
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	er = m.G12
	if o == er {
		goto Y
	}
	es = m.G11
	if o == es {
		goto Y
	}
	et = m.G5
	if o != et {
		goto aQ
	}
Y:
	eu = m.G12
	ca = base.B2i32(o == eu)
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if ca != 0 {
		goto A
	}
	ev = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[13])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if ce == 0 {
		goto aS
	}
	ex = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	n = ex
aT:
	if n != 0 {
		goto aU
	}
	f = e
	g = d
	h = 326
	goto a
aP:
	b5 = 0
	b6 = m.Env.PyObject_Call(m, l, b2, b5)
	a = m.M
	if b6 == b5 {
		B = l
		goto d
	}
	o = b6
	goto W
aQ:
	b9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aR
	}
	s = e
	t = d
	u = o
	v = 326
	goto b
aS:
	ey = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	n = ey
	goto aT
aU:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[20])))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cg == 0 {
		goto aV
	}
	aF = 326
	eB = m.G1
	eC = m.Env.Py_EnterRecursiveCall(m, eB+8445)
	a = m.M
	if eC != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, n, cf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		p = ch
		goto aa
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	eE = m.G1
	eF = m.G18
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+40250)
	a = m.M
	s = e
	t = d
	u = n
	v = aF
	goto b
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	eH = m.G12
	if p == eH {
		goto ac
	}
	eI = m.G11
	if p == eI {
		goto ac
	}
	eJ = m.G5
	if p != eJ {
		goto aW
	}
ac:
	eK = m.G12
	cm = base.B2i32(p == eK)
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	if cm != 0 {
		goto A
	}
	aG = 327
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[21])))
	x = Fn1276(m, eM)
	a = m.M
	if x == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eO = m.G22
	if eN == eO {
		goto aY
	}
	ct = b + 68
	an = 0
	F = x
	cu = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	A = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	if A == 0 {
		goto a0
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cv + 1
a1:
	W = m.Env.PyObject_Vectorcall(m, F, ct, cu, A)
	a = m.M
	Fn1265(m, an)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	if W == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	aK = 0
	Fn1315(m, W, aK, aK, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		f = e
		g = d
		h = aG
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	cC = 327
	if cB == 0 {
		aL = e
		aM = d
		aN = W
		aO = cC
		goto m
	}
	f = e
	g = d
	h = cC
	goto a
aV:
	ci = m.Env.PyObject_Call(m, n, cf, int32(0))
	a = m.M
	if ci != 0 {
		p = ci
		goto aa
	}
	s = e
	t = d
	u = n
	v = 326
	goto b
aW:
	cl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto aX
	}
	B = p
	goto d
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cp + 1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	ct = b + 64
	an = aI
	F = aH
	cu = 2
	goto aZ
a0:
	ao = e
	ap = d
	aq = an
	ar = 327
	as = F
	at = 0
	goto C
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
	L = e
	N = d
	O = d
	goto i
ar:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	cO = 326
	if cN == 0 {
		aL = e
		aM = d
		aN = B
		aO = cO
		goto m
	}
	f = e
	g = d
	h = cO
	goto a
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, dP, b, dQ, aU, aV, bq, dR, dS, n, aH, dT, dU, dV, aI, br int32
	var H, bs, aJ, bt, dW, bu, bv, Y, dX, aK, dY, dZ, d0, bw, bx, d1 int32
	var by, bz, bA, bB, bC, bD, e, bE, d2, aL, d3, bF, d4, bG, d5, d6 int32
	var f, d7, d8, bH, bI, bJ, aW, d9, aX, aM, bK, d, aY, ea, eb, ec int32
	var ed, bL, g, k, bM, bN, ee, ef, eg, bO, bP, eh, ei, ej, Z, ek int32
	var el, em, en, c, aa, bQ, eo, aZ, ep, ab, bR, bS, eq, er, es, bT int32
	var h, bU, bV, ac, et, eu, ev, ew, I, J, bW, bX, ex, ey, a0, a1 int32
	var bY, bZ, b0, b1, o, K, b2, b3, b4, ez, p, b5, q, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, a2, ce, cf, cg, eA, ch, a3, eB, ci, eC, eD int32
	var cj, ck, cl, cm, eE, a4, eF, ad, cn, co, eG, eH, eI, cp, i, cq int32
	var a5, ae, eJ, eK, eL, eM, L, N, cr, cs, eN, eO, a6, a7, ct, cu int32
	var cv, cw, r, O, cx, cy, a8, eP, eQ, s, cz, t, cA, cB, cC, cD int32
	var cE, cF, cG, cH, a9, cI, cJ, cK, ba, bb, bc, bd, be, eR, cL, bf int32
	var eS, cM, eT, eU, cN, cO, cP, cQ, eV, bg, eW, af, cR, cS, eX, eY int32
	var eZ, cT, j, cU, ag, e0, e1, e2, e3, P, Q, cV, cW, e4, e5, bh int32
	var bi, cX, cY, cZ, c0, R, c1, u, c2, bj, e6, e7, v, c3, w, c4 int32
	var c5, c6, c7, c8, c9, da, db, bk, dc, dd, de, e8, df, bl, e9, dg int32
	var fa, fb, dh, di, dj, dk, dl, dm, dn, do, dp, ah, ai, aj, ak, al int32
	var am, dq, dr, S, T, U, V, W, an, ao, ap, aq, ar, ds, dt, as int32
	var at, au, av, aw, ax, ay, az, du, dv, aA, aB, aC, aN, aO, aP, dw int32
	var dx, aQ, aR, dy, dz, x, y, dA, aS, X, aD, aE, aF, dB, dC, dD int32
	var bm, z, A, B, C, dE, dF, D, E, F, dG, dH, dI, dJ, bn, bo int32
	var dK, G, l, dL, dM, aT, dN, dO, aG int32
	var fc int64
	_, _, _ = dV, dX, d0
	bp = 0
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	dQ = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(dQ)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	if l3 == bp {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 16153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 104795
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, aK+104387, b)
	a = m.M
a:
	bD = m.G1
	Fn3157(m, bD+16120, 121, bD+1858)
	a = m.M
	aG = 0
d:
	m.G0 = b + 128
	return aG
c:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		aG = l
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dN {
		aG = l
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dO
	if dO != 0 {
		aG = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aG = l
	goto d
h:
	dK = m.G1
	Fn3157(m, dK+16120, bo, dK+1858)
	a = m.M
	G = bn
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		aL = H
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = d2
ae:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[28])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto af
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, aL, bF)
	a = m.M
	f = d5
ag:
	if f != 0 {
		goto ah
	}
	bn = e
	bo = 127
	goto h
x:
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	by = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if by != 0 {
		e = by
		goto w
	}
	bz = 121
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		bn = bA
		bo = bz
		goto h
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	bn = bC
	bo = bz
	goto h
ai:
	if n == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	bs = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[26])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	if bt < 1 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if dW != 12 {
		goto x
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[27]))) = bv
	Y = *(*int32)(unsafe.Add(a, uint32(bu+815668+bv<<2)+1052))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	dX = m.Env.PyObject_Init(m, Y, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	e = Y
	goto w
t:
	if l2 != 1 {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	H = aI
	goto i
u:
	dR = m.G1
	dS = Fn3241(m, l3, l1+l2<<2, b+96, b+60, l2, aU, dR+16153)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dS < 0 {
		goto ai
	}
	if l2 != 0 {
		H = n
		goto i
	}
	if n != 0 {
		H = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 16153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 104795
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aH+104387, b+32)
	a = m.M
	goto a
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto u
af:
	d6 = m.Env.PyObject_GetAttr(m, aL, bF)
	a = m.M
	f = d6
	goto ag
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G25
	if d7 != d8 {
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bH <= 1073741823 {
		goto am
	}
	d = f
j:
	aY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn3257(m, b+96, 5, ed<<1+124, bL<<25>>31+int32(uint32(bL)>>2)&7)
	a = m.M
	if g != 0 {
		goto an
	}
	dz = 129
ao:
	x = dz
	y = 0
b:
	dA = m.G1
	Fn3157(m, dA+16120, x, dA+1858)
	a = m.M
	z = d
	A = 0
	B = y
	C = g
e:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		D = A
		E = B
		F = C
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		D = A
		E = B
		F = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	D = A
	E = B
	F = C
k:
	if F == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if E == 0 {
		G = e
		l = D
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		G = e
		l = D
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		G = e
		l = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	l = D
	goto c
f:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	dD = m.G1
	Fn3157(m, dD+16120, aS, dD+1858)
	a = m.M
	bm = 0
	if aD == bm {
		D = bm
		E = aE
		F = aF
		goto k
	}
	z = aD
	A = bm
	B = aE
	C = aF
	goto e
z:
	if 1073741823 < aX {
		d = aM
		goto j
	}
	bK = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aM
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aM
	goto j
al:
	bJ = m.Env.PyObject_Str(m, f)
	a = m.M
	if bJ != 0 {
		goto ap
	}
	aW = 0
	aS = 127
	X = f
	aD = aW
	aE = aW
	aF = aW
	goto f
am:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	aX = bI
	aM = f
	goto z
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = d9
	aM = bJ
	goto z
an:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		dz = 133
		goto ao
	}
	bM = 0
	bN = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32])))
	ef = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if bM <= eg {
		goto aq
	}
	dn = 0
	do = bM
ar:
	dp = 0
	ah = k
	ai = 133
	aj = dp
	ak = dn
	al = do
	am = dp
A:
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dr
	if dr != 0 {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = ai
	T = aj
	U = ak
	V = al
	W = am
g:
	if T == 0 {
		as = S
		at = U
		au = V
		av = W
		goto m
	}
	an = S
	ao = T
	ap = U
	aq = V
	ar = W
B:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	as = an
	at = ap
	au = aq
	av = ar
m:
	if av == 0 {
		aA = as
		aB = at
		aC = au
		goto n
	}
	aw = as
	ax = at
	ay = au
	az = av
C:
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aA = aw
	aB = ax
	aC = ay
n:
	if aB == 0 {
		aQ = aA
		aR = aC
		goto o
	}
	aN = aA
	aO = aB
	aP = aC
as:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		aQ = aN
		aR = aP
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		aQ = aN
		aR = aP
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aQ = aN
	aR = aP
o:
	dy = m.G1
	Fn3157(m, dy+16120, aQ, dy+1858)
	a = m.M
	z = d
	A = 0
	B = aR
	C = g
	goto e
aq:
	bO = 0
	bP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[34])))
	ei = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < bO {
		goto D
	}
	Z = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	c = Fn3155(m, Z+688520, ek, e, el, em, en)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[38])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[40])))
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aZ, ep)
	a = m.M
	if ab == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		h = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bR + 1
	h = ab
E:
	bU = 0
	bV = 144
	ac = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	I = Fn3155(m, ac+688536, et, bU, eu, ev, ew)
	a = m.M
	if I != 0 {
		goto au
	}
	an = bV
	ao = h
	ap = 0
	aq = c
	ar = bU
	goto B
D:
	dn = bO
	do = 0
	goto ar
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto F
	}
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bS, er)
	a = m.M
	if es != 0 {
		goto av
	}
	x = 141
	y = c
	goto b
F:
	bT = Fn3160(m, aZ)
	a = m.M
	if bT != 0 {
		h = bT
		goto E
	}
	x = 141
	y = c
	goto b
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	J = Fn3258(m, c, I)
	a = m.M
	if J == 0 {
		an = bV
		ao = h
		ap = 0
		aq = c
		ar = I
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ey = m.G22
	if ex == ey {
		goto aw
	}
	o = 0
	K = h
	b2 = b + 64 | 4
	b3 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	b4 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	p = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[44])))
	if p == 0 {
		ce = o
		cf = K
		cg = J
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b5 + 1
az:
	q = m.Env.PyObject_Vectorcall(m, K, b2, b3, p)
	a = m.M
	if o == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if q != 0 {
		goto aA
	}
	a2 = 0
	ce = a2
	cf = a2
	cg = a2
ay:
	ba = ce
	bb = 141
	bc = cf
	bd = cg
	be = 0
aB:
	if ba == 0 {
		S = bb
		T = bc
		U = bd
		V = c
		W = be
		goto g
	}
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = c
	am = be
	goto A
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bY + 1
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	o = a1
	K = a0
	b2 = b + 64
	b3 = 2
	goto ax
aE:
	eR = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[45])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if cM == 0 {
		goto aF
	}
	eT = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, bf, cL, t)
	a = m.M
	cN = eT
aG:
	if 0 <= cN {
		goto aH
	}
	aS = 146
	X = t
	aD = d
	aE = c
	aF = g
	goto f
aA:
	eA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[46])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if ci == 0 {
		goto aI
	}
	eC = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, a3, ch, q)
	a = m.M
	cj = eC
aJ:
	if 0 <= cj {
		goto aK
	}
	aS = 141
	X = q
	aD = d
	aE = c
	aF = g
	goto f
aI:
	eD = m.Env.PyObject_SetAttr(m, a3, ch, q)
	a = m.M
	cj = eD
	goto aJ
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	cm = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[38])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47])))
	eF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eE, a4, eF)
	a = m.M
	if ad == 0 {
		goto aL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		i = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn + 1
	i = ad
M:
	cq = 150
	a5 = 0
	ae = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	L = Fn3155(m, ae+688552, eJ, a5, eK, eL, eM)
	a = m.M
	if L == a5 {
		aw = cq
		ax = a5
		ay = c
		az = i
		goto C
	}
	N = Fn3258(m, c, L)
	a = m.M
	if N != 0 {
		goto aM
	}
	aw = cq
	ax = L
	ay = c
	az = i
	goto C
aL:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto N
	}
	eG = m.G17
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, co, eH)
	a = m.M
	if eI != 0 {
		goto aN
	}
	x = 146
	y = c
	goto b
N:
	cp = Fn3160(m, a4)
	a = m.M
	if cp != 0 {
		i = cp
		goto M
	}
	x = 146
	y = c
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eO = m.G22
	if eN == eO {
		goto aO
	}
	r = 0
	O = i
	cx = b + 64 | 4
	cy = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	a8 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
	if s == 0 {
		cI = N
		cJ = r
		cK = O
		goto aQ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cz + 1
aR:
	t = m.Env.PyObject_Vectorcall(m, O, cx, cy, s)
	a = m.M
	if r == 0 {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto r
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if t != 0 {
		goto aE
	}
	a9 = 0
	cI = a9
	cJ = a9
	cK = a9
aQ:
	ba = cI
	bb = 146
	bc = cJ
	bd = 0
	be = cK
	goto aB
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ct + 1
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cu + 1
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	r = a7
	O = a6
	cx = b + 64
	cy = 2
	goto aP
aF:
	eU = m.Env.PyObject_SetAttr(m, bf, cL, t)
	a = m.M
	cN = eU
	goto aG
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cQ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[38])))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47])))
	eW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eV, bg, eW)
	a = m.M
	if af == 0 {
		goto aU
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		j = af
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	j = af
U:
	cU = 0
	ag = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	P = Fn3155(m, ag+688568, e0, cU, e1, e2, e3)
	a = m.M
	if P != 0 {
		goto aV
	}
	aN = 156
	aO = j
	aP = c
	goto as
aU:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto V
	}
	eX = m.G17
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cS, eY)
	a = m.M
	if eZ != 0 {
		goto aW
	}
	x = 152
	y = c
	goto b
V:
	cT = Fn3160(m, bg)
	a = m.M
	if cT != 0 {
		j = cT
		goto U
	}
	x = 152
	y = c
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	Q = Fn3258(m, c, P)
	a = m.M
	if Q == 0 {
		ah = P
		ai = 156
		aj = 0
		ak = j
		al = c
		am = cU
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G22
	if e4 == e5 {
		goto aX
	}
	R = j
	c1 = b + 64 | 4
	u = 0
	c2 = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bj = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	v = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[49])))
	if v == 0 {
		dc = Q
		dd = R
		de = u
		goto aZ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
a0:
	w = m.Env.PyObject_Vectorcall(m, R, c1, c2, v)
	a = m.M
	if u == 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto s
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	if w != 0 {
		goto a1
	}
	bk = 0
	dc = bk
	dd = bk
	de = bk
aZ:
	S = 152
	T = dc
	U = dd
	V = c
	W = de
	goto g
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
a2:
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + 1
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	R = bh
	c1 = b + 64
	u = bi
	c2 = 2
	goto aY
a1:
	e8 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[51])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if dg == 0 {
		goto a4
	}
	fa = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, bl, df, w)
	a = m.M
	dh = fa
a5:
	if 0 <= dh {
		goto a6
	}
	aS = 152
	X = w
	aD = d
	aE = c
	aF = g
	goto f
a4:
	fb = m.Env.PyObject_SetAttr(m, bl, df, w)
	a = m.M
	dh = fb
	goto a5
a6:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		z = d
		A = dk
		B = c
		C = g
		goto e
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	z = d
	A = dm
	B = c
	C = g
	goto e
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, ct, b, cu, ag, ah, aG, cv, cw, t, L, cx, cy, cz, N, aH int32
	var ai, aI, p, cA, aj, u, cB, aJ, ak, O, cC, cD, cE, aK, aL, aM int32
	var al, aN, cF, am, j, k, aO, aP, cG, an, cH, C, aQ, aR, cI, cJ int32
	var cK, aS, l, cL, aT, cM, aU, cN, cO, h, aV, aW, cP, cQ, P, Q int32
	var aX, aY, aZ, a0, D, v, a1, a2, w, a3, a4, a5, a6, a7, a8, R int32
	var a9, ba, bb, bc, bd, be, E, S, bf, bg, i, bh, T, bi, bj, bk int32
	var bl, bm, U, bn, bo, q, ao, bp, x, bq, y, br, n, c, bs, cR int32
	var ap, cS, F, bt, bu, cT, cU, cV, bv, o, cW, bw, cX, bx, cY, cZ int32
	var d, by, bz, c0, c1, c2, c3, bA, c4, bB, aq, bC, ar, as, bD, bE int32
	var at, bF, c5, G, bG, au, av, bH, c6, bI, aw, z, c7, c8, c9, V int32
	var ax, bJ, ay, bK, da, bL, az, bM, db, bN, H, aA, dc, W, bO, bP int32
	var dd, de, X, bQ, bR, bS, bT, bU, bV, A, Y, df, aB, dg, I, bW int32
	var bX, dh, di, dj, bY, e, dk, bZ, dl, b0, aC, dm, dn, aD, b1, do int32
	var dp, dq, dr, b2, b3, J, b4, b5, B, aE, b6, b7, Z, aa, f, g int32
	var r, b8, ab, b9, ca, cb, cc, cd, ce, ac, cf, cg, ad, ch, ci, cj int32
	var ck, ae, cl, cm, cn, co, cp, s, af, cq, cr, cs, K int32
	var ds int64
	_, _, _ = cz, cE, de
	aF = 0
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	cu = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	if l3 == aF {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto c
	}
	if ag == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 37160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104795
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, O+104387, b)
	a = m.M
c:
	cs = m.G1
	Fn4242(m, cs+37129, 174, cs+919)
	a = m.M
	K = 0
g:
	m.G0 = b + 80
	return K
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[53])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[54])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if C == aO {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		l = C
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	l = C
H:
	cL = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aU == 0 {
		goto aa
	}
	cN = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	h = cN
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	if h == 0 {
		i = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cQ = m.G22
	if cP == cQ {
		goto ac
	}
	D = h
	v = 0
	a1 = b + 60
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = Fn4239(m, D, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if v == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if w == a7 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = am
	if R == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		s = w
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		s = w
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		s = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = w
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		K = s
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		K = s
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = s
	goto g
af:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ag:
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
ah:
	cF = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	am = u
	j = al
	k = cF
	goto G
ai:
	if t == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aj = cA
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	if u == 0 {
		goto ak
	}
	cB = m.G5
	if u != cB {
		goto af
	}
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aJ != 0 {
		aj = aJ
		goto aj
	}
	ak = 0
	am = ak
	j = ak
	k = ak
	goto G
E:
	if l2 != 1 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	ai = N
	goto m
F:
	cv = m.G1
	cw = Fn4333(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cv+37160)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cw < 0 {
		goto ai
	}
	if l2 != 0 {
		ai = t
		goto m
	}
	if t != 0 {
		ai = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 37160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104795
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, L+104387, b+32)
	a = m.M
	goto c
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto F
a:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == bh {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if i == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if q != 0 {
		goto an
	}
	bp = 0
	n = bp
	c = bp
q:
	bs = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[54])))
	cS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ap, cS)
	a = m.M
	if F == 0 {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	o = F
K:
	cW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[56])))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bx == 0 {
		goto ap
	}
	cY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	d = cY
aq:
	if d != 0 {
		goto ar
	}
	f = 0
	g = o
	r = 177
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = am
	if ab == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cp = m.G1
	Fn4242(m, cp+37129, r, cp+919)
	a = m.M
	s = 0
	goto h
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto L
	}
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aR, cJ)
	a = m.M
	if cK != 0 {
		goto as
	}
	i = 0
	goto a
L:
	aS = Fn4249(m, an)
	a = m.M
	if aS != 0 {
		l = aS
		goto H
	}
	i = 0
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aa:
	cO = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	h = cO
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	D = Q
	v = P
	a1 = b + 56
	a2 = 2
	goto ad
ae:
	E = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == E {
		i = E
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		i = E
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = E
	goto a
an:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
av:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y == 0 {
		n = 0
		c = x
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		n = y
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	n = y
	c = x
	goto q
i:
	f = Z
	g = 0
	r = aa
	goto b
N:
	Z = 0
	aa = 177
	goto i
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aw
	}
	cT = m.G17
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bu, cU)
	a = m.M
	if cV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bv = Fn4249(m, ap)
	a = m.M
	if bv == 0 {
		goto N
	}
	o = bv
	goto K
ap:
	cZ = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	d = cZ
	goto aq
ar:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if c == d {
		W = 1
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if -1 < c1 {
		goto A
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c2&64 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if -1 < bA {
		goto P
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c4&64 == 0 {
		goto P
	}
	bB = 1
	if c == d {
		G = bB
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aq == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 1 <= bC {
		goto ay
	}
	bG = 0
az:
	W = bG
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dd == n {
		goto R
	}
	de = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = q
	if X == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if W != 0 {
		goto aA
	}
	f = 0
	g = A
	r = 176
	goto b
A:
	dc = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dc
	goto z
P:
	if bA&67108864 == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= au {
		goto aB
	}
	aA = 0
S:
	W = aA
	goto z
d:
	bG = G
	goto az
ax:
	at = c
aC:
	if at == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != d {
		at = bF
		goto aC
	}
	G = bB
	goto d
ay:
	ar = aq + 16
	as = bC + -1
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = base.B2i32(bD == d)
	if bD == d {
		G = bE
		goto d
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aE
	}
	G = bE
	goto d
aD:
	c5 = m.G19
	G = base.B2i32(d == c5)
	goto d
aB:
	av = d + 16
	bH = au
aF:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == c6 {
		goto aG
	}
	bI = bH + -1
	if bI != 0 {
		av = av + 4
		bH = bI
		goto aF
	}
	aw = 0
aH:
	z = *(*int32)(unsafe.Add(a, uint32(d+16+aw<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if c9&64 == 0 {
		goto e
	}
	V = 1
	if c == z {
		H = V
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ax == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bJ < 1 {
		goto e
	}
	ay = ax + 16
	bK = bJ
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if da == z {
		H = V
		goto f
	}
	bL = bK + -1
	if bL == 0 {
		goto e
	}
	ay = ay + 4
	bK = bL
	goto aJ
aG:
	aA = 1
	goto S
f:
	aA = H
	goto S
aK:
	H = 0
	goto f
e:
	bN = aw + 1
	if bN != au {
		aw = bN
		goto aH
	}
	goto aK
aI:
	az = c
aL:
	if az == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bM != z {
		az = bM
		goto aL
	}
	H = V
	goto f
aM:
	db = m.G19
	if z == db {
		H = V
		goto f
	}
	goto e
aA:
	Y = m.G1
	Fn4242(m, Y+37129, 176, Y+919)
	a = m.M
	Fn4340(m, p, b+72, b+68, b+76)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57])))
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, df, aB, dg)
	a = m.M
	if I == 0 {
		goto aN
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		e = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bW + 1
	e = I
T:
	dk = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if b0 == 0 {
		goto aO
	}
	aC = 178
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+8445)
	a = m.M
	if dn != 0 {
		f = e
		g = A
		r = aC
		goto b
	}
	aD = 0
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, e, bZ, aD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b1 != 0 {
		J = b1
		goto U
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		f = e
		g = aD
		r = aC
		goto b
	}
	dp = m.G1
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+40250)
	a = m.M
	f = e
	g = aD
	r = aC
	goto b
V:
	f = 0
	g = A
	r = 178
	goto b
aN:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aP
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bX, di)
	a = m.M
	if dj == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bY = Fn4249(m, aB)
	a = m.M
	if bY == 0 {
		goto V
	}
	e = bY
	goto T
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	B = 0
	Fn4275(m, J, B, B, B)
	a = m.M
	aE = 178
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		Z = B
		aa = aE
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		Z = B
		aa = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Z = B
	aa = aE
	goto i
aO:
	b2 = 0
	b3 = m.Env.PyObject_Call(m, e, bZ, b2)
	a = m.M
	if b3 != 0 {
		J = b3
		goto U
	}
	f = e
	g = b2
	r = 178
	goto b
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 51863
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 104795
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+104387, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn4675(m, a8+51805, 202, a8+1805)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn4675(m, dh+51805, S, dh+1805)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 219
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn4685(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+41674, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 219
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn4675(m, cH+51805, J, cH+1805)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 226
	goto b
u:
	cv = m.G1
	Fn4675(m, cv+51805, 219, cv+1805)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[63])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn4680(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[61])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn4803(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+51863)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 51863
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 104795
	dz = m.G13
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+104387, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[66])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[63])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[67])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G22
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn4668(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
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
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G32
	if bJ == ec {
		goto aE
	}
	ed = m.G37
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 221
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 21106
	aQ = b4
	goto t
X:
	aR = 0
	aS = 219
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G26
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+104471, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 219
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 21106
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+41674, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 104795
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 104795
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 21106
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn4827(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G12
	if t == eF {
		goto aW
	}
	eG = m.G11
	if t != eG {
		goto aX
	}
aW:
	eH = m.G12
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[68])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 221
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 222
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 224
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 224
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 225
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 229
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 226
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dz, b, ba, aq, ar, bb, as, bc, at, bd, dA, dB, be, dC, bf int32
	var dD, bg, X, dE, au, dF, Y, bh, av, aw, bi, ax, bj, dG, bk, dH int32
	var bl, O, dI, bm, bn, dJ, dK, dL, c, g, d, dM, bo, f, bp, ay int32
	var dN, dO, h, bq, br, az, bs, Z, dP, P, dQ, dR, aA, dS, dT, dU int32
	var dV, i, bt, dW, dX, bu, bv, bw, bx, aa, by, dY, bz, bA, bB, o int32
	var aB, u, l, dZ, d0, bC, d1, aC, bD, aD, bE, aE, bF, aF, bG, bH int32
	var d2, d3, d4, bI, bJ, bK, bL, Q, bM, aG, y, bN, bO, bP, d5, d6 int32
	var w, bQ, bR, d7, aH, d8, d9, bS, bT, bU, bV, ab, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, r, ea, eb, ec, ed, ee, aI, b4, b5, b6, b7, ef int32
	var eg, R, eh, ei, aJ, ej, ek, el, b8, s, em, en, eo, ep, eq, aK int32
	var b9, ca, cb, er, S, cc, cd, z, ce, es, cf, cg, ch, T, ci, cj int32
	var ck, e, cl, et, eu, cm, cn, co, ac, ev, cp, j, aL, ad, q, t int32
	var ew, ex, cq, ey, aM, cr, aN, cs, aO, ct, aP, cu, cv, ez, eA, eB int32
	var cw, cx, cy, cz, n, ae, cA, cB, cC, cD, cE, cF, cG, eC, eD, eE int32
	var eF, v, aQ, cH, cI, eG, x, cJ, eH, eI, A, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, eJ, cU, cV, B, C, D, E, F, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, cW, G, af, H, U, I int32
	var ag, ah, a4, J, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, a5 int32
	var a6, c8, c9, a7, da, eK, a8, db, dc, a9, dd, de, K, L, N, df int32
	var dg, dh, di, dj, dk, k, p, ai, dl, dm, aj, dn, do, ak, dp, dq int32
	var dr, al, eL, eM, eN, am, ds, dt, an, du, dv, ao, dw, dx, dy, V int32
	var W int32
	var eO, eP int64
	_, _, _ = dI, dL, eN
	ap = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ba = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == ap {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto m
	}
	if aq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 46285
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21106
	dI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto av
	}
	bm = O + 4536
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	if l2 < 2 {
		goto ax
	}
	bn = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, O+104387, b)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	dy = m.G1
	Fn5516(m, dy+46245, 607, dy+2659)
	a = m.M
	V = b
	W = 0
f:
	m.G0 = V + 96
	return W
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	if dt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 46285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 21106
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+104387, b+32)
	a = m.M
	goto m
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	if bo&536870912 == 0 {
		goto az
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aA
	}
	dj = 610
aB:
	dk = m.G1
	Fn5516(m, dk+46245, dj, dk+2659)
	a = m.M
	k = b
	p = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if ai == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if aj == 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ak == 0 {
		V = k
		W = p
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		V = k
		W = p
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		V = k
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = k
	W = p
	goto f
G:
	switch l2 + -2 {
	case 0:
		av = ap
		goto L
	case 1:
		goto aC
	default:
		goto au
	}
H:
	dA = m.G1
	dB = Fn5653(m, l3, l1+l2<<2, b+64, b+80, l2, aq, dA+46285)
	a = m.M
	if dB < 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be != 0 {
		X = be
		goto aD
	}
	dC = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bf {
		goto aE
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	X = bg
aD:
	if 1 < uint32(l2) {
		c = X
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dE == 0 {
		dr = l2
		goto K
	}
	au = l2 + 1
	if au == 2 {
		c = X
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+80+au<<2)))
	if dF == 0 {
		dr = au
		goto K
	}
	c = X
	goto d
I:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto I
at:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto J
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if av != 0 {
		c = av
		goto d
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto aK
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
aK:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	c = bl
	goto d
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	av = Y
	goto L
av:
	bm = O + 5039
	goto aw
ax:
	bn = 2
	goto ay
r:
	if N == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if K == 0 {
		k = b
		p = L
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dh {
		k = b
		p = L
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = di
	if di != 0 {
		k = b
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = b
	p = L
	goto a
M:
	if 1073741823 < a8 {
		goto N
	}
	de = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = de
	if de != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	K = db
	L = dc
	N = dd
	goto r
O:
	eK = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = eK
	db = c9
	dc = 0
	a9 = a7
	dd = da
	goto M
t:
	c8 = m.G1
	Fn5516(m, c8+46245, a5, c8+2659)
	a = m.M
	c9 = 0
	a7 = f
	da = a6
	goto O
u:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if J == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if H == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	c7 = m.G1
	Fn5516(m, c7+46245, a4, c7+2659)
	a = m.M
	if ag == 0 {
		goto aM
	}
	c9 = af
	a7 = ag
	da = ah
	goto O
z:
	cW = 0
	G = cW
	af = aX
	H = aY
	U = aZ
	I = cW
	ag = a0
	ah = a1
	a4 = a2
	J = a3
	goto u
A:
	aX = aR
	aY = 0
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	goto z
b:
	aR = B
	aS = C
	aT = D
	aU = E
	aV = F
	aW = 0
	goto A
c:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G37
	if cl == et {
		goto aN
	}
	eu = m.G32
	if cl != eu {
		goto aO
	}
aN:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		j = e
		aL = cm
		ad = cm
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
	co = 0
	j = e
	aL = co
	ad = co
Q:
	q = 0
	t = aL
B:
	if ad != 0 {
		goto aP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = m.G37
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != ex {
		goto aQ
	}
	if cq <= t {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ey+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cr < 1073741824 {
		aO = aM
		ct = cr
		goto R
	}
	aP = aM
S:
	n = aP
	ae = t + 1
aR:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto T
	}
	eC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	v = eC
U:
	aQ = 615
	cH = 0
	if v != 0 {
		goto aT
	}
	cI = 0
	G = g
	af = n
	H = cI
	U = j
	I = cI
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
V:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	e = ck
	goto c
h:
	if T <= 1073741823 {
		goto aU
	}
	e = h
	goto c
W:
	B = 0
	C = c
	D = f
	E = h
	F = ch
	goto b
X:
	if b7 != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	T = ef
	goto h
i:
	b3 = 612
	r = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if r == 0 {
		ch = b3
		goto W
	}
	ea = m.G12
	if r == ea {
		goto Y
	}
	eb = m.G11
	if r == eb {
		goto Y
	}
	ec = m.G5
	if r != ec {
		goto aW
	}
Y:
	ed = m.G12
	aI = base.B2i32(r == ed)
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	b6 = 0
	if aI < b6 {
		B = b6
		C = c
		D = f
		E = h
		F = b3
		goto b
	}
	b7 = aI
	goto X
az:
	if bo&33554432 == 0 {
		goto aY
	}
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto aZ
	}
	dj = 618
	goto aB
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
a0:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483647), ay)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto aa
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if h == 0 {
		a5 = 611
		a6 = ay
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		Z = az
		goto a1
	}
	bs = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	Z = bs
a1:
	dP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[72])))
	dQ = m.G5
	if P != dQ {
		goto a2
	}
	dR = m.G5
	if c != dR {
		goto i
	}
	T = Z
	goto h
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G23
	if aA == dS {
		goto i
	}
	dT = m.G24
	if aA != dT {
		goto a3
	}
	if c == P {
		T = Z
		goto h
	}
	goto i
a3:
	dU = m.G25
	if aA != dU {
		goto i
	}
	if c == P {
		T = Z
		goto h
	}
	dV = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	b7 = base.B2i32(dV == 0)
	goto X
ab:
	b2 = 0
	aR = b2
	aS = i
	aT = b0
	aU = b2
	aV = b1
	aW = bZ
	goto A
ac:
	u = bB
	l = 0
ad:
	if aB != 0 {
		goto a4
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G37
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dZ != d0 {
		goto a5
	}
	if bC <= u {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d1+u<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bD < 1073741824 {
		aE = aC
		bF = bD
		goto ae
	}
	aF = aC
af:
	aG = u + 1
	y = aF
a6:
	if l == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	w = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483645), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto ag
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if w == 0 {
		bU = y
		goto ah
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d7 <= aH {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d8+aH<<2))) = w
	u = aG
	l = y
	goto ad
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		k = b
		p = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
	k = b
	p = d
	goto a
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G37
	if bt == dW {
		goto a9
	}
	dX = m.G32
	if bt != dX {
		goto ba
	}
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		bv = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	bv = 0
bb:
	bB = 0
	o = d
	aB = bv
	goto ac
ba:
	bw = 618
	bx = 0
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		by = 0
		B = by
		C = i
		D = bx
		E = by
		F = bw
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	if bz != 0 {
		bB = -1
		o = aa
		aB = bz
		goto ac
	}
	bZ = aa
	b0 = bx
	b1 = bw
	goto ab
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto aj
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	bY = 0
	aX = bY
	aY = bV
	aZ = i
	a0 = 0
	a1 = bY
	a2 = 618
	a3 = o
	goto z
ah:
	bV = 0
	ab = bU
	goto ai
bc:
	bM = 0
	if l == bM {
		goto bd
	}
	bU = l
	goto ah
j:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto ak
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if l == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	k = b
	p = i
	goto a
a4:
	bG = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bG != 0 {
		aG = u
		y = bG
		goto a6
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto j
	}
	d2 = m.G27
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn5540(m, bH, d3)
	a = m.M
	if d4 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	aF = aE
	goto af
a5:
	if bC <= u {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+16+u<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		aF = aD
		goto af
	}
	aE = aD
	bF = bE
	goto ae
bd:
	bZ = o
	b0 = bM
	b1 = 618
	goto ab
a8:
	d9 = m.Env.PyList_Append(m, i, w)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto al
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if d9 == 0 {
		u = aG
		l = y
		goto ad
	}
	bV = w
	ab = y
	goto ai
aW:
	ee = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aI = ee
	goto aX
aV:
	eg = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[74])))
	eh = m.G5
	if R != eh {
		goto be
	}
	ei = m.G5
	if c != ei {
		goto k
	}
	S = 0
l:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto am
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if S != 0 {
		goto bf
	}
	e = h
	goto c
bg:
	er = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	S = base.B2i32(er == 0)
	goto l
k:
	b8 = 612
	s = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if s == 0 {
		ch = b8
		goto W
	}
	em = m.G12
	if s == em {
		goto an
	}
	en = m.G11
	if s == en {
		goto an
	}
	eo = m.G5
	if s != eo {
		goto bh
	}
an:
	ep = m.G12
	aK = base.B2i32(s == ep)
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ao
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cb = 0
	if aK < cb {
		B = cb
		C = c
		D = f
		E = h
		F = b8
		goto b
	}
	S = aK
	goto l
be:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G23
	if aJ == ej {
		goto k
	}
	ek = m.G24
	if aJ != ek {
		goto bj
	}
	if c != R {
		goto k
	}
	S = 0
	goto l
bj:
	el = m.G25
	if aJ != el {
		goto k
	}
	if c != R {
		goto bg
	}
	S = 0
	goto l
bh:
	eq = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aK = eq
	goto bi
bf:
	z = m.Env.PySequence_List(m, h)
	a = m.M
	if z == 0 {
		a5 = 613
		a6 = h
		goto t
	}
	ce = 0
	es = m.Env.PyList_Sort(m, z)
	a = m.M
	if !(ce <= es) {
		B = ce
		C = z
		D = f
		E = h
		F = 613
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		e = z
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg == 0 {
		cj = h
		ck = z
		goto V
	}
	e = z
	goto c
aU:
	ci = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = h
		goto c
	}
	cj = c
	ck = h
	goto V
aO:
	ac = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ac == 0 {
		a5 = 614
		a6 = e
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	if cp != 0 {
		j = ac
		aL = -1
		ad = cp
		goto Q
	}
	B = 0
	C = ac
	D = f
	E = e
	F = 614
	goto b
g:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto ap
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= 1073741823 {
		goto bk
	}
	K = q
	L = f
	N = e
	goto r
aP:
	cu = m.T0[ad].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cu != 0 {
		n = cu
		ae = t
		goto aR
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto g
	}
	ez = m.G27
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn5540(m, cv, eA)
	a = m.M
	if eB != 0 {
		goto bl
	}
	aR = q
	aS = j
	aT = f
	aU = e
	aV = 614
	aW = 0
	goto A
R:
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
	aP = aO
	goto S
aQ:
	if cq <= t {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+16+t<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		aP = aN
		goto S
	}
	aO = aN
	ct = cs
	goto R
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	a8 = cz
	db = q
	dc = f
	a9 = f
	dd = e
	goto M
T:
	if cE == 0 {
		goto bm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eD != 0 {
		eE = Fn5520(m, d, n)
		a = m.M
		v = eE
		goto U
	}
bm:
	eF = Fn5521(m, d, n)
	a = m.M
	v = eF
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	eG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[75])))
	if x == 0 {
		cR = g
		cS = v
		goto bn
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ + 1
bo:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[73])))
	A = m.Env.PyObject_VectorcallMethod(m, eI, b+64, int32(-2147483646), x)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto aq
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto ar
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	if A != 0 {
		goto bp
	}
	cQ = 0
	cR = cQ
	cS = cQ
bn:
	G = cR
	af = n
	H = 0
	U = j
	I = cS
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
bp:
	cT = 0
	eJ = m.Env.PyDict_SetItem(m, f, n, A)
	a = m.M
	if !(cT <= eJ) {
		aX = n
		aY = cT
		aZ = j
		a0 = f
		a1 = e
		a2 = aQ
		a3 = A
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		q = n
		t = ae
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		q = n
		t = ae
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = n
	t = ae
	goto B
aM:
	K = af
	L = 0
	N = ah
	goto r
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, de, b, aU, ah, aV, ax, aW, ay, aX, az, aY, df, dg, aA, aZ int32
	var aB, a0, aC, a1, ai, dh, di, dj, dk, dl, a2, a3, aD, aE, dm, aF int32
	var aG, D, E, dn, do, dp, dq, a4, a5, aj, aH, F, a6, dr, a7, a8 int32
	var J, ds, dt, a9, ba, bb, bc, bd, w, be, K, du, dv, dw, dx, L int32
	var aI, aJ, bf, bg, dy, aK, dz, N, bh, bi, dA, dB, dC, bj, k, dD int32
	var bk, dE, bl, dF, dG, c, bm, bn, bo, bp, bq, dH, aL, dI, O, br int32
	var bs, dJ, dK, dL, bt, l, dM, bu, dN, bv, dO, dP, f, bw, bx, dQ int32
	var by, dR, bz, dS, dT, n, ak, bA, dU, bB, dV, bC, dW, dX, d, bD int32
	var bE, dY, dZ, d0, d1, d2, d3, d4, d5, al, bF, bG, bH, d6, am, an int32
	var ao, bI, bJ, bK, g, d7, bL, d8, bM, d9, ea, bN, eb, ec, ed, ee int32
	var bO, e, bP, bQ, bR, bS, bT, ef, aM, eg, P, bU, bV, eh, ei, ej int32
	var bW, o, ek, bX, el, bY, em, en, h, aN, bZ, b0, b1, eo, b2, ep int32
	var b3, eq, er, x, b4, es, et, aO, aP, b5, b6, b7, b8, G, b9, y int32
	var ca, eu, cb, ev, z, cc, p, cd, ce, cf, cg, ch, ci, cj, ck, aQ int32
	var ew, ex, aR, aS, cl, cm, cn, co, i, q, cp, cq, ey, A, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, Q, cD, cE, R, S, T int32
	var U, H, V, W, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, r, s int32
	var t, j, u, v, cM, cN, aa, ab, ac, ad, ae, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, B, cW, ap, cX, cY, I, C, cZ, c0, aq, c1, c2, ar int32
	var c3, c4, as, c5, c6, af, at, ez, eA, eB, au, c7, c8, av, c9, da int32
	var aw, db, dc, dd, ag int32
	var eC, eD int64
	_, _, _ = dj, ds, eB
	aT = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	if l3 == aT {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto e
	}
	if ah == 0 {
		goto w
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 21106
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+104387, b)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto j
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto k
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dd = m.G1
	Fn5905(m, dd+90877, 354, dd+1278)
	a = m.M
	ag = 0
g:
	m.G0 = b + 96
	return ag
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21106
	ez = m.G13
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+104387, b+32)
	a = m.M
	goto e
ag:
	af = E + 2
	goto d
ah:
	af = E + 3
	goto d
ai:
	af = l2 + aE
	goto d
h:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[78])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[79])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+844980+a8<<2)+2644))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ds = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	w = J
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
ak:
	K = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	L = Fn5897(m, K+730600, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 358
	aJ = w
A:
	bf = m.G1
	Fn5905(m, bf+90877, aI, bf+1278)
	a = m.M
	I = aJ
	C = 0
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ag = C
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		ag = C
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		ag = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ag = C
	goto g
C:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aG = l2
		goto am
	}
	aD = b + 64 + l2<<2
	aE = 0
an:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm == 0 {
		goto ai
	}
	aF = aE + 1
	if a3^aF != 3 {
		aD = aD + 4
		aE = aF
		goto an
	}
	aG = l2 + aF
am:
	if uint32(l2) < 3 {
		goto h
	}
	D = b + 64 + aG<<2
	E = aG
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if dn == 0 {
		af = E
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if do != 0 {
		goto ap
	}
	af = E + 1
	goto d
ad:
	dk = m.G1
	dl = Fn5962(m, l3, aV, b+80, b+64, l2, ah, dk+91764)
	a = m.M
	if dl < 0 {
		goto e
	}
	goto C
w:
	if l2 != 3 {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	df = m.G1
	dg = Fn5962(m, l3, aV, b+80, b+64, l2, ah, df+91764)
	a = m.M
	if dg < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto x
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto y
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dp == 0 {
		goto ag
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dq == 0 {
		goto ah
	}
	a4 = E + 4
	if a4 != 3 {
		D = D + 16
		E = a4
		goto ao
	}
	goto h
al:
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aK, dz)
	a = m.M
	if N == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	k = N
D:
	dD = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bl == 0 {
		goto ax
	}
	dF = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	c = dF
ay:
	bm = 0
	if c != 0 {
		goto az
	}
	bn = 0
	R = k
	S = bn
	T = bn
	U = bm
i:
	H = R
	V = S
	W = T
	X = 368
	Y = U
o:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	Z = 0
	if W == Z {
		aa = Z
		ab = V
		ac = Z
		ad = X
		ae = Y
		goto aA
	}
	r = V
	s = Z
	t = Z
	j = W
	u = X
	v = Y
a:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aa = s
	ab = r
	ac = t
	ad = u
	ae = v
aA:
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if aa == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if ac == 0 {
		B = ad
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		B = ad
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		B = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
b:
	cW = m.G1
	Fn5905(m, cW+90877, B, cW+1278)
	a = m.M
	ap = 0
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		I = w
		C = ap
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		I = w
		C = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	I = w
	C = ap
	goto l
z:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	a9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if a9 != 0 {
		w = a9
		goto aj
	}
	ba = 354
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		aI = ba
		aJ = bb
		goto A
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	aI = ba
	aJ = bd
	goto A
aw:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto G
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 368
	goto b
G:
	bj = Fn5908(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 368
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	dG = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	c = dG
	goto ay
H:
	cL = 0
	r = cI
	s = cL
	t = cJ
	j = c
	u = cK
	v = cL
	goto a
I:
	cH = 0
	cI = cH
	cJ = cH
	cK = 370
	goto H
s:
	H = g
	V = 0
	W = c
	X = 370
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 371
	goto H
az:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if O == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		l = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	l = O
L:
	dM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[86])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bv == 0 {
		goto aE
	}
	dO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	f = dO
aF:
	if f != 0 {
		goto aG
	}
	H = l
	V = 0
	W = c
	X = 370
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn5908(m, aL)
	a = m.M
	if bt == 0 {
		goto I
	}
	l = bt
	goto L
aE:
	dP = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	f = dP
	goto aF
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[87])))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bz == 0 {
		goto aI
	}
	dS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, by)
	a = m.M
	n = dS
aJ:
	ak = 0
	bA = 370
	if n != 0 {
		goto aK
	}
	an = 0
	ao = ak
t:
	r = an
	s = 0
	t = ao
	j = c
	u = bA
	v = f
	goto a
aI:
	dT = m.Env.PyObject_GetAttr(m, F, by)
	a = m.M
	n = dT
	goto aJ
c:
	d7 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[88])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+8445)
	a = m.M
	if ea != 0 {
		goto s
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, f, bL, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		e = bN
		goto N
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto s
	}
	ec = m.G1
	ed = m.G18
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+40250)
	a = m.M
	goto s
O:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bK
	goto c
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		g = am
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		g = am
		goto c
	}
	bK = am
	goto O
aK:
	dU = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bC == 0 {
		goto aN
	}
	dW = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	d = dW
aO:
	if d != 0 {
		goto aP
	}
	r = 0
	s = n
	t = ak
	j = c
	u = bA
	v = f
	goto a
aN:
	dX = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	d = dX
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dY = m.G5
	if d == dY {
		dZ = m.G1
		d0 = m.G13
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+49899)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G10
	if d3 != d4 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 != 1 {
		goto aR
	}
	g = d
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	d6 = m.G10
	am = Fn5898(m, d6, b+84, -2147483647)
	a = m.M
	if am != 0 {
		goto aM
	}
	an = d
	ao = bH
	goto t
aR:
	al = m.Env.PyDict_Copy(m, d)
	a = m.M
	if al == 0 {
		an = d
		ao = ak
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		g = al
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bK = al
		goto O
	}
	g = al
	goto c
N:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bT = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[84])))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aM, eg)
	a = m.M
	if P == 0 {
		goto aS
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		o = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
	o = P
S:
	ek = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[90])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 371
	if h != 0 {
		goto aV
	}
	bZ = 0
	r = e
	s = o
	t = bZ
	j = c
	u = aN
	v = bZ
	goto a
aL:
	bO = m.Env.PyObject_Call(m, f, bL, g)
	a = m.M
	if bO != 0 {
		e = bO
		goto N
	}
	H = g
	V = 0
	W = c
	X = 370
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn5908(m, aM)
	a = m.M
	if bW == 0 {
		goto J
	}
	o = bW
	goto S
aT:
	en = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	h = en
	goto aU
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	eo = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b3 == 0 {
		goto aX
	}
	eq = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, F, b2)
	a = m.M
	x = eq
aY:
	if x != 0 {
		goto aZ
	}
	b4 = 0
	r = e
	s = b4
	t = h
	j = c
	u = 372
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G22
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[93])))
	if z == 0 {
		r = e
		s = x
		t = G
		j = c
		u = aN
		v = y
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
a2:
	p = m.Env.PyObject_Vectorcall(m, G, b9, ca, z)
	a = m.M
	if y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if p != 0 {
		goto a3
	}
	aQ = 0
	r = e
	s = aQ
	t = aQ
	j = c
	u = aN
	v = aQ
	goto a
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + 1
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	G = aO
	b9 = b + 80
	y = aP
	ca = 2
	goto a1
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G22
	if ew == ex {
		goto a6
	}
	i = 0
	q = c
	cp = b + 80 | 4
	cq = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ey = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[94])))
	if A == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cr + 1
a9:
	cs = m.Env.PyObject_Vectorcall(m, q, cp, cq, A)
	a = m.M
	if i == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if cs != 0 {
		ap = cs
		goto aB
	}
	B = 368
	goto b
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	i = aS
	q = aR
	cp = b + 80
	cq = 2
	goto a7
a8:
	Q = 0
	if i == Q {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	S = e
	T = q
	U = Q
	goto i
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, de, b, aU, ah, aV, ax, aW, ay, aX, az, aY, df, dg, aA, aZ int32
	var aB, a0, aC, a1, ai, dh, di, dj, dk, dl, a2, a3, aD, aE, dm, aF int32
	var aG, D, E, dn, do, dp, dq, a4, a5, aj, aH, F, a6, dr, a7, a8 int32
	var J, ds, dt, a9, ba, bb, bc, bd, w, be, K, du, dv, dw, dx, L int32
	var aI, aJ, bf, bg, dy, aK, dz, N, bh, bi, dA, dB, dC, bj, k, dD int32
	var bk, dE, bl, dF, dG, c, bm, bn, bo, bp, bq, dH, aL, dI, O, br int32
	var bs, dJ, dK, dL, bt, l, dM, bu, dN, bv, dO, dP, f, bw, bx, dQ int32
	var by, dR, bz, dS, dT, n, ak, bA, dU, bB, dV, bC, dW, dX, d, bD int32
	var bE, dY, dZ, d0, d1, d2, d3, d4, d5, al, bF, bG, bH, d6, am, an int32
	var ao, bI, bJ, bK, g, d7, bL, d8, bM, d9, ea, bN, eb, ec, ed, ee int32
	var bO, e, bP, bQ, bR, bS, bT, ef, aM, eg, P, bU, bV, eh, ei, ej int32
	var bW, o, ek, bX, el, bY, em, en, h, aN, bZ, b0, b1, eo, b2, ep int32
	var b3, eq, er, x, b4, es, et, aO, aP, b5, b6, b7, b8, G, b9, y int32
	var ca, eu, cb, ev, z, cc, p, cd, ce, cf, cg, ch, ci, cj, ck, aQ int32
	var ew, ex, aR, aS, cl, cm, cn, co, i, q, cp, cq, ey, A, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, Q, cD, cE, R, S, T int32
	var U, H, V, W, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, r, s int32
	var t, j, u, v, cM, cN, aa, ab, ac, ad, ae, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, B, cW, ap, cX, cY, I, C, cZ, c0, aq, c1, c2, ar int32
	var c3, c4, as, c5, c6, af, at, ez, eA, eB, au, c7, c8, av, c9, da int32
	var aw, db, dc, dd, ag int32
	var eC, eD int64
	_, _, _ = dj, ds, eB
	aT = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	if l3 == aT {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto e
	}
	if ah == 0 {
		goto w
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 21106
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+104387, b)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto j
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto k
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dd = m.G1
	Fn5905(m, dd+90812, 572, dd+1278)
	a = m.M
	ag = 0
g:
	m.G0 = b + 96
	return ag
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21106
	ez = m.G13
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+104387, b+32)
	a = m.M
	goto e
ag:
	af = E + 2
	goto d
ah:
	af = E + 3
	goto d
ai:
	af = l2 + aE
	goto d
h:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[95])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+844980+a8<<2)+2680))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ds = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	w = J
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
ak:
	K = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	L = Fn5897(m, K+730768, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 576
	aJ = w
A:
	bf = m.G1
	Fn5905(m, bf+90812, aI, bf+1278)
	a = m.M
	I = aJ
	C = 0
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ag = C
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		ag = C
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		ag = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ag = C
	goto g
C:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aG = l2
		goto am
	}
	aD = b + 64 + l2<<2
	aE = 0
an:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm == 0 {
		goto ai
	}
	aF = aE + 1
	if a3^aF != 3 {
		aD = aD + 4
		aE = aF
		goto an
	}
	aG = l2 + aF
am:
	if uint32(l2) < 3 {
		goto h
	}
	D = b + 64 + aG<<2
	E = aG
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if dn == 0 {
		af = E
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if do != 0 {
		goto ap
	}
	af = E + 1
	goto d
ad:
	dk = m.G1
	dl = Fn5962(m, l3, aV, b+80, b+64, l2, ah, dk+91764)
	a = m.M
	if dl < 0 {
		goto e
	}
	goto C
w:
	if l2 != 3 {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	df = m.G1
	dg = Fn5962(m, l3, aV, b+80, b+64, l2, ah, df+91764)
	a = m.M
	if dg < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto x
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto y
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dp == 0 {
		goto ag
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dq == 0 {
		goto ah
	}
	a4 = E + 4
	if a4 != 3 {
		D = D + 16
		E = a4
		goto ao
	}
	goto h
al:
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aK, dz)
	a = m.M
	if N == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	k = N
D:
	dD = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bl == 0 {
		goto ax
	}
	dF = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	c = dF
ay:
	bm = 0
	if c != 0 {
		goto az
	}
	bn = 0
	R = k
	S = bn
	T = bn
	U = bm
i:
	H = R
	V = S
	W = T
	X = 586
	Y = U
o:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	Z = 0
	if W == Z {
		aa = Z
		ab = V
		ac = Z
		ad = X
		ae = Y
		goto aA
	}
	r = V
	s = Z
	t = Z
	j = W
	u = X
	v = Y
a:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aa = s
	ab = r
	ac = t
	ad = u
	ae = v
aA:
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if aa == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if ac == 0 {
		B = ad
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		B = ad
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		B = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
b:
	cW = m.G1
	Fn5905(m, cW+90812, B, cW+1278)
	a = m.M
	ap = 0
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		I = w
		C = ap
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		I = w
		C = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	I = w
	C = ap
	goto l
z:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	a9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if a9 != 0 {
		w = a9
		goto aj
	}
	ba = 572
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		aI = ba
		aJ = bb
		goto A
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	aI = ba
	aJ = bd
	goto A
aw:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto G
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 586
	goto b
G:
	bj = Fn5908(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 586
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	dG = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	c = dG
	goto ay
H:
	cL = 0
	r = cI
	s = cL
	t = cJ
	j = c
	u = cK
	v = cL
	goto a
I:
	cH = 0
	cI = cH
	cJ = cH
	cK = 588
	goto H
s:
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 589
	goto H
az:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if O == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		l = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	l = O
L:
	dM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[99])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bv == 0 {
		goto aE
	}
	dO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	f = dO
aF:
	if f != 0 {
		goto aG
	}
	H = l
	V = 0
	W = c
	X = 588
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn5908(m, aL)
	a = m.M
	if bt == 0 {
		goto I
	}
	l = bt
	goto L
aE:
	dP = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	f = dP
	goto aF
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[87])))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bz == 0 {
		goto aI
	}
	dS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, by)
	a = m.M
	n = dS
aJ:
	ak = 0
	bA = 588
	if n != 0 {
		goto aK
	}
	an = 0
	ao = ak
t:
	r = an
	s = 0
	t = ao
	j = c
	u = bA
	v = f
	goto a
aI:
	dT = m.Env.PyObject_GetAttr(m, F, by)
	a = m.M
	n = dT
	goto aJ
c:
	d7 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[88])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+8445)
	a = m.M
	if ea != 0 {
		goto s
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, f, bL, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		e = bN
		goto N
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto s
	}
	ec = m.G1
	ed = m.G18
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+40250)
	a = m.M
	goto s
O:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bK
	goto c
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		g = am
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		g = am
		goto c
	}
	bK = am
	goto O
aK:
	dU = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bC == 0 {
		goto aN
	}
	dW = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	d = dW
aO:
	if d != 0 {
		goto aP
	}
	r = 0
	s = n
	t = ak
	j = c
	u = bA
	v = f
	goto a
aN:
	dX = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	d = dX
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dY = m.G5
	if d == dY {
		dZ = m.G1
		d0 = m.G13
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+49899)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G10
	if d3 != d4 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 != 1 {
		goto aR
	}
	g = d
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	d6 = m.G10
	am = Fn5898(m, d6, b+84, -2147483647)
	a = m.M
	if am != 0 {
		goto aM
	}
	an = d
	ao = bH
	goto t
aR:
	al = m.Env.PyDict_Copy(m, d)
	a = m.M
	if al == 0 {
		an = d
		ao = ak
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		g = al
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bK = al
		goto O
	}
	g = al
	goto c
N:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bT = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[84])))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aM, eg)
	a = m.M
	if P == 0 {
		goto aS
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		o = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
	o = P
S:
	ek = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[90])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 589
	if h != 0 {
		goto aV
	}
	bZ = 0
	r = e
	s = o
	t = bZ
	j = c
	u = aN
	v = bZ
	goto a
aL:
	bO = m.Env.PyObject_Call(m, f, bL, g)
	a = m.M
	if bO != 0 {
		e = bO
		goto N
	}
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn5908(m, aM)
	a = m.M
	if bW == 0 {
		goto J
	}
	o = bW
	goto S
aT:
	en = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	h = en
	goto aU
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	eo = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b3 == 0 {
		goto aX
	}
	eq = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, F, b2)
	a = m.M
	x = eq
aY:
	if x != 0 {
		goto aZ
	}
	b4 = 0
	r = e
	s = b4
	t = h
	j = c
	u = 590
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G22
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[93])))
	if z == 0 {
		r = e
		s = x
		t = G
		j = c
		u = aN
		v = y
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
a2:
	p = m.Env.PyObject_Vectorcall(m, G, b9, ca, z)
	a = m.M
	if y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if p != 0 {
		goto a3
	}
	aQ = 0
	r = e
	s = aQ
	t = aQ
	j = c
	u = aN
	v = aQ
	goto a
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + 1
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	G = aO
	b9 = b + 80
	y = aP
	ca = 2
	goto a1
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G22
	if ew == ex {
		goto a6
	}
	i = 0
	q = c
	cp = b + 80 | 4
	cq = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ey = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[94])))
	if A == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cr + 1
a9:
	cs = m.Env.PyObject_Vectorcall(m, q, cp, cq, A)
	a = m.M
	if i == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if cs != 0 {
		ap = cs
		goto aB
	}
	B = 586
	goto b
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	i = aS
	q = aR
	cp = b + 80
	cq = 2
	goto a7
a8:
	Q = 0
	if i == Q {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	S = e
	T = q
	U = Q
	goto i
}
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21106
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+104387, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn6406(m, dm+89865, 2594, dm+1553)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 21106
	ev = m.G13
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+104387, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G22
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn6392(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G10
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104])))
	if bv == dI {
		goto am
	}
	dK = m.G38
	if bv != dK {
		goto an
	}
am:
	dL = Fn6538(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2596
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn6406(m, c7+89865, g, c7+1553)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn6510(m, l3, a5, b+80, b+64, l2, ab, dt+91764)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn6510(m, l3, a5, b+80, b+64, l2, ab, do+91764)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn6406(m, bu+89865, 2595, bu+1553)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G17
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2596
	goto a
E:
	bt = Fn6409(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2596
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2600
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[105])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[106])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G22
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn6392(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2596
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[108])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[109])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2597
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2597
	goto a
O:
	b0 = Fn6409(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2597
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[110])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2598
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[102])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2600
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G17
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn6409(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[112])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G22
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[113])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G22
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[114])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2597
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2597
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn6651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21106
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+104387, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn6406(m, dm+90049, 2693, dm+1553)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 21106
	ev = m.G13
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+104387, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G22
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn6392(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G10
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104])))
	if bv == dI {
		goto am
	}
	dK = m.G38
	if bv != dK {
		goto an
	}
am:
	dL = Fn6538(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2695
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn6406(m, c7+90049, g, c7+1553)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn6510(m, l3, a5, b+80, b+64, l2, ab, dt+91764)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn6510(m, l3, a5, b+80, b+64, l2, ab, do+91764)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn6406(m, bu+90049, 2694, bu+1553)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G17
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2695
	goto a
E:
	bt = Fn6409(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2695
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2699
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[105])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[106])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G22
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn6392(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2695
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[108])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[109])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2696
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2696
	goto a
O:
	b0 = Fn6409(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2696
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[116])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2697
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[102])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2699
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G17
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn6409(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[117])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G22
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[113])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G22
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[114])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2696
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2696
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 51863
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 104795
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+104387, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn7028(m, a8+51839, 164, a8+1830)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn7028(m, dh+51839, S, dh+1830)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 176
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn7038(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+41674, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 176
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn7028(m, cH+51839, J, cH+1830)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 183
	goto b
u:
	cv = m.G1
	Fn7028(m, cv+51839, 176, cv+1830)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[122])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn7031(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[121])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn7161(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+51863)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 51863
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 104795
	dz = m.G13
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+104387, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[122])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[125])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[122])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[126])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G22
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn7021(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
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
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G32
	if bJ == ec {
		goto aE
	}
	ed = m.G37
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[122])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 178
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 21106
	aQ = b4
	goto t
X:
	aR = 0
	aS = 176
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G26
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+104471, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 176
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 21106
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+41674, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 104795
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 104795
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 21106
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn7185(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G12
	if t == eF {
		goto aW
	}
	eG = m.G11
	if t != eG {
		goto aX
	}
aW:
	eH = m.G12
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[127])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 178
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 179
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 181
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 181
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 182
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 186
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 183
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cL, b, c, cM, cN, aC, cO, cP, cQ, cR, aq, aD, cS, cT, t, u int32
	var aE, cU, cV, cW, aF, cX, cY, aG, aH, aI, af, cZ, aJ, aK, aL, c0 int32
	var c1, ag, e, E, ah, d, s, c2, c3, aM, c4, ar, aN, as, aO, aP int32
	var at, au, aQ, aR, c5, c6, c7, aS, aT, aU, aV, aW, aX, aY, ai, aZ int32
	var aj, a0, a1, a2, ak, a3, a4, a5, c8, c9, F, av, a6, a7, a8, da int32
	var db, dc, dd, de, df, dg, dh, a9, ba, di, G, g, bb, bc, aw, H int32
	var bd, dj, dk, dl, dm, dn, do, dp, be, bf, bg, bh, v, bi, dq, dr int32
	var ds, bj, dt, du, dv, j, bk, bl, bm, dw, dx, dy, dz, bn, bo, bp int32
	var bq, br, dA, ax, U, I, bs, dB, dC, dD, dE, dF, dG, dH, bt, bu int32
	var bv, bw, w, bx, dI, dJ, dK, by, dL, dM, dN, k, bz, bA, bB, dO int32
	var dP, dQ, dR, bC, bD, bE, bF, bG, dS, al, h, bH, dT, dU, dV, bI int32
	var dW, J, dX, bJ, dY, dZ, d0, d1, bK, d2, d3, d4, d5, bL, d6, d7 int32
	var d8, d9, bM, ea, eb, ec, K, bN, ed, ee, ef, eg, eh, ei, ej, bO int32
	var bP, L, N, O, o, bQ, ek, l, bR, el, em, bS, en, eo, ep, bT int32
	var eq, er, es, bU, p, bV, bW, V, f, et, P, bX, eu, ev, ew, ex int32
	var ey, ez, eA, bY, bZ, b0, eB, n, b1, eC, eD, b2, eE, eF, eG, b3 int32
	var eH, eI, eJ, b4, q, b5, b6, W, i, Q, eK, b7, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, x, b8, eV, eW, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ay, ci, cj, ck, am, cl, cm, an, ao, X, Y, cn, co int32
	var cp, cq, cr, cs, R, S, ct, cu, cv, az, y, r, z, A, B, C int32
	var D, cw, cx, Z, aa, ab, ac, ad, ae, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, T, aA, eX, cI, ap, aB int32
	var eY, eZ, cJ, cK int64
	var e0 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, dl, ds, dD, dK, dV, d0, d4, d8, ec, ef, ep, ew, eG, eN
	cL = m.G0
	b = cL - 288
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cM {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		aB = 0
	}
w:
	m.G0 = b + 288
	return aB
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8648(m, l0)
	a = m.M
	aB = ap
	goto w
b:
	aA = 0
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eX == aA {
		ap = aA
		goto i
	}
	cI = m.G1
	Fn8808(m)
	a = m.M
	Fn8637(m, cI+29050, T, cI+2181)
	a = m.M
	ap = aA
	goto i
x:
	if ab == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	if ac == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	if ad == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	if Z == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if ae == 0 {
		T = aa
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		T = aa
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		T = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = aa
	goto b
a:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	Z = D
	aa = z
	ab = A
	ac = y
	ad = B
	ae = C
	goto x
z:
	az = 0
	y = az
	r = ct
	z = cu
	A = e
	B = az
	C = cv
	D = az
	goto a
c:
	ct = g
	cu = R
	cv = S
	goto z
A:
	R = cs
	S = 0
	goto c
B:
	cr = 0
	y = co
	r = g
	z = cp
	A = e
	B = cr
	C = cq
	D = cr
	goto a
d:
	cn = 0
	y = cn
	r = g
	z = X
	A = e
	B = h
	C = Y
	D = cn
	goto a
j:
	X = 807
	Y = ao
	goto d
C:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(ek)+36))
	if bQ != 0 {
		goto af
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if bR <= 1073741823 {
		goto ag
	}
	f = l
e:
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(et)+32))
	if P != 0 {
		goto ah
	}
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX + 53195
	eu = m.G14
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bX+50000, b+176)
	a = m.M
	an = 0
q:
	y = 0
	r = g
	z = 808
	A = e
	B = h
	C = an
	D = f
	goto a
f:
	o = 0
	if L == o {
		Z = o
		aa = N
		ab = O
		ac = o
		ad = o
		ae = o
		goto x
	}
	y = o
	r = L
	z = N
	A = O
	B = o
	C = o
	D = o
	goto a
k:
	d = ag
	s = ah
D:
	if E != 0 {
		goto ai
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G37
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c2 != c3 {
		goto aj
	}
	if aM <= s {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c4+s<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aN < 1073741824 {
		aP = aN
		at = ar
		goto E
	}
	au = ar
F:
	ai = s + 1
	aZ = au
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ
	if aj == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
al:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	if ak == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G24
	c9 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[128])))
	if a5 != c8 {
		goto am
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto an
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		g = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	g = F
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if H != 0 {
		goto ao
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 53195
	dj = m.G14
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bd+50000, b+16)
	a = m.M
	ax = 0
I:
	R = 812
	S = ax
	goto c
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		goto ap
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = aL
	e = aK
	E = c0
	ah = c1
	goto k
ad:
	cN = m.G5
	if l2 == cN {
		goto aq
	}
	aC = 801
	if l2 == 0 {
		T = aC
		goto b
	}
	cO = m.G1
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetString(m, cQ, cO+29677)
	a = m.M
	T = aC
	goto b
aq:
	cR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[129])))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		t = aq
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[129])))
	t = cT
ar:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aE + 99464
		cU = m.G35
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		cW = m.Env.PyErr_Format(m, cV, aE+5851, b)
		a = m.M
		L = t
		N = 811
		O = 0
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = m.G37
	if aF == cX {
		goto as
	}
	cY = m.G32
	if aF != cY {
		goto at
	}
as:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG <= 1073741823 {
		goto au
	}
	ag = t
	e = u
	E = 0
	ah = 0
	goto k
at:
	aI = 811
	af = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if af != 0 {
		goto av
	}
	L = t
	N = aI
	O = 0
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	aH = 0
	ag = t
	e = u
	E = aH
	ah = aH
	goto k
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	if aJ == 0 {
		L = t
		N = aI
		O = af
		goto f
	}
	ag = t
	e = af
	E = aJ
	ah = -1
	goto k
ap:
	L = aL
	N = 801
	O = aK
	goto f
t:
	h = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if h != 0 {
		goto aw
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 15851
	dT = m.G14
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bH+50000, b+80)
	a = m.M
	R = 801
	S = 0
	goto c
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = dS
	goto t
l:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto K
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		ap = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	ap = aY
	goto i
ai:
	aQ = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aQ != 0 {
		ai = s
		aZ = aQ
		goto ak
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto l
	}
	c5 = m.G27
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn8661(m, aR, c6)
	a = m.M
	if c7 != 0 {
		goto ay
	}
	L = d
	N = 811
	O = e
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
	au = at
	goto F
aj:
	if aM <= s {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		au = as
		goto F
	}
	aP = aO
	at = as
	goto E
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
g:
	if G != 0 {
		g = G
		goto G
	}
	ct = d
	cu = 811
	cv = 0
	goto z
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 != 0 {
		goto aA
	}
	ba = a9
aB:
	di = m.Env.PyLong_FromLong(m, ba+1)
	a = m.M
	G = di
	goto g
am:
	df = m.G23
	if a5 != df {
		goto aC
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dg = m.Env.PyFloat_FromDouble(m, base.F64_add(e0, float64(1)))
	a = m.M
	G = dg
	goto g
an:
	a7 = av & 2
	a8 = int32(uint32(av) >> 3)
	if a8 == 1 {
		goto az
	}
	if a8 != 2 {
		goto aD
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	cJ = eY<<30 | eZ
	if a7 != 0 {
		goto aE
	}
	cK = cJ
aF:
	da = m.Env.PyLong_FromLongLong(m, cK+1)
	a = m.M
	G = da
	goto g
aD:
	db = m.G24
	dc = *(*int32)(unsafe.Add(a, uint32(db)+48))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	G = de
	goto g
aE:
	cK = 0 - cJ
	goto aF
aC:
	dh = m.Env.PyNumber_Add(m, d, F)
	a = m.M
	G = dh
	goto g
aA:
	ba = 0 - a9
	goto aB
u:
	I = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if I != 0 {
		goto aG
	}
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 53209
	dB = m.G14
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bs+50000, b+48)
	a = m.M
	R = 813
	S = 0
	goto c
ao:
	dm = m.G12
	if H == dm {
		goto L
	}
	dn = m.G11
	if H == dn {
		goto L
	}
	do = m.G5
	if H != do {
		goto aH
	}
L:
	dp = m.G12
	if H == dp {
		bh = aw
		goto M
	}
	U = aw
	goto u
M:
	v = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if v != 0 {
		goto aI
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 53195
	dq = m.G14
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bi+50000, b+32)
	a = m.M
	ax = 0
	goto I
aH:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if bf < be {
		ax = be
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == 0 {
		U = bg
		goto u
	}
	bh = bg
	goto M
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	j = m.Env.PyObject_VectorcallMethod(m, dv, b+240, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bm = 812
	if j == 0 {
		cs = bm
		goto A
	}
	dw = m.G12
	if j == dw {
		goto O
	}
	dx = m.G11
	if j == dx {
		goto O
	}
	dy = m.G5
	if j != dy {
		goto aK
	}
O:
	dz = m.G12
	bp = base.B2i32(j == dz)
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if bp != 0 {
		d = g
		s = ai
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = dA
	goto u
aK:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bo < bn {
		co = j
		cp = bm
		cq = bn
		goto B
	}
	bp = bo
	goto aL
aG:
	dE = m.G12
	if I == dE {
		goto Q
	}
	dF = m.G11
	if I == dF {
		goto Q
	}
	dG = m.G5
	if I != dG {
		goto aM
	}
Q:
	dH = m.G12
	if I == dH {
		bw = U
		goto R
	}
	al = U
	goto t
R:
	w = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	if w != 0 {
		goto aN
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx + 53209
	dI = m.G14
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, bx+50000, b+64)
	a = m.M
	R = 813
	S = 0
	goto c
aM:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if !(bt <= bu) {
		R = 813
		S = bt
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == 0 {
		al = bv
		goto t
	}
	bw = bv
	goto R
aN:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	k = m.Env.PyObject_VectorcallMethod(m, dN, b+240, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bB = 813
	if k == 0 {
		cs = bB
		goto A
	}
	dO = m.G12
	if k == dO {
		goto T
	}
	dP = m.G11
	if k == dP {
		goto T
	}
	dQ = m.G5
	if k != dQ {
		goto aP
	}
T:
	dR = m.G12
	bE = base.B2i32(k == dR)
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if bE == 0 {
		d = g
		s = ai
		goto D
	}
	goto ax
aP:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bD < bC {
		co = k
		cp = bB
		cq = bC
		goto B
	}
	bE = bD
	goto aQ
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		J = al
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = dW
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if dX == 0 {
		bJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ + 8220
		dY = m.G14
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bJ+50000, b+96)
		a = m.M
		X = 803
		Y = 0
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d1 == 0 {
		bK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK + 20946
		d2 = m.G14
		d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
		d4 = m.Env.PyErr_Format(m, d3, bK+50000, b+112)
		a = m.M
		X = 804
		Y = 0
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if d5 == 0 {
		bL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL + 7264
		d6 = m.G14
		d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
		d8 = m.Env.PyErr_Format(m, d7, bL+50000, b+128)
		a = m.M
		X = 805
		Y = 0
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if d9 == 0 {
		bM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM + 11167
		ea = m.G14
		eb = *(*int32)(unsafe.Add(a, uint32(ea)))
		ec = m.Env.PyErr_Format(m, eb, bM+50000, b+144)
		a = m.M
		X = 806
		Y = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K == 0 {
		bN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN + 53209
		ed = m.G14
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, bN+50000, b+160)
		a = m.M
		ao = 0
		goto j
	}
	eg = m.G12
	if K == eg {
		goto V
	}
	eh = m.G11
	if K == eh {
		goto V
	}
	ei = m.G5
	if K != ei {
		goto aS
	}
V:
	ej = m.G12
	bQ = base.B2i32(K == ej)
	goto C
aS:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto C
	}
	ao = bO
	goto j
af:
	if l != 0 {
		goto aT
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bS + 53209
	en = m.G14
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bS+50000, b+224)
	a = m.M
	ao = 0
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	em = *(*int32)(unsafe.Add(a, uint32(el)+36))
	f = em
	goto e
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
aU:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eq
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	bU = 0
	p = m.Env.PyObject_VectorcallMethod(m, es, b+240, int32(-2147483646), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if p == 0 {
		ao = bU
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	if V == 1073741823 {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		f = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = p
	goto e
ah:
	ex = m.G12
	if P == ex {
		goto X
	}
	ey = m.G11
	if P == ey {
		goto X
	}
	ez = m.G5
	if P != ez {
		goto aV
	}
X:
	eA = m.G12
	b0 = base.B2i32(P == eA)
aW:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(eB)+32))
	if b0 != 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 <= 1073741823 {
		goto aY
	}
	i = n
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if eK != 0 {
		goto aZ
	}
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7 + 50223
	eL = m.G14
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, b7+50000, b+192)
	a = m.M
	y = 0
	r = g
	z = 809
	A = e
	B = h
	C = i
	D = f
	goto a
aV:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bZ < bY {
		an = bY
		goto q
	}
	b0 = bZ
	goto aW
aX:
	if n != 0 {
		goto a0
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2 + 53195
	eE = m.G14
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, b2+50000, b+208)
	a = m.M
	an = 0
	goto q
aY:
	*(*int32)(unsafe.Add(a, uint32(n))) = b1 + 1
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+32))
	i = eD
	goto h
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eH
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n
	b4 = 0
	q = m.Env.PyObject_VectorcallMethod(m, eJ, b+240, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if q == 0 {
		an = b4
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		i = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	if W == 1073741823 {
		i = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		i = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = q
	goto h
aZ:
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eT
	eU = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[133])))
	if x != 0 {
		goto a2
	}
	ci = h
	cj = i
	ck = f
a3:
	y = 0
	r = g
	z = 801
	A = e
	B = ci
	C = cj
	D = ck
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = b9
	goto w
a2:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + 1
a5:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[134])))
	b9 = m.Env.PyObject_VectorcallMethod(m, eW, b+240, int32(-2147483646), x)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if b9 != 0 {
		goto a4
	}
	ay = 0
	ci = ay
	cj = ay
	ck = ay
	goto a3
}
func Fn9031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var di, e, bc, dj, aD, dk, R, bd, dl, be, bf, dm, dn, do, aE, dp int32
	var S, aF, bg, dq, dr, bh, ds, aG, dt, T, bi, bj, du, dv, dw, bk int32
	var y, dx, bl, dy, bm, dz, dA, o, bn, bo, bp, bq, dB, aH, dC, U int32
	var br, bs, dD, dE, dF, bt, f, aI, dG, bu, bv, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, ag, dS, aJ, ah, bw, b, bx, dT, aK, dU int32
	var V, by, bz, dV, dW, dX, bA, g, aL, dY, bB, bC, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ai, ea, aM, aj, bD, c, bE, eb, aN int32
	var ec, W, bF, bG, ed, ee, ef, bH, h, aO, eg, bI, bJ, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, ak, es, aP, al, bK, d, bL, et int32
	var aQ, eu, X, bM, bN, ev, ew, ex, bO, i, aR, ey, bP, bQ, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, aS, an, bR, j, bS int32
	var eL, aT, eM, Y, bT, bU, eN, eO, eP, bV, k, aU, eQ, bW, bX, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, ao, e2, aV, ap, bY, p int32
	var bZ, e3, aW, e4, Z, b0, b1, e5, e6, e7, b2, l, aX, e8, b3, b4 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aq, fk, ar, aY, b5 int32
	var q, b6, b7, b8, fl, fm, fn, fo, fp, fq, J, K, L, N, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, fr int32
	var aZ, fs, aa, cp, cq, ft, fu, fv, cr, z, fw, cs, fx, ct, fy, fz int32
	var O, ab, cu, cv, fA, fB, a0, a1, cw, cx, cy, cz, P, ac, cA, cB int32
	var cC, B, cD, cE, cF, cG, cH, cI, cJ, cK, as, cL, fC, fD, fE, at int32
	var cM, cN, fF, a2, fG, ad, cO, cP, fH, fI, fJ, cQ, cR, cS, a3, au int32
	var ae, Q, a4, a5, cT, cU, cV, cW, cX, cY, cZ, c0, a6, a7, a8, a9 int32
	var ba, bb, af, av, aw, ax, ay, az, aA, aB, c1, c2, r, s, t, u int32
	var v, w, x, c3, c4, C, D, E, F, G, H, I, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, n, dh, aC int32
	di = m.G0
	e = di - 48
	m.G0 = e
	bc = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[135])))
	aD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[136])))
	dk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aD, dk)
	a = m.M
	if R == 0 {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if bd < 1073741824 {
		goto ar
	}
	dl = m.G5
	if R == dl {
		goto e
	}
c:
	cN = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[135])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[136])))
	fG = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a2, fG)
	a = m.M
	if ad == 0 {
		goto as
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		aC = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	aC = ad
f:
	m.G0 = e + 48
	return aC
a:
	dh = m.G1
	Fn8910(m, dh+4072, n, dh+1306)
	a = m.M
	aC = 0
	goto f
d:
	if E == 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto h
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if G == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		goto i
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if H == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	if I == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if D == 0 {
		n = C
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		n = C
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		n = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = C
	goto a
b:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	goto d
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if o == 0 {
		C = av
		D = aw
		E = ax
		F = ay
		G = az
		H = aA
		I = aB
		goto d
	}
	r = av
	s = aw
	t = ax
	u = ay
	v = az
	w = aA
	x = aB
	goto b
m:
	af = a6
	av = a7
	aw = bn
	ax = a8
	ay = a9
	az = ba
	aA = bb
	aB = 0
	goto l
w:
	c0 = 0
	a6 = cW
	a7 = cX
	a8 = cY
	a9 = cZ
	ba = c0
	bb = c0
	goto m
x:
	cW = cT
	cX = cU
	cY = cV
	cZ = 0
	goto w
n:
	cT = a4
	cU = a5
	cV = 0
	goto x
y:
	Q = 0
	r = 117
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	goto b
z:
	ae = 0
	r = 117
	s = ae
	t = b
	u = ae
	v = ae
	w = ae
	x = ae
	goto b
A:
	au = 0
	r = 117
	s = au
	t = b
	u = c
	v = au
	w = au
	x = au
	goto b
B:
	a3 = 0
	r = 117
	s = a3
	t = b
	u = c
	v = d
	w = a3
	x = a3
	goto b
C:
	cS = 0
	r = 117
	s = cS
	t = b
	u = c
	v = d
	w = j
	x = cS
	goto b
D:
	r = 117
	s = 0
	t = b
	u = c
	v = d
	w = j
	x = p
	goto b
E:
	a4 = A
	a5 = 118
	goto n
at:
	if 1073741823 < at {
		n = as
		goto a
	}
	cR = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		n = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = as
	goto a
e:
	bh = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[137])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aG, dt)
	a = m.M
	if T == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		y = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
	y = T
F:
	dx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[138])))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bm == 0 {
		goto av
	}
	dz = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, y, bl)
	a = m.M
	o = dz
aw:
	bn = 0
	if o != 0 {
		goto ax
	}
	a4 = y
	a5 = 116
	goto n
G:
	if 1073741823 < aF {
		goto H
	}
	bg = aF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	dq = m.G5
	if S == dq {
		goto e
	}
	goto c
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto I
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bf, dn)
	a = m.M
	if do != 0 {
		goto ay
	}
	n = 115
	goto a
ar:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	S = R
	aF = be
	goto G
I:
	aE = Fn8913(m, aD)
	a = m.M
	if aE != 0 {
		goto az
	}
	n = 115
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
az:
	dp = *(*int32)(unsafe.Add(a, uint32(aE)))
	S = aE
	aF = dp
	goto G
H:
	dr = m.G5
	if S != dr {
		goto c
	}
	goto e
au:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto J
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bj, dv)
	a = m.M
	if dw != 0 {
		goto aA
	}
	n = 116
	goto a
J:
	bk = Fn8913(m, aG)
	a = m.M
	if bk != 0 {
		y = bk
		goto F
	}
	n = 116
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	dA = m.Env.PyObject_GetAttr(m, y, bl)
	a = m.M
	o = dA
	goto aw
ax:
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
	bq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[135])))
	aH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139])))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aH, dC)
	a = m.M
	if U == 0 {
		goto aB
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		f = U
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br + 1
	f = U
L:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G25
	if aI != dG {
		goto aC
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu <= 1073741823 {
		goto aD
	}
	b = f
o:
	bx = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[135])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[140])))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aK, dU)
	a = m.M
	if V == 0 {
		goto aE
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		g = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = by + 1
	g = V
M:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G25
	if aL != dY {
		goto aF
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB <= 1073741823 {
		goto aG
	}
	c = g
p:
	bE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[141])))
	ec = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aN, ec)
	a = m.M
	if W == 0 {
		goto aH
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		h = W
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	h = W
N:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G25
	if aO != eg {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if bI <= 1073741823 {
		goto aJ
	}
	d = h
q:
	bL = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[135])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[142])))
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, et, aQ, eu)
	a = m.M
	if X == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		i = X
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	i = X
O:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G25
	if aR != ey {
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP <= 1073741823 {
		goto aM
	}
	j = i
r:
	bS = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[135])))
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[143])))
	eM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aT, eM)
	a = m.M
	if Y == 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		k = Y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
	k = Y
P:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eQ = m.G25
	if aU != eQ {
		goto aO
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if bW <= 1073741823 {
		goto aP
	}
	p = k
s:
	bZ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[135])))
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[144])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aW, e4)
	a = m.M
	if Z == 0 {
		goto aQ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		l = Z
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	l = Z
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e8 = m.G25
	if aX != e8 {
		goto aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b3 <= 1073741823 {
		goto aS
	}
	q = l
t:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	J = 25
	K = 31
	L = 2
	N = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	A = Fn9032(m, e+16, 6, fl+fm+fn+fo+fp+fq, b7<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b7)>>(uint(L)%32))&N|(b6<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b6)>>(uint(L)%32))&N)|(b8<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b8)>>(uint(L)%32))&N)|(b9<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b9)>>(uint(L)%32))&N)|(ca<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ca)>>(uint(L)%32))&N)|(cb<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(cb)>>(uint(L)%32))&N))
	a = m.M
	if A != 0 {
		goto aT
	}
	r = 117
	s = q
	t = b
	u = c
	v = d
	w = j
	x = p
	goto b
aB:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aU
	}
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bs, dE)
	a = m.M
	if dF == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bt = Fn8913(m, aH)
	a = m.M
	if bt == 0 {
		goto y
	}
	f = bt
	goto L
R:
	if 1073741823 < aJ {
		b = ah
		goto o
	}
	bw = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ah
	goto o
aC:
	dH = m.G24
	if aI != dH {
		goto aV
	}
	dI = m.G24
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ag = dK
S:
	if ag != 0 {
		goto aW
	}
	a4 = f
	a5 = 117
	goto n
aD:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	aJ = bv
	ah = f
	goto R
aV:
	dL = m.G23
	if aI == dL {
		dM = m.G23
		dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
		dO = m.T0[dN].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ag = dO
		goto S
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[145])))
	dR = m.Env.PyObject_Format(m, f, dQ)
	a = m.M
	ag = dR
	goto S
aW:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = dS
	ah = ag
	goto R
aE:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aX
	}
	dV = m.G17
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bz, dW)
	a = m.M
	if dX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bA = Fn8913(m, aK)
	a = m.M
	if bA == 0 {
		goto z
	}
	g = bA
	goto M
T:
	if 1073741823 < aM {
		c = aj
		goto p
	}
	bD = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		c = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aj
	goto p
aF:
	dZ = m.G24
	if aL != dZ {
		goto aY
	}
	d0 = m.G24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ai = d2
U:
	if ai != 0 {
		goto aZ
	}
	cT = g
	cU = 117
	cV = b
	goto x
aG:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	aM = bC
	aj = g
	goto T
aY:
	d3 = m.G23
	if aL == d3 {
		d4 = m.G23
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ai = d6
		goto U
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[145])))
	d9 = m.Env.PyObject_Format(m, g, d8)
	a = m.M
	ai = d9
	goto U
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = ea
	aj = ai
	goto T
aH:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto a0
	}
	ed = m.G17
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bG, ee)
	a = m.M
	if ef == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bH = Fn8913(m, aN)
	a = m.M
	if bH == 0 {
		goto A
	}
	h = bH
	goto N
V:
	if 1073741823 < aP {
		d = al
		goto q
	}
	bK = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		d = al
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = al
	goto q
aI:
	eh = m.G24
	if aO != eh {
		goto a1
	}
	ei = m.G24
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ak = ek
W:
	if ak != 0 {
		goto a2
	}
	cW = h
	cX = 117
	cY = b
	cZ = c
	goto w
aJ:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	aP = bJ
	al = h
	goto V
a1:
	el = m.G23
	if aO == el {
		em = m.G23
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ak = eo
		goto W
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[145])))
	er = m.Env.PyObject_Format(m, h, eq)
	a = m.M
	ak = er
	goto W
a2:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = es
	al = ak
	goto V
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a3
	}
	ev = m.G17
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bN, ew)
	a = m.M
	if ex == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bO = Fn8913(m, aQ)
	a = m.M
	if bO == 0 {
		goto B
	}
	i = bO
	goto O
X:
	if 1073741823 < aS {
		j = an
		goto r
	}
	bR = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		j = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = an
	goto r
aL:
	ez = m.G24
	if aR != ez {
		goto a4
	}
	eA = m.G24
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	am = eC
Y:
	if am != 0 {
		goto a5
	}
	a6 = i
	a7 = 117
	a8 = b
	a9 = c
	ba = d
	bb = 0
	goto m
aM:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	aS = bQ
	an = i
	goto X
a4:
	eD = m.G23
	if aR == eD {
		eE = m.G23
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		am = eG
		goto Y
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[145])))
	eJ = m.Env.PyObject_Format(m, i, eI)
	a = m.M
	am = eJ
	goto Y
a5:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = eK
	an = am
	goto X
aN:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto a6
	}
	eN = m.G17
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, bU, eO)
	a = m.M
	if eP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bV = Fn8913(m, aT)
	a = m.M
	if bV == 0 {
		goto C
	}
	k = bV
	goto P
Z:
	if 1073741823 < aV {
		p = ap
		goto s
	}
	bY = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		p = ap
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ap
	goto s
aO:
	eR = m.G24
	if aU != eR {
		goto a7
	}
	eS = m.G24
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = eU
aa:
	if ao != 0 {
		goto a8
	}
	a6 = k
	a7 = 117
	a8 = b
	a9 = c
	ba = d
	bb = j
	goto m
aP:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	aV = bX
	ap = k
	goto Z
a7:
	eV = m.G23
	if aU == eV {
		eW = m.G23
		eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
		eY = m.T0[eX].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ao = eY
		goto aa
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[145])))
	e1 = m.Env.PyObject_Format(m, k, e0)
	a = m.M
	ao = e1
	goto aa
a8:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = e2
	ap = ao
	goto Z
aQ:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto a9
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b1, e6)
	a = m.M
	if e7 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b2 = Fn8913(m, aW)
	a = m.M
	if b2 == 0 {
		goto D
	}
	l = b2
	goto Q
ab:
	if 1073741823 < aY {
		q = ar
		goto t
	}
	b5 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		q = ar
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = ar
	goto t
aR:
	e9 = m.G24
	if aX != e9 {
		goto ba
	}
	fa = m.G24
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
	fc = m.T0[fb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aq = fc
ac:
	if aq != 0 {
		goto bb
	}
	af = l
	av = 117
	aw = bn
	ax = b
	ay = c
	az = d
	aA = j
	aB = p
	goto l
aS:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	ar = l
	aY = b4
	goto ab
ba:
	fd = m.G23
	if aX == fd {
		fe = m.G23
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aq = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[145])))
	fj = m.Env.PyObject_Format(m, l, fi)
	a = m.M
	aq = fj
	goto ac
bb:
	fk = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = aq
	aY = fk
	goto ab
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto ad
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto ae
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto af
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto ah
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ai
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	co = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[135])))
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[137])))
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fr, aZ, fs)
	a = m.M
	if aa == 0 {
		goto bc
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		z = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp + 1
	z = aa
aj:
	fw = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[146])))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if ct == 0 {
		goto bd
	}
	fy = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, z, cs)
	a = m.M
	O = fy
be:
	if O != 0 {
		goto bf
	}
	ab = 0
	af = A
	av = 118
	aw = z
	ax = ab
	ay = ab
	az = ab
	aA = ab
	aB = ab
	goto l
bc:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bg
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cq, fu)
	a = m.M
	if fv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cr = Fn8913(m, aZ)
	a = m.M
	if cr == 0 {
		goto E
	}
	z = cr
	goto aj
bd:
	fz = m.Env.PyObject_GetAttr(m, z, cs)
	a = m.M
	O = fz
	goto be
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cu {
		goto ak
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cv
	if cv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = m.G22
	if fA == fB {
		goto bh
	}
	P = 0
	ac = o
	cA = e + 8
	cB = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	cC = 0
	B = Fn8906(m, ac, cA, cB, cC)
	a = m.M
	if P == cC {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto an
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	as = 116
	if B == 0 {
		n = as
		goto a
	}
	cL = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[135])))
	fD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
	fE = m.Env.PyDict_SetItem(m, fC, fD, B)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if fE < 0 {
		goto at
	}
	if 1073741823 < at {
		goto c
	}
	cM = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
bh:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cw + 1
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cx + 1
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto ao
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	P = a1
	ac = a0
	cA = e + 4
	cB = 3
	goto bi
as:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto ap
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cP, fI)
	a = m.M
	if fJ != 0 {
		goto bl
	}
	n = 120
	goto a
ap:
	cQ = Fn8913(m, a2)
	a = m.M
	if cQ != 0 {
		aC = cQ
		goto f
	}
	n = 120
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, do, b, dp, as, at, aS, dq, dr, E, aj, ds, dt, du, ak, aT int32
	var F, d, aU, al, dv, dw, dx, aV, aW, aX, x, aY, dy, dz, aZ, a0 int32
	var am, dA, a1, T, h, au, an, av, i, e, f, dB, dC, a2, J, dD int32
	var aw, a3, ax, a4, a5, ay, dE, az, aA, a6, a7, dF, dG, dH, a8, a9 int32
	var ba, G, bb, dI, bc, r, s, dJ, dK, aB, bd, dL, ao, aC, be, dM int32
	var ap, bf, bg, bh, bi, dN, bj, bk, bl, bm, bn, bo, dO, dP, dQ, U int32
	var V, bp, bq, br, bs, bt, c, bu, bv, bw, dR, aD, dS, W, bx, by int32
	var dT, dU, dV, bz, t, dW, bA, dX, bB, dY, dZ, K, bC, d0, d1, aE int32
	var aF, bD, bE, bF, bG, bH, X, L, bI, g, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, d2, aG, d3, Y, bX, bY, d4, d5 int32
	var d6, bZ, u, d7, d8, aH, aI, b0, b1, b2, b3, Z, N, b4, b5, aq int32
	var b6, b7, b8, b9, ca, cb, cc, d9, O, cd, ea, eb, ec, ed, y, ce int32
	var cf, cg, ee, aJ, ef, aa, ch, ci, eg, eh, ei, cj, v, ej, ek, aK int32
	var aL, ck, cl, cm, cn, P, ab, co, cp, Q, cq, cr, cs, ct, cu, cv int32
	var el, cw, cx, cy, em, aM, en, ac, cz, cA, eo, ep, eq, cB, w, er int32
	var es, aN, aO, cC, cD, cE, cF, ad, R, cG, cH, S, cI, cJ, cK, cL int32
	var cM, cN, et, cO, cP, cQ, eu, cR, cS, cT, cU, aP, aQ, H, I, cV int32
	var cW, cX, j, k, q, l, n, o, p, cY, cZ, c0, c1, c2, c3, ae int32
	var af, ag, ah, c4, c5, c6, c7, c8, c9, da, z, A, B, C, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, D, ar, dl, dm, dn, ai int32
	var ev int64
	_, _ = du, dx
	aR = 0
	do = m.G0
	b = do - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	dp = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == aR {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto c
	}
	if as == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 35473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 104795
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, al+104387, b)
	a = m.M
c:
	dn = m.G1
	Fn9234(m, dn+35454, 322, dn+2736)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		ai = D
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		ai = D
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		ai = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ai = D
	goto f
ai:
	aX = 0
	x = m.Env.PySet_New(m, aX)
	a = m.M
	if x != 0 {
		goto aj
	}
	c5 = 333
ak:
	c6 = m.G1
	Fn9234(m, c6+35454, c5, c6+2736)
	a = m.M
	c7 = 0
	c8 = aX
	c9 = c7
	da = c7
al:
	z = 0
	A = c8
	B = c9
	C = da
g:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if x == 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if C == 0 {
		D = z
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		D = z
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		D = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = z
	goto d
am:
	if E == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
m:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ai
	}
	aU = m.G1
	Fn9234(m, aU+35454, 332, aU+2736)
	a = m.M
	D = 0
	goto d
B:
	if l2 != 1 {
		goto ah
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	F = ak
	goto m
C:
	dq = m.G1
	dr = Fn9374(m, l3, l1+l2<<2, b+64, b+60, l2, as, dq+35473)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr < 0 {
		goto am
	}
	if l2 != 0 {
		F = E
		goto m
	}
	if E != 0 {
		F = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 35473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104795
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, aj+104387, b+32)
	a = m.M
	goto c
ag:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto C
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dy = m.G37
	if aY == dy {
		goto ap
	}
	dz = m.G32
	if aY != dz {
		goto aq
	}
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
ar:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = F
	au = a0
as:
	an = b + 68
	av = 0
	i = av
	e = av
	f = av
e:
	if au != 0 {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G37
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dB != dC {
		goto au
	}
	if a2 <= J {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(dD+J<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a3 < 1073741824 {
		a5 = a3
		ay = aw
		goto E
	}
	az = J
	aA = aw
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az + 1
	c = aA
av:
	if i == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	bw = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[148])))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[149])))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aD, dS)
	a = m.M
	if W == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		t = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bx + 1
	t = W
G:
	dW = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[150])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bB == 0 {
		goto ax
	}
	dY = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	K = dY
ay:
	bC = 335
	if K != 0 {
		goto az
	}
	j = t
	k = 0
	q = h
	l = c
	n = bC
	o = e
	p = f
a:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto H
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if k == 0 {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	if c3 != 0 {
		ae = l
		af = n
		ag = o
		ah = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ae = l
	af = n
	ag = o
	ah = p
i:
	c4 = m.G1
	Fn9234(m, c4+35454, af, c4+2736)
	a = m.M
	c8 = ae
	c9 = ag
	da = ah
	goto al
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	am = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if am == 0 {
		c5 = 334
		goto ak
	}
	dA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if a1 != 0 {
		h = am
		au = a1
		goto as
	}
	T = 0
	j = T
	k = T
	q = am
	l = T
	n = 334
	o = T
	p = T
	goto a
I:
	j = cV
	k = 0
	q = h
	l = c
	n = cW
	o = cX
	p = f
	goto a
J:
	cV = 0
	cW = 335
	cX = e
	goto I
b:
	j = H
	k = 0
	q = h
	l = c
	n = I
	o = g
	p = f
	goto a
K:
	j = 0
	k = bP
	q = h
	l = c
	n = 337
	o = g
	p = f
	goto a
p:
	j = aP
	k = 0
	q = h
	l = c
	n = aQ
	o = g
	p = y
	goto a
L:
	aP = O
	aQ = 342
	goto p
M:
	aP = 0
	aQ = cU
	goto p
N:
	j = cR
	k = cS
	q = h
	l = c
	n = cT
	o = g
	p = y
	goto a
O:
	aP = 0
	aQ = 343
	goto p
aA:
	H = cQ
	I = 345
	goto b
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto P
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto aB
	}
	ae = i
	af = 346
	ag = e
	ah = f
	goto i
at:
	a6 = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a6 != 0 {
		c = a6
		goto av
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto h
	}
	dF = m.G27
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = Fn9259(m, a7, dG)
	a = m.M
	if dH != 0 {
		goto aC
	}
	a8 = 0
	j = a8
	k = a8
	q = h
	l = i
	n = 334
	o = e
	p = f
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = dE
	aA = ay
	goto F
au:
	if a2 <= J {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+16+J<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		az = J
		aA = ax
		goto F
	}
	a5 = a4
	ay = ax
	goto E
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aB:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	dI = m.Env.PyDict_Size(m, d)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aD:
	r = 0
	s = bb
aE:
	dJ = m.Env.PyDict_Size(m, d)
	a = m.M
	if dI != dJ {
		goto aF
	}
	dK = m.Env.PyDict_Next(m, d, b+72, b+64, b+76)
	a = m.M
	if dK == 0 {
		goto aG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		ao = aB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = dL
aH:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		ap = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
	dM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = dM
aI:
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
	dN = m.Env.PyDict_SetItem(m, G, ap, ao)
	a = m.M
	if dN == 0 {
		r = ao
		s = ap
		goto aE
	}
	U = ao
	V = ap
aJ:
	if U == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	br = 0
	if V == br {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	j = br
	k = d
	q = G
	l = i
	n = 346
	o = e
	p = f
	goto a
aF:
	dO = m.G1
	dP = m.G6
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.Env.PyErr_SetString(m, dQ, dO+38454)
	a = m.M
	U = r
	V = s
	goto aJ
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if r == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		z = G
		A = i
		B = e
		C = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = G
	A = i
	B = e
	C = f
	goto g
aw:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aK
	}
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, by, dU)
	a = m.M
	if dV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bz = Fn9237(m, aD)
	a = m.M
	if bz == 0 {
		goto J
	}
	t = bz
	goto G
ax:
	dZ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	K = dZ
	goto ay
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d1 = m.G22
	if d0 == d1 {
		goto aL
	}
	bH = -2147483647
	X = t
	L = 0
	bI = an
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	g = Fn9244(m, X, bI, bH)
	a = m.M
	if L == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	bP = 0
	if g != 0 {
		goto aN
	}
	j = 0
	k = bP
	q = h
	l = c
	n = bC
	o = e
	p = f
	goto a
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bD + 1
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto T
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	bH = 2
	X = aE
	L = aF
	bI = b + 64
	goto aM
aN:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bS = m.Env.PySet_Contains(m, x, g)
	a = m.M
	if -1 < bS {
		bV = bS
		goto U
	}
	bT = 0
	bU = Fn9375(m, x, g)
	a = m.M
	if bT <= bU {
		bV = bU
		goto U
	}
	H = bT
	I = 336
	goto b
U:
	if bV != 1 {
		goto aQ
	}
	bW = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[148])))
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[151])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aG, d3)
	a = m.M
	if Y == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		u = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 1
	u = Y
V:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d8 = m.G22
	if d7 == d8 {
		goto aS
	}
	Z = u
	N = 0
	b4 = -2147483647
	b5 = an
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	aq = Fn9244(m, Z, b5, b4)
	a = m.M
	if N == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if aq != 0 {
		goto aU
	}
	H = 0
	I = 337
	goto b
aQ:
	O = 0
	cd = m.Env.PyDict_Contains(m, d, g)
	a = m.M
	if O <= cd {
		goto aV
	}
	H = O
	I = 339
	goto b
aR:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto aW
	}
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bY, d5)
	a = m.M
	if d6 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bZ = Fn9237(m, aG)
	a = m.M
	if bZ == 0 {
		goto K
	}
	u = bZ
	goto V
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto X
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	Z = aH
	N = aI
	b4 = 2
	b5 = b + 64
	goto aT
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cc = 0
	d9 = m.Env.PyDict_SetItem(m, d, aq, c)
	a = m.M
	if cc <= d9 {
		i = c
		e = aq
		goto e
	}
	cV = cc
	cW = 338
	cX = aq
	goto I
aV:
	if cd != 1 {
		goto aZ
	}
	ea = m.Env.PySet_Add(m, x, g)
	a = m.M
	if ea != -1 {
		goto a0
	}
	H = O
	I = 340
	goto b
aZ:
	cQ = 0
	eu = m.Env.PyDict_SetItem(m, d, g, c)
	a = m.M
	if cQ <= eu {
		i = c
		e = g
		goto e
	}
	goto aA
a0:
	eb = m.Env.PyDict_Pop(m, d, g, b+64)
	a = m.M
	if eb == 0 {
		ec = m.G51
		ed = *(*int32)(unsafe.Add(a, uint32(ec)))
		m.Env.PyErr_SetObject(m, ed, g)
		a = m.M
		H = O
		I = 341
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		H = O
		I = 341
		goto b
	}
	if f == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cg = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[148])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[151])))
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aJ, ef)
	a = m.M
	if aa == 0 {
		goto a1
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		v = aa
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch + 1
	v = aa
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ek = m.G22
	if ej == ek {
		goto a2
	}
	P = 0
	ab = v
	co = -2147483647
	cp = an
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = Fn9244(m, ab, cp, co)
	a = m.M
	if P == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	cu = 342
	if Q == 0 {
		cU = cu
		goto M
	}
	cv = 0
	el = m.Env.PyDict_SetItem(m, d, Q, y)
	a = m.M
	if el < cv {
		cR = cv
		cS = Q
		cT = cu
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	cy = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[148])))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[151])))
	en = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, em, aM, en)
	a = m.M
	if ac == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		w = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz + 1
	w = ac
ac:
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	es = m.G22
	if er == es {
		goto a5
	}
	ad = w
	R = 0
	cG = -2147483647
	cH = an
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = Fn9244(m, ad, cH, cG)
	a = m.M
	if R == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	cM = 343
	if S == 0 {
		cU = cM
		goto M
	}
	cN = 0
	et = m.Env.PyDict_SetItem(m, d, S, c)
	a = m.M
	if et < cN {
		cR = cN
		cS = S
		cT = cM
		goto N
	}
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		i = c
		e = g
		f = y
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cP
	if cP != 0 {
		i = c
		e = g
		f = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = c
	e = g
	f = y
	goto e
a1:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a7
	}
	eg = m.G17
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, ci, eh)
	a = m.M
	if ei == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cj = Fn9237(m, aJ)
	a = m.M
	if cj == 0 {
		goto L
	}
	v = cj
	goto Z
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ck + 1
a8:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cl + 1
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	P = aL
	ab = aK
	co = 2
	cp = b + 64
	goto a3
a4:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ba
	}
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, cA, ep)
	a = m.M
	if eq == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cB = Fn9237(m, aM)
	a = m.M
	if cB == 0 {
		goto O
	}
	w = cB
	goto ac
a5:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cC + 1
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cD {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD + 1
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	ad = aN
	R = aO
	cG = 2
	cH = b + 64
	goto a6
}
