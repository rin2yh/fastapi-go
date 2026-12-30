//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p83"
	"unsafe"
)

func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn370(m, l0)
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
	Fn530(m)
	a = m.M
	Fn359(m, cI+26275, T, cI+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX + 60990
	eu = m.G18
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bX+55644, b+176)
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
	c3 = m.G12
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
	c8 = m.G25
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 60990
	dj = m.G18
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bd+55644, b+16)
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
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetString(m, cQ, cO+26685)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = aE + 95682
		cU = m.G43
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		cW = m.Env.PyErr_Format(m, cV, aE+7274, b)
		a = m.M
		L = t
		N = 811
		O = 0
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = m.G12
	if aF == cX {
		goto as
	}
	cY = m.G29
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 16871
	dT = m.G18
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bH+55644, b+80)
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
	c5 = m.G30
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn383(m, aR, c6)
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
	df = m.G22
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
	db = m.G25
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 61056
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bs+55644, b+48)
	a = m.M
	R = 813
	S = 0
	goto c
ao:
	dm = m.G23
	if H == dm {
		goto L
	}
	dn = m.G24
	if H == dn {
		goto L
	}
	do = m.G5
	if H != do {
		goto aH
	}
L:
	dp = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 60990
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bi+55644, b+32)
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
	dw = m.G23
	if j == dw {
		goto O
	}
	dx = m.G24
	if j == dx {
		goto O
	}
	dy = m.G5
	if j != dy {
		goto aK
	}
O:
	dz = m.G23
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
	dE = m.G23
	if I == dE {
		goto Q
	}
	dF = m.G24
	if I == dF {
		goto Q
	}
	dG = m.G5
	if I != dG {
		goto aM
	}
Q:
	dH = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx + 61056
	dI = m.G18
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, bx+55644, b+64)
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
	dO = m.G23
	if k == dO {
		goto T
	}
	dP = m.G24
	if k == dP {
		goto T
	}
	dQ = m.G5
	if k != dQ {
		goto aP
	}
T:
	dR = m.G23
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ + 9999
		dY = m.G18
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bJ+55644, b+96)
		a = m.M
		X = 803
		Y = 0
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d1 == 0 {
		bK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK + 21051
		d2 = m.G18
		d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
		d4 = m.Env.PyErr_Format(m, d3, bK+55644, b+112)
		a = m.M
		X = 804
		Y = 0
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if d5 == 0 {
		bL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL + 9263
		d6 = m.G18
		d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
		d8 = m.Env.PyErr_Format(m, d7, bL+55644, b+128)
		a = m.M
		X = 805
		Y = 0
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if d9 == 0 {
		bM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM + 13576
		ea = m.G18
		eb = *(*int32)(unsafe.Add(a, uint32(ea)))
		ec = m.Env.PyErr_Format(m, eb, bM+55644, b+144)
		a = m.M
		X = 806
		Y = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K == 0 {
		bN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN + 61056
		ed = m.G18
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, bN+55644, b+160)
		a = m.M
		ao = 0
		goto j
	}
	eg = m.G23
	if K == eg {
		goto V
	}
	eh = m.G24
	if K == eh {
		goto V
	}
	ei = m.G5
	if K != ei {
		goto aS
	}
V:
	ej = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bS + 61056
	en = m.G18
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bS+55644, b+224)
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
	ex = m.G23
	if P == ex {
		goto X
	}
	ey = m.G24
	if P == ey {
		goto X
	}
	ez = m.G5
	if P != ez {
		goto aV
	}
X:
	eA = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7 + 55872
	eL = m.G18
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, b7+55644, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2 + 60990
	eE = m.G18
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, b2+55644, b+208)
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
func Fn753(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn632(m, dh+3796, n, dh+1605)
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
	aE = Fn635(m, aD)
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
	bk = Fn635(m, aG)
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
	dG = m.G11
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
	dY = m.G11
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
	eg = m.G11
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
	ey = m.G11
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
	eQ = m.G11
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
	e8 = m.G11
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
	A = Fn754(m, e+16, 6, fl+fm+fn+fo+fp+fq, b7<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b7)>>(uint(L)%32))&N|(b6<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b6)>>(uint(L)%32))&N)|(b8<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b8)>>(uint(L)%32))&N)|(b9<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b9)>>(uint(L)%32))&N)|(ca<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ca)>>(uint(L)%32))&N)|(cb<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(cb)>>(uint(L)%32))&N))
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
	bt = Fn635(m, aH)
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
	dH = m.G25
	if aI != dH {
		goto aV
	}
	dI = m.G25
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
	dL = m.G22
	if aI == dL {
		dM = m.G22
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
	bA = Fn635(m, aK)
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
	dZ = m.G25
	if aL != dZ {
		goto aY
	}
	d0 = m.G25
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
	d3 = m.G22
	if aL == d3 {
		d4 = m.G22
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
	bH = Fn635(m, aN)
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
	eh = m.G25
	if aO != eh {
		goto a1
	}
	ei = m.G25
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
	el = m.G22
	if aO == el {
		em = m.G22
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
	bO = Fn635(m, aQ)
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
	ez = m.G25
	if aR != ez {
		goto a4
	}
	eA = m.G25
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
	eD = m.G22
	if aR == eD {
		eE = m.G22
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
	bV = Fn635(m, aT)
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
	eR = m.G25
	if aU != eR {
		goto a7
	}
	eS = m.G25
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
	eV = m.G22
	if aU == eV {
		eW = m.G22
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
	b2 = Fn635(m, aW)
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
	e9 = m.G25
	if aX != e9 {
		goto ba
	}
	fa = m.G25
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
	fd = m.G22
	if aX == fd {
		fe = m.G22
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
	cr = Fn635(m, aZ)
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
	fB = m.G28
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
	B = Fn628(m, ac, cA, cB, cC)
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
	cQ = Fn635(m, a2)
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
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 12278
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21592
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aY = F + 4913
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto ab
	}
	aZ = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, F+102398, b)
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
	Fn632(m, cZ+12250, 319, cZ+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 12278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21592
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, af+102398, b+32)
	a = m.M
	goto i
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G9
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
	dg = Fn798(m, f, a1)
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
	Fn632(m, cH+12250, c, cH+1605)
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
	c2 = Fn760(m, l3, l1+l2<<2, b+64, ao, b+80, l2, ak, c1+12278, ao)
	a = m.M
	if c2 < ao {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ != 0 {
		W = aQ
		goto ai
	}
	c3 = m.G23
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto aj
	}
	c4 = m.G23
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
aj:
	aS = m.G23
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
	c7 = m.G23
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aW {
		goto ap
	}
	c8 = m.G23
	*(*int32)(unsafe.Add(a, uint32(c8))) = aW + 1
ap:
	aX = m.G23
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
	aY = F + 5666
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
	o = Fn619(m, dk)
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
	dq = m.G28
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
	H = Fn628(m, G, bb, ba, bc)
	a = m.M
	Fn602(m, av)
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
	Fn667(m, H, ax, ax, ax)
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
	dv = m.G23
	if i == dv {
		goto B
	}
	dw = m.G24
	if i == dw {
		goto B
	}
	dx = m.G5
	if i != dx {
		goto aD
	}
B:
	dy = m.G23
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
	dV = m.G9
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
	dY = Fn798(m, f, b3)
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
	dR = m.G23
	if k == dR {
		goto I
	}
	dS = m.G24
	if k == dS {
		goto I
	}
	dT = m.G5
	if k != dT {
		goto aO
	}
I:
	dU = m.G23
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
	p = Fn619(m, dG)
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
	dQ = m.G28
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
	N = Fn628(m, u, Y, Z, 0)
	a = m.M
	Fn602(m, L)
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
	Fn667(m, N, aD, aD, aD)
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
	d2 = m.G9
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
	d5 = Fn798(m, f, cb)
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
	eb = m.G23
	if j == eb {
		goto R
	}
	ec = m.G24
	if j == ec {
		goto R
	}
	ed = m.G5
	if j != ed {
		goto a4
	}
R:
	ee = m.G23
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
	q = Fn619(m, eh)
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
	ep = m.G28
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
	P = Fn628(m, O, cr, cq, cs)
	a = m.M
	Fn602(m, aI)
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
	Fn667(m, P, aJ, aJ, aJ)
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
func Fn2514(m *base.Module, l0 int32) int32 {
	a := m.M
	var cs, d, ct, aG, cu, cv, cw, aH, aI, R, ad, aJ, aK, aL, aM, aN int32
	var aO, ae, cx, cy, cz, cA, af, aP, ag, aQ, cB, aR, ah, cC, aS, cD int32
	var aT, aU, aV, aW, aX, aY, aZ, ai, f, D, a0, a1, aj, cE, cF, x int32
	var S, v, cG, cH, a2, a3, cI, a4, a5, ak, E, cJ, cK, al, T, am int32
	var an, U, V, ao, W, ap, aq, cL, cM, a6, a7, X, cN, Y, a8, a9 int32
	var cO, ba, bb, cP, y, bc, cQ, bd, cR, be, cS, bf, cT, bg, cU, bh int32
	var bi, bj, ar, Z, aa, cV, cW, cX, bk, cY, bl, cZ, bm, c0, bn, c1 int32
	var c2, bo, F, bp, bq, br, bs, c3, c4, bt, c5, c6, as, c7, bu, c8 int32
	var c9, da, at, db, dc, dd, de, au, df, dg, bv, dh, di, dj, dk, dl int32
	var dm, z, dn, do, dp, ab, A, bw, bx, dq, dr, ds, by, bz, bA, dt int32
	var av, du, w, bB, dv, dw, B, bC, dx, dy, dz, bD, bE, bF, bG, aw int32
	var dA, dB, dC, dD, ax, dE, dF, dG, dH, ay, dI, dJ, dK, dL, l, bH int32
	var bI, dM, dN, dO, G, dP, dQ, dR, dS, q, dT, H, bJ, dU, dV, dW int32
	var bK, bL, n, bM, bN, dX, dY, dZ, I, d0, d1, d2, d3, r, d4, J int32
	var bO, bP, d5, d6, d7, bQ, bR, o, bS, bT, d8, d9, ea, K, eb, ec int32
	var ed, ee, s, ef, L, bU, eg, eh, ei, bV, bW, p, bX, bY, ej, ek int32
	var el, N, em, en, eo, ep, t, eq, O, bZ, b0, er, es, et, b1, b2 int32
	var i, b3, az, b4, eu, ev, ew, b5, ex, ey, ez, P, eA, eB, eC, eD int32
	var u, eE, Q, b6, eF, eG, eH, b7, b8, C, b9, eI, eJ, eK, ca, cb int32
	var e, g, h, cc, cd, j, k, ce, cf, cg, aA, aB, ch, ci, eL, eM int32
	var eN, aC, aD, cj, ck, cl, cm, b, c, eO, cn, eP, eQ, aE, co, ac int32
	var eR, cp, cq, eS, eT, eU, eV, eW, eX, cr, aF int32
	_, _, _, _, _, _ = cB, dT, d4, ef, eq, eE
	cs = m.G0
	d = cs - 256
	m.G0 = d
	ct = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32])))
	if aG == 0 {
		goto B
	}
	if aG != l0 {
		goto C
	}
	aF = 0
l:
	m.G0 = d + 256
	return aF
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
D:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32]))) = l0
	R = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[33]))) = R
	ad = 0
	if R != 0 {
		goto E
	}
	b = ad
	c = 1
a:
	eO = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[32])))
	if cn == 0 {
		goto F
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
	if b^1|base.B2i32(eQ == 0) != 0 {
		ac = cn
		goto G
	}
	aE = m.G1
	Fn2524(m, aE+39824, c, aE+2089)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	if co == 0 {
		goto d
	}
	ac = co
G:
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32]))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
d:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[32])))
	if eX != 0 {
		goto H
	}
	cr = -1
I:
	aF = cr
	goto l
C:
	cu = m.G1
	cv = m.G6
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+99995)
	a = m.M
	aF = -1
	goto l
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
J:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34]))) = aL
	if aL == 0 {
		b = ad
		c = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[35]))) = aN
	if aN == 0 {
		b = ad
		c = 1
		goto a
	}
	aO = 0
	ae = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	cz = m.Env.PyObject_SetAttrString(m, cx, ae+82552, cy)
	a = m.M
	if !(aO <= cz) {
		b = aO
		c = 1
		goto a
	}
	cA = m.G7
	af = *(*int32)(unsafe.Add(a, uint32(cA)))
	if af&-65536 == 51314688 {
		goto K
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(af) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(af)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag + 39829
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag + 45249
	aQ = d + 48
	cB = m.Env.PyOS_snprintf(m, aQ, int32(200), ag+66868, d+aP)
	a = m.M
	aR = 1
	ah = 0
	cC = m.Env.PyErr_WarnEx(m, ah, aQ, aR)
	a = m.M
	if cC < ah {
		b = ah
		c = aR
		goto a
	}
K:
	aS = 0
	cD = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[36]))) = aT
	if aT == 0 {
		b = aS
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+102944, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[37]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+102944, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38]))) = aZ
	if aZ == 0 {
		b = aX
		c = 1
		goto a
	}
	ai = 0
	f = m.Env.PyBytes_FromStringAndSize(m, ai, int32(1741))
	a = m.M
	if f == ai {
		b = ai
		c = 1
		goto a
	}
	D = f + 16
	a0 = 0
	a1 = a0
	aj = a0
L:
	cE = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+190704+aj))))
	x = a1
	S = cF | 65280
	v = aj + 1
M:
	if S&1 == 0 {
		goto N
	}
	cG = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+190704+v))))
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(cH)
	a2 = 1
	U = x + a2
	V = v + a2
O:
	if 1741 <= uint32(U) {
		goto P
	}
	if S&512 == 0 {
		a1 = U
		aj = V
		goto L
	}
	x = U
	S = int32(uint32(S) >> 1)
	v = V
	goto M
P:
	if V != 1379 {
		goto Q
	}
	ao = 0
	W = ao
	ap = ao
	aq = ao
R:
	cL = m.G1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+190240+W))))
	a6 = cM & 127
	a7 = 0
	X = m.Env.PyUnicode_DecodeUTF8(m, D+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	if X == a7 {
		Y = X
		goto m
	}
	if uint32(aq) < 28 {
		Y = X
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Y = cN
m:
	if Y != 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	b = 0
	c = 1
	goto a
N:
	a3 = v + 2
	cI = m.G1
	a4 = cI + 190704 + v
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ak = a5 & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto T
	}
	al = a3
	T = E
	am = ak
o:
	an = T + 3
	if an == 0 {
		goto U
	}
	base.MemoryCopy(m, D+x, D+(x-(am+T))+-3, an)
U:
	U = an + x
	V = al
	goto O
T:
	if !(base.I32_extend8_s(E) < 0) {
		al = a3
		T = E & 31
		am = E<<2&384 + ak
		goto o
	}
	cJ = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+190704+v+2))))
	al = v + 3
	T = cK
	am = E<<7&16256 + ak
	goto o
p:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = cl
	c = cm
	goto a
Q:
	eL = m.G1
	eM = m.G6
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+66037)
	a = m.M
	aC = 0
	aD = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		b = aC
		c = aD
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		b = aC
		c = aD
		goto a
	}
	cl = aC
	cm = aD
	goto p
V:
	cP = m.G1
	y = D + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, y, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[39]))) = bc
	if bc == 0 {
		goto f
	}
	cQ = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, y+2, int32(242))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[40]))) = bd
	if bd == 0 {
		goto f
	}
	cR = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, y+244, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[41]))) = be
	if be == 0 {
		goto f
	}
	cS = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, y+272, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[42]))) = bf
	if bf == 0 {
		goto f
	}
	cT = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, y+312, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[43]))) = bg
	if bg == 0 {
		goto f
	}
	cU = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, y+327, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44]))) = bh
	if bh == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ar = 128
W:
	Z = 0
	aa = 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV+882132+ar)))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		b = Z
		c = aa
		goto a
	}
	bk = ar + 4
	if bk != 612 {
		ar = bk
		goto W
	}
	cY = m.G1
	bl = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[45]))) = bl
	if bl == 0 {
		b = Z
		c = aa
		goto a
	}
	cZ = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[46]))) = bm
	if bm == 0 {
		b = Z
		c = aa
		goto a
	}
	c0 = m.G1
	bn = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47]))) = bn
	if bn == 0 {
		b = Z
		c = aa
		goto a
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 != 0 {
		goto b
	}
	c2 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	bo = 1
	F = m.Env.PyTuple_Pack(m, bo, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bp = m.G1
	bq = Fn2515(m, 0, bp+709632, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[48]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		bt = bq
		goto Y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
	bt = c4
Y:
	if bt != 0 {
		goto r
	}
X:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto r
	}
	b = 1
	c = bo
	goto a
S:
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cO+882132+W+128))) = Y
	ba = ap + a6
	bb = aq + 1
	if bb != 115 {
		W = W + 4
		ap = ba
		aq = bb
		goto R
	}
	goto V
f:
	aA = 0
	aB = 1
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		b = aA
		c = aB
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci == 0 {
		cl = aA
		cm = aB
		goto p
	}
	b = aA
	c = aB
	goto a
b:
	cg = 1
	b = cg
	c = cg
	goto a
r:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto b
	}
	as = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	bu = Fn2515(m, c7, as+709720, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[49]))) = bu
	if bu != 0 {
		goto aa
	}
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		goto b
	}
aa:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[50])))
	if da == 0 {
		goto ab
	}
	at = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	dd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	de = m.Env.PyObject_SetAttr(m, db, dc, dd)
	a = m.M
	if de < 0 {
		goto b
	}
ab:
	au = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if au == 0 {
		goto b
	}
	df = m.G1
	dg = m.Env.PyDict_GetItemString(m, au, df+39829)
	a = m.M
	if dg != 0 {
		goto ac
	}
	bv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[32])))
	di = m.Env.PyDict_SetItemString(m, au, bv+39829, dh)
	a = m.M
	if di < 0 {
		goto b
	}
ac:
	dj = Fn2516(m)
	a = m.M
	if dj < 0 {
		goto b
	}
	dk = Fn2517(m)
	a = m.M
	if dk < 0 {
		goto b
	}
	dl = Fn2518(m)
	a = m.M
	if dl < 0 {
		goto b
	}
	dm = Fn2519(m)
	a = m.M
	if dm < 0 {
		goto b
	}
	z = 1
	dn = Fn2520(m)
	a = m.M
	if !(0 <= dn) {
		b = z
		c = 1
		goto a
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[53])))
	ab = 0
	A = Fn2521(m, dp, ab, ab, ab, ab)
	a = m.M
	if A == 0 {
		b = z
		c = 5
		goto a
	}
	bw = 0
	bx = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[53])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, A)
	a = m.M
	if bw <= ds {
		goto ad
	}
	e = A
	g = 5
	h = bw
c:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if h == 0 {
		b = z
		c = g
		goto a
	}
	j = g
	k = h
e:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		b = z
		c = j
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cf
	if cf != 0 {
		b = z
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = z
	c = j
	goto a
ad:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	bA = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dt
	av = 0
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	w = Fn2521(m, du, d+48, 1, av, av)
	a = m.M
	if w == 0 {
		b = 1
		c = 7
		goto a
	}
	bB = 7
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[54])))
	B = Fn2522(m, w, dw)
	a = m.M
	if B == 0 {
		e = w
		g = bB
		h = av
		goto c
	}
	bC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[56])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, B)
	a = m.M
	if !(0 <= dz) {
		e = w
		g = bB
		h = B
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	aw = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	dD = m.Env.PyDict_SetItem(m, dA, dB, dC)
	a = m.M
	if !(0 <= dD) {
		b = 1
		c = 9
		goto a
	}
	ax = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	dF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	dG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[60])))
	dH = m.Env.PyDict_SetItem(m, dE, dF, dG)
	a = m.M
	if !(0 <= dH) {
		b = 1
		c = 11
		goto a
	}
	ay = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[61])))
	dK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[62])))
	dL = m.Env.PyDict_SetItem(m, dI, dJ, dK)
	a = m.M
	if !(0 <= dL) {
		b = 1
		c = 22
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 25
		goto a
	}
	bH = 25
	bI = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[63])))
	dN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[64])))
	dO = m.Env.PyDict_SetItem(m, l, dM, dN)
	a = m.M
	if !(0 <= dO) {
		e = l
		g = bH
		h = 0
		goto c
	}
	G = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	q = Fn2523(m, G+709552, dP, dQ, dR, dS)
	a = m.M
	if q == 0 {
		e = l
		g = bH
		h = 0
		goto c
	}
	dT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	if H == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[33])))
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[65])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, q)
	a = m.M
	if !(0 <= dW) {
		j = 25
		k = q
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 33
		goto a
	}
	bM = 33
	bN = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[63])))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	dZ = m.Env.PyDict_SetItem(m, n, dX, dY)
	a = m.M
	if dZ < 0 {
		j = bM
		k = n
		goto e
	}
	I = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	r = Fn2523(m, I+709568, d0, d1, d2, d3)
	a = m.M
	if r == 0 {
		j = bM
		k = n
		goto e
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = n
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	if J == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bO = 0
	bP = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[68])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, r)
	a = m.M
	if !(bO <= d7) {
		e = r
		g = 33
		h = bO
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 77
		goto a
	}
	bS = 77
	bT = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[63])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[70])))
	ea = m.Env.PyDict_SetItem(m, o, d8, d9)
	a = m.M
	if !(0 <= ea) {
		e = o
		g = bS
		h = 0
		goto c
	}
	K = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	s = Fn2523(m, K+709584, eb, ec, ed, ee)
	a = m.M
	if s == 0 {
		e = o
		g = bS
		h = 0
		goto c
	}
	ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	if L == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bU = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[33])))
	eh = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[71])))
	ei = m.Env.PyDict_SetItem(m, eg, eh, s)
	a = m.M
	if !(0 <= ei) {
		j = 77
		k = s
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 82
		goto a
	}
	bX = 82
	bY = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[63])))
	ek = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[73])))
	el = m.Env.PyDict_SetItem(m, p, ej, ek)
	a = m.M
	if el < 0 {
		j = bX
		k = p
		goto e
	}
	N = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	en = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	eo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	t = Fn2523(m, N+709600, em, en, eo, ep)
	a = m.M
	if t == 0 {
		j = bX
		k = p
		goto e
	}
	eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = p
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	if O == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bZ = 0
	b0 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	es = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[74])))
	et = m.Env.PyDict_SetItem(m, er, es, t)
	a = m.M
	if !(bZ <= et) {
		e = t
		g = 82
		h = bZ
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 101
		goto a
	}
	b3 = 0
	az = 101
	b4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	ev = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[64])))
	ew = m.Env.PyDict_SetItem(m, i, eu, ev)
	a = m.M
	if ew < b3 {
		e = i
		g = az
		h = b3
		goto c
	}
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[63])))
	ey = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[77])))
	ez = m.Env.PyDict_SetItem(m, i, ex, ey)
	a = m.M
	if !(0 <= ez) {
		e = i
		g = az
		h = 0
		goto c
	}
	P = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	eB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	u = Fn2523(m, P+709616, eA, eB, eC, eD)
	a = m.M
	if u == 0 {
		e = i
		g = az
		h = 0
		goto c
	}
	eE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	b6 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[33])))
	eG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[78])))
	eH = m.Env.PyDict_SetItem(m, eF, eG, u)
	a = m.M
	if !(0 <= eH) {
		j = 101
		k = u
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto b
	}
	b9 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[80])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, C)
	a = m.M
	if !(0 <= eK) {
		j = 1
		k = C
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
F:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto d
	}
	eT = m.G1
	eU = m.G3
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+39824)
	a = m.M
	goto d
H:
	cr = 0
	goto I
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ez = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78734
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bt = o + 4913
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
	bv = o + 21592
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, o+102398, b)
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
	Fn5439(m, bI+76562, 23, bI+1454)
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
	Fn5439(m, cY+76562, d, cY+1454)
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
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[85])))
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
	df = Fn5526(m, l3, l1+l2<<2, b+64, ad, b+96, l2, W, de+78734, ad)
	a = m.M
	if df < ad {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		ae = aJ
		goto aj
	}
	dg = m.G24
	aK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aK {
		goto ak
	}
	dh = m.G24
	*(*int32)(unsafe.Add(a, uint32(dh))) = aK + 1
ak:
	aL = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, C+102398, b+32)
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
	dx = m.G24
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ba {
		goto aD
	}
	dy = m.G24
	*(*int32)(unsafe.Add(a, uint32(dy))) = ba + 1
aD:
	bb = m.G24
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
	bt = o + 5666
	goto ab
ac:
	bu = 1
	goto ad
ae:
	bv = o + 102944
	goto af
ag:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[86])))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87])))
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
	dX = m.G28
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
	i = Fn5435(m, y, bT, bU, ay)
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
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aW
	}
	d = 56
	goto a
K:
	bO = Fn5441(m, av)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[88])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[86])))
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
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
	d8 = m.G28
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
	j = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[90])))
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
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, b6, d5)
	a = m.M
	if d6 != 0 {
		goto a9
	}
	d = 57
	goto a
Q:
	b7 = Fn5441(m, az)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[91])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[92])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[93])))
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
	ej = m.G9
	cv = Fn5435(m, ej, b+68, -2147483647, cu)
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
	cD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[94])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[95])))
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
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5790(m, eB+50721, 391, eB+1713)
	a = m.M
	N = b
	O = w
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 50803
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 102944
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ba+102398, b+80)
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
	fK = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[96])))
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
	eF = Fn5908(m, l3, l1+l2<<2, b+104, g, b+100, bN, bb, eE+50803, 1)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	bd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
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
	Fn5790(m, ej+50721, a8, ej+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 50803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 102944
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aC+102398, b)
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
	fD = Fn5917(m)
	a = m.M
	if fD != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	dM = m.G1
	if z != 0 {
		goto aF
	}
	dN = 21592
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM + dN
	fE = m.G35
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, dM+44210, b+64)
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
	Fn5790(m, dH+50721, 396, dH+1713)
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
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, b1, eM)
	a = m.M
	if eN == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	b2 = Fn5793(m, bd)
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
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+10679)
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
	eT = m.G16
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+42561)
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
	Fn5790(m, ce+50721, 397, ce+1713)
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
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[99])))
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
	eZ = m.G12
	if ci == eZ {
		goto aN
	}
	e0 = m.G29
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
	e4 = m.G12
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
	fl = m.G29
	if c2 == fl {
		goto aT
	}
	fm = m.G12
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[100])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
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
	Fn5790(m, c1+50721, bk, c1+1713)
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
	e6 = m.G30
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = Fn5825(m, cu, e7)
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
	cI = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[99])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[102])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[103])))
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
	fp = m.G35
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+102482, b+32)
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
	da = 21592
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9 + da
	fs = m.G35
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, c9+44210, b+48)
	a = m.M
	aN = bn
	goto f
bd:
	da = 102944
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
	fx = Fn5914(m, fw, 2)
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
	dN = 102944
	goto aG
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	fo = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 89757
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 21592
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+102398, b+48)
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
	Fn5790(m, d7+89674, 624, d7+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 89757
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 21592
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, a1+102398, b+80)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[106])))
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
	Fn5790(m, dO+89674, aV, dO+1713)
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
	ei = Fn5908(m, l3, bH, b+104, a9, b+120, l2, ak, eh+89757, a9)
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
	ed = Fn5908(m, l3, bH, b+104, a6, b+120, l2, ak, ec+89757, a6)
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
	eq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[108])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[109])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		bh = bg
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[109])))
	bh = eu
au:
	ev = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[99])))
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
	eE = m.G12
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
	eR = m.G29
	if cK == eR {
		goto aE
	}
	eS = m.G12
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
	e4 = m.G25
	e5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[110])))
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
	dn = Fn5916(m, n, L)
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
	ez = m.G12
	if b6 == ez {
		goto aO
	}
	eA = m.G29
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
	fh = Fn5917(m)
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
	eG = m.G30
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn5825(m, cm, eH)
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
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[99])))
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
	eV = m.G35
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+102482, b)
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
	cS = 21592
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR + cS
	eY = m.G35
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, cR+44210, b+16)
	a = m.M
	aE = bv
	goto j
a9:
	cS = 102944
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
	e3 = Fn5914(m, e2, 2)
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
	fb = m.G22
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
	e7 = m.G25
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
	dv = 21592
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fi = m.G35
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, du+44210, b+32)
	a = m.M
	bC = q
	bD = bB
	bE = 0
	goto F
bj:
	dv = 102944
	goto bk
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	eQ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 65118
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 21592
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, S+102398, b+48)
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
	Fn8996(m, c1+65102, 116, c1+2734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 65118
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 21592
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ao+102398, b+80)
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
	dh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[114])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[115])))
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
	Fn8996(m, cM+65102, g, cM+2734)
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
	db = Fn9058(m, l3, aW, b+128, aw, b+112, l2, R, da+65118, aw)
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
	c6 = Fn9058(m, l3, aW, b+128, at, b+112, l2, R, c5+65118, at)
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
	aE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[116])))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		V = 1
		i = aE
		goto H
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + bw
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[116])))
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
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+494032+X<<1))))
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
	Fn8996(m, bt+65102, 117, bt+2734)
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
	dp = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[117])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[118])))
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
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+60018, b)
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
	dt = m.G23
	if c == dt {
		goto O
	}
	du = m.G24
	if c == du {
		goto O
	}
	dv = m.G5
	if c != dv {
		goto aH
	}
O:
	dw = m.G23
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
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+60018, b+16)
	a = m.M
	g = 123
	e = c
	f = D
	goto a
aJ:
	T = 123
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[119])))
	r = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	if r == 0 {
		g = T
		e = c
		f = D
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[120])))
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
	dO = m.G22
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
	d1 = m.G25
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
	dV = m.G42
	dW = m.G5
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	if dV != bK {
		s = bK
		goto b
	}
	dX = m.G42
	bL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bL {
		goto l
	}
	dY = m.G42
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = bM
	if bM != 0 {
		goto l
	}
	dZ = m.G42
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
l:
	d0 = m.G1
	bN = m.G5
	Fn9056(m, d, bN, d0+102310)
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
	ea = m.G42
	bX = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	if ea != bX {
		s = bX
		goto b
	}
	eb = m.G42
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bY {
		goto m
	}
	ec = m.G42
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bZ
	if bZ != 0 {
		goto m
	}
	ed = m.G42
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
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+102789, b+32)
	a = m.M
	aG = h
	goto s
T:
	d7 = m.G25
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[121])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = Fn9067(m, b+128, 4, eJ+eK+42, cw<<25>>31+int32(uint32(cw)>>2)&7)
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
	eL = m.G35
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	O = Fn8991(m, eM, b+124, -2147483647)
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
	Fn9071(m, O)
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
	eA = m.G25
	if ez == eA {
		u = af
		goto w
	}
	cq = Fn9070(m, af)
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
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+65754)
	a = m.M
	v = cr
	w = cs
	x = k
	y = c
	z = i
	goto e
}
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 34692
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	d1 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aj
	}
	bz = z + 4913
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 0 {
		goto al
	}
	bA = 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, z+102398, b)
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
	Fn9284(m, bJ+34683, 372, bJ+2460)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[127])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[128])))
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
	eb = m.G28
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
	c = Fn9278(m, B, bW, bX)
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
	ec = m.G29
	if b2 == ec {
		goto at
	}
	ed = m.G12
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
	ev = m.G23
	if l == ev {
		goto L
	}
	ew = m.G24
	if l == ew {
		goto L
	}
	ex = m.G5
	if l != ex {
		goto ay
	}
L:
	ey = m.G23
	cF = base.B2i32(l == ey)
az:
	ez = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[127])))
	if cF == 0 {
		goto aA
	}
	eA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[129])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[127])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[130])))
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
	eQ = m.G28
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
	cY = Fn9278(m, K, cW, cX)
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
	Fn9284(m, c3+34683, av, c3+2460)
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
	bK = m.G24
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
	dK = Fn9409(m, l3, l1+l2<<2, b+96, b+80, l2, aE, dJ+34692)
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
	dR = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bg {
		aj = X
		ak = Z
		al = Y
		goto f
	}
	dS = m.G24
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
	dZ = m.G24
	by = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < by {
		aj = ad
		ak = af
		al = ae
		goto f
	}
	d0 = m.G24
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
	bz = z + 5666
	goto ak
al:
	bA = 0
	goto am
a:
	dr = m.G1
	Fn9284(m, dr+34683, 401, dr+2460)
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
	d7 = m.G17
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d8)
	a = m.M
	if d9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn9297(m, aO)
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
	Fn9284(m, do+34683, 401, do+2460)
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
	eR = Fn9451(m)
	a = m.M
	if eR != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	eS = m.G1
	eT = m.G35
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, eS+44210, b+64)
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
	aw = eo + 21592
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
	ei = m.G35
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+102482, b+32)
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
	cc = 21592
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb + cc
	el = m.G35
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cb+44210, b+48)
	a = m.M
	goto g
bc:
	cc = 102944
	goto bd
a6:
	eq = m.G1
	cp = 0
	n = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		aw = eq + 102944
		ax = 1
		N = 0
		O = cp
		goto h
	}
	er = m.G1
	s = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		aw = er + 21592
		ax = 2
		N = n
		O = cp
		goto h
	}
	es = m.G1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if I == 0 {
		aw = es + 21592
		ax = 3
		N = n
		O = s
		goto h
	}
	et = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	eu = Fn9450(m, et, 4)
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
	aY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[131])))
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
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cI, eD)
	a = m.M
	if eE == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn9297(m, aX)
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
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cL, eI)
	a = m.M
	if eJ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn9297(m, aY)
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
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cQ, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cR = Fn9297(m, a0)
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
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ec = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 9477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 102944
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+102398, b)
	a = m.M
c:
	cI = m.G1
	Fn9710(m, cI+9459, 787, cI+2355)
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
	Fn9710(m, cC+9459, 794, cC+2355)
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
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[133])))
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
	cM = Fn9802(m, l3, l1+l2<<2, b+56, af, b+52, l2, ad, cL+9477, af)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 9477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 102944
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, L+102398, b+32)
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
	aw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[134])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[135])))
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
	c1 = m.G28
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
	F = Fn9722(m, E, aK, aL)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[136])))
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
	Fn9710(m, b2+9459, j, b2+2355)
	a = m.M
	Fn9711(m, R, b+76, b+68, b+72)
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
	d6 = m.G23
	if k == d6 {
		goto P
	}
	d7 = m.G24
	if k == d7 {
		goto P
	}
	d8 = m.G5
	if k != d8 {
		goto ay
	}
P:
	d9 = m.G23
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
	Fn9800(m, eb, A, o, B)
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
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[133])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[137])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[138])))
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
	U = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[139])))
	if T == bg {
		goto aG
	}
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[140])))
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[141])))
	a1 = Fn9869(m, p, da)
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
	S = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[141])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[141])))
	if h == a6 {
		T = 1
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = m.G25
	if a7 == dg {
		dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
		T = dh & 1
		goto h
	}
	di = m.G22
	if a7 == di {
		ed = *(*float64)(unsafe.Add(a, uint32(h)+8))
		T = base.F64_eq(ed, float64(0))
		goto h
	}
	dj = m.Env.PyObject_RichCompare(m, h, a6, int32(2))
	a = m.M
	a8 = Fn9833(m, dj)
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
	bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[142])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[140])))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[139])))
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
	dB = m.G25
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
	dD = m.G22
	if bm == dD {
		ee = *(*float64)(unsafe.Add(a, uint32(g)+8))
		G = base.F64_eq(ee, float64(-2))
		goto i
	}
	dE = m.Env.PyObject_RichCompare(m, g, bl, int32(2))
	a = m.M
	bn = Fn9833(m, dE)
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
	dT = m.Env.Py_EnterRecursiveCall(m, dS+10679)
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
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	m.Env.PyErr_SetString(m, dX, dV+42561)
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
	d1 = m.Env.Py_EnterRecursiveCall(m, d0+10679)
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
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+42561)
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
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dP = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 102944
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, K+102398, b)
	a = m.M
b:
	aA = m.G1
	Fn9710(m, aA+86125, 1099, aA+2355)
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
	Fn9710(m, b3+86125, d, b3+2355)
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
	X = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[145])))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		aC = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[145])))
	aC = cy
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	cz = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[146])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[147])))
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
	cF = m.G23
	if j == cF {
		goto u
	}
	cG = m.G24
	if j == cG {
		goto u
	}
	cH = m.G5
	if j != cH {
		goto R
	}
u:
	cI = m.G23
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
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[148])))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		aS = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[148])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[149])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[150])))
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
	cS = m.G23
	if k == cS {
		goto w
	}
	cT = m.G24
	if k == cT {
		goto w
	}
	cU = m.G5
	if k != cU {
		goto Y
	}
w:
	cV = m.G23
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
	ac = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[151])))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		ba = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9 + 1
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[151])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[152])))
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
	as = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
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
	co = m.G23
	if e == co {
		goto y
	}
	cp = m.G24
	if e == cp {
		goto y
	}
	cq = m.G5
	if e != cq {
		goto ah
	}
y:
	cr = m.G23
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[153])))
	cu = m.G44
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	Fn9836(m, cv, ct)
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[143])))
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
	cb = Fn9802(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, ca+86199, W)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 102944
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, I+102398, b+32)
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
	c3 = m.G23
	if h == c3 {
		goto A
	}
	c4 = m.G24
	if h == c4 {
		goto A
	}
	c5 = m.G5
	if h != c5 {
		goto am
	}
A:
	c6 = m.G23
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[154])))
	bk = Fn9929(m, b+92, c8)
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
	bn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[155])))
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
	br = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[155])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[156])))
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
	af = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[157])))
	dj = m.G5
	if af == dj {
		goto ay
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	dl = m.G11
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
	bw = Fn9929(m, b+92, s)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[159])))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dz = m.G11
	if dy == dz {
		i = L
		goto aE
	}
	bI = Fn9818(m, L, dx)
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
	bL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[159])))
	dG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dH = m.G11
	if dG == dH {
		q = O
		goto aI
	}
	bN = Fn9818(m, O, dF)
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
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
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
	R = Fn9820(m, b+64, Q, dM+dN+dO+6, bR<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bR)>>(uint(am)%32))&Q|(bQ<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bQ)>>(uint(am)%32))&Q)|(bS<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bS)>>(uint(am)%32))&Q))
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
func Fn9960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dU = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 92267
	c2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	aU = w + 4913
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
	aW = w + 21592
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, w+102398, b)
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
	Fn9710(m, a1+92171, 1562, a1+2355)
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
	Fn9710(m, cJ+92171, 1563, cJ+2355)
	a = m.M
	D = 0
	goto j
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[135])))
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
	da = m.G28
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
	G = Fn9722(m, F, be, bf)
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
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[167])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[168])))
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
	Fn9710(m, b9+92171, u, b9+2355)
	a = m.M
	Fn9711(m, Z, b+104, b+100, b+108)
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
	dO = m.G23
	if h == dO {
		goto P
	}
	dP = m.G24
	if h == dP {
		goto P
	}
	dQ = m.G5
	if h != dQ {
		goto aE
	}
P:
	dR = m.G23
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
	Fn9800(m, dT, A, j, B)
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
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[134])))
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
	cV = Fn9802(m, l3, l1+l2<<2, b+64, ao, b+88, l2, ak, cU+92267, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 92267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 102944
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+102398, b+32)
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
	aU = w + 5666
	goto aj
ak:
	aV = 1
	goto al
am:
	aW = w + 102944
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
	dz = m.Env.Py_EnterRecursiveCall(m, dy+10679)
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
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+42561)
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
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[169])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[167])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[170])))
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
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+10679)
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
	dM = m.G16
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+42561)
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
func Fn9973(m *base.Module, l0 int32, l1 int32) int32 {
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
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[171])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[172])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[149])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[150])))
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
	dK = m.G23
	if l == dK {
		goto v
	}
	dL = m.G24
	if l == dL {
		goto v
	}
	dM = m.G5
	if l != dM {
		goto an
	}
v:
	dN = m.G23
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
	dO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[171])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[173])))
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
	dU = m.G28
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
	n = Fn9722(m, J, bu, bv)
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
	dV = m.G23
	if n == dV {
		goto A
	}
	dW = m.G24
	if n == dW {
		goto A
	}
	dX = m.G5
	if n != dX {
		goto as
	}
A:
	dY = m.G23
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[171])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[174])))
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
	d5 = m.G28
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
	bR = Fn9722(m, L, bO, bP)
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
	Fn9710(m, dv+36099, d, dv+2355)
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
	dB = m.G17
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, a6, dC)
	a = m.M
	if dD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn9729(m, aw)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[171])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[175])))
	d8 = m.G23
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
	dQ = m.G17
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
	bp = Fn9729(m, aA)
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
	d1 = m.G17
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
	bJ = Fn9729(m, aD)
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
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[171])))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[176])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	h = Fn9722(m, eg, b+12, -2147483647)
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
	ec = m.G17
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
	b2 = Fn9729(m, aG)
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
	eh = m.G12
	if b6 == eh {
		goto aI
	}
	ei = m.G29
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
	em = m.G12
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
	eV = m.G28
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
	av = Fn9722(m, A, au, at)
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
	er = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[171])))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[173])))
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
	ex = m.G28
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
	o = Fn9722(m, y, an, am)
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
	eo = m.G30
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn9799(m, ci, ep)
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
	et = m.G17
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
	co = Fn9729(m, aO)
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
	ey = m.G23
	if o == ey {
		goto Y
	}
	ez = m.G24
	if o == ez {
		goto Y
	}
	eA = m.G5
	if o != eA {
		goto aY
	}
Y:
	eB = m.G23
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
	eC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[171])))
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[172])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[149])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[171])))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[174])))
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
	eT = m.G28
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
	ar = Fn9722(m, z, aq, ap)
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
	eE = m.G17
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
	cF = Fn9729(m, aR)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[178])))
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
	eP = m.G17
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
	cV = Fn9729(m, aT)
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
func Fn11519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 31214
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 102944
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+102398, b+64)
	a = m.M
c:
	cL = m.G1
	Fn11252(m, cL+31192, 745, cL+2891)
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
	aO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[180])))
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
	Fn11252(m, cA+31192, aD, cA+2891)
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
	c1 = m.G26
	h = Fn11261(m, c1, b+124, -2147483648)
	a = m.M
	if h != 0 {
		goto ah
	}
	aL = m.G1
	Fn11252(m, aL+31192, 747, aL+2891)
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
	cX = Fn11405(m, l3, l1+l2<<2, b+120, b+116, l2, af, cW+31214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q + 31214
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 102944
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+102398, b+96)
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
	c9 = m.G12
	if aQ == c9 {
		goto aq
	}
	da = m.G29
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
	dd = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 94945
	dj = m.G18
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ba+55644, b)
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
	dx = m.G25
	dy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[181])))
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
	dG = m.G22
	if bq != dG {
		goto aE
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G22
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
	ex = m.G25
	ey = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[182])))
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
	eI = m.G25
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
	p = Fn11516(m, j, o, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd + 11453
	eO = m.G18
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, cd+55644, b+16)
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
	di = m.G10
	a6 = Fn11261(m, di, b+124, -2147483647)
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
	df = m.G30
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn11292(m, a2, dg)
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
	dn = m.G25
	do = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[183])))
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
	dq = m.G25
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
	dA = m.G25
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
	d1 = m.G25
	if bq != d1 {
		goto a4
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = m.G25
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
	dJ = m.G25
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
	dN = m.G22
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
	dP = m.G42
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dP != bw {
		i = bw
		goto a
	}
	dQ = m.G42
	bx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bx {
		goto l
	}
	dR = m.G42
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	if by != 0 {
		goto l
	}
	dS = m.G42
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
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, dX+102789, b+32)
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
	ed = m.G42
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ed != bL {
		i = bL
		goto a
	}
	ee = m.G42
	bM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bM {
		goto m
	}
	ef = m.G42
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = bN
	if bN != 0 {
		goto m
	}
	eg = m.G42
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
	d9 = m.G22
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
	d7 = m.G25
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
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+102789, b+48)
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
	eA = m.G25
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[184])))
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
	ab = Fn11512(m, cc, p)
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
	eS = m.G25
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[180])))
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
	eW = m.G35
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+102523)
	a = m.M
	goto ae
ab:
	ax = Fn11443(m, p)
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
