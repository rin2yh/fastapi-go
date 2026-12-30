//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p84"
	"unsafe"
)

func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn280(m, l0)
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
	Fn441(m)
	a = m.M
	Fn269(m, cI+26603, T, cI+2151)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX + 62465
	eu = m.G13
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bX+57119, b+176)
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
	c3 = m.G32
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
	c8 = m.G28
	c9 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 62465
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bd+57119, b+16)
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
	cP = m.G12
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetString(m, cQ, cO+27013)
	a = m.M
	T = aC
	goto b
aq:
	cR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		t = aq
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	t = cT
ar:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aE + 97487
		cU = m.G38
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		cW = m.Env.PyErr_Format(m, cV, aE+7505, b)
		a = m.M
		L = t
		N = 811
		O = 0
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = m.G32
	if aF == cX {
		goto as
	}
	cY = m.G31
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 17193
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bH+57119, b+80)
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
	c5 = m.G23
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn293(m, aR, c6)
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
	df = m.G29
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
	db = m.G28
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 62531
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bs+57119, b+48)
	a = m.M
	R = 813
	S = 0
	goto c
ao:
	dm = m.G9
	if H == dm {
		goto L
	}
	dn = m.G10
	if H == dn {
		goto L
	}
	do = m.G5
	if H != do {
		goto aH
	}
L:
	dp = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 62465
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bi+57119, b+32)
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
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
	dw = m.G9
	if j == dw {
		goto O
	}
	dx = m.G10
	if j == dx {
		goto O
	}
	dy = m.G5
	if j != dy {
		goto aK
	}
O:
	dz = m.G9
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
	dE = m.G9
	if I == dE {
		goto Q
	}
	dF = m.G10
	if I == dF {
		goto Q
	}
	dG = m.G5
	if I != dG {
		goto aM
	}
Q:
	dH = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx + 62531
	dI = m.G13
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, bx+57119, b+64)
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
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
	dO = m.G9
	if k == dO {
		goto T
	}
	dP = m.G10
	if k == dP {
		goto T
	}
	dQ = m.G5
	if k != dQ {
		goto aP
	}
T:
	dR = m.G9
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ + 10230
		dY = m.G13
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bJ+57119, b+96)
		a = m.M
		X = 803
		Y = 0
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d1 == 0 {
		bK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK + 21373
		d2 = m.G13
		d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
		d4 = m.Env.PyErr_Format(m, d3, bK+57119, b+112)
		a = m.M
		X = 804
		Y = 0
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if d5 == 0 {
		bL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL + 9494
		d6 = m.G13
		d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
		d8 = m.Env.PyErr_Format(m, d7, bL+57119, b+128)
		a = m.M
		X = 805
		Y = 0
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if d9 == 0 {
		bM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM + 13898
		ea = m.G13
		eb = *(*int32)(unsafe.Add(a, uint32(ea)))
		ec = m.Env.PyErr_Format(m, eb, bM+57119, b+144)
		a = m.M
		X = 806
		Y = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K == 0 {
		bN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN + 62531
		ed = m.G13
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, bN+57119, b+160)
		a = m.M
		ao = 0
		goto j
	}
	eg = m.G9
	if K == eg {
		goto V
	}
	eh = m.G10
	if K == eh {
		goto V
	}
	ei = m.G5
	if K != ei {
		goto aS
	}
V:
	ej = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bS + 62531
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bS+57119, b+224)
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[4])))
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
	ex = m.G9
	if P == ex {
		goto X
	}
	ey = m.G10
	if P == ey {
		goto X
	}
	ez = m.G5
	if P != ez {
		goto aV
	}
X:
	eA = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7 + 57347
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, b7+57119, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2 + 62465
	eE = m.G13
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, b2+57119, b+208)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[4])))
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
	x = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[6])))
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
func Fn665(m *base.Module, l0 int32, l1 int32) int32 {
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
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	aD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[7])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[8])))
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
	Fn543(m, dh+3864, n, dh+1637)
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
	ds = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[9])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[10])))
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
	dm = m.G16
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
	aE = Fn546(m, aD)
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
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bj, dv)
	a = m.M
	if dw != 0 {
		goto aA
	}
	n = 116
	goto a
J:
	bk = Fn546(m, aG)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	aH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11])))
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
	dG = m.G27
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
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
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
	dY = m.G27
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
	eb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[13])))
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
	eg = m.G27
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
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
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
	ey = m.G27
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
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[15])))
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
	eQ = m.G27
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
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[7])))
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16])))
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
	e8 = m.G27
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
	A = Fn666(m, e+16, 6, fl+fm+fn+fo+fp+fq, b7<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b7)>>(uint(L)%32))&N|(b6<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b6)>>(uint(L)%32))&N)|(b8<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b8)>>(uint(L)%32))&N)|(b9<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b9)>>(uint(L)%32))&N)|(ca<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ca)>>(uint(L)%32))&N)|(cb<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(cb)>>(uint(L)%32))&N))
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
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bs, dE)
	a = m.M
	if dF == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bt = Fn546(m, aH)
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
	dH = m.G28
	if aI != dH {
		goto aV
	}
	dI = m.G28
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
	dL = m.G29
	if aI == dL {
		dM = m.G29
		dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
		dO = m.T0[dN].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ag = dO
		goto S
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[17])))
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
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bz, dW)
	a = m.M
	if dX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bA = Fn546(m, aK)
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
	dZ = m.G28
	if aL != dZ {
		goto aY
	}
	d0 = m.G28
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
	d3 = m.G29
	if aL == d3 {
		d4 = m.G29
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ai = d6
		goto U
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[17])))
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
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bG, ee)
	a = m.M
	if ef == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bH = Fn546(m, aN)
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
	eh = m.G28
	if aO != eh {
		goto a1
	}
	ei = m.G28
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
	el = m.G29
	if aO == el {
		em = m.G29
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ak = eo
		goto W
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[17])))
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
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bN, ew)
	a = m.M
	if ex == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bO = Fn546(m, aQ)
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
	ez = m.G28
	if aR != ez {
		goto a4
	}
	eA = m.G28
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
	eD = m.G29
	if aR == eD {
		eE = m.G29
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		am = eG
		goto Y
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[17])))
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
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, bU, eO)
	a = m.M
	if eP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bV = Fn546(m, aT)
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
	eR = m.G28
	if aU != eR {
		goto a7
	}
	eS = m.G28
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
	eV = m.G29
	if aU == eV {
		eW = m.G29
		eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
		eY = m.T0[eX].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ao = eY
		goto aa
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[17])))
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
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b1, e6)
	a = m.M
	if e7 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b2 = Fn546(m, aW)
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
	e9 = m.G28
	if aX != e9 {
		goto ba
	}
	fa = m.G28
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
	fd = m.G29
	if aX == fd {
		fe = m.G29
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aq = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[17])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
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
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cq, fu)
	a = m.M
	if fv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cr = Fn546(m, aZ)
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
	fB = m.G21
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
	B = Fn539(m, ac, cA, cB, cC)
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
	fC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[7])))
	fD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[8])))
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
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cP, fI)
	a = m.M
	if fJ != 0 {
		goto bl
	}
	n = 120
	goto a
ap:
	cQ = Fn546(m, a2)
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
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c0, b, aM, ak, al, aN, am, aO, an, aP, ao, c1, c2, aQ, c3 int32
	var aR, c4, aS, W, c5, ap, c6, X, aT, aq, ar, aU, as, aV, c7, aW int32
	var c8, aX, F, c9, aY, aZ, da, db, dc, k, e, f, a0, dd, de, a1 int32
	var df, dg, dh, g, di, dj, dk, o, dl, a2, dm, a3, dn, do, l, a4 int32
	var a5, dp, dq, at, au, a6, a7, a8, a9, G, av, ba, bb, bc, H, bd int32
	var be, bf, aw, ax, bg, bh, ay, bi, dr, bj, ds, bk, dt, du, i, bl int32
	var dv, dw, dx, dy, bm, bn, bo, bp, bq, br, az, dz, dA, r, bs, bt int32
	var dB, bu, dC, bv, dD, dE, s, bw, bx, by, bz, bA, dF, dG, p, dH int32
	var bB, dI, bC, dJ, dK, h, bD, bE, dL, bF, dM, bG, dN, dO, t, I int32
	var bH, bI, dP, dQ, J, K, bJ, bK, aA, aB, bL, bM, u, L, Y, Z int32
	var N, bN, bO, bP, bQ, bR, aC, aD, bS, bT, aE, bU, dR, dS, dT, dU int32
	var bV, bW, aa, bX, bY, aF, bZ, b0, b1, b2, dV, dW, b3, dX, dY, dZ int32
	var C, d0, d1, ab, b4, b5, b6, b7, b8, b9, ca, d2, d3, cb, d4, d5 int32
	var d6, v, d7, cc, d8, cd, d9, ea, j, eb, ec, ed, ee, ce, cf, cg int32
	var ch, ef, eg, eh, ei, q, ej, ci, ek, cj, el, em, n, en, ck, cl int32
	var eo, ep, aG, aH, cm, cn, co, cp, O, aI, cq, cr, cs, P, ct, cu int32
	var eq, cv, aJ, cw, er, cx, cy, cz, cA, w, x, y, cB, cC, Q, R int32
	var aK, aL, cD, cE, z, A, B, cF, cG, S, T, U, c, d, cH, D int32
	var E, cI, cJ, cK, cL, ac, cM, cN, ad, cO, cP, ae, cQ, cR, cS, af int32
	var es, et, eu, ag, cT, cU, ah, cV, cW, ai, cX, cY, cZ, V int32
	var ev, ew int64
	_, _, _ = c9, dc, eu
	aj = 0
	c0 = m.G0
	b = c0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aM = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	if l3 == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 12600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21920
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aY = F + 5130
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto ab
	}
	aZ = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, F+104287, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cZ = m.G1
	Fn543(m, cZ+12572, 319, cZ+1637)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 12600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21920
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, af+104287, b+32)
	a = m.M
	goto i
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G11
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[21])))
	if a0 == dd {
		goto ad
	}
	df = m.G33
	if a0 != df {
		goto ae
	}
ad:
	dg = Fn710(m, f, a1)
	a = m.M
	g = dg
af:
	if g != 0 {
		goto ag
	}
	c = 325
	d = 0
a:
	cH = m.G1
	Fn543(m, cH+12572, c, cH+1637)
	a = m.M
	D = 0
	E = d
w:
	if g == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		V = D
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		V = D
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		V = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = D
	goto f
r:
	switch l2 + -2 {
	case 0:
		aq = aj
		goto x
	case 1:
		goto ah
	default:
		goto Y
	}
s:
	ao = 0
	c1 = m.G1
	c2 = Fn672(m, l3, l1+l2<<2, b+64, ao, b+80, l2, ak, c1+12600, ao)
	a = m.M
	if c2 < ao {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ != 0 {
		W = aQ
		goto ai
	}
	c3 = m.G9
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto aj
	}
	c4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
aj:
	aS = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	W = aS
ai:
	if 1 < uint32(l2) {
		k = W
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if c5 == 0 {
		cS = l2
		goto v
	}
	ap = l2 + 1
	if ap == 2 {
		k = W
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+80+ap<<2)))
	if c6 == 0 {
		cS = ap
		goto v
	}
	k = W
	goto b
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto t
X:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto u
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if aq != 0 {
		k = aq
		goto b
	}
	c7 = m.G9
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aW {
		goto ap
	}
	c8 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c8))) = aW + 1
ap:
	aX = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	k = aX
	goto b
ah:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aq = X
	goto x
Z:
	aY = F + 5883
	goto aa
ab:
	aZ = 2
	goto ac
ae:
	dh = m.Env.PyObject_GetItem(m, f, a1)
	a = m.M
	g = dh
	goto af
ag:
	di = m.G5
	if g != di {
		goto ar
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[22])))
	o = Fn530(m, dk)
	a = m.M
	if o != 0 {
		goto as
	}
	c = 327
	d = 0
	goto a
c:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	d = U
	goto a
g:
	if z == 0 {
		c = A
		d = B
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		c = A
		d = B
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		c = A
		d = B
		goto a
	}
	S = z
	T = A
	U = B
	goto c
p:
	aK = 329
	aL = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		z = R
		A = aK
		B = aL
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		z = R
		A = aK
		B = aL
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = R
	A = aK
	B = aL
	goto g
d:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		c = x
		d = y
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		c = x
		d = y
		goto a
	}
	S = w
	T = x
	U = y
	goto c
ar:
	dr = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[23])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bk == 0 {
		goto at
	}
	dt = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	i = dt
au:
	bl = 329
	if i != 0 {
		goto av
	}
	c = bl
	d = 0
	goto a
as:
	dl = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a3 == 0 {
		goto aw
	}
	dn = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, o, a2)
	a = m.M
	l = dn
ax:
	if l != 0 {
		goto ay
	}
	w = o
	x = 327
	y = 0
	goto d
aw:
	do = m.Env.PyObject_GetAttr(m, o, a2)
	a = m.M
	l = do
	goto ax
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dq = m.G21
	if dp == dq {
		goto az
	}
	G = l
	av = 0
	ba = -2147483648
	bb = b + 68
aA:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	H = Fn539(m, G, bb, ba, bc)
	a = m.M
	Fn513(m, av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bf = 327
	aw = 0
	if H == aw {
		c = bf
		d = aw
		goto a
	}
	ax = 0
	Fn578(m, H, ax, ax, ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		c = bf
		d = aw
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	ay = 0
	bi = 327
	if bh == ay {
		S = H
		T = bi
		U = ay
		goto c
	}
	c = bi
	d = ay
	goto a
az:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	G = at
	av = au
	ba = 1
	bb = b + 64
	goto aA
at:
	du = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	i = du
	goto au
av:
	dv = m.G9
	if i == dv {
		goto B
	}
	dw = m.G10
	if i == dw {
		goto B
	}
	dx = m.G5
	if i != dx {
		goto aD
	}
B:
	dy = m.G9
	bo = base.B2i32(i == dy)
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bo == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aF:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	r = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483647), az)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if r == 0 {
		c = bl
		d = az
		goto a
	}
	dB = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[23])))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bv == 0 {
		goto aG
	}
	dD = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, e, bu)
	a = m.M
	s = dD
aH:
	if s != 0 {
		goto aI
	}
	Q = r
	R = 0
	goto p
aD:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn < bm {
		Q = i
		R = bm
		goto p
	}
	bo = bn
	goto aE
F:
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G11
	dW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[26])))
	if b2 == dV {
		goto aK
	}
	dX = m.G33
	if b2 != dX {
		goto aL
	}
aK:
	dY = Fn710(m, f, b3)
	a = m.M
	C = dY
aM:
	if C != 0 {
		goto aN
	}
	w = e
	x = 333
	y = 0
	goto d
G:
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto H
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	aF = 0
	bZ = 330
	if h == aF {
		c = bZ
		d = aF
		goto a
	}
	w = h
	x = bZ
	y = aF
	goto d
D:
	dR = m.G9
	if k == dR {
		goto I
	}
	dS = m.G10
	if k == dS {
		goto I
	}
	dT = m.G5
	if k != dT {
		goto aO
	}
I:
	dU = m.G9
	b0 = base.B2i32(k == dU)
	goto F
aG:
	dE = m.Env.PyObject_GetAttr(m, e, bu)
	a = m.M
	s = dE
	goto aH
aI:
	bw = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bw < 0 {
		Q = r
		R = s
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if bw != 0 {
		goto D
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[22])))
	p = Fn530(m, dG)
	a = m.M
	if p == 0 {
		c = 330
		d = 0
		goto a
	}
	dH = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[27])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bC == 0 {
		goto aP
	}
	dJ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, p, bB)
	a = m.M
	h = dJ
aQ:
	if h == 0 {
		aa = p
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	dL = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[23])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bG == 0 {
		goto aR
	}
	dN = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	t = dN
aS:
	if t != 0 {
		goto aT
	}
	w = h
	x = 330
	y = 0
	goto d
aP:
	dK = m.Env.PyObject_GetAttr(m, p, bB)
	a = m.M
	h = dK
	goto aQ
aR:
	dO = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	t = dO
	goto aS
aT:
	I = m.Env.PySet_New(m, t)
	a = m.M
	if I == 0 {
		aa = t
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = m.G21
	if dP == dQ {
		goto aU
	}
	u = h
	L = 0
	Y = b + 68
	Z = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	N = Fn539(m, u, Y, Z, 0)
	a = m.M
	Fn513(m, L)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bR = 330
	aC = 0
	if N == aC {
		c = bR
		d = aC
		goto a
	}
	aD = 0
	Fn578(m, N, aD, aD, aD)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		c = bR
		d = aC
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	aE = 0
	bU = 330
	if bT == aE {
		S = N
		T = bU
		U = aE
		goto c
	}
	c = bU
	d = aE
	goto a
aU:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
aW:
	aA = 2
	aB = b + 64
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = J
	L = K
	Y = aB
	Z = aA
	goto q
aO:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bV <= bW {
		b0 = bW
		goto F
	}
	c = 332
	d = bV
	goto a
h:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G11
	d3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[28])))
	if ca == d2 {
		goto aX
	}
	d4 = m.G33
	if ca != d4 {
		goto aY
	}
aX:
	d5 = Fn710(m, f, cb)
	a = m.M
	v = d5
aZ:
	if v != 0 {
		goto a0
	}
	c = 335
	d = 0
	goto a
aL:
	dZ = m.Env.PyObject_GetItem(m, f, b3)
	a = m.M
	C = dZ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if ab == 0 {
		c = 333
		d = 0
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
aY:
	d6 = m.Env.PyObject_GetItem(m, f, cb)
	a = m.M
	v = d6
	goto aZ
a0:
	d7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[30])))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if cd == 0 {
		goto a1
	}
	d9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	j = d9
a2:
	if j != 0 {
		goto a3
	}
	c = 336
	d = v
	goto a
a1:
	ea = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	j = ea
	goto a2
a3:
	eb = m.G9
	if j == eb {
		goto R
	}
	ec = m.G10
	if j == ec {
		goto R
	}
	ed = m.G5
	if j != ed {
		goto a4
	}
R:
	ee = m.G9
	cf = base.B2i32(j == ee)
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ef = m.G5
	if v != ef {
		goto T
	}
	if cf == 0 {
		goto T
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[22])))
	ei = m.G5
	q = Fn530(m, eh)
	a = m.M
	if q != 0 {
		goto a6
	}
	c = 337
	d = ei
	goto a
a4:
	ce = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ce {
		cf = ce
		goto a5
	}
	z = j
	A = 336
	B = v
	goto g
T:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA <= 1073741823 {
		goto a7
	}
	D = f
	E = v
	goto w
a6:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[31])))
	ek = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto a8
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, q, ci)
	a = m.M
	n = el
a9:
	en = m.G5
	if n != 0 {
		goto ba
	}
	w = q
	x = 337
	y = en
	goto d
a8:
	em = m.Env.PyObject_GetAttr(m, q, ci)
	a = m.M
	n = em
	goto a9
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G21
	if eo == ep {
		goto bb
	}
	O = n
	aI = 0
	cq = -2147483648
	cr = b + 68
bc:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	P = Fn539(m, O, cr, cq, cs)
	a = m.M
	Fn513(m, aI)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	eq = m.G5
	cv = 337
	if P == 0 {
		c = cv
		d = eq
		goto a
	}
	aJ = 0
	Fn578(m, P, aJ, aJ, aJ)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	er = m.G5
	if 1073741823 < cw {
		c = cv
		d = er
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cx
	cy = m.G5
	cz = 337
	if cx == 0 {
		S = P
		T = cz
		U = cy
		goto c
	}
	c = cz
	d = cy
	goto a
bb:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn + 1
be:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	O = aG
	aI = aH
	cq = 1
	cr = b + 64
	goto bc
a7:
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	D = f
	E = v
	goto w
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, dd, b, B, W, X, aD, Y, aE, Z, aF, aa, aG, ab, aH, ac int32
	var aI, ad, de, df, aJ, dg, aK, dh, aL, ae, aM, di, aN, dj, aO, af int32
	var aP, dk, aQ, dl, aR, ag, aS, dm, aT, dn, aU, ah, aV, do, aW, dp int32
	var aX, ai, aY, dq, aZ, dr, a0, aj, ds, C, dt, du, dv, D, a1, a2 int32
	var ak, a3, al, a4, am, a5, an, a6, E, a7, a8, ao, a9, dw, ap, dx int32
	var ba, dy, bb, aq, bc, dz, bd, dA, be, ar, bf, dB, bg, dC, bh, as int32
	var bi, dD, bj, dE, bk, at, bl, dF, bm, dG, bn, au, bo, dH, bp, dI int32
	var bq, t, F, u, v, G, w, dJ, br, c, dK, bs, dL, o, dM, bt int32
	var bu, bv, dN, dO, dP, H, bw, bx, I, by, bz, J, bA, bB, K, bC int32
	var bD, L, bE, bF, N, bG, bH, bI, dQ, bJ, bK, bL, dR, av, dS, x int32
	var bM, bN, dT, dU, dV, bO, f, dW, dX, aw, ax, bP, bQ, bR, bS, bT int32
	var p, y, bU, ay, i, bV, bW, bX, bY, dY, bZ, dZ, b0, d0, d1, b1 int32
	var b2, b3, b4, d2, az, d3, z, b5, b6, d4, d5, d6, b7, g, d7, d8 int32
	var aA, aB, b8, b9, ca, cb, e, h, cc, cd, d9, j, ce, k, cf, cg int32
	var ch, ci, cj, ck, ea, cl, eb, cm, ec, ed, cn, co, cp, ee, cq, ef int32
	var cr, eg, eh, cs, ei, ct, cu, ej, cv, l, ek, cw, el, cx, em, en int32
	var cy, cz, cA, eo, cB, cC, n, ep, cD, eq, cE, er, es, cF, cG, cH int32
	var et, cI, eu, cJ, ev, ew, ex, ey, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, q, r, cU, cV, cW, cX, d, cY, s, O, cZ, c0, P, c1 int32
	var c2, Q, c3, c4, R, c5, c6, S, c7, c8, T, c9, da, U, db, dc int32
	var A int32
	var aC, ez, eA, eB, eC int64
	_, _, _ = dv, dM, dP
	V = 0
	dd = m.G0
	b = dd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	B = m.G1
	ez = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if l3 == V {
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
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80351
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bt = o + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	if l2 < 1 {
		goto ac
	}
	bu = 6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	if l2 < 1 {
		goto ae
	}
	bv = o + 21920
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, o+104287, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bI = m.G1
	Fn5366(m, bI+78071, 23, bI+1486)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
B:
	bK = 0
	if bK <= bJ {
		goto ag
	}
	d = 55
a:
	cY = m.G1
	Fn5366(m, cY+78071, d, cY+1486)
	a = m.M
	s = bK
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		A = s
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		A = s
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		A = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	A = s
	goto c
ah:
	dQ = m.Env.PyObject_SetAttr(m, c, br, t)
	a = m.M
	bJ = dQ
	goto B
d:
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[36])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bs == 0 {
		goto ah
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, t)
	a = m.M
	bJ = dL
	goto B
u:
	switch l2 + -1 {
	case 0:
		a8 = V
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto ai
	default:
		goto Z
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
v:
	ad = 0
	de = m.G1
	df = Fn5454(m, l3, l1+l2<<2, b+64, ad, b+96, l2, W, de+80351, ad)
	a = m.M
	if df < ad {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		ae = aJ
		goto aj
	}
	dg = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aK {
		goto ak
	}
	dh = m.G10
	*(*int32)(unsafe.Add(a, uint32(dh))) = aK + 1
ak:
	aL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	ae = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		af = aM
		goto al
	}
	di = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aN {
		goto am
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	af = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		ag = aP
		goto an
	}
	dk = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aQ {
		goto ao
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	ag = aR
an:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		ah = aS
		goto ap
	}
	dm = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aT {
		goto aq
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aT + 1
aq:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	ah = aU
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		ai = aV
		goto ar
	}
	do = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aW {
		goto as
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aW + 1
as:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ai = aX
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY != 0 {
		aj = aY
		goto at
	}
	dq = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aZ {
		goto au
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aZ + 1
au:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	aj = a0
at:
	if l2 != 0 {
		t = ae
		F = af
		u = ag
		v = ah
		G = ai
		w = aj
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ds != 0 {
		t = ae
		F = af
		u = ag
		v = ah
		G = ai
		w = aj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104833
	dt = m.G12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, C+104287, b+32)
	a = m.M
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto w
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto x
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto z
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto A
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		ap = a8
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = dw
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if ap != 0 {
		aq = ap
		goto aC
	}
	dx = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ba {
		goto aD
	}
	dy = m.G10
	*(*int32)(unsafe.Add(a, uint32(dy))) = ba + 1
aD:
	bb = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	aq = bb
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		ar = bc
		goto aE
	}
	dz = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bd {
		goto aF
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bd + 1
aF:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	ar = be
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf != 0 {
		as = bf
		goto aG
	}
	dB = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bg {
		goto aH
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = bg + 1
aH:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	as = bh
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi != 0 {
		at = bi
		goto aI
	}
	dD = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bj {
		goto aJ
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bj + 1
aJ:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	at = bk
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl != 0 {
		au = bl
		goto aK
	}
	dF = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bm {
		goto aL
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = bm + 1
aL:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	au = bn
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		t = aq
		F = ar
		u = as
		v = at
		G = au
		w = bo
		goto d
	}
	dH = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bp {
		goto aM
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bp + 1
aM:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	t = aq
	F = ar
	u = as
	v = at
	G = au
	w = bq
	goto d
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	a8 = E
	goto D
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	goto E
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto F
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	goto G
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	goto H
aa:
	bt = o + 5883
	goto ab
ac:
	bu = 1
	goto ad
ae:
	bv = o + 104833
	goto af
ag:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[38])))
	dS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dR, av, dS)
	a = m.M
	if x == 0 {
		goto aS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		f = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
	f = x
I:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dX = m.G21
	if dW == dX {
		goto aT
	}
	bT = b + 68
	p = 0
	y = f
	bU = -2147483648
aU:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	i = Fn5362(m, y, bT, bU, ay)
	a = m.M
	if p == ay {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if i != 0 {
		goto aV
	}
	d = 56
	goto a
aS:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto K
	}
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aW
	}
	d = 56
	goto a
K:
	bO = Fn5368(m, av)
	a = m.M
	if bO != 0 {
		f = bO
		goto I
	}
	d = 56
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aX:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bT = b + 64
	p = ax
	y = aw
	bU = 1
	goto aU
aV:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[39])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+76))
	if b0 == 0 {
		goto aZ
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, i)
	a = m.M
	b1 = d0
a0:
	if 0 <= b1 {
		goto a1
	}
	q = i
	r = 56
s:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		d = r
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		d = r
		goto a
	}
	cW = q
	cX = r
a2:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto a
aZ:
	d1 = m.Env.PyObject_SetAttr(m, c, bZ, i)
	a = m.M
	b1 = d1
	goto a0
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	b4 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[40])))
	d3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, d2, az, d3)
	a = m.M
	if z == 0 {
		goto a3
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		g = z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b5 + 1
	g = z
N:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = m.G21
	if d7 == d8 {
		goto a4
	}
	e = 0
	h = g
	cc = b + 68
	cd = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d9 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[41])))
	if j == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ce + 1
a7:
	k = m.Env.PyObject_Vectorcall(m, h, cc, cd, j)
	a = m.M
	if e == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if k != 0 {
		goto a8
	}
	d = 57
	goto a
a3:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto Q
	}
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, b6, d5)
	a = m.M
	if d6 != 0 {
		goto a9
	}
	d = 57
	goto a
Q:
	b7 = Fn5368(m, az)
	a = m.M
	if b7 != 0 {
		g = b7
		goto N
	}
	d = 57
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
a4:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b8 + 1
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	e = aB
	h = aA
	cc = b + 64
	cd = 2
	goto a5
a6:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	cQ = 57
	if e == 0 {
		d = cQ
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		d = cQ
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	cT = 57
	if cS != 0 {
		d = cT
		goto a
	}
	cW = e
	cX = cT
	goto a2
a8:
	ea = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[42])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if cm == 0 {
		goto bc
	}
	ec = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, k)
	a = m.M
	cn = ec
bd:
	if 0 <= cn {
		goto be
	}
	q = k
	r = 57
	goto s
bc:
	ed = m.Env.PyObject_SetAttr(m, c, cl, k)
	a = m.M
	cn = ed
	goto bd
be:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	ee = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[43])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ef)+76))
	if cr == 0 {
		goto bf
	}
	eg = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, c, cq, w)
	a = m.M
	cs = eg
bg:
	if 0 <= cs {
		goto bh
	}
	d = 58
	goto a
bf:
	eh = m.Env.PyObject_SetAttr(m, c, cq, w)
	a = m.M
	cs = eh
	goto bg
bh:
	ei = m.G5
	if v != ei {
		goto bi
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct != 0 {
		l = ct
		goto U
	}
	d = 59
	goto a
U:
	ek = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[44])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(el)+76))
	if cx == 0 {
		goto bj
	}
	em = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, l)
	a = m.M
	cy = em
bk:
	if 0 <= cy {
		goto bl
	}
	q = l
	r = 59
	goto s
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	ej = m.G11
	cv = Fn5362(m, ej, b+68, -2147483647, cu)
	a = m.M
	if cv != 0 {
		l = cv
		goto U
	}
	d = 59
	goto a
bj:
	en = m.Env.PyObject_SetAttr(m, c, cw, l)
	a = m.M
	cy = en
	goto bk
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	eo = m.G5
	if u != eo {
		goto bm
	}
	cB = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cB != 0 {
		n = cB
		goto W
	}
	d = 60
	goto a
W:
	ep = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[45])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cE == 0 {
		goto bn
	}
	er = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, n)
	a = m.M
	cF = er
bo:
	if 0 <= cF {
		goto bp
	}
	q = n
	r = 60
	goto s
bm:
	cC = m.Env.PySequence_List(m, u)
	a = m.M
	if cC != 0 {
		n = cC
		goto W
	}
	d = 60
	goto a
bn:
	es = m.Env.PyObject_SetAttr(m, c, cD, n)
	a = m.M
	cF = es
	goto bo
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	et = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[46])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if cJ == 0 {
		goto bq
	}
	ev = m.G5
	ew = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, ev)
	a = m.M
	cK = ew
br:
	if 0 <= cK {
		goto bs
	}
	d = 61
	goto a
bq:
	ex = m.G5
	ey = m.Env.PyObject_SetAttr(m, c, cI, ex)
	a = m.M
	cK = ey
	goto br
bs:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		s = cL
		goto C
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	s = cN
	goto C
}
func Fn6115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, eC, b, g, bH, bI, p, bJ, bK, eD, bb, bc, bL, bM, bN, eE int32
	var eF, s, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aB, bY, aC, eG int32
	var eH, eI, l, bZ, eJ, bd, eK, Z, b0, b1, eL, eM, eN, b2, r, b3 int32
	var b4, x, b5, eO, b6, eP, eQ, b7, eR, eS, eT, eU, b8, c, b9, ca int32
	var cb, cc, cd, d, ce, eV, cf, eW, cg, eX, eY, h, ch, ci, eZ, e0 int32
	var cj, ck, cl, aD, aE, e1, cm, e2, be, aF, aG, aH, cn, aI, f, aa int32
	var co, t, i, j, e3, e4, cp, e5, bf, cq, bg, cr, cs, bh, bi, ct int32
	var cu, e6, e7, e8, cv, cw, cx, cy, cz, cA, cB, cC, cD, e9, fa, P int32
	var cE, cF, y, cG, cH, fb, cI, fc, cJ, fd, fe, cK, cL, cM, cN, ff int32
	var cO, fg, cP, fh, fi, q, cQ, cR, fj, fk, aJ, cS, bj, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, bk, c1, bl, e, aK, c2, fl, fm, c3, c4, aL int32
	var c5, fn, c6, bm, c7, c8, ab, fo, fp, fq, fr, bn, c9, da, fs, ft int32
	var fu, aM, db, bo, dc, dd, bp, de, ac, ad, df, dg, n, dh, di, fv int32
	var bq, z, ae, dj, fw, fx, dk, dl, dm, dn, do, k, o, dp, dq, dr int32
	var ds, dt, du, fy, fz, Q, dv, dw, dx, dy, dz, dA, dB, dC, u, dD int32
	var dE, fA, br, fB, fC, dF, dG, bs, dH, bt, bu, dI, dJ, dK, dL, fD int32
	var dM, dN, fE, fF, fG, dO, dP, dQ, aN, dR, aO, aP, aQ, aR, af, bv int32
	var bw, bx, by, bz, dS, dT, ag, ah, ai, aj, ak, aS, al, dU, dV, dW int32
	var dX, dY, dZ, d0, bA, bB, bC, bD, bE, d1, d2, d3, d4, d5, d6, bF int32
	var R, S, T, U, A, V, W, X, Y, d7, d8, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, d9, ea, am, an, ao, ap, aq, ar, as, a1, a2, a3, a4 int32
	var a5, a6, a7, eb, ec, at, au, a8, B, C, D, ed, ee, ef, eg, eh int32
	var ei, ej, bG, av, aw, ax, ay, az, aA, ek, el, E, F, G, H, I int32
	var em, en, v, J, K, L, a9, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ba, fH, fI, fJ, ex, ey, ez, eA, eB, N, O int32
	var fK int64
	_, _, _, _, _ = eI, fr, fu, fG, fJ
	w = 0
	eC = m.G0
	b = eC - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == w {
		N = b
		O = w
		goto b
	}
	bH = 1
	if bH < l2 {
		goto am
	}
	bI = bH
an:
	p = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if p != 0 {
		goto ao
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		N = b
		O = w
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK == 0 {
		eu = b
		ev = w
		ew = g
		goto A
	}
	N = b
	O = w
b:
	m.G0 = N + 112
	return O
a:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto B
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	eB = m.G1
	Fn5898(m, eB+52165, 391, eB+1745)
	a = m.M
	N = b
	O = w
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 52247
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 104833
	fH = m.G12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ba+104287, b+80)
	a = m.M
	goto a
A:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	N = eu
	O = ev
	goto b
ao:
	eD = m.G1
	fK = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fK
	if l3 == 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb < 0 {
		goto a
	}
	if bb == 0 {
		goto E
	}
	if l2 == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
ap:
	bM = 1
	if l2 < bM {
		goto ar
	}
	bN = bM
as:
	eE = m.G1
	eF = Fn6017(m, l3, l1+l2<<2, b+104, g, b+100, bN, bb, eE+52247, 1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF < 0 {
		goto at
	}
	if 0 < l2 {
		l = s
		goto i
	}
	bO = (1 - l2) & 7
	if bO == 0 {
		bT = l2
		goto au
	}
	bP = l2
	bQ = bO
av:
	if s == 0 {
		goto D
	}
	bR = bP + 1
	bS = bQ + -1
	if bS != 0 {
		bP = bR
		bQ = bS
		goto av
	}
	bT = bR
au:
	if uint32(l2+6) < 7 {
		l = s
		goto i
	}
	bU = bT + -1
aw:
	if s == 0 {
		goto D
	}
	bV = bU + 8
	if bV != 0 {
		bU = bV
		goto aw
	}
	l = s
i:
	bZ = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	bd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49])))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bd, eK)
	a = m.M
	if Z == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		r = Z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	r = Z
F:
	b3 = 396
	b4 = 0
	x = m.Env.PyDict_Copy(m, g)
	a = m.M
	if x != 0 {
		goto ay
	}
	b5 = 0
	bA = b4
	bB = b5
	bC = b5
	bD = b3
	bE = r
G:
	d1 = bA
	d2 = bB
	d3 = bC
	d4 = bD
	d5 = bE
	d6 = 0
az:
	bF = 0
	R = d1
	S = d2
	T = d3
	U = d4
	A = d5
	V = d6
	W = bF
	X = bF
	Y = bF
c:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto H
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if S == 0 {
		am = R
		an = T
		ao = U
		ap = V
		aq = W
		ar = X
		as = Y
		goto j
	}
	aT = R
	aU = S
	aV = T
	aW = U
	aX = V
	aY = W
	aZ = X
	a0 = Y
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d9 {
		am = aT
		an = aV
		ao = aW
		ap = aX
		aq = aY
		ar = aZ
		as = a0
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea
	if ea != 0 {
		am = aT
		an = aV
		ao = aW
		ap = aX
		aq = aY
		ar = aZ
		as = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	am = aT
	an = aV
	ao = aW
	ap = aX
	aq = aY
	ar = aZ
	as = a0
j:
	if ap == 0 {
		at = am
		au = an
		a8 = ao
		B = aq
		C = ar
		D = as
		goto k
	}
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	a7 = as
aB:
	eb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eb {
		at = a1
		au = a2
		a8 = a3
		B = a5
		C = a6
		D = a7
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ec
	if ec != 0 {
		at = a1
		au = a2
		a8 = a3
		B = a5
		C = a6
		D = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	at = a1
	au = a2
	a8 = a3
	B = a5
	C = a6
	D = a7
k:
	if C == 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto l
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	ej = m.G1
	Fn5898(m, ej+52165, a8, ej+1745)
	a = m.M
	bG = 0
	if au == bG {
		E = at
		F = b
		G = bG
		H = g
		I = p
		goto o
	}
	av = at
	aw = au
	ax = b
	ay = bG
	az = g
	aA = p
I:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		E = av
		F = ax
		G = ay
		H = az
		I = aA
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		E = av
		F = ax
		G = ay
		H = az
		I = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	E = av
	F = ax
	G = ay
	H = az
	I = aA
o:
	if E == 0 {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		v = F
		J = G
		K = H
		L = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = F
	J = G
	K = H
	L = I
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if a9 == 0 {
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		goto p
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ep
	if ep != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = er
	if er != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	es = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < es {
		N = v
		O = J
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = et
	if et != 0 {
		N = v
		O = J
		goto b
	}
	eu = v
	ev = J
	ew = K
	goto A
am:
	bI = l2
	goto an
E:
	if l2 < 1 {
		goto aC
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bY + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	l = aB
	goto i
ar:
	bN = l2
	goto as
at:
	if s == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 52247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 104833
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aC+104287, b)
	a = m.M
	goto a
e:
	bA = b4
	bB = x
	bC = 0
	bD = b3
	bE = r
	goto G
K:
	d0 = 0
	a1 = dW
	a2 = c
	a3 = dX
	a4 = dY
	a5 = dZ
	a6 = d0
	a7 = d0
	goto aB
L:
	aS = 397
	al = 0
	if ah == al {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		R = al
		S = ag
		T = c
		U = aS
		A = f
		V = d
		W = ai
		X = aj
		Y = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = al
	S = ag
	T = c
	U = aS
	A = f
	V = d
	W = ai
	X = aj
	Y = ak
	goto c
q:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	ag = bv
	ah = bw
	ai = bx
	aj = by
	ak = bz
	goto L
r:
	if j == 0 {
		ag = aO
		ah = i
		ai = aP
		aj = aQ
		ak = aR
		goto L
	}
	af = j
	bv = aO
	bw = i
	bx = aP
	by = aQ
	bz = aR
	goto q
f:
	dR = 0
	aO = e
	aP = dR
	aQ = aN
	aR = dR
	goto r
N:
	dQ = 0
	aO = dQ
	aP = dQ
	aQ = dO
	aR = dP
	goto r
O:
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	fD = Fn6026(m)
	a = m.M
	if fD != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	dM = m.G1
	if z != 0 {
		goto aF
	}
	dN = 21920
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM + dN
	fE = m.G22
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, dM+45284, b+64)
	a = m.M
aE:
	dO = z
	dP = 0
	goto N
s:
	dI = 0
	af = k
	bv = bt
	bw = o
	bx = bu
	by = dI
	bz = dI
	goto q
Q:
	dH = m.G1
	Fn5898(m, dH+52165, 396, dH+1745)
	a = m.M
	v = b
	J = 0
	K = g
	L = p
	goto d
ax:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aH
	}
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, b1, eM)
	a = m.M
	if eN == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	b2 = Fn5901(m, bd)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	r = b2
	goto F
ay:
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	if b6 == 0 {
		goto aI
	}
	eP = m.G1
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+11065)
	a = m.M
	if eQ != 0 {
		goto e
	}
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, r, p, x)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		c = b7
		goto R
	}
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto e
	}
	eS = m.G1
	eT = m.G19
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+43629)
	a = m.M
	goto e
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	cd = 0
	d = m.Env.PyList_New(m, cd)
	a = m.M
	if d != 0 {
		goto aJ
	}
	ce = m.G1
	Fn5898(m, ce+52165, 397, ce+1745)
	a = m.M
	av = cd
	aw = c
	ax = b
	ay = 0
	az = g
	aA = p
	goto I
aI:
	b8 = m.Env.PyObject_Call(m, r, p, x)
	a = m.M
	if b8 == 0 {
		goto e
	}
	c = b8
	goto R
aJ:
	eV = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[50])))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cg == 0 {
		goto aK
	}
	eX = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, l, cf)
	a = m.M
	h = eX
aL:
	if h != 0 {
		goto aM
	}
	ch = 0
	dW = ch
	dX = 397
	dY = d
	dZ = ch
	goto K
aK:
	eY = m.Env.PyObject_GetAttr(m, l, cf)
	a = m.M
	h = eY
	goto aL
aM:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = m.G32
	if ci == eZ {
		goto aN
	}
	e0 = m.G31
	if ci != e0 {
		goto aO
	}
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if cj <= 1073741823 {
		goto aP
	}
	aI = 0
	f = h
	aa = 0
t:
	co = 0
	t = aI
	i = co
	j = co
u:
	if aa != 0 {
		goto aQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G32
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 != e4 {
		goto aR
	}
	if cp <= t {
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e5+t<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cq < 1073741824 {
		cs = cq
		bh = bf
		goto U
	}
	bi = bf
V:
	e = bi
	aK = t + 1
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G31
	if c2 == fl {
		goto aT
	}
	fm = m.G32
	if c2 != fm {
		goto aU
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c3 != 2 {
		ab = c3
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c5 {
		c6 = c4
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c5 + 1
	fn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = fn
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c7 <= 1073741823 {
		dd = aL
		bp = bm
		de = c7
		goto X
	}
	ac = aL
	ad = bm
Y:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		k = ac
		o = ad
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg == 0 {
		dm = ac
		dn = e
		do = ad
		goto Z
	}
	k = ac
	o = ad
h:
	if j == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto w
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
aW:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, fz, b+104, int32(-2147483647), du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aa
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if Q != 0 {
		goto aX
	}
	dx = 0
	bt = dx
	bu = dx
	goto s
ab:
	if 1073741823 < be {
		aI = aF
		f = aG
		aa = aH
		goto t
	}
	cn = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		aI = aF
		f = aG
		aa = aH
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aI = aF
	f = aG
	aa = aH
	goto t
aO:
	aD = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aD != 0 {
		goto aY
	}
	aE = 0
	aT = aE
	aU = h
	aV = c
	aW = 397
	aX = d
	aY = aE
	aZ = aE
	a0 = aE
	goto aA
aP:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	cl = 0
	be = ck
	aF = cl
	aG = h
	aH = cl
	goto ab
aY:
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	if cm == 0 {
		d1 = 0
		d2 = h
		d3 = c
		d4 = 397
		d5 = aD
		d6 = d
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	be = e2
	aF = -1
	aG = aD
	aH = cm
	goto ab
g:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if j == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
aZ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	P = m.Env.PyObject_VectorcallMethod(m, fa, b+104, int32(-2147483647), cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if P != 0 {
		goto a0
	}
	bk = 398
ae:
	c1 = m.G1
	Fn5898(m, c1+52165, bk, c1+1745)
	a = m.M
	bl = 0
af:
	av = d
	aw = c
	ax = b
	ay = bl
	az = g
	aA = p
	goto I
aQ:
	ct = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ct != 0 {
		e = ct
		aK = t
		goto aS
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto g
	}
	e6 = m.G23
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = Fn5933(m, cu, e7)
	a = m.M
	if e8 != 0 {
		goto a1
	}
	cv = 0
	dO = cv
	dP = cv
	goto N
U:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
	bi = bh
	goto V
aR:
	if cp <= t {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cr {
		bi = bg
		goto V
	}
	cs = cr
	bh = bg
	goto U
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
a0:
	y = m.Env.PyNumber_Add(m, d, P)
	a = m.M
	if y == 0 {
		dW = d
		dX = 398
		dY = P
		dZ = 0
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	fb = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[50])))
	fc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cJ == 0 {
		goto a2
	}
	fd = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, l, cI, y)
	a = m.M
	cK = fd
a3:
	cL = 0
	if cL <= cK {
		goto a4
	}
	bA = d
	bB = cL
	bC = c
	bD = 398
	bE = y
	goto G
a2:
	fe = m.Env.PyObject_SetAttr(m, l, cI, y)
	a = m.M
	cK = fe
	goto a3
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	ff = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[53])))
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cP == 0 {
		goto a5
	}
	fh = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, l, cO)
	a = m.M
	q = fh
a6:
	cQ = 399
	if q == 0 {
		bk = cQ
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cR + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aJ = m.Env.PyObject_VectorcallMethod(m, fk, b+104, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto z
	}
	bj = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		cU = bj
		goto a8
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT
a8:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aJ == 0 {
		bk = cQ
		goto ae
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < cZ {
		bl = cY
		goto af
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	bl = c0
	goto af
a5:
	fi = m.Env.PyObject_GetAttr(m, l, cO)
	a = m.M
	q = fi
	goto a6
Z:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	k = dm
	o = do
	goto h
aU:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto a9
	}
	aN = 0
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(bp))) = de + 1
	ac = dd
	ad = bp
	goto Y
ba:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < db {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = db + 1
bb:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dc {
		ac = aM
		ad = bo
		goto Y
	}
	dd = aM
	bp = bo
	de = dc
	goto X
W:
	if ab < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fo = m.G1
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+104371, b+32)
	a = m.M
	aN = 0
	goto f
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c8 == 2 {
		goto ba
	}
	ab = c8
	goto W
bc:
	bn = 0
	if ab < bn {
		aN = bn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	c9 = m.G1
	if ab == 1 {
		goto bd
	}
	da = 21920
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9 + da
	fs = m.G22
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, c9+45284, b+48)
	a = m.M
	aN = bn
	goto f
bd:
	da = 104833
	goto be
a9:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	z = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if z == 0 {
		dJ = 0
		goto O
	}
	ae = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ae == 0 {
		dJ = 1
		goto O
	}
	dj = 0
	fw = m.T0[bq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fx = Fn6023(m, fw, 2)
	a = m.M
	if !(dj <= fx) {
		aO = dj
		aP = n
		aQ = z
		aR = ae
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		k = z
		o = ae
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		k = z
		o = ae
		goto h
	}
	dm = z
	dn = n
	do = ae
	goto Z
aX:
	dy = 0
	dz = m.Env.PySequence_Contains(m, Q, k)
	a = m.M
	if dz < dy {
		bt = Q
		bu = dy
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto ak
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if dz != 0 {
		t = aK
		i = o
		j = k
		goto u
	}
	dC = 0
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		bt = 0
		bu = dC
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dE + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	fA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(fA <= br) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = br + 1
		fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(fB+br<<2))) = u
		t = aK
		i = o
		j = k
		goto u
	}
	fC = m.Env.PyList_Append(m, d, u)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bs = 0
	if fC == bs {
		t = aK
		i = o
		j = k
		goto u
	}
	af = k
	bv = u
	bw = o
	bx = dC
	by = bs
	bz = bs
	goto q
aF:
	dN = 104833
	goto aG
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bG, eb, ak, bH, a4, bI, a5, bJ, a6, ec, ed, a7, bK, a8 int32
	var bL, al, ee, ef, eg, a9, eh, ei, bM, ba, bb, bN, ej, bO, bP, bc int32
	var D, E, ek, el, em, en, bQ, F, bR, G, bd, eo, ep, l, bS, bT int32
	var bU, am, bV, bW, eq, er, bX, L, bY, be, bZ, b0, b1, N, b2, d int32
	var bf, es, bg, b3, et, eu, bh, ev, b4, ew, b5, ex, ey, g, bi, b6 int32
	var ez, eA, b7, b8, b9, an, ca, cb, cc, cd, eB, ce, cf, eC, ao, bj int32
	var ap, aq, cg, e, ar, O, bk, j, r, c, s, o, t, h, u, i int32
	var v, eD, eE, ch, eF, bl, ci, bm, cj, bn, ck, bo, cl, cm, eG, eH int32
	var eI, bp, cn, co, cp, cq, bq, cr, cs, br, as, H, bs, eJ, eK, w int32
	var ct, cu, cv, eL, cw, eM, cx, eN, eO, x, cy, cz, cA, eP, cB, cC int32
	var cD, eQ, bt, cE, cF, cG, cH, cI, cJ, f, at, cK, eR, eS, cL, cM int32
	var au, cN, eT, cO, bu, cP, cQ, P, eU, eV, eW, eX, bv, cR, cS, eY int32
	var eZ, e0, av, cT, bw, cU, cV, cW, bx, Q, R, cX, cY, k, cZ, c0 int32
	var e1, by, q, S, c1, e2, e3, c2, c3, c4, c5, c6, n, p, c7, c8 int32
	var c9, da, db, dc, dd, de, e4, e5, I, bz, df, dg, dh, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, di, dj, fe, J, K, dk, dl, dm, dn, do, aw int32
	var dp, ff, fg, dq, ax, ay, az, aA, aB, aC, aD, bA, dr, ds, dt, bB int32
	var fh, du, dv, fi, fj, fk, aE, dw, bC, bD, bE, dx, dy, dz, dA, bF int32
	var T, U, V, W, X, Y, Z, aa, ab, dB, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, dC, dD, y, z, aP, A, aQ, aR, aS, B, C, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, aT, aU, aV, aW, aX, aY, dO int32
	var ac, ad, ae, af, ag, ah, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aZ, dZ, d0, a0, d1, d2, ai, a1, fl, fm, fn, a2, d3, d4, a3, d5 int32
	var d6, d7, aj int32
	var fo, fp, fq, d8, d9 int64
	var fr float64
	_, _, _, _, _ = eg, eX, e0, fk, fn
	ea = m.G0
	b = ea - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	fo = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	if l3 == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto c
	}
	if ak == 0 {
		goto H
	}
	bH = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto I
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 21920
	ee = m.G12
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+104287, b+48)
	a = m.M
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d5 {
		goto k
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d6
	if d6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
k:
	d7 = m.G1
	Fn5898(m, d7+91291, 624, d7+1745)
	a = m.M
	aj = 0
e:
	m.G0 = b + 128
	return aj
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 21920
	fl = m.G12
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, a1+104287, b+80)
	a = m.M
	goto c
af:
	ai = D + 2
	goto a
ag:
	ai = D + 3
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bR + 1
ah:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	l = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), bd)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bU = 628
	if l != 0 {
		goto ai
	}
	am = 0
	aT = am
	aU = am
	aV = bU
	aW = bd
	aX = am
	aY = am
l:
	dO = m.G1
	Fn5898(m, dO+91291, aV, dO+1745)
	a = m.M
	ac = 0
	ad = aT
	ae = aU
	af = aW
	ag = aX
	ah = aY
aj:
	if ad == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dQ
	if dQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	if ah == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto n
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dS
	if dS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ae == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		aj = ac
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d1 {
		aj = ac
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d2
	if d2 != 0 {
		aj = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aj = ac
	goto e
K:
	bM = (2 - l2) & 3
	if bM == 0 {
		bc = l2
		goto ak
	}
	ba = l2
	bb = b + 120 + l2<<2
	bN = bM
al:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ej == 0 {
		ai = ba
		goto a
	}
	bO = ba + 1
	bP = bN + -1
	if bP != 0 {
		ba = bO
		bb = bb + 4
		bN = bP
		goto al
	}
	bc = bO
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = bc
	E = b + 120 + bc<<2
am:
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	if ek == 0 {
		ai = D
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if el != 0 {
		goto an
	}
	ai = D + 1
	goto a
ac:
	a9 = 0
	eh = m.G1
	ei = Fn6017(m, l3, bH, b+104, a9, b+120, l2, ak, eh+91374, a9)
	a = m.M
	if ei < a9 {
		goto c
	}
	goto K
H:
	if l2 != 2 {
		goto ae
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto f
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = 0
	ec = m.G1
	ed = Fn6017(m, l3, bH, b+104, a6, b+120, l2, ak, ec+91374, a6)
	a = m.M
	if ed < a6 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto K
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	goto I
an:
	em = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if em == 0 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if en == 0 {
		goto ag
	}
	bQ = D + 4
	if bQ != 2 {
		D = bQ
		E = E + 16
		goto am
	}
	goto f
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
as:
	bW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	bX = 0
	L = m.Env.PyObject_VectorcallMethod(m, er, b+104, int32(-2147483646), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto s
	}
	be = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		b0 = be
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ
at:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	N = 0
	if L == N {
		aT = N
		aU = N
		aV = bU
		aW = bX
		aX = N
		aY = N
		goto l
	}
	b2 = 0
	d = m.Env.PyList_New(m, b2)
	a = m.M
	if d == 0 {
		bf = 0
		aT = L
		aU = bf
		aV = 630
		aW = b2
		aX = bf
		aY = bf
		goto l
	}
	es = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[60])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		bh = bg
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[60])))
	bh = eu
au:
	ev = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[50])))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b5 == 0 {
		goto av
	}
	ex = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, G, b4)
	a = m.M
	g = ex
aw:
	if g != 0 {
		goto ax
	}
	bi = 0
	cb = bi
	cc = bi
	cd = bi
ay:
	dx = cb
	dy = 0
	dz = cc
	dA = cd
az:
	bF = 0
	T = dx
	U = dy
	V = bh
	W = bF
	X = dz
	Y = bF
	Z = bF
	aa = 0
	ab = dA
t:
	dB = 631
	if V == 0 {
		y = T
		z = U
		aP = W
		A = X
		aQ = dB
		aR = Y
		aS = Z
		B = aa
		C = ab
		goto u
	}
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = dB
	aL = Y
	aM = Z
	aN = aa
	aO = ab
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		y = aF
		z = aG
		aP = aI
		A = aJ
		aQ = aK
		aR = aL
		aS = aM
		B = aN
		C = aO
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		y = aF
		z = aG
		aP = aI
		A = aJ
		aQ = aK
		aR = aL
		aS = aM
		B = aN
		C = aO
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	y = aF
	z = aG
	aP = aI
	A = aJ
	aQ = aK
	aR = aL
	aS = aM
	B = aN
	C = aO
u:
	if z == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto v
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	aT = L
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	aY = d
	goto l
av:
	ey = m.Env.PyObject_GetAttr(m, G, b4)
	a = m.M
	g = ey
	goto aw
g:
	bk = 0
	r = bk
	s = bh
	t = ar
	u = bk
	v = bk
	j = r
	c = s
	o = t
	h = u
	i = v
A:
	if O != 0 {
		goto aB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = m.G32
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eD != eE {
		goto aC
	}
	if ch <= o {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(eF+o<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ci < 1073741824 {
		bn = bl
		ck = ci
		goto L
	}
	bo = bl
M:
	f = bo
	at = o + 1
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G31
	if cK == eR {
		goto aE
	}
	eS = m.G32
	if cK != eS {
		goto aF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		P = cL
		goto N
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		cO = cM
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cN + 1
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = eT
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cP <= 1073741823 {
		cV = au
		cW = cP
		bx = bu
		goto O
	}
	Q = au
	R = bu
P:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		n = Q
		p = R
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY == 0 {
		c4 = f
		c5 = Q
		c6 = R
		goto Q
	}
	n = Q
	p = R
i:
	if i == 0 {
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto B
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
aH:
	if j == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = m.G28
	e5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[61])))
	if de != e4 {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz&1 == 0 {
		goto aJ
	}
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		K = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df + 1
	K = I
R:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	dm = 0
	dn = Fn6025(m, n, L)
	a = m.M
	if dm <= dn {
		goto aK
	}
	dq = 632
aL:
	ax = dm
	ay = e
	az = K
	aA = c
	aB = dq
	aC = p
	aD = n
E:
	bA = 0
	aF = ax
	aG = ay
	aH = az
	aI = aA
	aJ = bA
	aK = aB
	aL = aC
	aM = aD
	aN = bA
	aO = bA
	goto aA
T:
	if 1073741823 < bj {
		e = ao
		ar = ap
		O = aq
		goto g
	}
	cg = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		e = ao
		ar = ap
		O = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ao
	ar = ap
	O = aq
	goto g
aM:
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	if ce != 0 {
		goto aN
	}
	cf = 0
	dx = g
	dy = an
	dz = cf
	dA = cf
	goto az
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = m.G32
	if b6 == ez {
		goto aO
	}
	eA = m.G31
	if b6 != eA {
		goto aP
	}
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b7 <= 1073741823 {
		goto aQ
	}
	e = g
	ar = 0
	O = 0
	goto g
aP:
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if an != 0 {
		goto aM
	}
	ca = 0
	cb = g
	cc = ca
	cd = ca
	goto ay
aQ:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	b9 = 0
	ao = g
	bj = b8
	ap = b9
	aq = b9
	goto T
aN:
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = an
	bj = eC
	ap = -1
	aq = ce
	goto T
F:
	T = 0
	U = e
	V = c
	W = j
	X = bC
	Y = h
	Z = i
	aa = bD
	ab = bE
	goto t
j:
	dw = 0
	T = f
	U = e
	V = c
	W = j
	X = dw
	Y = h
	Z = i
	aa = aE
	ab = dw
	goto t
U:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bB = 0
	fh = Fn6026(m)
	a = m.M
	if fh == bB {
		goto aR
	}
	bC = q
	bD = bB
	bE = 0
	goto F
aS:
	dq = 633
	goto aL
h:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		cs = bq
		goto aT
	}
	cr = bq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = cr
aT:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br < 1 {
		bt = cs
		cE = j
		goto aU
	}
	as = br
	H = j
	bs = br<<2 + -4
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as <= eJ {
		goto aW
	}
	cD = H
aX:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = eQ
	cE = cD
aU:
	if 1073741823 < bt {
		goto Y
	}
	cF = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		cJ = cG
		goto aY
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	cJ = cI
aY:
	ac = cJ
	ad = L
	ae = cE
	af = h
	ag = i
	ah = d
	goto aj
aB:
	cl = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cl != 0 {
		f = cl
		at = o
		goto aD
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto h
	}
	eG = m.G23
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn5933(m, cm, eH)
	a = m.M
	if eI != 0 {
		goto aZ
	}
	bp = 0
	bC = bp
	bD = bp
	bE = bp
	goto F
L:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ck + 1
	bo = bn
	goto M
aC:
	if ch <= o {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16+o<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cj {
		bo = bm
		goto M
	}
	bn = bm
	ck = cj
	goto L
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a0:
	cD = w
	goto aX
aW:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(eK+bs)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ct + 1
a1:
	if H == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	eL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[50])))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cx == 0 {
		goto a2
	}
	eN = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, G, cw)
	a = m.M
	x = eN
a3:
	cy = 636
	if x != 0 {
		goto a4
	}
	cz = 0
	ax = cz
	ay = cz
	az = d
	aA = w
	aB = cy
	aC = h
	aD = i
	goto E
a2:
	eO = m.Env.PyObject_GetAttr(m, G, cw)
	a = m.M
	x = eO
	goto a3
a4:
	cA = 0
	eP = m.Env.PyObject_DelItem(m, x, w)
	a = m.M
	if !(cA <= eP) {
		ax = cA
		ay = x
		az = d
		aA = w
		aB = cy
		aC = h
		aD = i
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if 1 < uint32(as) {
		as = as + -1
		H = w
		bs = bs + -4
		goto aV
	}
	goto a0
Q:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	n = c5
	p = c6
	goto i
aF:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto a5
	}
	aE = 0
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cW + 1
	Q = cV
	R = bx
	goto P
a6:
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cT + 1
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= cU {
		Q = av
		R = bw
		goto P
	}
	cV = av
	cW = cU
	bx = bw
	goto O
N:
	if P < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = m.G1
	eV = m.G22
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+104371, b)
	a = m.M
	aE = 0
	goto j
aE:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto a6
	}
	P = cQ
	goto N
a8:
	bv = 0
	if P < bv {
		aE = bv
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cR = m.G1
	if P == 1 {
		goto a9
	}
	cS = 21920
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR + cS
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, cR+45284, b+16)
	a = m.M
	aE = bv
	goto j
a9:
	cS = 104833
	goto ba
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	q = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if q == 0 {
		dr = 0
		goto U
	}
	S = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if S == 0 {
		dr = 1
		goto U
	}
	c1 = 0
	e2 = m.T0[by].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e3 = Fn6023(m, e2, 2)
	a = m.M
	if e3 < c1 {
		T = c1
		U = e
		V = c
		W = j
		X = q
		Y = h
		Z = i
		aa = S
		ab = k
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		n = q
		p = S
		goto i
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		n = q
		p = S
		goto i
	}
	c4 = k
	c5 = q
	c6 = S
	goto Q
b:
	if J != 0 {
		K = J
		goto R
	}
	ax = 0
	ay = e
	az = c
	aA = c
	aB = 631
	aC = p
	aD = n
	goto E
bb:
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dg != 0 {
		goto bc
	}
	dj = di
bd:
	fe = m.Env.PyLong_FromLong(m, dj+1)
	a = m.M
	J = fe
	goto b
aI:
	fb = m.G29
	if de != fb {
		goto be
	}
	fr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fc = m.Env.PyFloat_FromDouble(m, base.F64_add(fr, float64(1)))
	a = m.M
	J = fc
	goto b
aJ:
	dg = bz & 2
	dh = int32(uint32(bz) >> 3)
	if dh == 1 {
		goto bb
	}
	if dh != 2 {
		goto bf
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	d8 = fp<<30 | fq
	if dg != 0 {
		goto bg
	}
	d9 = d8
bh:
	e6 = m.Env.PyLong_FromLongLong(m, d9+1)
	a = m.M
	J = e6
	goto b
bf:
	e7 = m.G28
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+48))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	J = fa
	goto b
bg:
	d9 = 0 - d8
	goto bh
be:
	fd = m.Env.PyNumber_Add(m, c, I)
	a = m.M
	J = fd
	goto b
bc:
	dj = 0 - di
	goto bd
aK:
	if dn == 0 {
		r = c
		s = K
		t = at
		u = p
		v = n
		j = r
		c = s
		o = t
		h = u
		i = v
		goto A
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if do <= aw {
		goto ab
	}
	if aw <= do>>1 {
		goto ab
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw + 1
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ff+aw<<2))) = c
	r = c
	s = K
	t = at
	u = p
	v = n
	j = r
	c = s
	o = t
	h = u
	i = v
	goto A
ab:
	fg = m.Env.PyList_Append(m, d, c)
	a = m.M
	if fg != -1 {
		r = c
		s = K
		t = at
		u = p
		v = n
		j = r
		c = s
		o = t
		h = u
		i = v
		goto A
	}
	goto aS
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	du = m.G1
	if q != 0 {
		goto bj
	}
	dv = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fi = m.G22
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, du+45284, b+32)
	a = m.M
	bC = q
	bD = bB
	bE = 0
	goto F
bj:
	dv = 104833
	goto bk
}
func Fn8432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dv, b, aJ, ai, be, aK, bf, aL, bg, aM, bh, aN, bi, aO, bj int32
	var dw, dx, aP, bk, aQ, bl, aR, bm, aS, bn, aT, bo, aj, dy, dz, dA int32
	var dB, dC, bp, aU, bq, aV, dD, br, bs, aW, E, F, dE, dF, dG, dH int32
	var bt, aX, aY, aZ, a0, bu, ak, bv, dI, bw, bx, G, dJ, dK, by, bz int32
	var bA, bB, bC, bD, c, bE, bF, bG, q, bH, bI, al, bJ, bK, bL, Q int32
	var bM, a1, a2, a3, dL, dM, dN, dO, bN, dP, r, a4, bO, dQ, dR, bP int32
	var e, H, R, a5, bQ, bR, bS, dS, dT, dU, dV, dW, dX, dY, dZ, bT int32
	var bU, d0, I, s, S, bV, bW, d, T, bX, t, bY, U, bZ, b0, b1 int32
	var J, f, b2, b3, b4, b5, K, d1, d2, b6, b7, u, b8, b9, ca, L int32
	var a6, cb, cc, cd, ce, cf, am, cg, d3, ch, ci, g, d4, d5, cj, ck int32
	var cl, cm, h, cn, co, d6, V, d7, d8, d9, ea, eb, W, cp, cq, a7 int32
	var ec, ed, N, cr, cs, X, an, ct, a8, cu, cv, cw, ee, ef, O, a9 int32
	var cx, cy, cz, eg, eh, ei, ej, ek, el, em, en, cA, cB, eo, P, v int32
	var cC, w, cD, cE, cF, cG, Y, ep, eq, er, es, ba, ao, cH, cI, cJ int32
	var cK, cL, x, y, cM, cN, cO, cP, cQ, cR, i, j, k, l, n, o int32
	var ap, cS, cT, aq, ar, as, at, au, av, cU, cV, z, Z, aa, ab, aw int32
	var cW, cX, cY, bb, ac, ad, ae, af, cZ, c0, A, B, C, c1, c2, p int32
	var D, c3, c4, ax, c5, c6, ay, c7, c8, az, c9, da, aA, db, dc, aB int32
	var dd, de, ag, aC, et, eu, ev, aD, df, dg, aE, dh, di, aF, dj, dk int32
	var aG, dl, dm, aH, dn, do, dp, ah int32
	var dq, ew, ex, ey, bc, ez, eA, dr, ds, aI, eB, eC, dt, du int64
	var eD, eE float64
	_, _, _, _ = dA, dJ, d4, ev
	bd = 0
	dq = 0
	dv = m.G0
	b = dv - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	aJ = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
	if l3 == bd {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto z
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 6843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 21920
	dy = m.G12
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, aj+104287, b)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
p:
	dp = m.G1
	Fn8105(m, dp+6810, 612, dp+1715)
	a = m.M
	ah = 0
h:
	m.G0 = b + 128
	return ah
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 6843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 21920
	et = m.G12
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aC+104287, b+32)
	a = m.M
	goto f
ac:
	ag = F + 2
	goto c
ad:
	ag = F + 3
	goto c
i:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	if bv < 1 {
		goto E
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if dI != 24 {
		goto E
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[66]))) = bx
	G = *(*int32)(unsafe.Add(a, uint32(bw+941972+bx<<2)+2872))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(G))) = bc
	dJ = m.Env.PyObject_Init(m, G, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	c = G
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	bE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
ah:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ai:
	bI = 636
	al = 0
	bJ = m.Env.PyObject_Size(m, q)
	a = m.M
	if bJ == -1 {
		a1 = c
		a2 = al
		a3 = bI
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	Q = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	if Q != 0 {
		goto aj
	}
	bM = m.G1
	Fn8105(m, bM+6810, 636, bM+1715)
	a = m.M
	p = 0
	D = c
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		ah = p
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dd {
		ah = p
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = de
	if de != 0 {
		ah = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = p
	goto h
H:
	bp = (1 - l2) & 3
	if bp == 0 {
		aW = l2
		goto ak
	}
	aU = b + 96 + l2<<2
	bq = bp
	aV = l2
al:
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dD == 0 {
		ag = aV
		goto c
	}
	br = aV + 1
	bs = bq + -1
	if bs != 0 {
		aU = aU + 4
		bq = bs
		aV = br
		goto al
	}
	aW = br
ak:
	if uint32(l2+-2) < 3 {
		goto i
	}
	E = b + 96 + aW<<2
	F = aW
am:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if dE == 0 {
		ag = F
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dF != 0 {
		goto an
	}
	ag = F + 1
	goto c
Z:
	dB = m.G1
	dC = Fn8316(m, l3, be, b+64, b+96, l2, ai, dB+6843)
	a = m.M
	if dC < 0 {
		goto f
	}
	goto H
z:
	if l2 != 5 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto i
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dw = m.G1
	dx = Fn8316(m, l3, be, b+64, b+96, l2, ai, dw+6843)
	a = m.M
	if dx < 0 {
		goto f
	}
	if 4 < uint32(l2) {
		goto i
	}
	goto H
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	goto A
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	goto C
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	goto D
an:
	dG = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dG == 0 {
		goto ac
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dH == 0 {
		goto ad
	}
	bt = F + 4
	if bt != 5 {
		E = E + 16
		F = bt
		goto am
	}
	goto i
k:
	if C == 0 {
		p = A
		D = B
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c1 {
		p = A
		D = B
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c2
	if c2 != 0 {
		p = A
		D = B
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = A
	D = B
	goto j
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		A = ac
		B = ae
		C = af
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		A = ac
		B = ae
		C = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	A = ac
	B = ae
	C = af
	goto k
l:
	if z == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cY = m.G1
	Fn8105(m, cY+6810, aw, cY+1715)
	a = m.M
	bb = 0
	if Z == bb {
		A = bb
		B = aa
		C = ab
		goto k
	}
	ac = bb
	ad = Z
	ae = aa
	af = ab
	goto v
I:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = ar
	Z = as
	aa = at
	ab = au
	aw = av
	goto l
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if i == 0 {
		z = j
		Z = k
		aa = l
		ab = n
		aw = o
		goto l
	}
	aq = i
	ar = j
	as = k
	at = l
	au = n
	av = o
	goto I
J:
	cR = 0
	i = cN
	j = cR
	k = cR
	l = cO
	n = cP
	o = cQ
	goto a
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = m.G28
	if dL != dM {
		goto ay
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[67])))
	e = Q
	H = dO
	R = Q + 4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5&1 == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	d = e
	T = H
	bX = R
aC:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
aD:
	U = 637
	bZ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bZ != -1 {
		goto aE
	}
	i = t
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
q:
	cN = 0
	cO = a1
	cP = a2
	cQ = a3
	goto J
E:
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	by = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if by != 0 {
		c = by
		goto ae
	}
	bz = 612
	bA = 0
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		a1 = bB
		a2 = bA
		a3 = bz
		goto q
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	a1 = bD
	a2 = bA
	a3 = bz
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s != 0 {
		d = I
		T = s
		bX = S
		goto aC
	}
	bV = m.G1
	Fn8105(m, bV+6810, 637, bV+1715)
	a = m.M
	bW = 0
	ac = bW
	ad = I
	ae = c
	af = bW
	goto v
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bR != 0 {
		goto aG
	}
	bU = bT
aH:
	d0 = m.Env.PyLong_FromLong(m, bU+49)
	a = m.M
	I = e
	s = d0
	S = R
	goto d
aI:
	dX = m.G29
	if bO != dX {
		goto aJ
	}
	eD = *(*float64)(unsafe.Add(a, uint32(r)+8))
	dY = m.Env.PyFloat_FromDouble(m, base.F64_add(eD, float64(49)))
	a = m.M
	I = r
	s = dY
	S = a4
	goto d
ay:
	bN = 0
	dP = Fn8433(m, b+124)
	a = m.M
	if !(bN <= dP) {
		cN = bN
		cO = c
		cP = 0
		cQ = bI
		goto J
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a4 = r + 4
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G28
	dR = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[67])))
	if bO != dQ {
		goto aI
	}
	e = r
	H = bP
	R = a4
	goto az
aA:
	bR = a5 & 2
	bS = int32(uint32(a5) >> 3)
	if bS == 1 {
		goto aF
	}
	if bS != 2 {
		goto aK
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dr = ez<<30 | eA
	if bR != 0 {
		goto aL
	}
	ds = dr
aM:
	dS = m.Env.PyLong_FromLongLong(m, ds+49)
	a = m.M
	I = e
	s = dS
	S = R
	goto d
aK:
	dT = m.G28
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, e)
	a = m.M
	I = e
	s = dW
	S = R
	goto d
aL:
	ds = 0 - dr
	goto aM
aJ:
	dZ = m.Env.PyNumber_Add(m, bP, r)
	a = m.M
	I = r
	s = dZ
	S = a4
	goto d
aG:
	bU = 0 - bT
	goto aH
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	J = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	if J == 0 {
		x = al
		y = U
		goto b
	}
	f = Fn8434(m, T, J)
	a = m.M
	if f != 0 {
		goto aN
	}
	i = J
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
b:
	cM = 0
	i = cM
	j = cM
	k = d
	l = c
	n = x
	o = y
	goto a
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d2 = m.G27
	if d1 != d2 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		u = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b6 + 1
	u = K
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if b8 == -1 {
		cJ = u
		cK = f
		cL = U
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	L = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if L == 0 {
		goto Q
	}
	a6 = Fn8434(m, f, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 != 0 {
		goto aP
	}
	aq = L
	ar = f
	as = d
	at = c
	au = 0
	av = 637
	goto I
O:
	i = cJ
	j = cK
	k = d
	l = c
	n = 0
	o = cL
	goto a
Q:
	cI = 0
	i = cI
	j = f
	k = d
	l = c
	n = cI
	o = U
	goto a
aO:
	b7 = m.Env.PyObject_Str(m, K)
	a = m.M
	if b7 == 0 {
		goto Q
	}
	u = b7
	goto N
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[68])))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[69])))
	if cg < 1 {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 36 {
		goto T
	}
	ch = m.G1
	ci = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[69]))) = ci
	g = *(*int32)(unsafe.Add(a, uint32(ch+941972+ci<<2)+2908))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(g))) = aI
	d4 = m.Env.PyObject_Init(m, g, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	h = g
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
aS:
	d6 = m.G2
	V = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[70])))
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[71])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	W = Fn8343(m, d7, d6+4522, d8, h, d9, ea, eb)
	a = m.M
	if W == 0 {
		X = h
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	N = Fn8096(m, ed, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	if N == 0 {
		x = a7
		y = 638
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bX)))
	ee = m.G28
	ef = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[76])))
	if cw != ee {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		v = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + 1
	v = O
W:
	cC = 0
	w = Fn8397(m, N, v, cC)
	a = m.M
	if w != 0 {
		goto aV
	}
	cJ = cC
	cK = v
	cL = 642
	goto O
y:
	an = 640
	ct = m.G1
	Fn8105(m, ct+24589, an, ct+1715)
	a = m.M
	a8 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		x = a8
		y = an
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		x = a8
		y = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = a8
	y = an
	goto b
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+152))
	cj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if cj != 0 {
		h = cj
		goto aQ
	}
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		X = ck
		goto y
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	X = cm
	goto y
e:
	if P != 0 {
		v = P
		goto W
	}
	x = a7
	y = 643
	goto b
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cy != 0 {
		goto aX
	}
	cB = cA
aY:
	eo = m.Env.PyLong_FromLong(m, cB+4)
	a = m.M
	P = eo
	goto e
aT:
	el = m.G29
	if cw != el {
		goto aZ
	}
	eE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	em = m.Env.PyFloat_FromDouble(m, base.F64_add(eE, float64(4)))
	a = m.M
	P = em
	goto e
aU:
	cy = a9 & 2
	cz = int32(uint32(a9) >> 3)
	if cz == 1 {
		goto aW
	}
	if cz != 2 {
		goto a0
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dt = eB<<30 | eC
	if cy != 0 {
		goto a1
	}
	du = dt
a2:
	eg = m.Env.PyLong_FromLongLong(m, du+4)
	a = m.M
	P = eg
	goto e
a0:
	eh = m.G28
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, d)
	a = m.M
	P = ek
	goto e
a1:
	du = 0 - dt
	goto a2
aZ:
	en = m.Env.PyNumber_Add(m, O, d)
	a = m.M
	P = en
	goto e
aX:
	cB = 0 - cA
	goto aY
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	Y = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	ba = Fn8095(m, Y+806696, 0, ep, c, eq, er, es)
	a = m.M
	if ba == 0 {
		x = w
		y = 647
		goto b
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		i = ba
		j = 0
		k = d
		l = c
		n = w
		o = 646
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = w
	ac = ao
	ad = d
	ae = c
	af = w
	goto v
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aV, c4, R, aW, ar, aX, as, aY, at, c5, c6, au, aZ, av int32
	var a0, S, c7, c8, c9, aw, da, db, a1, ax, ay, a2, dc, a3, a4, az int32
	var A, B, dd, de, df, dg, a5, C, a6, aA, a7, dh, di, d, a8, a9 int32
	var dj, ba, dk, bb, dl, dm, o, bc, bd, aB, dn, aC, be, bf, K, do int32
	var j, bg, bh, bi, bj, bk, dp, dq, q, bl, dr, ds, c, bm, bn, bo int32
	var bp, bq, br, D, dt, du, dv, dw, bs, aD, dx, dy, dz, dA, dB, bt int32
	var bu, dC, aE, bv, bw, dD, dE, bx, by, bz, dF, dG, dH, dI, dJ, T int32
	var dK, dL, r, dM, dN, E, U, bA, bB, bC, bD, h, bE, dO, dP, bF int32
	var dQ, bG, bH, dR, dS, dT, dU, bI, bJ, dV, dW, bK, dX, bL, dY, bM int32
	var dZ, d0, bN, d1, d2, bO, bP, d3, bQ, bR, d4, d5, d6, bS, d7, bT int32
	var bU, d8, d9, bV, bW, ea, bX, eb, bY, ec, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, s, b0, aF, F, b1, b2, b3, aG, V, i, W int32
	var L, en, b4, b5, b6, b7, X, eo, b8, b9, ep, aH, ca, aI, eq, l int32
	var Y, cb, Z, t, aa, cc, cd, er, ab, ce, ac, ad, ae, es, cf, et int32
	var cg, eu, ch, ev, aJ, aK, aL, ci, aM, ew, cj, ck, ex, cl, k, cm int32
	var ey, cn, co, cp, af, ez, eA, cq, cr, cs, eB, eC, eD, eE, u, eF int32
	var eG, p, ct, cu, cv, eH, eI, cw, eJ, eK, N, cx, cy, cz, cA, eL int32
	var eM, O, cB, cC, ag, cD, cE, ah, aN, aO, aP, aQ, aR, cF, cG, aS int32
	var aT, cH, v, w, x, y, z, cI, cJ, G, H, I, J, ai, aj, ak int32
	var al, cK, cL, g, e, f, cM, cN, cO, cP, cQ, cR, cS, n, am, cT int32
	var cU, an, cV, cW, P, ao, eN, eO, eP, ap, cX, cY, aq, cZ, c0, c1 int32
	var Q int32
	var eQ int64
	var c2, aU, eR float64
	_, _, _, _, _, _ = c9, dB, dJ, el, ep, eP
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aV = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	eQ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	if l3 == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto g
	}
	if R == 0 {
		goto y
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto z
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 66593
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 21920
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, S+104287, b+48)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	c1 = m.G1
	Fn9364(m, c1+66577, 116, c1+2775)
	a = m.M
	Q = b
i:
	m.G0 = Q + 144
	return 0
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 66593
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 21920
	eN = m.G12
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ao+104287, b+80)
	a = m.M
	goto g
ad:
	P = A + 2
	goto c
ae:
	P = A + 3
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	d = m.Env.PyObject_VectorcallMethod(m, di, b+128, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if d == 0 {
		goto ag
	}
	dj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[84])))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bb == 0 {
		goto ah
	}
	dl = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aA, ba)
	a = m.M
	o = dl
ai:
	if o != 0 {
		goto aj
	}
	bc = 0
	g = 118
	e = bc
	f = bc
a:
	cM = m.G1
	Fn9364(m, cM+66577, g, cM+2775)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		n = b
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		n = b
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		n = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = b
k:
	am = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if am == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(n)+116))
	if an == 0 {
		Q = n
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cV {
		Q = n
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cW
	if cW != 0 {
		Q = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = n
	goto i
C:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		az = l2
		goto ak
	}
	ax = l2
	ay = b + 112 + l2<<2
	a2 = a1
al:
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dc == 0 {
		P = ax
		goto c
	}
	a3 = ax + 1
	a4 = a2 + -1
	if a4 != 0 {
		ax = a3
		ay = ay + 4
		a2 = a4
		goto al
	}
	az = a3
ak:
	if uint32(l2+1) < 3 {
		goto j
	}
	A = az
	B = b + 112 + az<<2
am:
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if dd == 0 {
		P = A
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if de != 0 {
		goto an
	}
	P = A + 1
	goto c
aa:
	aw = 0
	da = m.G1
	db = Fn9426(m, l3, aW, b+128, aw, b+112, l2, R, da+66593, aw)
	a = m.M
	if db < aw {
		goto g
	}
	goto C
y:
	if l2 != 2 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	goto j
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = 0
	c5 = m.G1
	c6 = Fn9426(m, l3, aW, b+128, at, b+112, l2, R, c5+66593, at)
	a = m.M
	if c6 < at {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	goto z
an:
	df = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if df == 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dg == 0 {
		goto ae
	}
	a5 = A + 4
	if a5 != 2 {
		A = a5
		B = B + 16
		goto am
	}
	goto j
D:
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		g = aj
		e = ak
		f = al
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cL
	if cL != 0 {
		g = aj
		e = ak
		f = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = aj
	e = ak
	f = al
	goto a
d:
	if G == 0 {
		g = H
		e = I
		f = J
		goto a
	}
	ai = G
	aj = H
	ak = I
	al = J
	goto D
e:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		G = v
		H = w
		I = y
		J = z
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		G = v
		H = w
		I = y
		J = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = v
	H = w
	I = y
	J = z
	goto d
r:
	cH = 0
	v = cH
	w = aS
	x = o
	y = aT
	z = cH
	goto e
E:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	if aP == 0 {
		G = aN
		H = aO
		I = aQ
		J = aR
		goto d
	}
	v = aN
	w = aO
	x = aP
	y = aQ
	z = aR
	goto e
G:
	if bu != 0 {
		goto as
	}
	dC = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[85])))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		V = 1
		i = aE
		goto H
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + bw
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[85])))
	V = bw
	i = dE
H:
	W = V
	L = b + 143
at:
	en = m.G1
	b4 = 100
	b5 = base.I32_div_s(W, b4)
	b6 = W - b5*b4
	b7 = b6 >> 31
	X = b6 ^ b7 - b7
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+498464+X<<1))))
	*(*uint16)(unsafe.Add(a, uint32(L+-3))) = uint16(eo)
	b8 = L + -2
	if 198 < uint32(W+99) {
		W = b5
		L = b8
		goto at
	}
	b9 = L + -3
	ep = base.B2i32(uint32(X) < 10)
	if uint32(X) < 10 {
		goto au
	}
	aH = b9
av:
	ca = b + 142 - aH
	if -1 < V {
		l = ca
		Y = aH
		goto aw
	}
	if uint32(X) < 10 {
		goto ax
	}
	aI = L + -4
ay:
	eq = 45
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(eq)
	l = ca + 1
	Y = aI
aw:
	if l == 1 {
		goto az
	}
	cb = 0
	if cb < l {
		goto aA
	}
	Z = cb
aB:
	t = m.Env.PyUnicode_New(m, Z, int32(127))
	a = m.M
	if t != 0 {
		goto aC
	}
	g = 126
	e = c
	f = i
	goto a
ag:
	bt = m.G1
	Fn9364(m, bt+66577, 117, bt+2775)
	a = m.M
	n = b
	goto k
ah:
	dm = m.Env.PyObject_GetAttr(m, aA, ba)
	a = m.M
	o = dm
	goto ai
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if aB == 0 {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if dn == 0 {
		goto I
	}
	aC = 0
	be = 118
	bf = m.G5
	K = m.Env.PySlice_New(m, bf, d, bf)
	a = m.M
	if K == aC {
		aS = be
		aT = aC
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j = m.T0[do].(func(*base.Module, int32, int32) int32)(m, o, K)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if j == 0 {
		aS = be
		aT = aC
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aD:
	dp = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[86])))
	if q == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bl + 1
aF:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[87])))
	c = m.Env.PyObject_VectorcallMethod(m, ds, b+128, int32(-2147483647), q)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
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
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	D = 0
	if c != 0 {
		goto aG
	}
	g = 118
	e = 0
	f = D
	goto a
I:
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	dy = m.G1
	dz = m.G12
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+61493, b)
	a = m.M
	aS = 118
	aT = 0
	goto r
aE:
	aD = 0
	ah = j
	aN = j
	aO = 118
	aP = aD
	aQ = aD
	aR = aD
	goto E
aG:
	dt = m.G9
	if c == dt {
		goto O
	}
	du = m.G10
	if c == du {
		goto O
	}
	dv = m.G5
	if c != dv {
		goto aH
	}
O:
	dw = m.G9
	bu = base.B2i32(c == dw)
	goto G
aH:
	bs = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bs {
		bu = bs
		goto G
	}
	g = 119
	e = c
	f = 0
	goto a
as:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto aJ
	}
aI:
	dF = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+61493, b+16)
	a = m.M
	g = 123
	e = c
	f = D
	goto a
aJ:
	T = 123
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[88])))
	r = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	if r == 0 {
		g = T
		e = c
		f = D
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[89])))
	E = m.Env.PyUnicode_Join(m, dN, r)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto aK
	}
	if 1073741823 < U {
		goto P
	}
	bA = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bB == -1 {
		aG = E
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	h = m.Env.PyLong_FromSsize_t(m, bB)
	a = m.M
	if h != 0 {
		goto aL
	}
	g = 123
	e = c
	f = 0
	goto a
s:
	ai = aG
	aj = 123
	ak = c
	al = 0
	goto D
R:
	G = h
	H = 123
	I = c
	J = 0
	goto d
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	b3 = m.Env.PyObject_Size(m, c)
	a = m.M
	if b3 != -1 {
		V = b3
		i = F
		goto H
	}
	g = 124
	e = c
	f = F
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
	F = d
	goto f
aK:
	if 1073741823 < U {
		g = T
		e = c
		f = D
		goto a
	}
	b0 = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		g = T
		e = c
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = T
	e = c
	f = D
	goto a
aL:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G29
	if bE != dO {
		goto aM
	}
	dP = m.G5
	if h == dP {
		goto aN
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(bF) {
		goto aO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = dQ * (1 - bF&3)
	if bG != 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH < 1073741824 {
		aF = bH
		goto t
	}
	F = d
	goto f
b:
	if s == 0 {
		goto R
	}
	F = s
	goto f
aM:
	d1 = m.G28
	if bE != d1 {
		goto aQ
	}
	d2 = m.G5
	if h == d2 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bO) {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(bP) {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = d3 * (1 - bP&3)
	if bQ != 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bR {
		F = d
		goto f
	}
	aF = bR
	goto t
aN:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	if bI == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto l
	}
	dV = m.G37
	dW = m.G5
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	if dV != bK {
		s = bK
		goto b
	}
	dX = m.G37
	bL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bL {
		goto l
	}
	dY = m.G37
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = bM
	if bM != 0 {
		goto l
	}
	dZ = m.G37
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
l:
	d0 = m.G1
	bN = m.G5
	Fn9424(m, d, bN, d0+104199)
	a = m.M
	aG = bN
	goto s
v:
	eR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_sub(eR, aU))
	a = m.M
	s = dS
	goto b
aP:
	aU = base.F64_convert_i32_s(bG)
	goto v
aO:
	c2 = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(c2, float64(-1)) != 0 {
		aU = c2
		goto v
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		aU = float64(-1)
		goto v
	}
	goto R
aQ:
	em = m.Env.PyNumber_Subtract(m, d, h)
	a = m.M
	s = em
	goto b
u:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if bV == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto m
	}
	ea = m.G37
	bX = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	if ea != bX {
		s = bX
		goto b
	}
	eb = m.G37
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bY {
		goto m
	}
	ec = m.G37
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bZ
	if bZ != 0 {
		goto m
	}
	ed = m.G37
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+104678, b+32)
	a = m.M
	aG = h
	goto s
T:
	d7 = m.G28
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	if bT == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto u
	}
	d8 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	s = d8
	goto b
aR:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if d6&1 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS < 1073741824 {
		aF = bS
		goto t
	}
	F = d
	goto f
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = m.Env.PyLong_FromSsize_t(m, d4*(1-bO&3)-bQ)
	a = m.M
	s = d5
	goto b
au:
	aH = b8
	goto av
ax:
	aI = b9
	goto ay
n:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+87)))
	if ey&1 == 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		u = i
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cn + 1
	u = i
w:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[90])))
	p = m.Env.PyObject_Format(m, u, eG)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if p == 0 {
		goto V
	}
	cv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = Fn9435(m, b+128, 4, eJ+eK+42, cw<<25>>31+int32(uint32(cw)>>2)&7)
	a = m.M
	if N != 0 {
		goto aU
	}
	ah = p
	aN = 0
	aO = 125
	aP = k
	aQ = c
	aR = i
	goto E
az:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	cl = m.Env.PyUnicode_FromOrdinal(m, ex)
	a = m.M
	if cl != 0 {
		k = cl
		goto n
	}
	g = 126
	e = c
	f = i
	goto a
aC:
	aa = Z - l
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cc&32 == 0 {
		goto aV
	}
	if cc&64 != 0 {
		goto aW
	}
	cd = 28
aX:
	ab = t + cd
aY:
	if aa < 1 {
		goto W
	}
	if aa == 0 {
		goto W
	}
	base.MemoryFill(m, ab, int32(32), aa)
W:
	if l < 1 {
		k = t
		goto n
	}
	ce = l & 3
	if uint32(l) < 4 {
		aK = 0
		goto aZ
	}
	ac = 0
a0:
	ad = ab + aa + ac
	ae = Y + ac
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(es)
	cf = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cf))))
	*(*uint8)(unsafe.Add(a, uint32(ad+cf))) = uint8(et)
	cg = 2
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cg))))
	*(*uint8)(unsafe.Add(a, uint32(ad+cg))) = uint8(eu)
	ch = 3
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ch))))
	*(*uint8)(unsafe.Add(a, uint32(ad+ch))) = uint8(ev)
	aJ = ac + 4
	if l&2147483644 != aJ {
		ac = aJ
		goto a0
	}
	if ce == 0 {
		k = t
		goto n
	}
	aK = aJ
aZ:
	aL = ab + (aK + Z - l)
	ci = ce
	aM = Y + aK
a1:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(ew)
	cj = 1
	ck = ci + -1
	if ck != 0 {
		aL = aL + cj
		ci = ck
		aM = aM + cj
		goto a1
	}
	k = t
	goto n
aA:
	Z = l
	goto aB
aV:
	er = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ab = er
	goto aY
aW:
	cd = 20
	goto aX
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	eL = m.G22
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	O = Fn9359(m, eM, b+124, -2147483647)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ag = 125
	if O == 0 {
		g = ag
		e = c
		f = i
		goto a
	}
	Fn9439(m, O)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cD {
		g = ag
		e = c
		f = i
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	if cE != 0 {
		g = ag
		e = c
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	g = ag
	e = c
	f = i
	goto a
V:
	v = 0
	w = 126
	x = k
	y = c
	z = i
	goto e
aT:
	co = *(*int32)(unsafe.Add(a, uint32(cm)+48))
	if co == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+64))
	if cp == 0 {
		goto x
	}
	af = m.T0[cp].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if af == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eA = m.G28
	if ez == eA {
		u = af
		goto w
	}
	cq = Fn9438(m, af)
	a = m.M
	if cq != 0 {
		u = cq
		goto w
	}
	goto V
x:
	cr = 0
	cs = 126
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		v = cr
		w = cs
		x = k
		y = c
		z = i
		goto e
	}
	eC = m.G1
	eD = m.G12
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+67229)
	a = m.M
	v = cr
	w = cs
	x = k
	y = c
	z = i
	goto e
}
func Fn9818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, aD, dI, aE, aF, a3, aG, a4, aH, a5, aI, a6, dJ, dK, p int32
	var dL, a7, dM, a8, X, a9, dN, ba, dO, bb, Y, bc, dP, bd, dQ, be int32
	var Z, bf, dR, bg, dS, q, aa, bh, bi, ab, bj, bk, bl, ac, bm, aJ int32
	var aK, aL, y, bn, dT, bo, dU, bp, bq, br, bs, bt, dV, bu, dW, bv int32
	var ad, aM, ae, aN, dX, bw, dY, bx, af, dZ, by, d0, z, d1, bz, bA int32
	var d2, d3, d4, bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, bJ, aj int32
	var ak, al, bK, e, f, g, l, bL, bM, bN, bO, d5, aO, d6, A, bP int32
	var bQ, d7, d8, d9, bR, h, ea, eb, aP, aQ, bS, bT, bU, bV, bW, B int32
	var bX, r, c, bY, bZ, b0, b1, b2, ec, ed, b3, b4, am, b5, ee, aR int32
	var an, b6, ef, aS, ao, b7, eg, b8, aT, b9, ca, C, eh, ei, ej, ek int32
	var cb, cc, el, em, en, ap, cd, aq, ce, ar, cf, aU, cg, aV, ch, ci int32
	var cj, ck, D, E, F, G, cl, cm, d, cn, co, eo, ep, H, j, aW int32
	var eq, cp, n, er, s, es, I, et, eu, cq, cr, cs, ct, cu, cv, cw int32
	var k, t, u, v, cx, cy, cz, cA, cB, cC, ev, ew, ex, ey, cD, cE int32
	var cF, ez, cG, eA, aX, eB, as, cH, cI, eC, eD, eE, cJ, eF, aY, eG int32
	var at, cK, cL, eH, eI, eJ, cM, aZ, cN, o, cO, eK, a0, eL, J, cP int32
	var cQ, eM, eN, eO, cR, i, eP, eQ, a1, a2, cS, cT, cU, cV, w, cW int32
	var K, cX, cY, cZ, c0, c1, c2, au, av, c3, c4, L, c5, c6, c7, c8 int32
	var aw, ax, N, O, c9, da, eR, eS, eT, eU, eV, P, db, ay, dc, dd int32
	var de, df, Q, R, S, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, T, x, U, V, ds, dt, du, dv, dw, dx, az, dy, dz, aA, dA int32
	var dB, aB, dC, dD, aC, dE, dF, W int32
	var dG, eW, eX int64
	_, _, _, _, _ = d1, d4, ek, en, eV
	dH = m.G0
	b = dH - 128
	m.G0 = b
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	aD = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	if l3 == 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE <= -1 {
		goto b
	}
	if aE == 0 {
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
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 35051
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21920
	d1 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aj
	}
	bz = z + 5130
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 0 {
		goto al
	}
	bA = 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d2 = m.G12
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, z+104287, b)
	a = m.M
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	bJ = m.G1
	Fn9652(m, bJ+35042, 372, bJ+2501)
	a = m.M
	W = 0
c:
	m.G0 = b + 128
	return W
l:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
an:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bM + 1
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
ap:
	bO = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[97])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aO, d6)
	a = m.M
	if A == 0 {
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		h = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
	h = A
C:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G21
	if ea == eb {
		goto ar
	}
	bW = b + 96 | 4
	B = h
	bX = -2147483645
	r = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	c = Fn9646(m, B, bW, bX)
	a = m.M
	if r == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if c == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G31
	if b2 == ec {
		goto at
	}
	ed = m.G32
	if b2 != ed {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 != 4 {
		C = b3
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		aR = b4
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b5 + 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ee
av:
	an = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b6 {
		aS = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b6 + 1
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = ef
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		b8 = aS
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7 + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = eg
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b9 <= 1073741823 {
		aV = aT
		ch = an
		ci = am
		cj = ao
		ck = b9
		goto F
	}
	D = aT
	E = an
	F = am
	G = ao
G:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		k = D
		t = E
		u = F
		v = G
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm == 0 {
		cs = c
		ct = D
		cu = E
		cv = F
		cw = G
		goto H
	}
	k = D
	t = E
	u = F
	v = G
d:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	ev = m.G9
	if l == ev {
		goto L
	}
	ew = m.G10
	if l == ew {
		goto L
	}
	ex = m.G5
	if l != ex {
		goto ay
	}
L:
	ey = m.G9
	cF = base.B2i32(l == ey)
az:
	ez = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[96])))
	if cF == 0 {
		goto aA
	}
	eA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[98])))
	eB = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aX, eB)
	a = m.M
	if as == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cH {
		o = as
		goto e
	}
	aZ = as
	cN = cH
aC:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN + 1
	o = aZ
e:
	cO = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[96])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[99])))
	eL = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a0, eL)
	a = m.M
	if J == 0 {
		goto aD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		i = J
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	i = J
M:
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eQ = m.G21
	if eP == eQ {
		goto aE
	}
	w = 0
	cW = b + 96 | 4
	K = i
	cX = -2147483643
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	cY = Fn9646(m, K, cW, cX)
	a = m.M
	if w == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	if cY != 0 {
		c4 = cY
		L = o
		goto aG
	}
O:
	au = o
	av = 408
o:
	c3 = m.G1
	Fn9652(m, c3+35042, av, c3+2501)
	a = m.M
	c4 = 0
	L = au
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto P
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	if L == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	T = t
	x = c4
	U = v
	V = u
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		W = x
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		W = x
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		W = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	W = x
	goto c
f:
	bK = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	e = aj
	f = ak
	g = al
	l = bK
	goto l
aH:
	if p == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
x:
	q = 0
	switch l2 {
	case 0:
		goto aI
	case 1:
		aJ = q
		aK = q
		aL = q
		goto U
	case 2:
		bk = q
		bl = q
		goto V
	case 3:
		bi = q
		goto W
	case 4:
		goto aJ
	default:
		goto ai
	}
y:
	dJ = m.G1
	dK = Fn9778(m, l3, l1+l2<<2, b+96, b+80, l2, aE, dJ+35051)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dK < 0 {
		goto aH
	}
	if p != 0 {
		X = p
		goto aK
	}
	dL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a7 {
		goto aL
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a7 + 1
aL:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	X = a8
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		Y = a9
		goto aM
	}
	dN = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ba {
		goto aN
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = ba + 1
aN:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Y = bb
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc != 0 {
		Z = bc
		goto aO
	}
	dP = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bd {
		goto aP
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd + 1
aP:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	Z = be
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf != 0 {
		e = X
		f = Z
		g = Y
		l = bf
		goto l
	}
	dR = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bg {
		aj = X
		ak = Z
		al = Y
		goto f
	}
	dS = m.G10
	*(*int32)(unsafe.Add(a, uint32(dS))) = bg + 1
	aj = X
	ak = Z
	al = Y
	goto f
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	goto z
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	goto A
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	goto B
X:
	if aM != 0 {
		af = aM
		goto aU
	}
	dX = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bw {
		goto aV
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bw + 1
aV:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	af = bx
aU:
	if aN != 0 {
		e = ad
		f = af
		g = ae
		l = aN
		goto l
	}
	dZ = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < by {
		aj = ad
		ak = af
		al = ae
		goto f
	}
	d0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d0))) = by + 1
	aj = ad
	ak = af
	al = ae
	goto f
Y:
	dV = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bu {
		goto aW
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bu + 1
aW:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	ad = br
	aM = bs
	ae = bv
	aN = bt
	goto X
aI:
	dT = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bo {
		goto aX
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bo + 1
aX:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = 0
	br = bp
	bs = bq
	bt = bq
	goto Y
U:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if aK == 0 {
		br = y
		bs = aJ
		bt = aL
		goto Y
	}
	ad = y
	aM = aJ
	ae = aK
	aN = aL
	goto X
V:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	aJ = bk
	aK = ac
	aL = bl
	goto U
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bk = ab
	bl = bi
	goto V
aJ:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bi = aa
	goto W
aj:
	bz = z + 5883
	goto ak
al:
	bA = 0
	goto am
a:
	dr = m.G1
	Fn9652(m, dr+35042, 401, dr+2501)
	a = m.M
	T = e
	x = 0
	U = f
	V = g
	goto Q
aq:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a2
	}
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d8)
	a = m.M
	if d9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn9665(m, aO)
	a = m.M
	if bR == 0 {
		goto a
	}
	h = bR
	goto C
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bT {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT + 1
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto Z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	bW = b + 96
	B = aP
	bX = 4
	r = aQ
	goto as
g:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aa:
	if j == 0 {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto t
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < di {
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dj
	if dj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto v
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto w
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	do = m.G1
	Fn9652(m, do+35042, 401, do+2501)
	a = m.M
	T = e
	x = 0
	U = f
	V = g
	goto Q
ab:
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	Q = db
	R = dc
	S = dd
	goto aa
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	eR = Fn9820(m)
	a = m.M
	if eR != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	eS = m.G1
	eT = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, eS+45284, b+64)
	a = m.M
a5:
	P = 0
	if N == P {
		Q = P
		R = P
		S = O
		goto aa
	}
	db = P
	ay = N
	dc = P
	dd = O
	goto ab
H:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	k = ct
	t = cu
	u = cv
	v = cw
	goto d
au:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto a6
	}
	aW = 0
	aw = eo + 21920
	ax = aW
	N = aW
	O = aW
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aV))) = ck + 1
	D = aV
	E = ch
	F = ci
	G = cj
	goto G
a7:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cd + 1
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce + 1
a9:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf + 1
ba:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cg {
		D = aU
		E = aq
		F = ap
		G = ar
		goto G
	}
	aV = aU
	ch = aq
	ci = ap
	cj = ar
	ck = cg
	goto F
E:
	if C < 5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	eh = m.G1
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+104371, b+32)
	a = m.M
	goto g
at:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 4 {
		goto a7
	}
	C = ca
	goto E
bb:
	if C < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	cb = m.G1
	if C == 1 {
		goto bc
	}
	cc = 21920
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb + cc
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cb+45284, b+48)
	a = m.M
	goto g
bc:
	cc = 104833
	goto bd
a6:
	eq = m.G1
	cp = 0
	n = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		aw = eq + 104833
		ax = 1
		N = 0
		O = cp
		goto h
	}
	er = m.G1
	s = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		aw = er + 21920
		ax = 2
		N = n
		O = cp
		goto h
	}
	es = m.G1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if I == 0 {
		aw = es + 21920
		ax = 3
		N = n
		O = s
		goto h
	}
	et = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	eu = Fn9819(m, et, 4)
	a = m.M
	if !(0 <= eu) {
		db = I
		ay = n
		dc = d
		dd = s
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		k = I
		t = n
		u = j
		v = s
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		k = I
		t = n
		u = j
		v = s
		goto d
	}
	cs = d
	ct = I
	cu = n
	cv = j
	cw = s
	goto H
ay:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cD <= cE {
		cF = cE
		goto az
	}
	au = cD
	av = 403
	goto o
af:
	au = 0
	av = 404
	goto o
aA:
	eF = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[100])))
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aY, eG)
	a = m.M
	if at == 0 {
		goto be
	}
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if cK < 1073741824 {
		aZ = at
		cN = cK
		goto aC
	}
	o = at
	goto e
aB:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bf
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cI, eD)
	a = m.M
	if eE == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn9665(m, aX)
	a = m.M
	if cJ == 0 {
		goto af
	}
	o = cJ
	goto e
be:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eH = m.G16
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cL, eI)
	a = m.M
	if eJ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn9665(m, aY)
	a = m.M
	if cM != 0 {
		o = cM
		goto e
	}
bh:
	au = 0
	av = 406
	goto o
aD:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bi
	}
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cQ, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cR = Fn9665(m, a0)
	a = m.M
	if cR == 0 {
		goto O
	}
	i = cR
	goto M
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cS + 1
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
bk:
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	w = a2
	cW = b + 96
	K = a1
	cX = 6
	goto aF
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, cJ, b, cK, ad, ae, ap, af, cL, cM, r, L, cN, cO, cP, N int32
	var aq, c, ag, cQ, ar, cR, as, cS, O, cT, cU, cV, at, au, cW, n int32
	var cX, av, aw, s, cY, ax, ay, az, d, cZ, aA, aB, t, aC, aD, aE int32
	var P, c0, u, aF, c1, Q, ah, aG, aH, aI, aJ, E, y, aK, aL, aM int32
	var F, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R, c2, ai, v, c3, aW int32
	var aj, aX, ak, aY, c4, w, e, f, c5, aZ, c6, a0, c7, c8, p, c9 int32
	var da, a1, a2, a3, a4, db, S, dc, a5, dd, de, h, df, a6, a7, dg int32
	var dh, di, dj, a8, dk, a9, dl, ba, dm, dn, bb, do, dp, al, bc, bd int32
	var dq, dr, T, be, bf, bg, ds, U, dt, bh, du, bi, dv, dw, bj, dx int32
	var bk, dy, dz, g, dA, bl, bm, dB, dC, dD, dE, bn, dF, G, bo, bp int32
	var bq, br, bs, bt, dG, bu, dH, dI, bv, dJ, bw, dK, bx, dL, dM, i int32
	var by, bz, bA, dN, dO, H, bB, am, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, dP, bP, dQ, bQ, dR, dS, dT, bR, dU, dV, dW int32
	var dX, z, bS, bT, bU, bV, I, J, bW, bX, j, V, bY, bZ, W, b0 int32
	var b1, b2, A, o, B, C, dY, b3, dZ, d0, d1, b4, d2, d3, d4, d5 int32
	var k, b5, b6, b7, b8, d6, d7, d8, d9, ea, an, b9, ca, eb, X, x int32
	var cb, Y, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, Z int32
	var cp, cq, cr, cs, ct, cu, cv, l, aa, cw, cx, q, ab, cy, cz, cA int32
	var cB, cC, cD, cE, cF, D, ac, cG, cH, cI, K int32
	var ec int64
	var ed, ee float64
	_, _ = cP, cV
	ao = 0
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	cK = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == ao {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 9708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+104287, b)
	a = m.M
c:
	cI = m.G1
	Fn10080(m, cI+9690, 787, cI+2360)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto ad
	}
	q = 0
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	cC = m.G1
	Fn10080(m, cC+9690, 794, cC+2360)
	a = m.M
	D = 0
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = D
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		K = D
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cH
	if cH != 0 {
		K = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = D
	goto e
ae:
	cW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	n = cW
	goto G
af:
	if r == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	cQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[102])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if as == ag {
		goto ae
	}
	cS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	n = cS
	goto G
E:
	if l2 != 1 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c = N
	goto l
F:
	af = 0
	cL = m.G1
	cM = Fn10172(m, l3, l1+l2<<2, b+56, af, b+52, l2, ad, cL+9708, af)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cM < af {
		goto af
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 9708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	cN = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, L+104287, b+32)
	a = m.M
	goto c
ab:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto F
d:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		D = cD
		goto H
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	D = cF
	goto H
ad:
	cX = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[103])))
	s = m.Env.X_PyType_Lookup(m, av, aw)
	a = m.M
	if s == 0 {
		goto ai
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cY)+136))
	if ax != 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		d = s
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	d = s
I:
	cZ = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104])))
	t = m.Env.X_PyType_Lookup(m, aA, aB)
	a = m.M
	if t == 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+136))
	if aD != 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	u = t
	aF = aC
an:
	c1 = m.G21
	if aF == c1 {
		goto ao
	}
	E = u
	y = 0
	aK = b + 60
	aL = -2147483648
ap:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	F = Fn10092(m, E, aK, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if y == aM {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	if F == aR {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto K
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto L
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	ai = c2
aq:
	v = *(*int32)(unsafe.Add(a, uint32(ai)))
	if v == 0 {
		goto ar
	}
	c3 = m.G5
	if v != c3 {
		goto as
	}
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aW != 0 {
		ai = aW
		goto aq
	}
	aj = 0
	w = aj
	e = aj
	f = aj
at:
	c5 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[105])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a0 == 0 {
		goto au
	}
	c7 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	p = c7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if p != 0 {
		goto aw
	}
	j = 795
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	b2 = m.G1
	Fn10080(m, b2+9690, j, b2+2360)
	a = m.M
	Fn10081(m, R, b+76, b+68, b+72)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if C == 0 {
		x = o
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	if b3 != 0 {
		goto ax
	}
	dZ = m.Env.PyObject_Call(m, d, C, int32(0))
	a = m.M
	k = dZ
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if k == 0 {
		x = o
		goto q
	}
	d6 = m.G9
	if k == d6 {
		goto P
	}
	d7 = m.G10
	if k == d7 {
		goto P
	}
	d8 = m.G5
	if k != d8 {
		goto ay
	}
P:
	d9 = m.G9
	an = base.B2i32(k == d9)
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if an < 0 {
		x = o
		goto q
	}
	if an != 0 {
		goto aA
	}
	eb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, eb, A, o, B)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	x = X
q:
	cb = *(*int32)(unsafe.Add(a, uint32(R)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = w
	if Y == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		l = x
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		l = x
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		l = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = x
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		q = l
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		q = l
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		q = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	q = l
	goto f
R:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto d
t:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		j = J
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = J
	goto a
u:
	l = 0
	goto b
g:
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[102])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bx == 0 {
		goto aB
	}
	dL = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	i = dL
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	by = 805
	if i == 0 {
		j = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bz + 1
aD:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	H = m.Env.PyObject_VectorcallMethod(m, dO, b+56, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if bB < 1073741824 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
v:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	if H == bF {
		j = by
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	if f == bI {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[107])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	if bQ != 0 {
		goto aF
	}
	dR = m.Env.PyObject_Call(m, d, bP, int32(0))
	a = m.M
	z = dR
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if z == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto d
	}
	cv = z
	goto R
h:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto V
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	ds = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[108])))
	if T == bg {
		goto aG
	}
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[109])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bi == 0 {
		goto aH
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, U, bh)
	a = m.M
	bj = dv
aI:
	if 0 <= bj {
		goto g
	}
	j = 798
	goto a
ai:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aw)
	a = m.M
	goto u
aj:
	az = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, s, n, av)
	a = m.M
	if az == 0 {
		goto u
	}
	d = az
	goto I
n:
	al = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		l = al
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		l = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = al
	goto b
ak:
	do = m.G4
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetObject(m, dp, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
al:
	P = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, t, n, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	if P == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = P
	aF = c0
	goto an
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto W
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	E = Q
	y = ah
	aK = b + 56
	aL = 1
	goto ap
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
aL:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aM:
	c4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	e = c4
	f = ak
	goto at
au:
	c8 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	p = c8
	goto av
aw:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[110])))
	a1 = Fn10239(m, p, da)
	a = m.M
	if !(0 <= a1) {
		I = p
		J = 795
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto X
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	db = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[108])))
	if a1 == a4 {
		goto aN
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a5 == 0 {
		goto aO
	}
	dd = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = dd
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto aQ
	}
	j = 796
	goto a
aN:
	dk = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[110])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if ba == 0 {
		goto aR
	}
	dm = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, S, a9)
	a = m.M
	bb = dm
aS:
	if 0 <= bb {
		goto g
	}
	j = 804
	goto a
aO:
	de = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = de
	goto aP
aQ:
	df = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[110])))
	if h == a6 {
		T = 1
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = m.G28
	if a7 == dg {
		dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
		T = dh & 1
		goto h
	}
	di = m.G29
	if a7 == di {
		ed = *(*float64)(unsafe.Add(a, uint32(h)+8))
		T = base.F64_eq(ed, float64(0))
		goto h
	}
	dj = m.Env.PyObject_RichCompare(m, h, a6, int32(2))
	a = m.M
	a8 = Fn10203(m, dj)
	a = m.M
	if 0 <= a8 {
		T = a8
		goto h
	}
	I = h
	J = 796
	goto t
aR:
	dn = m.Env.PyObject_SetAttr(m, c, S, a9)
	a = m.M
	bb = dn
	goto aS
aG:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bk == 0 {
		goto aT
	}
	dy = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	g = dy
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g != 0 {
		goto aV
	}
	j = 799
	goto a
aH:
	dw = m.Env.PyObject_SetAttr(m, c, U, bh)
	a = m.M
	bj = dw
	goto aI
aT:
	dz = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	g = dz
	goto aU
aV:
	dA = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[111])))
	if g != bl {
		goto aW
	}
	G = 1
i:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto Y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	if G == bq {
		goto g
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bu == 0 {
		goto aX
	}
	dH = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, bs)
	a = m.M
	bv = dH
aY:
	if 0 <= bv {
		goto g
	}
	j = 802
	goto a
aW:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = m.G28
	if bm != dB {
		goto aZ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC&-6 != 10 {
		G = 0
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = base.B2i32(dF == 2)
	goto i
aZ:
	dD = m.G29
	if bm == dD {
		ee = *(*float64)(unsafe.Add(a, uint32(g)+8))
		G = base.F64_eq(ee, float64(-2))
		goto i
	}
	dE = m.Env.PyObject_RichCompare(m, g, bl, int32(2))
	a = m.M
	bn = Fn10203(m, dE)
	a = m.M
	if 0 <= bn {
		G = bn
		goto i
	}
	I = g
	J = 799
	goto t
aX:
	dI = m.Env.PyObject_SetAttr(m, c, bt, bs)
	a = m.M
	bv = dI
	goto aY
aB:
	dM = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	i = dM
	goto aC
aE:
	am = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = am
a1:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto v
a0:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC
	goto a1
aF:
	dS = m.G1
	dT = m.Env.Py_EnterRecursiveCall(m, dS+11065)
	a = m.M
	if dT != 0 {
		goto Z
	}
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, d, bP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bR != 0 {
		z = bR
		goto T
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU != 0 {
		goto Z
	}
	dV = m.G1
	dW = m.G19
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetString(m, dX, dV+43629)
	a = m.M
Z:
	z = 0
	goto T
aA:
	if A == 0 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	co = *(*int32)(unsafe.Add(a, uint32(R)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = w
	if Z == 0 {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if e == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto d
	}
	cv = e
	goto R
ax:
	d0 = m.G1
	d1 = m.Env.Py_EnterRecursiveCall(m, d0+11065)
	a = m.M
	if d1 != 0 {
		goto aa
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, d, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		k = b4
		goto M
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		goto aa
	}
	d3 = m.G1
	d4 = m.G19
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+43629)
	a = m.M
aa:
	k = 0
	goto M
ay:
	ea = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	an = ea
	goto az
}
func Fn10330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, cT, b, aA, K, ak, al, aB, am, aC, an, aD, ao, cU, cV, aE int32
	var L, aF, ap, aG, N, aH, aq, cW, O, cX, cY, cZ, P, aI, aJ, Q int32
	var aK, aL, R, aM, ar, as, at, aN, S, aO, au, T, aP, k, c, i int32
	var E, c0, aQ, aR, l, c1, aS, aT, w, c2, aU, aV, aW, c3, c4, c5 int32
	var U, aX, aY, V, aZ, a0, a1, a2, c6, c7, d, a3, c8, a4, a5, n int32
	var a6, a7, a8, W, c9, a9, o, da, X, Y, ba, bb, bc, bd, F, x int32
	var be, bf, bg, G, bh, bi, bj, bk, bl, bm, bn, Z, db, av, p, dc int32
	var bo, aw, bp, ax, bq, dd, e, q, f, br, de, bs, df, bt, dg, dh int32
	var y, di, dj, r, bu, bv, bw, bx, dk, by, dl, bz, dm, dn, s, bA int32
	var bB, bC, bD, bE, do, bF, dp, bG, dq, dr, t, ds, dt, du, H, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, dv, bT, dw, bU, dx int32
	var bV, bW, bX, dy, dz, bY, dA, dB, dC, dD, z, bZ, b0, b1, b2, dE int32
	var dF, ay, b3, b4, aa, ab, b5, b6, b7, b8, u, b9, A, j, B, C int32
	var dG, ca, dH, dI, dJ, cb, dK, dL, dM, dN, h, cc, cd, ce, cf, dO int32
	var dP, dQ, dR, dS, az, cg, ch, dT, ac, v, ci, ad, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, ae, cw, cx, cy, cz, cA, cB int32
	var cC, g, af, cD, cE, ag, cF, cG, cH, cI, cJ, cK, cL, cM, D, ah int32
	var cN, cO, ai, cP, cQ, aj, cR, cS, I int32
	var dU, dV int64
	_, _, _ = cZ, c2, c5
	J = 0
	cT = m.G0
	b = cT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == J {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto g
	}
	if ak == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 94104
	c2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	aU = w + 5130
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 1 {
		goto ak
	}
	aV = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	if l2 < 1 {
		goto am
	}
	aW = w + 21920
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	c3 = m.G12
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, w+104287, b)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	a1 = m.G1
	Fn10080(m, a1+94008, 1562, a1+2360)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		I = D
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		I = D
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		I = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	I = D
	goto e
b:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		D = cK
		goto j
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	D = cM
	goto j
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	cJ = m.G1
	Fn10080(m, cJ+94008, 1563, cJ+2360)
	a = m.M
	D = 0
	goto j
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[104])))
	n = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if n == a3 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+136))
	if a7 != 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	a9 = a6
	o = n
ar:
	da = m.G21
	if a9 == da {
		goto as
	}
	F = o
	x = 0
	be = b + 68
	bf = -2147483648
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	G = Fn10092(m, F, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if x == bg {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	if G == bl {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	av = db
au:
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	if p == 0 {
		goto av
	}
	dc = m.G5
	if p != dc {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bo != 0 {
		av = bo
		goto au
	}
	aw = 0
	e = aw
	q = aw
	f = aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
ay:
	de = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[114])))
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bt == 0 {
		goto az
	}
	dg = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, i, bs)
	a = m.M
	y = dg
aA:
	if y == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if r != 0 {
		goto aC
	}
	u = 1564
c:
	b9 = m.G1
	Fn10080(m, b9+94008, u, b9+2360)
	a = m.M
	Fn10081(m, Z, b+104, b+100, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if C == 0 {
		v = j
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if ca != 0 {
		goto aD
	}
	dH = m.Env.PyObject_Call(m, d, C, int32(0))
	a = m.M
	h = dH
M:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if h == 0 {
		v = j
		goto s
	}
	dO = m.G9
	if h == dO {
		goto P
	}
	dP = m.G10
	if h == dP {
		goto P
	}
	dQ = m.G5
	if h != dQ {
		goto aE
	}
P:
	dR = m.G9
	az = base.B2i32(h == dR)
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if az < 0 {
		v = j
		goto s
	}
	if az != 0 {
		goto aG
	}
	dT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, dT, A, j, B)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	v = ac
s:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	if ad == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = v
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		g = v
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto a
aH:
	c6 = m.G4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetObject(m, c7, aR)
	a = m.M
	g = E
	goto a
aI:
	a2 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l, k, aQ)
	a = m.M
	if a2 != 0 {
		d = a2
		goto p
	}
	g = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	c0 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	l = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if l == E {
		goto aH
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+136))
	if aS != 0 {
		goto aI
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
	d = l
	goto p
E:
	switch l2 + -1 {
	case 0:
		ar = 0
		as = J
		goto R
	case 1:
		aL = J
		goto S
	case 2:
		goto aJ
	default:
		goto ah
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
F:
	ao = 0
	cU = m.G1
	cV = Fn10172(m, l3, l1+l2<<2, b+64, ao, b+88, l2, ak, cU+94104, ao)
	a = m.M
	if cV < ao {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE != 0 {
		ap = aE
		goto aK
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aF + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ap = L
aK:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		aq = aG
		goto aM
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	aq = N
aM:
	if l2 != 0 {
		k = ap
		c = aq
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cW != 0 {
		k = ap
		c = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 94104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 104833
	cX = m.G12
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+104287, b+32)
	a = m.M
	goto g
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aD + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	goto G
ag:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto H
R:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ar != 0 {
		au = ar
		goto aS
	}
	S = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	au = S
aS:
	if as != 0 {
		k = au
		c = as
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	k = au
	c = T
	goto f
S:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	ar = R
	as = aL
	goto R
aJ:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	aL = Q
	goto S
ai:
	aU = w + 5883
	goto aj
ak:
	aV = 1
	goto al
am:
	aW = w + 104833
	goto an
T:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	goto b
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	u = b7
	goto c
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		u = aa
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		u = aa
		goto c
	}
	b7 = aa
	b8 = ab
	goto U
r:
	ay = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		g = ay
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		g = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ay
	goto a
ao:
	dE = m.G4
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetObject(m, dF, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto r
ap:
	W = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, n, k, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a9 = c9
	o = W
	goto ar
as:
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	F = Y
	x = X
	be = b + 64
	bf = 1
	goto at
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aZ:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
a0:
	dd = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	e = dd
	q = p
	f = ax
	goto ax
az:
	dh = m.Env.PyObject_GetAttr(m, i, bs)
	a = m.M
	y = dh
	goto aA
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if z != 0 {
		goto a1
	}
	g = 0
	goto a
a2:
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+11065)
	a = m.M
	if dz != 0 {
		goto Y
	}
	bY = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, d, bT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bY != 0 {
		z = bY
		goto v
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		goto Y
	}
	dB = m.G1
	dC = m.G19
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+43629)
	a = m.M
Y:
	z = 0
	goto v
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV <= 1073741823 {
		goto a3
	}
	u = 1564
	goto c
aC:
	dk = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[116])))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bz == 0 {
		goto a4
	}
	dm = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	s = dm
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s != 0 {
		goto a6
	}
	aa = 1564
	ab = r
	goto V
a4:
	dn = m.Env.PyObject_GetAttr(m, i, by)
	a = m.M
	s = dn
	goto a5
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto Z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto aa
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if r != s {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a7:
	do = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[114])))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bG == 0 {
		goto a8
	}
	dq = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, i, bF)
	a = m.M
	t = dq
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if t != 0 {
		goto ba
	}
	aa = 1565
	ab = c
	goto V
ab:
	if f == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dv = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bU != 0 {
		goto a2
	}
	dx = m.Env.PyObject_Call(m, d, bT, int32(0))
	a = m.M
	z = dx
	goto v
a8:
	dr = m.Env.PyObject_GetAttr(m, i, bF)
	a = m.M
	t = dr
	goto a9
ba:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, du, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto ac
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto ad
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if H == 0 {
		u = 1565
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto ae
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ab
a3:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	bX = 1564
	if bW != 0 {
		u = bX
		goto c
	}
	b7 = bX
	b8 = c
	goto U
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto b
	}
	cC = z
	goto T
aG:
	if A == 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = q
	if ae == 0 {
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if e == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto b
	}
	cC = e
	goto T
aD:
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+11065)
	a = m.M
	if dJ != 0 {
		goto af
	}
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, d, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		h = cb
		goto M
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		goto af
	}
	dL = m.G1
	dM = m.G19
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+43629)
	a = m.M
af:
	h = 0
	goto M
aE:
	dS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	az = dS
	goto aF
}
func Fn10343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dy, b, a4, dz, aw, dA, G, a5, a6, dB, dC, dD, a7, k, dE, a8 int32
	var dF, a9, dG, dH, i, ad, ba, bb, H, dI, dJ, l, bc, ax, bd, be int32
	var bf, ae, dK, dL, dM, dN, bg, bh, ay, az, bi, bj, bk, bl, bm, dO int32
	var aA, dP, I, bn, bo, dQ, dR, dS, bp, p, dT, dU, aB, aC, bq, br int32
	var bs, bt, bu, B, J, bv, bw, n, bx, by, bz, bA, af, dV, dW, dX int32
	var dY, bB, bC, bD, bE, bF, bG, dZ, aD, d0, K, bH, bI, d1, d2, d3 int32
	var bJ, q, d4, d5, aE, aF, bK, bL, bM, bN, bO, C, L, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, ag, bY, d6, d7, d8, d9, bZ, ea, aG, eb int32
	var N, b0, b1, ec, ed, ee, b2, D, b3, ef, eg, h, b4, b5, b6, eh int32
	var ei, b7, b8, b9, ca, aH, ah, ej, cb, ek, aI, ai, aj, ak, cc, al int32
	var g, O, aJ, e, r, el, em, cd, en, aK, ce, aL, cf, aM, cg, aN int32
	var ch, ci, eo, ep, eq, cj, ck, cl, er, aO, es, P, cm, cn, et, eu int32
	var ev, co, s, ew, ex, Q, R, cp, cq, aP, aQ, cr, cs, v, y, am int32
	var an, ct, o, cu, cv, cw, cx, ey, ez, eA, eB, cy, cz, cA, cB, cC int32
	var eC, aR, eD, S, cD, cE, eE, eF, eG, cF, t, eH, cG, eI, cH, eJ int32
	var eK, j, cI, cJ, cK, cL, eL, eM, ao, cM, aS, cN, cO, cP, cQ, cR int32
	var cS, eN, aT, eO, T, cT, cU, eP, eQ, eR, cV, u, eS, eT, U, V int32
	var cW, cX, aU, aV, cY, cZ, w, z, ap, aq, c0, ar, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, f, as, da, db, dc, eU, eV, W, X, dd, de int32
	var aW, aX, df, dg, x, A, at, au, dh, av, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, Y, aY, aZ, a0, dr, ds, a1, a2, a3, Z, aa, ab, dt int32
	var du, c, d, dv, E, F, dw, dx, ac int32
	dy = m.G0
	b = dy - 16
	m.G0 = b
	a4 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[118])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[119])))
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aw, dA)
	a = m.M
	if G == 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		k = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	k = G
t:
	dE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[120])))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if a9 == 0 {
		goto ai
	}
	dG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	i = dG
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ak
	}
	if 1073741823 < ad {
		goto u
	}
	ba = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
al:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = m.Env.PyObject_VectorcallMethod(m, dJ, b+8, int32(-2147483647), H)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto e
	}
	ax = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		be = ax
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto e
	}
	be = bd
am:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = 1704
	if l == 0 {
		c = H
		d = ae
		goto a
	}
	dK = m.G9
	if l == dK {
		goto v
	}
	dL = m.G10
	if l == dL {
		goto v
	}
	dM = m.G5
	if l != dM {
		goto an
	}
v:
	dN = m.G9
	bj = base.B2i32(l == dN)
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if bj == 0 {
		goto x
	}
	bm = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[118])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aA, dP)
	a = m.M
	if I == 0 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		p = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bn + 1
	p = I
y:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G21
	if dT == dU {
		goto aq
	}
	bu = b + 12
	B = 0
	J = p
	bv = -2147483648
ar:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = Fn10092(m, J, bu, bv)
	a = m.M
	if B == bw {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	af = 0
	if n == af {
		c = af
		d = ae
		goto a
	}
	dV = m.G9
	if n == dV {
		goto A
	}
	dW = m.G10
	if n == dW {
		goto A
	}
	dX = m.G5
	if n != dX {
		goto as
	}
A:
	dY = m.G9
	bD = base.B2i32(n == dY)
at:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto B
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bD == 0 {
		goto x
	}
	bG = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[118])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aD, d0)
	a = m.M
	if K == 0 {
		goto au
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		q = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	q = K
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d5 = m.G21
	if d4 == d5 {
		goto av
	}
	bO = b + 12
	C = 0
	L = q
	bP = -2147483648
aw:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	bR = Fn10092(m, L, bO, bP)
	a = m.M
	if C == bQ {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if bR != 0 {
		ac = bR
		goto b
	}
	c = 0
	d = 1707
a:
	dv = m.G1
	Fn10080(m, dv+36722, d, dv+2360)
	a = m.M
	E = 0
	F = c
E:
	if F == 0 {
		ac = E
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		ac = E
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		ac = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ac = E
b:
	m.G0 = b + 16
	return ac
F:
	c = 0
	d = 1704
	goto a
ah:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, a6, dC)
	a = m.M
	if dD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn10099(m, aw)
	a = m.M
	if a7 == 0 {
		goto F
	}
	k = a7
	goto t
ai:
	dH = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	i = dH
	goto aj
h:
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		c = Z
		d = aa
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		c = Z
		d = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = Z
	d = aa
	goto a
G:
	if a3 == 0 {
		c = a1
		d = a2
		goto a
	}
	Z = a1
	aa = a2
	ab = a3
	goto h
i:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	a1 = aY
	a2 = aZ
	a3 = a0
	goto G
I:
	Y = do
	aY = dp
	aZ = dq
	a0 = 0
	goto i
x:
	ag = 0
	bY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[118])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[124])))
	d8 = m.G9
	d9 = m.Env.PyDict_SetItem(m, d6, d7, d8)
	a = m.M
	if ag <= d9 {
		goto ay
	}
	c = ag
	d = 1710
	goto a
J:
	do = bW
	dp = bX
	dq = 1704
	goto I
ak:
	ay = 1704
	az = 0
	if 1073741823 < ad {
		c = az
		d = ay
		goto a
	}
	bi = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		c = az
		d = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = az
	d = ay
	goto a
an:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bg <= bh {
		bj = bh
		goto ao
	}
	bW = l
	bX = bg
	goto J
ap:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto az
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bo, dR)
	a = m.M
	if dS == 0 {
		c = H
		d = ae
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bp = Fn10099(m, aA)
	a = m.M
	if bp == 0 {
		c = H
		d = ae
		goto a
	}
	p = bp
	goto y
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bu = b + 8
	B = aC
	J = aB
	bv = 1
	goto ar
as:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bC < bB {
		bW = n
		bX = bB
		goto J
	}
	bD = bC
	goto at
au:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto L
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bI, d2)
	a = m.M
	if d3 != 0 {
		goto aC
	}
	c = af
	d = 1707
	goto a
L:
	bJ = Fn10099(m, aD)
	a = m.M
	if bJ != 0 {
		q = bJ
		goto C
	}
	c = af
	d = 1707
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
av:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK + 1
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bO = b + 8
	C = aF
	L = aE
	bP = 1
	goto aw
ay:
	bZ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[118])))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[125])))
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aG, eb)
	a = m.M
	if N == 0 {
		goto aF
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		D = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b0 + 1
	D = N
N:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	h = Fn10092(m, eg, b+12, -2147483647)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if h != 0 {
		goto aG
	}
	c = b3
	d = 1714
	goto a
aF:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto P
	}
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, b1, ed)
	a = m.M
	if ee != 0 {
		goto aH
	}
	c = ag
	d = 1714
	goto a
P:
	b2 = Fn10099(m, aG)
	a = m.M
	if b2 != 0 {
		D = b2
		goto N
	}
	c = ag
	d = 1714
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G32
	if b6 == eh {
		goto aI
	}
	ei = m.G31
	if b6 != ei {
		goto aJ
	}
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b7 <= 1073741823 {
		goto aK
	}
	al = 0
	g = h
	O = 0
j:
	aJ = b + 12
	e = 0
	r = al
k:
	if O != 0 {
		goto aL
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = m.G32
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if el != em {
		goto aM
	}
	if cd <= r {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(en+r<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce < 1073741824 {
		aM = aK
		cg = ce
		goto Q
	}
	aN = aK
R:
	f = aN
	as = r + 1
aN:
	if e == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dc + 1
aO:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = m.G21
	if eU == eV {
		goto aP
	}
	x = 0
	A = f
	at = -2147483648
	au = aJ
m:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	av = Fn10092(m, A, au, at)
	a = m.M
	if x == dh {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if av != 0 {
		goto aQ
	}
	Z = f
	aa = 1715
	ab = g
	goto h
T:
	if 1073741823 < aI {
		al = ai
		g = aj
		O = ak
		goto j
	}
	cc = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		al = ai
		g = aj
		O = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	al = ai
	g = aj
	O = ak
	goto j
aJ:
	ca = 1714
	aH = 0
	ah = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ah == aH {
		do = h
		dp = aH
		dq = ca
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ej)+112))
	if cb == 0 {
		Y = h
		aY = aH
		aZ = ca
		a0 = ah
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ek
	ai = -1
	aj = ah
	ak = cb
	goto T
aK:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	b9 = 0
	aI = b8
	ai = b9
	aj = h
	ak = b9
	goto T
c:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[118])))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	es = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, er, aO, es)
	a = m.M
	if P == 0 {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		s = P
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
	s = P
V:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G21
	if ew == ex {
		goto aS
	}
	v = 0
	y = s
	am = -2147483648
	an = aJ
o:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	o = Fn10092(m, y, an, am)
	a = m.M
	if v == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if o != 0 {
		goto aT
	}
	c = e
	d = 1717
	goto a
aL:
	ch = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ch != 0 {
		f = ch
		as = r
		goto aN
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto c
	}
	eo = m.G23
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn10169(m, ci, ep)
	a = m.M
	if eq != 0 {
		goto aU
	}
	Z = e
	aa = 1714
	ab = g
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cg + 1
	aN = aM
	goto R
aM:
	if cd <= r {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cf {
		aN = aL
		goto R
	}
	aM = aL
	cg = cf
	goto Q
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
aR:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto X
	}
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, cn, eu)
	a = m.M
	if ev != 0 {
		goto aV
	}
	c = e
	d = 1717
	goto a
X:
	co = Fn10099(m, aO)
	a = m.M
	if co != 0 {
		s = co
		goto V
	}
	c = e
	d = 1717
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aS:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cp + 1
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq + 1
aX:
	aP = 1
	aQ = b + 8
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		v = R
		y = Q
		am = aP
		an = aQ
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		v = R
		y = Q
		am = aP
		an = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = R
	y = Q
	am = aP
	an = aQ
	goto o
aT:
	ey = m.G9
	if o == ey {
		goto Y
	}
	ez = m.G10
	if o == ez {
		goto Y
	}
	eA = m.G5
	if o != eA {
		goto aY
	}
Y:
	eB = m.G9
	cz = base.B2i32(o == eB)
aZ:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if cz == 0 {
		goto d
	}
	cC = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[118])))
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[119])))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aR, eD)
	a = m.M
	if S == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		t = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cD + 1
	t = S
aa:
	eH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[120])))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cH == 0 {
		goto a1
	}
	eJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, t, cG)
	a = m.M
	j = eJ
a2:
	if j != 0 {
		goto a3
	}
	Y = t
	aY = e
	aZ = 1718
	a0 = 0
	goto i
aY:
	cy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto aZ
	}
	a1 = e
	a2 = 1717
	a3 = o
	goto G
d:
	cS = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[118])))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[123])))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aT, eO)
	a = m.M
	if T == 0 {
		goto a4
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		u = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cT + 1
	u = T
ab:
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eT = m.G21
	if eS == eT {
		goto a5
	}
	w = 0
	z = u
	ap = -2147483648
	aq = aJ
q:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ar = Fn10092(m, z, aq, ap)
	a = m.M
	if w == c0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	if ar != 0 {
		goto a6
	}
	c = e
	d = 1721
	goto a
a0:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ad
	}
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, cE, eF)
	a = m.M
	if eG != 0 {
		goto a7
	}
	c = e
	d = 1718
	goto a
ad:
	cF = Fn10099(m, aR)
	a = m.M
	if cF != 0 {
		t = cF
		goto aa
	}
	c = e
	d = 1718
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a1:
	eK = m.Env.PyObject_GetAttr(m, t, cG)
	a = m.M
	j = eK
	goto a2
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cK + 1
a8:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, eM, b+8, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto s
	}
	aS = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		cO = aS
		goto a9
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN
a9:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ao == 0 {
		c = e
		d = 1718
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
a4:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto af
	}
	eP = m.G16
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cU, eQ)
	a = m.M
	if eR != 0 {
		goto ba
	}
	c = e
	d = 1721
	goto a
af:
	cV = Fn10099(m, aT)
	a = m.M
	if cV != 0 {
		u = cV
		goto ab
	}
	c = e
	d = 1721
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a5:
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cW + 1
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cX + 1
bc:
	aU = 1
	aV = b + 8
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		w = V
		z = U
		ap = aU
		aq = aV
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		w = V
		z = U
		ap = aU
		aq = aV
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = V
	z = U
	ap = aU
	aq = aV
	goto q
a6:
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		E = c7
		F = e
		goto E
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	E = c9
	F = e
	goto E
aP:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dd + 1
bd:
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de + 1
be:
	aW = 1
	aX = b + 8
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		x = X
		A = W
		at = aW
		au = aX
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	if dg != 0 {
		x = X
		A = W
		at = aW
		au = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = X
	A = W
	at = aW
	au = aX
	goto m
aQ:
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		e = f
		r = as
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		e = f
		r = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = f
	r = as
	goto k
}
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, at, b7, K, au, W, av, X, aw, Y, b8, b9, Z, ax, aa int32
	var ay, L, ca, cb, cc, ab, cd, ce, az, ac, ad, aA, cf, aB, aC, ae int32
	var s, t, cg, ch, ci, cj, aD, aE, l, o, ck, af, cl, w, aF, aG int32
	var cm, cn, co, aH, p, aI, aJ, aK, cp, aL, cq, aM, cr, cs, i, aN int32
	var ct, cu, cv, cw, aO, cx, N, aP, aQ, aR, aS, cy, aT, cz, aU, cA int32
	var cB, j, cC, cD, cE, cF, aV, aW, aX, aY, aZ, cG, ag, cH, x, a0 int32
	var a1, cI, cJ, cK, a2, k, cL, a3, cM, a4, cN, cO, n, O, a5, cP int32
	var cQ, ah, ai, a6, a7, a8, a9, ba, u, y, bb, bc, f, bd, be, bf int32
	var bg, P, cR, cS, cT, cU, bh, bi, bj, bk, bl, q, bm, cV, bn, cW int32
	var bo, cX, cY, e, cZ, bp, c0, bq, c1, c2, d, z, c3, br, c4, c5 int32
	var c6, aj, c7, c8, c9, bs, bt, bu, da, bv, db, Q, ak, dc, bw, bx int32
	var dd, by, bz, A, bA, al, am, an, de, df, ao, bB, dg, ap, dh, di int32
	var dj, bC, bD, bE, dk, dl, dm, dn, do, dp, bF, dq, bG, dr, ds, dt int32
	var du, dv, bH, dw, dx, dy, dz, dA, dB, bI, dC, aq, dD, dE, r, bJ int32
	var c, bK, bL, bM, bN, B, C, v, bO, bP, bQ, bR, bS, dF, dG, D int32
	var bT, E, F, bU, bV, ar, as, g, bW, h, R, bX, bY, S, bZ, b0 int32
	var G, T, dH, dI, dJ, U, b1, b2, V, b3, b4, b5, H int32
	var dK int64
	var dL, dM, I, J float64
	_, _ = cc, dJ
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto q
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 94728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21920
	ca = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+104287, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	b5 = m.G1
	Fn11364(m, b5+94709, 82, b5+2380)
	a = m.M
	H = 0
i:
	m.G0 = b + 80
	return H
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 94728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 21920
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, T+104287, b+32)
	a = m.M
	goto g
R:
	G = s + 2
	goto f
S:
	G = s + 3
	goto f
j:
	aE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[130])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[131])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, af, cl)
	a = m.M
	if w == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
r:
	aI = m.Env.PyObject_IsInstance(m, l, p)
	a = m.M
	if aI != -1 {
		goto U
	}
	E = p
	F = 83
s:
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		g = F
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bV
	if bV != 0 {
		g = F
		goto b
	}
	ar = E
	as = F
t:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = as
b:
	bW = m.G1
	Fn11364(m, bW+94709, g, bW+2380)
	a = m.M
	h = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = h
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		H = h
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		H = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = h
	goto i
u:
	az = (2 - l2) & 3
	if az == 0 {
		ae = l2
		goto V
	}
	ac = l2
	ad = b + 56 + l2<<2
	aA = az
W:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
		G = ac
		goto f
	}
	aB = ac + 1
	aC = aA + -1
	if aC != 0 {
		ac = aB
		ad = ad + 4
		aA = aC
		goto W
	}
	ae = aB
V:
	if uint32(l2+1) < 3 {
		goto j
	}
	s = ae
	t = b + 56 + ae<<2
X:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if cg == 0 {
		G = s
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ch != 0 {
		goto Y
	}
	G = s + 1
	goto f
O:
	ab = 0
	cd = m.G1
	ce = Fn11492(m, l3, au, b+64, ab, b+56, l2, K, cd+94728, ab)
	a = m.M
	if ce < ab {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = 0
	b8 = m.G1
	b9 = Fn11492(m, l3, au, b+64, Y, b+56, l2, K, b8+94728, Y)
	a = m.M
	if b9 < Y {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto q
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ci == 0 {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cj == 0 {
		goto S
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto j
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto v
	}
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aG, cn)
	a = m.M
	if co != 0 {
		goto ad
	}
	g = 83
	goto b
v:
	aH = Fn11367(m, af)
	a = m.M
	if aH != 0 {
		p = aH
		goto r
	}
	g = 83
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if aI == 0 {
		goto ae
	}
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aM == 0 {
		goto af
	}
	cr = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	i = cr
ag:
	aN = 84
	if i == 0 {
		g = aN
		goto b
	}
	ct = m.G9
	if i == ct {
		goto x
	}
	cu = m.G10
	if i == cu {
		goto x
	}
	cv = m.G5
	if i != cv {
		goto ah
	}
x:
	cw = m.G9
	aQ = base.B2i32(i == cw)
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	cy = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aU == 0 {
		goto aj
	}
	cA = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	j = cA
ak:
	if j == 0 {
		g = aN
		goto b
	}
	cC = m.G9
	if j == cC {
		goto A
	}
	cD = m.G10
	if j == cD {
		goto A
	}
	cE = m.G5
	if j != cE {
		goto al
	}
A:
	cF = m.G9
	aW = base.B2i32(j == cF)
am:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if aW == 0 {
		goto z
	}
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[130])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[133])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if x == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
	k = x
C:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[134])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ao
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	n = cN
ap:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < O {
		goto D
	}
	a5 = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = m.G21
	if cP == cQ {
		goto ar
	}
	ba = b + 68
	u = 0
	y = n
	bb = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bc = 0
	f = Fn11362(m, y, ba, bb, bc)
	a = m.M
	if u == bc {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	P = 86
	if f == 0 {
		g = P
		goto b
	}
	cR = m.G9
	if f == cR {
		goto F
	}
	cS = m.G10
	if f == cS {
		goto F
	}
	cT = m.G5
	if f != cT {
		goto at
	}
F:
	cU = m.G9
	bl = base.B2i32(f == cU)
au:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl != 0 {
		goto av
	}
	if 1073741823 < q {
		goto G
	}
	bm = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cV = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[135])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bo == 0 {
		goto aw
	}
	cX = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, o, bn)
	a = m.M
	e = cX
ax:
	if e == 0 {
		g = P
		goto b
	}
	cZ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[135])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bq == 0 {
		goto ay
	}
	c1 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	d = c1
az:
	if d != 0 {
		goto aA
	}
	C = e
	v = 0
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if v == 0 {
		g = P
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		g = P
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	bS = 86
	if bR == 0 {
		ar = v
		as = bS
		goto t
	}
	g = bS
	goto b
ae:
	cx = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[136])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		h = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	h = N
	goto c
af:
	cs = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	i = cs
	goto ag
ah:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aQ = aO
		goto ai
	}
	E = i
	F = 84
	goto s
z:
	dF = m.G9
	dG = m.G10
	if o == l {
		goto aB
	}
	D = dF
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		h = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	h = D
	goto c
aj:
	cB = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	j = cB
	goto ak
al:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto am
	}
	E = j
	F = 84
	goto s
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto J
	}
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK != 0 {
		goto aD
	}
	g = 86
	goto b
J:
	a2 = Fn11367(m, ag)
	a = m.M
	if a2 != 0 {
		k = a2
		goto C
	}
	g = 86
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	cO = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	n = cO
	goto ap
aq:
	if O <= 1073741823 {
		goto aE
	}
	g = 86
	goto b
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ba = b + 64
	u = ai
	y = ah
	bb = 3
	goto as
at:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bh <= bi {
		bl = bi
		goto au
	}
	C = f
	v = bh
	goto H
aE:
	bj = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 86
	if bj != 0 {
		g = bk
		goto b
	}
	ar = k
	as = bk
	goto t
ay:
	c2 = m.Env.PyObject_GetAttr(m, l, bp)
	a = m.M
	d = c2
	goto az
av:
	if 1073741823 < q {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = f
	goto c
aw:
	cY = m.Env.PyObject_GetAttr(m, o, bn)
	a = m.M
	e = cY
	goto ax
aA:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G29
	if z != c3 {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G29
	if br != c4 {
		goto aI
	}
	dL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	c5 = m.G9
	if base.F64_eq(dM, dL) != 0 {
		goto e
	}
	c = c5
a:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
	goto c
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
	c = r
	goto a
N:
	dE = m.G10
	r = dE
	goto k
o:
	dD = m.G9
	if aq != 0 {
		r = dD
		goto k
	}
	goto N
e:
	dC = m.G10
	c = dC
	goto a
d:
	bI = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if bI == 0 {
		C = e
		v = d
		goto H
	}
	c = bI
	goto a
aH:
	da = m.G28
	if z != da {
		goto aJ
	}
	if e == d {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G28
	if bv != db {
		goto aK
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != ak {
		goto aL
	}
	A = int32(uint32(Q) >> 3)
aM:
	if A == 0 {
		goto N
	}
	if A == 1 {
		goto aN
	}
	bA = A<<2 + 8
	al = e + bA
	am = A
	an = d + bA
aO:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = de - df
	if uint32(am) < 2 {
		aq = ao
		goto o
	}
	bB = -4
	if ao == 0 {
		al = al + bB
		am = am + -1
		an = an + bB
		goto aO
	}
	aq = ao
	goto o
aI:
	c6 = m.G28
	if br != c6 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aj) {
		goto aP
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c8 = m.G9
	if base.F64_eq(I, base.F64_convert_i32_s(c7*(1-aj&3))) != 0 {
		goto e
	}
	c = c8
	goto a
aP:
	c9 = m.G9
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		c = c9
		goto a
	}
	bs = aj & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aQ
	}
	bt = m.G9
	if 1 < uint32(bs) {
		c = bt
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto d
	}
	c = bt
	goto a
aQ:
	bu = m.G9
	if bs == 0 {
		c = bu
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bu
	goto a
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = dA - dB
	goto o
aJ:
	dk = m.G27
	if z != dk {
		goto aR
	}
	if e == d {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G27
	if dl != dm {
		goto d
	}
	dn = m.G9
	do = m.G10
	dp = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if dp != 0 {
		goto aS
	}
	bF = dn
aT:
	c = bF
	goto a
aK:
	dg = m.G29
	if bv != dg {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ap) {
		goto aU
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	di = m.G9
	if base.F64_ne(J, base.F64_convert_i32_s(dh*(1-ap&3))) != 0 {
		c = di
		goto a
	}
	goto e
aL:
	dc = m.G9
	bw = 3
	bx = Q & bw
	if bx != ak&bw {
		r = dc
		goto k
	}
	dd = m.G9
	by = 3
	bz = int32(uint32(Q) >> (uint(by) % 32))
	if base.B2i32(bz-int32(uint32(ak)>>(uint(by)%32)) != 0)&base.B2i32(bx != 1) != 0 {
		r = dd
		goto k
	}
	A = bz
	goto aM
aU:
	dj = m.G9
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		c = dj
		goto a
	}
	bC = ap & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aV
	}
	bD = m.G9
	if 1 < uint32(bC) {
		c = bD
		goto a
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		c = bD
		goto a
	}
	goto d
aV:
	bE = m.G9
	if bC == 0 {
		c = bE
		goto a
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bE
	goto a
aR:
	dq = m.G35
	if z != dq {
		goto aW
	}
	if e == d {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = m.G35
	if bG != dr {
		goto aX
	}
	ds = Fn11510(m, e, d)
	a = m.M
	c = ds
	goto a
aS:
	bF = do
	goto aT
aW:
	dv = m.G36
	if z != dv {
		goto d
	}
	if e == d {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = m.G36
	if bH != dw {
		goto aY
	}
	dx = Fn11512(m, e, d)
	a = m.M
	c = dx
	goto a
aX:
	dt = m.G36
	if bG != dt {
		goto d
	}
	du = Fn11511(m, e, d)
	a = m.M
	c = du
	goto a
aY:
	dy = m.G35
	if bH != dy {
		goto d
	}
	dz = Fn11513(m, e, d)
	a = m.M
	c = dz
	goto a
aB:
	D = dG
	goto aC
}
func Fn11894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cU, b, cV, af, ag, aI, cW, cX, t, Q, cY, cZ, c0, R, aJ int32
	var u, aK, c1, h, aL, S, c2, c3, c4, aM, aN, c5, aO, c6, aP, c7 int32
	var c8, y, aQ, c9, da, aR, aS, T, db, aT, aU, aV, g, ah, aW, k int32
	var l, v, dc, dd, aX, de, ai, aY, aj, aZ, a0, ak, al, a1, a2, df int32
	var dg, dh, a3, a4, a5, di, a6, j, a7, a8, a9, n, ba, dj, dk, dl int32
	var dm, dn, do, z, am, bb, bc, bd, dp, dq, dr, ds, dt, du, be, bf int32
	var dv, B, bg, bh, bi, c, bj, bk, dw, dx, dy, A, an, bl, bm, bn int32
	var dz, dA, dB, dC, dD, dE, bo, bp, dF, C, d, bq, dG, U, dH, dI int32
	var dJ, br, dK, dL, dM, dN, bs, bt, dO, bu, bv, dP, bw, dQ, bx, dR int32
	var by, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, V, d2, bz, d3, bA int32
	var bB, bC, d4, bD, bE, d5, d6, bF, d7, bG, bH, d8, d9, bI, ea, eb int32
	var ec, bJ, bK, ed, bL, ee, bM, ef, bN, eg, bO, ao, bP, eh, ei, bQ int32
	var ej, bR, ek, el, em, en, eo, ep, eq, er, es, et, ap, bS, eu, bT int32
	var i, W, ev, aq, X, bU, e, ew, ex, ey, bV, ar, bW, bX, bY, bZ int32
	var ez, eA, eB, eC, eD, b0, as, eE, eF, D, eG, at, Y, b1, f, eH int32
	var eI, b2, b3, b4, b5, b6, eJ, eK, eL, eM, au, eN, av, Z, b7, o int32
	var p, b8, b9, ca, cb, cc, cd, eO, eP, eQ, aa, ab, ce, cf, eR, eS int32
	var aw, eT, cg, ax, eU, eV, eW, eX, ac, ay, az, ch, E, eY, eZ, ad int32
	var ci, cj, aA, ck, cl, e0, F, G, H, cm, w, cn, co, cp, cq, cr int32
	var I, q, r, J, x, K, cs, ct, cu, cv, cw, cx, cy, cz, aB, aC int32
	var aD, cA, L, N, O, cB, cC, cD, cE, cF, cG, cH, cI, s, ae, cJ int32
	var cK, cL, P int32
	var e1, e2, e3, cM, cN, e4, e5, cO, cP, e6, e7, cQ, aE int64
	var e8, e9, cR, cS, aF, fa, aG, cT float64
	_, _, _, _, _, _ = c0, c4, dl, d0, es, eQ
	aH = 0
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cV = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	if l3 == aH {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 31681
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 104833
	c2 = m.G12
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+104287, b+64)
	a = m.M
c:
	cL = m.G1
	Fn11626(m, cL+31659, 745, cL+2932)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		P = s
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		P = s
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		P = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = s
	goto f
ah:
	c5 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aP == 0 {
		goto ai
	}
	c7 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	y = c7
aj:
	if y != 0 {
		goto ak
	}
	cy = 748
al:
	cz = 0
	aB = cz
	aC = cz
	aD = cy
H:
	cA = m.G1
	Fn11626(m, cA+31659, aD, cA+2932)
	a = m.M
	L = aB
	N = aC
	O = 0
am:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto I
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if y == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if N == 0 {
		s = O
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		s = O
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		s = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = O
	goto d
an:
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	c1 = m.G36
	h = Fn11635(m, c1, b+124, -2147483648)
	a = m.M
	if h != 0 {
		goto ah
	}
	aL = m.G1
	Fn11626(m, aL+31659, 747, aL+2932)
	a = m.M
	s = 0
	goto d
F:
	if l2 != 1 {
		goto ag
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	u = R
	goto r
G:
	cW = m.G1
	cX = Fn11780(m, l3, l1+l2<<2, b+120, b+116, l2, af, cW+31681)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cX < 0 {
		goto an
	}
	if l2 != 0 {
		u = t
		goto r
	}
	if t != 0 {
		u = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q + 31681
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 104833
	cY = m.G12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+104287, b+96)
	a = m.M
	goto c
af:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	goto G
ai:
	c8 = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	y = c8
	goto aj
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c9 = m.G32
	if aQ == c9 {
		goto aq
	}
	da = m.G31
	if aQ != da {
		goto ar
	}
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		aS = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
	aS = 0
as:
	aV = aS
	g = u
	ah = 0
at:
	aW = 0
	k = aW
	l = aW
	v = aV
au:
	if ah != 0 {
		goto av
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G32
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dc != dd {
		goto aw
	}
	if aX <= v {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(de+v<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aY < 1073741824 {
		a0 = aY
		ak = ai
		goto J
	}
	al = ai
K:
	j = al
	a7 = v + 1
ax:
	if k == 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if n != 0 {
		goto ay
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 96800
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ba+57119, b)
	a = m.M
az:
	bg = 0
	bh = j
	bi = 750
aA:
	I = l
	q = 0
	r = bg
	J = bh
	x = g
	K = bi
h:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cs {
		goto L
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	if ct != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if r == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = J
	aC = I
	aD = K
	goto H
M:
	cr = 0
	I = cn
	q = cr
	r = cr
	J = co
	x = cp
	K = cq
	goto h
ar:
	T = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if T == 0 {
		cy = 749
		goto al
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if aT != 0 {
		aV = -1
		g = T
		ah = aT
		goto at
	}
	aU = 0
	cn = aU
	co = aU
	cp = T
	cq = 749
	goto M
b:
	I = c
	q = 0
	r = w
	J = j
	x = g
	K = 751
	goto h
N:
	I = c
	q = cm
	r = 0
	J = j
	x = g
	K = 751
	goto h
e:
	I = c
	q = 0
	r = G
	J = p
	x = g
	K = H
	goto h
aB:
	G = aa
	H = 753
	goto e
v:
	if l == 0 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G28
	dy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[139])))
	if dw != dx {
		goto aC
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an&1 == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		d = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	d = A
O:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = m.G29
	if bq != dG {
		goto aE
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G29
	if U != dH {
		goto aF
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dI = m.Env.PyFloat_FromDouble(m, base.F64_mul(e8, e9))
	a = m.M
	i = dI
a:
	if i == 0 {
		w = d
		goto b
	}
	W = i
x:
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = ev
	X = W
aG:
	if 1073741823 < aq {
		e = X
		goto i
	}
	bU = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		e = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = X
i:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ex = m.G28
	ey = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[140])))
	if ew != ex {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar&1 == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW <= 1073741823 {
		goto aI
	}
	f = e
z:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G28
	if eH != eI {
		goto aJ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b2&1 == 0 {
		goto aK
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3 <= 1073741823 {
		goto aL
	}
	o = f
A:
	p = Fn11891(m, j, o, 1)
	a = m.M
	if p == 0 {
		cm = o
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if cc != 0 {
		goto aM
	}
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd + 11775
	eO = m.G13
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, cd+57119, b+16)
	a = m.M
	G = 0
	H = 752
	goto e
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	di = m.G35
	a6 = Fn11635(m, di, b+124, -2147483647)
	a = m.M
	if a6 == a5 {
		goto aN
	}
	L = k
	N = l
	O = a6
	goto am
av:
	a1 = m.T0[ah].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if a1 != 0 {
		j = a1
		a7 = v
		goto ax
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto g
	}
	df = m.G23
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn11666(m, a2, dg)
	a = m.M
	if dh != 0 {
		goto aO
	}
	bg = 0
	bh = k
	bi = 749
	goto aA
J:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	al = ak
	goto K
aw:
	if aX <= v {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		al = aj
		goto K
	}
	a0 = aZ
	ak = aj
	goto J
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aN:
	aB = k
	aC = l
	aD = 754
	goto H
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dn = m.G28
	do = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[141])))
	if dm != dn {
		goto aP
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am&1 == 0 {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		c = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
	c = z
	goto v
j:
	if B != 0 {
		c = B
		goto v
	}
	goto az
aR:
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bc != 0 {
		goto aS
	}
	bf = be
aT:
	dv = m.Env.PyLong_FromLong(m, bf|2)
	a = m.M
	B = dv
	goto j
aP:
	du = m.Env.PyNumber_Or(m, n, z)
	a = m.M
	B = du
	goto j
aQ:
	bc = am & 2
	bd = int32(uint32(am) >> 3)
	if bd == 1 {
		goto aR
	}
	if bd != 2 {
		goto aU
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	cM = e2<<30 | e3
	if bc != 0 {
		goto aV
	}
	cN = cM
aW:
	dp = m.Env.PyLong_FromLongLong(m, cN|2)
	a = m.M
	B = dp
	goto j
aU:
	dq = m.G28
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+60))
	dt = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	B = dt
	goto j
aV:
	cN = 0 - cM
	goto aW
aS:
	bf = 0 - be
	goto aT
k:
	if C != 0 {
		d = C
		goto O
	}
	cn = c
	co = j
	cp = g
	cq = 751
	goto M
aX:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bm != 0 {
		goto aY
	}
	bp = bo
aZ:
	dF = m.Env.PyLong_FromLong(m, bp^1)
	a = m.M
	C = dF
	goto k
aC:
	dE = m.Env.PyNumber_Xor(m, c, A)
	a = m.M
	C = dE
	goto k
aD:
	bm = an & 2
	bn = int32(uint32(an) >> 3)
	if bn == 1 {
		goto aX
	}
	if bn != 2 {
		goto a0
	}
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cO = e4<<30 | e5
	if bm != 0 {
		goto a1
	}
	cP = cO
a2:
	dz = m.Env.PyLong_FromLongLong(m, cP^1)
	a = m.M
	C = dz
	goto k
a0:
	dA = m.G28
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+56))
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	C = dD
	goto k
a1:
	cP = 0 - cO
	goto a2
aY:
	bp = 0 - bo
	goto aZ
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
	W = c
	goto x
B:
	cT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(cT, float64(0)) != 0 {
		goto a3
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS < 1073741824 {
		bT = bS
		goto S
	}
	W = c
	goto x
aE:
	d1 = m.G28
	if bq != d1 {
		goto a4
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = m.G28
	if V != d2 {
		goto a5
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bz) {
		goto a6
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = d3 * (1 - bz&3)
	if bA != 0 {
		goto a7
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		W = c
		goto x
	}
	bT = bB
	goto S
aF:
	dJ = m.G28
	if U != dJ {
		goto a8
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(br) {
		goto a9
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = base.F64_convert_i32_s(dK * (1 - br&3))
	goto B
a8:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if dM&1 == 0 {
		goto C
	}
	dN = m.G29
	bs = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	if bs == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if bt == 0 {
		goto C
	}
	dO = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = dO
	goto a
a9:
	cR = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(cR, float64(-1)) != 0 {
		aG = cR
		goto B
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		aG = float64(-1)
		goto B
	}
	w = d
	goto b
C:
	bu = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if bu == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv == 0 {
		goto l
	}
	dP = m.G37
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dP != bw {
		i = bw
		goto a
	}
	dQ = m.G37
	bx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bx {
		goto l
	}
	dR = m.G37
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	if by != 0 {
		goto l
	}
	dS = m.G37
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 42
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, dX+104678, b+32)
	a = m.M
	w = d
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	X = d
	goto aG
a4:
	et = m.Env.PyNumber_Multiply(m, c, d)
	a = m.M
	i = et
	goto a
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if bJ == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bK == 0 {
		goto m
	}
	ed = m.G37
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ed != bL {
		i = bL
		goto a
	}
	ee = m.G37
	bM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bM {
		goto m
	}
	ef = m.G37
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = bN
	if bN != 0 {
		goto m
	}
	eg = m.G37
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
m:
	bO = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if bO == 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ao == 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bP) {
		goto ba
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ei = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, eh*(1-bP&3))
	a = m.M
	i = ei
	goto a
a5:
	d9 = m.G29
	if V != d9 {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bI) {
		goto bb
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = base.F64_convert_i32_s(ea * (1 - bI&3))
V:
	fa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ec = m.Env.PyFloat_FromDouble(m, base.F64_mul(aF, fa))
	a = m.M
	i = ec
	goto a
W:
	d7 = m.G28
	bG = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	if bG == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if bH == 0 {
		goto D
	}
	d8 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = d8
	goto a
a6:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d6&1 == 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF <= 1073741823 {
		goto bc
	}
	e = d
	goto i
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto W
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = d4 * (1 - bC&3)
	if bD != 0 {
		goto bd
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto be
	}
	e = d
	goto i
bd:
	d5 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bD)*base.I64_extend_i32_s(bA))
	a = m.M
	i = d5
	goto a
be:
	ap = bE + 1
	goto T
bc:
	ap = bF + 1
	goto T
bb:
	cS = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cS, float64(-1)) != 0 {
		aF = cS
		goto V
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		w = d
		goto b
	}
	aF = float64(-1)
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 42
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+12))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 120
	eq = m.G12
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+104678, b+48)
	a = m.M
	w = d
	goto b
ba:
	bQ = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	if bQ != -1 {
		bR = bQ
		goto bf
	}
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej != 0 {
		w = d
		goto b
	}
	bR = -1
bf:
	ek = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	i = ek
	goto a
a3:
	eu = m.Env.PyFloat_FromDouble(m, base.F64_mul(aG, cT))
	a = m.M
	i = eu
	goto a
X:
	if 1073741823 < at {
		f = Y
		goto z
	}
	b1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		f = Y
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = Y
	goto z
n:
	if D == 0 {
		cm = e
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	at = eG
	Y = D
	goto X
bg:
	eF = m.Env.PyLong_FromLong(m, int32(uint32(as)>>8))
	a = m.M
	D = eF
	goto n
y:
	eE = m.Env.PyNumber_Rshift(m, e, bV)
	a = m.M
	D = eE
	goto n
aH:
	bY = ar & 2
	bZ = int32(uint32(ar) >> 3)
	if bZ == 1 {
		goto bh
	}
	if bZ != 2 {
		goto bi
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cQ = e6<<30 | e7
	if bY != 0 {
		goto bj
	}
	aE = cQ
bk:
	if aE < 0 {
		goto y
	}
	ez = m.Env.PyLong_FromLongLong(m, int64(uint64(aE)>>8))
	a = m.M
	D = ez
	goto n
aI:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	at = bX
	Y = e
	goto X
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bY != 0 {
		goto bl
	}
	as = b0
bm:
	if 0 <= as {
		goto bg
	}
	goto y
bi:
	eA = m.G28
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+48))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+48))
	eD = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	D = eD
	goto n
bj:
	aE = 0 - cQ
	goto bk
bl:
	as = 0 - b0
	goto bm
Y:
	if 1073741823 < av {
		o = Z
		goto A
	}
	b7 = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		o = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = Z
	goto A
Z:
	if au == 0 {
		w = f
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	av = eN
	Z = au
	goto Y
aJ:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[142])))
	eM = m.Env.PyNumber_And(m, f, eL)
	a = m.M
	au = eM
	goto Z
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b2&2 == 0 {
		b6 = b5
		goto bn
	}
	b6 = 1073741824 - b5
bn:
	eJ = m.Env.PyLong_FromLong(m, b6&255)
	a = m.M
	au = eJ
	goto Z
aL:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	av = b4
	Z = f
	goto Y
aM:
	aa = 0
	ab = Fn11887(m, cc, p)
	a = m.M
	if ab == 0 {
		G = aa
		H = 752
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = m.G28
	if eR != eS {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(aw) {
		goto ab
	}
	if aw&1 != 0 {
		ac = 0
		goto ac
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = eT * (1 - aw&2)
	if 255 < uint32(cg) {
		goto E
	}
	ac = cg
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay == 2147483647 {
		goto bo
	}
	az = m.Env.PyByteArray_Resize(m, h, ay+1)
	a = m.M
	if az == 0 {
		goto bp
	}
	if az != 1 {
		F = az
		goto o
	}
bo:
	ch = 753
	E = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	if E == 0 {
		G = aa
		H = ch
		goto e
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	ad = m.Env.PyObject_VectorcallMethod(m, eZ, b+120, int32(-2147483646), int32(0))
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	if ad == 0 {
		G = aa
		H = ch
		goto e
	}
	aA = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		F = aA
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		F = aA
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	F = aA
o:
	if F != -1 {
		k = p
		l = c
		v = a7
		goto au
	}
ae:
	goto aB
E:
	eV = m.G1
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+104412)
	a = m.M
	goto ae
ab:
	ax = Fn11818(m, p)
	a = m.M
	if uint32(ax) < 256 {
		ac = ax
		goto ac
	}
	if ax != -1 {
		goto E
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto ae
	}
	goto E
bp:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*uint8)(unsafe.Add(a, uint32(e0+ay))) = uint8(ac)
	F = 0
	goto o
}
