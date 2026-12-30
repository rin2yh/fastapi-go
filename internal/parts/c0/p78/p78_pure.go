//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p77"
	"unsafe"
)

func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, ay, cv, P, az, Z, aA, aa, aB, ab, cw, cx, ac, aC, ad int32
	var aD, Q, cy, cz, cA, ae, cB, cC, aE, af, ag, aF, cD, aG, aH, ah int32
	var t, u, cE, cF, cG, cH, aI, cI, aJ, v, j, cJ, aK, cK, cL, d int32
	var cM, aL, cN, aM, cO, cP, o, cQ, aN, cR, aO, cS, cT, q, aP, c int32
	var aQ, aR, aS, aT, ai, aU, r, aV, R, aW, aX, aY, e, cU, cV, cW int32
	var aZ, a0, cX, a1, a2, cY, cZ, c0, a3, c1, a4, a5, c2, c3, c4, c5 int32
	var i, a6, a7, a8, aj, c6, a9, ba, F, c7, k, bb, bc, bd, be, bf int32
	var bg, c8, c9, G, bh, ak, bi, bj, bk, bl, bm, bn, da, al, db, H int32
	var bo, bp, dc, dd, de, bq, l, df, br, dg, bs, dh, di, s, dj, bt int32
	var dk, bu, dl, dm, w, dn, do, am, an, bv, bw, bx, by, I, x, bz int32
	var bA, dp, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, dq, ao, dr, J int32
	var bL, bM, ds, dt, du, bN, bO, bP, dv, dw, dx, dy, dz, bQ, n, dA int32
	var dB, ap, aq, bR, bS, bT, bU, y, bV, K, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, ar, S, as, at, b6, b7, au, T, av, aw, ax, b8 int32
	var b9, z, A, B, C, ca, cb, cc, cd, ce, cf, f, g, h, cg, L int32
	var D, E, ch, ci, cj, ck, p, U, cl, cm, V, cn, co, N, W, dC int32
	var dD, dE, X, cp, cq, Y, cr, cs, ct, O int32
	var dF int64
	_, _, _ = cA, dz, dE
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	dF = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dF
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto r
	}
	az = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 51739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 30144
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+122397, b+16)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	ct = m.G1
	Fn388(m, ct+51720, 1701, ct+2351)
	a = m.M
	O = 0
f:
	m.G0 = b + 112
	return O
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 51739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 30144
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, W+122397, b+48)
	a = m.M
	goto d
X:
	N = t + 2
	goto c
Y:
	N = t + 3
	goto c
g:
	cI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aK == 0 {
		goto Z
	}
	cK = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	d = cK
aa:
	if d == 0 {
		goto ab
	}
	cM = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[3])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aM == 0 {
		goto ac
	}
	cO = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, v, aL)
	a = m.M
	o = cO
ad:
	if o != 0 {
		goto ae
	}
	f = d
	g = 0
	h = 1707
a:
	cg = m.G1
	Fn388(m, cg+51720, h, cg+2351)
	a = m.M
	L = f
	D = g
	E = 0
t:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if D == 0 {
		p = E
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		p = E
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		p = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = E
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		O = p
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		O = p
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		O = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = p
	goto f
v:
	aE = (2 - l2) & 3
	if aE == 0 {
		ah = l2
		goto af
	}
	af = l2
	ag = b + 72 + l2<<2
	aF = aE
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cD == 0 {
		N = af
		goto c
	}
	aG = af + 1
	aH = aF + -1
	if aH != 0 {
		af = aG
		ag = ag + 4
		aF = aH
		goto ag
	}
	ah = aG
af:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ah
	u = b + 72 + ah<<2
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if cE == 0 {
		N = t
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cF != 0 {
		goto ai
	}
	N = t + 1
	goto c
U:
	ae = 0
	cB = m.G1
	cC = Fn524(m, l3, az, b+80, ae, b+72, l2, P, cB+51739, ae)
	a = m.M
	if cC < ae {
		goto d
	}
	goto v
r:
	if l2 != 2 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto g
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = 0
	cw = m.G1
	cx = Fn524(m, l3, az, b+80, ab, b+72, l2, P, cw+51739, ab)
	a = m.M
	if cx < ab {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto s
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cG == 0 {
		goto X
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cH == 0 {
		goto Y
	}
	aI = t + 4
	if aI != 2 {
		t = aI
		u = u + 16
		goto ah
	}
	goto g
Z:
	cL = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	d = cL
	goto aa
w:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	f = cd
	g = ce
	h = cf
	goto a
i:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		f = A
		g = B
		h = C
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		f = A
		g = B
		h = C
		goto a
	}
	cc = z
	cd = A
	ce = B
	cf = C
	goto w
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	if au == 0 {
		f = av
		g = aw
		h = ax
		goto a
	}
	z = au
	A = av
	B = aw
	C = ax
	goto i
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ar == 0 {
		f = d
		g = as
		h = at
		goto a
	}
	au = 0
	T = ar
	av = d
	aw = as
	ax = at
	goto x
B:
	ar = 0
	S = b3
	as = b4
	at = b5
	goto z
l:
	f = G
	g = c
	h = 1710
	goto a
C:
	au = b2
	T = l
	av = G
	aw = c
	ax = 1710
	goto x
m:
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dB = m.G43
	if dA == dB {
		goto an
	}
	y = 0
	bV = b + 84
	K = n
	bW = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bX = Fn399(m, K, bV, bW)
	a = m.M
	if y == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if bX == 0 {
		goto ap
	}
	L = d
	D = c
	E = bX
	goto t
ab:
	bQ = m.G1
	Fn388(m, bQ+51720, 1703, bQ+2351)
	a = m.M
	p = 0
	goto h
ac:
	cP = m.Env.PyObject_GetAttr(m, v, aL)
	a = m.M
	o = cP
	goto ad
ae:
	cQ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[4])))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aO == 0 {
		goto aq
	}
	cS = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, v, aN)
	a = m.M
	q = cS
ar:
	aP = 1707
	if q != 0 {
		goto as
	}
	b3 = o
	b4 = 0
	b5 = aP
	goto B
aq:
	cT = m.Env.PyObject_GetAttr(m, v, aN)
	a = m.M
	q = cT
	goto ar
as:
	c = Fn394(m, o, q, 0)
	a = m.M
	if c == 0 {
		ar = q
		S = o
		as = 0
		at = aP
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	ai = 1708
	aU = m.Env.PyObject_Size(m, d)
	a = m.M
	if aU == -1 {
		f = d
		g = c
		h = ai
		goto a
	}
	r = m.Env.PyLong_FromSsize_t(m, aU)
	a = m.M
	if r == 0 {
		f = d
		g = c
		h = ai
		goto a
	}
	aV = Fn675(m, r, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if aV < 0 {
		goto at
	}
	if 1073741823 < R {
		goto G
	}
	aW = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if aV == 0 {
		goto au
	}
	aX = 1709
	aY = m.Env.PyObject_Size(m, d)
	a = m.M
	if aY == -1 {
		f = d
		g = c
		h = aX
		goto a
	}
	e = m.Env.PyLong_FromSsize_t(m, aY)
	a = m.M
	if e == 0 {
		f = d
		g = c
		h = aX
		goto a
	}
	cU = m.G5
	if e == cU {
		goto av
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G36
	if cV != cW {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aZ) {
		goto aw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cX * (1 - a0&3)
	if a1 != 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
	i = e
b:
	if i != 0 {
		goto ay
	}
	b3 = e
	b4 = c
	b5 = 1709
	goto B
I:
	dv = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = m.G1
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, dw+81188, b)
	a = m.M
	z = i
	A = d
	B = c
	C = 1709
	goto i
at:
	if 1073741823 < R {
		f = d
		g = c
		h = ai
		goto a
	}
	bO = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	bP = 1708
	if bO != 0 {
		f = d
		g = c
		h = bP
		goto a
	}
	cc = r
	cd = d
	ce = c
	cf = bP
	goto w
au:
	bK = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ao, dr)
	a = m.M
	if J == 0 {
		goto az
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		n = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bL + 1
	n = J
	goto m
av:
	c4 = m.G5
	c5 = m.Env.PyNumber_Subtract(m, c4, c)
	a = m.M
	i = c5
	goto b
o:
	c3 = Fn421(m, e, c, 0)
	a = m.M
	i = c3
	goto b
H:
	c1 = m.G36
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	if a4 == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto o
	}
	c2 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	i = c2
	goto b
aw:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c0&1 == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
	i = e
	goto b
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.Env.PyLong_FromSsize_t(m, cY*(1-aZ&3)-a1)
	a = m.M
	i = cZ
	goto b
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	if aj == 0 {
		goto I
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if c6 == 0 {
		goto I
	}
	a9 = 1709
	ba = m.G5
	F = m.Env.PySlice_New(m, i, ba, ba)
	a = m.M
	if F == 0 {
		z = i
		A = d
		B = c
		C = a9
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if k == 0 {
		z = i
		A = d
		B = c
		C = a9
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
aA:
	bg = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	G = m.Env.PyObject_VectorcallMethod(m, c9, b+80, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto p
	}
	ak = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		bj = ak
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi
aB:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if G == 0 {
		f = d
		g = c
		h = 1709
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bn = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, da, al, db)
	a = m.M
	if H == 0 {
		goto aC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		l = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	l = H
N:
	df = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[10])))
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bs == 0 {
		goto aD
	}
	dh = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	s = dh
aE:
	if s != 0 {
		goto aF
	}
	b2 = 0
	goto C
aC:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aG
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bp, dd)
	a = m.M
	if de == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bq = Fn410(m, al)
	a = m.M
	if bq == 0 {
		goto l
	}
	l = bq
	goto N
aD:
	di = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	s = di
	goto aE
aF:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[11])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bu == 0 {
		goto aH
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, j, bt)
	a = m.M
	w = dl
aI:
	if w == 0 {
		b2 = s
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	do = m.G43
	if dn == do {
		goto aJ
	}
	I = l
	x = 0
	bz = b + 80 | 4
	bA = -2147483644
aK:
	dp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bB = Fn399(m, I, bz, bA)
	a = m.M
	if x == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if bB == 0 {
		goto l
	}
	L = G
	D = c
	E = bB
	goto t
aH:
	dm = m.Env.PyObject_GetAttr(m, j, bt)
	a = m.M
	w = dm
	goto aI
aJ:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
aL:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	I = am
	x = an
	bz = b + 80
	bA = 5
	goto aK
az:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto S
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bM, dt)
	a = m.M
	if du != 0 {
		goto aN
	}
	f = d
	g = c
	h = 1711
	goto a
S:
	bN = Fn410(m, ao)
	a = m.M
	if bN != 0 {
		n = bN
		goto m
	}
	f = d
	g = c
	h = 1711
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
an:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bR + 1
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	y = aq
	bV = b + 80
	K = ap
	bW = 2
	goto ao
ap:
	f = d
	g = c
	h = 1711
	goto a
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b5, b, ai, W, X, aj, Y, ak, Z, al, aa, b6, b7, b8, b9 int32
	var am, ca, cb, cc, ab, cd, ac, an, ao, ad, ap, ae, aq, ce, ar, cf int32
	var cg, z, ch, as, at, ci, cj, ck, n, au, d, av, cl, af, cm, A int32
	var aw, ax, cn, co, cp, ay, o, cq, cr, L, s, az, aA, aB, aC, cs int32
	var ct, aD, cu, ag, cv, aE, t, aF, B, C, aG, aH, c, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, cw, aQ, cx, aR, cy, cz, k, aS, cA, cB, cC int32
	var cD, aT, aU, aV, aW, aX, aY, aZ, cE, a0, cF, a1, cG, cH, l, cI int32
	var cJ, cK, cL, a2, a3, a4, a5, a6, cM, a7, cN, a8, cO, cP, q, cQ int32
	var a9, cR, ba, cS, cT, u, bb, N, bc, bd, be, bf, bg, bh, D, E int32
	var F, bi, bj, bk, bl, cU, cV, p, bm, bn, bo, cW, cX, cY, cZ, bp int32
	var bq, br, bs, bt, bu, c0, c1, f, bv, bw, c2, c3, c4, c5, bx, by int32
	var v, bz, bA, bB, c6, c7, g, bC, bD, bE, c8, c9, da, db, bF, w int32
	var x, G, H, I, bG, bH, bI, y, bJ, bK, bL, dc, dd, r, bM, bN int32
	var J, O, i, j, bO, e, h, bP, bQ, P, bR, bS, Q, bT, bU, R int32
	var bV, bW, bX, S, de, df, dg, T, bY, bZ, U, b0, b1, V, b2, b3 int32
	var b4, K int32
	var dh, di int64
	_, _, _ = ch, ck, dg
	ah = 0
	b5 = m.G0
	b = b5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	if l3 == ah {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 51851
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	as = z + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto Z
	}
	at = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, z+122397, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	b4 = m.G1
	Fn388(m, b4+51832, 2661, b4+2351)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 51851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 30144
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, S+122397, b+32)
	a = m.M
	goto g
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	af = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cl, af, cm)
	a = m.M
	if A == 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		o = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
	o = A
x:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = m.G43
	if cq != cr {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	cs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ct = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[15])))
	if aD == 0 {
		goto ag
	}
	t = aD
	aF = b + 64
	B = L
	C = s
	aG = 2
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
ai:
	c = m.Env.PyObject_Vectorcall(m, B, aF, aG, t)
	a = m.M
	if C == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if c == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto aj
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	k = cy
ak:
	aS = 2671
	if k == 0 {
		i = c
		j = aS
		goto b
	}
	cA = m.G31
	if k == cA {
		goto C
	}
	cB = m.G30
	if k == cB {
		goto C
	}
	cC = m.G5
	if k != cC {
		goto al
	}
C:
	cD = m.G31
	aX = base.B2i32(k == cD)
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if aX != 0 {
		goto E
	}
	cE = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a1 == 0 {
		goto an
	}
	cG = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	l = cG
ao:
	if l == 0 {
		i = c
		j = aS
		goto b
	}
	cI = m.G31
	if l == cI {
		goto F
	}
	cJ = m.G30
	if l == cJ {
		goto F
	}
	cK = m.G5
	if l != cK {
		goto ap
	}
F:
	cL = m.G31
	a4 = base.B2i32(l == cL)
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if a4 != 0 {
		goto E
	}
	cM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[11])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a8 == 0 {
		goto ar
	}
	cO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	q = cO
as:
	if q != 0 {
		goto at
	}
	i = c
	j = 2674
b:
	bO = m.G1
	Fn388(m, bO+51832, j, bO+2351)
	a = m.M
	e = 0
	h = i
a:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		K = e
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		K = e
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	K = e
	goto f
s:
	switch l2 + -2 {
	case 0:
		ao = 1
		goto I
	case 1:
		goto au
	default:
		goto W
	}
t:
	aa = 0
	b6 = m.G1
	b7 = Fn524(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, b6+51851, aa)
	a = m.M
	if b7 < aa {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b8 != 0 {
		goto av
	}
	b9 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < am {
		goto aw
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = am + 1
aw:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
av:
	if 1 < uint32(l2) {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cc == 0 {
		bX = l2
		goto w
	}
	ab = l2 + 1
	if ab == 2 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+80+ab<<2)))
	if cd == 0 {
		bX = ab
		goto w
	}
	goto d
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
V:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ap {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ap + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aq {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aq + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	if ao == 0 {
		goto d
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto aC
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
aC:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	goto d
au:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < an {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = an + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	ao = 0
	goto I
X:
	as = z + 7131
	goto Y
Z:
	at = 2
	goto aa
k:
	i = n
	j = 2670
	goto b
ac:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto aE
	}
	cn = m.G11
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, ax, co)
	a = m.M
	if cp == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	ay = Fn410(m, af)
	a = m.M
	if ay == 0 {
		goto k
	}
	o = ay
	goto x
n:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = O
	h = c
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI == 0 {
		goto aF
	}
	if 1073741823 < y {
		goto K
	}
	bJ = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aG:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, dd, b+64, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if r == 0 {
		i = c
		j = bE
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		e = r
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	if J == 1073741823 {
		e = r
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J == 0 {
		O = r
		goto n
	}
	e = r
	h = c
	goto a
o:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		i = H
		j = I
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		i = H
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	goto b
c:
	if w == 0 {
		i = c
		j = x
		goto b
	}
	G = w
	H = c
	I = x
	goto o
E:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
aH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bo = 2672
	if p == 0 {
		i = c
		j = bo
		goto b
	}
	cW = m.G31
	if p == cW {
		goto N
	}
	cX = m.G30
	if p == cX {
		goto N
	}
	cY = m.G5
	if p != cY {
		goto aI
	}
N:
	cZ = m.G31
	bq = base.B2i32(p == cZ)
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bq == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
aK:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if f == 0 {
		i = c
		j = bo
		goto b
	}
	c2 = m.G31
	if f == c2 {
		goto Q
	}
	c3 = m.G30
	if f == c3 {
		goto Q
	}
	c4 = m.G5
	if f != c4 {
		goto aL
	}
Q:
	c5 = m.G31
	by = base.B2i32(f == c5)
aM:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if by != 0 {
		goto aN
	}
	if 1073741823 < v {
		goto p
	}
	bz = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aO:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	bE = 2673
	if g == 0 {
		i = c
		j = bE
		goto b
	}
	c8 = m.G31
	if g == c8 {
		goto S
	}
	c9 = m.G30
	if g == c9 {
		goto S
	}
	da = m.G5
	if g != da {
		goto aP
	}
S:
	db = m.G31
	bI = base.B2i32(g == db)
	goto J
q:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		w = E
		x = F
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		w = E
		x = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = E
	x = F
	goto c
T:
	D = bg
	E = bh
	F = 2671
	goto q
r:
	G = L
	H = n
	I = 2670
	goto o
aQ:
	G = o
	H = n
	I = 2670
	goto o
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto r
ad:
	cu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[15])))
	if aE == ag {
		goto aQ
	}
	t = aE
	aF = b + 68
	B = o
	C = ag
	aG = -2147483647
	goto ah
aj:
	cz = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	k = cz
	goto ak
al:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aT <= aU {
		aX = aU
		goto am
	}
	bg = k
	bh = aT
	goto T
an:
	cH = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	l = cH
	goto ao
ap:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if a3 < a2 {
		bg = l
		bh = a2
		goto T
	}
	a4 = a3
	goto aq
ar:
	cP = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	q = cP
	goto as
at:
	cQ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[11])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if ba == 0 {
		goto aR
	}
	cS = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	u = cS
aS:
	bb = 2674
	if u != 0 {
		goto aT
	}
	D = q
	E = 0
	F = bb
	goto q
aR:
	cT = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	u = cT
	goto aS
aT:
	N = Fn710(m, q, u)
	a = m.M
	if N == 0 {
		D = q
		E = u
		F = bb
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto U
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		e = N
		h = c
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		e = N
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = N
	h = c
	goto a
aI:
	bp = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aJ
	}
	w = p
	x = 2672
	goto c
aP:
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bF {
		bI = bF
		goto J
	}
	w = g
	x = 2673
	goto c
aN:
	if 1073741823 < v {
		e = f
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	if v == 1073741823 {
		e = f
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		e = f
		h = c
		goto a
	}
	O = f
	goto n
aL:
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bx {
		by = bx
		goto aM
	}
	w = f
	x = 2672
	goto c
aF:
	if 1073741823 < y {
		e = g
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	if y == 1073741823 {
		e = g
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		e = g
		h = c
		goto a
	}
	O = g
	goto n
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aA, cB, ac, ad, aB, ae, aC, af, cC, cD, aD, cE, L, aE int32
	var ag, cF, N, cG, cH, cI, O, aF, aG, P, aH, ah, ai, aI, cJ, Q int32
	var aJ, e, d, cK, cL, aK, aL, cM, cN, r, aM, aN, s, cO, aO, aP int32
	var aQ, cP, cQ, cR, R, aR, aS, aT, aU, aV, aW, aX, aY, cS, cT, aZ int32
	var a0, a1, cU, aj, cV, z, a2, a3, cW, cX, cY, a4, t, a5, cZ, c0 int32
	var a6, a7, a8, a9, ba, bb, c1, ak, c2, A, bc, bd, c3, c4, c5, be int32
	var g, c6, c7, al, am, bf, bg, bh, bi, bj, u, k, bk, c8, l, bl int32
	var c, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, c9, da, f int32
	var by, bz, bA, db, dc, dd, de, bB, bC, bD, bE, bF, df, bG, dg, bH int32
	var dh, di, n, bI, bJ, bK, bL, h, dj, bM, dk, bN, dl, dm, j, S int32
	var bO, bP, dn, bQ, do, bR, dp, dq, o, bS, v, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, dr, an, ds, B, b5, b6, dt, du, dv int32
	var b7, w, b8, dw, dx, b9, ca, cb, cc, cd, ce, C, D, E, F, G int32
	var ao, H, ap, aq, ar, as, cf, cg, ch, dy, dz, ci, cj, ck, I, cl int32
	var at, au, av, aw, ax, ay, T, U, V, W, X, cm, cn, J, p, Y int32
	var q, co, cp, cq, cr, cs, az, x, y, ct, cu, Z, cv, i, aa, cw int32
	var cx, ab, cy, cz, K int32
	var dA int64
	_, _, _ = cI, cO, cR
	cA = m.G0
	b = cA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dA = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	if l3 == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto j
	}
	if ac == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 56837
	cO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aO = s + 6181
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto ac
	}
	aP = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto ae
	}
	aQ = s + 30144
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, s+122397, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	aT = m.G1
	Fn388(m, aT+56818, 4175, aT+2351)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		K = i
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		K = i
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		K = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = i
	goto e
f:
	cv = m.G1
	Fn388(m, cv+56818, Z, cv+2351)
	a = m.M
	i = 0
	goto a
t:
	Z = 4181
	goto f
g:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		i = y
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = y
	goto a
h:
	if p == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	cs = m.G1
	Fn388(m, cs+56818, Y, cs+2351)
	a = m.M
	az = 0
	if J == az {
		i = az
		goto a
	}
	x = J
	y = az
	goto g
u:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		J = T
		p = V
		Y = W
		q = X
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		J = T
		p = V
		Y = W
		q = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	J = T
	p = V
	Y = W
	q = X
	goto h
v:
	ay = 0
	T = ay
	U = d
	V = ay
	W = 4182
	X = ay
	goto u
w:
	if au == 0 {
		J = at
		p = av
		Y = aw
		q = ax
		goto h
	}
	T = at
	U = au
	V = av
	W = aw
	X = ax
	goto u
b:
	cl = m.G1
	Fn388(m, cl+56818, I, cl+2351)
	a = m.M
	x = c
	y = 0
	goto g
x:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ci = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if ci != 0 {
		x = c
		y = ci
		goto g
	}
	I = 4190
	goto b
o:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	at = ao
	au = ap
	av = aq
	aw = ar
	ax = as
	goto w
c:
	ao = C
	H = D
	ap = E
	aq = 0
	ar = F
	as = G
	goto o
A:
	bb = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if A == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		g = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc + 1
	g = A
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = m.G43
	if c6 == c7 {
		goto ai
	}
	bj = b + 68
	u = g
	k = 0
	bk = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[21])))
	if l != 0 {
		goto ak
	}
	bt = u
	bu = k
al:
	bv = 0
	at = bv
	au = bt
	av = bu
	aw = 4186
	ax = bv
	goto w
am:
	aU = 0
	aV = Fn630(m, e, r)
	a = m.M
	if aU <= aV {
		goto an
	}
	aW = 0
	C = aU
	D = r
	E = aW
	F = 4181
	G = aW
	goto c
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ao:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if r != 0 {
		goto am
	}
	goto t
q:
	switch l2 + -1 {
	case 0:
		ah = 0
		goto D
	case 1:
		goto ap
	default:
		goto Z
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
r:
	af = 0
	cC = m.G1
	cD = Fn524(m, l3, l1+l2<<2, b+64, af, b+56, l2, ac, cC+56837, af)
	a = m.M
	if cD < af {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		ag = aD
		goto aq
	}
	cE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7])))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ag = L
aq:
	if l2 != 0 {
		e = ag
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF != 0 {
		e = ag
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, N+122397, b+32)
	a = m.M
	goto j
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	goto r
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto s
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ah != 0 {
		e = ah
		goto i
	}
	cJ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[7])))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	e = Q
	goto i
ap:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ah = P
	goto D
aa:
	aO = s + 7131
	goto ab
ac:
	aP = 1
	goto ad
ae:
	aQ = s + 122975
	goto af
an:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if aV != 0 {
		goto ax
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[25])))
	aZ = m.Env.PySequence_Contains(m, e, cT)
	a = m.M
	if aZ < 0 {
		goto t
	}
	if aZ != 1 {
		goto A
	}
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ay:
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aj, cV)
	a = m.M
	if z == 0 {
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		t = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	t = z
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	a5 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a6 = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if a6 != 0 {
		i = a6
		goto a
	}
	Z = 4182
	goto f
az:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a3, cX)
	a = m.M
	if cY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn410(m, aj)
	a = m.M
	if a4 == 0 {
		goto v
	}
	t = a4
	goto F
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto I
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bd, c4)
	a = m.M
	if c5 != 0 {
		goto aB
	}
	Z = 4186
	goto f
I:
	be = Fn410(m, ak)
	a = m.M
	if be != 0 {
		g = be
		goto B
	}
	Z = 4186
	goto f
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ai:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bj = b + 64
	u = al
	k = am
	bk = 2
	goto aj
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aF:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bA = 4187
	if f == 0 {
		I = bA
		goto b
	}
	db = m.G31
	if f == db {
		goto L
	}
	dc = m.G30
	if f == dc {
		goto L
	}
	dd = m.G5
	if f != dd {
		goto aG
	}
L:
	de = m.G31
	bD = base.B2i32(f == de)
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	if bD == 0 {
		goto x
	}
	df = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bH == 0 {
		goto aI
	}
	dh = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = dh
aJ:
	if n == 0 {
		I = bA
		goto b
	}
	bI = 0
	bJ = m.Env.PyObject_Size(m, n)
	a = m.M
	if bJ != -1 {
		goto aK
	}
	bO = n
	bP = 4187
aL:
	C = c
	D = bO
	E = 0
	F = bP
	G = bI
	goto c
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
aM:
	c = m.Env.PyObject_Vectorcall(m, u, bj, bk, l)
	a = m.M
	if k == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if c != 0 {
		goto aE
	}
	bs = 0
	bt = bs
	bu = bs
	goto al
aG:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bB <= bC {
		bD = bC
		goto aH
	}
	C = c
	D = f
	E = bB
	F = 4187
	G = 0
	goto c
aI:
	di = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = di
	goto aJ
aN:
	dn = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[4])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bR == 0 {
		goto aO
	}
	dp = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	o = dp
aP:
	if o == 0 {
		C = c
		D = h
		E = j
		F = S
		G = bI
		goto c
	}
	bS = 0
	v = Fn394(m, j, o, bS)
	a = m.M
	if v != 0 {
		goto aQ
	}
	ao = c
	H = h
	ap = j
	aq = bS
	ar = S
	as = o
	goto o
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	h = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	if h == 0 {
		I = 4187
		goto b
	}
	dj = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bN == 0 {
		goto aR
	}
	dl = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dl
aS:
	S = 4187
	if j != 0 {
		goto aN
	}
	bO = h
	bP = S
	goto aL
aR:
	dm = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dm
	goto aS
aO:
	dq = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	o = dq
	goto aP
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bX = 0
	bY = Fn675(m, h, v)
	a = m.M
	if !(bX <= bY) {
		ao = c
		H = h
		ap = bX
		aq = v
		ar = S
		as = 0
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if bY == 0 {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
aT:
	b4 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[5])))
	an = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dr, an, ds)
	a = m.M
	if B == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		w = B
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b5 + 1
	w = B
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	b8 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b9 = m.Env.PyObject_VectorcallMethod(m, dx, b+64, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	if b9 != 0 {
		x = c
		y = b9
		goto g
	}
	I = 4188
	goto b
X:
	ce = 0
	C = c
	D = d
	E = ce
	F = 4188
	G = ce
	goto c
aU:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aV
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, b6, du)
	a = m.M
	if dv == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b7 = Fn410(m, an)
	a = m.M
	if b7 == 0 {
		goto X
	}
	w = b7
	goto U
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, U, ca, C, ar, V, as, W, at, X, au, Y, av, cb, cc int32
	var Z, aw, aa, ax, ab, ay, ac, az, D, cd, ce, cf, cg, ch, aA, aB int32
	var ad, aC, ae, ci, aD, aE, af, n, o, cj, ck, cl, cm, aF, aG, cn int32
	var co, cp, cq, d, cr, aH, cs, ct, k, aI, E, aJ, cu, cv, aK, cw int32
	var aL, cx, aM, cy, cz, p, aN, aO, cA, cB, F, cC, aP, cD, cE, i int32
	var cF, aQ, cG, aR, cH, cI, c, aS, ag, aT, aU, ah, cJ, aV, aW, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, G, ai, H, aj, aX, g int32
	var aY, cV, cW, cX, aZ, r, a0, a1, cY, cZ, s, a2, a3, I, a4, a5 int32
	var a6, c0, a7, c1, c2, f, c3, a8, c4, a9, c5, c6, ba, bb, bc, c7 int32
	var ak, c8, t, bd, be, c9, da, db, bf, e, bg, dc, al, dd, u, bh int32
	var bi, de, df, dg, bj, bk, bl, bm, bn, l, bo, dh, di, v, bp, bq int32
	var dj, dk, am, br, bs, bt, an, w, J, bu, bv, bw, bx, ao, ap, by int32
	var bz, bA, bB, x, q, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var aq, bN, y, z, bO, bP, j, bQ, h, K, bR, bS, L, bT, bU, N int32
	var bV, bW, O, bX, bY, A, P, dl, dm, dn, Q, bZ, b0, R, b1, b2 int32
	var S, b3, b4, T, b5, b6, b7, B int32
	var b8, do, dp int64
	_, _ = cf, dn
	b9 = m.G0
	b = b9 - 128
	m.G0 = b
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	U = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	do = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	if l3 == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto v
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30144
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, D+122397, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	b7 = m.G1
	Fn1878(m, b7+97742, 74, b7+1152)
	a = m.M
	B = 0
f:
	m.G0 = b + 128
	return B
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30144
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, P+122397, b+32)
	a = m.M
	goto d
X:
	A = o + 2
	goto c
Y:
	A = o + 3
	goto c
g:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cr = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	if cr == 0 {
		goto z
	}
	aH = 82
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	k = Fn1870(m, ct)
	a = m.M
	if k == 0 {
		j = aH
		goto a
	}
	aI = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == -1 {
		goto Z
	}
	if 1073741823 < E {
		goto A
	}
	aJ = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if aI != 0 {
		goto z
	}
	cu = m.G23
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aK = 0
	Fn1912(m, cv, aK, aK)
	a = m.M
	j = aH
a:
	bQ = m.G1
	Fn1878(m, bQ+97742, j, bQ+1152)
	a = m.M
	h = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		B = h
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		B = h
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = h
	goto f
B:
	aA = 0
	aB = (aA - l2) & 3
	if aB == aA {
		af = l2
		goto aa
	}
	ad = b + 96 + l2<<2
	aC = aB
	ae = l2
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ci == 0 {
		A = ae
		goto c
	}
	aD = ae + 1
	aE = aC + -1
	if aE != 0 {
		ad = ad + 4
		aC = aE
		ae = aD
		goto ab
	}
	af = aD
aa:
	if uint32(l2+-1) < 3 {
		goto g
	}
	n = b + 96 + af<<2
	o = af
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if cj == 0 {
		A = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ck != 0 {
		goto ad
	}
	A = o + 1
	goto c
U:
	cg = m.G1
	ch = Fn1978(m, l3, ar, b+64, b+96, l2, C, cg+98082)
	a = m.M
	if ch < 0 {
		goto d
	}
	goto B
v:
	if l2 != 4 {
		goto W
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto g
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	cb = m.G1
	cc = Fn1978(m, l3, ar, b+64, b+96, l2, C, cb+98082)
	a = m.M
	if cc < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto B
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto w
y:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto x
V:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto y
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cl == 0 {
		goto X
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cm == 0 {
		goto Y
	}
	aF = 4
	aG = o + aF
	if aG != aF {
		n = n + 16
		o = aG
		goto ac
	}
	goto g
n:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		h = y
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		h = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = y
	goto b
o:
	bN = m.G1
	Fn1878(m, bN+97742, aq, bN+1152)
	a = m.M
	y = bb
	z = f
	goto n
p:
	aq = 92
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bE = Fn1877(m, x, bC, bD)
	a = m.M
	if q == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto F
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if bE == 0 {
		goto p
	}
	y = bE
	z = f
	goto n
am:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < by {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = by + 1
an:
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	x = ao
	q = ap
	bC = b + 64
	bD = 3
	goto C
r:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	bw = m.G1
	Fn1878(m, bw+97742, an, bw+1152)
	a = m.M
	bx = 0
	if J != 0 {
		y = bx
		z = J
		goto n
	}
	h = bx
	goto b
I:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bt = 92
	if am == 0 {
		aq = bt
		goto o
	}
	an = bt
	w = am
	J = f
	goto r
s:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	v = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483644), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if v == 0 {
		am = l
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G43
	if dj == dk {
		goto am
	}
	x = e
	q = 0
	bC = b + 68
	bD = -2147483646
	goto C
t:
	am = 0
	goto I
aq:
	if 1073741823 < ai {
		goto L
	}
	bm = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bn = m.G1
	Fn1878(m, bn+97742, 85, bn+1152)
	a = m.M
	h = 0
	goto b
Z:
	if 1073741823 < E {
		goto M
	}
	bk = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bl = m.G1
	Fn1878(m, bl+97742, 82, bl+1152)
	a = m.M
	h = 0
	goto b
z:
	cw = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[36])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aM == 0 {
		goto ar
	}
	cy = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	p = cy
as:
	if p != 0 {
		goto at
	}
	j = 83
	goto a
ar:
	cz = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	p = cz
	goto as
at:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto N
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if p != cA {
		goto au
	}
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[37])))
	if F == 0 {
		goto av
	}
	cD = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	i = cD
aw:
	if i != 0 {
		goto ax
	}
	j = 85
	goto a
au:
	c0 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	if F == 0 {
		goto ay
	}
	c1 = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	f = c1
az:
	if f != 0 {
		goto aA
	}
	j = 89
	goto a
av:
	cE = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	i = cE
	goto aw
ax:
	cF = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[38])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aR == 0 {
		goto aB
	}
	cH = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, i, aQ)
	a = m.M
	c = cH
aC:
	aS = 85
	ag = 0
	if c == ag {
		an = aS
		w = i
		J = ag
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto O
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G17
	if ah != cJ {
		goto aD
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto aE
	}
	g = c
u:
	aY = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	cX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = Fn1985(m, b+64, cX+30, aZ<<25>>31+int32(uint32(aZ)>>2)&7)
	a = m.M
	if r == 0 {
		an = aS
		w = g
		J = ag
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto P
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	cY = m.G6
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	s = Fn1877(m, cZ, b+124, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto Q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	I = 84
	if s == 0 {
		j = I
		goto a
	}
	a4 = 0
	Fn1912(m, s, a4, a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		j = I
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		j = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = I
	goto a
aB:
	cI = m.Env.PyObject_GetAttr(m, i, aQ)
	a = m.M
	c = cI
	goto aC
R:
	if 1073741823 < aj {
		g = H
		goto u
	}
	aX = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		g = H
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = H
	goto u
aD:
	cK = m.G36
	if ah != cK {
		goto aF
	}
	cL = m.G36
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = cN
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto aq
	}
	H = G
	aj = ai
	goto R
aE:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	H = c
	aj = aW
	goto R
aF:
	cO = m.G35
	if ah == cO {
		cP = m.G35
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		G = cR
		goto S
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	cU = m.Env.PyObject_Format(m, c, cT)
	a = m.M
	G = cU
	goto S
ay:
	c2 = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	f = c2
	goto az
aA:
	c3 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if a9 == 0 {
		goto aG
	}
	c5 = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, 0)
	a = m.M
	ba = c5
aH:
	bb = 0
	if bb <= ba {
		goto aI
	}
	aq = 90
	goto o
aG:
	c6 = m.Env.PyObject_SetAttr(m, d, a8, int32(0))
	a = m.M
	ba = c6
	goto aH
aI:
	bc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[42])))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ak, c8)
	a = m.M
	if t == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		e = t
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bd + 1
	e = t
T:
	bg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[42])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dc, al, dd)
	a = m.M
	if u == 0 {
		goto aK
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		l = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	l = u
	goto s
aJ:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aL
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, be, da)
	a = m.M
	if db == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bf = Fn1881(m, ak)
	a = m.M
	if bf == 0 {
		goto p
	}
	e = bf
	goto T
aK:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aM
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bi, df)
	a = m.M
	if dg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bj = Fn1881(m, al)
	a = m.M
	if bj != 0 {
		l = bj
		goto s
	}
	goto t
	goto t
}
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cy, b, n, X, Y, ay, Z, az, aa, aA, ab, aB, ac, aC, ad int32
	var aD, ae, aE, af, aF, cz, cA, aG, cB, aH, cC, aI, s, aJ, cD, aK int32
	var cE, aL, t, aM, cF, aN, cG, aO, u, aP, cH, aQ, cI, aR, v, aS int32
	var cJ, aT, cK, aU, w, aV, cL, aW, cM, aX, x, aY, cN, aZ, cO, a0 int32
	var y, cP, ag, cQ, ah, a1, ai, a2, aj, a3, ak, a4, al, a5, am, a6 int32
	var an, a7, ao, a8, a9, cR, ba, cS, bb, ap, bc, cT, bd, cU, be, aq int32
	var bf, cV, bg, cW, bh, ar, bi, cX, bj, cY, bk, as, bl, cZ, bm, c0 int32
	var bn, at, bo, c1, bp, c2, bq, au, br, c3, bs, c4, bt, o, c5, bu int32
	var bv, c6, c7, c8, f, g, h, i, j, k, l, bw, z, av, aw, bx int32
	var c9, by, bz, d, da, db, bA, bB, bC, bD, c, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, dc, A, dd, de, bN, df, B, bO, bP, p, bQ, bR int32
	var bS, bT, bU, bV, e, C, bW, bX, D, bY, bZ, E, b0, b1, F, b2 int32
	var b3, G, b4, b5, H, b6, b7, I, b8, b9, J, ca, cb, K, cc, cd int32
	var ce, L, dg, dh, di, N, cf, cg, O, ch, ci, P, cj, ck, Q, cl int32
	var cm, R, cn, co, S, cp, cq, T, cr, cs, U, ct, cu, V, cv, cw int32
	var cx, q int32
	var W, dj, dk, dl, dm, dn, r int64
	_, _, _, _ = c5, c8, da, di
	ax = 0
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	n = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == ax {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80052
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	c5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	bu = o + 6181
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 2 {
		goto S
	}
	bv = 8
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, o+122397, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ck
	if ck != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if V == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	cx = m.G1
	Fn2373(m, cx+80032, 176, cx+2228)
	a = m.M
	q = 0
c:
	m.G0 = b + 160
	return q
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 80052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, L+122397, b+32)
	a = m.M
	goto e
a:
	bw = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[50])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	if bx < 1 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if c9 != 44 {
		goto G
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51]))) = bz
	d = *(*int32)(unsafe.Add(a, uint32(by+905908+bz<<2)+4072))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	da = m.Env.PyObject_Init(m, d, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bF + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bM + 1
ad:
	dc = m.G2
	A = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	B = Fn2885(m, dd, dc+1384, de, c, bN, bN, df)
	a = m.M
	if B == 0 {
		p = c
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		e = B
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		bU = c
		bV = B
		goto H
	}
	e = B
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K == 0 {
		q = e
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		q = e
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = e
	goto c
w:
	switch l2 + -2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto ae
	default:
		goto P
	}
x:
	cz = m.G1
	cA = Fn2868(m, l3, l1+l2<<2, b+64, b+112, l2, X, cz+80052)
	a = m.M
	if cA < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		s = aG
		goto af
	}
	cB = m.G61
	aH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aH {
		goto ag
	}
	cC = m.G61
	*(*int32)(unsafe.Add(a, uint32(cC))) = aH + 1
ag:
	aI = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	s = aI
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		t = aJ
		goto ah
	}
	cD = m.G61
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G61
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	aL = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	t = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		u = aM
		goto aj
	}
	cF = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aN {
		goto ak
	}
	cG = m.G61
	*(*int32)(unsafe.Add(a, uint32(cG))) = aN + 1
ak:
	aO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	u = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		v = aP
		goto al
	}
	cH = m.G61
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aQ {
		goto am
	}
	cI = m.G61
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ + 1
am:
	aR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	v = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		w = aS
		goto an
	}
	cJ = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aT {
		goto ao
	}
	cK = m.G61
	*(*int32)(unsafe.Add(a, uint32(cK))) = aT + 1
ao:
	aU = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	w = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		x = aV
		goto ap
	}
	cL = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aW {
		goto aq
	}
	cM = m.G61
	*(*int32)(unsafe.Add(a, uint32(cM))) = aW + 1
aq:
	aX = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	x = aX
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aY != 0 {
		y = aY
		goto ar
	}
	cN = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aZ {
		goto as
	}
	cO = m.G61
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ + 1
as:
	a0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	y = a0
ar:
	if 1 < uint32(l2) {
		f = t
		g = s
		h = u
		i = v
		j = w
		k = x
		l = y
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cP == 0 {
		ce = l2
		goto F
	}
	ag = l2 + 1
	if ag == 2 {
		f = t
		g = s
		h = u
		i = v
		j = w
		k = x
		l = y
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+112+ag<<2)))
	if cQ == 0 {
		ce = ag
		goto F
	}
	f = t
	g = s
	h = u
	i = v
	j = w
	k = x
	l = y
	goto a
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto x
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	goto y
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	goto z
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto A
C:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	goto B
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	goto C
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	goto D
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	goto E
I:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		ap = a9
		goto aD
	}
	cR = m.G61
	ba = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ba {
		goto aE
	}
	cS = m.G61
	*(*int32)(unsafe.Add(a, uint32(cS))) = ba + 1
aE:
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	ap = bb
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc != 0 {
		aq = bc
		goto aF
	}
	cT = m.G61
	bd = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < bd {
		goto aG
	}
	cU = m.G61
	*(*int32)(unsafe.Add(a, uint32(cU))) = bd + 1
aG:
	be = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	aq = be
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf != 0 {
		ar = bf
		goto aH
	}
	cV = m.G61
	bg = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bg {
		goto aI
	}
	cW = m.G61
	*(*int32)(unsafe.Add(a, uint32(cW))) = bg + 1
aI:
	bh = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	ar = bh
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi != 0 {
		as = bi
		goto aJ
	}
	cX = m.G61
	bj = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bj {
		goto aK
	}
	cY = m.G61
	*(*int32)(unsafe.Add(a, uint32(cY))) = bj + 1
aK:
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	as = bk
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		at = bl
		goto aL
	}
	cZ = m.G61
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bm {
		goto aM
	}
	c0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c0))) = bm + 1
aM:
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	at = bn
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo != 0 {
		au = bo
		goto aN
	}
	c1 = m.G61
	bp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bp {
		goto aO
	}
	c2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c2))) = bp + 1
aO:
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	au = bq
aN:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br != 0 {
		f = aq
		g = ap
		h = ar
		i = as
		j = at
		k = au
		l = br
		goto a
	}
	c3 = m.G61
	bs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bs {
		goto aP
	}
	c4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c4))) = bs + 1
aP:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	f = aq
	g = ap
	h = ar
	i = as
	j = at
	k = au
	l = bt
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	goto I
K:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto J
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	goto K
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	goto L
N:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	goto M
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	goto N
Q:
	bu = o + 7131
	goto R
S:
	bv = 2
	goto T
H:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bV
	goto d
n:
	bQ = m.G1
	Fn2373(m, bQ+80032, 176, bQ+2228)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		e = 0
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	bT = 0
	if bS != 0 {
		e = bT
		goto d
	}
	bU = p
	bV = bT
	goto H
G:
	db = *(*int32)(unsafe.Add(a, uint32(z)+152))
	bA = m.T0[db].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if bA != 0 {
		c = bA
		goto U
	}
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		p = bB
		goto n
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	p = bD
	goto n
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, cG, b, p, T, U, aA, V, aB, W, aC, X, aD, Y, aE, Z int32
	var aF, aa, aG, ab, aH, cH, cI, aI, cJ, aJ, cK, aK, ac, aL, cL, aM int32
	var cM, aN, ad, aO, cN, aP, cO, aQ, ae, aR, cP, aS, cQ, aT, af, aU int32
	var cR, aV, cS, aW, ag, aX, cT, aY, cU, aZ, ah, a0, cV, a1, cW, a2 int32
	var ai, a3, cX, a4, cY, a5, aj, cZ, t, c0, c1, c2, u, a6, a7, ak int32
	var a8, al, a9, am, ba, an, bb, ao, bc, ap, bd, v, be, bf, aq, bg int32
	var c3, ar, c4, bh, c5, bi, as, bj, c6, bk, c7, bl, at, bm, c8, bn int32
	var c9, bo, au, bp, da, bq, db, br, av, bs, dc, bt, dd, bu, aw, bv int32
	var de, bw, df, bx, ax, by, dg, bz, dh, bA, ay, bB, di, bC, dj, bD int32
	var f, g, h, i, j, k, l, n, bE, w, az, bF, dk, bG, bH, d int32
	var dl, o, dm, bI, bJ, bK, dn, do, dp, x, bL, bM, y, bN, bO, z int32
	var bP, bQ, A, bR, bS, B, bT, bU, C, bV, bW, D, bX, bY, E, bZ int32
	var b0, b1, dq, b2, b3, b4, b5, c, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, dr, F, ds, dt, cf, du, G, cg, ch, q, ci, cj, ck, cl, cm int32
	var cn, e, H, co, cp, I, cq, cr, J, cs, ct, K, cu, cv, L, cw int32
	var cx, N, cy, cz, O, cA, cB, P, cC, cD, Q, cE, cF, r int32
	var R, dv, dw, dx, dy, dz, s int64
	_, _, _, _ = c2, dl, dm, dp
	S = 0
	cG = m.G0
	b = cG - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	p = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == S {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80052
	dm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	bI = o + 6181
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto T
	}
	bJ = 8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto V
	}
	bK = o + 30144
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, o+122397, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	b1 = m.G1
	Fn2373(m, b1+80032, 191, b1+2228)
	a = m.M
	r = 0
c:
	m.G0 = b + 160
	return r
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if L == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if N == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Q == 0 {
		r = e
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cE {
		r = e
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF
	if cF != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = e
	goto c
F:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = cn
	goto a
v:
	ci = m.G1
	Fn2373(m, ci+80032, 191, ci+2228)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		e = 0
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	cl = 0
	if ck != 0 {
		e = cl
		goto a
	}
	cm = q
	cn = cl
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b8 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ca + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ce + 1
af:
	dr = m.G2
	F = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	cf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	du = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	G = Fn2885(m, ds, dr+1385, dt, c, cf, cf, du)
	a = m.M
	if G == 0 {
		q = c
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		e = G
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch == 0 {
		cm = c
		cn = G
		goto F
	}
	e = G
	goto a
H:
	dq = *(*int32)(unsafe.Add(a, uint32(w)+152))
	b2 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if b2 != 0 {
		c = b2
		goto G
	}
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		q = b3
		goto v
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	q = b5
	goto v
d:
	bE = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[56])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[57])))
	if bF < 1 {
		goto H
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if dk != 44 {
		goto H
	}
	bG = m.G1
	bH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[57]))) = bH
	d = *(*int32)(unsafe.Add(a, uint32(bG+905908+bH<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	dl = m.Env.PyObject_Init(m, d, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto G
w:
	switch l2 + -1 {
	case 0:
		bf = S
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto ag
	default:
		goto Q
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
x:
	cH = m.G1
	cI = Fn2868(m, l3, l1+l2<<2, b+64, b+112, l2, T, cH+80052)
	a = m.M
	if cI < 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI != 0 {
		ac = aI
		goto ah
	}
	cJ = m.G61
	aJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aJ {
		goto ai
	}
	cK = m.G61
	*(*int32)(unsafe.Add(a, uint32(cK))) = aJ + 1
ai:
	aK = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	ac = aK
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		ad = aL
		goto aj
	}
	cL = m.G61
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto ak
	}
	cM = m.G61
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
ak:
	aN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	ad = aN
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		ae = aO
		goto al
	}
	cN = m.G61
	aP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aP {
		goto am
	}
	cO = m.G61
	*(*int32)(unsafe.Add(a, uint32(cO))) = aP + 1
am:
	aQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	ae = aQ
al:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		af = aR
		goto an
	}
	cP = m.G61
	aS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aS {
		goto ao
	}
	cQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aS + 1
ao:
	aT = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	af = aT
an:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		ag = aU
		goto ap
	}
	cR = m.G61
	aV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aV {
		goto aq
	}
	cS = m.G61
	*(*int32)(unsafe.Add(a, uint32(cS))) = aV + 1
aq:
	aW = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	ag = aW
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		ah = aX
		goto ar
	}
	cT = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aY {
		goto as
	}
	cU = m.G61
	*(*int32)(unsafe.Add(a, uint32(cU))) = aY + 1
as:
	aZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	ah = aZ
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		ai = a0
		goto at
	}
	cV = m.G61
	a1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a1 {
		goto au
	}
	cW = m.G61
	*(*int32)(unsafe.Add(a, uint32(cW))) = a1 + 1
au:
	a2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	ai = a2
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 != 0 {
		aj = a3
		goto av
	}
	cX = m.G61
	a4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < a4 {
		goto aw
	}
	cY = m.G61
	*(*int32)(unsafe.Add(a, uint32(cY))) = a4 + 1
aw:
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	aj = a5
av:
	if l2 != 0 {
		f = ae
		g = ac
		h = ad
		i = af
		j = ag
		k = ah
		l = ai
		n = aj
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ != 0 {
		f = ae
		g = ac
		h = ad
		i = af
		j = ag
		k = ah
		l = ai
		n = aj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 80052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, t+122397, b+32)
	a = m.M
	goto e
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	goto y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	goto D
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	goto E
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bg {
		ar = bf
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ar = c3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	if ar != 0 {
		as = ar
		goto aG
	}
	c4 = m.G61
	bh = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < bh {
		goto aH
	}
	c5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c5))) = bh + 1
aH:
	bi = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	as = bi
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		at = bj
		goto aI
	}
	c6 = m.G61
	bk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bk {
		goto aJ
	}
	c7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c7))) = bk + 1
aJ:
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	at = bl
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		au = bm
		goto aK
	}
	c8 = m.G61
	bn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bn {
		goto aL
	}
	c9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c9))) = bn + 1
aL:
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	au = bo
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp != 0 {
		av = bp
		goto aM
	}
	da = m.G61
	bq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < bq {
		goto aN
	}
	db = m.G61
	*(*int32)(unsafe.Add(a, uint32(db))) = bq + 1
aN:
	br = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	av = br
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		aw = bs
		goto aO
	}
	dc = m.G61
	bt = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bt {
		goto aP
	}
	dd = m.G61
	*(*int32)(unsafe.Add(a, uint32(dd))) = bt + 1
aP:
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	aw = bu
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bv != 0 {
		ax = bv
		goto aQ
	}
	de = m.G61
	bw = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bw {
		goto aR
	}
	df = m.G61
	*(*int32)(unsafe.Add(a, uint32(df))) = bw + 1
aR:
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	ax = bx
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if by != 0 {
		ay = by
		goto aS
	}
	dg = m.G61
	bz = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bz {
		goto aT
	}
	dh = m.G61
	*(*int32)(unsafe.Add(a, uint32(dh))) = bz + 1
aT:
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	ay = bA
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bB != 0 {
		f = au
		g = as
		h = at
		i = av
		j = aw
		k = ax
		l = ay
		n = bB
		goto d
	}
	di = m.G61
	bC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < bC {
		goto aU
	}
	dj = m.G61
	*(*int32)(unsafe.Add(a, uint32(dj))) = bC + 1
aU:
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	f = au
	g = as
	h = at
	i = av
	j = aw
	k = ax
	l = ay
	n = bD
	goto d
J:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	bf = v
	goto I
K:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto J
L:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto K
M:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	goto L
N:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	goto M
O:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	goto N
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	goto O
R:
	bI = o + 7131
	goto S
T:
	bJ = 1
	goto U
V:
	bK = o + 122975
	goto W
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, cJ, b, aH, aI, e, aJ, cK, ak, al, aK, aL, aM, cL, cM, aN int32
	var cN, aO, cO, aP, V, aQ, am, an, aR, cP, aS, aT, ao, F, G, cQ int32
	var cR, cS, cT, aU, ap, aV, cU, aW, cV, aX, W, A, aY, c, aZ, X int32
	var cW, cX, cY, a0, a1, q, aq, a2, a3, cZ, B, a4, a5, a6, a7, c0 int32
	var ar, c1, K, a8, a9, c2, c3, c4, ba, r, c5, bb, c6, bc, c7, c8 int32
	var s, bd, be, c9, da, as, at, bf, bg, bh, bi, L, H, bj, bk, C int32
	var bl, bm, bn, bo, bp, db, au, dc, av, bq, br, Y, bs, bt, bu, bv int32
	var aw, bw, dd, d, de, bx, by, df, dg, t, Z, w, dh, bz, di, bA int32
	var dj, dk, f, bB, bC, n, bD, o, I, dl, dm, dn, do, bE, dp, dq int32
	var bF, dr, ds, dt, du, bG, u, bH, bI, bJ, bK, bL, bM, dv, bN, dw int32
	var bO, dx, dy, v, dz, dA, aa, N, bP, bQ, bR, bS, dB, bT, ax, dC int32
	var bU, O, bV, D, P, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ay, az, cb, cc, ab, ac, cd, ce, cf, cg, ad, aA int32
	var aB, aC, aD, aE, ch, ci, ae, g, h, i, j, p, k, l, cj, ck int32
	var cl, cm, x, y, J, z, Q, cn, co, cp, cq, cr, cs, ct, aF, R int32
	var S, cu, cv, E, af, cw, cx, ag, cy, cz, cA, cB, T, ah, dD, dE int32
	var dF, ai, cC, cD, aj, cE, cF, cG, cH, cI, U int32
	var dG int64
	_, _ = cY, dF
	aG = 0
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = 1
	if aH < l2 {
		goto S
	}
	aI = aH
T:
	e = m.Env.PyTuple_FromArray(m, l1+4, aI+-1)
	a = m.M
	if e == 0 {
		U = aG
		goto c
	}
	aJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	dG = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	if l3 == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto u
	}
	if ak == 0 {
		goto t
	}
	if l2 == 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
U:
	aL = 1
	if l2 < aL {
		goto W
	}
	aM = aL
X:
	cL = m.G1
	cM = Fn2868(m, l3, l1+l2<<2, b+64, b+56, aM, ak, cL+46594)
	a = m.M
	if cM < 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN != 0 {
		V = aN
		goto Y
	}
	cN = m.G30
	aO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aO {
		goto Z
	}
	cO = m.G30
	*(*int32)(unsafe.Add(a, uint32(cO))) = aO + 1
Z:
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	V = aP
Y:
	if 0 < l2 {
		W = V
		goto d
	}
	aQ = (1 - l2) & 3
	if aQ == 0 {
		ao = l2
		goto aa
	}
	am = l2
	an = b + 56 + l2<<2
	aR = aQ
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP == 0 {
		T = am
		goto e
	}
	aS = am + 1
	aT = aR + -1
	if aT != 0 {
		am = aS
		an = an + 4
		aR = aT
		goto ab
	}
	ao = aS
aa:
	if uint32(l2+2) < 3 {
		W = V
		goto d
	}
	F = ao
	G = b + 56 + ao<<2
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cQ == 0 {
		T = F
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if cR != 0 {
		goto ad
	}
	T = F + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 46594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 122975
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+122397, b+32)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cG {
		goto v
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	cI = m.G1
	Fn2373(m, cI+46569, 858, cI+2228)
	a = m.M
	U = aG
c:
	m.G0 = b + 80
	return U
S:
	aI = l2
	goto T
ae:
	T = F + 2
	goto e
af:
	T = F + 3
	goto e
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cA {
		U = E
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		U = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = E
	goto c
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
ah:
	a1 = b + 68
	q = 0
	aq = e + 16
	a2 = -1
ai:
	a3 = a2 + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cZ <= a3 {
		goto aj
	}
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
ak:
	if q == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	a7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[62])))
	ar = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[63])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ar, c1)
	a = m.M
	if K == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		r = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
	r = K
w:
	c5 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bc == 0 {
		goto am
	}
	c7 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, r, bb)
	a = m.M
	s = c7
an:
	if s != 0 {
		goto ao
	}
	ab = r
	ac = 0
l:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ad = e
	aA = ab
	aB = 0
	aC = ac
	aD = 0
	aE = 862
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	ae = 0
	if aC == ae {
		x = ae
		y = aA
		J = aB
		z = aD
		Q = aE
		goto g
	}
	g = ae
	h = aA
	i = aB
	j = ae
	p = aC
	k = aD
	l = aE
a:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if j == 0 {
		x = g
		y = h
		J = i
		z = k
		Q = l
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		x = g
		y = h
		J = i
		z = k
		Q = l
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		x = g
		y = h
		J = i
		z = k
		Q = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = g
	y = h
	J = i
	z = k
	Q = l
g:
	if y == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if z == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	ct = m.G1
	Fn2373(m, ct+46569, Q, ct+2228)
	a = m.M
	aF = 0
	if J == aF {
		E = aF
		goto b
	}
	R = J
	S = aF
B:
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		E = S
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		E = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = S
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 46594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 122975
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, X+122397, b)
	a = m.M
	goto f
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = 0
	c = m.Env.PyList_New(m, aY)
	a = m.M
	if c != 0 {
		goto ag
	}
	aZ = m.G1
	Fn2373(m, aZ+46569, 862, aZ+2228)
	a = m.M
	E = aY
	goto b
t:
	if l2 < 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	cU = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aW {
		goto as
	}
	cV = m.G30
	*(*int32)(unsafe.Add(a, uint32(cV))) = aW + 1
as:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	W = aX
	goto d
W:
	aM = l2
	goto X
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if cS == 0 {
		goto ae
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cT == 0 {
		goto af
	}
	aU = F + 4
	if aU != 1 {
		F = aU
		G = G + 16
		goto ac
	}
	W = V
	goto d
C:
	cc = 0
	ab = cc
	ac = cc
	goto l
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bw {
		d = aw
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	dd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = dd
at:
	de = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[65])))
	by = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if by == 0 {
		goto au
	}
	df = m.T0[by].(func(*base.Module, int32, int32) int32)(m, A, bx)
	a = m.M
	t = df
av:
	Z = 0
	w = 864
	if t != 0 {
		goto aw
	}
	ay = 0
	az = Z
E:
	cb = 0
	g = ay
	h = cb
	i = c
	j = cb
	p = d
	k = az
	l = w
	goto a
al:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a9, c3)
	a = m.M
	if c4 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn2376(m, ar)
	a = m.M
	if ba == 0 {
		goto C
	}
	r = ba
	goto w
am:
	c8 = m.Env.PyObject_GetAttr(m, r, bb)
	a = m.M
	s = c8
	goto an
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = m.G43
	if c9 == da {
		goto ay
	}
	L = s
	H = 0
	bj = -2147483647
	bk = a1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	C = Fn2369(m, L, bk, bj)
	a = m.M
	if H == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	bp = 0
	if C != 0 {
		goto aA
	}
	ab = bp
	ac = 0
	goto l
ay:
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	L = as
	H = at
	bj = 2
	bk = b + 64
	goto az
aA:
	db = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if db <= au {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+au<<2))) = C
	Y = 0
r:
	if Y == 0 {
		q = B
		aq = aq + 4
		a2 = a3
		goto ai
	}
	ab = bp
	ac = C
	goto l
aD:
	av = m.Env.PyList_Append(m, c, C)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		Y = av
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		Y = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	Y = av
	goto r
au:
	dg = m.Env.PyObject_GetAttr(m, A, bx)
	a = m.M
	t = dg
	goto av
aw:
	dh = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[66])))
	di = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bA == 0 {
		goto aE
	}
	dj = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, t, bz)
	a = m.M
	f = dj
aF:
	if f == 0 {
		ay = t
		az = Z
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	n = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if n != 0 {
		goto aG
	}
	bD = 0
	g = bD
	h = bD
	i = c
	j = f
	p = d
	k = Z
	l = w
	goto a
aE:
	dk = m.Env.PyObject_GetAttr(m, t, bz)
	a = m.M
	f = dk
	goto aF
aG:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		g = n
		h = 0
		i = c
		j = f
		p = d
		k = Z
		l = w
		goto a
	}
	I = 0
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[67])))
	dn = m.Env.PyDict_SetItem(m, o, dm, W)
	a = m.M
	if dn < I {
		g = n
		h = o
		i = c
		j = f
		p = d
		k = I
		l = w
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(do)+64))
	if bE == 0 {
		goto aH
	}
	dp = m.G1
	dq = m.Env.Py_EnterRecursiveCall(m, dp+19140)
	a = m.M
	if dq != 0 {
		g = n
		h = o
		i = c
		j = f
		p = d
		k = I
		l = w
		goto a
	}
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, f, n, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bF != 0 {
		u = bF
		goto J
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr != 0 {
		g = n
		h = o
		i = c
		j = f
		p = d
		k = I
		l = w
		goto a
	}
	ds = m.G1
	dt = m.G12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+55227)
	a = m.M
	g = n
	h = o
	i = c
	j = f
	p = d
	k = I
	l = w
	goto a
J:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dv = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[68])))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bO == 0 {
		goto aI
	}
	dx = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, A, bN)
	a = m.M
	v = dx
aJ:
	if v != 0 {
		goto aK
	}
	ay = 0
	az = u
	goto E
aH:
	bG = m.Env.PyObject_Call(m, f, n, o)
	a = m.M
	if bG == 0 {
		g = n
		h = o
		i = c
		j = f
		p = d
		k = I
		l = w
		goto a
	}
	u = bG
	goto J
aI:
	dy = m.Env.PyObject_GetAttr(m, A, bN)
	a = m.M
	v = dy
	goto aJ
aK:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G43
	if dz != dA {
		goto aL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bQ + 1
aN:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[69])))
	if bT == 0 {
		goto aO
	}
	O = N
	bV = 2
	D = bT
	P = aa
	bW = b + 64
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bX + 1
aQ:
	bY = m.Env.PyObject_Vectorcall(m, P, bW, bV, D)
	a = m.M
	if O == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if bY != 0 {
		R = c
		S = bY
		goto B
	}
	b9 = m.G1
	Fn2373(m, b9+46569, 863, b9+2228)
	a = m.M
	R = c
	S = 0
	goto B
aR:
	ca = 0
	g = ca
	h = v
	i = c
	j = ca
	p = d
	k = u
	l = 863
	goto a
aO:
	ad = N
	aA = v
	aB = c
	aC = aa
	aD = u
	aE = 863
	goto ap
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	dC = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[69])))
	if bU == ax {
		goto aR
	}
	O = ax
	bV = -2147483647
	D = bU
	P = d
	bW = a1
	goto aP
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cp, b, d, cq, cr, az, cs, ct, cu, ae, aA, cv, e, u, aB int32
	var aC, aD, aE, aF, K, cw, af, aG, aH, ag, q, aI, A, ah, aJ, aK int32
	var ai, aL, cx, aj, cy, B, aM, aN, cz, cA, cB, ak, aO, l, cC, cD int32
	var L, N, aP, aQ, aR, aS, aT, C, v, aU, cE, w, aV, aW, aX, aY int32
	var aZ, a0, a1, O, a2, a3, cF, P, cG, al, r, cH, a4, am, a5, an int32
	var a6, cI, cJ, n, ao, g, h, a7, cK, cL, cM, D, a8, a9, ba, bb int32
	var bc, bd, cN, ap, cO, E, be, bf, cP, cQ, cR, bg, i, cS, cT, F int32
	var G, bh, bi, aq, bj, bk, o, Q, s, R, bl, cU, bm, bn, bo, bp int32
	var bq, f, br, cV, cW, cX, ar, bs, as, bt, bu, bv, bw, S, bx, by int32
	var bz, T, bA, bB, bC, bD, bE, bF, j, U, bG, bH, bI, V, bJ, bK int32
	var bL, W, bM, bN, bO, bP, cY, t, p, cZ, bQ, c0, c1, c2, c3, c4 int32
	var at, bR, bS, au, c5, bT, av, bU, c6, c7, aw, bV, x, bW, bX, c8 int32
	var c9, X, bY, bZ, b0, b1, b2, y, Y, Z, da, db, aa, b3, b4, b5 int32
	var b6, b7, b8, ax, k, b9, ab, ca, cb, cc, cd, ce, cf, c, dc, H int32
	var I, cg, ch, J, ac, ci, cj, ad, ck, cl, dd, cm, ay, de, cn, co int32
	var df int64
	_ = db
	z = 0
	cp = m.G0
	b = cp - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cq {
	case 0:
		goto U
	case 1:
		goto V
	default:
		cn = b
		co = z
	}
W:
	m.G0 = cn + 32
	return co
B:
	de = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	cn = ay
	co = de
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	ay = b
	goto B
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto b
	}
	cm = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, cm+39093, J, cm+976)
	a = m.M
	goto b
C:
	if H == 0 {
		J = I
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		J = I
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		J = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
	goto c
a:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = dc
	I = c
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = cG
X:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto Y
	}
	cH = m.G5
	if r != cH {
		goto Z
	}
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a4 != 0 {
		al = a4
		goto X
	}
	am = 0
	n = P
	ao = am
	g = am
	h = am
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a7 + 1
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	D = m.Env.PyObject_VectorcallMethod(m, cM, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if D != 0 {
		goto ac
	}
	j = 477
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == bI {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == bL {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cY = m.G70
	if bP == bO {
		k = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cY)))
	if t == p {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if bQ&67108864 == 0 {
		goto ad
	}
	c0 = Fn3633(m, t, p)
	a = m.M
	aw = c0
E:
	if aw == 0 {
		k = j
		goto d
	}
m:
	bV = m.G1
	Fn3437(m, bV+39017, j, bV+976)
	a = m.M
	Fn3634(m, l1, b+24, b+20, b+16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
ae:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	X = m.Env.PyObject_VectorcallMethod(m, c9, b, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if X != 0 {
		goto af
	}
	k = 480
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao
	if ab == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		c = k
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		c = k
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = k
	goto a
G:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = m.G43
	if cC == cD {
		goto ag
	}
	aT = b | 4
	C = l
	v = 0
	aU = -2147483645
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	df = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(df, int64(32))
	w = Fn3427(m, C, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if v == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if w != 0 {
		goto ai
	}
	c = 475
	goto a
V:
	if l2 != 0 {
		goto aj
	}
	c = 475
	goto a
U:
	cr = m.G5
	if l2 == cr {
		goto ak
	}
	az = 448
	if l2 == 0 {
		c = az
		goto a
	}
	cs = m.G1
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.Env.PyErr_SetString(m, cu, cs+77816)
	a = m.M
	c = az
	goto a
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		e = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = cv
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		H = e
		I = 474
		goto C
	}
	aB = 474
	aC = Fn3674(m, u, e)
	a = m.M
	if aC < 0 {
		c = aB
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	if aC == aF {
		goto am
	}
	K = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	if K == 0 {
		c = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = cw
	q = K
an:
	if 1073741823 < ag {
		goto J
	}
	aI = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	if A == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto K
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK
	if aK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
K:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	aL = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[72])))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73])))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aj, cy)
	a = m.M
	if B == ai {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	l = B
	goto G
am:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		aH = af
		goto aq
	}
	aG = af + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = aG
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ag = aH
	q = e
	goto an
ao:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto L
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aN, cA)
	a = m.M
	if cB != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c = 475
	goto a
L:
	ak = Fn3440(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	if ak != 0 {
		l = ak
		goto G
	}
	c = 475
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aO {
		P = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO + 1
	P = l2
	goto i
ag:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aP + 1
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto M
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aT = b
	C = N
	v = L
	aU = 4
	goto ah
ai:
	aZ = Fn3655(m, l0, w, b+28)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if aZ == 1 {
		goto au
	}
	if aZ != 0 {
		J = 475
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = cF
	goto i
au:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ay = b
	goto B
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
av:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aw:
	cI = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = cJ
	ao = r
	g = an
	h = cI
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[74])))
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ap, cO)
	a = m.M
	if E == bc {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		i = E
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	i = E
P:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G43
	if cS == cT {
		goto ay
	}
	o = 0
	Q = b + 4
	s = i
	R = -2147483648
s:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cU = Fn3427(m, s, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	if o == bl {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto Q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bq = 478
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		j = bq
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = br + 1
az:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ar = m.Env.PyObject_VectorcallMethod(m, cX, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs < 1073741824 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
u:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if ar == bw {
		j = bq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	if S == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao
	if T == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if h == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto R
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bf, cQ)
	a = m.M
	if cR != 0 {
		goto aB
	}
	j = 478
	goto e
R:
	bg = Fn3440(m, ap)
	a = m.M
	if bg != 0 {
		i = bg
		goto P
	}
	j = 478
	goto e
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ay:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
aD:
	aq = 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		o = G
		Q = b
		s = F
		R = aq
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		o = G
		Q = b
		s = F
		R = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = G
	Q = b
	s = F
	R = aq
	goto s
aA:
	as = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = as
aF:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
aE:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt
	goto aF
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto f
	}
	if -1 < bQ {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if c3&1073741824 == 0 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if c4&64 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if at == 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bR < 1 {
		k = j
		goto d
	}
	bS = bR
	au = at + 16
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c5 == p {
		goto m
	}
	bT = bS + -1
	if bT == 0 {
		k = j
		goto d
	}
	bS = bT
	au = au + 4
	goto aH
f:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aw = c7
	goto E
aG:
	av = t
aI:
	if av == 0 {
		goto aJ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bU != p {
		av = bU
		goto aI
	}
	goto m
aJ:
	c6 = m.G14
	aw = base.B2i32(p == c6)
	goto E
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	b2 = m.Env.PyThreadState_Get(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == 0 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if da == y {
		goto T
	}
	db = m.Env.PyException_SetTraceback(m, Z, y)
	a = m.M
T:
	aa = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	*(*int32)(unsafe.Add(a, uint32(b2)+88)) = Z
	if aa == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if Y == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	k = 481
	goto d
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, bC, b, c, bD, bE, P, ab, bF, bG, bH, j, ac, bI, bJ, h int32
	var ad, bK, bL, e, ae, af, ag, ah, ai, aj, bM, ak, al, k, bN, am int32
	var an, bO, bP, ao, ap, aq, ar, as, f, bQ, at, au, l, av, aw, ax int32
	var F, bR, ay, n, bS, G, Q, az, aA, aB, aC, r, v, aD, aE, R int32
	var w, aF, aG, aH, aI, aJ, aK, aL, aM, aN, bT, S, o, bU, aO, T int32
	var aP, U, aQ, bV, x, y, z, p, aR, aS, bW, bX, A, aT, aU, aV int32
	var aW, aX, aY, V, aZ, a0, B, C, i, D, a1, a2, a3, a4, a5, a6 int32
	var bY, a7, bZ, a8, b0, H, a9, ba, I, J, s, K, bb, b1, b2, b3 int32
	var E, g, bc, bd, be, bf, b4, b5, b6, b7, b8, W, bg, bh, b9, ca int32
	var cb, cc, X, cd, ce, bi, cf, cg, ch, ci, t, bj, bk, bl, bm, cj int32
	var ck, Y, Z, bn, bo, cl, aa, cm, cn, bp, bq, co, q, d, L, br int32
	var bs, bt, bu, N, bv, bw, O, bx, by, cp, bz, cq, bA int32
	var bB int64
	u = 0
	bC = m.G0
	b = bC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bD {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bA = u
	}
L:
	m.G0 = b + 32
	return bA
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = cq
	goto L
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5037(m, l0)
	a = m.M
	goto s
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	if d == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == 0 {
		goto c
	}
	bz = m.G1
	Fn5251(m)
	a = m.M
	Fn5024(m, bz+10252, q, bz+2153)
	a = m.M
	goto c
d:
	q = 138
	d = 0
	goto a
b:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		goto c
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = bq + 1
	goto c
M:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4981(m, cl)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4981(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4981(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn5263(m, l1, I, J, K)
	a = m.M
	goto b
i:
	Y = 0
	Z = 138
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		q = Z
		d = Y
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		q = Z
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = Z
	d = Y
	goto a
N:
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetObject(m, ck, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto i
j:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if t == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
O:
	cd = m.G1
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19140)
	a = m.M
	if ce != 0 {
		goto u
	}
	bi = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, i, a7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		t = bi
		goto j
	}
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf != 0 {
		goto u
	}
	cg = m.G1
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+55227)
	a = m.M
u:
	t = 0
	goto j
k:
	bb = m.G1
	Fn5024(m, bb+10218, 139, bb+2153)
	a = m.M
	Fn5252(m, l1, b+24, b+20, b+16)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	E = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if E == 0 {
		goto l
	}
	g = Fn5059(m, s, E, 0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if g == 0 {
		goto l
	}
	b4 = m.G31
	if g == b4 {
		goto x
	}
	b5 = m.G30
	if g == b5 {
		goto x
	}
	b6 = m.G5
	if g != b6 {
		goto P
	}
x:
	b7 = m.G31
	W = base.B2i32(g == b7)
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if W < 0 {
		goto l
	}
	if W != 0 {
		goto M
	}
	b9 = m.Env.PyThreadState_Get(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5053(m, b9, ca, cb, cc)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
l:
	Fn5263(m, l1, I, J, K)
	a = m.M
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
z:
	if B == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if i == 0 {
		goto b
	}
	bY = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[76])))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+64))
	if a8 != 0 {
		goto O
	}
	b0 = m.Env.PyObject_Call(m, i, a7, int32(0))
	a = m.M
	t = b0
	goto j
q:
	bQ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	l = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if l == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ay = av
	n = l
U:
	bS = m.G43
	if ay == bS {
		goto V
	}
	r = 0
	v = n
	aD = b + 8
	aE = -2147483648
W:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	w = Fn5016(m, v, aD, aE, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if r == R {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	if w == aJ {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	S = bT
X:
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	if o == 0 {
		goto Y
	}
	bU = m.G5
	if o != bU {
		goto Z
	}
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aO != 0 {
		S = aO
		goto X
	}
	T = 0
	x = T
	y = T
	z = T
aa:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ab:
	aS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	A = m.Env.PyObject_VectorcallMethod(m, bX, b+4, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	if A == aV {
		I = x
		J = y
		s = f
		K = z
		goto k
	}
	aW = Fn5259(m, l0, A, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aW == 1 {
		goto R
	}
	if aW != 0 {
		I = x
		J = y
		s = f
		K = z
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = x
	C = y
	i = f
	D = z
	goto z
K:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bB
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bB
	if l2 != 0 {
		B = ap
		C = as
		i = aq
		D = ar
		goto z
	}
	I = ap
	J = as
	s = aq
	K = ar
	goto k
J:
	bE = m.G5
	if l2 == bE {
		goto ac
	}
	P = 0
	ab = 129
	if l2 == P {
		q = ab
		d = P
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+77816)
	a = m.M
	q = ab
	d = P
	goto a
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
ad:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	bJ = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		aj = j
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
af:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[81])))
	e = m.Env.PyObject_VectorcallMethod(m, bL, b+4, int32(-2147483647), h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto G
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto H
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if e != 0 {
		goto ag
	}
	aj = ai
ae:
	q = 138
	d = aj
	goto a
ag:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
	k = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if k == 0 {
		goto ah
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if am != 0 {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		f = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	f = k
	goto q
ai:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, k, e, ak)
	a = m.M
	if ao != 0 {
		f = ao
		goto q
	}
	goto d
ah:
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetObject(m, bP, al)
	a = m.M
	goto d
S:
	F = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l, e, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if F == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = bR
	n = F
	goto U
V:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto I
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	r = Q
	v = G
	aD = b + 4
	aE = 1
	goto W
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
al:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
am:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	x = U
	y = o
	z = bV
	goto aa
P:
	b8 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	W = b8
	goto Q
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, cH, b, c, cI, cJ, aQ, cK, cL, cM, A, aR, cN, as, cO, P int32
	var aS, aT, cP, cQ, cR, aU, p, cS, cT, at, au, aV, aW, aX, aY, aZ int32
	var Q, B, a0, cU, k, a1, a2, a3, a4, av, aw, cV, ax, cW, a5, a6 int32
	var a7, a8, cX, cY, cZ, c0, c1, a9, c2, ay, ba, bb, bc, s, t, bd int32
	var R, c3, be, c4, c5, c6, c7, c8, bf, q, C, S, bg, T, c9, bh int32
	var da, db, dc, dd, de, bi, bj, bk, l, n, bl, bm, az, U, bn, bo int32
	var bp, df, ai, bq, br, dg, dh, di, bs, V, dj, bt, dk, dl, dm, dn int32
	var do, W, D, bu, bv, aA, aB, dp, bw, aC, bx, by, dq, dr, bz, ds int32
	var dt, aj, du, dv, X, aD, bA, bB, dw, dx, bC, bD, dy, dz, ak, dA int32
	var dB, Y, aE, bE, bF, dC, dD, o, bG, aF, dE, dF, u, dG, bH, dH int32
	var bI, dI, dJ, r, bJ, bK, dK, dL, aG, aH, bL, bM, bN, bO, Z, bP int32
	var bQ, aI, aa, bR, bS, bT, dM, dN, aJ, aK, bU, bV, bW, bX, aL, bY int32
	var ab, bZ, E, b0, b1, b2, b3, al, b4, b5, e, F, y, ac, b6, b7 int32
	var b8, dO, am, b9, ca, aM, aN, an, cb, cc, aO, cd, dP, ad, ao, ce int32
	var cf, dQ, cg, ch, ci, cj, ck, ae, dR, cl, dS, dT, dU, dV, dW, dX int32
	var dY, cm, cn, co, ap, G, cp, cq, cr, cs, dZ, i, j, ct, cu, cv int32
	var cw, cx, af, z, ag, ah, cy, cz, f, g, h, aP, H, I, J, K int32
	var cA, cB, v, w, x, cC, cD, cE, cF, d, d0, cG, aq, ar, d1, L int32
	var N int32
	var d2 int64
	_ = c1
	O = 0
	cH = m.G0
	b = cH - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cI {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	default:
		L = b
		N = O
	}
d:
	m.G0 = L + 32
	return N
m:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	L = ar
	N = d1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	ar = aq
	goto m
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d0 == 0 {
		aq = b
		goto g
	}
	Fn7095(m, 1)
	a = m.M
	cG = m.G1
	Fn6832(m, cG+24164, d, cG+1435)
	a = m.M
	aq = b
	goto g
e:
	if w == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if x == 0 {
		d = v
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		d = v
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = v
	goto a
h:
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		v = H
		w = I
		x = K
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		v = H
		w = I
		x = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = H
	w = I
	x = K
	goto e
b:
	aP = 0
	if h == aP {
		v = f
		w = g
		x = aP
		goto e
	}
	H = f
	I = g
	J = h
	K = aP
	goto h
f:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	f = af
	g = ag
	h = ah
	goto b
v:
	cx = 0
	af = cv
	z = cw
	ag = cx
	ah = cx
	goto f
w:
	cv = 493
	cw = A
	goto v
c:
	ct = 0
	cu = 493
	if i != 0 {
		af = cu
		z = i
		ag = j
		ah = ct
		goto f
	}
	v = cu
	w = j
	x = ct
	goto e
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		aq = b
		goto g
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cs + 1
	aq = b
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ad
	m.Env.PyObject_GC_Track(m, ap)
	a = m.M
	L = b
	N = ap
	goto d
T:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[83])))
	cm = m.Env.X_PyObject_GC_New(m, dY)
	a = m.M
	if cm != 0 {
		ap = cm
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		L = b
		N = O
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		L = b
		N = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = b
	N = O
	goto d
U:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ck == 0 {
		f = F
		g = y
		h = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ae == 0 {
		f = F
		g = y
		h = e
		goto b
	}
	dR = m.G63
	cl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if ae == cl {
		G = e
		goto i
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.G29
	if ae == dT {
		f = F
		g = y
		h = e
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ae == dV {
		f = F
		g = y
		h = e
		goto b
	}
	dW = Fn6869(m, ae, cl)
	a = m.M
	if dW != 0 {
		G = e
		goto i
	}
	f = F
	g = y
	h = e
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	if an == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		ad = aO
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = dP
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	dQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[84])))
	if cg == 0 {
		goto T
	}
	ch = m.G1
	ci = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[84]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ch+937076+ci<<2+2488)))
	m.Env.X_Py_NewReference(m, cj)
	a = m.M
	ap = cj
	goto y
j:
	F = 502
	y = 0
	ac = Fn7112(m, e)
	a = m.M
	if ac == y {
		f = F
		g = y
		h = e
		goto b
	}
	b6 = Fn7091(m, l0, ac, b+28)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if b6 == 1 {
		goto W
	}
	if b6 != 0 {
		goto U
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = dO
	aN = e
	goto o
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	aA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aA != -1 {
		goto X
	}
	d = 494
	goto a
B:
	bm = l2
	az = bl
C:
	switch az {
	case 0:
		goto Y
	default:
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	Fn6787(m, dg)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = Fn7126(m, l, dh)
	a = m.M
	if di == 0 {
		goto Z
	}
	i = l
	j = n
	goto c
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bk
	if l2 != 0 {
		e = bj
		goto j
	}
	f = 503
	g = bk
	h = bj
	goto b
R:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	if l2 != 0 {
		goto aa
	}
	S = 502
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if T == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	c9 = m.G63
	bh = *(*int32)(unsafe.Add(a, uint32(c9)))
	if T == bh {
		G = q
		goto i
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.G29
	if T == db {
		f = S
		g = C
		h = q
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if T == dd {
		f = S
		g = C
		h = q
		goto b
	}
	de = Fn6869(m, T, bh)
	a = m.M
	if de == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	G = q
	goto i
Q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		i = t
		j = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if R == 0 {
		i = t
		j = s
		goto c
	}
	c3 = m.G63
	be = *(*int32)(unsafe.Add(a, uint32(c3)))
	if R == be {
		W = t
		D = s
		goto k
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.G29
	if R == c5 {
		i = t
		j = s
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if R == c7 {
		i = t
		j = s
		goto c
	}
	c8 = Fn6869(m, R, be)
	a = m.M
	if c8 == 0 {
		i = t
		j = s
		goto c
	}
	W = t
	D = s
	goto k
P:
	cJ = m.G5
	if l2 == cJ {
		goto ac
	}
	aQ = 490
	if l2 == 0 {
		d = aQ
		goto a
	}
	cK = m.G1
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+34095)
	a = m.M
	d = aQ
	goto a
ac:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		d = 493
		goto a
	}
	aR = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	cO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cN, as, cO)
	a = m.M
	if P == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		p = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
	p = P
D:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = m.G43
	if cS == cT {
		goto ae
	}
	aZ = -2147483647
	Q = p
	B = 0
	a0 = b + 20
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	k = Fn6824(m, Q, a0, aZ)
	a = m.M
	if B == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	av = 493
	aw = 0
	if k != 0 {
		goto ag
	}
	af = av
	z = A
	ag = aw
	ah = 0
	goto f
ad:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ah
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aT, cQ)
	a = m.M
	if cR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aU = Fn6835(m, as)
	a = m.M
	if aU == 0 {
		goto w
	}
	p = aU
	goto D
ae:
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	aZ = 2
	Q = at
	B = au
	a0 = b + 16
	goto af
ag:
	cV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	if ax != cW {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 <= 1073741823 {
		goto al
	}
	bc = k
am:
	l = A
	n = bc
	bl = 0
	goto B
G:
	if 1073741823 < ay {
		goto H
	}
	bb = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bc = ba
	goto am
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if a7 == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 != 0 {
		goto ao
	}
an:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = m.G1
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+30007, b)
	a = m.M
	af = av
	z = A
	ag = aw
	ah = k
	goto f
al:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ay = a6
	ba = k
	goto G
ao:
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a9 == 0 {
		af = av
		z = A
		ag = aw
		ah = k
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = c2
	ba = a9
	goto G
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf + 1
ap:
	l = t
	n = s
	bl = 1
	goto B
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		aM = l2
		aN = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	aM = l2
	aN = q
	goto o
aq:
	bm = df
	az = 1
	goto C
Z:
	az = 0
	goto C
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		i = l
		j = n
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if V == 0 {
		i = l
		j = n
		goto c
	}
	dj = m.G63
	bt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if V == bt {
		W = l
		D = n
		goto k
	}
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.G29
	if V == dl {
		i = l
		j = n
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if V == dn {
		i = l
		j = n
		goto c
	}
	do = Fn6869(m, V, bt)
	a = m.M
	if do == 0 {
		i = l
		j = n
		goto c
	}
	W = l
	D = n
	goto k
Y:
	U = Fn7112(m, n)
	a = m.M
	if U == 0 {
		i = l
		j = n
		goto c
	}
	bn = Fn7091(m, l0, U, b+28)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	if bn == 1 {
		goto as
	}
	if bn != 0 {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ar = b
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dp = m.G5
	if aB != dp {
		goto at
	}
	bw = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if bw != 0 {
		goto au
	}
	d = 496
	goto a
l:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[86])))
	o = Fn6822(m, dD)
	a = m.M
	if o != 0 {
		goto av
	}
	d = 502
	goto a
at:
	dq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+87)))
	if dr&1 != 0 {
		goto aw
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt
	aj = 498
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	X = Fn6824(m, dv, b+20, -2147483647)
	a = m.M
	if X == bz {
		d = aj
		goto a
	}
	aD = 0
	Fn6868(m, X, aD, aD, aD)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bA {
		d = aj
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = aj
	goto a
au:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto l
aw:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[89])))
	bC = Fn7117(m, aB, dx)
	a = m.M
	if !(0 <= bC) {
		d = 499
		goto a
	}
	if bC == 0 {
		goto l
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	ak = 500
	dA = m.G25
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = Fn6824(m, dB, b+20, -2147483647)
	a = m.M
	if Y == bD {
		d = ak
		goto a
	}
	aE = 0
	Fn6868(m, Y, aE, aE, aE)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		d = ak
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		d = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = ak
	goto a
av:
	bG = 0
	aF = 502
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[91])))
	u = Fn6822(m, dF)
	a = m.M
	if u == 0 {
		H = aF
		I = bG
		J = o
		K = 0
		goto h
	}
	dG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[92])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bI == 0 {
		goto ax
	}
	dI = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, u, bH)
	a = m.M
	r = dI
ay:
	if r == 0 {
		H = aF
		I = bG
		J = o
		K = u
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = m.G43
	if dK == dL {
		goto az
	}
	Z = r
	bP = -2147483646
	bQ = b + 20
	aI = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d2
	aa = Fn6824(m, Z, bQ, bP)
	a = m.M
	Fn6787(m, aI)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	if aa != 0 {
		goto aB
	}
	bT = 0
	H = aF
	I = bT
	J = o
	K = bT
	goto h
ax:
	dJ = m.Env.PyObject_GetAttr(m, u, bH)
	a = m.M
	r = dJ
	goto ay
az:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bL + 1
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	Z = aG
	bP = 3
	bQ = b + 16
	aI = aH
	goto aA
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = m.G43
	if dM == dN {
		goto aE
	}
	aL = 0
	bY = -2147483647
	ab = o
	bZ = b + 20
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	E = Fn6824(m, ab, bZ, bY)
	a = m.M
	Fn6787(m, aL)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	if E != 0 {
		goto aG
	}
	d = 502
	goto a
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bU + 1
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV + 1
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	aL = aK
	bY = 2
	ab = aJ
	bZ = b + 16
	goto aF
aG:
	al = Fn7114(m, E)
	a = m.M
	if al == 0 {
		cv = 502
		cw = E
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		e = al
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		e = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = al
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ar = b
	goto m
}
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, cv, b, v, cw, cx, ay, cy, cz, cA, O, cB, az, cC, aA, X int32
	var aB, aC, aD, cD, Y, cE, E, aE, aF, cF, cG, cH, aG, aH, p, cI int32
	var cJ, Z, aa, aI, aJ, aK, aL, q, aM, o, aN, cK, cL, ab, cM, cN int32
	var y, aO, P, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cO, ac, cP, F int32
	var aY, aZ, cQ, cR, cS, a0, G, Q, a1, a2, r, cT, cU, ad, ae, a3 int32
	var a4, a5, a6, H, a7, a8, B, a9, h, ba, bb, bc, bd, af, be, cV int32
	var cW, cX, cY, cZ, z, bf, c0, c1, c, bg, bh, bi, bj, bk, bl, c2 int32
	var ag, c3, c4, c5, c6, c7, c8, bm, bn, c9, bo, bp, bq, br, da, db int32
	var dc, dd, bs, de, df, R, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, w, A, x, bt, bu, bv, bw, g, dt, ah, du, dv, dw int32
	var dx, dy, ai, bx, by, dz, dA, dB, dC, dD, dE, aj, bz, bA, d, dF int32
	var bB, dG, dH, dI, dJ, dK, dL, bC, bD, dM, bE, bF, I, bG, bH, dN int32
	var bI, dO, bJ, bK, dP, dQ, S, bL, bM, T, U, e, bN, bO, V, bP int32
	var bQ, f, dR, J, ak, dS, i, dT, j, dU, dV, dW, dX, bR, dY, bS int32
	var al, bT, am, an, bU, bV, ao, bW, dZ, K, bX, ap, aq, bY, d0, bZ int32
	var ar, C, d1, d2, d3, W, as, b0, at, b1, d4, b2, au, b3, d5, b4 int32
	var L, av, d6, aw, d7, k, b5, b6, d8, b7, l, b8, n, b9, ca, cb int32
	var cc, N, cd, ce, cf, cg, s, t, u, ch, ci, cj, ck, cl, cm, cn int32
	var d9, ea, D, co, cp, eb, ec, cq, cr, cs, ct, ed, cu int32
	_, _ = ds, dy
	ax = 0
	cv = m.G0
	b = cv - 80
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cw {
	case 0:
		goto W
	case 1:
		goto X
	default:
		cu = ax
	}
Y:
	m.G0 = b + 80
	return cu
w:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cu = ed
	goto Y
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8517(m, l0)
	a = m.M
	goto w
a:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dR == 0 {
		goto i
	}
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(J)+88))
	if ak != 0 {
		goto Z
	}
	i = 0
aa:
	dT = m.G22
	j = *(*int32)(unsafe.Add(a, uint32(dT)))
	if i == j {
		k = ak
		goto ab
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+84))
	if -1 < dV {
		goto m
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if dW&64 == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if -1 < bR {
		goto x
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if dY&64 == 0 {
		goto x
	}
	bS = 1
	if i == j {
		K = bS
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if al == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 1 <= bT {
		goto ad
	}
	bX = 0
ae:
	aw = bX
y:
	if aw == 0 {
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+88))
	k = d7
ab:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = b5
	if k != 0 {
		goto af
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+92))
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	s = b7
	t = b5
	u = d8
e:
	if u == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cn + 50327
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	D = m.Env.PyObject_CallFunction(m, ea, cn+30144, b)
	a = m.M
	if D != 0 {
		goto ag
	}
	if k == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp == 0 {
		cs = k
		goto z
	}
c:
	ct = m.G1
	Fn8507(m, ct+91586, f, ct+2636)
	a = m.M
	goto i
b:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 1 {
		goto ah
	}
	if e != 0 {
		f = af
		goto a
	}
	goto i
j:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = T
	goto b
q:
	dF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[93])))
	if bB != dG {
		goto ai
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dH == 0 {
		goto aj
	}
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+3531)
	a = m.M
	I = -1
B:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		e = I
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH == 0 {
		T = I
		U = d
		goto j
	}
	e = I
	goto b
k:
	if g != 0 {
		goto ak
	}
	Fn8598(m, c)
	a = m.M
	e = -1
	goto b
f:
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if w == 0 {
		f = x
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		f = x
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = x
	goto a
r:
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = m.G43
	if cT == cU {
		goto al
	}
	H = r
	a7 = b + 52
	a8 = -2147483648
	B = 0
am:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	h = Fn8505(m, H, a7, a8)
	a = m.M
	if B == a9 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	af = 65
	if h == 0 {
		f = af
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
an:
	cV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	cW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	cZ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[94])))
	if z == 0 {
		goto ao
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
ap:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
	c = m.Env.PyObject_VectorcallMethod(m, c1, b+48, int32(-2147483645), z)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if c == 0 {
		f = af
		goto a
	}
	c2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[93])))
	if ag != c3 {
		goto aq
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c4 == 0 {
		goto ar
	}
	c5 = m.G1
	c6 = m.G6
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+3531)
	a = m.M
	e = -1
	goto b
as:
	G = 0
	Q = 58
	if o == G {
		w = G
		A = q
		x = Q
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		w = G
		A = q
		x = Q
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		w = G
		A = q
		x = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = G
	A = q
	x = Q
	goto f
l:
	aX = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[96])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[97])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ac, cP)
	a = m.M
	if F == 0 {
		goto at
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
	r = F
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cJ = m.G43
	if cI == cJ {
		goto au
	}
	q = p
	aM = b + 48 | 4
	o = 0
	aN = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	cK = m.G55
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	ab = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[100])))
	if y == 0 {
		goto as
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO + 1
aw:
	P = m.Env.PyObject_Vectorcall(m, q, aM, aN, y)
	a = m.M
	if o == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if P != 0 {
		goto ax
	}
	f = 58
	goto a
X:
	if l2 != 0 {
		goto ay
	}
	f = 65
	goto a
W:
	cx = m.G5
	if l2 == cx {
		goto az
	}
	ay = 27
	if l2 == 0 {
		f = ay
		goto a
	}
	cy = m.G1
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+77816)
	a = m.M
	f = ay
	goto a
az:
	O = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cB = m.G5
	if O == cB {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		aA = O
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	cC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aA = cC
aA:
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto J
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aC
	if aC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	aD = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cD, Y, cE)
	a = m.M
	if E == 0 {
		goto aB
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		p = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
	p = E
	goto t
aB:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto K
	}
	cF = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aF, cG)
	a = m.M
	if cH != 0 {
		goto aC
	}
	f = 58
	goto a
K:
	aG = Fn8509(m, Y)
	a = m.M
	if aG != 0 {
		p = aG
		goto t
	}
	f = 58
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	goto i
au:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto L
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	q = Z
	aM = b + 48
	o = aa
	aN = 3
	goto av
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto l
at:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto M
	}
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aZ, cR)
	a = m.M
	if cS != 0 {
		goto aG
	}
	f = 65
	goto a
M:
	a0 = Fn8509(m, ac)
	a = m.M
	if a0 != 0 {
		r = a0
		goto r
	}
	f = 65
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
al:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto N
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	H = ad
	a7 = b + 48
	a8 = 1
	B = ae
	goto am
ao:
	w = h
	A = h
	x = 65
	goto f
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if bq == 0 {
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == 0 {
		goto O
	}
	da = m.T0[br].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = da
	goto k
ar:
	c8 = m.G5
	bm = Fn8522(m, c, c8, b+76)
	a = m.M
	if bm != 1 {
		e = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+40))
	if bo == 0 {
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if bp == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bp
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto b
O:
	db = m.G64
	if ag != db {
		goto Q
	}
	dc = m.Env.PyGen_GetCode(m, c)
	a = m.M
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+25)))
	if dd&1 == 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bs {
		d = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	d = c
	goto q
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[102])))
	R = m.Env.PyObject_VectorcallMethod(m, df, b+48, int32(-2147483647), int32(0))
	a = m.M
	if R != 0 {
		g = R
		goto k
	}
	dg = m.G4
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_ExceptionMatches(m, dh)
	a = m.M
	if di == 0 {
		g = R
		goto k
	}
	dj = m.G1
	dk = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[102])))
	dm = m.Env.PyObject_HasAttr(m, c, dl)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, dk)
	a = m.M
	if dm != 0 {
		g = R
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	dp = m.G1
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, dp+50473, b+32)
	a = m.M
	e = -1
	goto b
ak:
	dt = m.Env.PyIter_Check(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dt != 0 {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du
	dv = m.G1
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+122707, b+16)
	a = m.M
	ai = -1
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		e = ai
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by == 0 {
		T = ai
		U = g
		goto j
	}
	e = ai
	goto b
aK:
	dz = m.G65
	dA = m.G1
	if ah == dz {
		goto aL
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[93])))
	if ah != dB {
		d = g
		goto q
	}
aL:
	dC = m.G1
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+77943)
	a = m.M
	aj = -1
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		e = aj
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA == 0 {
		T = aj
		U = g
		goto j
	}
	e = aj
	goto b
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bI = m.T0[dN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	if bI == 0 {
		goto aM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)+40))
	if bJ == 0 {
		goto R
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if bK == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bK
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto b
aj:
	dL = m.G5
	bC = Fn8522(m, d, dL, b+76)
	a = m.M
	if bC != 1 {
		I = bC
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
aN:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dM)+40))
	if bE == 0 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if bF == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bF
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	I = 1
	goto B
aM:
	dP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dQ = Fn8537(m, dP, b+76)
	a = m.M
	if dQ != 0 {
		goto aO
	}
	S = 0
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		e = S
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		e = S
		goto b
	}
	T = S
	U = d
	goto j
aO:
	S = -1
	goto aP
ah:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
Z:
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	i = dS
	goto aa
m:
	d6 = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aw = d6
	goto y
x:
	if bR&67108864 == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= ap {
		goto aQ
	}
	av = 0
T:
	aw = av
	goto y
d:
	bX = K
	goto ae
ac:
	ao = i
aR:
	if ao == 0 {
		goto aS
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	if bW != j {
		ao = bW
		goto aR
	}
	K = bS
	goto d
ad:
	am = al + 16
	an = bT + -1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	bV = base.B2i32(bU == j)
	if bU == j {
		K = bV
		goto d
	}
	if an != 0 {
		am = am + 4
		an = an + -1
		goto aT
	}
	K = bV
	goto d
aS:
	dZ = m.G14
	K = base.B2i32(j == dZ)
	goto d
aQ:
	aq = j + 16
	bY = ap
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if i == d0 {
		goto aV
	}
	bZ = bY + -1
	if bZ != 0 {
		aq = aq + 4
		bY = bZ
		goto aU
	}
	ar = 0
aW:
	C = *(*int32)(unsafe.Add(a, uint32(j+16+ar<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto g
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if d3&64 == 0 {
		goto g
	}
	W = 1
	if i == C {
		L = W
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if as == 0 {
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if b0 < 1 {
		goto g
	}
	at = as + 16
	b1 = b0
aY:
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if d4 == C {
		L = W
		goto h
	}
	b2 = b1 + -1
	if b2 == 0 {
		goto g
	}
	at = at + 4
	b1 = b2
	goto aY
aV:
	av = 1
	goto T
h:
	av = L
	goto T
aZ:
	L = 0
	goto h
g:
	b4 = ar + 1
	if b4 != ap {
		ar = b4
		goto aW
	}
	goto aZ
aX:
	au = i
a0:
	if au == 0 {
		goto a1
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if b3 != C {
		au = b3
		goto a0
	}
	L = W
	goto h
a1:
	d5 = m.G14
	if C == d5 {
		L = W
		goto h
	}
	goto g
af:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b8 + 1
a2:
	n = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	if n == 0 {
		goto U
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b9 + 1
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ca + 1
a3:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(J)+92))
	N = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = k
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if n == 0 {
		s = 0
		t = l
		u = N
		goto e
	}
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		s = n
		t = l
		u = N
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		s = n
		t = l
		u = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = n
	t = l
	u = N
	goto e
V:
	if n != 0 {
		goto a5
	}
	s = 0
	t = l
	u = N
	goto e
z:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto c
ag:
	m.Env.PyException_SetCause(m, D, k)
	a = m.M
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetObject(m, ec, D)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto c
	}
	cs = D
	goto z
}
func Fn8795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aE, cD, an, ao, aF, ap, aG, aq, cE, cF, aH, cG, T, aI int32
	var ar, cH, U, cI, cJ, cK, V, aJ, aK, W, aL, as, at, aM, cL, X int32
	var aN, y, aO, E, cM, au, cN, F, aP, z, cO, aQ, aR, aS, cP, cQ int32
	var cR, Y, aT, aU, aV, aW, cS, cT, cU, aX, o, cV, cW, av, aw, aY int32
	var aZ, a0, a1, A, a2, G, a3, a4, i, a5, a6, a7, a8, a9, cX, cY int32
	var ba, bb, bc, bd, be, Z, bf, cZ, bg, c0, ax, aa, ab, ac, bh, ad int32
	var e, H, bi, f, h, d, c1, c2, bj, c3, ay, bk, az, bl, bm, aA int32
	var aB, bn, bo, c4, c5, c6, bp, bq, br, c, p, bs, bt, bu, c7, aC int32
	var c8, I, bv, bw, c9, da, db, bx, q, by, bz, bA, bB, ae, dc, dd int32
	var bC, bD, de, bE, df, bF, dg, dh, r, di, dj, bG, bH, bI, bJ, af int32
	var dk, dl, bK, bL, s, t, bM, bN, dm, bO, dn, bP, do, dp, bQ, bR int32
	var bS, dq, bT, dr, bU, ds, dt, u, du, dv, bV, bW, bX, bY, ag, dw int32
	var dx, bZ, b0, g, b1, b2, b3, b4, b5, b6, b7, v, dy, b8, dz, b9 int32
	var dA, dB, ca, cb, cc, w, x, cd, ce, dC, cf, dD, cg, dE, dF, ch int32
	var J, aD, ci, cj, ck, cl, cm, cn, K, L, N, O, ah, ai, aj, ak int32
	var co, cp, j, k, l, n, cq, cr, cs, P, Q, R, ct, B, C, D int32
	var cu, cv, cw, cx, al, cy, cz, am, cA, cB, S int32
	var dG int64
	_, _, _ = cK, cO, cR
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 46692
	cO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aQ = z + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 1 {
		goto Z
	}
	aR = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	if l2 < 1 {
		goto ab
	}
	aS = z + 30144
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, z+122397, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	aV = m.G1
	Fn8628(m, aV+46688, 281, aV+726)
	a = m.M
	S = 0
e:
	m.G0 = b + 80
	return S
l:
	if B == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		S = C
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		S = C
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	if cB != 0 {
		S = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = C
	goto e
c:
	ct = m.G1
	Fn8628(m, ct+46688, Q, ct+726)
	a = m.M
	B = P
	C = 0
	D = R
	goto l
p:
	cs = 0
	P = cs
	Q = 287
	R = cs
	goto c
q:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = m.G43
	if cV == cW {
		goto ad
	}
	A = 0
	a2 = b + 60
	G = o
	a3 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	a4 = 0
	i = Fn8626(m, G, a2, a3, a4)
	a = m.M
	if A == a4 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if i == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = m.G20
	if a9 == cX {
		goto af
	}
	cY = m.G21
	if a9 != cY {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if ba <= 1073741823 {
		goto ah
	}
	ad = 0
	e = i
	H = 0
s:
	bi = 0
	f = bi
	h = ad
	d = bi
b:
	if H != 0 {
		goto ai
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1 != c2 {
		goto aj
	}
	if bj <= h {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c3+h<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		bm = bk
		aA = ay
		goto A
	}
	aB = ay
B:
	c = aB
	p = h + 1
ak:
	if f == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bu = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[105])))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[106])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c7, aC, c8)
	a = m.M
	if I == 0 {
		goto al
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		q = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
	q = I
C:
	by = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	if by != -1 {
		goto am
	}
	K = q
	L = 290
	N = d
g:
	O = K
	ah = c
	ai = L
	aj = e
	ak = N
D:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if aj == 0 {
		P = ah
		Q = ai
		R = ak
		goto c
	}
	j = ah
	k = ai
	l = aj
	n = ak
a:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		P = j
		Q = k
		R = n
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		P = j
		Q = k
		R = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = j
	Q = k
	R = n
	goto c
an:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ao
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aW, cT)
	a = m.M
	if cU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aX = Fn8635(m, au)
	a = m.M
	if aX == 0 {
		goto p
	}
	o = aX
	goto q
h:
	aO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[105])))
	au = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[107])))
	cN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, au, cN)
	a = m.M
	if F == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		o = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aP + 1
	o = F
	goto q
w:
	switch l2 + -1 {
	case 0:
		as = 0
		goto F
	case 1:
		goto ap
	default:
		goto W
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
x:
	aq = 0
	cE = m.G1
	cF = Fn8746(m, l3, l1+l2<<2, b+56, aq, b+72, l2, an, cE+46692, aq)
	a = m.M
	if cF < aq {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		ar = aH
		goto aq
	}
	cG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[108])))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	ar = T
aq:
	if l2 != 0 {
		y = ar
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH != 0 {
		y = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 46692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122975
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, U+122397, b+32)
	a = m.M
	goto j
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto x
V:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto y
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	if as != 0 {
		y = as
		goto h
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[108])))
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	y = X
	goto h
ap:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	as = W
	goto F
X:
	aQ = z + 7131
	goto Y
Z:
	aR = 1
	goto aa
ab:
	aS = z + 122975
	goto ac
ad:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	A = aw
	a2 = b + 56
	G = av
	a3 = 2
	goto ae
H:
	j = c
	k = 290
	l = e
	n = d
	goto a
I:
	if 1073741823 < ax {
		ad = aa
		e = ab
		H = ac
		goto s
	}
	bh = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		ad = aa
		e = ab
		H = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ad = aa
	e = ab
	H = ac
	goto s
ag:
	bd = 0
	be = 287
	Z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Z != 0 {
		goto az
	}
	bf = 0
	O = i
	ah = bf
	ai = be
	aj = bf
	ak = bd
	goto D
ah:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	bc = 0
	ax = bb
	aa = bc
	ab = i
	ac = bc
	goto I
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	if bg == 0 {
		O = i
		ah = 0
		ai = be
		aj = Z
		ak = bd
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = c0
	aa = -1
	ab = Z
	ac = bg
	goto I
f:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		B = f
		C = E
		D = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	B = f
	C = E
	D = d
	goto l
ai:
	bn = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bn != 0 {
		c = bn
		p = h
		goto ak
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto f
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = Fn8650(m, bo, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	j = f
	k = 287
	l = e
	n = d
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto B
aj:
	if bj <= h {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto B
	}
	bm = bl
	aA = az
	goto A
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
al:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bw, da)
	a = m.M
	if db == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn8635(m, aC)
	a = m.M
	if bx == 0 {
		goto H
	}
	q = bx
	goto C
am:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if by == 0 {
		goto aC
	}
	bB = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[109])))
	dc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	dd = m.Env.PyObject_GetOptionalAttr(m, c, dc, b+56)
	a = m.M
	if dd != 0 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		w = ae
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
	w = ae
L:
	x = Fn8762(m, w, y, 0)
	a = m.M
	if x != 0 {
		goto aE
	}
	K = w
	L = 291
	N = d
	goto g
M:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	f = c
	h = p
	d = cn
	goto b
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		f = c
		h = p
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		f = c
		h = p
		goto b
	}
	cm = x
	cn = d
	goto M
u:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	j = c
	k = aD
	l = e
	n = d
	goto a
aC:
	de = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[111])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bF == 0 {
		goto aG
	}
	dg = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	r = dg
aH:
	if r != 0 {
		goto aI
	}
	j = c
	k = 294
	l = e
	n = d
	goto a
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bD != 0 {
		w = bD
		goto L
	}
	j = c
	k = 291
	l = e
	n = d
	goto a
aG:
	dh = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	r = dh
	goto aH
aI:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[110])))
	bG = m.Env.PySequence_Contains(m, r, dj)
	a = m.M
	if !(0 <= bG) {
		J = r
		aD = 294
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if bG != 1 {
		goto i
	}
	bJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[110])))
	dl = m.Env.PyObject_GetOptionalAttr(m, c, dk, b+56)
	a = m.M
	if dl != 0 {
		goto aJ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		s = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bK + 1
	s = af
P:
	t = Fn8762(m, s, y, 0)
	a = m.M
	if t != 0 {
		goto aK
	}
	J = s
	aD = 295
	goto u
i:
	dq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[111])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bU == 0 {
		goto aL
	}
	ds = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	u = ds
aM:
	if u != 0 {
		goto aN
	}
	j = c
	k = 297
	l = e
	n = d
	goto a
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bL != 0 {
		s = bL
		goto P
	}
	j = c
	k = 295
	l = e
	n = d
	goto a
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	dm = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[110])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bP == 0 {
		goto aO
	}
	do = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, t)
	a = m.M
	bQ = do
aP:
	if 0 <= bQ {
		goto aQ
	}
	K = t
	L = 295
	N = d
	goto g
aO:
	dp = m.Env.PyObject_SetAttr(m, c, bO, t)
	a = m.M
	bQ = dp
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
aL:
	dt = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	u = dt
	goto aM
aN:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[112])))
	bV = m.Env.PySequence_Contains(m, u, dv)
	a = m.M
	if !(0 <= bV) {
		K = u
		L = 297
		N = d
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if bV != 1 {
		f = c
		h = p
		goto b
	}
	bY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
	dw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[112])))
	dx = m.Env.PyObject_GetOptionalAttr(m, c, dw, b+56)
	a = m.M
	if dx != 0 {
		goto aR
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bZ {
		g = ag
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bZ + 1
	g = ag
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b1 + 1
aS:
	if d == 0 {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b6 = m.G5
	if g == b6 {
		f = c
		h = p
		d = b6
		goto b
	}
aT:
	v = Fn8762(m, g, y, 0)
	a = m.M
	if v != 0 {
		goto aU
	}
	j = c
	k = 300
	l = e
	n = g
	goto a
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b0 != 0 {
		g = b0
		goto S
	}
	j = c
	k = 298
	l = e
	n = d
	goto a
T:
	b7 = m.G5
	if g == b7 {
		f = c
		h = p
		d = b7
		goto b
	}
	goto aT
aU:
	dy = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[112])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if b9 == 0 {
		goto aV
	}
	dA = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, v)
	a = m.M
	ca = dA
aW:
	if 0 <= ca {
		goto aX
	}
	K = v
	L = 300
	N = g
	goto g
aV:
	dB = m.Env.PyObject_SetAttr(m, c, b8, v)
	a = m.M
	ca = dB
	goto aW
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		f = c
		h = p
		d = g
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		f = c
		h = p
		d = g
		goto b
	}
	cm = v
	cn = g
	goto M
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	dC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[110])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if cg == 0 {
		goto aY
	}
	dE = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, x)
	a = m.M
	ch = dE
aZ:
	if 0 <= ch {
		goto aF
	}
	J = x
	aD = 291
	goto u
aY:
	dF = m.Env.PyObject_SetAttr(m, c, cf, x)
	a = m.M
	ch = dF
	goto aZ
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cw, c, cx, ah, ai, at, aj, cy, cz, C, T, cA, cB, cC, U int32
	var au, b, cD, av, cE, aw, cF, V, cG, cH, cI, ax, ay, cJ, h, cK int32
	var cL, cM, cN, az, aA, aB, aC, aD, aE, aF, aG, cO, aH, cP, aI, cQ int32
	var cR, cS, cT, aJ, ak, cU, aK, cV, aL, cW, cX, g, aM, cY, cZ, aN int32
	var aO, aP, aQ, W, c0, aR, c1, al, X, Y, Z, aS, e, aa, K, t int32
	var u, c2, c3, aT, c4, am, aU, an, aV, aW, ao, ap, aX, aY, c5, c6 int32
	var c7, z, aZ, a0, a1, a2, a3, a4, f, ab, a5, a6, a7, c8, a8, c9 int32
	var a9, da, db, I, ba, dc, dd, ac, bb, bc, bd, be, bf, bg, de, bh int32
	var df, bi, dg, dh, d, bj, bk, di, bl, dj, bm, dk, dl, j, dm, bn int32
	var dn, bo, do, dp, v, bp, L, dq, bq, dr, br, ds, dt, w, du, bs int32
	var dv, bt, dw, dx, A, bu, aq, dy, bv, dz, bw, dA, dB, B, dC, bx int32
	var dD, by, dE, dF, D, bz, dG, E, bA, dH, dI, ad, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, F, ar int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, J, N, ae int32
	var af, b6, b7, i, k, G, l, n, o, H, x, p, q, r, s, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, O, P, cq, Q, R, cr, cs, y, ag, ct, cu, cv, S int32
	var dJ int64
	_, _ = cC, cI
	as = 0
	cw = m.G0
	c = cw - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	cx = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dJ
	if l3 == as {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 61193
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 122975
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, V+122397, c)
	a = m.M
b:
	cv = m.G1
	Fn8947(m, cv+61105, 315, cv+918)
	a = m.M
	S = 0
d:
	m.G0 = c + 112
	return S
v:
	if h != 0 {
		goto T
	}
	O = 0
	P = 316
e:
	cq = m.G1
	Fn8947(m, cq+61105, P, cq+918)
	a = m.M
	Q = O
	R = 0
U:
	if Q == 0 {
		y = R
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		y = R
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		y = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = R
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ag == 0 {
		S = y
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		S = y
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		S = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	S = y
	goto d
V:
	cJ = m.Env.PyObject_GetAttr(m, b, av)
	a = m.M
	h = cJ
	goto v
W:
	if C == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
g:
	cD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[114])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aw == 0 {
		goto V
	}
	cF = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, b, av)
	a = m.M
	h = cF
	goto v
t:
	if l2 != 1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	b = U
	goto g
u:
	aj = 0
	cy = m.G1
	cz = Fn9245(m, l3, l1+l2<<2, c+64, aj, c+60, l2, ah, cy+61193, aj)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cz < aj {
		goto W
	}
	if l2 != 0 {
		b = C
		goto g
	}
	if C != 0 {
		b = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 61193
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T + 122975
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+122397, c+32)
	a = m.M
	goto b
R:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai
	goto u
T:
	cK = m.G31
	if h == cK {
		goto w
	}
	cL = m.G30
	if h == cL {
		goto w
	}
	cM = m.G5
	if h != cM {
		goto Z
	}
w:
	cN = m.G31
	aB = base.B2i32(h == cN)
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if aB == 0 {
		goto ab
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		y = aE
		goto c
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	y = aG
	goto c
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if k == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	O = G
	P = H
	goto e
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	i = 0
	if af == i {
		O = i
		P = ae
		goto e
	}
	k = i
	G = i
	l = i
	n = i
	o = i
	H = ae
	x = af
	p = i
	q = i
	r = i
	s = i
	goto a
Z:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if az <= aA {
		aB = aA
		goto aa
	}
	N = h
	ae = 316
	af = az
	goto p
ab:
	cO = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[114])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if aI == 0 {
		goto ac
	}
	cQ = m.G31
	cR = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, cQ)
	a = m.M
	aJ = cR
ad:
	ak = 0
	if ak <= aJ {
		goto ae
	}
	O = ak
	P = 318
	goto e
ac:
	cS = m.G31
	cT = m.Env.PyObject_SetAttr(m, b, aH, cS)
	a = m.M
	aJ = cT
	goto ad
ae:
	cU = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[115])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aL == 0 {
		goto af
	}
	cW = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	g = cW
ag:
	if g != 0 {
		goto ah
	}
	O = ak
	P = 319
	goto e
af:
	cX = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	g = cX
	goto ag
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G20
	if aM == cY {
		goto ai
	}
	cZ = m.G21
	if aM != cZ {
		goto aj
	}
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN <= 1073741823 {
		goto ak
	}
	e = g
	aa = 0
	K = 0
q:
	t = 0
	u = aa
r:
	if K != 0 {
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c2 != c3 {
		goto am
	}
	if aT <= u {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c4+u<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if aU < 1073741824 {
		aW = aU
		ao = am
		goto A
	}
	ap = am
B:
	f = ap
	ab = u + 1
an:
	if t == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
ao:
	c8 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[116])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a9 == 0 {
		goto ap
	}
	da = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	I = da
aq:
	ba = 320
	if I != 0 {
		goto ar
	}
	b3 = f
	b4 = 0
	b5 = ba
as:
	J = 0
	k = b3
	G = f
	l = b4
	n = J
	o = J
	H = b5
	x = e
	p = J
	q = J
	r = J
	s = J
	goto a
C:
	if 1073741823 < al {
		e = X
		aa = Y
		K = Z
		goto q
	}
	aS = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		e = X
		aa = Y
		K = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = X
	aa = Y
	K = Z
	goto q
aj:
	aQ = 319
	W = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if W != 0 {
		goto at
	}
	N = g
	ae = aQ
	af = 0
	goto p
ak:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	aP = 0
	al = aO
	X = g
	Y = aP
	Z = aP
	goto C
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	if aR == 0 {
		N = g
		ae = aQ
		af = W
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	al = c1
	X = W
	Y = -1
	Z = aR
	goto C
au:
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = b1
	goto as
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		a4 = a1
		goto av
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	a4 = a3
av:
	Q = t
	R = a4
	goto U
al:
	aX = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aX != 0 {
		f = aX
		ab = u
		goto an
	}
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto f
	}
	c5 = m.G22
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn8997(m, aY, c6)
	a = m.M
	if c7 != 0 {
		goto aw
	}
	z = 0
	k = z
	G = t
	l = z
	n = z
	o = z
	H = 319
	x = e
	p = z
	q = z
	r = z
	s = z
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
	ap = ao
	goto B
am:
	if aT <= u {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+16+u<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		ap = an
		goto B
	}
	aW = aV
	ao = an
	goto A
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ap:
	db = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	I = db
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	ac = m.Env.PyObject_VectorcallMethod(m, dd, c+64, int32(-2147483646), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if ac == 0 {
		b1 = ba
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	de = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[118])))
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bi == 0 {
		goto ax
	}
	dg = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, b, bh)
	a = m.M
	d = dg
ay:
	bj = 321
	if d == 0 {
		b1 = bj
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
az:
	di = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[119])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bm == 0 {
		goto aA
	}
	dk = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	j = dk
aB:
	if j != 0 {
		goto aC
	}
	bp = 0
aD:
	L = 0
	k = d
	G = f
	l = d
	n = bp
	o = L
	H = 322
	x = e
	p = L
	q = L
	r = L
	s = L
	goto a
G:
	goto au
ax:
	dh = m.Env.PyObject_GetAttr(m, b, bh)
	a = m.M
	d = dh
	goto ay
aA:
	dl = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	j = dl
	goto aB
aE:
	dq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[116])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if br == 0 {
		goto aF
	}
	ds = m.T0[br].(func(*base.Module, int32, int32) int32)(m, b, bq)
	a = m.M
	w = ds
aG:
	if w != 0 {
		goto aH
	}
	bu = 0
aI:
	aq = 0
	k = d
	G = f
	l = d
	n = j
	o = v
	H = 323
	x = e
	p = bu
	q = aq
	r = aq
	s = aq
	goto a
aC:
	dm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[120])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bo == 0 {
		goto aJ
	}
	do = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, b, bn)
	a = m.M
	v = do
aK:
	if v != 0 {
		goto aE
	}
	bp = j
	goto aD
aJ:
	dp = m.Env.PyObject_GetAttr(m, b, bn)
	a = m.M
	v = dp
	goto aK
aF:
	dt = m.Env.PyObject_GetAttr(m, b, bq)
	a = m.M
	w = dt
	goto aG
aL:
	dy = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[121])))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bw == 0 {
		goto aM
	}
	dA = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	B = dA
aN:
	if B != 0 {
		goto aO
	}
	bz = 0
aP:
	k = d
	G = f
	l = d
	n = j
	o = v
	H = 324
	x = e
	p = w
	q = A
	r = bz
	s = 0
	goto a
aH:
	du = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[122])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bt == 0 {
		goto aQ
	}
	dw = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, bs)
	a = m.M
	A = dw
aR:
	if A != 0 {
		goto aL
	}
	bu = w
	goto aI
aQ:
	dx = m.Env.PyObject_GetAttr(m, b, bs)
	a = m.M
	A = dx
	goto aR
aM:
	dB = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	B = dB
	goto aN
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	dG = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[123])))
	if E == 0 {
		ar = d
		bT = j
		bU = v
		bV = w
		bW = A
		bX = B
		bY = D
		goto aT
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bA + 1
aU:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	ad = m.Env.PyObject_VectorcallMethod(m, dI, c+64, int32(-2147483640), E)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if ad != 0 {
		goto aV
	}
	F = 0
	ar = F
	bT = F
	bU = F
	bV = F
	bW = F
	bX = F
	bY = F
aT:
	k = ar
	G = f
	l = ar
	n = bT
	o = bU
	H = bj
	x = e
	p = bV
	q = bW
	r = bX
	s = bY
	goto a
aO:
	dC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[125])))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if by == 0 {
		goto aW
	}
	dE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, b, bx)
	a = m.M
	D = dE
aX:
	if D != 0 {
		goto aS
	}
	bz = B
	goto aP
aW:
	dF = m.Env.PyObject_GetAttr(m, b, bx)
	a = m.M
	D = dF
	goto aX
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		t = f
		u = ab
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		t = f
		u = ab
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = f
	u = ab
	goto r
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cF, b, cG, ar, as, aP, at, cH, cI, u, L, cJ, cK, cL, N int32
	var aQ, d, aR, c, O, cM, cN, cO, aS, aT, cP, au, aU, cQ, cR, aV int32
	var cS, cT, aW, cU, aX, cV, cW, e, aY, cX, cY, cZ, c0, aZ, a0, a1 int32
	var a2, a3, c1, a4, c2, a5, c3, c4, v, B, av, a6, a7, P, G, c5 int32
	var a8, a9, ba, bb, Q, c6, bc, bd, c7, aw, be, ax, c8, i, R, ay int32
	var S, w, T, bf, bg, c9, U, bh, V, W, X, da, bi, db, bj, dc int32
	var bk, dd, az, aA, aB, aC, bl, de, bm, bn, df, bo, q, dg, dh, o int32
	var bp, bq, br, Y, bs, di, dj, bt, bu, dk, bv, dl, bw, dm, dn, f int32
	var bx, do, dp, dq, dr, by, bz, bA, bB, bC, ds, bD, dt, bE, du, dv int32
	var x, C, aD, bF, bG, Z, H, dw, bH, bI, bJ, bK, aa, dx, bL, bM int32
	var dy, aE, bN, aF, dz, ab, j, aG, ac, y, ad, bO, bP, dA, ae, bQ int32
	var af, ag, ah, dB, bR, dC, bS, dD, bT, dE, aH, aI, aJ, aK, bU, dF int32
	var bV, bW, dG, bX, r, dH, dI, p, bY, bZ, b0, ai, b1, dJ, dK, b2 int32
	var b3, dL, b4, dM, b5, dN, dO, g, b6, dP, dQ, dR, dS, b7, b8, b9 int32
	var ca, cb, cc, aj, dT, ak, cd, dU, dV, dW, ce, dX, cf, dY, dZ, h int32
	var cg, d0, d1, d2, d3, ch, ci, cj, ck, cl, cm, al, d4, am, cn, d5 int32
	var d6, d7, d8, I, d9, ea, eb, k, co, cp, ec, ed, ee, cq, cr, cs int32
	var ct, aL, aM, s, l, n, D, E, F, aN, cu, cv, cw, cx, an, ao int32
	var ap, cy, cz, z, t, A, cA, cB, aq, cC, cD, cE, J, K int32
	var ef int64
	_, _, _, _ = cL, cO, c7, dy
	aO = 0
	cF = m.G0
	b = cF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cG = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aO {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 122975
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, O+122397, b)
	a = m.M
c:
	cE = m.G1
	Fn11527(m, cE+105244, 42, cE+1191)
	a = m.M
	J = b
	K = 0
e:
	m.G0 = J + 80
	return K
f:
	if z == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if aq == 0 {
		J = t
		K = A
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cC {
		J = t
		K = A
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cD
	if cD != 0 {
		J = t
		K = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	J = t
	K = A
	goto e
q:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		z = an
		t = ao
		A = ap
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		z = an
		t = ao
		A = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = an
	t = ao
	A = ap
	goto f
r:
	Fn11514(m, cv)
	a = m.M
	Fn11514(m, cu)
	a = m.M
	cx = m.G1
	Fn11527(m, cx+105244, cw, cx+1191)
	a = m.M
	if c == 0 {
		z = aN
		t = b
		A = aR
		goto f
	}
	an = aN
	ao = b
	ap = aR
	goto q
d:
	aN = 0
	cu = D
	cv = E
	cw = F
	goto r
a:
	D = 0
	E = l
	F = n
	goto d
N:
	cP = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[127])))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		aV = au
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[127])))
	aV = cR
O:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aV
	cT = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[128])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aX == 0 {
		goto P
	}
	cV = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = cV
Q:
	aY = 44
	if e == 0 {
		s = aY
		goto b
	}
	cX = m.G31
	if e == cX {
		goto s
	}
	cY = m.G30
	if e == cY {
		goto s
	}
	cZ = m.G5
	if e != cZ {
		goto R
	}
s:
	c0 = m.G31
	a1 = base.B2i32(e == c0)
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if a1 == 0 {
		goto g
	}
	c1 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[128])))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if a5 == 0 {
		goto T
	}
	c3 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	v = c3
U:
	B = 45
	if v == 0 {
		s = B
		goto b
	}
	av = m.Env.PyObject_Size(m, v)
	a = m.M
	if av == -1 {
		l = v
		n = B
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	P = av
	G = b + 79
V:
	c5 = m.G1
	a8 = 100
	a9 = base.I32_div_s(P, a8)
	ba = P - a9*a8
	bb = ba >> 31
	Q = ba ^ bb - bb
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+533472+Q<<1))))
	*(*uint16)(unsafe.Add(a, uint32(G+-3))) = uint16(c6)
	bc = G + -2
	if 198 < uint32(P+99) {
		P = a9
		G = bc
		goto V
	}
	bd = G + -3
	c7 = base.B2i32(uint32(Q) < 10)
	if uint32(Q) < 10 {
		goto W
	}
	aw = bd
X:
	be = b + 78 - aw
	if -1 < av {
		i = be
		R = aw
		goto Y
	}
	if uint32(Q) < 10 {
		goto Z
	}
	ax = G + -4
aa:
	c8 = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(c8)
	i = be + 1
	R = ax
Y:
	if i == 1 {
		goto ab
	}
	ay = 0
	if ay < i {
		goto ac
	}
	S = ay
ad:
	w = m.Env.PyUnicode_New(m, S, int32(127))
	a = m.M
	if w == 0 {
		l = ay
		n = B
		goto a
	}
	T = S - i
	bf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bf&32 == 0 {
		goto ae
	}
	if bf&64 != 0 {
		goto af
	}
	bg = 28
ag:
	U = w + bg
ah:
	if T < 1 {
		goto v
	}
	if T == 0 {
		goto v
	}
	base.MemoryFill(m, U, int32(32), T)
v:
	if i < 1 {
		q = w
		goto j
	}
	bh = i & 3
	if uint32(i) < 4 {
		aA = 0
		goto ai
	}
	V = 0
aj:
	W = U + T + V
	X = R + V
	da = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(da)
	bi = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(X+bi))))
	*(*uint8)(unsafe.Add(a, uint32(W+bi))) = uint8(db)
	bj = 2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(X+bj))))
	*(*uint8)(unsafe.Add(a, uint32(W+bj))) = uint8(dc)
	bk = 3
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(X+bk))))
	*(*uint8)(unsafe.Add(a, uint32(W+bk))) = uint8(dd)
	az = V + 4
	if i&2147483644 != az {
		V = az
		goto aj
	}
	if bh == 0 {
		q = w
		goto j
	}
	aA = az
ai:
	aB = U + (aA + S - i)
	aC = R + aA
	bl = bh
ak:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(de)
	bm = 1
	bn = bl + -1
	if bn != 0 {
		aB = aB + bm
		aC = aC + bm
		bl = bn
		goto ak
	}
	q = w
j:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[130])))
	o = m.Env.PyUnicode_Concat(m, dh, q)
	a = m.M
	if o != 0 {
		goto al
	}
	l = q
	n = B
	goto a
am:
	if u == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
k:
	aR = 0
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto N
	}
	l = 0
	n = 43
	goto a
o:
	if l2 != 1 {
		goto M
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	d = N
	goto k
p:
	at = 0
	cH = m.G1
	cI = Fn11628(m, l3, l1+l2<<2, b+64, at, b+60, l2, ar, cH+106022, at)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI < at {
		goto am
	}
	if l2 != 0 {
		d = u
		goto k
	}
	if u != 0 {
		d = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 122975
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, L+122397, b+32)
	a = m.M
	goto c
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto p
P:
	cW = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = cW
	goto Q
b:
	l = 0
	n = s
	goto a
R:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a0 < aZ {
		D = aZ
		E = e
		F = aY
		goto d
	}
	a1 = a0
	goto S
l:
	D = aL
	E = 0
	F = aM
	goto d
g:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bw == 0 {
		goto ap
	}
	dm = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, d, bv)
	a = m.M
	f = dm
aq:
	bx = 46
	if f == 0 {
		s = bx
		goto b
	}
	do = m.G31
	if f == do {
		goto w
	}
	dp = m.G30
	if f == dp {
		goto w
	}
	dq = m.G5
	if f != dq {
		goto ar
	}
w:
	dr = m.G31
	bA = base.B2i32(f == dr)
as:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if bA == 0 {
		goto m
	}
	ds = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[129])))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bE == 0 {
		goto at
	}
	du = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	x = du
au:
	C = 47
	if x == 0 {
		s = C
		goto b
	}
	aD = m.Env.PyObject_Size(m, x)
	a = m.M
	if aD == -1 {
		aL = x
		aM = C
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	Z = aD
	H = b + 79
av:
	dw = m.G1
	bH = 100
	bI = base.I32_div_s(Z, bH)
	bJ = Z - bI*bH
	bK = bJ >> 31
	aa = bJ ^ bK - bK
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw+533472+aa<<1))))
	*(*uint16)(unsafe.Add(a, uint32(H+-3))) = uint16(dx)
	bL = H + -2
	if 198 < uint32(Z+99) {
		Z = bI
		H = bL
		goto av
	}
	bM = H + -3
	dy = base.B2i32(uint32(aa) < 10)
	if uint32(aa) < 10 {
		goto aw
	}
	aE = bM
ax:
	bN = b + 78 - aE
	if -1 < aD {
		ab = aE
		j = bN
		goto ay
	}
	if uint32(aa) < 10 {
		goto az
	}
	aF = H + -4
aA:
	dz = 45
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(dz)
	ab = aF
	j = bN + 1
ay:
	if j == 1 {
		goto aB
	}
	aG = 0
	if aG < j {
		goto aC
	}
	ac = aG
aD:
	y = m.Env.PyUnicode_New(m, ac, int32(127))
	a = m.M
	if y == 0 {
		l = aG
		n = C
		goto a
	}
	ad = ac - j
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bO&32 == 0 {
		goto aE
	}
	if bO&64 != 0 {
		goto aF
	}
	bP = 28
aG:
	ae = y + bP
aH:
	if ad < 1 {
		goto z
	}
	if ad == 0 {
		goto z
	}
	base.MemoryFill(m, ae, int32(32), ad)
z:
	if j < 1 {
		r = y
		goto n
	}
	bQ = j & 3
	if uint32(j) < 4 {
		aI = 0
		goto aI
	}
	af = 0
aJ:
	ag = ae + ad + af
	ah = ab + af
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dB)
	bR = 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bR))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bR))) = uint8(dC)
	bS = 2
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bS))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bS))) = uint8(dD)
	bT = 3
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bT))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bT))) = uint8(dE)
	aH = af + 4
	if j&2147483644 != aH {
		af = aH
		goto aJ
	}
	if bQ == 0 {
		r = y
		goto n
	}
	aI = aH
aI:
	aJ = ae + (aI + ac - j)
	aK = ab + aI
	bU = bQ
aK:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dF)
	bV = 1
	bW = bU + -1
	if bW != 0 {
		aJ = aJ + bV
		aK = aK + bV
		bU = bW
		goto aK
	}
	r = y
n:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[131])))
	p = m.Env.PyUnicode_Concat(m, dI, r)
	a = m.M
	if p == 0 {
		aL = r
		aM = C
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto A
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 <= ai {
		goto B
	}
	if ai <= b0>>1 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dJ+ai<<2))) = p
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	dL = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[132])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if b5 == 0 {
		goto aN
	}
	dN = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	g = dN
aO:
	b6 = 48
	if g == 0 {
		s = b6
		goto b
	}
	dP = m.G31
	if g == dP {
		goto C
	}
	dQ = m.G30
	if g == dQ {
		goto C
	}
	dR = m.G5
	if g != dR {
		goto aP
	}
C:
	dS = m.G31
	b9 = base.B2i32(g == dS)
aQ:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto D
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if b9 == 0 {
		goto aR
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[133])))
	if cc <= aj {
		goto E
	}
	if aj <= cc>>1 {
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj + 1
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dU+aj<<2))) = ak
h:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[134])))
	I = m.Env.PyUnicode_Join(m, d8, c)
	a = m.M
	if I != 0 {
		goto aT
	}
	l = 0
	n = 53
	goto a
T:
	c4 = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	v = c4
	goto U
W:
	aw = bc
	goto X
Z:
	ax = bd
	goto aa
ab:
	df = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	bo = m.Env.PyUnicode_FromOrdinal(m, df)
	a = m.M
	if bo == 0 {
		s = B
		goto b
	}
	q = bo
	goto j
ac:
	S = i
	goto ad
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	U = c9
	goto ah
af:
	bg = 20
	goto ag
al:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= Y {
		goto G
	}
	if Y <= br>>1 {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+Y<<2))) = o
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
G:
	dj = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dj == -1 {
		aL = o
		aM = B
		goto l
	}
	goto aV
ap:
	dn = m.Env.PyObject_GetAttr(m, d, bv)
	a = m.M
	f = dn
	goto aq
ar:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bz < by {
		D = f
		E = by
		F = bx
		goto d
	}
	bA = bz
	goto as
at:
	dv = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	x = dv
	goto au
aw:
	aE = bL
	goto ax
az:
	aF = bM
	goto aA
aB:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bX = m.Env.PyUnicode_FromOrdinal(m, dG)
	a = m.M
	if bX == 0 {
		s = C
		goto b
	}
	r = bX
	goto n
aC:
	ac = j
	goto aD
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ae = dA
	goto aH
aF:
	bP = 20
	goto aG
B:
	dK = m.Env.PyList_Append(m, c, p)
	a = m.M
	if dK == -1 {
		l = p
		n = C
		goto a
	}
	goto aM
aN:
	dO = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	g = dO
	goto aO
aP:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b8 < b7 {
		D = b7
		E = g
		F = b6
		goto d
	}
	b9 = b8
	goto aQ
aR:
	dW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[135])))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if cf == 0 {
		goto aW
	}
	dY = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	h = dY
aX:
	cg = 50
	if h == 0 {
		s = cg
		goto b
	}
	d0 = m.G31
	if h == d0 {
		goto H
	}
	d1 = m.G30
	if h == d1 {
		goto H
	}
	d2 = m.G5
	if h != d2 {
		goto aY
	}
H:
	d3 = m.G31
	cj = base.B2i32(h == d3)
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if cj == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136])))
	if cm <= al {
		goto J
	}
	if al <= cm>>1 {
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cn + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d5+al<<2))) = am
	goto h
E:
	dV = m.Env.PyList_Append(m, c, ak)
	a = m.M
	if dV != -1 {
		goto h
	}
	l = 0
	n = 49
	goto a
aW:
	dZ = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	h = dZ
	goto aX
aY:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ci < ch {
		D = ch
		E = h
		F = cg
		goto d
	}
	cj = ci
	goto aZ
J:
	d6 = m.Env.PyList_Append(m, c, am)
	a = m.M
	if d6 != -1 {
		goto h
	}
	l = 0
	n = 51
	goto a
aT:
	d9 = m.G5
	if I != d9 {
		k = I
		goto a1
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[137])))
	k = eb
a1:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
a2:
	cp = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ee = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cr = Fn11635(m, b+64, 3, ee+11, cq<<25>>31+int32(uint32(cq)>>2)&7)
	a = m.M
	if cr == 0 {
		aN = I
		cu = 0
		cv = k
		cw = 54
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto K
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	an = I
	ao = b
	ap = cr
	goto q
}
func Fn11926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bL, b, bM, L, N, Y, O, bN, bO, l, C, bP, bQ, bR, D int32
	var Z, d, e, j, aa, bS, bT, bU, E, bV, bW, bX, ab, ac, ad, bY int32
	var bZ, ae, P, b0, af, ag, b1, b2, b3, b4, b5, b6, b7, b8, ah, ai int32
	var b9, n, F, aj, ak, ca, cb, cc, al, cd, am, ce, cf, cg, an, ch int32
	var Q, ci, x, ao, ap, cj, ck, cl, aq, o, cm, ar, as, at, cn, au int32
	var co, cp, cq, av, cr, R, cs, y, aw, ax, ct, cu, cv, ay, p, cw int32
	var az, aA, aB, aC, aD, cx, cy, g, aE, aF, cz, cA, cB, cC, aG, aH int32
	var aI, aJ, aK, aL, cD, cE, s, aM, aN, aO, aP, cF, cG, k, aQ, cH int32
	var cI, cJ, cK, aR, aS, cL, cM, G, aT, aU, aV, aW, q, aX, cN, cO int32
	var cP, aY, aZ, cQ, cR, h, a0, a1, cS, cT, cU, cV, a2, a3, a4, a5 int32
	var r, a6, cW, cX, cY, a7, cZ, c0, c1, H, a8, a9, ba, bb, bc, c2 int32
	var S, c3, z, bd, be, c4, c5, c6, bf, i, c7, bg, c8, bh, c9, da int32
	var f, I, bi, db, dc, dd, T, U, bj, bk, bl, bm, A, t, bn, bo int32
	var de, bp, J, bq, br, bs, bt, bu, bv, bw, bx, by, V, bz, bA, df int32
	var dg, dh, W, bB, bC, u, v, bD, bE, c, bF, w, K, bG, bH, bI int32
	var B int32
	var di, dj, dk, bJ, bK int64
	var dl float64
	_, _, _, _, _, _, _, _, _ = bR, bU, bX, cg, cq, cJ, cP, cY, dh
	X = 0
	bL = m.G0
	b = bL - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	bM = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	if l3 == X {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E + 49469
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E + 122975
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, E+122397, b+112)
	a = m.M
c:
	bI = m.G1
	Fn11698(m, bI+49449, 510, bI+1643)
	a = m.M
	B = 0
e:
	m.G0 = b + 192
	return B
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		B = w
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		B = w
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		B = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = w
	goto e
a:
	bF = m.G1
	Fn11698(m, bF+49449, c, bF+1643)
	a = m.M
	w = 0
	goto i
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = m.G36
	bZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[141])))
	if ad != bY {
		goto N
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if P&1 == 0 {
		goto O
	}
	b0 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = b0
d:
	if n != 0 {
		goto P
	}
	c = 512
	goto a
Q:
	if l == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto M
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 36227
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aa+76502, b)
	a = m.M
	c = 512
	goto a
m:
	if l2 != 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	d = D
	goto j
n:
	O = 0
	bN = m.G1
	bO = Fn11866(m, l3, l1+l2<<2, b+176, O, b+172, l2, L, bN+49469, O)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO < O {
		goto Q
	}
	if l2 != 0 {
		d = l
		goto j
	}
	if l != 0 {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C + 49469
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C + 122975
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, C+122397, b+144)
	a = m.M
	goto c
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	goto n
T:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != 0 {
		goto U
	}
	ai = ah
V:
	b9 = m.Env.PyLong_FromLong(m, ai+-1)
	a = m.M
	n = b9
	goto d
N:
	b6 = m.G35
	if ad != b6 {
		goto W
	}
	dl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_add(dl, float64(-1)))
	a = m.M
	n = b7
	goto d
O:
	af = P & 2
	ag = int32(uint32(P) >> 3)
	if ag == 1 {
		goto T
	}
	if ag != 2 {
		goto X
	}
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bJ = dj<<30 | dk
	if af != 0 {
		goto Y
	}
	bK = bJ
Z:
	b1 = m.Env.PyLong_FromLongLong(m, bK+-1)
	a = m.M
	n = b1
	goto d
X:
	b2 = m.G36
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, j, ae)
	a = m.M
	n = b5
	goto d
Y:
	bK = 0 - bJ
	goto Z
W:
	b8 = m.Env.PyNumber_InPlaceSubtract(m, j, ae)
	a = m.M
	n = b8
	goto d
U:
	ai = 0 - ah
	goto V
P:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if F == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[142])))
	al = Fn11923(m, cb, cc)
	a = m.M
	if !(0 <= al) {
		c = 513
		goto a
	}
	if al != 0 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cd != 0 {
		goto aa
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 51540
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, am+76502, b+16)
	a = m.M
	c = 514
	goto a
g:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		c = u
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		c = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = u
	goto a
b:
	bc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	S = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[145])))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c2, S, c3)
	a = m.M
	if z == 0 {
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		i = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bd + 1
	i = z
o:
	c7 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[146])))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bh == 0 {
		goto ac
	}
	c9 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	f = c9
ad:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto ae
	}
	if 1073741823 < I {
		goto p
	}
	bi = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if db == 0 {
		goto af
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G43
	if dc == dd {
		goto ag
	}
	A = f
	t = 0
	bn = b + 180
	bo = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = de
	bp = 0
	J = Fn11686(m, A, bn, bo, bp)
	a = m.M
	if t == bp {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if J != 0 {
		goto ai
	}
	c = 521
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if k != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 80094
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aQ+76502, b+64)
	a = m.M
	c = 517
	goto a
aa:
	an = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[147])))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, Q, ci)
	a = m.M
	if x == 0 {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		o = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	o = x
r:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ar = Fn11879(m, cm, o)
	a = m.M
	if 0 <= ar {
		goto al
	}
	u = 514
	v = o
	goto g
ak:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto s
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, ap, ck)
	a = m.M
	if cl != 0 {
		goto am
	}
	c = 514
	goto a
s:
	aq = Fn11701(m, Q)
	a = m.M
	if aq != 0 {
		o = aq
		goto r
	}
	c = 514
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
al:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if ar != 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cn == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 51540
		co = m.G15
		cp = *(*int32)(unsafe.Add(a, uint32(co)))
		cq = m.Env.PyErr_Format(m, cp, au+76502, b+32)
		a = m.M
		c = 515
		goto a
	}
	av = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148])))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cr, R, cs)
	a = m.M
	if y == 0 {
		goto an
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		p = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
	p = y
u:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	az = Fn11879(m, cw, p)
	a = m.M
	if 0 <= az {
		goto ao
	}
	u = 515
	v = p
	goto g
an:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto v
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ax, cu)
	a = m.M
	if cv != 0 {
		goto ap
	}
	c = 515
	goto a
v:
	ay = Fn11701(m, R)
	a = m.M
	if ay != 0 {
		p = ay
		goto u
	}
	c = 515
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if az == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
aq:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cy, b+176, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if g == 0 {
		c = 515
		goto a
	}
	cz = m.G31
	if g == cz {
		goto y
	}
	cA = m.G30
	if g == cA {
		goto y
	}
	cB = m.G5
	if g != cB {
		goto ar
	}
y:
	cC = m.G31
	aH = base.B2i32(g == cC)
as:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if aH != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
at:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	s = m.Env.PyObject_VectorcallMethod(m, cE, b+176, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if s != 0 {
		goto au
	}
	c = 516
	goto a
ar:
	aG = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto as
	}
	u = 515
	v = g
	goto g
au:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cF = m.G5
	if s != cF {
		goto f
	}
	goto b
B:
	cG = m.G5
	if s == cG {
		goto b
	}
	goto f
aj:
	cK = m.G5
	if k == cK {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
av:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	G = m.Env.PyObject_VectorcallMethod(m, cM, b+176, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if G != 0 {
		goto aw
	}
	c = 518
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if q != 0 {
		goto ax
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 37200
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aX+76502, b+80)
	a = m.M
	c = 519
	goto a
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
ay:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	h = m.Env.PyObject_VectorcallMethod(m, cR, b+176, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if h == 0 {
		c = 519
		goto a
	}
	cS = m.G31
	if h == cS {
		goto E
	}
	cT = m.G30
	if h == cT {
		goto E
	}
	cU = m.G5
	if h != cU {
		goto az
	}
E:
	cV = m.G31
	a3 = base.B2i32(h == cV)
aA:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a3 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if r != 0 {
		goto aB
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6 + 37200
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, a6+76502, b+96)
	a = m.M
	c = 520
	goto a
az:
	a2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto aA
	}
	u = 519
	v = h
	goto g
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
aC:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	H = m.Env.PyObject_VectorcallMethod(m, c1, b+176, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if H == 0 {
		c = 520
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
ab:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, be, c5)
	a = m.M
	if c6 != 0 {
		goto aD
	}
	c = 521
	goto a
H:
	bf = Fn11701(m, S)
	a = m.M
	if bf != 0 {
		i = bf
		goto o
	}
	c = 521
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ac:
	da = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	f = da
	goto ad
af:
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA + 57332
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, bA+76502, b+48)
	a = m.M
	W = 521
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		c = W
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = W
	goto a
ae:
	V = 521
	if 1073741823 < I {
		c = V
		goto a
	}
	bz = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = V
	goto a
ag:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	A = T
	t = U
	bn = b + 176
	bo = 3
	goto ah
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		w = bw
		goto i
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	w = by
	goto i
}
func Fn12308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cj, b, ck, Z, aa, au, cl, cm, s, K, cn, co, cp, L, av int32
	var c, o, aw, ax, cq, cr, t, ay, az, N, cs, ct, cu, aA, aB, cv int32
	var aC, cw, aD, cx, cy, p, aE, aF, aG, aH, aI, aJ, cz, aK, cA, aL int32
	var cB, cC, i, cD, cE, cF, cG, aM, aN, aO, aP, cH, aQ, cI, aR, cJ int32
	var cK, cL, cM, aS, u, cN, ab, v, cO, aT, ac, aU, ad, aV, cP, w int32
	var l, n, cQ, aW, cR, aX, cS, cT, j, aY, aZ, cU, cV, O, a0, ae int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, F, bc, cW, e, cX int32
	var x, cY, k, cZ, c0, c1, G, af, ag, bd, be, ah, ai, bf, aj, c2 int32
	var ak, bg, c3, bh, al, bi, am, an, bj, bk, ao, bl, c4, g, P, c5 int32
	var c6, bm, bn, bo, bp, bq, c7, c8, c9, da, db, dc, dd, br, h, bs int32
	var de, bt, df, bu, dg, dh, d, bv, f, bw, bx, by, di, dj, dk, bz int32
	var dl, dm, dn, ap, do, dp, dq, dr, bA, ds, bB, dt, du, y, dv, dw int32
	var dx, bC, bD, dy, dz, Q, bE, bF, bG, bH, bI, bJ, aq, bK, bL, bM int32
	var bN, dA, bO, bP, dB, bQ, bR, bS, q, z, A, B, R, D, bT, bU int32
	var dC, dD, dE, dF, dG, dH, ar, bV, bW, bX, bY, as, H, bZ, S, b0 int32
	var b1, b2, b3, b4, b5, r, b6, T, U, b7, b8, E, V, b9, ca, W int32
	var cb, cc, cd, X, I, ce, cf, C, Y, cg, ch, ci, J int32
	var dI int64
	_, _ = cp, cu
	at = 0
	cj = m.G0
	b = cj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	ck = m.G1
	dI = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == at {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto d
	}
	if Z == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 53592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 122975
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+122397, b)
	a = m.M
d:
	ci = m.G1
	Fn12236(m, ci+53555, 279, ci+825)
	a = m.M
	J = 0
g:
	m.G0 = b + 112
	return J
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		J = C
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		J = C
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		J = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = C
	goto g
i:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		C = I
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		C = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = I
	goto h
j:
	if t == 0 {
		C = X
		goto h
	}
	I = X
	goto i
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	cd = m.G1
	Fn12236(m, cd+53555, E, cd+825)
	a = m.M
	X = 0
	goto j
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		E = U
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		E = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = U
	goto e
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b6 == 0 {
		E = r
		goto e
	}
	T = b6
	U = r
	goto x
R:
	cv = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[154])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aD == 0 {
		goto S
	}
	cx = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	p = cx
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto U
	}
	E = 281
	goto e
V:
	if s == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483647), ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if t != 0 {
		goto R
	}
	r = 280
	goto b
v:
	if l2 != 1 {
		goto Q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	c = L
	goto m
w:
	cl = m.G1
	cm = Fn12277(m, l3, l1+l2<<2, b+64, b+60, l2, Z, cl+53592)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cm < 0 {
		goto V
	}
	if l2 != 0 {
		c = s
		goto m
	}
	if s != 0 {
		c = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 53592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 122975
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, K+122397, b+32)
	a = m.M
	goto d
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto w
S:
	cy = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	p = cy
	goto T
U:
	aE = Fn12309(m, t, p)
	a = m.M
	if !(0 <= aE) {
		T = p
		U = 281
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if aE == 0 {
		goto Z
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		I = aH
		goto i
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	I = aJ
	goto i
Z:
	cz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[156])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aL == 0 {
		goto aa
	}
	cB = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	i = cB
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if i != 0 {
		goto ac
	}
	E = 283
	goto e
aa:
	cC = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	i = cC
	goto ab
ac:
	cD = m.G31
	if i == cD {
		goto A
	}
	cE = m.G30
	if i == cE {
		goto A
	}
	cF = m.G5
	if i != cF {
		goto ad
	}
A:
	cG = m.G31
	aN = base.B2i32(i == cG)
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aN != 0 {
		goto f
	}
	cH = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[156])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aR == 0 {
		goto af
	}
	cJ = m.G31
	cK = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, cJ)
	a = m.M
	aS = cK
ag:
	if 0 <= aS {
		goto ah
	}
	r = 284
	goto b
ad:
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aM {
		aN = aM
		goto ae
	}
	r = 283
	goto b
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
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
	if l == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if n == 0 {
		r = H
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		r = H
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		r = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = H
	goto b
D:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = as
	*(*int32)(unsafe.Add(a, uint32(bY))) = as
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	H = bX
	goto C
c:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	Fn12222(m, q)
	a = m.M
	Fn12222(m, q)
	a = m.M
	Fn12222(m, A)
	a = m.M
	Fn12222(m, B)
	a = m.M
	Fn12315(m, R, b+84, b+80, b+76)
	a = m.M
	Fn12311(m, R, b+96, b+92, b+88)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto E
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12314(m, R, dC, dD, dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12312(m, R, dF, dG, dH)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bV = b + 80
	bW = b + 76
	bX = z
	bY = b + 84
	goto D
f:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		X = bQ
		goto j
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	X = bS
	goto j
af:
	cL = m.G31
	cM = m.Env.PyObject_SetAttr(m, c, aQ, cL)
	a = m.M
	aS = cM
	goto ag
ah:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ab = cN
ai:
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	if v == 0 {
		goto aj
	}
	cO = m.G5
	if v != cO {
		goto ak
	}
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aT != 0 {
		ab = aT
		goto ai
	}
	ac = 0
	w = ac
	l = ac
	n = ac
al:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[157])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aX == 0 {
		goto am
	}
	cS = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	j = cS
an:
	if j == 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
ao:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	O = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto p
	}
	ae = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a2 = ae
aq:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if O == 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if l == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if n == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
as:
	cP = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	l = ad
	n = cP
	goto al
am:
	cT = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	j = cT
	goto an
F:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	bc = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if bc == F {
		e = F
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e = cW
at:
	cX = m.G74
	x = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = m.G75
	if e == x {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(cY)))
	if e == k {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if -1 < c0 {
		goto H
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if c1&64 == 0 {
		goto H
	}
	if x == 0 {
		goto au
	}
	G = 1
	if e == x {
		g = G
		goto a
	}
	if e == k {
		g = G
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if af != 0 {
		goto av
	}
	ag = e
aw:
	if ag == 0 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bd != x {
		ag = bd
		goto aw
	}
	g = G
a:
	P = g
t:
	bm = P
ay:
	if bm == 0 {
		goto az
	}
s:
	bn = m.G1
	Fn12236(m, bn+53555, 286, bn+825)
	a = m.M
	bo = b + 108
	bp = b + 100
	bq = b + 104
	Fn12311(m, u, bo, bp, bq)
	a = m.M
	c7 = m.Env.PyThreadState_Get(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12312(m, c7, c8, c9, da)
	a = m.M
	bV = bp
	bW = bq
	bX = 288
	bY = bo
	goto D
ap:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1
	goto aq
az:
	db = m.G70
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn12313(m, u, dc)
	a = m.M
	if dd != 0 {
		goto aA
	}
	H = 286
	goto C
H:
	c5 = m.Env.PyErr_GivenExceptionMatches(m, e, x)
	a = m.M
	if c5 != 0 {
		goto s
	}
	c6 = m.Env.PyErr_GivenExceptionMatches(m, e, k)
	a = m.M
	bm = c6
	goto ay
au:
	bh = 1
	if e == k {
		g = bh
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if al == 0 {
		goto aB
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 1 <= bi {
		goto aC
	}
	P = 0
	goto t
ax:
	c2 = m.G14
	if x == c2 {
		g = G
		goto a
	}
	ak = e
aD:
	if ak == 0 {
		goto aE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bg != k {
		ak = bg
		goto aD
	}
	g = G
	goto a
av:
	be = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if !(1 <= be) {
		P = 0
		goto t
	}
	ah = af + 16
	ai = be + -1
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = base.B2i32(bf == x) | base.B2i32(bf == k)
	if aj != 0 {
		g = aj
		goto a
	}
	if ai != 0 {
		ah = ah + 4
		ai = ai + -1
		goto aF
	}
	g = aj
	goto a
aE:
	c3 = m.G14
	P = base.B2i32(k == c3)
	goto t
aB:
	ao = e
aG:
	if ao == 0 {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	if bl != k {
		ao = bl
		goto aG
	}
	g = bh
	goto a
aC:
	am = al + 16
	an = bi + -1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	bk = base.B2i32(bj == k)
	if bj == k {
		g = bk
		goto a
	}
	if an != 0 {
		am = am + 4
		an = an + -1
		goto aI
	}
	g = bk
	goto a
aH:
	c4 = m.G14
	g = base.B2i32(k == c4)
	goto a
aA:
	br = m.G1
	Fn12236(m, br+53555, 286, br+825)
	a = m.M
	Fn12311(m, u, b+104, b+100, b+108)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aJ:
	de = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[159])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bu == 0 {
		goto aK
	}
	dg = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	d = dg
aL:
	if d == 0 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aM:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aN
	}
	bw = 0
	q = d
	z = 291
	A = bw
	B = bw
	goto c
aK:
	dh = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	d = dh
	goto aL
aO:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12222(m, dA)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12222(m, dB)
	a = m.M
	Fn12314(m, u, l, w, n)
	a = m.M
	goto f
u:
	aq = 0
	q = aq
	z = 290
	A = aq
	B = aq
	goto c
aN:
	bx = 0
	by = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[160])))
	dj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[161])))
	dk = m.Env.PyDict_SetItem(m, f, di, dj)
	a = m.M
	if !(bx <= dk) {
		q = d
		z = 291
		A = f
		B = bx
		goto c
	}
	bz = 0
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[162])))
	dn = m.Env.PyDict_SetItem(m, f, dm, h)
	a = m.M
	if !(bz <= dn) {
		q = d
		z = 291
		A = f
		B = bz
		goto c
	}
	ap = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[163])))
	dq = m.Env.PyDict_SetItem(m, f, dp, c)
	a = m.M
	if !(ap <= dq) {
		q = d
		z = 291
		A = f
		B = ap
		goto c
	}
	dr = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[157])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bB == 0 {
		goto aP
	}
	dt = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	y = dt
aQ:
	if y != 0 {
		goto aR
	}
	q = d
	z = 294
	A = f
	B = ap
	goto c
aP:
	du = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	y = du
	goto aQ
aR:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[164])))
	dx = m.Env.PyDict_SetItem(m, f, dw, y)
	a = m.M
	if !(0 <= dx) {
		q = d
		z = 291
		A = f
		B = y
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if Q != 0 {
		goto aO
	}
	goto u
	goto u
}
func Fn13541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aa, cu, J, aA, ab, aB, ac, aC, ad, aD, ae, aE, af, cv int32
	var cw, ag, aF, ah, aG, ai, aH, aj, aI, K, cx, cy, cz, ak, cA, cB int32
	var aJ, aK, al, aL, am, cC, aM, aN, an, u, v, cD, cE, cF, cG, aO int32
	var aP, aQ, cH, cI, cJ, ao, cK, ap, cL, z, aR, aS, cM, cN, cO, aT int32
	var i, cP, aU, cQ, aV, cR, cS, f, aW, aX, aY, cT, aZ, cU, a0, cV int32
	var cW, g, cX, cY, aq, ar, a1, a2, a3, a4, a5, j, h, a6, cZ, c0 int32
	var r, a7, c, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, c1, c2, bi int32
	var bj, L, bk, c3, bl, as, bm, bn, A, c4, c5, c6, c7, bo, bp, c8 int32
	var c9, da, N, bq, at, br, bs, au, bt, B, C, bu, bv, d, bw, bx int32
	var db, av, l, D, dc, dd, by, bz, bA, bB, bC, k, e, de, df, dg int32
	var n, dh, di, aw, ax, bD, bE, bF, bG, E, bH, ay, bI, F, bJ, bK int32
	var bL, bM, bN, dj, bO, bP, G, bQ, bR, o, p, q, bS, bT, O, az int32
	var bU, w, bV, bW, bX, bY, bZ, b0, dk, b1, b2, dl, dm, dn, x, y int32
	var P, Q, b3, b4, s, b5, b6, b7, b8, b9, ca, t, R, cb, cc, S int32
	var cd, ce, T, cf, cg, U, ch, ci, H, V, do, dp, dq, W, cj, ck int32
	var X, cl, cm, Y, cn, co, Z, cp, cq, cr, I int32
	var cs, dr, ds int64
	_, _, _, _, _ = cz, c7, da, dn, dq
	ct = m.G0
	b = ct - 160
	m.G0 = b
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	aa = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	dr = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	if l3 == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto w
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 30144
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+122397, b+48)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cr = m.G1
	Fn13446(m, cr+54879, 225, cr+2762)
	a = m.M
	I = 0
f:
	m.G0 = b + 160
	return I
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 54915
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30144
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, V+122397, b+80)
	a = m.M
	goto d
V:
	H = v + 2
	goto a
W:
	H = v + 3
	goto a
g:
	aQ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[169])))
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ap, cL)
	a = m.M
	if z == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		i = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	i = z
A:
	cP = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[171])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aV == 0 {
		goto Y
	}
	cR = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	f = cR
Z:
	if f != 0 {
		goto aa
	}
	aW = 0
	o = i
	p = aW
	q = aW
b:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		x = p
		y = q
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		x = p
		y = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = p
	y = q
h:
	if y == 0 {
		s = x
		goto p
	}
	P = x
	Q = y
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		s = P
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		s = P
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	s = P
p:
	if s == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	b7 = m.G1
	Fn13446(m, b7+54879, 226, b7+2762)
	a = m.M
B:
	t = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U == 0 {
		I = t
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		I = t
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		I = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = t
	goto f
C:
	aJ = 0
	aK = (aJ - l2) & 3
	if aK == aJ {
		an = l2
		goto ac
	}
	al = b + 112 + l2<<2
	aL = aK
	am = l2
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if cC == 0 {
		H = am
		goto a
	}
	aM = am + 1
	aN = aL + -1
	if aN != 0 {
		al = al + 4
		aL = aN
		am = aM
		goto ad
	}
	an = aM
ac:
	if uint32(l2+-1) < 3 {
		goto g
	}
	u = b + 112 + an<<2
	v = an
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD == 0 {
		H = v
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cE != 0 {
		goto af
	}
	H = v + 1
	goto a
S:
	ak = 0
	cA = m.G1
	cB = Fn13492(m, l3, aA, b+128, ak, b+112, l2, J, cA+54915, ak)
	a = m.M
	if cB < ak {
		goto d
	}
	goto C
w:
	if l2 != 4 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto g
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	af = 0
	cv = m.G1
	cw = Fn13492(m, l3, aA, b+128, af, b+112, l2, J, cv+54915, af)
	a = m.M
	if cw < af {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto C
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	goto x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	goto y
T:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	goto z
af:
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cF == 0 {
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cG == 0 {
		goto W
	}
	aO = 4
	aP = v + aO
	if aP != aO {
		u = u + 16
		v = aP
		goto ae
	}
	goto g
c:
	ca = m.G1
	Fn13446(m, ca+54879, 226, ca+2762)
	a = m.M
	goto B
X:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ao
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aS, cN)
	a = m.M
	if cO == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aT = Fn13448(m, ap)
	a = m.M
	if aT == 0 {
		goto c
	}
	i = aT
	goto A
Y:
	cS = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	f = cS
	goto Z
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
D:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	b0 = 0
	dk = Fn13510(m)
	a = m.M
	if dk != 0 {
		x = b0
		y = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	b1 = m.G1
	if l != 0 {
		goto ap
	}
	b2 = 30144
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + b2
	dl = m.G25
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, b1+59132, b+32)
	a = m.M
	x = b0
	y = l
	goto h
j:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		t = w
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		t = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = w
	goto r
F:
	if 1073741823 < az {
		w = O
		goto j
	}
	bU = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		w = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = O
	goto j
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cT = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[172])))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a0 == 0 {
		goto ar
	}
	cV = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ao, aZ)
	a = m.M
	g = cV
as:
	if g != 0 {
		goto at
	}
	P = 0
	Q = f
	goto ab
ar:
	cW = m.Env.PyObject_GetAttr(m, ao, aZ)
	a = m.M
	g = cW
	goto as
at:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cY = m.G43
	if cX == cY {
		goto au
	}
	a5 = b + 128 | 4
	j = f
	h = 0
	a6 = -2147483644
av:
	cZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[173])))
	if r == 0 {
		goto aw
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
ax:
	c = m.Env.PyObject_Vectorcall(m, j, a5, a6, r)
	a = m.M
	if h == 0 {
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if c != 0 {
		goto ay
	}
	bg = m.G1
	Fn13446(m, bg+54879, 226, bg+2762)
	a = m.M
	goto B
au:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	a5 = b + 128
	j = aq
	h = ar
	a6 = 5
	goto av
aw:
	G = 0
	if h == G {
		o = g
		p = G
		q = j
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		o = g
		p = G
		q = j
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		o = g
		p = G
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = g
	p = G
	q = j
	goto b
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = m.G21
	if bh == c1 {
		goto aB
	}
	c2 = m.G20
	if bh != c2 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi != 2 {
		A = bi
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		bl = bj
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = c3
aD:
	as = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	if bm <= 1073741823 {
		bs = bm
		au = as
		bt = L
		goto M
	}
	B = as
	C = L
N:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		k = B
		e = C
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		bA = B
		bB = c
		bC = C
		goto O
	}
	k = B
	e = C
k:
	de = m.G5
	if k == de {
		goto aE
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[174])))
	n = Fn13436(m, dg)
	a = m.M
	if n == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	di = m.G43
	if dh == di {
		goto aF
	}
	E = n
	bH = b + 132
	ay = 0
	bI = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	F = Fn13443(m, E, bH, bI, 0)
	a = m.M
	Fn13425(m, ay)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if F == 0 {
		goto l
	}
	Fn13514(m, F, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	bN = m.G1
	Fn13446(m, bN+54879, 228, bN+2762)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	O = 0
	az = dj
	goto F
O:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	k = bA
	e = bC
	goto k
aC:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(db)+112))
	l = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto aH
	}
	bX = 0
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(au))) = bs + 1
	B = au
	C = bt
	goto N
aI:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= br {
		B = at
		C = N
		goto N
	}
	bs = br
	au = at
	bt = N
	goto M
L:
	if A < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c4 = m.G1
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+122481, b)
	a = m.M
	goto i
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn == 2 {
		goto aI
	}
	A = bn
	goto L
aK:
	if A < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bo = m.G1
	if A != 0 {
		goto aL
	}
	bp = 30144
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bo+59132, b+16)
	a = m.M
	goto i
aL:
	bp = 122975
	goto aM
aH:
	D = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if D == 0 {
		bX = 1
		goto D
	}
	dc = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dd = Fn13509(m, dc)
	a = m.M
	if dd < 0 {
		o = d
		p = D
		q = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		k = D
		e = l
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		k = D
		e = l
		goto k
	}
	bA = D
	bB = d
	bC = l
	goto O
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto aN
	}
	w = e
	goto j
aF:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bD + 1
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE + 1
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	E = aw
	bH = b + 128
	ay = ax
	bI = 2
	goto aG
aN:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	O = e
	az = bP
	goto F
ap:
	b2 = 122975
	goto aq
}
