//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p79"
	"unsafe"
)

func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dg, b, dh, ax, ay, aX, az, di, dj, w, aj, dk, dl, dm, ak int32
	var aY, I, aA, aZ, al, a0, dn, a1, a2, R, do, am, dp, dq, dr, a3 int32
	var a4, ds, a5, a6, a7, a8, a9, ba, bb, d, bc, dt, x, du, dv, bd int32
	var aB, aC, c, be, bf, dw, aD, dx, S, bg, bh, dy, dz, dA, bi, aE int32
	var y, dB, bj, dC, bk, dD, dE, n, o, bl, bm, dF, dG, an, aF, bn int32
	var bo, bp, bq, T, J, br, bs, bt, p, bu, bv, bw, bx, t, dH, by int32
	var bz, z, dI, bA, bB, bC, f, dJ, bD, bE, A, bF, bG, bH, ao, dK int32
	var bI, B, dL, ap, aG, bJ, bK, bL, bM, K, U, bN, bO, aH, g, bP int32
	var bQ, bR, bS, bT, bU, bV, aq, dM, aI, C, dN, bW, aJ, bX, aK, bY int32
	var dO, D, E, F, e, bZ, aL, aM, aN, V, q, b0, b1, b2, b3, dP int32
	var dQ, dR, dS, b4, b5, b6, b7, b8, b9, ca, dT, cb, dU, cc, dV, dW int32
	var aO, cd, ce, dX, aP, dY, dZ, cf, d0, d1, d2, d3, L, cg, ch, ci int32
	var cj, d4, d5, ck, cl, aQ, d6, d7, d8, d9, W, aR, cm, cn, ea, co int32
	var eb, ec, ed, ee, ef, cp, eg, cq, eh, X, cr, ei, ej, ek, cs, ar int32
	var ct, el, cu, cv, G, em, en, cw, cx, cy, cz, cA, eo, ep, eq, cB int32
	var as, cC, er, cD, cE, H, es, et, cF, cG, cH, cI, eu, ev, r, s int32
	var u, cJ, cK, ew, Y, ex, ey, ez, eA, eB, cL, cM, cN, Z, aS, cO int32
	var cP, cQ, v, cR, cS, eC, aa, eD, eE, eF, eG, eH, cT, cU, cV, ab int32
	var aT, cW, cX, cY, h, i, j, k, l, at, cZ, c0, ac, ad, ae, af int32
	var ag, au, c1, c2, av, c3, c4, c5, N, O, ah, P, Q, c6, c7, c8 int32
	var c9, da, db, dc, dd, aw, de, df, ai int32
	var eI, aU, aV int64
	_, _, _, _, _, _, _ = dm, do, dr, ek, em, eq, es
	aW = 0
	dg = m.G0
	b = dg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	dh = m.G1
	eI = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eI
	if l3 == aW {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 32439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 104795
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, am+104387, b+32)
	a = m.M
c:
	bb = m.G1
	Fn225(m, bb+32426, 1028, bb+2828)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
h:
	if N == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if Q == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		ai = O
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		ai = O
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = O
	goto e
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	c5 = m.G1
	Fn225(m, c5+32426, af, c5+2828)
	a = m.M
	N = ac
	O = 0
	ah = ad
	P = ae
	Q = ag
	goto h
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = h
	ad = i
	ae = j
	af = k
	ag = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		x = I
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = dt
ab:
	du = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = m.G25
	if du != dv {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		c = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	c = x
D:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	bf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	aD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aD, dx)
	a = m.M
	if S == be {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bg + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	y = S
af:
	dB = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[3])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bk == 0 {
		goto ag
	}
	dD = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	n = dD
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	o = 1035
	if n != 0 {
		goto ai
	}
	r = 0
	s = o
b:
	h = c
	i = d
	j = r
	k = s
	l = 0
	goto a
E:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+152))
	a5 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if a5 != 0 {
		d = a5
		goto C
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		a9 = a6
		goto aj
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	a9 = a8
aj:
	ba = 0
	h = ba
	i = a9
	j = 0
	k = 1028
	l = ba
	goto a
ak:
	if w == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[5])))
	if a0 < 1 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dn != 12 {
		goto E
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5]))) = a2
	R = *(*int32)(unsafe.Add(a, uint32(a1+783188+a2<<2)+3680))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	do = m.Env.PyObject_Init(m, R, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, R)
	a = m.M
	d = R
	goto C
z:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	I = ak
	goto n
A:
	az = 0
	di = m.G1
	dj = Fn351(m, l3, l1+l2<<2, b+88, az, b+84, l2, ax, di+32439, az)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dj < az {
		goto ak
	}
	if l2 != 0 {
		I = w
		goto n
	}
	if w != 0 {
		I = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 32439
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 104795
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, aj+104387, b+64)
	a = m.M
	goto c
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto A
ac:
	aB = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB != 0 {
		c = aB
		goto D
	}
	aC = 0
	ac = aC
	ad = d
	ae = aC
	af = 1034
	ag = aC
	goto d
o:
	aT = 1038
	cW = m.G1
	Fn225(m, cW+27050, aT, cW+2828)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
ao:
	eC = m.G2
	aa = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	cT = Fn363(m, eD, eC+22, eE, v, eF, eG, eH)
	a = m.M
	if cT == 0 {
		ab = v
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cT
	ah = d
	P = e
	Q = g
	goto h
p:
	aS = 1040
	cO = m.G1
	Fn225(m, cO+27050, aS, cO+2828)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
aq:
	ew = m.G2
	Y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	cL = Fn363(m, ex, ew+21, ey, u, ez, eA, eB)
	a = m.M
	if cL == 0 {
		Z = u
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cL
	ah = d
	P = e
	Q = g
	goto h
ad:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto L
	}
	dy = m.G17
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bh, dz)
	a = m.M
	if dA != 0 {
		goto ar
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	r = bi
	s = 1035
	goto b
L:
	aE = Fn244(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE != 0 {
		y = aE
		goto af
	}
	r = 0
	s = 1035
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ag:
	dE = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	n = dE
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = m.G22
	if dF == dG {
		goto as
	}
	T = n
	J = 0
	br = b + 92
	bs = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bt = 0
	p = Fn236(m, T, br, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if J == bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if p == t {
		r = t
		s = o
		goto b
	}
	dH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[12])))
	z = m.Env.X_PyType_Lookup(m, by, bz)
	a = m.M
	if z == 0 {
		goto au
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dI)+136))
	if bA != 0 {
		goto av
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		f = z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
	f = z
O:
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[13])))
	A = m.Env.X_PyType_Lookup(m, bD, bE)
	a = m.M
	if A == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+136))
	if bG != 0 {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bI = bF
	B = A
az:
	dL = m.G22
	if bI == dL {
		goto aA
	}
	K = 0
	U = B
	bN = b + 92
	bO = -2147483648
aB:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	g = Fn236(m, U, bN, bO, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if K == aH {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	if g == bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aI = dM
aC:
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	if C == 0 {
		goto aD
	}
	dN = m.G5
	if C != dN {
		goto aE
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bW != 0 {
		aI = bW
		goto aC
	}
	aJ = 0
	D = aJ
	E = aJ
	F = aJ
aF:
	e = m.Env.PySequence_List(m, g)
	a = m.M
	if e != 0 {
		goto aG
	}
	bZ = m.G1
	Fn225(m, bZ+32426, 1036, bZ+2828)
	a = m.M
	Fn226(m, aq, b+104, b+108, b+100)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	V = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if V == 0 {
		goto t
	}
	q = Fn274(m, f, V, 0)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if q == 0 {
		goto t
	}
	dP = m.G12
	if q == dP {
		goto T
	}
	dQ = m.G11
	if q == dQ {
		goto T
	}
	dR = m.G5
	if q != dR {
		goto aH
	}
T:
	dS = m.G12
	aO = base.B2i32(q == dS)
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	if aO < 0 {
		goto t
	}
	if aO != 0 {
		goto aJ
	}
	dX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn264(m, dX, aL, aM, aN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
t:
	Fn227(m, aq, E, D, F)
	a = m.M
	h = c
	i = d
	j = 0
	k = o
	l = g
	goto a
as:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	T = an
	J = aF
	br = b + 88
	bs = 2
	goto at
au:
	eu = m.G4
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.Env.PyErr_SetObject(m, ev, bz)
	a = m.M
	r = t
	s = o
	goto b
av:
	bC = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, z, p, by)
	a = m.M
	if bC == 0 {
		r = t
		s = o
		goto b
	}
	f = bC
	goto O
f:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	if c == d7 {
		goto aM
	}
	d8 = m.G5
	if c == d8 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d9 != 1 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = W & 32
	cm = int32(uint32(W)>>2) & 7
	if cm == 1 {
		goto aN
	}
	if cm != 2 {
		goto aO
	}
	if aR == 0 {
		goto aP
	}
	if W&64 != 0 {
		goto aQ
	}
	cn = 28
aR:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+cn))))
	X = ea
g:
	if X != 46 {
		goto u
	}
aM:
	if e != 0 {
		goto aS
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 19466
	ei = m.G35
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cr+5851, b)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1038
	l = g
	goto a
aJ:
	Fn206(m, aL)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn206(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	Fn206(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn227(m, aq, E, D, F)
	a = m.M
	goto f
s:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		r = t
		s = o
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		r = t
		s = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = t
	s = o
	goto b
aw:
	d4 = m.G4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetObject(m, d5, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto s
ax:
	ao = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, A, p, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if ao == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bI = dK
	B = ao
	goto az
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	K = aG
	U = ap
	bN = b + 88
	bO = 1
	goto aB
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
aV:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY + 1
aW:
	dO = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = aK
	F = dO
	goto aF
v:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if L == 0 {
		h = c
		i = d
		j = e
		k = o
		l = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
aX:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+8445)
	a = m.M
	if dZ != 0 {
		goto Y
	}
	cf = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cf != 0 {
		L = cf
		goto v
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto Y
	}
	d1 = m.G1
	d2 = m.G18
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+40250)
	a = m.M
Y:
	L = 0
	goto v
aH:
	dW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aO = dW
	goto aI
aG:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if E == b4 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	dT = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[15])))
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	if cc != 0 {
		goto aX
	}
	dV = m.Env.PyObject_Call(m, f, cb, int32(0))
	a = m.M
	L = dV
	goto v
u:
	if e != 0 {
		goto aY
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 19466
	eo = m.G35
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cA+5851, b+16)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1040
	l = g
	goto a
aO:
	if aR == 0 {
		goto aZ
	}
	if W&64 != 0 {
		goto a0
	}
	cp = 28
a1:
	cq = c + cp
a2:
	eh = *(*int32)(unsafe.Add(a, uint32(cq)))
	X = eh
	goto g
aP:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	X = ef
	goto g
aN:
	if aR == 0 {
		goto a3
	}
	if W&64 != 0 {
		goto a4
	}
	co = 28
a5:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c+co))))
	X = eb
	goto g
aQ:
	cn = 20
	goto aR
a3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	X = ed
	goto g
a4:
	co = 20
	goto a5
aZ:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = eg
	goto a2
a0:
	cp = 20
	goto a1
aS:
	cs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[16])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[17])))
	if ct < 1 {
		goto a6
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if el == 28 {
		cu = m.G1
		cv = ct + -1
		*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[17]))) = cv
		G = *(*int32)(unsafe.Add(a, uint32(cu+783188+cv<<2)+3716))
		*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
		aU = 0
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = aU
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = aU
		*(*int64)(unsafe.Add(a, uint32(G))) = aU
		em = m.Env.PyObject_Init(m, G, ar)
		a = m.M
		m.Env.PyObject_GC_Track(m, G)
		a = m.M
		v = G
		goto G
	}
a6:
	en = *(*int32)(unsafe.Add(a, uint32(ar)+152))
	cw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, ar, 0)
	a = m.M
	if cw != 0 {
		v = cw
		goto G
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		ab = cx
		goto o
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	ab = cz
	goto o
aY:
	cB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[19])))
	if cC < 1 {
		goto a7
	}
	er = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if er == 28 {
		cD = m.G1
		cE = cC + -1
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19]))) = cE
		H = *(*int32)(unsafe.Add(a, uint32(cD+783188+cE<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
		aV = 0
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = aV
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = aV
		*(*int64)(unsafe.Add(a, uint32(H))) = aV
		es = m.Env.PyObject_Init(m, H, as)
		a = m.M
		m.Env.PyObject_GC_Track(m, H)
		a = m.M
		u = H
		goto J
	}
a7:
	et = *(*int32)(unsafe.Add(a, uint32(as)+152))
	cF = m.T0[et].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	if cF != 0 {
		u = cF
		goto J
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		Z = cG
		goto p
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	Z = cI
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
}
func Fn1227(m *base.Module, l0 int32) int32 {
	Fn1221(m, l0)
	return 0
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dB, b, a4, R, a5, as, a6, at, a7, au, a8, dC, dD, av, a9 int32
	var aw, ba, ax, bb, S, dE, dF, dG, dH, dI, bc, bd, ay, az, dJ, aA int32
	var aB, w, x, dK, dL, dM, dN, be, h, aC, aD, aE, dO, bf, j, dP int32
	var aF, u, dQ, bg, aG, bh, aH, bi, dR, T, f, g, bj, dS, aI, dT int32
	var G, bk, bl, dU, dV, dW, bm, k, dX, bn, dY, bo, dZ, d0, i, bp int32
	var bq, d1, br, d2, bs, d3, d4, l, d5, bt, d6, bu, d7, d8, v, bv int32
	var bw, d9, ea, U, aJ, bx, by, bz, bA, y, H, bB, bC, z, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, V, bL, bM, bN, bO, bP, bQ, W, bR, bS int32
	var X, Y, bT, bU, A, Z, bV, bW, aa, bX, bY, r, aK, bZ, B, b0 int32
	var C, b1, n, c, b2, eb, aL, ec, I, b3, b4, ed, ee, ef, b5, o int32
	var eg, b6, eh, b7, ei, ej, d, b8, b9, ek, el, em, en, ca, eo, cb int32
	var aM, cc, aN, aO, cd, ce, aP, cf, ep, J, cg, aQ, aR, ch, eq, ci int32
	var aS, D, er, es, et, ab, aT, cj, aU, ck, eu, cl, aV, cm, ev, cn int32
	var K, aW, ew, ac, co, cp, ex, ey, ad, cq, cr, cs, ct, cu, cv, E int32
	var ae, ez, aX, eA, L, cw, cx, eB, eC, eD, cy, p, eE, cz, eF, cA int32
	var eG, eH, q, cB, cC, cD, eI, eJ, aY, aZ, cE, cF, cG, cH, F, cI int32
	var N, cJ, af, cK, cL, cM, cN, cO, cP, cQ, a0, cR, cS, a1, cT, cU int32
	var a2, cV, cW, cX, ag, cY, cZ, c0, c1, c2, c3, c4, c5, s, t, O int32
	var c6, ah, c7, c8, c9, da, db, dc, ai, dd, de, df, dg, aj, dh, di int32
	var ak, dj, dk, dl, dm, dn, e, al, do, dp, am, dq, dr, an, ds, dt int32
	var P, ao, eK, eL, eM, ap, du, dv, aq, dw, dx, ar, dy, dz, dA, Q int32
	var eN, eO int64
	_, _, _ = dG, ey, eM
	a3 = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	eN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	if l3 == a3 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto N
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 38708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21106
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, S+104387, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dA = m.G1
	Fn2460(m, dA+38657, 801, dA+2690)
	a = m.M
	Q = 0
h:
	m.G0 = b + 112
	return Q
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto g
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 38708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	eK = m.G13
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ao+104387, b+32)
	a = m.M
	goto f
ar:
	P = x + 2
	goto b
as:
	P = x + 3
	goto b
at:
	P = l2 + az
	goto b
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	dO = m.G5
	if aD != dO {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
	e = h
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		Q = e
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		Q = e
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		Q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = e
	goto h
Q:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aB = l2
		goto av
	}
	ay = b + 64 + l2<<2
	az = 0
aw:
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dJ == 0 {
		goto at
	}
	aA = az + 1
	if bd^aA != 3 {
		ay = ay + 4
		az = aA
		goto aw
	}
	aB = l2 + aA
av:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 64 + aB<<2
	x = aB
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if dK == 0 {
		P = x
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dL != 0 {
		goto ay
	}
	P = x + 1
	goto b
ao:
	dH = m.G1
	dI = Fn2662(m, l3, a5, b+80, b+64, l2, R, dH+38708)
	a = m.M
	if dI < 0 {
		goto f
	}
	goto Q
N:
	if l2 != 3 {
		goto aq
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	dC = m.G1
	dD = Fn2662(m, l3, a5, b+80, b+64, l2, R, dC+38708)
	a = m.M
	if dD < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto Q
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto O
ap:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto P
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dM == 0 {
		goto ar
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dN == 0 {
		goto as
	}
	be = x + 4
	if be != 3 {
		w = w + 16
		x = be
		goto ax
	}
	goto i
au:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aF = dP
aF:
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	if u == 0 {
		goto aG
	}
	dQ = m.G5
	if u != dQ {
		goto aH
	}
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bg != 0 {
		aF = bg
		goto aF
	}
	aG = 0
	T = aG
	f = aG
	g = aG
aI:
	bj = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	aI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aI, dT)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		k = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	k = G
R:
	dX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[24])))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bo == 0 {
		goto aK
	}
	dZ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, k, bn)
	a = m.M
	i = dZ
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i != 0 {
		goto aM
	}
	X = k
	Y = 807
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		A = Y
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		A = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto aO
	}
	bZ = 0
	n = bZ
	c = bZ
r:
	b2 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[22])))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[23])))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aL, ec)
	a = m.M
	if I == 0 {
		goto aP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		o = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b3 + 1
	o = I
S:
	eg = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[25])))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b7 == 0 {
		goto aQ
	}
	ei = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, o, b6)
	a = m.M
	d = ei
aR:
	if d != 0 {
		goto aS
	}
	s = o
	t = 0
	O = 812
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = T
	if ah == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto x
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dn = m.G1
	Fn2460(m, dn+38657, O, dn+2690)
	a = m.M
	e = 0
	goto a
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aU:
	dR = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	f = aH
	g = dR
	goto aI
A:
	A = 807
	goto j
aJ:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aV
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bl, dV)
	a = m.M
	if dW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bm = Fn2463(m, aI)
	a = m.M
	if bm == 0 {
		goto A
	}
	k = bm
	goto R
aK:
	d0 = m.Env.PyObject_GetAttr(m, k, bn)
	a = m.M
	i = d0
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	d1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[26])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bs == 0 {
		goto aW
	}
	d3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aC, br)
	a = m.M
	l = d3
aX:
	if l != 0 {
		goto aY
	}
	A = 810
	goto j
aW:
	d4 = m.Env.PyObject_GetAttr(m, aC, br)
	a = m.M
	l = d4
	goto aX
aY:
	d5 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[27])))
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bu == 0 {
		goto aZ
	}
	d7 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	v = d7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	if v != 0 {
		goto a1
	}
	X = l
	Y = 810
	goto aN
aZ:
	d8 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	v = d8
	goto a0
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto U
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ea = m.G22
	if d9 == ea {
		goto a2
	}
	y = 0
	H = i
	bB = b + 80 | 4
	bC = -2147483645
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = Fn2447(m, H, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if y == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto V
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto W
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if z == bJ {
		goto a4
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	if V == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g != 0 {
		goto a5
	}
	e = z
	goto a
a2:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
a6:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = by + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	y = aJ
	H = U
	bB = b + 80
	bC = 4
	goto a3
a4:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto E
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto A
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bP <= 1073741823) {
		e = z
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = z
	goto a
aO:
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a8:
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	if C == 0 {
		n = 0
		c = B
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b1 {
		n = C
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b1 + 1
	n = C
	c = B
	goto r
Y:
	s = 0
	t = c4
	O = c5
	goto k
Z:
	c4 = 0
	c5 = 812
	goto Y
aP:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a9
	}
	ed = m.G17
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b4, ee)
	a = m.M
	if ef == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b5 = Fn2463(m, aL)
	a = m.M
	if b5 == 0 {
		goto Z
	}
	o = b5
	goto S
aQ:
	ej = m.Env.PyObject_GetAttr(m, o, b6)
	a = m.M
	d = ej
	goto aR
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if c == d {
		ac = 1
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto G
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if em&64 == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < ca {
		goto ab
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eo&64 == 0 {
		goto ab
	}
	cb = 1
	if c == d {
		J = cb
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aM == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if 1 <= cc {
		goto bb
	}
	cg = 0
bc:
	ac = cg
F:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ex == n {
		goto ad
	}
	ey = m.Env.PyException_SetTraceback(m, r, n)
	a = m.M
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = r
	if ad == 0 {
		goto H
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	if c == 0 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if ac != 0 {
		goto bd
	}
	s = E
	t = 0
	O = A
	goto k
G:
	ew = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = ew
	goto F
ab:
	if ca&67108864 == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aQ {
		goto be
	}
	aW = 0
ae:
	ac = aW
	goto F
c:
	cg = J
	goto bc
ba:
	aP = c
bf:
	if aP == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cf != d {
		aP = cf
		goto bf
	}
	J = cb
	goto c
bb:
	aN = aM + 16
	aO = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	ce = base.B2i32(cd == d)
	if cd == d {
		J = ce
		goto c
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto bh
	}
	J = ce
	goto c
bg:
	ep = m.G19
	J = base.B2i32(d == ep)
	goto c
be:
	aR = d + 16
	ch = aQ
bi:
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == eq {
		goto bj
	}
	ci = ch + -1
	if ci != 0 {
		aR = aR + 4
		ch = ci
		goto bi
	}
	aS = 0
bk:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aS<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if et&64 == 0 {
		goto d
	}
	ab = 1
	if c == D {
		K = ab
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aT == 0 {
		goto bl
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cj < 1 {
		goto d
	}
	aU = aT + 16
	ck = cj
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eu == D {
		K = ab
		goto e
	}
	cl = ck + -1
	if cl == 0 {
		goto d
	}
	aU = aU + 4
	ck = cl
	goto bm
bj:
	aW = 1
	goto ae
e:
	aW = K
	goto ae
bn:
	K = 0
	goto e
d:
	cn = aS + 1
	if cn != aQ {
		aS = cn
		goto bk
	}
	goto bn
bl:
	aV = c
bo:
	if aV == 0 {
		goto bp
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if cm != D {
		aV = cm
		goto bo
	}
	K = ab
	goto e
bp:
	ev = m.G19
	if D == ev {
		K = ab
		goto e
	}
	goto d
bd:
	ae = m.G1
	Fn2460(m, ae+38657, A, ae+2690)
	a = m.M
	Fn2770(m, j, b+100, b+104, b+108)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if L == 0 {
		goto bq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		p = L
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cw + 1
	p = L
af:
	eE = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[28])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cA == 0 {
		goto br
	}
	eG = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, p, cz)
	a = m.M
	q = eG
bs:
	cB = 814
	if q == 0 {
		s = E
		t = p
		O = cB
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eJ = m.G22
	if eI == eJ {
		goto bt
	}
	F = 0
	cI = -2147483646
	N = q
	cJ = b + 84
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	af = Fn2447(m, N, cJ, cI)
	a = m.M
	if F == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto K
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if af != 0 {
		goto bv
	}
	c4 = 0
	c5 = cB
	goto Y
ai:
	s = E
	t = 0
	O = 814
	goto k
bq:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bw
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cx, eC)
	a = m.M
	if eD == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cy = Fn2463(m, aX)
	a = m.M
	if cy == 0 {
		goto ai
	}
	p = cy
	goto af
br:
	eH = m.Env.PyObject_GetAttr(m, p, cz)
	a = m.M
	q = eH
	goto bs
bt:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cE + 1
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
by:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	F = aZ
	cI = 3
	N = aY
	cJ = b + 80
	goto bu
bv:
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ + 1
bz:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = T
	if ag == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if f == 0 {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	if g == 0 {
		e = h
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		e = h
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto a
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, b, aP, eg, ao, bx, aQ, by, aR, bz, aS, bA, aT, bB, eh, ei int32
	var aU, bC, aV, bD, aW, bE, aX, bF, ap, ej, ek, el, em, en, bG, bH int32
	var aY, bI, aZ, eo, bJ, bK, a0, D, E, ep, eq, er, es, bL, bM, et int32
	var d, eu, F, bN, ev, ew, c, bO, bP, bQ, bR, ex, ey, bS, bT, aq int32
	var bU, ez, bV, a1, bW, bX, J, eA, eB, eC, eD, bY, bZ, eE, eF, eG int32
	var ar, b0, a2, b1, b2, a3, b3, K, L, b4, b5, g, b6, b7, eH, a4 int32
	var q, N, b8, eI, eJ, O, b9, ca, cb, cc, cd, i, j, ce, eK, a5 int32
	var eL, P, cf, cg, eM, eN, eO, ch, k, eP, ci, eQ, cj, eR, eS, e int32
	var ck, cl, eT, cm, eU, cn, eV, eW, f, as, co, eX, a6, eY, Q, cp int32
	var cq, eZ, e0, e1, cr, h, e2, cs, e3, ct, e4, e5, G, cu, cv, e6 int32
	var e7, a7, a8, cw, cx, cy, cz, R, cA, H, cB, l, cC, cD, cE, cF int32
	var cG, cH, at, e8, cI, e9, cJ, fa, fb, n, fc, cK, fd, cL, fe, ff int32
	var p, fg, cM, fh, cN, fi, fj, r, fk, fl, a9, ba, cO, cP, cQ, cR int32
	var cS, I, cT, s, fm, t, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, u, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, fn, dz, dA, fo, fp int32
	var fq, v, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, S, T, U, V int32
	var W, X, Y, Z, aa, ab, dB, dC, ac, ad, ae, af, ag, ah, ai, w int32
	var aj, dD, dE, au, av, aw, ax, ay, az, aA, aB, dF, dG, x, y, z int32
	var ak, aC, A, al, dH, dI, dJ, dK, dL, dM, dN, dO, dP, bw, aD, aE int32
	var aF, dQ, dR, B, C, dS, dT, dU, dV, dW, o, aG, dX, dY, aH, dZ int32
	var d0, aI, d1, d2, aJ, d3, d4, am, aK, fr, fs, ft, aL, d5, d6, aM int32
	var d7, d8, aN, d9, ea, aO, eb, ec, ed, an int32
	var ee, fu, fv int64
	_, _, _, _, _ = el, eD, eG, fq, ft
	ef = m.G0
	b = ef - 160
	m.G0 = b
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	aP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	fu = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fv
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto y
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 69983
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 21106
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ap+104387, b+48)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	ed = m.G1
	Fn2460(m, ed+69932, 1301, ed+2690)
	a = m.M
	an = 0
e:
	m.G0 = b + 160
	return an
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aL == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 69983
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 21106
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aK+104387, b+80)
	a = m.M
	goto c
ak:
	am = E + 2
	goto a
al:
	am = E + 3
	goto a
f:
	et = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	c = m.Env.PyObject_VectorcallMethod(m, ew, b+128, int32(-2147483644), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if c != 0 {
		goto an
	}
	bQ = m.G1
	Fn2460(m, bQ+69932, 1308, bQ+2690)
	a = m.M
	o = 0
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		an = o
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d3 {
		an = o
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d4
	if d4 != 0 {
		an = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	an = o
	goto e
D:
	bG = 0
	bH = (bG - l2) & 3
	if bH == bG {
		a0 = l2
		goto ao
	}
	aY = b + 112 + l2<<2
	bI = bH
	aZ = l2
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eo == 0 {
		am = aZ
		goto a
	}
	bJ = aZ + 1
	bK = bI + -1
	if bK != 0 {
		aY = aY + 4
		bI = bK
		aZ = bJ
		goto ap
	}
	a0 = bJ
ao:
	if uint32(l2+-1) < 3 {
		goto f
	}
	D = b + 112 + a0<<2
	E = a0
aq:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if ep == 0 {
		am = E
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eq != 0 {
		goto ar
	}
	am = E + 1
	goto a
ah:
	em = m.G1
	en = Fn2662(m, l3, bx, b+128, b+112, l2, ao, em+69983)
	a = m.M
	if en < 0 {
		goto c
	}
	goto D
y:
	if l2 != 4 {
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	goto f
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	eh = m.G1
	ei = Fn2662(m, l3, bx, b+128, b+112, l2, ao, eh+69983)
	a = m.M
	if ei < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto D
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto z
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto A
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto B
ar:
	er = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if er == 0 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if es == 0 {
		goto al
	}
	bL = 4
	bM = E + bL
	if bM != bL {
		D = D + 16
		E = bM
		goto aq
	}
	goto f
an:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G32
	if bR == ex {
		goto aA
	}
	ey = m.G37
	if bR != ey {
		goto aB
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 2 {
		J = bS
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bU {
		bV = bT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = ez
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bW <= 1073741823 {
		b2 = bW
		a3 = a1
		b3 = aq
		goto F
	}
	K = a1
	L = aq
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		i = K
		j = L
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 == 0 {
		cb = c
		cc = K
		cd = L
		goto H
	}
	i = K
	j = L
g:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	eL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a5, eL)
	a = m.M
	if P == 0 {
		goto aD
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		k = P
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
	k = P
I:
	eP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[34])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cj == 0 {
		goto aE
	}
	eR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	e = eR
aF:
	if e != 0 {
		goto aG
	}
	dl = 0
	dm = k
	dn = 1309
aH:
	do = 0
	bb = dl
	bc = dm
	bd = do
	be = dn
	bf = do
J:
	bg = bb
	bh = 0
	bi = bc
	bj = bd
	bk = be
	bl = bf
K:
	dp = bg
	dq = bh
	dr = bi
	ds = bj
	dt = 0
	du = bk
	dv = bl
aI:
	S = dp
	T = dq
	U = dr
	V = ds
	W = dt
	X = i
	Y = du
	Z = dv
	aa = 0
	ab = j
L:
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ac = S
	ad = T
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
	w = aa
	aj = ab
o:
	if w == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if ac == 0 {
		x = ad
		y = ae
		z = af
		ak = ag
		aC = ah
		A = ai
		al = aj
		goto q
	}
	au = ac
	av = ad
	aw = ae
	ax = af
	ay = ag
	az = ah
	aA = ai
	aB = aj
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	x = av
	y = aw
	z = ax
	ak = ay
	aC = az
	A = aA
	al = aB
q:
	if y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto s
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto t
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto u
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	dP = m.G1
	Fn2460(m, dP+69932, aC, dP+2690)
	a = m.M
	bw = 0
	if al == bw {
		B = bw
		C = ak
		goto v
	}
	aD = bw
	aE = ak
	aF = al
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		B = aD
		C = aE
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		B = aD
		C = aE
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	B = aD
	C = aE
v:
	if C == 0 {
		o = B
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		o = B
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		o = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = B
	goto b
h:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto M
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	dW = m.G1
	Fn2460(m, dW+69932, 1308, dW+2690)
	a = m.M
	o = 0
	goto b
N:
	if bo == 0 {
		ac = bm
		ad = bn
		ae = bp
		af = bq
		ag = br
		ah = bs
		ai = bt
		w = bu
		aj = bv
		goto o
	}
	S = bm
	T = bn
	U = bo
	V = bp
	W = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	goto L
O:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	fn = Fn2678(m)
	a = m.M
	if fn != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	dz = m.G1
	if q != 0 {
		goto aM
	}
	dA = 21106
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz + dA
	fo = m.G26
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, dz+41674, b+32)
	a = m.M
aL:
	v = 0
	bm = v
	bn = v
	bo = q
	bp = v
	bq = v
	br = v
	bs = 1308
	bt = v
	bu = v
	bv = 0
	goto N
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	i = cc
	j = cd
	goto g
aB:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eH)+112))
	q = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q != 0 {
		goto aO
	}
	dw = 0
	goto O
F:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
	K = a3
	L = b3
	goto G
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aQ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= b1 {
		K = a2
		L = ar
		goto G
	}
	b2 = b1
	a3 = a2
	b3 = ar
	goto F
E:
	if J < 3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eA = m.G1
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+104471, b)
	a = m.M
	goto h
aA:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 2 {
		goto aP
	}
	J = bX
	goto E
aR:
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bY = m.G1
	if J == 1 {
		goto aS
	}
	bZ = 21106
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bZ
	eE = m.G26
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, bY+41674, b+16)
	a = m.M
	goto h
aS:
	bZ = 104795
	goto aT
aO:
	N = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N == 0 {
		dw = 1
		goto O
	}
	b8 = 0
	eI = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eJ = Fn2681(m, eI, 2)
	a = m.M
	if !(b8 <= eJ) {
		O = 0
		S = g
		T = O
		U = q
		V = b8
		W = O
		X = O
		Y = 1308
		Z = O
		aa = N
		ab = O
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		i = N
		j = q
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		i = N
		j = q
		goto g
	}
	cb = g
	cc = N
	cd = q
	goto H
R:
	dl = e
	dm = f
	dn = 1312
	goto aH
S:
	aD = dk
	aE = i
	aF = j
	goto aK
T:
	dj = m.G1
	Fn2460(m, dj+69932, 1309, dj+2690)
	a = m.M
	dk = 0
	goto S
aD:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aU
	}
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cg, eN)
	a = m.M
	if eO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	ch = Fn2463(m, a5)
	a = m.M
	if ch == 0 {
		goto T
	}
	k = ch
	goto I
aE:
	eS = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	e = eS
	goto aF
aG:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	eT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[35])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cn == 0 {
		goto aV
	}
	eV = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	f = eV
aW:
	if f != 0 {
		goto aX
	}
	as = 0
	au = e
	av = as
	aw = as
	ax = as
	ay = i
	az = 1311
	aA = as
	aB = j
	goto aJ
aV:
	eW = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	f = eW
	goto aW
aX:
	co = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[22])))
	a6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[36])))
	eY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a6, eY)
	a = m.M
	if Q == 0 {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		h = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	h = Q
V:
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[37])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ct == 0 {
		goto aZ
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	G = e4
a0:
	cu = 1312
	if G != 0 {
		goto a1
	}
	cv = 0
	bg = e
	bh = h
	bi = f
	bj = cv
	bk = cu
	bl = cv
	goto K
aY:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a2
	}
	eZ = m.G17
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cq, e0)
	a = m.M
	if e1 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cr = Fn2463(m, a6)
	a = m.M
	if cr == 0 {
		goto R
	}
	h = cr
	goto V
aZ:
	e5 = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	G = e5
	goto a0
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = m.G22
	if e6 == e7 {
		goto a3
	}
	R = h
	cA = b + 132
	H = 0
	cB = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	l = Fn2447(m, R, cA, cB)
	a = m.M
	if H == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	at = 0
	if l != 0 {
		goto a5
	}
	bb = e
	bc = f
	bd = 0
	be = cu
	bf = at
	goto J
a3:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx + 1
a7:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	R = a7
	cA = b + 128
	H = a8
	cB = 2
	goto a4
a5:
	e8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[38])))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cJ == 0 {
		goto a8
	}
	fa = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	n = fa
a9:
	if n != 0 {
		goto ba
	}
	bb = e
	bc = f
	bd = l
	be = 1313
	bf = at
	goto J
a8:
	fb = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	n = fb
	goto a9
ba:
	fc = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[39])))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cL == 0 {
		goto bb
	}
	fe = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, d, cK)
	a = m.M
	p = fe
bc:
	if p != 0 {
		goto bd
	}
	bg = e
	bh = n
	bi = f
	bj = l
	bk = 1314
	bl = at
	goto K
bb:
	ff = m.Env.PyObject_GetAttr(m, d, cK)
	a = m.M
	p = ff
	goto bc
bd:
	fg = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[40])))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cN == 0 {
		goto be
	}
	fi = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fi
bf:
	if r != 0 {
		goto bg
	}
	dp = e
	dq = n
	dr = f
	ds = l
	dt = p
	du = 1315
	dv = at
	goto aI
be:
	fj = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fj
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G22
	if fk == fl {
		goto bh
	}
	cS = b + 128 | 4
	I = e
	cT = -2147483647
	s = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	fm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[41])))
	if t != 0 {
		goto bj
	}
	dc = I
	dd = n
	de = f
	df = l
	dg = p
	dh = r
	di = s
bk:
	bm = dc
	bn = dd
	bo = de
	bp = df
	bq = dg
	br = i
	bs = 1309
	bt = dh
	bu = di
	bv = j
	goto N
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cS = b + 128
	I = a9
	cT = 2
	s = ba
	goto bi
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cU + 1
bn:
	cV = m.Env.PyObject_Vectorcall(m, I, cS, cT, t)
	a = m.M
	if s == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	if cV != 0 {
		dk = cV
		goto S
	}
	u = 0
	dc = u
	dd = u
	de = u
	df = u
	dg = u
	dh = u
	di = u
	goto bk
aM:
	dA = 104795
	goto aN
}
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, a5, dB, al, a6, aC, a7, aD, a8, dC, dD, aE, a9, aF, ba int32
	var am, dE, dF, dG, dH, dI, bb, aG, aH, bc, dJ, bd, be, aI, C, D int32
	var dK, dL, dM, dN, bf, bg, k, aJ, dO, aK, dP, L, bh, bi, dQ, dR int32
	var dS, bj, l, dT, dU, aL, aM, bk, bl, bm, bn, u, E, bo, bp, dV int32
	var bq, dW, v, br, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, dX int32
	var dY, dZ, bC, bD, bE, bF, d0, aN, an, bG, d, d1, d2, d3, aO, d4 int32
	var bH, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, ao, bI, eg, aP int32
	var eh, N, bJ, bK, ei, ej, ek, bL, n, el, bM, em, bN, en, eo, o int32
	var bO, bP, ep, eq, aQ, aR, bQ, bR, bS, bT, F, O, bU, bV, c, bW int32
	var bX, bY, bZ, er, b0, es, b1, et, eu, p, ev, b2, ew, b3, ex, ey int32
	var f, b4, b5, ez, eA, eB, eC, b6, b7, b8, b9, ca, cb, cc, ap, cd int32
	var eD, ce, cf, P, eE, eF, cg, ch, ci, cj, w, ck, eG, Q, eH, eI int32
	var eJ, eK, eL, q, cl, cm, eM, eN, aS, eO, eP, eQ, R, cn, co, cp int32
	var cq, cr, eR, eS, aT, i, cs, ct, eT, eU, eV, eW, cu, cv, cw, cx int32
	var cy, eX, aU, eY, S, cz, cA, eZ, e0, e1, cB, r, e2, cC, e3, cD int32
	var e4, e5, j, cE, cF, aV, T, e6, e7, e8, e9, U, fa, fb, aW, aX int32
	var cG, cH, cI, cJ, V, cK, G, cL, aq, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, s, cU, cV, ar, cW, cX, cY, cZ, c0, x, fc, fd, W, c1, c2 int32
	var aY, fe, ff, c3, c4, c5, c6, c7, c8, c9, g, h, da, X, Y, Z int32
	var aa, db, dc, aZ, a0, a1, a2, a3, as, at, au, av, aw, dd, de, ab int32
	var ac, ad, ae, af, ag, ah, ai, df, dg, dh, di, dj, dk, y, z, H int32
	var dl, a4, I, J, K, dm, dn, A, B, do, dp, t, ax, dq, dr, ay int32
	var ds, dt, aj, az, fg, fh, fi, aA, du, dv, aB, dw, dx, dy, ak int32
	var fj, dz int64
	_, _, _, _ = dG, eE, eS, fi
	dA = m.G0
	b = dA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dB
	fj = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto d
	}
	if al == 0 {
		goto w
	}
	a6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto x
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 66190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 21106
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+104387, b)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	dy = m.G1
	Fn2460(m, dy+66139, 1477, dy+2690)
	a = m.M
	ak = 0
f:
	m.G0 = b + 80
	return ak
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 66190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 21106
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, az+104387, b+32)
	a = m.M
	goto d
ak:
	aj = C + 2
	goto b
al:
	aj = C + 3
	goto b
g:
	bg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	dP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aK, dP)
	a = m.M
	if L == 0 {
		goto am
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		l = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
	l = L
y:
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dU = m.G22
	if dT == dU {
		goto an
	}
	u = 0
	E = l
	bo = b + 64 | 4
	bp = -2147483647
ao:
	dV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bq = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dW
	v = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[46])))
	if v != 0 {
		goto ap
	}
	bz = u
	bA = E
aq:
	bB = 0
	aZ = bz
	a0 = bB
	a1 = bA
	a2 = bB
	a3 = 1479
ar:
	if aZ == 0 {
		ab = a0
		ac = a1
		ad = a2
		ae = a3
		goto k
	}
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
as:
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		ab = at
		ac = au
		ad = av
		ae = aw
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		ab = at
		ac = au
		ad = av
		ae = aw
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ab = at
	ac = au
	ad = av
	ae = aw
k:
	if ac == 0 {
		y = ab
		z = ad
		H = ae
		goto c
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
z:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		y = af
		z = ah
		H = ai
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		y = af
		z = ah
		H = ai
		goto c
	}
	dh = af
	di = ag
	dj = ah
	dk = ai
at:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	y = dh
	z = dj
	H = dk
c:
	dl = m.G1
	Fn2460(m, dl+66139, H, dl+2690)
	a = m.M
	a4 = 0
	if y == a4 {
		A = a4
		B = z
		goto l
	}
	I = y
	J = a4
	K = z
m:
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dm {
		A = J
		B = K
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dn
	if dn != 0 {
		A = J
		B = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = J
	B = K
l:
	if B == 0 {
		t = A
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		t = A
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		t = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = A
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dr
	if dr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		ak = t
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		ak = t
		goto f
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		ak = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ak = t
	goto f
A:
	bb = (2 - l2) & 3
	if bb == 0 {
		aI = l2
		goto au
	}
	aG = l2
	aH = b + 56 + l2<<2
	bc = bb
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dJ == 0 {
		aj = aG
		goto b
	}
	bd = aG + 1
	be = bc + -1
	if be != 0 {
		aG = bd
		aH = aH + 4
		bc = be
		goto av
	}
	aI = bd
au:
	if uint32(l2+1) < 3 {
		goto g
	}
	C = aI
	D = b + 56 + aI<<2
aw:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if dK == 0 {
		aj = C
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dL != 0 {
		goto ax
	}
	aj = C + 1
	goto b
ah:
	dH = m.G1
	dI = Fn2662(m, l3, a6, b+64, b+56, l2, al, dH+66190)
	a = m.M
	if dI < 0 {
		goto d
	}
	goto A
w:
	if l2 != 2 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto g
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	dC = m.G1
	dD = Fn2662(m, l3, a6, b+64, b+56, l2, al, dC+66190)
	a = m.M
	if dD < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto x
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dM == 0 {
		goto ak
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dN == 0 {
		goto al
	}
	bf = C + 4
	if bf != 2 {
		C = bf
		D = D + 16
		goto aw
	}
	goto g
o:
	db = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < db {
		y = X
		z = Z
		H = aa
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		y = X
		z = Z
		H = aa
		goto c
	}
	dh = X
	di = Y
	dj = Z
	dk = aa
	goto at
a:
	da = m.G1
	Fn2460(m, da+66139, g, da+2690)
	a = m.M
	I = d
	J = 0
	K = h
	goto m
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	g = c7
	h = c9
	goto a
p:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[47])))
	W = m.Env.PyUnicode_Concat(m, fd, x)
	a = m.M
	if W != 0 {
		goto aC
	}
	af = d
	ag = x
	ah = 0
	ai = 1480
	goto z
q:
	g = 1481
	h = 0
	goto a
C:
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto D
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cZ
	if cZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	c0 = m.G1
	Fn2460(m, c0+66139, cW, c0+2690)
	a = m.M
	I = d
	J = 0
	K = cX
	goto m
E:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto F
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if b9 != 0 {
		goto aD
	}
	s = c
i:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
aE:
	I = d
	J = s
	K = s
	goto m
G:
	b8 = m.G1
	Fn2460(m, b8+66139, 1479, b8+2690)
	a = m.M
	t = 0
	goto h
am:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aF
	}
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bj = Fn2463(m, aK)
	a = m.M
	if bj == 0 {
		goto G
	}
	l = bj
	goto y
an:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	u = aM
	E = aL
	bo = b + 64
	bp = 2
	goto ao
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G37
	if dX != dY {
		goto I
	}
	dZ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dZ == 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if bC <= 1073741823 {
		goto aJ
	}
	d = e
r:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[48])))
	if d2 == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d3 != 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G25
	if aO != d4 {
		goto aK
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		x = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bH + 1
	x = k
	goto p
ap:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = br + 1
aL:
	e = m.Env.PyObject_Vectorcall(m, E, bo, bp, v)
	a = m.M
	if u == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if e != 0 {
		goto aI
	}
	by = 0
	bz = by
	bA = by
	goto aq
M:
	if 1073741823 < aN {
		d = an
		goto r
	}
	bG = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		d = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = an
	goto r
I:
	bE = m.Env.PySequence_List(m, e)
	a = m.M
	if bE != 0 {
		goto aM
	}
	bF = 0
	X = bF
	Y = e
	Z = bF
	aa = 1479
	goto o
aJ:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	aN = bD
	an = e
	goto M
aM:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = d0
	an = bE
	goto M
J:
	bI = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aP, eh)
	a = m.M
	if N == 0 {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		n = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	n = N
N:
	el = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[49])))
	em = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bN == 0 {
		goto aO
	}
	en = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	o = en
aP:
	if o != 0 {
		goto aQ
	}
	ar = n
	cW = 1481
	cX = 0
	goto C
aK:
	d5 = m.G24
	if aO != d5 {
		goto aR
	}
	d6 = m.G24
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = d8
O:
	if ao != 0 {
		x = ao
		goto p
	}
	g = 1480
	h = 0
	goto a
aR:
	d9 = m.G23
	if aO == d9 {
		ea = m.G23
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ao = ec
		goto O
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[50])))
	ef = m.Env.PyObject_Format(m, k, ee)
	a = m.M
	ao = ef
	goto O
aN:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aS
	}
	ei = m.G17
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bK, ej)
	a = m.M
	if ek == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bL = Fn2463(m, aP)
	a = m.M
	if bL == 0 {
		goto q
	}
	n = bL
	goto N
aO:
	eo = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	o = eo
	goto aP
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	ep = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eq = m.G22
	if ep == eq {
		goto aT
	}
	F = 0
	O = o
	bU = b + 68
	bV = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	c = Fn2447(m, O, bU, bV)
	a = m.M
	if F == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if c == 0 {
		goto q
	}
	er = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[51])))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b1 == 0 {
		goto aV
	}
	et = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, aJ, b0)
	a = m.M
	p = et
aW:
	if p != 0 {
		goto aX
	}
	g = 1483
	h = c
	goto a
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bQ + 1
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bR + 1
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	F = aR
	O = aQ
	bU = b + 64
	bV = 2
	goto aU
aV:
	eu = m.Env.PyObject_GetAttr(m, aJ, b0)
	a = m.M
	p = eu
	goto aW
aX:
	ev = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[52])))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b3 == 0 {
		goto a0
	}
	ex = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	f = ex
a1:
	if f != 0 {
		goto a2
	}
	X = d
	Y = p
	Z = c
	aa = 1483
	goto o
a0:
	ey = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	f = ey
	goto a1
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	ez = m.G12
	if f == ez {
		goto T
	}
	eA = m.G11
	if f == eA {
		goto T
	}
	eB = m.G5
	if f != eB {
		goto a3
	}
T:
	eC = m.G12
	b9 = base.B2i32(f == eC)
	goto E
a3:
	b6 = 0
	b7 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b6 <= b7 {
		b9 = b7
		goto E
	}
	aZ = f
	a0 = d
	a1 = b6
	a2 = c
	a3 = 1483
	goto ar
U:
	as = q
	at = d
	au = cV
	av = c
	aw = 1483
	goto as
aD:
	cc = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[54])))
	if cd < 1 {
		goto V
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if eD != 16 {
		goto V
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))) = cf
	P = *(*int32)(unsafe.Add(a, uint32(ce+805924+cf<<2)+uint32(_consts[55])))
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(P))) = dz
	eE = m.Env.PyObject_Init(m, P, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	w = P
a4:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	eG = m.G2
	Q = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[60])))
	q = Fn2805(m, eH, eG+1235, eI, w, eJ, eK, eL)
	a = m.M
	if q == 0 {
		R = w
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(eN)
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if eM != aS {
		eO = m.G1
		eP = m.G26
		eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
		m.Env.PyErr_SetString(m, eQ, eO+43162)
		a = m.M
		cV = aS
		goto U
	}
	eR = m.G5
	eS = Fn2478(m, q, eR, b+64)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == aT {
		cV = aT
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	eT = m.G12
	if i == eT {
		goto Y
	}
	eU = m.G11
	if i == eU {
		goto Y
	}
	eV = m.G5
	if i != eV {
		goto a6
	}
Y:
	eW = m.G12
	cv = base.B2i32(i == eW)
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if cv != 0 {
		goto a8
	}
	s = c
	goto i
u:
	cn = 1483
	co = m.G1
	Fn2460(m, co+28150, cn, co+2690)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		g = cn
		h = c
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	cr = 1483
	if cq == 0 {
		c7 = cr
		c8 = R
		c9 = c
		goto B
	}
	g = cr
	h = c
	goto a
V:
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	cg = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if cg != 0 {
		w = cg
		goto a4
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		R = ch
		goto u
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	R = cj
	goto u
a6:
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cu {
		cv = cu
		goto a7
	}
	X = d
	Y = i
	Z = c
	aa = 1483
	goto o
a8:
	cy = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	aU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	eY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aU, eY)
	a = m.M
	if S == 0 {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		r = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
	r = S
aa:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[61])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto ba
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, r, cC)
	a = m.M
	j = e4
bb:
	if j != 0 {
		goto bc
	}
	af = d
	ag = r
	ah = c
	ai = 1484
	goto z
a9:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ab
	}
	eZ = m.G17
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cA, e0)
	a = m.M
	if e1 != 0 {
		goto bd
	}
	g = 1484
	h = c
	goto a
ab:
	cB = Fn2463(m, aU)
	a = m.M
	if cB != 0 {
		r = cB
		goto aa
	}
	g = 1484
	h = c
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
ba:
	e5 = m.Env.PyObject_GetAttr(m, r, cC)
	a = m.M
	j = e5
	goto bb
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aV = 0
	T = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	U = Fn2448(m, T+682664, aV, e6, aV, e7, e8, e9)
	a = m.M
	if U == 0 {
		ar = j
		cW = 1485
		cX = c
		goto C
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G22
	if fa == fb {
		goto be
	}
	V = j
	cK = b + 68
	G = aV
	cL = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aq = Fn2447(m, V, cK, cL)
	a = m.M
	if G == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if aq != 0 {
		goto bg
	}
	g = 1484
	h = c
	goto a
be:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cG + 1
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH + 1
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	V = aW
	cK = b + 64
	G = aX
	cL = 3
	goto bf
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		s = aq
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		s = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = aq
	goto i
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	aY = 0
	fe = m.G52
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	Fn2495(m, ff, W, aY, aY)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(c3 <= 1073741823) {
		g = 1480
		h = aY
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c4
	c5 = 0
	c6 = 1480
	if c4 != 0 {
		g = c6
		h = c5
		goto a
	}
	c7 = c6
	c8 = W
	c9 = c5
	goto B
}
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, aR, dk, aa, aS, at, aT, au, aU, dl, dm, av, aV, aw, aW int32
	var ab, dn, do, dp, dq, dr, aX, ax, ay, aY, ds, aZ, a0, az, A, B int32
	var dt, du, dv, dw, a1, dx, a2, C, c, dy, a3, dz, dA, e, dB, dC int32
	var dD, dE, a4, a5, a6, a7, a8, a9, ba, dF, aA, dG, J, bb, bc, dH int32
	var dI, dJ, bd, dK, be, dL, bf, dM, dN, t, bg, dO, aB, dP, K, bh int32
	var bi, dQ, dR, dS, bj, D, bk, bl, bm, bn, bo, dT, aC, dU, L, bp int32
	var bq, dV, dW, dX, br, bs, l, dY, bt, dZ, bu, d0, d1, f, bv, bw int32
	var d2, bx, d3, by, d4, d5, o, bz, d6, bA, d7, bB, d8, d9, u, ea int32
	var eb, aD, aE, bC, bD, bE, bF, E, v, bG, bH, ec, w, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, bX, aF, aG int32
	var aH, aI, aJ, aK, ad, ae, af, ag, ah, bY, bZ, n, ed, b0, ee, b1 int32
	var ef, eg, d, b2, b3, b4, eh, b5, ei, b6, ej, ek, h, b7, b8, el int32
	var aL, em, N, b9, ca, en, eo, ep, cb, i, eq, cc, er, cd, es, et int32
	var F, eu, ev, aM, aN, ce, cf, cg, ch, O, ci, G, cj, x, ck, cl int32
	var cm, cn, co, cp, aO, ew, cq, ex, cr, ey, ez, y, eA, eB, aP, aQ int32
	var cs, ct, cu, cv, j, H, cw, cx, eC, z, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, P int32
	var Q, I, R, S, cT, cU, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, p, q, k, r, c3, c4, T, U, V, c5, c6, W, X, am int32
	var an, c7, c8, g, c9, s, ao, da, db, ap, dc, dd, Y, aq, eD, eE int32
	var eF, ar, de, df, as, dg, dh, di, Z int32
	var eG int64
	_, _ = dp, eF
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	eG = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto r
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto s
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 6440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21106
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+104387, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	di = m.G1
	Fn2460(m, di+6404, 2768, di+2690)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 6440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 21106
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aq+104387, b+32)
	a = m.M
	goto d
ag:
	Y = A + 2
	goto c
ah:
	Y = A + 3
	goto c
g:
	dx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[66])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a3 == 0 {
		goto ai
	}
	dz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	e = dz
aj:
	if e != 0 {
		goto ak
	}
	g = 2778
a:
	c9 = m.G1
	Fn2460(m, c9+6404, g, c9+2690)
	a = m.M
	s = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Z = s
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		Z = s
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		Z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = s
	goto f
t:
	aX = (2 - l2) & 3
	if aX == 0 {
		az = l2
		goto al
	}
	ax = l2
	ay = b + 56 + l2<<2
	aY = aX
am:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ds == 0 {
		Y = ax
		goto c
	}
	aZ = ax + 1
	a0 = aY + -1
	if a0 != 0 {
		ax = aZ
		ay = ay + 4
		aY = a0
		goto am
	}
	az = aZ
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = az
	B = b + 56 + az<<2
an:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if dt == 0 {
		Y = A
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if du != 0 {
		goto ao
	}
	Y = A + 1
	goto c
ad:
	dq = m.G1
	dr = Fn2662(m, l3, aS, b+64, b+56, l2, aa, dq+6440)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto g
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dl = m.G1
	dm = Fn2662(m, l3, aS, b+64, b+56, l2, aa, dl+6440)
	a = m.M
	if dm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
ae:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto s
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dv == 0 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dw == 0 {
		goto ah
	}
	a1 = A + 4
	if a1 != 2 {
		A = a1
		B = B + 16
		goto an
	}
	goto g
ai:
	dA = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	e = dA
	goto aj
ak:
	dB = m.G12
	if e == dB {
		goto u
	}
	dC = m.G11
	if e == dC {
		goto u
	}
	dD = m.G5
	if e != dD {
		goto at
	}
u:
	dE = m.G12
	a7 = base.B2i32(e == dE)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if a7 == 0 {
		goto av
	}
	ba = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	aA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[33])))
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aA, dG)
	a = m.M
	if J == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		n = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	n = J
w:
	ed = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b1 == 0 {
		goto ax
	}
	ef = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, n, b0)
	a = m.M
	d = ef
ay:
	b2 = 2779
	if d != 0 {
		goto az
	}
	cP = 0
	cQ = n
	cR = b2
aA:
	cS = 0
	P = cS
	Q = cP
	I = cQ
	R = cS
	S = cR
k:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if Q != 0 {
		ai = P
		aj = Q
		ak = R
		al = S
		goto y
	}
	p = P
	q = 0
	k = R
	r = S
b:
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if p == 0 {
		W = q
		X = r
		goto m
	}
	T = p
	U = q
	V = r
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		W = U
		X = V
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		W = U
		X = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	W = U
	X = V
m:
	if W == 0 {
		g = X
		goto a
	}
	am = W
	an = X
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		g = an
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		g = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	g = an
	goto a
A:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	p = cY
	q = c0
	k = c1
	r = c2
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		p = ad
		q = af
		k = ag
		r = ah
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ == 0 {
		cY = ad
		cZ = ae
		c0 = af
		c1 = ag
		c2 = ah
		goto A
	}
	p = ad
	q = af
	k = ag
	r = ah
	goto b
C:
	aK = 0
	ad = aK
	ae = t
	af = aK
	ag = aK
	ah = 2785
	goto B
D:
	if aG == 0 {
		p = aF
		q = aH
		k = aI
		r = aJ
		goto b
	}
	ad = aF
	ae = aG
	af = aH
	ag = aI
	ah = aJ
	goto B
at:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 <= a5 {
		a7 = a5
		goto au
	}
	a6 = 0
	aF = a6
	aG = e
	aH = a4
	aI = a6
	aJ = 2778
	goto D
av:
	dK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[68])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bf == 0 {
		goto aC
	}
	dM = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	t = dM
aD:
	if t != 0 {
		goto aE
	}
	g = 2785
	goto a
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	dH = m.G17
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bc, dI)
	a = m.M
	if dJ != 0 {
		goto aF
	}
	g = 2779
	goto a
E:
	bd = Fn2463(m, aA)
	a = m.M
	if bd != 0 {
		n = bd
		goto w
	}
	g = 2779
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aC:
	dN = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	t = dN
	goto aD
aE:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[69])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		D = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	D = K
F:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if t == D {
		goto aH
	}
	bo = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		l = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	l = L
I:
	dY = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[67])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bu == 0 {
		goto aJ
	}
	d0 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	f = d0
aK:
	if f != 0 {
		goto aL
	}
	am = l
	an = 2786
	goto aB
aG:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aM
	}
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bj = Fn2463(m, aB)
	a = m.M
	if bj == 0 {
		goto C
	}
	D = bj
	goto F
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		s = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	s = C
	goto h
aI:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto J
	}
	dV = m.G17
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bq, dW)
	a = m.M
	if dX != 0 {
		goto aN
	}
	g = 2786
	goto a
J:
	br = Fn2463(m, aC)
	a = m.M
	if br != 0 {
		l = br
		goto I
	}
	g = 2786
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aJ:
	d1 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	f = d1
	goto aK
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[68])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if by == 0 {
		goto aO
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	o = d4
aP:
	bz = 2787
	if o != 0 {
		goto aQ
	}
	T = f
	U = 0
	V = bz
	goto z
aO:
	d5 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	o = d5
	goto aP
aQ:
	d6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bB == 0 {
		goto aR
	}
	d8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	u = d8
aS:
	if u == 0 {
		T = f
		U = o
		V = bz
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G22
	if ea == eb {
		goto aT
	}
	E = f
	v = 0
	bG = b + 64 | 4
	bH = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ec = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[71])))
	if w == 0 {
		bU = E
		bV = v
		bW = o
		bX = u
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
aW:
	bJ = m.Env.PyObject_Vectorcall(m, E, bG, bH, w)
	a = m.M
	if v == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if bJ != 0 {
		s = bJ
		goto h
	}
	ac = 0
	bU = ac
	bV = ac
	bW = ac
	bX = ac
aV:
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = 2786
	goto D
aR:
	d9 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	u = d9
	goto aS
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bC + 1
aX:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	E = aD
	v = aE
	bG = b + 64
	bH = 2
	goto aU
ax:
	eg = m.Env.PyObject_GetAttr(m, n, b0)
	a = m.M
	d = eg
	goto ay
y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cV <= 1073741823 {
		goto aZ
	}
	p = ai
	q = 0
	k = ak
	r = al
	goto b
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eh = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[66])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b6 == 0 {
		goto a0
	}
	ej = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	h = ej
a1:
	if h != 0 {
		goto a2
	}
	b7 = 0
	ai = b7
	aj = d
	ak = b7
	al = 2781
	goto y
a0:
	ek = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	h = ek
	goto a1
a2:
	b8 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[22])))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if N == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		i = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	i = N
R:
	eq = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[66])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cd == 0 {
		goto a4
	}
	es = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	F = es
a5:
	if F == 0 {
		cO = i
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = m.G22
	if eu == ev {
		goto a6
	}
	O = i
	ci = b + 68
	G = 0
	cj = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	x = Fn2447(m, O, ci, cj)
	a = m.M
	if G == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aO = 0
	if x == aO {
		cO = aO
		goto S
	}
	ew = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[70])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cr == 0 {
		goto a8
	}
	ey = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	y = ey
a9:
	if y != 0 {
		goto ba
	}
	P = aO
	Q = d
	I = h
	R = x
	S = 2783
	goto k
V:
	cP = d
	cQ = h
	cR = 2782
	goto aA
a3:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bb
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ca, eo)
	a = m.M
	if ep == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cb = Fn2463(m, aL)
	a = m.M
	if cb == 0 {
		goto V
	}
	i = cb
	goto R
a4:
	et = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	F = et
	goto a5
S:
	P = cO
	Q = d
	I = h
	R = 0
	S = 2782
	goto k
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce + 1
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	O = aM
	ci = b + 64
	G = aN
	cj = 2
	goto a7
a8:
	ez = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	y = ez
	goto a9
ba:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = m.G22
	if eA == eB {
		goto be
	}
	j = 0
	H = d
	cw = b + 64 | 4
	cx = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eC = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[73])))
	if z == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cy + 1
bh:
	cz = m.Env.PyObject_Vectorcall(m, H, cw, cx, z)
	a = m.M
	if j == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cz != 0 {
		s = cz
		goto h
	}
	g = 2779
	goto a
be:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs + 1
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	j = aQ
	H = aP
	cw = b + 64
	cx = 2
	goto bf
bg:
	if j == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	P = y
	Q = H
	I = h
	R = x
	S = b2
	goto k
aZ:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	cX = 0
	if cW != 0 {
		p = ai
		q = cX
		k = ak
		r = al
		goto b
	}
	cY = ai
	cZ = aj
	c0 = cX
	c1 = ak
	c2 = al
	goto A
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dM, b, X, dN, Y, aG, aH, bd, aI, be, aJ, bf, aK, bg, aL, bh int32
	var aM, bi, dO, dP, bj, dQ, bk, dR, bl, aN, bm, Z, bn, aO, bo, dS int32
	var aa, bp, aP, bq, ab, br, aQ, bs, dT, ac, bt, aR, dU, ad, dV, dW int32
	var dX, ae, bu, bv, d, af, bw, bx, ag, by, bz, bA, ah, bB, bC, bD int32
	var bE, ai, bF, bG, bH, bI, bJ, aj, bK, aS, aT, aU, aV, aW, aX, bL int32
	var dY, bM, dZ, bN, aY, ak, bO, aZ, d0, al, bP, a0, am, bQ, a1, d1 int32
	var an, bR, ao, f, ap, aq, ar, a2, e, d2, d3, bS, d4, y, bT, z int32
	var d5, bU, bV, bW, d6, d7, d8, as, bX, bY, at, bZ, b0, au, b1, b2 int32
	var av, b3, b4, aw, b5, b6, b7, d9, ea, h, a3, P, b8, b9, ca, eb int32
	var ec, a4, a5, cb, cc, cd, ce, i, A, cf, cg, ed, q, ch, c, ci int32
	var cj, ck, cl, cm, cn, co, cp, ee, cq, ef, cr, eg, eh, j, cs, ei int32
	var a6, ej, Q, ct, cu, ek, el, em, cv, k, en, cw, eo, cx, ep, eq int32
	var r, cy, cz, cA, cB, cC, cD, cE, cF, cG, er, cH, es, cI, et, eu int32
	var g, cJ, cK, cL, ev, ew, ax, cM, a7, cN, cO, cP, cQ, cR, cS, ex int32
	var ey, ay, ez, eA, R, a8, cT, cU, eB, eC, eD, cV, eE, cW, eF, eG int32
	var l, eH, eI, n, eJ, cX, eK, cY, eL, eM, s, cZ, c0, c1, c2, c3 int32
	var c4, c5, eN, eO, eP, eQ, c6, o, c7, c8, eR, c9, eS, da, eT, eU int32
	var t, eV, u, db, eW, eX, dc, dd, de, df, dg, dh, di, dj, a9, ba int32
	var dk, dl, dm, dn, do, v, B, C, D, E, dp, dq, F, G, H, I int32
	var dr, ds, J, K, L, S, T, U, dt, du, V, az, dv, bb, N, O int32
	var dw, dx, w, x, dy, dz, p, aA, dA, dB, aB, dC, dD, aC, dE, dF int32
	var aD, dG, dH, aE, dI, dJ, aF, dK, dL, W int32
	var bc, eY, eZ, e0 int64
	_, _, _ = dX, d5, d8
	dM = m.G0
	b = dM - 128
	m.G0 = b
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	X = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	eY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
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
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 64681
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bU = z + 4536
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	if l2 < 1 {
		goto ak
	}
	bV = 6
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	if l2 < 1 {
		goto am
	}
	bW = z + 21106
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, z+104387, b)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	b7 = m.G1
	Fn5516(m, b7+64660, 2727, b7+2659)
	a = m.M
	W = 0
d:
	m.G0 = b + 128
	return W
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aA == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		W = p
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dK {
		W = p
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dL
	if dL != 0 {
		W = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	W = p
	goto d
ao:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[80])))
	h = Fn5502(m, y, ea)
	a = m.M
	if h != 0 {
		goto ap
	}
	a3 = 0
	v = y
	B = a3
	C = a3
	D = a3
	E = 2760
e:
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if B == 0 {
		J = C
		K = D
		L = E
		goto f
	}
	F = C
	G = B
	H = D
	I = E
s:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		J = F
		K = H
		L = I
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		J = F
		K = H
		L = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	J = F
	K = H
	L = I
f:
	if K == 0 {
		V = J
		az = L
		goto t
	}
	S = J
	T = K
	U = L
J:
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		V = S
		az = U
		goto t
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		V = S
		az = U
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = S
	az = U
t:
	dv = m.G1
	Fn5516(m, dv+64660, az, dv+2659)
	a = m.M
	bb = 0
	if h == bb {
		w = bb
		x = V
		goto u
	}
	N = bb
	O = V
v:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		w = N
		x = O
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dx
	if dx != 0 {
		w = N
		x = O
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = N
	x = O
u:
	if x == 0 {
		p = w
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		p = w
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		p = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = w
	goto b
g:
	a2 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	bS = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	y = Fn5501(m, d3, b+64, bS, d4, bS)
	a = m.M
	if y != 0 {
		goto ao
	}
	bT = m.G1
	Fn5516(m, bT+64660, 2760, bT+2659)
	a = m.M
	p = 0
	goto b
B:
	d = 0
	switch l2 + -1 {
	case 0:
		aS = d
		aT = d
		aU = d
		aV = d
		aW = d
		goto K
	case 1:
		bG = d
		bH = d
		bI = d
		bJ = d
		goto L
	case 2:
		bC = d
		bD = d
		bE = d
		goto M
	case 3:
		bz = d
		bA = d
		goto N
	case 4:
		bx = d
		goto O
	case 5:
		goto aq
	default:
		goto ah
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
C:
	dO = m.G1
	dP = Fn5653(m, l3, l1+l2<<2, b+64, b+96, l2, aG, dO+64681)
	a = m.M
	if dP < 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj != 0 {
		aN = bj
		goto ar
	}
	dQ = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bk {
		goto as
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk + 1
as:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	aN = bl
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		aO = bm
		goto at
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aO = Z
at:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		aP = bo
		goto av
	}
	dS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[78])))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	aP = aa
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		aQ = bq
		goto ax
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	aQ = ab
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs != 0 {
		aR = bs
		goto az
	}
	dT = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[79])))
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	aR = ac
az:
	if l2 != 0 {
		ao = aN
		f = aQ
		ap = aO
		aq = aP
		ar = aR
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dU != 0 {
		ao = aN
		f = aQ
		ap = aO
		aq = aP
		ar = aR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 104795
	dV = m.G13
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+104387, b+32)
	a = m.M
	goto h
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto C
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto D
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bg + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto E
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	goto F
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = be + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	goto G
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	goto H
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bL + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aS != 0 {
		aY = aS
		goto aI
	}
	dY = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bM {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bM + 1
aJ:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	aY = bN
aI:
	if aU != 0 {
		aZ = aU
		goto aK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	aZ = ak
aK:
	if aV != 0 {
		a0 = aV
		goto aM
	}
	d0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[78])))
	bP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bP + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	a0 = al
aM:
	if aT != 0 {
		a1 = aT
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	a1 = am
aO:
	if aW != 0 {
		ao = aY
		f = a1
		ap = aZ
		aq = a0
		ar = aW
		goto g
	}
	d1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[79])))
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bR + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = aY
	f = a1
	ap = aZ
	aq = a0
	ar = an
	goto g
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	aS = aj
	aT = bI
	aU = bG
	aV = bJ
	aW = bH
	goto K
M:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	bG = ai
	bH = bC
	bI = bD
	bJ = bE
	goto L
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bC = bz
	bD = bA
	bE = ah
	goto M
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bz = bx
	bA = ag
	goto N
aq:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bx = af
	goto O
ai:
	bU = z + 5039
	goto aj
ak:
	bV = 1
	goto al
am:
	bW = z + 104795
	goto an
ap:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	if P == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ca + 1
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G22
	if eb == ec {
		goto aX
	}
	i = 0
	A = f
	cf = b + 64 | 4
	cg = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ed = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[83])))
	if q == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ch + 1
a0:
	c = m.Env.PyObject_Vectorcall(m, A, cf, cg, q)
	a = m.M
	if i == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if c != 0 {
		goto a1
	}
	co = m.G1
	Fn5516(m, co+64660, 2762, co+2659)
	a = m.M
	cp = 0
	N = cp
	O = cp
	goto v
aX:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb + 1
a2:
	cc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cc + 1
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	i = a5
	A = a4
	cf = b + 64
	cg = 1
	goto aY
T:
	do = 0
	v = j
	B = do
	C = c
	D = do
	E = 2766
	goto e
aZ:
	dl = 0
	if i == dl {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	F = dl
	G = A
	H = 0
	I = 2762
	goto s
a1:
	ee = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[84])))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cr == 0 {
		goto a4
	}
	eg = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, cq)
	a = m.M
	j = eg
a5:
	if j != 0 {
		goto a6
	}
	o = 2766
a:
	c7 = m.G1
	Fn5516(m, c7+64660, o, c7+2659)
	a = m.M
	N = 0
	O = c
	goto v
a4:
	eh = m.Env.PyObject_GetAttr(m, e, cq)
	a = m.M
	j = eh
	goto a5
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
a7:
	eR = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[84])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if da == 0 {
		goto a8
	}
	eT = m.T0[da].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	t = eT
a9:
	if t != 0 {
		goto ba
	}
	S = c
	T = c
	U = 2773
	goto J
a6:
	cs = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[86])))
	ej = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ei, a6, ej)
	a = m.M
	if Q == 0 {
		goto bb
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		k = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
	k = Q
V:
	en = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[87])))
	eo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cx == 0 {
		goto bc
	}
	ep = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, k, cw)
	a = m.M
	r = ep
bd:
	cy = 2766
	if r != 0 {
		goto be
	}
	v = j
	B = k
	C = c
	D = 0
	E = cy
	goto e
bb:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bf
	}
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cu, el)
	a = m.M
	if em == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn5519(m, a6)
	a = m.M
	if cv == 0 {
		goto T
	}
	k = cv
	goto V
bc:
	eq = m.Env.PyObject_GetAttr(m, k, cw)
	a = m.M
	r = eq
	goto bd
be:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cB = 0
	cC = m.Env.PyObject_IsInstance(m, j, r)
	a = m.M
	if cC == -1 {
		v = j
		B = cB
		C = c
		D = r
		E = cy
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if cC == 0 {
		goto z
	}
	er = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[84])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cI == 0 {
		goto bg
	}
	et = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, e, cH)
	a = m.M
	g = et
bh:
	cJ = 2767
	if g == 0 {
		o = cJ
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
bi:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, ew, b+64, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto A
	}
	a7 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		cO = a7
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN
bj:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if ax == 0 {
		o = cJ
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if e != h {
		goto bk
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ay = 2770
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	R = Fn5509(m, eA, b+68, -2147483647)
	a = m.M
	if R == cS {
		o = ay
		goto a
	}
	a8 = 0
	Fn5551(m, R, a8, a8, a8)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		o = ay
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		o = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	o = ay
	goto a
bg:
	eu = m.Env.PyObject_GetAttr(m, e, cH)
	a = m.M
	g = eu
	goto bh
bk:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[90])))
	if eC == 0 {
		goto U
	}
	eD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[84])))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cW == 0 {
		goto bl
	}
	eF = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, e, cV)
	a = m.M
	l = eF
bm:
	if l == 0 {
		goto Z
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[86])))
	n = Fn5503(m, eI)
	a = m.M
	if n != 0 {
		goto bn
	}
	S = c
	T = l
	U = 2772
	goto J
bl:
	eG = m.Env.PyObject_GetAttr(m, e, cV)
	a = m.M
	l = eG
	goto bm
Z:
	o = 2772
	goto a
bn:
	eJ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[87])))
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cY == 0 {
		goto bo
	}
	eL = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, n, cX)
	a = m.M
	s = eL
bp:
	if s != 0 {
		goto bq
	}
	F = c
	G = n
	H = l
	I = 2772
	goto s
bo:
	eM = m.Env.PyObject_GetAttr(m, n, cX)
	a = m.M
	s = eM
	goto bp
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	c1 = m.Env.PyObject_IsInstance(m, l, s)
	a = m.M
	if c1 == -1 {
		v = s
		B = cB
		C = c
		D = l
		E = 2772
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if c1 == 0 {
		goto U
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[91])))
	eP = m.G52
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c6 = 0
	Fn5551(m, eQ, eO, c6, c6)
	a = m.M
	goto Z
a8:
	eU = m.Env.PyObject_GetAttr(m, e, c9)
	a = m.M
	t = eU
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eV = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
	if u != 0 {
		goto br
	}
	a9 = t
	ba = c
bs:
	dk = 2773
	if a9 != 0 {
		F = c
		G = a9
		H = ba
		I = dk
		goto s
	}
	J = c
	K = ba
	L = dk
	goto f
br:
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = db + 1
bt:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[93])))
	dc = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), u)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto af
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if dc != 0 {
		N = dc
		O = c
		goto v
	}
	dj = 0
	a9 = dj
	ba = dj
	goto bs
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cu, b, aU, G, aV, aj, aW, ak, aX, al, aY, cv, cw, am, aZ int32
	var an, a0, ao, a1, H, cx, cy, cz, cA, cB, a2, a3, ap, aq, cC, ar int32
	var as, u, v, cD, cE, cF, cG, a4, d, e, c, z, cH, a5, cI, cJ int32
	var cK, cL, a6, cM, A, at, a7, au, a8, a9, ba, bb, B, bc, av, aw int32
	var ax, cN, cO, ay, bd, cP, az, cQ, be, n, cR, cS, cT, cU, cV, I int32
	var bf, bg, cW, cX, cY, bh, cZ, c0, bi, c1, J, aA, K, c2, c3, aB int32
	var bj, c4, L, bk, c5, c6, c7, bl, c8, c9, da, db, o, dc, dd, de int32
	var df, dg, N, bm, bn, s, bo, dh, di, bp, C, bq, O, dj, br, bs int32
	var dk, dl, dm, bt, dn, bu, aC, do, aD, bv, dp, dq, t, bw, dr, bx int32
	var by, ds, dt, du, dv, bz, dw, bA, k, aE, bB, bC, dx, dy, p, dz int32
	var dA, dB, dC, dD, aF, bD, bE, bF, bG, bH, bI, w, dE, bJ, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, P, dQ, bK, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, Q, g, aG, d2, bL, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, D, x, aH, ee, bM, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, R, q, aI, eq, er, es, bN, et, eu int32
	var ev, bO, aJ, aK, aL, aM, bP, bQ, bR, bS, aN, bT, bU, bV, bW, ew int32
	var ex, S, T, bX, bY, aO, bZ, aP, ey, b0, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, U, l, aQ, eK, b1, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, V, b2, r, b3, eW, eX, b4, eY, eZ, aR, b5 int32
	var b6, b7, b8, W, b9, ca, cb, cc, cd, aS, ce, h, i, j, cf, X int32
	var Y, Z, aa, ab, cg, f, ac, ch, ci, ad, cj, ck, ae, cl, cm, E int32
	var af, e0, e1, e2, ag, cn, co, ah, cp, cq, ai, cr, cs, ct, F int32
	var e3, e4 int64
	var e5, e6, y, e7, e8 float64
	_, _ = cz, e2
	aT = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == aT {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto u
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 9172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21106
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, H+104387, b)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	ct = m.G1
	Fn5516(m, ct+9151, 2846, ct+2659)
	a = m.M
	F = 0
j:
	m.G0 = b + 112
	return F
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 9172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21106
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+104387, b+32)
	a = m.M
	goto h
aa:
	E = v + 2
	goto g
ab:
	E = v + 3
	goto g
ac:
	E = l2 + aq
	goto g
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G23
	if z != cH {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G23
	if a5 != cI {
		goto ae
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(e5, e6) == 0 {
		goto a
	}
b:
	do = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[96])))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		f = aD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[96])))
	f = dq
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		F = f
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		F = f
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		F = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	F = f
	goto j
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		as = l2
		goto af
	}
	ap = b + 64 + l2<<2
	aq = 0
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cC == 0 {
		goto ac
	}
	ar = aq + 1
	if a3^ar != 3 {
		ap = ap + 4
		aq = ar
		goto ag
	}
	as = l2 + ar
af:
	if uint32(l2) < 3 {
		goto k
	}
	u = b + 64 + as<<2
	v = as
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD == 0 {
		E = v
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cE != 0 {
		goto ai
	}
	E = v + 1
	goto g
X:
	cA = m.G1
	cB = Fn5653(m, l3, aV, b+80, b+64, l2, G, cA+9172)
	a = m.M
	if cB < 0 {
		goto h
	}
	goto x
u:
	if l2 != 3 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto k
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cv = m.G1
	cw = Fn5653(m, l3, aV, b+80, b+64, l2, G, cv+9172)
	a = m.M
	if cw < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto x
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto v
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto w
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cF == 0 {
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cG == 0 {
		goto ab
	}
	a4 = v + 4
	if a4 != 3 {
		u = u + 16
		v = a4
		goto ah
	}
	goto k
l:
	Fn5484(m, Z)
	a = m.M
	Fn5484(m, X)
	a = m.M
	Fn5484(m, Y)
	a = m.M
	Fn5484(m, aa)
	a = m.M
	cg = m.G1
	Fn5516(m, cg+9151, ab, cg+2659)
	a = m.M
	f = 0
	goto c
d:
	cf = 0
	X = cf
	Y = cf
	Z = h
	aa = i
	ab = j
	goto l
r:
	ce = 0
	h = ce
	i = ce
	j = aS
	goto d
y:
	h = cd
	i = 0
	j = 2848
	goto d
ap:
	t = 0
	bw = Fn5654(m, c, d)
	a = m.M
	if t <= bw {
		goto aq
	}
	h = 0
	i = t
	j = 2850
	goto d
a:
	dj = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[97])))
	if d == br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G24
	if bs != dk {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = dl & 1
z:
	if aC == 0 {
		goto ap
	}
	goto b
m:
	if 0 < O {
		goto b
	}
	goto a
s:
	if C == 0 {
		goto a
	}
	if A&2 != 0 {
		goto as
	}
	bq = C
at:
	O = bq
	goto m
t:
	aS = 2848
	goto r
A:
	if bp == 0 {
		goto a
	}
	goto b
au:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = dh - di
	goto s
e:
	bo = 0
	if bo <= s {
		bp = s
		goto A
	}
	cd = bo
	goto y
f:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if o == 0 {
		goto t
	}
	dc = m.G12
	if o == dc {
		goto B
	}
	dd = m.G11
	if o == dd {
		goto B
	}
	de = m.G5
	if o != de {
		goto av
	}
B:
	df = m.G12
	N = base.B2i32(o == df)
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		s = N
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		s = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = N
	goto e
ad:
	cL = m.G24
	if z != cL {
		goto ax
	}
	if c == d {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G24
	if a6 != cM {
		goto ay
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != at {
		goto az
	}
	B = int32(uint32(A) >> 3)
aA:
	if B == 0 {
		goto a
	}
	if B == 1 {
		goto au
	}
	bc = B<<2 + 8
	av = B
	aw = c + bc
	ax = d + bc
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cN - cO
	if uint32(av) < 2 {
		C = ay
		goto s
	}
	bd = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bd
		ax = ax + bd
		goto aB
	}
	C = ay
	goto s
ae:
	cJ = m.G24
	if a5 != cJ {
		goto f
	}
	cK = Fn5752(m, c, d)
	a = m.M
	s = cK
	goto e
ax:
	cW = m.G25
	if z != cW {
		goto aC
	}
	if c == d {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G25
	if cX != cY {
		goto f
	}
	bh = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if bh != -1 {
		goto aD
	}
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		goto t
	}
aD:
	if bh <= 0 {
		goto a
	}
	goto b
ay:
	cP = m.G23
	if a6 != cP {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(az) {
		goto aE
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(y, base.F64_convert_i32_s(cQ*(1-az&3))) == 0 {
		goto a
	}
	goto b
az:
	a7 = 3
	au = A & a7
	a8 = at & a7
	if !(uint32(au) <= uint32(a8)) {
		O = -1
		goto m
	}
	if !(uint32(a8) <= uint32(au)) {
		O = 1
		goto m
	}
	a9 = 3
	ba = int32(uint32(A) >> (uint(a9) % 32))
	bb = (ba - int32(uint32(at)>>(uint(a9)%32))) * (1 - au)
	if bb != 0 {
		O = bb
		goto m
	}
	B = ba
	goto aA
aE:
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto a
	}
	goto b
aF:
	be = az & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(be) {
		goto a
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
aH:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if n == 0 {
		goto t
	}
	cR = m.G12
	if n == cR {
		goto C
	}
	cS = m.G11
	if n == cS {
		goto C
	}
	cT = m.G5
	if n != cT {
		goto aI
	}
C:
	cU = m.G12
	I = base.B2i32(n == cU)
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		s = I
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		s = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = I
	goto e
aG:
	if be == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	I = cV
	goto aJ
aC:
	c0 = m.G39
	if z != c0 {
		goto aK
	}
	if c == d {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G39
	if bi != c1 {
		goto aL
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J < aA {
		goto aM
	}
	K = aA
aN:
	if K != 0 {
		goto aO
	}
	if J == 0 {
		goto a
	}
	goto b
aK:
	c7 = m.G40
	if z != c7 {
		goto f
	}
	if c == d {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G40
	if bl != c8 {
		goto aP
	}
	c9 = Fn5844(m, c, d)
	a = m.M
	if c9 == 0 {
		goto a
	}
	goto b
aL:
	c5 = m.G40
	if bi != c5 {
		goto f
	}
	c6 = Fn5843(m, c, d)
	a = m.M
	if c6 == 0 {
		goto a
	}
	goto b
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aB = c2 - c3
	if K < 2 {
		L = aB
		goto D
	}
	if aB != 0 {
		L = aB
		goto D
	}
	bj = 16
	c4 = m.Env.Memcmp(m, c+bj, d+bj, K)
	a = m.M
	L = c4
D:
	if L != 0 {
		goto aQ
	}
	bk = J - aA
aR:
	if 0 < bk {
		goto b
	}
	goto a
aM:
	K = J
	goto aN
aQ:
	bk = L
	goto aR
aP:
	da = m.G39
	if bl != da {
		goto f
	}
	db = Fn5845(m, c, d)
	a = m.M
	bp = db
	goto A
av:
	dg = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dg
	goto aw
as:
	bq = 0 - C
	goto at
ar:
	dm = m.G23
	if bs == dm {
		e7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aC = base.F64_eq(e7, float64(0))
		goto z
	}
	bt = 0
	dn = m.Env.PyObject_RichCompare(m, d, br, int32(2))
	a = m.M
	bu = Fn5669(m, dn)
	a = m.M
	if bu < bt {
		cd = bt
		goto y
	}
	aC = bu
	goto z
aq:
	if bw == 0 {
		goto aS
	}
	dr = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[98])))
	if c == bx {
		goto aT
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G24
	if by != ds {
		goto aU
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt&-6 != 8 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = base.B2i32(du == 1)
F:
	if aO == 0 {
		goto E
	}
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
	f = e
	goto c
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ey = m.G25
	if aP != ey {
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		l = e
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
	l = e
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G25
	if aQ != eK {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		r = c
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	r = c
H:
	b3 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = 25
	b7 = 31
	b8 = 7
	W = Fn5688(m, b+80, 4, eY+eZ+aR, b5<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b5)>>(uint(aR)%32))&b8|(b4<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b4)>>(uint(aR)%32))&b8))
	a = m.M
	if W != 0 {
		goto aX
	}
	X = l
	Y = r
	Z = 0
	aa = t
	ab = 2851
	goto l
aS:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	aE = 2852
	if k != 0 {
		goto aY
	}
	h = 0
	i = t
	j = aE
	goto d
aU:
	dv = m.G23
	if by == dv {
		e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aO = base.F64_eq(e8, float64(1))
		goto F
	}
	bz = 0
	dw = m.Env.PyObject_RichCompare(m, c, bx, int32(2))
	a = m.M
	bA = Fn5669(m, dw)
	a = m.M
	if bz <= bA {
		aO = bA
		goto F
	}
	h = bz
	i = 0
	j = 2851
	goto d
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
	p = m.Env.PyObject_RichCompare(m, k, dy, int32(2))
	a = m.M
	if p == 0 {
		h = k
		i = t
		j = aE
		goto d
	}
	dz = m.G12
	if p == dz {
		goto I
	}
	dA = m.G11
	if p == dA {
		goto I
	}
	dB = m.G5
	if p != dB {
		goto a1
	}
I:
	dC = m.G12
	aF = base.B2i32(p == dC)
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bF = 0
	if aF < bF {
		h = k
		i = bF
		j = aE
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF == bI {
		goto a3
	}
	dE = m.G25
	if w != dE {
		goto a4
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
a6:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[102])))
	S = Fn5685(m, b+108, ex)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		goto a7
	}
	h = T
	i = 0
	j = 2853
	goto d
a1:
	dD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aF = dD
	goto a2
a3:
	dQ = m.G25
	if w != dQ {
		goto a8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		g = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
	g = e
L:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G25
	if aG != d2 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	x = c
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G25
	if aH != ee {
		goto bc
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		q = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bM + 1
	q = d
M:
	aI = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bQ = Fn5688(m, b+80, 6, et+eu+ev+3, bO<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bO)>>(uint(aL)%32))&aM|(bN<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bN)>>(uint(aL)%32))&aM)|(bP<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bP)>>(uint(aL)%32))&aM))
	a = m.M
	if bQ != 0 {
		goto bd
	}
	X = 0
	Y = q
	Z = x
	aa = g
	ab = 2854
	goto l
a4:
	dF = m.G24
	if w != dF {
		goto be
	}
	dG = m.G24
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = dI
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	if P != 0 {
		goto a6
	}
	aS = 2853
	goto r
be:
	dJ = m.G23
	if w == dJ {
		dK = m.G23
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dM
		goto N
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[104])))
	dP = m.Env.PyObject_Format(m, e, dO)
	a = m.M
	P = dP
	goto N
a8:
	dR = m.G24
	if w != dR {
		goto bf
	}
	dS = m.G24
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = dU
O:
	if Q != 0 {
		g = Q
		goto L
	}
	aS = 2854
	goto r
bf:
	dV = m.G23
	if w == dV {
		dW = m.G23
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Q = dY
		goto O
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[104])))
	d1 = m.Env.PyObject_Format(m, e, d0)
	a = m.M
	Q = d1
	goto O
a9:
	d3 = m.G24
	if aG != d3 {
		goto bg
	}
	d4 = m.G24
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = d6
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		x = D
		goto bb
	}
	h = 0
	i = g
	j = 2854
	goto d
bg:
	d7 = m.G23
	if aG == d7 {
		d8 = m.G23
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
		ea = m.T0[d9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		D = ea
		goto P
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[104])))
	ed = m.Env.PyObject_Format(m, c, ec)
	a = m.M
	D = ed
	goto P
bc:
	ef = m.G24
	if aH != ef {
		goto bh
	}
	eg = m.G24
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+44))
	ei = m.T0[eh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	R = ei
Q:
	if R != 0 {
		q = R
		goto M
	}
	h = x
	i = g
	j = 2854
	goto d
bh:
	ej = m.G23
	if aH == ej {
		ek = m.G23
		el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
		em = m.T0[el].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		R = em
		goto Q
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[104])))
	ep = m.Env.PyObject_Format(m, d, eo)
	a = m.M
	R = ep
	goto Q
bd:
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
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	f = bQ
	goto c
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		f = S
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		f = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	f = S
	goto c
aV:
	ez = m.G24
	if aP != ez {
		goto bi
	}
	eA = m.G24
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = eC
U:
	if U != 0 {
		l = U
		goto G
	}
	h = 0
	i = t
	j = 2851
	goto d
bi:
	eD = m.G23
	if aP == eD {
		eE = m.G23
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		U = eG
		goto U
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[104])))
	eJ = m.Env.PyObject_Format(m, e, eI)
	a = m.M
	U = eJ
	goto U
aW:
	eL = m.G24
	if aQ != eL {
		goto bj
	}
	eM = m.G24
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = eO
V:
	if V != 0 {
		r = V
		goto H
	}
	b2 = 0
	X = l
	Y = b2
	Z = b2
	aa = t
	ab = 2851
	goto l
bj:
	eP = m.G23
	if aQ == eP {
		eQ = m.G23
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		V = eS
		goto V
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[104])))
	eV = m.Env.PyObject_Format(m, c, eU)
	a = m.M
	V = eV
	goto V
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cb <= 1073741823) {
		f = W
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		f = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = W
	goto c
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, dP, b, W, ar, aY, dQ, dR, r, dS, aZ, dT, a0, as, a1, dU int32
	var a2, dV, a3, at, a4, dW, a5, dX, a6, au, a7, dY, a8, dZ, a9, av int32
	var ba, d0, bb, d1, bc, aw, bd, d2, be, d3, bf, ax, bg, d4, bh, d5 int32
	var bi, d6, c, d7, bj, d8, bk, d9, bl, ea, bm, eb, bn, ec, bo, ed int32
	var n, X, ee, ef, eg, bp, bq, Y, br, bs, Z, bt, bu, aa, bv, bw int32
	var ab, bx, by, ac, bz, bA, ad, bB, bC, bD, ae, af, ay, az, aA, aB int32
	var ag, bE, eh, aC, ei, I, bF, bG, ej, ek, el, bH, e, em, bI, en int32
	var aD, eo, J, bJ, bK, ep, eq, er, bL, g, es, et, aE, aF, bM, bN int32
	var bO, bP, K, bQ, s, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0 int32
	var eu, aG, ev, L, b1, b2, ew, ex, ey, b3, h, ez, b4, eA, b5, eB int32
	var eC, i, b6, b7, b8, eD, eE, aH, aI, b9, ca, cb, cc, t, o, cd int32
	var ce, eF, p, cf, u, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, eG int32
	var cq, eH, aJ, eI, N, cr, cs, eJ, eK, eL, ct, j, eM, cu, eN, cv int32
	var eO, eP, k, cw, ah, cx, cy, eQ, eR, aK, aL, cz, cA, cB, cC, cD int32
	var O, cE, v, cF, cG, cH, cI, cJ, cK, cL, cM, ai, eS, cN, eT, aM int32
	var eU, P, cO, cP, eV, eW, eX, cQ, l, eY, eZ, aN, aO, cR, cS, cT int32
	var cU, cV, w, cW, Q, cX, cY, cZ, c0, c1, c2, c3, c4, aj, c5, d int32
	var e0, c6, e1, e2, c7, c8, c9, da, e3, e4, e5, e6, x, y, db, dc int32
	var dd, de, df, dg, dh, aP, R, S, T, U, di, aQ, aR, aS, aT, aU int32
	var aV, dj, z, A, B, C, D, E, F, G, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, H, dA, q, ak, dB, dC int32
	var al, dD, dE, am, dF, dG, an, dH, dI, ao, dJ, dK, ap, dL, dM, aq int32
	var dN, dO, V int32
	var aW, e7, e8, e9, fa int64
	_ = eg
	aX = 0
	dP = m.G0
	b = dP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	W = m.G1
	e7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	if l3 == aX {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto E
	}
	if l2 != 0 {
		goto F
	}
	aY = 0
	dQ = m.G1
	dR = Fn6510(m, l3, l1+l2<<2, b+32, b+64, aY, ar, dQ+8752)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dR < aY {
		goto ak
	}
	if r != 0 {
		as = r
		goto al
	}
	dS = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < aZ {
		goto am
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	as = a0
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 != 0 {
		at = a1
		goto an
	}
	dU = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < a2 {
		goto ao
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = a2 + 1
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	at = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 != 0 {
		au = a4
		goto ap
	}
	dW = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < a5 {
		goto aq
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = a5 + 1
aq:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	au = a6
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 != 0 {
		av = a7
		goto ar
	}
	dY = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < a8 {
		goto as
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a8 + 1
as:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	av = a9
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba != 0 {
		aw = ba
		goto at
	}
	d0 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bb {
		goto au
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bb + 1
au:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	aw = bc
at:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd != 0 {
		ax = bd
		goto av
	}
	d2 = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < be {
		goto aw
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = be + 1
aw:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	ax = bf
av:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		ae = bg
		af = as
		ay = at
		az = au
		aA = av
		aB = aw
		ag = ax
		goto G
	}
	d4 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bh {
		goto ax
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bh + 1
ax:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	ae = bi
	af = as
	ay = at
	az = au
	aA = av
	aB = aw
	ag = ax
G:
	bE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[109])))
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[110])))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aC, ei)
	a = m.M
	if I == 0 {
		goto ay
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		e = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	e = I
H:
	em = m.G5
	if af == em {
		goto az
	}
	bI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[109])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[111])))
	eo = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aD, eo)
	a = m.M
	if J == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
	g = J
I:
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = m.G22
	if es == et {
		goto aB
	}
	K = g
	bQ = -2147483647
	s = 0
	bR = b + 36
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bS = Fn6392(m, K, bR, bQ)
	a = m.M
	if s == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if bS == 0 {
		goto f
	}
	f = bS
K:
	b0 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[109])))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[112])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aG, ev)
	a = m.M
	if L == 0 {
		goto aD
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		h = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	h = L
L:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[113])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aE
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, h, b4)
	a = m.M
	i = eB
aF:
	b6 = 500
	if i != 0 {
		goto aG
	}
	R = h
	S = 0
	T = b6
	U = f
c:
	di = 0
	aQ = di
	aR = R
	aS = S
	aT = T
	aU = di
	aV = U
M:
	dj = 0
	z = dj
	A = aQ
	B = aR
	C = dj
	D = aS
	E = aT
	F = aU
	G = aV
N:
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if G == 0 {
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dm {
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dn
	if dn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if F == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto j
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if z == 0 {
		H = E
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		H = E
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		H = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = E
b:
	dA = m.G1
	Fn6406(m, dA+8737, H, dA+1553)
	a = m.M
	q = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		V = q
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		V = q
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		V = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = q
d:
	m.G0 = b + 96
	return V
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	bD = m.G1
	Fn6406(m, bD+8737, 417, bD+1553)
	a = m.M
	V = 0
	goto d
ak:
	if r == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 8752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 21106
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, X+104387, b)
	a = m.M
	goto a
E:
	if l2 != 0 {
		goto F
	}
	d6 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(d6)))
	if c < 1073741824 {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
aI:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
aJ:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
aK:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
aL:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
aM:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec
P:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	ae = n
	af = n
	ay = n
	az = n
	aA = n
	aB = n
	ag = n
	goto G
aN:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if 1073741817 < c {
		goto P
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = c + 7
	goto P
aO:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	if c != 1073741819 {
		goto aN
	}
	goto aM
aP:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if c < 1073741820 {
		goto aO
	}
	goto aL
aQ:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	if c != 1073741821 {
		goto aP
	}
	goto aK
aR:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	if c < 1073741822 {
		goto aQ
	}
	goto aJ
aH:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	if c != 1073741823 {
		goto aR
	}
	goto aI
ay:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	ej = m.G17
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bG, ek)
	a = m.M
	if el != 0 {
		goto aS
	}
	H = 497
	goto b
Q:
	bH = Fn6409(m, aC)
	a = m.M
	if bH != 0 {
		e = bH
		goto H
	}
	H = 497
	goto b
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
f:
	aP = 0
	R = aP
	S = aP
	T = 499
	U = aP
	goto c
az:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		f = bX
		goto K
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	f = bZ
	goto K
aA:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aT
	}
	ep = m.G17
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if er == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bL = Fn6409(m, aD)
	a = m.M
	if bL == 0 {
		goto f
	}
	g = bL
	goto I
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	K = aE
	bQ = 2
	s = aF
	bR = b + 32
	goto aC
S:
	dh = 0
	R = dh
	S = dh
	T = 500
	U = f
	goto c
aD:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b2, ex)
	a = m.M
	if ey == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn6409(m, aG)
	a = m.M
	if b3 == 0 {
		goto S
	}
	h = b3
	goto L
aE:
	eC = m.Env.PyObject_GetAttr(m, h, b4)
	a = m.M
	i = eC
	goto aF
aG:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eE = m.G22
	if eD == eE {
		goto aX
	}
	t = i
	o = 0
	cd = b + 32 | 4
	ce = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	eF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[114])))
	if p == 0 {
		cn = t
		co = o
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, t, cd, ce, p)
	a = m.M
	if o == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if u != 0 {
		goto a1
	}
	cm = 0
	cn = cm
	co = cm
aZ:
	cp = 0
	aQ = cn
	aR = cp
	aS = cp
	aT = b6
	aU = co
	aV = f
	goto M
aX:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a3:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	t = aH
	o = aI
	cd = b + 32
	ce = 1
	goto aY
a1:
	eG = m.G5
	if ag == eG {
		goto a4
	}
	cq = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[109])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[112])))
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aJ, eI)
	a = m.M
	if N == 0 {
		goto a5
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		j = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cr + 1
	j = N
X:
	eM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[115])))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cv == 0 {
		goto a6
	}
	eO = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, j, cu)
	a = m.M
	k = eO
a7:
	cw = 501
	if k != 0 {
		goto a8
	}
	ah = 0
	z = ah
	A = ah
	B = ah
	C = j
	D = u
	E = cw
	F = ah
	G = f
	goto N
Y:
	R = 0
	S = u
	T = 501
	U = f
	goto c
A:
	eS = m.G5
	if ae == eS {
		goto a9
	}
	cN = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	aM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aM, eU)
	a = m.M
	if P == 0 {
		goto ba
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cO {
		l = P
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cO + 1
	l = P
Z:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G22
	if eY == eZ {
		goto bb
	}
	cV = b + 36
	w = 0
	cW = -2147483647
	Q = l
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	cX = Fn6392(m, Q, cV, cW)
	a = m.M
	if w == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	if cX == 0 {
		goto C
	}
	aj = cX
ab:
	c5 = 497
	d = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if d == 0 {
		df = aj
		dg = c5
		goto ac
	}
	e0 = m.G23
	c6 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < c6 {
		goto bd
	}
	e1 = m.G23
	*(*int32)(unsafe.Add(a, uint32(e1))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	e2 = m.G23
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e2
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto ad
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto ad
	}
	e3 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	x = e3
ae:
	if x != 0 {
		goto be
	}
	y = 0
	z = d
	A = y
	B = y
	C = y
	D = y
	E = c5
	F = y
	G = y
	goto N
a4:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		ai = cK
		goto A
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	ai = cM
	goto A
a5:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bf
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cs, eK)
	a = m.M
	if eL == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ct = Fn6409(m, aJ)
	a = m.M
	if ct == 0 {
		goto Y
	}
	j = ct
	goto X
a6:
	eP = m.Env.PyObject_GetAttr(m, j, cu)
	a = m.M
	k = eP
	goto a7
a8:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eR = m.G22
	if eQ == eR {
		goto bg
	}
	cD = b + 36
	O = k
	cE = -2147483647
	v = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cF = Fn6392(m, O, cD, cE)
	a = m.M
	if v == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	if cF != 0 {
		ai = cF
		goto A
	}
	R = 0
	S = u
	T = cw
	U = f
	goto c
bg:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bi:
	cA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cA + 1
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	cD = b + 32
	O = aK
	cE = 2
	v = aL
	goto bh
ac:
	aQ = ai
	aR = df
	aS = u
	aT = dg
	aU = 0
	aV = f
	goto M
C:
	df = 0
	dg = 502
	goto ac
a9:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		aj = c2
		goto ab
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	aj = c4
	goto ab
ba:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bk
	}
	eV = m.G17
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cP, eW)
	a = m.M
	if eX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cQ = Fn6409(m, aM)
	a = m.M
	if cQ == 0 {
		goto C
	}
	l = cQ
	goto Z
bb:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cR {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cR + 1
bl:
	cS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cS {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cS + 1
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cV = b + 32
	w = aO
	cW = 2
	Q = aN
	goto bc
ad:
	if c8 == 0 {
		goto bn
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if e4 != 0 {
		e5 = Fn6414(m, e, d)
		a = m.M
		x = e5
		goto ae
	}
bn:
	e6 = Fn6415(m, e, d)
	a = m.M
	x = e6
	goto ae
be:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		q = x
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		q = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = x
	goto m
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, at, bh, aN, bi, aO, bj, aP, dT, dU, aQ, bk, aR int32
	var bl, au, dV, dW, dX, aS, dY, dZ, bm, aT, aU, bn, d0, bo, bp, aV int32
	var S, T, d1, d2, d3, d4, bq, d5, br, E, g, d6, bs, d7, d8, p int32
	var bt, d9, aW, ea, af, bu, bv, eb, ec, ed, bw, F, bx, by, bz, bA int32
	var bB, G, ee, aX, H, ef, bC, aY, av, bD, ag, bE, aZ, bF, eg, U int32
	var q, r, bG, eh, a0, ei, ah, bH, bI, ej, ek, el, bJ, h, em, bK int32
	var en, bL, eo, ep, V, eq, er, ai, aj, bM, bN, a1, a2, bO, bP, A int32
	var I, aw, ax, bQ, B, bR, bS, bT, bU, bV, bW, es, bX, et, bY, eu int32
	var ev, bZ, ay, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, ew, cf, a3, J, C, ex, cg, ey, ez, eA, eB, eC, a4, ch int32
	var a5, ci, eD, cj, a6, ck, eE, eF, a7, W, cl, d, cm, cn, eG, co int32
	var i, cp, n, cq, cr, cs, ct, ak, cu, cv, cw, cx, s, j, k, cy int32
	var cz, a8, eH, cA, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, az int32
	var cB, o, cC, e, eT, cD, eU, cE, eV, eW, c, X, a9, eX, cF, cG int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, aA, e9, ba, aB, cH int32
	var f, aC, fa, fb, fc, cI, fd, fe, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var bb, ff, l, aD, cR, cS, fg, cT, cU, cV, Y, bc, al, am, bd, cW int32
	var fh, cX, cY, cZ, fi, c0, c1, c2, c3, c4, c5, aE, fj, fk, an, c6 int32
	var c7, c8, c9, be, fl, fm, fn, da, db, dc, dd, de, aF, aG, bf, Z int32
	var aa, ab, ac, ad, df, K, L, N, O, P, Q, R, dg, aH, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, t, u, v, w int32
	var x, y, z, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, ao int32
	var ap, dH, ae, D, aI, dI, dJ, aJ, dK, dL, aq, aK, fo, fp, fq, aL int32
	var dM, dN, aM, dO, dP, dQ, ar, as int32
	var fr int64
	_, _ = dX, fq
	dR = m.G0
	b = dR - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fr = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	if l3 == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto f
	}
	if at == 0 {
		goto G
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto H
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 44722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21106
	dV = m.G13
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, au+104387, b)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto n
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dQ = m.G1
	Fn7247(m, dQ+44703, 186, dQ+2271)
	a = m.M
	ar = 0
	as = b
h:
	m.G0 = as + 112
	return ar
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dM {
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN
	if dN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 44722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 21106
	fo = m.G13
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aK+104387, b+32)
	a = m.M
	goto f
aj:
	aq = S + 2
	goto d
ak:
	aq = S + 3
	goto d
i:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[119])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bs == 0 {
		goto al
	}
	d7 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, g, br)
	a = m.M
	p = d7
am:
	if p != 0 {
		goto an
	}
	ao = b
	ap = 187
j:
	dH = m.G1
	Fn7247(m, dH+44703, ap, dH+2271)
	a = m.M
	ae = 0
	D = ao
I:
	aI = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if aI == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if aJ == 0 {
		ar = ae
		as = D
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dK {
		ar = ae
		as = D
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	if dL != 0 {
		ar = ae
		as = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ar = ae
	as = D
	goto h
J:
	bm = (2 - l2) & 3
	if bm == 0 {
		aV = l2
		goto ao
	}
	aT = l2
	aU = b + 64 + l2<<2
	bn = bm
ap:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d0 == 0 {
		aq = aT
		goto d
	}
	bo = aT + 1
	bp = bn + -1
	if bp != 0 {
		aT = bo
		aU = aU + 4
		bn = bp
		goto ap
	}
	aV = bo
ao:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = aV
	T = b + 64 + aV<<2
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d1 == 0 {
		aq = S
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d2 != 0 {
		goto ar
	}
	aq = S + 1
	goto d
ag:
	aS = 0
	dY = m.G1
	dZ = Fn7289(m, l3, bh, b+80, aS, b+64, l2, at, dY+44722, aS)
	a = m.M
	if dZ < aS {
		goto f
	}
	goto J
G:
	if l2 != 2 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	goto i
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = 0
	dT = m.G1
	dU = Fn7289(m, l3, bh, b+80, aP, b+64, l2, at, dT+44722, aP)
	a = m.M
	if dU < aP {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto H
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if d3 == 0 {
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if d4 == 0 {
		goto ak
	}
	bq = S + 4
	if bq != 2 {
		S = bq
		T = T + 16
		goto aq
	}
	goto i
al:
	d8 = m.Env.PyObject_GetAttr(m, g, br)
	a = m.M
	p = d8
	goto am
an:
	bt = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	aW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	ea = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aW, ea)
	a = m.M
	if af == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		F = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
	F = af
K:
	bx = m.Env.PyObject_IsInstance(m, p, F)
	a = m.M
	if bx == -1 {
		av = F
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if bx != 0 {
		goto k
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aX = ee
ax:
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	if H == 0 {
		goto ay
	}
	ef = m.G5
	if H != ef {
		goto az
	}
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bC != 0 {
		aX = bC
		goto ax
	}
	aY = 0
	U = aY
	q = aY
	r = aY
aA:
	bG = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[120])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	ei = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eh, a0, ei)
	a = m.M
	if ah == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		h = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	h = ah
O:
	em = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[119])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bL == 0 {
		goto aC
	}
	eo = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, bK)
	a = m.M
	V = eo
aD:
	if V == 0 {
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	er = m.G22
	if eq == er {
		goto aF
	}
	A = 0
	I = h
	aw = b + 84
	ax = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	bQ = 0
	B = Fn7242(m, I, aw, ax, bQ)
	a = m.M
	if A == bQ {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if B == 0 {
		goto a
	}
	es = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[119])))
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if bY == 0 {
		goto aG
	}
	eu = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, g, bX, B)
	a = m.M
	bZ = eu
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if bZ < 0 {
		goto aI
	}
	if 1073741823 < ay {
		goto R
	}
	b0 = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if r == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if U == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if q == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto k
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		ae = b7
		D = b
		goto I
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	ae = b9
	D = b
	goto I
b:
	if v == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if w == 0 {
		ao = b
		ap = u
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		ao = b
		ap = u
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		ao = b
		ap = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ao = b
	ap = u
	goto j
S:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	t = dn
	u = dp
	v = dq
	w = dr
	x = ds
	y = dt
	z = du
	goto b
l:
	dg = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = U
	if aH == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if r == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if q == 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dm
	if dm != 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dn = K
	do = q
	dp = L
	dq = N
	dr = O
	ds = P
	dt = Q
	du = R
	goto S
c:
	df = 0
	K = df
	L = Z
	N = aa
	O = df
	P = ab
	Q = ac
	R = ad
	goto l
A:
	bf = 0
	Z = cf
	aa = a3
	ab = bf
	ac = bf
	ad = bf
	goto c
T:
	eT = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[119])))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cE == 0 {
		goto aJ
	}
	eV = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, g, cD)
	a = m.M
	c = eV
aK:
	X = 191
	if c == 0 {
		Z = X
		aa = j
		ab = e
		ac = k
		ad = d
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G25
	if a9 != eX {
		goto aL
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF <= 1073741823 {
		goto aM
	}
	f = c
B:
	aC = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	cI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	fd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = fd + fe + 37
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = 25
	cM = 31
	cN = 2
	cO = 7
	cP = cK<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cK)>>(uint(cN)%32))&cO | (cI<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cI)>>(uint(cN)%32))&cO)
	cQ = 4
	if cP < cQ {
		goto aN
	}
	bb = cQ
aO:
	ff = *(*int32)(unsafe.Add(a, uint32(aC+549344+bb<<2)))
	l = m.Env.PyUnicode_New(m, cJ, ff)
	a = m.M
	if l == 0 {
		aF = f
		aG = e
		goto C
	}
	aD = bb >> 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cR&32 == 0 {
		goto aP
	}
	if cR&64 != 0 {
		goto aQ
	}
	cS = 28
aR:
	cT = l + cS
aS:
	cU = int32(base.Ui32(int32(2147483647)) >> (uint(aD) % 32))
	if cU < cJ {
		goto U
	}
	cV = 0
	Y = cV
	bc = cV
aT:
	al = *(*int32)(unsafe.Add(a, uint32(b+80+bc)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am == 0 {
		c0 = Y
		goto aU
	}
	if cU-am < Y {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if bd&32 == 0 {
		goto aV
	}
	if bd&64 != 0 {
		goto aW
	}
	cW = 28
aX:
	cX = al + cW
aY:
	if int32(uint32(bd)>>2)&7 != int32(1)<<(uint(aD)%32) {
		goto aZ
	}
	cY = am << (uint(aD) % 32)
	if cY == 0 {
		goto D
	}
	base.MemoryCopy(m, int32(int64(cT)+int64(Y<<(uint(aD)%32))), cX, cY)
D:
	c0 = am + Y
aU:
	c1 = bc + 4
	if c1 != 20 {
		Y = c0
		bc = c1
		goto aT
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto W
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	fj = m.G26
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	an = Fn7242(m, fk, b+76, -2147483647, aE)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if an == 0 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	Fn7301(m, an)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	be = 0
	if c9 != 0 {
		Z = X
		aa = j
		ab = be
		ac = k
		ad = d
		goto c
	}
	dc = be
	dd = be
	de = an
a0:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	aF = dc
	aG = dd
C:
	K = 0
	L = X
	N = j
	O = aF
	P = aG
	Q = k
	R = d
	goto l
a1:
	cB = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	o = 0
	cC = 187
	if cB != 0 {
		t = o
		u = cC
		v = av
		w = o
		x = o
		y = o
		z = o
		goto b
	}
	dn = o
	do = p
	dp = cC
	dq = av
	dr = o
	ds = o
	dt = o
	du = o
	goto S
a:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ew = m.G26
	cf = 189
	a3 = 0
	if ce == a3 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ew)))
	if J == C {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	if cg&67108864 == 0 {
		goto a2
	}
	ey = Fn7314(m, J, C)
	a = m.M
	a7 = ey
Y:
	W = 0
	if a7 == W {
		K = W
		L = cf
		N = a3
		O = W
		P = W
		Q = W
		R = W
		goto l
	}
E:
	cl = m.G1
	Fn7247(m, cl+44703, 189, cl+2271)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cm
	if d != 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	eG = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	s = eG
	j = cm
	k = co
e:
	if s == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eH = m.G25
	if a8 != eH {
		goto a4
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
a5:
	e = E
	goto T
Z:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto a
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto a
	}
	cd = h
	goto Z
aI:
	if 1073741823 < ay {
		goto a
	}
	ca = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca == 0 {
		cd = B
		goto Z
	}
	goto a
az:
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	eg = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	U = H
	q = eg
	r = aZ
	goto aA
L:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD <= 1073741823 {
		goto a1
	}
	ag = 0
	t = ag
	u = 187
	v = av
	w = ag
	x = ag
	y = ag
	z = ag
	goto b
aw:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a8
	}
	eb = m.G17
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bv, ec)
	a = m.M
	if ed == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bw = Fn7249(m, aW)
	a = m.M
	if bw != 0 {
		F = bw
		goto K
	}
a9:
	av = 0
	goto L
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto ba
	}
	ej = m.G17
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bI, ek)
	a = m.M
	if el == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bJ = Fn7249(m, a0)
	a = m.M
	if bJ == 0 {
		goto a
	}
	h = bJ
	goto O
aC:
	ep = m.Env.PyObject_GetAttr(m, g, bK)
	a = m.M
	V = ep
	goto aD
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
bb:
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
bc:
	a1 = 2
	a2 = b + 80
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aj
	I = ai
	aw = a2
	ax = a1
	goto p
aG:
	ev = m.Env.PyObject_SetAttr(m, g, bX, B)
	a = m.M
	bZ = ev
	goto aH
a2:
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto m
	}
	if -1 < cg {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if eB&1073741824 == 0 {
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eC&64 == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a4 == 0 {
		goto bd
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ch < 1 {
		goto A
	}
	a5 = a4 + 16
	ci = ch
be:
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eD == C {
		goto E
	}
	cj = ci + -1
	if cj == 0 {
		goto A
	}
	a5 = a5 + 4
	ci = cj
	goto be
m:
	eF = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	a7 = eF
	goto Y
bd:
	a6 = J
bf:
	if a6 == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ck != C {
		a6 = ck
		goto bf
	}
	goto E
bg:
	eE = m.G19
	a7 = base.B2i32(C == eE)
	goto Y
a3:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
bh:
	n = m.Env.PyException_GetTraceback(m, d)
	a = m.M
	if n == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cq + 1
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cr + 1
bi:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cs + 1
bj:
	ct = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = d
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if n == 0 {
		s = ak
		j = i
		k = 0
		goto e
	}
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		s = ak
		j = i
		k = n
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		s = ak
		j = i
		k = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = ak
	j = i
	k = n
	goto e
ab:
	if n != 0 {
		goto bk
	}
	s = ak
	j = i
	k = 0
	goto e
a4:
	eI = m.G24
	if a8 != eI {
		goto bl
	}
	eJ = m.G24
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	az = eL
ac:
	if az != 0 {
		e = az
		goto T
	}
	Z = 191
	aa = j
	ab = 0
	ac = k
	ad = d
	goto c
bl:
	eM = m.G23
	if a8 == eM {
		eN = m.G23
		eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
		eP = m.T0[eO].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		az = eP
		goto ac
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[125])))
	eS = m.Env.PyObject_Format(m, E, eR)
	a = m.M
	az = eS
	goto ac
aJ:
	eW = m.Env.PyObject_GetAttr(m, g, cD)
	a = m.M
	c = eW
	goto aK
ad:
	if 1073741823 < ba {
		f = aB
		goto B
	}
	cH = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		f = aB
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aB
	goto B
aL:
	eY = m.G24
	if a9 != eY {
		goto bm
	}
	eZ = m.G24
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+44))
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = e1
ae:
	if aA != 0 {
		goto bn
	}
	K = c
	L = X
	N = j
	O = 0
	P = e
	Q = k
	R = d
	goto l
aM:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	ba = cG
	aB = c
	goto ad
bm:
	e2 = m.G23
	if a9 == e2 {
		e3 = m.G23
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
		e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = e5
		goto ae
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[125])))
	e8 = m.Env.PyObject_Format(m, c, e7)
	a = m.M
	aA = e8
	goto ae
bn:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = e9
	aB = aA
	goto ad
aN:
	bb = cP
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cT = fg
	goto aS
aQ:
	cS = 20
	goto aR
af:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		aF = f
		aG = e
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		aF = f
		aG = e
		goto C
	}
	dc = f
	dd = e
	de = l
	goto a0
U:
	fl = m.G1
	fm = m.G36
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+43593)
	a = m.M
	goto af
aV:
	fh = *(*int32)(unsafe.Add(a, uint32(al)+28))
	cX = fh
	goto aY
aW:
	cW = 20
	goto aX
aZ:
	cZ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, l, Y, al, cZ, am)
	a = m.M
	if fi < cZ {
		goto af
	}
	goto D
	goto D
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, dF, b, bd, ab, be, aB, bf, aC, bg, aD, bh, aE, dG, dH, aF int32
	var bi, aG, bj, aH, bk, ac, dI, dJ, dK, aI, dL, dM, bl, bm, aJ, aK int32
	var dN, aL, aM, C, D, dO, dP, dQ, dR, bn, h, f, bo, ad, dS, bp int32
	var dT, bq, dU, dV, q, dW, dX, dY, dZ, br, bs, bt, bu, bv, aN, d0 int32
	var bw, d1, bx, d2, d3, E, by, aO, d4, d, bz, bA, aP, aQ, bB, aR int32
	var d5, d6, bC, d7, bD, d8, d9, s, ea, bE, eb, bF, ec, ed, r, ae int32
	var bG, bH, bI, ee, ef, eg, bJ, c, bK, aS, bL, bM, bN, eh, ei, ej int32
	var ek, bO, bP, bQ, bR, el, bS, em, bT, en, eo, v, ep, w, bU, eq int32
	var er, g, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, es, et, b5, b6 int32
	var af, b7, eu, b8, aT, b9, ca, O, ev, ew, ex, ey, cb, cc, cd, ez int32
	var eA, eB, ag, ce, aU, cf, aV, cg, ch, P, Q, ci, cj, o, ck, cl int32
	var eC, aW, u, R, cm, eD, eE, cn, co, cp, cq, cr, e, p, cs, ct int32
	var eF, eG, eH, eI, cu, cv, eJ, eK, t, x, cw, eL, eM, cx, eN, cy int32
	var eO, eP, F, cz, eQ, eR, aX, aY, cA, cB, cC, cD, cE, aZ, cF, S int32
	var T, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, eS int32
	var cU, cV, eT, eU, eV, ah, cW, ai, aj, ak, G, al, am, an, cX, cY int32
	var y, z, A, B, cZ, c0, c1, c2, c3, a0, a1, a2, a3, a4, a5, U int32
	var c4, c5, ao, ap, aq, ar, as, c6, c7, a6, a7, a8, a9, ba, bb, c8 int32
	var c9, da, V, W, X, H, eW, I, db, eX, eY, at, dc, dd, de, df int32
	var dg, dh, di, i, j, k, l, n, dj, J, K, L, Y, N, dk, dl int32
	var dm, dn, do, dp, dq, dr, au, ds, dt, av, du, dv, aw, dw, dx, Z int32
	var ax, eZ, e0, e1, ay, dy, dz, az, dA, dB, aA, dC, dD, dE, aa int32
	var e2, e3 int64
	_, _, _, _, _ = dK, ey, eB, eV, e1
	bc = 0
	dF = m.G0
	b = dF - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bd = m.G1
	e2 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	if l3 == bc {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 21132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 21106
	dI = m.G13
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+104387, b+48)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	dE = m.G1
	Fn7346(m, dE+21108, 455, dE+1454)
	a = m.M
	aa = 0
f:
	m.G0 = b + 160
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 21132
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 21106
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, ax+104387, b+80)
	a = m.M
	goto d
ah:
	Z = D + 2
	goto b
ai:
	Z = D + 3
	goto b
aj:
	Z = l2 + aK
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dS = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[128])))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bq == 0 {
		goto al
	}
	dU = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	q = dU
am:
	if q != 0 {
		goto an
	}
	aP = 0
	aQ = 456
x:
	bB = 0
	i = bB
	j = bB
	k = aP
	l = f
	n = aQ
a:
	dj = m.G1
	Fn7346(m, dj+21108, n, dj+1454)
	a = m.M
	J = i
	K = j
	L = k
	Y = l
	N = 0
y:
	if K == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if J == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		aa = N
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		aa = N
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		aa = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = N
	goto f
A:
	bl = 3
	bm = l2 & bl
	if bm == bl {
		aM = l2
		goto ao
	}
	aJ = b + 112 + l2<<2
	aK = 0
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dN == 0 {
		goto aj
	}
	aL = aK + 1
	if bm^aL != 3 {
		aJ = aJ + 4
		aK = aL
		goto ap
	}
	aM = l2 + aL
ao:
	if uint32(l2) < 3 {
		goto g
	}
	C = b + 112 + aM<<2
	D = aM
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if dO == 0 {
		Z = D
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dP != 0 {
		goto ar
	}
	Z = D + 1
	goto b
ae:
	aI = 0
	dL = m.G1
	dM = Fn7464(m, l3, be, b+128, aI, b+112, l2, ab, dL+21132, aI)
	a = m.M
	if dM < aI {
		goto d
	}
	goto A
u:
	if l2 != 3 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = 0
	dG = m.G1
	dH = Fn7464(m, l3, be, b+128, aE, b+112, l2, ab, dG+21132, aE)
	a = m.M
	if dH < aE {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	goto v
af:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	goto w
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dQ == 0 {
		goto ah
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dR == 0 {
		goto ai
	}
	bn = D + 4
	if bn != 3 {
		C = C + 16
		D = bn
		goto aq
	}
	goto g
al:
	dV = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	q = dV
	goto am
p:
	eW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[129])))
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = db + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	at = m.Env.PyObject_VectorcallMethod(m, eY, b+128, int32(-2147483644), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if at != 0 {
		goto az
	}
	i = V
	j = W
	k = X
	l = H
	n = 465
	goto a
C:
	i = 0
	j = d
	k = c9
	l = f
	n = da
	goto a
D:
	c9 = c8
	da = 459
	goto C
q:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	i = a7
	j = a8
	k = a9
	l = ba
	n = bb
	goto a
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c6 <= 1073741823 {
		goto aA
	}
	i = ap
	j = d
	k = aq
	l = ar
	n = as
	goto a
F:
	if U == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if a1 != 0 {
		ao = a1
		ap = a2
		aq = a3
		ar = a4
		as = a5
		goto E
	}
	i = a2
	j = d
	k = a3
	l = a4
	n = a5
	goto a
aB:
	c3 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	a0 = 0
	if c3 == a0 {
		a6 = y
		a7 = z
		a8 = A
		a9 = a0
		ba = f
		bb = B
		goto q
	}
	i = z
	j = A
	k = a0
	l = f
	n = B
	goto a
G:
	i = c0
	j = c1
	k = 0
	l = f
	n = c2
	goto a
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if cZ <= 1073741823 {
		goto aB
	}
	c0 = z
	c1 = A
	c2 = B
	goto G
aC:
	aR = 0
	d5 = m.Env.PyDict_Pop(m, d, ad, aR)
	a = m.M
	if d5 != -1 {
		goto aD
	}
	c9 = aR
	da = 458
	goto C
an:
	dW = m.G12
	if q == dW {
		goto H
	}
	dX = m.G11
	if q == dX {
		goto H
	}
	dY = m.G5
	if q != dY {
		goto aE
	}
H:
	dZ = m.G12
	bt = base.B2i32(q == dZ)
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if bt != 0 {
		goto aG
	}
	aN = 0
	V = aN
	W = aN
	X = aN
	H = f
	goto p
aE:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if br <= bs {
		bt = bs
		goto aF
	}
	y = q
	z = 0
	A = br
	B = 456
	goto c
aG:
	d0 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[131])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bx == 0 {
		goto aH
	}
	d2 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	E = d2
aI:
	by = 457
	if E != 0 {
		goto aJ
	}
	aP = 0
	aQ = by
	goto x
aH:
	d3 = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	E = d3
	goto aI
aJ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	d4 = m.G10
	d = Fn7343(m, d4, b+132, -2147483647, aO)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if d != 0 {
		goto aC
	}
	aP = aO
	aQ = by
	goto x
aD:
	d6 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[132])))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bD == 0 {
		goto aK
	}
	d8 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, h, bC)
	a = m.M
	s = d8
aL:
	if s == 0 {
		c8 = aR
		goto D
	}
	ea = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[133])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bF == 0 {
		goto aM
	}
	ec = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, s, bE)
	a = m.M
	r = ec
aN:
	if r != 0 {
		goto aO
	}
	ae = 0
	ai = ae
	aj = f
	ak = 459
	G = s
	al = ae
	am = ae
	an = ae
s:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	a1 = am
	a2 = ai
	a3 = an
	a4 = aj
	a5 = ak
	U = al
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, h, bC)
	a = m.M
	s = d9
	goto aL
aM:
	ed = m.Env.PyObject_GetAttr(m, s, bE)
	a = m.M
	r = ed
	goto aN
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bI + 1
aP:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bJ = 0
	c = m.Env.PyObject_VectorcallMethod(m, eg, b+128, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto t
	}
	aS = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		bM = aS
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL
aQ:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		c8 = bJ
		goto D
	}
	eh = m.G12
	if c == eh {
		goto M
	}
	ei = m.G11
	if c == ei {
		goto M
	}
	ej = m.G5
	if c != ej {
		goto aR
	}
M:
	ek = m.G12
	bQ = base.B2i32(c == ek)
aS:
	if bQ != 0 {
		goto aT
	}
	V = c
	W = d
	X = 0
	H = f
	goto p
aR:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto aS
	}
	i = c
	j = d
	k = bO
	l = f
	n = 460
	goto a
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aU:
	el = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[135])))
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bT == 0 {
		goto aV
	}
	en = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, h, bS)
	a = m.M
	v = en
aW:
	if v != 0 {
		goto aX
	}
	ao = c
	ap = c
	aq = 0
	ar = f
	as = 461
	goto E
aV:
	eo = m.Env.PyObject_GetAttr(m, h, bS)
	a = m.M
	v = eo
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ep = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[136])))
	if w != 0 {
		goto aY
	}
	b2 = c
	b3 = v
aZ:
	a1 = b2
	a2 = c
	a3 = 0
	a4 = f
	a5 = 461
	U = b3
	goto F
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G32
	if b4 == es {
		goto a1
	}
	et = m.G37
	if b4 != et {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 != 2 {
		O = b5
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		b8 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = eu
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b9 <= 1073741823 {
		aV = aT
		cg = af
		ch = b9
		goto O
	}
	P = aT
	Q = af
P:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		e = P
		p = Q
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj == 0 {
		cp = g
		cq = P
		cr = Q
		goto Q
	}
	e = P
	p = Q
h:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	eF = m.G12
	if e == eF {
		goto S
	}
	eG = m.G11
	if e == eG {
		goto S
	}
	eH = m.G5
	if e != eH {
		goto a4
	}
S:
	eI = m.G12
	cv = base.B2i32(e == eI)
a5:
	if cv != 0 {
		goto a6
	}
	V = c
	W = d
	X = e
	H = p
	goto p
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bU + 1
a7:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[137])))
	g = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483645), w)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if g != 0 {
		goto a0
	}
	b1 = 0
	b2 = b1
	b3 = b1
	goto aZ
W:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	eS = Fn7497(m)
	a = m.M
	if eS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cU = m.G1
	if u != 0 {
		goto a9
	}
	cV = 21106
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cU + cV
	eT = m.G26
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, cU+41674, b+32)
	a = m.M
a8:
	ah = 0
	cW = 461
	if u == ah {
		c0 = c
		c1 = d
		c2 = cW
		goto G
	}
	ai = c
	aj = f
	ak = cW
	G = u
	al = ah
	am = ah
	an = ah
	goto s
Q:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	e = cq
	p = cr
	goto h
a2:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bb
	}
	y = g
	z = c
	A = d
	B = 461
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(aV))) = ch + 1
	P = aV
	Q = cg
	goto P
bc:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce + 1
bd:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cf {
		P = aU
		Q = ag
		goto P
	}
	aV = aU
	cg = ag
	ch = cf
	goto O
N:
	if O < 3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ev = m.G1
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+104471, b)
	a = m.M
	y = g
	z = c
	A = d
	B = 461
	goto c
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ca == 2 {
		goto bc
	}
	O = ca
	goto N
be:
	cb = 461
	if O < 0 {
		y = g
		z = c
		A = d
		B = cb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cc = m.G1
	if O == 1 {
		goto bf
	}
	cd = 21106
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	ez = m.G26
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, cc+41674, b+16)
	a = m.M
	y = g
	z = c
	A = d
	B = cb
	goto c
bf:
	cd = 104795
	goto bg
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	u = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if u == 0 {
		cR = 0
		goto W
	}
	R = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if R == 0 {
		cR = 1
		goto W
	}
	cm = 0
	eD = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eE = Fn7500(m, eD, 2)
	a = m.M
	if !(cm <= eE) {
		ai = c
		aj = f
		ak = 461
		G = u
		al = R
		am = o
		an = cm
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cn <= 1073741823) {
		e = R
		p = u
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		e = R
		p = u
		goto h
	}
	cp = o
	cq = R
	cr = u
	goto Q
a4:
	cu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cu {
		cv = cu
		goto a5
	}
	i = c
	j = d
	k = e
	l = p
	n = 462
	goto a
a6:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[138])))
	t = Fn7335(m, eK)
	a = m.M
	if t == 0 {
		i = c
		j = d
		k = e
		l = p
		n = 463
		goto a
	}
	x = m.Env.PyList_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto bh
	}
	cz = 0
bi:
	ai = c
	aj = p
	ak = 463
	G = t
	al = 0
	am = cz
	an = e
	goto s
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eR = m.G22
	if eQ == eR {
		goto bk
	}
	cE = b + 132
	aZ = 0
	cF = -2147483646
	S = t
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	T = Fn7343(m, S, cE, cF, 0)
	a = m.M
	Fn7317(m, aZ)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	cM = 463
	if T == 0 {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cN = 0
	Fn7383(m, T, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	cQ = 463
	if cP == 0 {
		a6 = T
		a7 = c
		a8 = d
		a9 = e
		ba = p
		bb = cQ
		goto q
	}
	i = c
	j = d
	k = e
	l = p
	n = cQ
	goto a
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(eL))) = e
	eM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[135])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cy == 0 {
		goto bn
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, h, cx)
	a = m.M
	F = eO
bo:
	if F != 0 {
		goto bj
	}
	cz = x
	goto bi
bn:
	eP = m.Env.PyObject_GetAttr(m, h, cx)
	a = m.M
	F = eP
	goto bo
bk:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
bp:
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cB + 1
bq:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cE = b + 128
	aZ = aY
	cF = 3
	S = aX
	goto bl
a9:
	cV = 104795
	goto ba
aA:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		i = ap
		j = d
		k = aq
		l = ar
		n = as
		goto a
	}
	a6 = ao
	a7 = ap
	a8 = d
	a9 = aq
	ba = ar
	bb = as
	goto q
az:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ad:
	dg = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if !(dh <= 1073741823) {
		J = V
		K = W
		L = X
		Y = H
		N = dg
		goto y
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	J = V
	K = W
	L = X
	Y = H
	N = di
	goto y
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bx, d0, ai, by, aV, bz, aW, bA, aX, d1, d2, aY, bB, aZ int32
	var bC, aj, d3, d4, d5, a0, d6, d7, bD, a1, a2, bE, d8, bF, bG, a3 int32
	var N, O, d9, ea, eb, ec, bH, ed, bI, ee, P, ef, bJ, eg, eh, g int32
	var bK, ei, a4, bL, bM, bN, bO, ej, a5, ek, T, bP, bQ, el, em, en int32
	var bR, r, eo, bS, ep, bT, eq, er, s, ak, bU, bV, es, et, eu, bW int32
	var bX, bY, bZ, a6, b0, ev, b1, b2, d, b3, c, b4, b5, ew, ex, b6 int32
	var b7, b8, al, ey, b9, U, a7, e, am, a8, ca, j, i, n, ez, eA int32
	var cb, eB, a9, cc, ba, cd, ce, bb, bc, cf, cg, eC, eD, eE, bd, ch int32
	var ci, cj, h, V, ck, cl, cm, eF, be, eG, W, cn, co, eH, eI, eJ int32
	var cp, t, eK, eL, bf, bg, cq, cr, cs, ct, X, cu, Q, cv, o, cw int32
	var cx, cy, cz, cA, R, cB, cC, eM, eN, f, cD, bh, cE, cF, cG, cH int32
	var cI, cJ, cK, eO, eP, p, cL, cM, eQ, eR, eS, eT, cN, cO, cP, cQ int32
	var cR, eU, bi, eV, Y, cS, cT, eW, eX, eY, cU, q, eZ, cV, e0, cW int32
	var e1, e2, E, bj, e3, e4, bk, bl, cX, cY, cZ, c0, c1, S, F, c2 int32
	var e5, G, c3, k, c4, c5, c6, c7, c8, c9, da, db, e6, an, e7, ao int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, bm, H, dc, dd, de, fh, fi int32
	var fj, ap, df, dg, dh, aq, bn, fk, fl, fm, di, dj, fn, fo, fp, l int32
	var dk, dl, dm, dn, ar, as, Z, at, au, av, aw, do, dp, dq, dr, ds int32
	var dt, du, dv, bo, bp, bq, br, bs, bt, bu, dw, bv, bw, dx, u, v int32
	var w, D, x, y, z, A, B, dy, dz, dA, dB, dC, dD, dE, dF, aa int32
	var ab, ac, ad, ae, ax, ay, az, dG, aA, aB, aC, aD, aE, dH, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, dI, dJ, I, C, J, K, L int32
	var dK, dL, dM, dN, dO, dP, aQ, dQ, dR, aR, dS, dT, af, aS, fq, fr int32
	var fs, aT, dU, dV, aU, dW, dX, dY, ag, ah int32
	var ft int64
	_, _ = d5, fs
	dZ = m.G0
	b = dZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	ft = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	if l3 == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto E
	}
	by = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto F
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 19415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 21106
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+104387, b)
	a = m.M
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
l:
	dY = m.G1
	Fn7795(m, dY+19372, 213, dY+1337)
	a = m.M
	ag = b
	ah = 0
f:
	m.G0 = ag + 96
	return ah
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 19415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 21106
	fq = m.G13
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aS+104387, b+32)
	a = m.M
	goto d
an:
	af = N + 2
	goto b
ao:
	af = N + 3
	goto b
g:
	ed = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[141])))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bJ == 0 {
		goto ap
	}
	eg = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, P, bI)
	a = m.M
	g = eg
aq:
	if g != 0 {
		goto ar
	}
	bK = 0
	ax = bK
	ay = 214
	az = bK
m:
	dG = 0
	aA = dG
	aB = dG
	aC = ax
	aD = ay
	aE = az
n:
	dH = m.G1
	Fn7795(m, dH+19372, aD, dH+1337)
	a = m.M
	aF = aA
	aG = aB
	aH = aC
	aI = 0
	aJ = aE
G:
	if aH == 0 {
		I = aF
		C = b
		J = aG
		K = aI
		L = aJ
		goto o
	}
	aK = aF
	aL = b
	aM = aG
	aN = aH
	aO = aI
	aP = aJ
as:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dI {
		I = aK
		C = aL
		J = aM
		K = aO
		L = aP
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dJ
	if dJ != 0 {
		I = aK
		C = aL
		J = aM
		K = aO
		L = aP
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	I = aK
	C = aL
	J = aM
	K = aO
	L = aP
o:
	if L == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if J == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if aQ == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if aR == 0 {
		ag = C
		ah = K
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		ag = C
		ah = K
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		ag = C
		ah = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ag = C
	ah = K
	goto f
H:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto at
	}
	a1 = l2
	a2 = b + 56 + l2<<2
	bE = bD
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if d8 == 0 {
		af = a1
		goto b
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto au
	}
	a3 = bF
at:
	if uint32(l2+1) < 3 {
		goto g
	}
	N = a3
	O = b + 56 + a3<<2
av:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if d9 == 0 {
		af = N
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ea != 0 {
		goto aw
	}
	af = N + 1
	goto b
ak:
	a0 = 0
	d6 = m.G1
	d7 = Fn7900(m, l3, by, b+64, a0, b+56, l2, ai, d6+19415, a0)
	a = m.M
	if d7 < a0 {
		goto d
	}
	goto H
E:
	if l2 != 2 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	goto g
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = 0
	d1 = m.G1
	d2 = Fn7900(m, l3, by, b+64, aX, b+56, l2, ai, d1+19415, aX)
	a = m.M
	if d2 < aX {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto F
aw:
	eb = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if eb == 0 {
		goto an
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if ec == 0 {
		goto ao
	}
	bH = N + 4
	if bH != 2 {
		N = bH
		O = O + 16
		goto av
	}
	goto g
ap:
	eh = m.Env.PyObject_GetAttr(m, P, bI)
	a = m.M
	g = eh
	goto aq
ar:
	ei = m.G5
	if g != ei {
		goto aB
	}
	a4 = 0
	bL = m.G5
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == a4 {
		goto aC
	}
	bN = 0
	aK = bN
	aL = b
	aM = bN
	aN = bL
	aO = bM
	aP = a4
	goto as
aB:
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[142])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[143])))
	ek = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ej, a5, ek)
	a = m.M
	if T == 0 {
		goto aD
	}
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		r = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bP + 1
	r = T
I:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[144])))
	ep = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto aE
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, r, bS)
	a = m.M
	s = eq
aF:
	if s != 0 {
		goto aG
	}
	ak = 0
	ar = ak
	as = ak
	Z = r
	at = ak
	au = g
	av = 218
	aw = ak
J:
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < do {
		goto K
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp
	if dp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	if at == 0 {
		aa = ar
		ab = as
		ac = au
		ad = av
		ae = aw
		goto h
	}
	dq = ar
	dr = as
	ds = at
	dt = au
	du = av
	dv = aw
aH:
	bo = dq
	bp = dr
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = 0
L:
	dw = 0
	u = bo
	v = bp
	w = dw
	D = bq
	x = br
	y = bs
	z = bt
	A = bu
	B = dw
c:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto M
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if w == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if B == 0 {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aa = u
	ab = v
	ac = x
	ad = y
	ae = z
h:
	aA = ab
	aB = aa
	aC = ac
	aD = ad
	aE = ae
	goto n
aC:
	ax = bL
	ay = 216
	az = a4
	goto m
N:
	ax = g
	ay = 218
	az = 0
	goto m
aD:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aI
	}
	el = m.G17
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bR = Fn7798(m, a5)
	a = m.M
	if bR == 0 {
		goto N
	}
	r = bR
	goto I
aE:
	er = m.Env.PyObject_GetAttr(m, r, bS)
	a = m.M
	s = er
	goto aF
v:
	dx = 0
	u = i
	v = h
	w = dx
	D = e
	x = d
	y = bv
	z = c
	A = bw
	B = dx
	goto c
O:
	bv = 223
	bw = 0
	goto v
P:
	bo = f
	bp = h
	bq = e
	br = d
	bs = 226
	bt = c
	bu = R
	goto L
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es)+87)))
	if et&16 != 0 {
		goto aJ
	}
	eu = m.Env.PyObject_IsInstance(m, g, s)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if eu != 0 {
		goto i
	}
	d = g
aK:
	b3 = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aL
	}
	b4 = 0
	aA = b3
	aB = b4
	aC = d
	aD = 221
	aE = b4
	goto n
i:
	a6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto aM
	}
	ax = g
	ay = 219
	az = 0
	goto m
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto i
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aN:
	ev = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(ev))) = g
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	d = a6
	goto aK
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G37
	if b5 == ew {
		goto aO
	}
	ex = m.G32
	if b5 != ex {
		goto aP
	}
aO:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		a7 = b6
		e = d
		am = b6
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
	b8 = 0
	a7 = b8
	e = d
	am = b8
T:
	a8 = b + 68
	ca = 0
	j = ca
	i = ca
	n = a7
j:
	if am != 0 {
		goto aQ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G37
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != eA {
		goto aR
	}
	if cb <= n {
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(eB+n<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cc < 1073741824 {
		ce = cc
		bb = a9
		goto U
	}
	bc = a9
V:
	h = bc
	V = n + 1
aS:
	if j == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cm = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[142])))
	be = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[145])))
	eG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eF, be, eG)
	a = m.M
	if W == 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		t = W
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cn + 1
	t = W
W:
	eK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eL = m.G22
	if eK == eL {
		goto aU
	}
	X = t
	cu = -2147483647
	Q = 0
	cv = a8
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	o = Fn7783(m, X, cv, cu)
	a = m.M
	if Q == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cA = 223
	R = 0
	if o == R {
		bv = cA
		bw = R
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + 1
aW:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	f = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483647), cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto y
	}
	bh = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		cF = bh
		goto aX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE
aX:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if f == 0 {
		bv = cA
		bw = R
		goto v
	}
	if i == 0 {
		goto z
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ + 1
aY:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483647), cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if p != 0 {
		goto aZ
	}
	bo = f
	bp = h
	bq = e
	br = d
	bs = 224
	bt = c
	bu = R
	goto L
aP:
	al = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if al == 0 {
		aA = b3
		aB = 0
		aC = d
		aD = 222
		aE = c
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ey)+112))
	if b9 != 0 {
		a7 = -1
		e = al
		am = b9
		goto T
	}
	U = 0
	u = U
	v = U
	w = U
	D = al
	x = d
	y = 222
	z = c
	A = U
	B = U
	goto c
a0:
	ar = f
	as = h
	Z = k
	at = e
	au = d
	av = 225
	aw = c
	goto J
k:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj <= 1073741823 {
		goto a1
	}
	aF = j
	aG = i
	aH = d
	aI = c
	aJ = c
	goto G
aQ:
	cf = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cf != 0 {
		h = cf
		V = n
		goto aS
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto k
	}
	eC = m.G27
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn7819(m, cg, eD)
	a = m.M
	if eE != 0 {
		goto a2
	}
	bd = 0
	u = i
	v = j
	w = bd
	D = e
	x = d
	y = 222
	z = c
	A = bd
	B = bd
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ce + 1
	bc = bb
	goto V
aR:
	if cb <= n {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		bc = ba
		goto V
	}
	ce = cd
	bb = ba
	goto U
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	aF = j
	aG = i
	aH = d
	aI = c
	aJ = c
	goto G
aT:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto a3
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, co, eI)
	a = m.M
	if eJ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cp = Fn7798(m, be)
	a = m.M
	if cp == 0 {
		goto O
	}
	t = cp
	goto W
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cr + 1
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	X = bf
	cu = 2
	Q = bg
	cv = b + 64
	goto aV
aZ:
	eQ = m.G12
	if p == eQ {
		goto ab
	}
	eR = m.G11
	if p == eR {
		goto ab
	}
	eS = m.G5
	if p != eS {
		goto a6
	}
ab:
	eT = m.G12
	cO = base.B2i32(p == eT)
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if cO == 0 {
		j = h
		i = f
		n = V
		goto j
	}
	cR = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[142])))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[148])))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eU, bi, eV)
	a = m.M
	if Y == 0 {
		goto a8
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		q = Y
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS + 1
	q = Y
ad:
	eZ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[149])))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cW == 0 {
		goto a9
	}
	e1 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, P, cV)
	a = m.M
	E = e1
ba:
	bj = 226
	if E != 0 {
		goto bb
	}
	u = f
	v = h
	w = q
	D = e
	x = d
	y = bj
	z = c
	A = R
	B = 0
	goto c
a6:
	cN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto a7
	}
	ar = f
	as = h
	Z = p
	at = e
	au = d
	av = 224
	aw = c
	goto J
a8:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bc
	}
	eW = m.G17
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cT, eX)
	a = m.M
	if eY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cU = Fn7798(m, bi)
	a = m.M
	if cU == 0 {
		goto P
	}
	q = cU
	goto ad
a9:
	e2 = m.Env.PyObject_GetAttr(m, P, cV)
	a = m.M
	E = e2
	goto ba
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e4 = m.G22
	if e3 == e4 {
		goto bd
	}
	c1 = -2147483647
	S = q
	F = 0
	c2 = b + 64 | 4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	e5 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[150])))
	if G == 0 {
		u = f
		v = h
		w = S
		D = e
		x = d
		y = bj
		z = c
		A = F
		B = E
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c3 + 1
bf:
	k = m.Env.PyObject_Vectorcall(m, S, c2, c1, G)
	a = m.M
	if F == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if k == 0 {
		dq = f
		dr = h
		ds = e
		dt = d
		du = bj
		dv = c
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	e6 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[151])))
	if an == 0 {
		goto bg
	}
	e7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[152])))
	switch ao + -128 {
	case 0:
		goto bh
	case 1:
		bm = ao
		goto B
	case 2:
		goto bi
	default:
	}
	if ao != 8 {
		bm = ao
		goto B
	}
	e8 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	l = e8
a:
	if l == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		j = h
		i = f
		n = V
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		j = h
		i = f
		n = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = h
	i = f
	n = V
	goto j
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bj:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	c1 = 2
	S = bk
	F = bl
	c2 = b + 64
	goto be
C:
	goto a0
bh:
	fp = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, b+92, 1)
	a = m.M
	l = fp
	goto a
D:
	dh = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[154])))
	if bn != fk {
		goto bl
	}
	di = 24
bm:
	dj = *(*int32)(unsafe.Add(a, uint32(aq+di)))
	if dj == 0 {
		goto aj
	}
	fn = m.T0[dj].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, a8, -2147483646, 0)
	a = m.M
	l = fn
	goto a
B:
	if bm&1 == 0 {
		goto D
	}
	H = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if H == 0 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = k
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[151])))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[152]))))
	if fh&2 == 0 {
		goto bo
	}
	fi = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, c, H, 0)
	a = m.M
	ap = fi
bp:
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		l = ap
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		l = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = ap
	goto a
bg:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[153])))
	if fb != 0 {
		goto D
	}
	fc = Fn7936(m)
	a = m.M
	if fc < 0 {
		goto C
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[151])))
	if fe == 0 {
		goto D
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[152])))
	bm = fg
	goto B
bi:
	e9 = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b+92, 1, 0)
	a = m.M
	l = e9
	goto a
bo:
	fj = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	ap = fj
	goto bp
aj:
	fo = m.Env.PyObject_VectorcallDict(m, aq, a8, int32(-2147483646), int32(0))
	a = m.M
	l = fo
	goto a
bl:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+85)))
	if fl&8 == 0 {
		goto aj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	di = fm
	goto bm
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, dl, c, dm, aq, ar, aP, as, dn, do, B, ac, dp, dq, dr, ad int32
	var aQ, b, ds, aR, dt, aS, du, ae, dv, dw, dx, aT, aU, dy, E, aV int32
	var aW, dz, dA, aX, dB, aY, dC, dD, C, aZ, dE, at, dF, N, a0, a1 int32
	var dG, dH, dI, a2, F, a3, a4, a5, a6, dJ, dK, r, dL, a7, dM, a8 int32
	var dN, dO, h, a9, ba, bb, dP, bc, dQ, bd, dR, dS, s, be, dT, bf int32
	var bg, af, dU, dV, dW, bh, t, bi, bj, bk, dX, dY, dZ, bl, O, bm int32
	var bn, d0, d1, au, av, bo, bp, bq, br, aw, P, bs, bt, Q, bu, bv int32
	var bw, bx, by, ax, ay, bz, bA, bB, az, bC, bD, bE, bF, bG, d2, d3 int32
	var d, bH, bI, d4, d5, bJ, d6, bK, d7, d8, k, bL, bM, d9, aA, ea int32
	var R, bN, bO, eb, ec, ed, bP, G, bQ, bR, bS, bT, ee, bU, ef, bV int32
	var eg, eh, u, ei, bW, ej, bX, ek, el, bY, bZ, b0, b1, em, b2, en int32
	var b3, eo, ep, v, eq, b4, er, b5, es, et, b6, b7, b8, b9, eu, ca int32
	var ev, cb, ew, ex, w, ey, cc, ez, cd, eA, eB, ce, cf, cg, ch, eC int32
	var ci, eD, cj, eE, eF, D, ck, eG, aB, eH, S, cl, cm, eI, eJ, eK int32
	var cn, H, co, cp, cq, cr, eL, eM, x, eN, cs, eO, ct, eP, eQ, i int32
	var cu, cv, eR, cw, eS, cx, eT, eU, g, aC, cy, aD, eV, cz, cA, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, ag, e7, ah, aE, cB, j int32
	var cC, e8, e9, fa, cD, T, cE, cF, fb, fc, aF, aG, cG, cH, cI, cJ int32
	var aH, U, cK, cL, V, cM, cN, cO, cP, cQ, aI, cR, cS, cT, fd, cU int32
	var fe, cV, ff, fg, I, cW, cX, fh, fi, fj, cY, fk, cZ, fl, fm, fn int32
	var fo, c0, fp, c1, c2, c3, c4, c5, c6, aJ, W, J, X, Y, Z, c7 int32
	var c8, aK, aL, aM, aN, ai, aj, ak, al, aa, c9, da, l, n, o, p int32
	var db, dc, y, z, A, dd, de, am, an, ao, e, f, df, K, L, dg int32
	var dh, q, ap, di, dj, dk, ab int32
	var fq int64
	_, _ = dr, dx
	aO = 0
	dl = m.G0
	c = dl - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	dm = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fq
	if l3 == aO {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto c
	}
	if aq == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 49371
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 104795
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+104387, c)
	a = m.M
c:
	dk = m.G1
	Fn8287(m, dk+49341, 557, dk+1665)
	a = m.M
	ab = 0
g:
	m.G0 = c + 80
	return ab
p:
	if E != 0 {
		goto ab
	}
	e = 0
	f = 561
a:
	df = m.G1
	Fn8287(m, df+49341, f, df+1665)
	a = m.M
	K = 0
	L = e
q:
	if L == 0 {
		q = K
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		q = K
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = K
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap == 0 {
		ab = q
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		ab = q
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj
	if dj != 0 {
		ab = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = q
	goto g
ac:
	dy = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	E = dy
	goto p
ad:
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
j:
	ds = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[156])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aS == 0 {
		goto ac
	}
	du = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	E = du
	goto p
n:
	if l2 != 1 {
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b = ad
	goto j
o:
	as = 0
	dn = m.G1
	do = Fn8405(m, l3, l1+l2<<2, c+64, as, c+52, l2, aq, dn+49371, as)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < as {
		goto ad
	}
	if l2 != 0 {
		b = B
		goto j
	}
	if B != 0 {
		b = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 49371
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 104795
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ac+104387, c+32)
	a = m.M
	goto c
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	goto o
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	dz = m.G5
	if E == dz {
		goto ag
	}
	dA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[158])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aY == 0 {
		goto ah
	}
	dC = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	C = dC
ai:
	if C != 0 {
		goto aj
	}
	e = 0
	f = 562
	goto a
h:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = am
	f = ao
	goto a
e:
	if z == 0 {
		e = y
		f = A
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		e = y
		f = A
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		e = y
		f = A
		goto a
	}
	am = y
	an = z
	ao = A
	goto h
b:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		y = l
		z = o
		A = p
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		y = l
		z = o
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = l
	z = o
	A = p
	goto e
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto s
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if aj == 0 {
		y = ai
		z = ak
		A = al
		goto e
	}
	l = ai
	n = aj
	o = ak
	p = al
	goto b
l:
	ai = aK
	aj = 0
	ak = aL
	al = aM
	aa = aN
	goto k
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c8
	if c8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if Z == 0 {
		y = W
		z = X
		A = Y
		goto e
	}
	aK = W
	aL = X
	aM = Y
	aN = Z
	goto l
u:
	aJ = 0
	W = aJ
	J = C
	X = aJ
	Y = 562
	Z = aJ
	goto i
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 1
ak:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	d = m.Env.PyObject_VectorcallMethod(m, d3, c+64, int32(-2147483647), bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if d != 0 {
		goto al
	}
	e = 0
	f = 568
	goto a
ah:
	dD = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	C = dD
	goto ai
aj:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[159])))
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[160])))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dE, at, dF)
	a = m.M
	if N == 0 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		F = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	F = N
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if C != F {
		goto an
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[162])))
	r = Fn8273(m, dK)
	a = m.M
	if r != 0 {
		goto ao
	}
	e = 0
	f = 563
	goto a
am:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ap
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a1, dH)
	a = m.M
	if dI == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a2 = Fn8290(m, at)
	a = m.M
	if a2 == 0 {
		goto u
	}
	F = a2
	goto w
an:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		q = bC
		goto d
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	q = bE
	goto d
ao:
	dL = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[163])))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if a8 == 0 {
		goto aq
	}
	dN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, r, a7)
	a = m.M
	h = dN
ar:
	if h != 0 {
		goto as
	}
	a9 = 0
	aK = a9
	aL = a9
	aM = 563
	aN = r
	goto l
aq:
	dO = m.Env.PyObject_GetAttr(m, r, a7)
	a = m.M
	h = dO
	goto ar
as:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	dP = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[164])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bd == 0 {
		goto at
	}
	dR = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	s = dR
au:
	if s != 0 {
		goto av
	}
	be = 0
	l = be
	n = h
	o = be
	p = 564
	goto b
at:
	dS = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	s = dS
	goto au
av:
	dT = m.G1
	bf = 564
	bg = 0
	af = m.Env.PyObject_Repr(m, s)
	a = m.M
	if af == 0 {
		ai = bg
		aj = h
		ak = 0
		al = bf
		aa = s
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[165])))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dW = m.G25
	if dV == dW {
		t = af
		goto A
	}
	bh = Fn8452(m, af, dU)
	a = m.M
	if bh != 0 {
		t = bh
		goto A
	}
	ai = bg
	aj = h
	ak = 0
	al = bf
	aa = s
	goto k
A:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bk = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = Fn8468(m, c+64, 3, dZ+63, bl<<25>>31+int32(uint32(bl)>>2)&7)
	a = m.M
	if O == 0 {
		l = 0
		n = h
		o = t
		p = 564
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G22
	if d0 == d1 {
		goto aw
	}
	aw = 0
	P = h
	bs = c + 60
	bt = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	Q = Fn8274(m, P, bs, bt, 0)
	a = m.M
	Fn8256(m, aw)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	by = 563
	ax = 0
	if Q == ax {
		e = ax
		f = by
		goto a
	}
	ay = 0
	Fn8322(m, Q, ay, ay, ay)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		e = ax
		f = by
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	bB = 563
	az = 0
	if bA == az {
		am = az
		an = Q
		ao = bB
		goto h
	}
	e = az
	f = bB
	goto a
aw:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bp + 1
az:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aw = av
	P = au
	bs = c + 56
	bt = 2
	goto ax
al:
	d4 = m.G5
	if d == d4 {
		goto f
	}
	d5 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[158])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bK == 0 {
		goto aA
	}
	d7 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, b, bJ)
	a = m.M
	k = d7
aB:
	bL = 570
	if k == 0 {
		e = d
		f = bL
		goto a
	}
	bM = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[159])))
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[160])))
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aA, ea)
	a = m.M
	if R == 0 {
		goto aC
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		G = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bN + 1
	G = R
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if k != G {
		goto f
	}
	ee = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[168])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bV == 0 {
		goto aD
	}
	eg = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	u = eg
aE:
	if u != 0 {
		goto aF
	}
	e = d
	f = 571
	goto a
J:
	l = d
	n = D
	o = 0
	p = 575
	goto b
K:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		e = d
		f = bL
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	c6 = 570
	if c5 != 0 {
		e = d
		f = c6
		goto a
	}
	am = d
	an = k
	ao = c6
	goto h
f:
	eC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[158])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cj == 0 {
		goto aG
	}
	eE = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	D = eE
aH:
	if D != 0 {
		goto aI
	}
	e = d
	f = 575
	goto a
aA:
	d8 = m.Env.PyObject_GetAttr(m, b, bJ)
	a = m.M
	k = d8
	goto aB
aC:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aJ
	}
	eb = m.G17
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bO, ec)
	a = m.M
	if ed == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bP = Fn8290(m, aA)
	a = m.M
	if bP == 0 {
		goto K
	}
	G = bP
	goto G
aD:
	eh = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	u = eh
	goto aE
aF:
	ei = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[158])))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bX == 0 {
		goto aK
	}
	ek = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, u)
	a = m.M
	bY = ek
aL:
	bZ = 0
	if bZ <= bY {
		goto aM
	}
	l = d
	n = u
	o = bZ
	p = 571
	goto b
aK:
	el = m.Env.PyObject_SetAttr(m, b, bW, u)
	a = m.M
	bY = el
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	em = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[158])))
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b3 == 0 {
		goto aN
	}
	eo = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	v = eo
aO:
	if v != 0 {
		goto aP
	}
	e = d
	f = 572
	goto a
aN:
	ep = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	v = ep
	goto aO
aP:
	eq = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[169])))
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if b5 == 0 {
		goto aQ
	}
	es = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b, b4, v)
	a = m.M
	b6 = es
aR:
	b7 = 0
	if b7 <= b6 {
		goto aS
	}
	l = d
	n = v
	o = b7
	p = 572
	goto b
aQ:
	et = m.Env.PyObject_SetAttr(m, b, b4, v)
	a = m.M
	b6 = et
	goto aR
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	eu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[158])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto aT
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	w = ew
aU:
	if w != 0 {
		goto aV
	}
	e = d
	f = 573
	goto a
aT:
	ex = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	w = ex
	goto aU
aV:
	ey = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[170])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if cd == 0 {
		goto aW
	}
	eA = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, b, cc, w)
	a = m.M
	ce = eA
aX:
	cf = 0
	if cf <= ce {
		goto aY
	}
	l = d
	n = w
	o = cf
	p = 573
	goto b
aW:
	eB = m.Env.PyObject_SetAttr(m, b, cc, w)
	a = m.M
	ce = eB
	goto aX
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
aG:
	eF = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	D = eF
	goto aH
aI:
	ck = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[159])))
	aB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[160])))
	eH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aB, eH)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		H = S
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cl + 1
	H = S
N:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if D != H {
		goto a0
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[162])))
	x = Fn8273(m, eM)
	a = m.M
	if x != 0 {
		goto a1
	}
	e = d
	f = 576
	goto a
aZ:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a2
	}
	eI = m.G17
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cm, eJ)
	a = m.M
	if eK == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cn = Fn8290(m, aB)
	a = m.M
	if cn == 0 {
		goto J
	}
	H = cn
	goto N
a0:
	fd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[161])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cV == 0 {
		goto a3
	}
	ff = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	I = ff
a4:
	if I != 0 {
		goto a5
	}
	e = d
	f = 578
	goto a
a1:
	eN = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[163])))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ct == 0 {
		goto a6
	}
	eP = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	i = eP
a7:
	if i != 0 {
		goto a8
	}
	aK = d
	aL = 0
	aM = 576
	aN = x
	goto l
a6:
	eQ = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	i = eQ
	goto a7
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	eR = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[164])))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cx == 0 {
		goto a9
	}
	eT = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, b, cw)
	a = m.M
	g = eT
ba:
	aC = 576
	cy = 0
	if g != 0 {
		goto bb
	}
	W = d
	J = i
	X = cy
	Y = aC
	Z = 0
	goto i
a9:
	eU = m.Env.PyObject_GetAttr(m, b, cw)
	a = m.M
	g = eU
	goto ba
bb:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G25
	if aD != eV {
		goto bc
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if cz <= 1073741823 {
		goto bd
	}
	j = g
m:
	cC = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = Fn8468(m, c+64, 3, fa+37, cD<<25>>31+int32(uint32(cD)>>2)&7)
	a = m.M
	if T != 0 {
		goto be
	}
	W = d
	J = i
	X = j
	Y = aC
	Z = 0
	goto i
R:
	if 1073741823 < aE {
		j = ah
		goto m
	}
	cB = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		j = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ah
	goto m
bc:
	eW = m.G24
	if aD != eW {
		goto bf
	}
	eX = m.G24
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ag = eZ
S:
	if ag == 0 {
		W = d
		J = i
		X = cy
		Y = aC
		Z = g
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag
	aE = e7
	goto R
bd:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	ah = g
	aE = cA
	goto R
bf:
	e0 = m.G23
	if aD == e0 {
		e1 = m.G23
		e2 = *(*int32)(unsafe.Add(a, uint32(e1)+44))
		e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = e3
		goto S
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[165])))
	e6 = m.Env.PyObject_Format(m, g, e5)
	a = m.M
	ag = e6
	goto S
be:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	fb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = m.G22
	if fb == fc {
		goto bg
	}
	aH = 0
	U = i
	cK = c + 60
	cL = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	V = Fn8274(m, U, cK, cL, 0)
	a = m.M
	Fn8256(m, aH)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	cQ = 576
	if V == 0 {
		e = d
		f = cQ
		goto a
	}
	aI = 0
	Fn8322(m, V, aI, aI, aI)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		e = d
		f = cQ
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cS
	cT = 576
	if cS == 0 {
		am = d
		an = V
		ao = cT
		goto h
	}
	e = d
	f = cT
	goto a
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cG {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cG + 1
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	aH = aG
	U = aF
	cK = c + 56
	cL = 2
	goto bh
a3:
	fg = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	I = fg
	goto a4
a5:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	fh = m.G11
	if I != fh {
		goto Y
	}
	fi = m.G5
	if d != fi {
		goto Y
	}
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[173])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cZ == 0 {
		goto bk
	}
	fl = m.G12
	fm = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, b, cY, fl)
	a = m.M
	c0 = fm
bl:
	fp = m.G5
	if !(0 <= c0) {
		e = fp
		f = 579
		goto a
	}
Y:
	c1 = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		K = c1
		L = d
		goto q
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2 + 1
	K = c3
	L = d
	goto q
bk:
	fn = m.G12
	fo = m.Env.PyObject_SetAttr(m, b, cY, fn)
	a = m.M
	c0 = fo
	goto bl
}
func Fn9199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, b, S, da, aN, ao, ap, aO, db, dc, aP, dd, aQ, de, aR, aq int32
	var aS, df, T, aT, ar, aU, dg, aV, dh, aW, as, aX, di, aY, dj, aZ int32
	var at, a0, U, a1, au, dk, V, dl, dm, dn, W, a2, a3, av, a4, do int32
	var a5, dp, dq, dr, X, a6, ds, a7, dt, du, dv, a8, dw, dx, Y, a9 int32
	var ba, dy, d, aw, ax, Z, ay, t, bb, bc, bd, dz, az, dA, D, be int32
	var aa, dB, dC, dD, ab, bf, bg, ac, bh, bi, ad, bj, bk, ae, bl, bm int32
	var af, bn, bo, bp, bq, dE, dF, dG, br, h, dH, dI, aA, aB, bs, bt int32
	var bu, bv, x, bw, E, bx, e, by, bz, bA, bB, bC, bD, bE, bF, dJ int32
	var dK, F, bG, bH, dL, dM, bI, dN, bJ, dO, dP, c, dQ, G, dR, dS int32
	var aC, dT, dU, dV, dW, bK, i, dX, dY, dZ, d0, d1, aD, bL, bM, bN int32
	var d2, H, d3, d4, aE, d5, d6, d7, bO, j, d8, d9, ea, eb, ec, aF int32
	var bP, bQ, ed, I, bR, bS, ee, bT, ef, bU, eg, eh, f, ei, J, ej int32
	var ek, aG, el, em, en, bV, k, eo, ep, eq, er, es, aH, bW, bX, et int32
	var K, bY, bZ, eu, ev, o, ew, b0, ex, b1, ey, ez, L, b2, b3, b4 int32
	var b5, b6, b7, b8, eA, aI, eB, N, b9, ca, eC, eD, eE, cb, l, eF int32
	var cc, eG, cd, eH, eI, O, u, v, ce, cf, cg, ch, ci, cj, ck, g int32
	var cl, eJ, aJ, eK, P, cm, cn, eL, eM, eN, co, n, eO, eP, aK, aL int32
	var cp, cq, cr, cs, ct, p, q, cu, eQ, w, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, y, z, A, cG, cH, cI, cJ, cK, B, C, r int32
	var s, cL, cM, cN, cO, cP, cQ, cR, cS, Q, ag, ah, cT, cU, cV, cW int32
	var ai, cX, cY, aj, cZ, c0, ak, c1, c2, al, c3, c4, am, c5, c6, an int32
	var c7, c8, R int32
	var aM, eR, eS, eT int64
	_, _ = dn, dD
	c9 = m.G0
	b = c9 - 128
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	S = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = da
	eR = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto m
	}
	if ao == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 52507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 104795
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, aa+104387, b)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	bp = m.G1
	Fn9141(m, bp+52489, 47, bp+2379)
	a = m.M
	R = 0
e:
	m.G0 = b + 128
	return R
G:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto s
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c6
	if c6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		R = Q
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		R = Q
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		R = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = Q
	goto e
J:
	cS = m.G1
	Fn9141(m, cS+52489, cR, cS+2379)
	a = m.M
	Q = 0
	ag = cQ
	ah = d
	goto G
x:
	cQ = t
	cR = 56
	goto J
y:
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = m.G22
	if dH == dI {
		goto am
	}
	x = 0
	bw = b + 100
	E = h
	bx = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	e = Fn9144(m, E, bw, bx)
	a = m.M
	if x == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
ao:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, dK, b+96, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if F != 0 {
		goto ap
	}
	cQ = e
	cR = 57
	goto J
aq:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto ar
	}
	dE = m.G17
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bq, dF)
	a = m.M
	if dG == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	br = Fn9143(m, az)
	a = m.M
	if br == 0 {
		goto x
	}
	h = br
	goto y
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
at:
	bd = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	az = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[180])))
	dA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, az, dA)
	a = m.M
	if D == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		h = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = be + 1
	h = D
	goto y
E:
	if l2 != 1 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	do = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a5 {
		goto av
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a5 + 1
av:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	dr = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[178])))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	ds = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < a7 {
		goto ax
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = a7 + 1
ax:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	dv = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < a8 {
		goto ay
	}
	dw = m.G11
	*(*int32)(unsafe.Add(a, uint32(dw))) = a8 + 1
ay:
	dx = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ba = m.G5
	dy = m.G11
	d = ba
	aw = X
	ax = Y
	Z = ba
	ay = dy
	goto A
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
F:
	db = m.G1
	dc = Fn9188(m, l3, l1+l2<<2, b+96, b+64, l2, ao, db+52507)
	a = m.M
	if dc < 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		aq = aP
		goto aA
	}
	dd = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aQ {
		goto aB
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = aQ + 1
aB:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aq = aR
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS != 0 {
		ar = aS
		goto aC
	}
	df = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[178])))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	ar = T
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		as = aU
		goto aE
	}
	dg = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aV {
		goto aF
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = aV + 1
aF:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	as = aW
aE:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		at = aX
		goto aG
	}
	di = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aY {
		goto aH
	}
	dj = m.G11
	*(*int32)(unsafe.Add(a, uint32(dj))) = aY + 1
aH:
	aZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	at = aZ
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		au = a0
		goto aI
	}
	U = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	au = U
aI:
	if l2 != 0 {
		d = as
		aw = ar
		ax = au
		Z = aq
		ay = at
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		d = as
		aw = ar
		ax = au
		Z = aq
		ay = at
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 52507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104795
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, V+104387, b+32)
	a = m.M
	goto m
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto F
am:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bs {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs + 1
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	x = aB
	bw = b + 96
	E = aA
	bx = 2
	goto an
ap:
	dL = m.G5
	if Z == dL {
		goto aN
	}
	g = d
b:
	cl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[179])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[182])))
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aJ, eK)
	a = m.M
	if P == 0 {
		goto aO
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		n = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
	n = P
O:
	eO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eP = m.G22
	if eO == eP {
		goto aP
	}
	ct = b + 96 | 4
	p = n
	q = 0
	cu = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	eQ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[183])))
	if w == 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cv + 1
aS:
	cw = m.Env.PyObject_Vectorcall(m, p, ct, cu, w)
	a = m.M
	if q == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto P
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if cw != 0 {
		cM = cw
		cN = g
		goto aT
	}
	r = g
	s = 64
a:
	cL = m.G1
	Fn9141(m, cL+52489, s, cL+2379)
	a = m.M
	cM = 0
	cN = r
aT:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	Q = cM
	ag = e
	ah = cN
	goto G
c:
	r = B
	s = C
	goto a
S:
	B = d
	C = 60
	goto c
T:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	B = cI
	C = cK
	goto c
f:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		r = z
		s = A
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		r = z
		s = A
		goto a
	}
	cI = z
	cJ = y
	cK = A
	goto T
aN:
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[184])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bJ == 0 {
		goto aU
	}
	dO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	c = dO
aV:
	if c != 0 {
		goto aW
	}
	B = d
	C = 59
	goto c
aU:
	dP = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	c = dP
	goto aV
aW:
	dQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[185])))
	dR = m.G5
	if G != dR {
		goto aX
	}
	dS = m.G5
	if c != dS {
		goto g
	}
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b8 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[179])))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[186])))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aI, eB)
	a = m.M
	if N == 0 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		l = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	l = N
U:
	eF = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[187])))
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cd == 0 {
		goto aZ
	}
	eH = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	O = eH
a0:
	if O != 0 {
		goto a1
	}
	u = l
	v = 60
h:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		B = d
		C = v
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf == 0 {
		cI = d
		cJ = u
		cK = v
		goto T
	}
	r = d
	s = v
	goto a
V:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ck
	goto b
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		g = O
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		g = O
		goto b
	}
	ck = O
	goto V
X:
	if bN != 0 {
		goto C
	}
	d2 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[188])))
	d3 = m.G5
	if H != d3 {
		goto a2
	}
	d4 = m.G5
	if c != d4 {
		goto i
	}
	I = 1
j:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if I != 0 {
		goto D
	}
	ee = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[184])))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bU == 0 {
		goto a3
	}
	eg = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, e, bT)
	a = m.M
	f = eg
a4:
	if f != 0 {
		goto a5
	}
	B = d
	C = 61
	goto c
g:
	bK = 59
	i = m.Env.PyObject_RichCompare(m, c, G, int32(2))
	a = m.M
	if i == 0 {
		u = c
		v = bK
		goto h
	}
	dX = m.G12
	if i == dX {
		goto Z
	}
	dY = m.G11
	if i == dY {
		goto Z
	}
	dZ = m.G5
	if i != dZ {
		goto a6
	}
Z:
	d0 = m.G12
	aD = base.B2i32(i == d0)
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aa
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if aD < 0 {
		u = c
		v = bK
		goto h
	}
	bN = aD
	goto X
aX:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = m.G23
	if aC == dT {
		goto g
	}
	dU = m.G24
	if aC != dU {
		goto a8
	}
	if c == G {
		goto C
	}
	goto g
a8:
	dV = m.G25
	if aC != dV {
		goto g
	}
	if c == G {
		goto C
	}
	dW = m.Env.PyUnicode_Equal(m, c, G)
	a = m.M
	bN = base.B2i32(dW != 0)
	goto X
a6:
	d1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aD = d1
	goto a7
a9:
	ed = m.Env.PyUnicode_Equal(m, c, H)
	a = m.M
	I = base.B2i32(ed != 0)
	goto j
i:
	bO = 59
	j = m.Env.PyObject_RichCompare(m, c, H, int32(2))
	a = m.M
	if j == 0 {
		u = c
		v = bO
		goto h
	}
	d8 = m.G12
	if j == d8 {
		goto ab
	}
	d9 = m.G11
	if j == d9 {
		goto ab
	}
	ea = m.G5
	if j != ea {
		goto ba
	}
ab:
	eb = m.G12
	aF = base.B2i32(j == eb)
bb:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto ac
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if 0 <= aF {
		I = aF
		goto j
	}
	u = c
	v = bO
	goto h
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G23
	if aE == d5 {
		goto i
	}
	d6 = m.G24
	if aE != d6 {
		goto bc
	}
	if c != H {
		goto i
	}
	I = 1
	goto j
bc:
	d7 = m.G25
	if aE != d7 {
		goto i
	}
	if c != H {
		goto a9
	}
	I = 1
	goto j
ba:
	ec = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aF = ec
	goto bb
a3:
	eh = m.Env.PyObject_GetAttr(m, e, bT)
	a = m.M
	f = eh
	goto a4
a5:
	ei = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[189])))
	ej = m.G5
	if J != ej {
		goto bd
	}
	ek = m.G5
	if f != ek {
		goto k
	}
	K = 1
l:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if K != 0 {
		goto be
	}
	g = d
	goto b
bf:
	et = m.Env.PyUnicode_Equal(m, f, J)
	a = m.M
	K = base.B2i32(et != 0)
	goto l
k:
	bV = 61
	k = m.Env.PyObject_RichCompare(m, f, J, int32(2))
	a = m.M
	if k != 0 {
		goto bg
	}
	y = f
	z = d
	A = bV
	goto f
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	el = m.G23
	if aG == el {
		goto k
	}
	em = m.G24
	if aG != em {
		goto bh
	}
	if f != J {
		goto k
	}
	K = 1
	goto l
bh:
	en = m.G25
	if aG != en {
		goto k
	}
	if f != J {
		goto bf
	}
	K = 1
	goto l
bg:
	eo = m.G12
	if k == eo {
		goto ae
	}
	ep = m.G11
	if k == ep {
		goto ae
	}
	eq = m.G5
	if k != eq {
		goto bi
	}
ae:
	er = m.G12
	aH = base.B2i32(k == er)
bj:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto af
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if 0 <= aH {
		K = aH
		goto l
	}
	y = f
	z = d
	A = bV
	goto f
bi:
	es = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aH = es
	goto bj
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[186])))
	o = Fn9133(m, ev)
	a = m.M
	if o == 0 {
		B = d
		C = 62
		goto c
	}
	ew = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[190])))
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b1 == 0 {
		goto bk
	}
	ey = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, o, b0)
	a = m.M
	L = ey
bl:
	if L != 0 {
		goto bm
	}
	y = o
	z = d
	A = 62
	goto f
bk:
	ez = m.Env.PyObject_GetAttr(m, o, b0)
	a = m.M
	L = ez
	goto bl
bm:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto ag
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		g = L
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		g = L
		goto b
	}
	ck = L
	goto V
aY:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bn
	}
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, ca, eD)
	a = m.M
	if eE == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cb = Fn9143(m, aI)
	a = m.M
	if cb == 0 {
		goto S
	}
	l = cb
	goto U
aZ:
	eI = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	O = eI
	goto a0
aO:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ah
	}
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cn, eM)
	a = m.M
	if eN != 0 {
		goto bo
	}
	r = g
	s = 64
	goto a
ah:
	co = Fn9143(m, aJ)
	a = m.M
	if co != 0 {
		n = co
		goto O
	}
	r = g
	s = 64
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aP:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp + 1
bp:
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cq + 1
bq:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto ai
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	ct = b + 96
	p = aK
	q = aL
	cu = 2
	goto aQ
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aj
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cF = 64
	if q == 0 {
		r = g
		s = cF
		goto a
	}
	y = q
	z = g
	A = cF
	goto f
}
