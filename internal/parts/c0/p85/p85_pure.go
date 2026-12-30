//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p84"
	"unsafe"
)

func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 43804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 24710
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+98279, b+16)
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
	Fn393(m, ct+43785, 1701, ct+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 43804
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 24710
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, W+98279, b+48)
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
	Fn393(m, cg+43785, h, cg+1936)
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
	cC = Fn529(m, l3, az, b+80, ae, b+72, l2, P, cB+43804, ae)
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
	cx = Fn529(m, l3, az, b+80, ab, b+72, l2, P, cw+43804, ab)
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
	bX = Fn404(m, K, bV, bW)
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
	Fn393(m, bQ+43785, 1703, bQ+1936)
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
	c = Fn399(m, o, q, 0)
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
	aV = Fn680(m, r, c)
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
	dz = m.Env.PyErr_Format(m, dy, dw+67404, b)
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
	c3 = Fn426(m, e, c, 0)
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
	bq = Fn415(m, al)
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
	bB = Fn404(m, I, bz, bA)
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
	bN = Fn415(m, ao)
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
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 43916
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	as = z + 5792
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
	ck = m.Env.PyErr_Format(m, cj, z+98279, b)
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
	Fn393(m, b4+43897, 2661, b4+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 43916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 24710
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, S+98279, b+32)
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
	Fn393(m, bO+43897, j, bO+1936)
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
	b7 = Fn529(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, b6+43916, aa)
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
	as = z + 6863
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
	ay = Fn415(m, af)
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
	N = Fn715(m, q, u)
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
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cZ, b, aF, c0, ai, a8, aG, a9, aH, ba, aI, bb, aJ, bc, aK, c1 int32
	var c2, aL, bd, aM, be, aN, bf, aO, bg, aj, c3, c4, c5, aP, c6, c7 int32
	var bh, bi, aQ, bj, aR, c8, bk, bl, aS, y, z, c9, da, db, dc, bm int32
	var bn, e, d, bo, h, bp, dd, bq, de, br, df, dg, l, bs, bt, bu int32
	var A, bv, g, bw, bx, by, bz, bA, dh, di, bB, dj, dk, B, ak, bC int32
	var bD, bE, bF, dl, dm, bG, dn, bH, do, bI, dp, dq, p, n, bJ, bK int32
	var bL, bM, aT, dr, bN, bO, N, ds, al, bP, bQ, bR, bS, bT, bU, bV int32
	var c, dt, bW, du, bX, dv, dw, j, O, P, aU, bY, bZ, C, f, b0 int32
	var b1, b2, b3, b4, b5, dx, dy, b6, dz, dA, D, b7, am, b8, b9, ca int32
	var cb, dB, dC, cc, dD, cd, dE, ce, dF, dG, q, k, cf, cg, ch, aV int32
	var aW, aX, dH, ci, aY, cj, Q, dI, an, ck, cl, cm, cn, co, cp, cq int32
	var i, ao, cr, cs, E, F, G, H, ct, aZ, a0, a1, ap, aq, ar, as int32
	var at, dJ, dK, dL, dM, dN, R, S, T, U, V, a2, a3, au, a4, a5 int32
	var a6, cu, cv, r, s, t, u, v, cw, cx, I, J, K, L, W, X int32
	var Y, Z, cy, cz, aa, ab, av, cA, a7, ac, ad, ae, af, cB, cC, w int32
	var o, x, cD, cE, cF, cG, aw, cH, cI, ax, cJ, cK, ay, cL, cM, az int32
	var cN, cO, ag, aA, dO, dP, dQ, aB, cP, cQ, aC, cR, cS, aD, cT, cU int32
	var aE, cV, cW, cX, ah int32
	var cY, dR, dS int64
	_, _, _ = c5, dN, dQ
	cZ = m.G0
	b = cZ - 128
	m.G0 = b
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	aF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	dR = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dS
	if l3 == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto e
	}
	if ai == 0 {
		goto w
	}
	a8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 48246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 24710
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aj+98279, b+16)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	cX = m.G1
	Fn393(m, cX+48227, 3432, cX+1936)
	a = m.M
	ah = 0
g:
	m.G0 = b + 128
	return ah
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cQ
	if cQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA + 48246
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA + 24710
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aA+98279, b+48)
	a = m.M
	goto e
aa:
	ag = z + 2
	goto c
ab:
	ag = z + 3
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ad:
	dd = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if br == 0 {
		goto ae
	}
	df = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	l = df
af:
	if l != 0 {
		goto ag
	}
	bs = m.G1
	Fn393(m, bs+48227, 3433, bs+1936)
	a = m.M
	w = e
	o = 0
	x = d
i:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto B
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		ah = o
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cN {
		ah = o
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cO
	if cO != 0 {
		ah = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ah = o
	goto g
C:
	bh = 0
	bi = (bh - l2) & 3
	if bi == bh {
		aS = l2
		goto ah
	}
	aQ = b + 112 + l2<<2
	bj = bi
	aR = l2
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c8 == 0 {
		ag = aR
		goto c
	}
	bk = aR + 1
	bl = bj + -1
	if bl != 0 {
		aQ = aQ + 4
		bj = bl
		aR = bk
		goto ai
	}
	aS = bk
ah:
	if uint32(l2+-1) < 3 {
		goto h
	}
	y = b + 112 + aS<<2
	z = aS
aj:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c9 == 0 {
		ag = z
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if da != 0 {
		goto ak
	}
	ag = z + 1
	goto c
X:
	aP = 0
	c6 = m.G1
	c7 = Fn529(m, l3, a8, b+80, aP, b+112, l2, ai, c6+48246, aP)
	a = m.M
	if c7 < aP {
		goto e
	}
	goto C
w:
	if l2 != 4 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < be {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = be + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bg + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	goto h
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = 0
	c1 = m.G1
	c2 = Fn529(m, l3, a8, b+80, aK, b+112, l2, ai, c1+48246, aK)
	a = m.M
	if c2 < aK {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto C
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	goto x
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	goto y
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a9 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	goto z
ak:
	db = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if db == 0 {
		goto aa
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dc == 0 {
		goto ab
	}
	bm = 4
	bn = z + bm
	if bn != bm {
		y = y + 16
		z = bn
		goto aj
	}
	goto h
ae:
	dg = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	l = dg
	goto af
ag:
	bt = 3433
	bu = m.Env.PyObject_Size(m, d)
	a = m.M
	if bu == -1 {
		goto D
	}
	A = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if A == 0 {
		goto D
	}
	bv = 0
	g = Fn631(m, l, A, bv)
	a = m.M
	if g != 0 {
		goto at
	}
	R = A
	S = bv
	T = l
	U = d
	V = bt
j:
	a2 = R
	a3 = S
	au = T
	a4 = 0
	a5 = U
	a6 = V
au:
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if a2 == 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		goto k
	}
	r = a2
	s = a3
	t = a4
	u = a5
	v = a6
l:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		I = s
		J = t
		K = u
		L = v
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		I = s
		J = t
		K = u
		L = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	L = v
k:
	if J == 0 {
		aa = I
		ab = K
		av = L
		goto t
	}
	W = I
	X = J
	Y = K
	Z = L
F:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		aa = W
		ab = Y
		av = Z
		goto t
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		aa = W
		ab = Y
		av = Z
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aa = W
	ab = Y
	av = Z
t:
	cA = m.G1
	Fn393(m, cA+48227, av, cA+1936)
	a = m.M
	a7 = 0
	if aa == a7 {
		w = e
		o = a7
		x = ab
		goto i
	}
	ac = aa
	ad = e
	ae = a7
	af = ab
G:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		w = ad
		o = ae
		x = af
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		w = ad
		o = ae
		x = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	w = ad
	o = ae
	x = af
	goto i
D:
	R = 0
	S = 0
	T = l
	U = d
	V = bt
	goto j
at:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	bA = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[22])))
	bB = Fn407(m, g, di)
	a = m.M
	if bA <= bB {
		goto av
	}
	O = 3434
	P = d
m:
	E = O
	F = g
	G = e
	H = P
d:
	ct = m.G1
	Fn393(m, ct+48227, E, ct+1936)
	a = m.M
	ac = F
	ad = G
	ae = bA
	af = H
	goto G
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	dK = m.G1
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+67404, b)
	a = m.M
	if aq == 0 {
		I = ap
		J = ar
		K = as
		L = at
		goto k
	}
	a2 = 0
	a3 = ap
	au = aq
	a4 = ar
	a5 = as
	a6 = at
	goto au
J:
	a1 = bM
	ap = g
	aq = bL
	ar = n
	as = d
	at = 3437
	goto u
v:
	W = g
	X = aZ
	Y = d
	Z = a0
	goto F
aw:
	aU = 3438
	bY = 0
	bZ = m.Env.PyObject_Size(m, e)
	a = m.M
	if bZ != -1 {
		goto ax
	}
	r = j
	s = g
	t = bY
	u = c
	v = aU
	goto l
av:
	if bB == 0 {
		goto ay
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[7])))
	B = m.Env.PyNumber_Multiply(m, dk, g)
	a = m.M
	if B != 0 {
		goto az
	}
	O = 3435
	P = d
	goto m
a:
	dt = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bX == 0 {
		goto aA
	}
	dv = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, h, bW)
	a = m.M
	j = dv
aB:
	if j != 0 {
		goto aw
	}
	O = 3438
	P = c
	goto m
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = bV
	goto a
ay:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[22])))
	bG = Fn405(m, g, dm)
	a = m.M
	if 0 <= bG {
		goto aC
	}
	O = 3436
	P = d
	goto m
az:
	ak = Fn595(m, B, d, 0)
	a = m.M
	if ak == 0 {
		aZ = B
		a0 = 3435
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		c = ak
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF == 0 {
		bV = ak
		goto K
	}
	c = ak
	goto a
aC:
	if bG == 0 {
		c = d
		goto a
	}
	dn = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bI == 0 {
		goto aD
	}
	dp = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, h, bH)
	a = m.M
	p = dp
aE:
	if p != 0 {
		goto aF
	}
	O = 3437
	P = d
	goto m
aD:
	dq = m.Env.PyObject_GetAttr(m, h, bH)
	a = m.M
	p = dq
	goto aE
aF:
	n = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if n == 0 {
		r = p
		s = g
		t = 0
		u = d
		v = 3437
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bM)+56))
	if aT == bL {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if dr == 0 {
		goto J
	}
	bN = 3437
	bO = m.G5
	N = m.Env.PySlice_New(m, n, bO, bO)
	a = m.M
	if N == 0 {
		aZ = n
		a0 = bN
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	al = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if al == 0 {
		aZ = n
		a0 = bN
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		c = al
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		c = al
		goto a
	}
	bV = al
	goto K
aA:
	dw = m.Env.PyObject_GetAttr(m, h, bW)
	a = m.M
	j = dw
	goto aB
ax:
	C = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	if C == 0 {
		r = j
		s = g
		t = bY
		u = c
		v = aU
		goto l
	}
	f = Fn631(m, j, C, 0)
	a = m.M
	if f == 0 {
		r = j
		s = g
		t = C
		u = c
		v = aU
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[22])))
	b6 = Fn407(m, f, dy)
	a = m.M
	if !(0 <= b6) {
		E = 3439
		F = f
		G = e
		H = c
		goto d
	}
	if b6 == 0 {
		goto aG
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[7])))
	D = m.Env.PyNumber_Multiply(m, dA, f)
	a = m.M
	if D != 0 {
		goto aH
	}
	E = 3440
	F = f
	G = e
	H = c
	goto d
b:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao != 0 {
		goto aI
	}
	E = 3443
	F = f
	G = i
	H = c
	goto d
S:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = cq
	goto b
aG:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[22])))
	cc = Fn405(m, f, dC)
	a = m.M
	if 0 <= cc {
		goto aJ
	}
	E = 3441
	F = f
	G = e
	H = c
	goto d
aH:
	b7 = 0
	am = Fn595(m, D, e, b7)
	a = m.M
	if am == 0 {
		R = b7
		S = f
		T = D
		U = c
		V = 3440
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto T
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		i = am
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb == 0 {
		cq = am
		goto S
	}
	i = am
	goto b
aJ:
	if cc == 0 {
		i = e
		goto b
	}
	dD = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if ce == 0 {
		goto aK
	}
	dF = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, h, cd)
	a = m.M
	q = dF
aL:
	if q != 0 {
		goto aM
	}
	E = 3442
	F = f
	G = e
	H = c
	goto d
aK:
	dG = m.Env.PyObject_GetAttr(m, h, cd)
	a = m.M
	q = dG
	goto aL
aM:
	k = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if k == 0 {
		W = f
		X = q
		Y = c
		Z = 3442
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	ch = 3442
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if aX == aV {
		a1 = aW
		ap = f
		aq = k
		ar = aV
		as = c
		at = ch
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if dH == 0 {
		a1 = aW
		ap = f
		aq = k
		ar = aV
		as = c
		at = ch
		goto u
	}
	ci = 3442
	aY = 0
	cj = m.G5
	Q = m.Env.PySlice_New(m, k, cj, cj)
	a = m.M
	if Q == aY {
		R = aY
		S = f
		T = k
		U = c
		V = ci
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	an = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if an == 0 {
		R = aY
		S = f
		T = k
		U = c
		V = ci
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		i = an
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		i = an
		goto b
	}
	cq = an
	goto S
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = c
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = i
	ac = f
	ad = i
	ae = ao
	af = c
	goto G
}
func Fn1131(m *base.Module, l0 int32) int32 {
	a := m.M
	var ct, h, cu, aI, cv, cw, cx, aJ, aK, J, K, aL, aM, aN, aO, aP int32
	var aQ, ab, cy, cz, cA, cB, ac, aR, ad, aS, cC, aT, ae, cD, af, cE int32
	var aU, ag, aV, aW, ah, aX, aY, ai, L, aj, ak, aZ, cF, a0, a1, N int32
	var cG, O, cH, a2, e, f, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, al, dq, dr, ds, dt, am, du, dv, a3, dw, dx, P, dy, Q int32
	var a4, a5, a6, j, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dz, an int32
	var C, v, dA, bh, ao, bi, bj, w, bk, bl, bm, bn, R, o, dB, bo int32
	var x, dC, dD, dE, bp, bq, br, bs, ap, dF, dG, dH, dI, y, bt, bu int32
	var dJ, dK, dL, bv, bw, p, D, z, bx, by, bz, bA, bB, bC, bD, c int32
	var b, dM, dN, dO, dP, dQ, E, F, dR, S, bE, dS, T, aq, G, ar int32
	var as, at, dT, dU, dV, dW, dX, bF, bG, au, bH, dY, U, bI, k, av int32
	var q, bJ, i, bK, bL, aw, bM, bN, bO, bP, bQ, bR, dZ, d0, bS, bT int32
	var bU, A, d, B, V, bV, bW, bX, bY, bZ, b0, d1, r, W, b1, b2 int32
	var d2, l, b3, d3, X, ax, H, ay, az, aA, d4, b4, b5, I, aB, d5 int32
	var aC, b6, b7, b8, s, d6, d7, b9, aD, aE, d8, n, Y, aF, Z, ca int32
	var cb, aG, t, cc, cd, ce, cf, cg, d9, ea, ch, eb, ci, cj, g, ec int32
	var ed, ck, u, ee, cl, cm, cn, co, cp, ef, aa, eg, cq, cr, eh, ei int32
	var cs, aH int32
	var ej, ek, el, em, en int64
	_, _, _ = cC, d0, ee
	ct = m.G0
	h = ct - 240
	m.G0 = h
	cu = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[23])))
	if aI == 0 {
		goto C
	}
	if aI != l0 {
		goto D
	}
	aH = 0
p:
	m.G0 = h + 240
	return aH
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ + 1
E:
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24]))) = J
	K = 0
	if J == K {
		p = K
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aL {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aL + 1
F:
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25]))) = aN
	if aN == 0 {
		p = K
		goto e
	}
	aO = m.G1
	aP = m.Env.PyImport_AddModuleRef(m, aO+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[26]))) = aP
	if aP == 0 {
		p = K
		goto e
	}
	aQ = 0
	ab = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	cA = m.Env.PyObject_SetAttrString(m, cy, ab+83040, cz)
	a = m.M
	if cA < aQ {
		p = aQ
		goto e
	}
	cB = m.G7
	ac = *(*int32)(unsafe.Add(a, uint32(cB)))
	if ac&-65536 == 51314688 {
		goto G
	}
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(h+aR))) = int32(uint32(ac) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+20))) = int32(uint32(ac)>>(uint(aR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h))) = 64424509443
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad + 74675
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad + 50801
	aS = h + 32
	cC = m.Env.PyOS_snprintf(m, aS, int32(200), ad+74492, h)
	a = m.M
	aT = 1
	ae = 0
	cD = m.Env.PyErr_WarnEx(m, ae, aS, aT)
	a = m.M
	if cD < ae {
		c = ae
		b = aT
		goto a
	}
G:
	af = 0
	cE = m.G1
	aU = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[27]))) = aU
	if aU == af {
		p = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+98896, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[28]))) = aW
	if aW == ag {
		p = ag
		goto e
	}
	ah = 0
	aX = m.G1
	aY = m.Env.PyUnicode_FromStringAndSize(m, aX+98896, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[29]))) = aY
	if aY == ah {
		c = ah
		b = 1
		goto a
	}
	ai = 0
	L = ai
	aj = ai
	ak = ai
H:
	aZ = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+229504+L))))
	a0 = cF & 31
	a1 = 0
	N = m.Env.PyUnicode_DecodeUTF8(m, aZ+229568+aj, a0, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	if N == a1 {
		O = N
		goto q
	}
	if uint32(ak) < 4 {
		O = N
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, h+32)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	O = cG
q:
	if O == 0 {
		goto I
	}
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(cH+780836+L+24))) = O
	a2 = ak + 1
	if a2 != 14 {
		L = L + 4
		aj = aj + a0
		ak = a2
		goto H
	}
	e = 0
	f = 1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[30])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		c = e
		b = f
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[31])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		c = e
		b = f
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		c = e
		b = f
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[33])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		c = e
		b = f
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		c = e
		b = f
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		c = e
		b = f
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		c = e
		b = f
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[37])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		c = e
		b = f
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[38])))
	c8 = m.Env.PyObject_Hash(m, c7)
	a = m.M
	if c8 == -1 {
		c = e
		b = f
		goto a
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[39])))
	db = m.Env.PyObject_Hash(m, da)
	a = m.M
	if db == -1 {
		c = e
		b = f
		goto a
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[40])))
	de = m.Env.PyObject_Hash(m, dd)
	a = m.M
	if de == -1 {
		c = e
		b = f
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[41])))
	dh = m.Env.PyObject_Hash(m, dg)
	a = m.M
	if dh == -1 {
		c = e
		b = f
		goto a
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[42])))
	dk = m.Env.PyObject_Hash(m, dj)
	a = m.M
	if dk == -1 {
		c = e
		b = f
		goto a
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	dn = m.Env.PyObject_Hash(m, dm)
	a = m.M
	if dn == -1 {
		c = e
		b = f
		goto a
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[44])))
	if dp == 0 {
		goto J
	}
	al = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	dr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[37])))
	ds = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	dt = m.Env.PyObject_SetAttr(m, dq, dr, ds)
	a = m.M
	if dt < 0 {
		goto f
	}
J:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto f
	}
	du = m.G1
	dv = m.Env.PyDict_GetItemString(m, am, du+74675)
	a = m.M
	if dv != 0 {
		goto K
	}
	a3 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	dx = m.Env.PyDict_SetItemString(m, am, a3+74675, dw)
	a = m.M
	if dx < 0 {
		goto f
	}
K:
	P = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	if a4 != 0 {
		goto L
	}
	a6 = a5
M:
	j = m.Env.PyImport_GetModule(m, a6)
	a = m.M
	if j == 0 {
		goto N
	}
	a7 = m.Env.PyObject_HasAttrWithError(m, j, Q)
	a = m.M
	if a7 != 0 {
		goto O
	}
	a8 = 6
P:
	if a7 == -1 {
		goto Q
	}
	a9 = a8
R:
	switch a9 {
	default:
		o = j
	case 1, 2, 3, 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	}
V:
	dB = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[34])))
	x = Fn1132(m, o, bo)
	a = m.M
	if x != 0 {
		goto W
	}
	D = o
	z = 0
r:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if z == 0 {
		goto f
	}
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		c = bz
		b = bz
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	bC = 1
	if bB != 0 {
		c = bC
		b = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	bD = 1
	c = bD
	b = bD
a:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	if dN == 0 {
		goto X
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[24])))
	if c^1|base.B2i32(dP == 0) != 0 {
		goto c
	}
	dQ = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[45])))
	if F == 0 {
		goto g
	}
	dR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[46])))
	if S < 1 {
		goto t
	}
	bE = S + -1
	dS = *(*int32)(unsafe.Add(a, uint32(F+bE<<3)+4))
	if dS < b {
		goto g
	}
	if S == 1 {
		goto t
	}
	T = 0
	aq = bE
Y:
	G = int32(uint32(aq-T)>>1) + T
	ar = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+4))
	if b < ar {
		as = T
		at = G
		goto Z
	}
	if b <= ar {
		au = G
		goto aa
	}
	as = G + 1
	at = aq
Z:
	if as < at {
		T = as
		aq = at
		goto Y
	}
	bF = G
	bG = ar
ab:
	au = bF + base.B2i32(bG < b)
aa:
	if S <= au {
		goto g
	}
	bH = F + au<<3
	dY = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dY != b {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		g = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	g = U
b:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[24])))
	ck = 0
	u = m.Env.PyFrame_New(m, E, g, ed, ck)
	a = m.M
	if u == ck {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ee = m.Env.PyTraceBack_Here(m, u)
	a = m.M
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto c
	}
	cp = u
ad:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c:
	ef = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[23])))
	if aa == 0 {
		goto d
	}
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[23]))) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[23])))
	if ei != 0 {
		goto ae
	}
	cs = -1
af:
	aH = cs
	goto p
D:
	cv = m.G1
	cw = m.G6
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+97728)
	a = m.M
	aH = -1
	goto p
e:
	c = p
	b = 1
	goto a
I:
	p = 0
	goto e
i:
	if R == 0 {
		goto f
	}
	o = R
	goto V
v:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	R = bn
	goto i
h:
	an = 0
	C = m.Env.PyFrozenDict_New(m, an)
	a = m.M
	if C == an {
		goto f
	}
	v = m.Env.PyList_New(m, int32(1))
	a = m.M
	if v == 0 {
		w = an
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = Q
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
ag:
	ao = m.Env.PyImport_ImportModuleLevelObject(m, a5, dy, C, v, int32(1))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		w = ao
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		w = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = ao
j:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		R = w
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		R = w
		goto i
	}
	bm = C
	bn = w
	goto v
N:
	bg = 1
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		c = bg
		b = bg
		goto a
	}
	goto h
L:
	a6 = a4
	goto M
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto h
T:
	ba = 1
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		c = ba
		b = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	bd = 1
	if bc != 0 {
		c = bd
		b = bd
		goto a
	}
	bm = j
	bn = 0
	goto v
O:
	a8 = 0
	goto P
Q:
	a9 = 5
	goto R
W:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	dE = m.Env.PyDict_SetItem(m, dD, bo, x)
	a = m.M
	if dE < 0 {
		D = o
		z = x
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ap = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	dG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	dI = m.Env.PyDict_SetItem(m, dF, dG, dH)
	a = m.M
	if !(0 <= dI) {
		c = 1
		b = 3
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto f
	}
	bt = 0
	bu = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[24])))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[39])))
	dL = m.Env.PyDict_SetItem(m, dJ, dK, y)
	a = m.M
	if dL < bt {
		D = y
		z = bt
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(E)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = av
	if k == av {
		goto ah
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ + 1
ai:
	i = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if i == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
y:
	bL = m.G1
	aw = m.Env.PyCode_NewEmpty(m, bL+2382, bL+74670, b)
	a = m.M
	if aw != 0 {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if i == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR == 0 {
		cp = i
		goto ad
	}
	goto c
t:
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bF = 0
	bG = dX
	goto ab
X:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT != 0 {
		goto d
	}
	dU = m.G1
	dV = m.G3
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+74670)
	a = m.M
	goto d
k:
	V = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = k
	if V == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	d1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[45])))
	if r != 0 {
		goto ak
	}
	W = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if W == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[45]))) = W
	*(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[46]))) = 274877906945
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	g = d
	goto b
ah:
	bS = 0
	bT = m.G1
	bU = m.Env.PyCode_NewEmpty(m, bT+2382, bT+74670, b)
	a = m.M
	if bU == bS {
		goto c
	}
	A = bS
	d = bU
	B = av
	goto k
aj:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dZ == i {
		A = i
		d = aw
		B = q
		goto k
	}
	d0 = m.Env.PyException_SetTraceback(m, k, i)
	a = m.M
	A = i
	d = aw
	B = q
	goto k
ak:
	d2 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[46])))
	if l < 1 {
		goto B
	}
	b3 = l + -1
	d3 = *(*int32)(unsafe.Add(a, uint32(r+b3<<3)+4))
	if d3 < b {
		s = l
		goto o
	}
	if l == 1 {
		goto B
	}
	X = 0
	ax = b3
al:
	H = int32(uint32(ax-X)>>1) + X
	ay = *(*int32)(unsafe.Add(a, uint32(r+H<<3)+4))
	if b < ay {
		az = X
		aA = H
		goto am
	}
	if b <= ay {
		I = H
		goto an
	}
	az = H + 1
	aA = ax
am:
	if az < aA {
		X = az
		ax = aA
		goto al
	}
	b4 = H
	b5 = ay
ao:
	I = b4 + base.B2i32(b5 < b)
an:
	if l <= I {
		s = I
		goto o
	}
	aB = r + I<<3
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if d5 != b {
		s = I
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		g = d
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8
	if b8 != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	g = d
	goto b
o:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[47])))
	if l != d7 {
		n = l
		Y = r
		goto aq
	}
	b9 = l + 64
	aD = m.Env.PyMem_Realloc(m, r, b9<<3)
	a = m.M
	if aD == 0 {
		g = d
		goto b
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47]))) = b9
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45]))) = aD
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[46])))
	n = d8
	Y = aD
aq:
	if n <= s {
		ch = n
		goto ar
	}
	aF = (n - s) & 3
	if aF == 0 {
		aG = n
		goto as
	}
	Z = n<<3 + Y + -8
	ca = aF
at:
	ej = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z+8))) = ej
	cb = ca + -1
	if cb != 0 {
		Z = Z + -8
		ca = cb
		goto at
	}
	aG = n - aF
as:
	if 4294967292 < uint32(s-n) {
		goto au
	}
	t = aG<<3 + Y + -32
	cc = aG
av:
	cd = t + 24
	ek = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ek
	ce = t + 16
	el = *(*int64)(unsafe.Add(a, uint32(ce)))
	cf = t + 8
	em = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(ce))) = em
	*(*int64)(unsafe.Add(a, uint32(cd))) = el
	en = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = en
	cg = cc + -4
	if s < cg {
		t = t + -32
		cc = cg
		goto av
	}
au:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
	ch = ea
ar:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[46]))) = ch + 1
	ci = Y + s<<3
	*(*int32)(unsafe.Add(a, uint32(ci))) = d
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = b
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	g = d
	goto b
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b4 = 0
	b5 = d4
	goto ao
ae:
	cs = 0
	goto af
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var df, b, aZ, aq, dg, ar, dh, Q, a0, a1, di, dj, dk, a2, v, a3 int32
	var a4, a5, a6, dl, as, dm, R, a7, a8, dn, do, dp, a9, o, dq, ba int32
	var dr, ds, dt, at, du, dv, au, av, bb, bc, bd, be, w, t, bf, bg int32
	var dw, dx, x, bh, bi, bj, bk, bl, bm, bn, bo, y, dy, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, aa, aw, dz, dA, dB, by, bz, dC, dD, g int32
	var bA, dE, dF, bB, bC, bD, bE, bF, ab, bG, bH, bI, bJ, dG, bK, dH int32
	var ac, ad, ax, ae, bL, af, c, S, bM, z, h, i, dI, dJ, bN, dK int32
	var ay, bO, az, bP, aA, bQ, aB, bR, bS, dL, dM, dN, bT, bU, bV, bW int32
	var bX, bY, d, bZ, b0, dO, dP, b1, b2, ag, b3, dQ, b4, aC, b5, b6 int32
	var T, dR, dS, dT, dU, b7, b8, b9, dV, dW, dX, ah, ca, aD, cb, cc int32
	var aE, cd, U, V, ce, cf, j, cg, ch, dY, aF, A, W, dZ, d0, ci int32
	var cj, ck, cl, cm, k, l, cn, co, cp, cq, cr, cs, d1, d2, d3, p int32
	var d4, d5, d6, d7, ct, cu, cv, cw, d8, cx, d9, cy, ea, cz, eb, ec int32
	var cA, q, cB, cC, cD, cE, ai, cF, cG, cH, cI, ed, cJ, cK, cL, ee int32
	var ef, cM, eg, eh, ei, aj, aG, cN, cO, cP, cQ, X, ej, cR, aH, aI int32
	var aJ, ek, el, aK, cS, em, en, eo, ep, eq, aL, er, es, et, cT, eu int32
	var ev, ew, ex, cU, ey, ez, u, eA, aM, eB, eC, K, cV, cW, r, n int32
	var cX, cY, cZ, eD, c0, c1, eE, eF, eG, s, B, C, D, E, c2, c3 int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, F, ak, L, al, am, G, c4 int32
	var c5, c6, c7, c8, c9, Y, Z, an, ao, ap, da, aW, aX, aY, N, O int32
	var P, db, dc, H, I, J, dd, de, e, f int32
	var eH, eI float64
	_, _, _, _, _ = dt, dU, dX, d3, eG
	df = m.G0
	b = df - 96
	m.G0 = b
	aZ = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	ar = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[49])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ar, dh)
	a = m.M
	if Q == 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		v = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
	v = Q
v:
	a3 = m.Env.PyObject_IsInstance(m, l1, v)
	a = m.M
	if a3 != -1 {
		goto X
	}
	bG = v
	bH = 0
	bI = 458
Y:
	bJ = 0
	s = bG
	B = bH
	C = bJ
	D = bI
	E = bJ
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aN = C
	aO = D
	aP = E
	aQ = B
Z:
	if aN == 0 {
		an = aO
		ao = aP
		ap = aQ
		goto i
	}
	aR = 0
	aS = aQ
	aT = aN
	aU = aO
	aV = aP
x:
	F = aR
	ak = aS
	L = aT
	al = aU
	am = aV
	G = 0
j:
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if F == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto l
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	an = al
	ao = am
	ap = ak
i:
	da = m.G1
	Fn1639(m, da+62441, an, da+787)
	a = m.M
	aW = 0
	aX = ao
	aY = ap
aa:
	if aY == 0 {
		H = b
		I = aW
		J = aX
		goto m
	}
	N = aW
	O = aX
	P = aY
n:
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		H = b
		I = N
		J = O
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		H = b
		I = N
		J = O
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = b
	I = N
	J = O
m:
	if J == 0 {
		e = H
		f = I
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		e = H
		f = I
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		e = H
		f = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = H
	f = I
a:
	m.G0 = e + 96
	return f
d:
	an = Y
	ao = 0
	ap = Z
	goto i
z:
	Y = 458
	Z = 0
	goto d
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ab
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a1, dj)
	a = m.M
	if dk == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	a2 = Fn1646(m, ar)
	a = m.M
	if a2 == 0 {
		goto z
	}
	v = a2
	goto v
o:
	Y = 459
	Z = 0
	goto d
A:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	eD = Fn1762(m)
	a = m.M
	if eD != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	c0 = m.G1
	if A != 0 {
		goto ad
	}
	c1 = 24710
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0 + c1
	eE = m.G25
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, c0+49421, b+48)
	a = m.M
ac:
	F = A
	ak = i
	L = c
	al = 469
	am = h
	G = 0
	goto j
C:
	aN = c
	aO = 470
	aP = k
	aQ = l
	goto Z
af:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y == ed {
		goto ag
	}
	cJ = m.G30
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		e = b
		f = cJ
		goto a
	}
	cL = m.G30
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	e = b
	f = cL
	goto a
D:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto E
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	F = cF
	ak = cD
	L = cC
	al = cE
	am = cB
	G = cG
	goto j
ah:
	cA = 459
	q = 0
	if t == q {
		F = q
		ak = q
		L = w
		al = cA
		am = q
		G = q
		goto j
	}
	cB = q
	cC = w
	cD = q
	cE = cA
	ai = t
	cF = q
	cG = q
	goto D
e:
	bM = 0
	z = af
	h = bM
	i = bM
ai:
	if S != 0 {
		goto aj
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dI != dJ {
		goto ak
	}
	if bN <= z {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(dK+z<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bO < 1073741824 {
		aA = ay
		bQ = bO
		goto F
	}
	aB = ay
G:
	d = aB
	bZ = z + 1
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G21
	if b0 == dO {
		goto am
	}
	dP = m.G20
	if b0 != dP {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b1 != 2 {
		T = b1
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		b4 = b2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3 + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = dQ
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b5 <= 1073741823 {
		cc = b5
		aE = aC
		cd = ag
		goto I
	}
	U = aC
	V = ag
J:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		k = U
		l = V
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf == 0 {
		ck = d
		cl = U
		cm = V
		goto K
	}
	k = U
	l = V
g:
	if i == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if cr != 0 {
		goto ap
	}
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + 62453
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, cs+63452, b)
	a = m.M
	goto C
L:
	if 1073741823 < ax {
		af = ac
		c = ad
		S = ae
		goto e
	}
	bL = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		af = ac
		c = ad
		S = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = ac
	c = ad
	S = ae
	goto e
aq:
	dG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+112))
	if bK != 0 {
		goto ar
	}
	s = g
	B = bF
	C = ab
	D = bE
	E = 0
	goto c
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if a3 == 0 {
		goto as
	}
	a6 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[48])))
	as = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[50])))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dl, as, dm)
	a = m.M
	if R == 0 {
		goto at
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		o = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
	o = R
N:
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if dq != 0 {
		goto au
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba + 23025
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ba+63452, b+64)
	a = m.M
	at = 0
	aR = at
	aS = at
	aT = o
	aU = 462
	aV = at
	goto x
as:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if dy&2 == 0 {
		goto af
	}
	bp = 467
	bq = 0
	br = m.Env.PyObject_Size(m, l1)
	a = m.M
	if br == -1 {
		Y = bp
		Z = bq
		goto d
	}
	bs = m.Env.PyObject_Size(m, l2)
	a = m.M
	if bs == -1 {
		an = bp
		ao = 0
		ap = bq
		goto i
	}
	if br == bs {
		goto av
	}
	bt = m.G30
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		e = b
		f = bt
		goto a
	}
	bv = m.G30
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	e = b
	f = bv
	goto a
at:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aw
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, a8, do)
	a = m.M
	if dp == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a9 = Fn1646(m, as)
	a = m.M
	if a9 == 0 {
		goto o
	}
	o = a9
	goto N
au:
	du = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G43
	if du == dv {
		goto ax
	}
	w = o
	t = 0
	bf = -2147483646
	bg = b + 80 | 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	dw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	dx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[51])))
	if x == 0 {
		goto ah
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
az:
	bi = m.Env.PyObject_Vectorcall(m, w, bg, bf, x)
	a = m.M
	if t == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	if bi == 0 {
		goto o
	}
	e = b
	f = bi
	goto a
ax:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bc {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bc + 1
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto Q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	w = au
	t = av
	bf = 3
	bg = b + 80
	goto ay
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bw = b + 84
	bx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[52])))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[53])))
	if aw != dz {
		goto aC
	}
	by = 24
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(aa+by)))
	if bz == 0 {
		goto R
	}
	dC = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, bw, -2147483646, 0)
	a = m.M
	g = dC
aE:
	if g != 0 {
		goto aF
	}
	Y = 469
	Z = 0
	goto d
R:
	dD = m.Env.PyObject_VectorcallDict(m, aa, bw, int32(-2147483646), int32(0))
	a = m.M
	g = dD
	goto aE
aC:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+85)))
	if dA&8 == 0 {
		goto R
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	by = dB
	goto aD
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = m.G20
	if bA == dE {
		goto aG
	}
	dF = m.G21
	if bA != dF {
		goto aH
	}
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB <= 1073741823 {
		goto aI
	}
	af = 0
	c = g
	S = 0
	goto e
aH:
	bE = 469
	bF = 0
	ab = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ab != 0 {
		goto aq
	}
	bG = g
	bH = bF
	bI = bE
	goto Y
aI:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	bD = 0
	ac = bD
	ad = g
	ax = bC
	ae = bD
	goto L
ar:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = -1
	ad = ab
	ax = dH
	ae = bK
	goto L
aJ:
	d8 = m.G30
	cx = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < cx {
		goto aK
	}
	d9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d9))) = cx + 1
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = m.G30
	if 1073741823 < cy {
		N = ea
		O = k
		P = l
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	eb = m.G30
	if cz != 0 {
		N = eb
		O = k
		P = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ec = m.G30
	N = ec
	O = k
	P = l
	goto n
f:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bV = m.G31
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		bY = bV
		goto aL
	}
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	bY = bX
aL:
	aW = bY
	aX = h
	aY = i
	goto aa
aj:
	bR = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bR != 0 {
		d = bR
		bZ = z
		goto al
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto f
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn1661(m, bS, dM)
	a = m.M
	if dN != 0 {
		goto aM
	}
	aR = 0
	aS = i
	aT = c
	aU = 469
	aV = h
	goto x
F:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
	aB = aA
	goto G
ak:
	if bN <= z {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16+z<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		aB = az
		goto G
	}
	aA = az
	bQ = bP
	goto F
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
K:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	k = cl
	l = cm
	goto g
an:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aN
	}
	s = d
	B = i
	C = c
	D = 469
	E = h
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(aE))) = cc + 1
	U = aE
	V = cd
	goto J
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ca {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca + 1
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= cb {
		U = aD
		V = ah
		goto J
	}
	cc = cb
	aE = aD
	cd = ah
	goto I
H:
	if T < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	dR = m.G1
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+98363, b+16)
	a = m.M
	s = d
	B = i
	C = c
	D = 469
	E = h
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 == 2 {
		goto aO
	}
	T = b6
	goto H
aQ:
	b7 = 469
	if T < 0 {
		s = d
		B = i
		C = c
		D = b7
		E = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	b8 = m.G1
	if T != 0 {
		goto aR
	}
	b9 = 24710
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dV = m.G25
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, b8+49421, b+32)
	a = m.M
	s = d
	B = i
	C = c
	D = b7
	E = h
	goto c
aR:
	b9 = 98896
	goto aS
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	A = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if A == 0 {
		cX = 0
		goto A
	}
	W = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if W == 0 {
		cX = 1
		goto A
	}
	dZ = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	d0 = Fn1761(m, dZ)
	a = m.M
	if !(0 <= d0) {
		cB = h
		cC = c
		cD = i
		cE = 469
		ai = W
		cF = A
		cG = j
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		k = W
		l = A
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		k = W
		l = A
		goto g
	}
	ck = j
	cl = W
	cm = A
	goto K
ap:
	p = Fn1827(m, cr, l, k)
	a = m.M
	if p == 0 {
		goto C
	}
	d4 = m.G31
	if p == d4 {
		goto U
	}
	d5 = m.G30
	if p == d5 {
		goto U
	}
	d6 = m.G5
	if p != d6 {
		goto aT
	}
U:
	d7 = m.G31
	cu = base.B2i32(p == d7)
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if cu != 0 {
		z = bZ
		h = k
		i = l
		goto ai
	}
	goto aJ
aT:
	ct = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aU
	}
	s = p
	B = l
	C = c
	D = 470
	E = k
	goto c
ag:
	ee = m.G35
	if y != ee {
		goto aV
	}
	eH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ef = m.G31
	if base.F64_eq(eI, eH) != 0 {
		u = ef
		goto b
	}
	cM = m.G30
	eg = *(*int32)(unsafe.Add(a, uint32(cM)))
	r = eg
	n = cM
h:
	if 1073741823 < r {
		e = b
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
	if r == 1073741823 {
		e = b
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	if r != 0 {
		e = b
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = b
	f = n
	goto a
s:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		e = b
		f = K
		goto a
	}
	cW = cV + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	r = cW
	n = K
	goto h
t:
	eC = m.G30
	K = eC
	goto s
u:
	eB = m.G31
	if aM == 0 {
		K = eB
		goto s
	}
	goto t
b:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	r = eA
	n = u
	goto h
aV:
	eh = m.G36
	if y != eh {
		goto aW
	}
	ei = m.G31
	if l1 == l2 {
		u = ei
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj != aG {
		goto aX
	}
	X = int32(uint32(aj) >> 3)
aY:
	ej = m.G31
	if X == 0 {
		K = ej
		goto s
	}
	if X == 1 {
		goto aZ
	}
	cR = X<<2 + 8
	aH = X
	aI = l1 + cR
	aJ = l2 + cR
a0:
	ek = *(*int32)(unsafe.Add(a, uint32(aI)))
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = ek - el
	if uint32(aH) < 2 {
		aM = aK
		goto u
	}
	cS = -4
	if aK == 0 {
		aH = aH + -1
		aI = aI + cS
		aJ = aJ + cS
		goto a0
	}
	aM = aK
	goto u
aZ:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aM = ey - ez
	goto u
aW:
	em = m.G17
	if y != em {
		goto a1
	}
	en = m.G31
	if l1 == l2 {
		u = en
		goto b
	}
	eo = m.G30
	ep = m.G31
	eq = m.Env.PyUnicode_Equal(m, l1, l2)
	a = m.M
	if eq != 0 {
		goto a2
	}
	aL = eo
a3:
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = er
	n = aL
	goto h
aX:
	cN = 3
	cO = aj & cN
	if cO != aG&cN {
		goto t
	}
	cP = 3
	cQ = int32(uint32(aj) >> (uint(cP) % 32))
	if base.B2i32(cQ-int32(uint32(aG)>>(uint(cP)%32)) != 0)&base.B2i32(cO != 1) != 0 {
		goto t
	}
	X = cQ
	goto aY
a1:
	es = m.G37
	if y != es {
		goto a4
	}
	et = m.G31
	if l1 == l2 {
		u = et
		goto b
	}
	cT = Fn1829(m, l1, l2)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(cT)))
	r = eu
	n = cT
	goto h
a2:
	aL = ep
	goto a3
a4:
	ev = m.G38
	if y != ev {
		goto a5
	}
	ew = m.G31
	if l1 == l2 {
		u = ew
		goto b
	}
	ex = Fn1830(m, l1, l2)
	a = m.M
	u = ex
	goto b
a5:
	cU = m.Env.PyObject_RichCompare(m, l1, l2, int32(2))
	a = m.M
	if cU != 0 {
		u = cU
		goto b
	}
	Y = 475
	Z = 0
	goto d
ad:
	c1 = 98896
	goto ae
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dJ = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 51440
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 98896
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, V+98279, c)
	a = m.M
b:
	cv = m.G1
	Fn1958(m, cv+51352, 315, cv+1003)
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
	Fn1958(m, cq+51352, P, cq+1003)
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
	av = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[55])))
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
	cz = Fn2256(m, l3, l1+l2<<2, c+64, aj, c+60, l2, ah, cy+51440, aj)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 51440
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T + 98896
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+98279, c+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[56])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[57])))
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
	c7 = Fn2008(m, aY, c6)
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[59])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[60])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[57])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[61])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[62])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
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
	E = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[64])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[65])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[66])))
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
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cA, b, cB, av, aw, aP, cC, cD, A, R, cE, cF, cG, S, aQ int32
	var c, B, cH, cI, cJ, T, cK, cL, cM, aR, aS, aT, aU, aV, U, ax int32
	var cN, cO, cP, aW, aX, cQ, cR, h, aY, aZ, a0, a1, cS, cT, i, a2 int32
	var ay, a3, a4, a5, a6, V, cU, cV, k, a7, a8, a9, cW, cX, cY, cZ int32
	var ba, bb, bc, bd, c0, az, be, c1, c2, c3, bf, c4, bg, c5, c6, d int32
	var aA, c7, bh, bi, c8, c9, da, db, dc, dd, de, df, dg, dh, di, W int32
	var dj, aB, X, bj, s, dk, dl, Y, bk, bl, bm, e, dm, bn, dn, bo int32
	var do, dp, j, dq, dr, ds, dt, bp, bq, br, bs, bt, du, dv, dw, f int32
	var bu, dx, bv, dy, bw, dz, dA, C, aC, I, aD, bx, by, J, Z, dB int32
	var bz, bA, bB, bC, aa, dC, bD, bE, dD, aE, bF, aF, dE, l, ab, aG int32
	var ac, D, ad, bG, bH, dF, ae, bI, af, ag, ah, dG, bJ, dH, bK, dI int32
	var bL, dJ, aH, aI, aJ, aK, bM, dK, bN, bO, dL, bP, p, dM, dN, bQ int32
	var dO, dP, bR, bS, bT, bU, bV, bW, bX, q, bY, bZ, b0, dQ, dR, dS int32
	var dT, dU, dV, dW, g, aL, dX, b1, b2, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, ai, d9, aj, aM, b3, n, ea, eb, ec, o, b4, aN int32
	var ed, ee, ef, b5, b6, eg, eh, b7, b8, b9, ca, cb, ak, cc, cd, ce int32
	var cf, al, am, cg, t, u, v, ch, ci, K, L, N, O, cj, ck, cl int32
	var cm, cn, co, E, F, G, an, ao, ap, cp, cq, aq, ar, as, at, cr int32
	var w, x, y, H, cs, ct, cu, cv, cw, cx, z, r, au, cy, cz, P int32
	var Q int32
	var ei int64
	_, _, _, _ = cG, cM, dD, dU
	aO = 0
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	cB = m.G1
	ei = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	if l3 == aO {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto a
	}
	if av == 0 {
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
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 98896
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, T+98279, b+16)
	a = m.M
a:
	cw = m.G1
	Fn3033(m, cw+85559, 373, cw+1449)
	a = m.M
	P = 0
	Q = b
e:
	m.G0 = Q + 112
	return P
d:
	au = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if au == 0 {
		P = z
		Q = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		P = z
		Q = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cz
	if cz != 0 {
		P = z
		Q = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	P = z
	Q = r
	goto e
i:
	cx = m.G1
	Fn3033(m, cx+85559, 374, cx+1449)
	a = m.M
	z = 0
	r = b
	goto d
P:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = b + 84
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[68])))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[69])))
	if ax != cN {
		goto R
	}
	aW = 24
S:
	aX = *(*int32)(unsafe.Add(a, uint32(U+aW)))
	if aX == 0 {
		goto s
	}
	cQ = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, aU, -2147483646, 0)
	a = m.M
	h = cQ
T:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if h == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
U:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	i = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto j
	}
	ay = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		a4 = ay
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3
V:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
W:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483647), V)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a9 = 375
	if k == 0 {
		al = a9
		am = V
		goto k
	}
	cW = m.G31
	if k == cW {
		goto v
	}
	cX = m.G30
	if k == cX {
		goto v
	}
	cY = m.G5
	if k != cY {
		goto X
	}
v:
	cZ = m.G31
	bb = base.B2i32(k == cZ)
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if bb == 0 {
		goto Z
	}
	c0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[71])))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		e = az
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[71])))
	e = c2
f:
	dm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[72])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bo == 0 {
		goto aa
	}
	do = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = do
ab:
	if j != 0 {
		goto ac
	}
	al = 376
	am = e
k:
	cg = m.G1
	Fn3033(m, cg+85559, al, cg+1449)
	a = m.M
	w = 0
	x = b
	y = am
	H = i
g:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if y == 0 {
		z = w
		r = x
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		z = w
		r = x
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		z = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = w
	r = x
	goto d
ad:
	if A == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto P
	}
	cH = m.G1
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+46286)
	a = m.M
	goto i
q:
	if l2 != 1 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	c = S
	goto l
r:
	cC = m.G1
	cD = Fn3205(m, l3, l1+l2<<2, b+80, b+76, l2, av, cC+85637)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cD < 0 {
		goto ad
	}
	if l2 != 0 {
		c = A
		goto l
	}
	if A != 0 {
		c = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 98896
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+98279, b+48)
	a = m.M
	goto a
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	goto r
s:
	cR = m.Env.PyObject_VectorcallDict(m, U, aU, int32(-2147483646), int32(0))
	a = m.M
	h = cR
	goto T
R:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if cO&8 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	aW = cP
	goto S
h:
	cr = m.G1
	Fn3033(m, cr+85559, at, cr+1449)
	a = m.M
	w = 0
	x = aq
	y = ar
	H = as
	goto g
y:
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		aq = b
		ar = ao
		as = i
		at = ap
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		aq = b
		ar = ao
		as = i
		at = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aq = b
	ar = ao
	as = i
	at = ap
	goto h
b:
	if E == 0 {
		aq = b
		ar = F
		as = i
		at = G
		goto h
	}
	an = E
	ao = F
	ap = G
	goto y
z:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	E = cl
	F = cn
	G = co
	goto b
m:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		E = K
		F = N
		G = O
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		E = K
		F = N
		G = O
		goto b
	}
	cl = K
	cm = L
	cn = N
	co = O
	goto z
c:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		E = t
		F = e
		G = v
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		E = t
		F = e
		G = v
		goto b
	}
	cl = t
	cm = u
	cn = e
	co = v
	goto z
X:
	ba = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto Y
	}
	E = k
	F = 0
	G = 375
	goto b
Z:
	c3 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bg == 0 {
		goto ag
	}
	c5 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	d = c5
ah:
	if d == 0 {
		al = a9
		am = V
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G17
	if aA != c7 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh <= 1073741823 {
		goto aj
	}
	s = d
n:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	Y = m.Env.PyUnicode_Concat(m, dl, s)
	a = m.M
	if Y != 0 {
		goto ak
	}
	bk = 0
	K = bk
	L = s
	N = bk
	O = 375
	goto m
ag:
	c6 = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	d = c6
	goto ah
A:
	if 1073741823 < aB {
		s = X
		goto n
	}
	bj = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		s = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = X
	goto n
ai:
	c8 = m.G36
	if aA != c8 {
		goto al
	}
	c9 = m.G36
	da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = db
B:
	if W != 0 {
		goto am
	}
	an = d
	ao = 0
	ap = 375
	goto y
aj:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	aB = bi
	X = d
	goto A
al:
	dc = m.G35
	if aA == dc {
		dd = m.G35
		de = *(*int32)(unsafe.Add(a, uint32(dd)+44))
		df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = df
		goto B
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[75])))
	di = m.Env.PyObject_Format(m, d, dh)
	a = m.M
	W = di
	goto B
am:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = dj
	X = W
	goto A
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		e = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		e = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = Y
	goto f
aa:
	dp = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = dp
	goto ab
ac:
	dq = m.G31
	if j == dq {
		goto C
	}
	dr = m.G30
	if j == dr {
		goto C
	}
	ds = m.G5
	if j != ds {
		goto an
	}
C:
	dt = m.G31
	br = base.B2i32(j == dt)
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if br == 0 {
		q = e
		goto E
	}
	du = m.G5
	if e != du {
		f = e
		goto ap
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[76])))
	f = dw
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aq:
	dx = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[72])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bw == 0 {
		goto ar
	}
	dz = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	C = dz
as:
	aC = 0
	I = 377
	if C == aC {
		t = aC
		u = f
		v = I
		goto c
	}
	aD = m.Env.PyObject_Size(m, C)
	a = m.M
	if aD != -1 {
		goto at
	}
	t = C
	u = f
	v = I
	goto c
an:
	bp = 0
	bq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bp <= bq {
		br = bq
		goto ao
	}
	t = bp
	u = j
	v = 376
	goto c
E:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	if bZ == 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 != 0 {
		goto av
	}
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	dR = m.G1
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+67404, b)
	a = m.M
aw:
	al = 378
	am = q
	goto k
ar:
	dA = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	C = dA
	goto as
at:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	J = b + 95
	Z = aD
ax:
	dB = m.G1
	bz = 100
	bA = base.I32_div_s(Z, bz)
	bB = Z - bA*bz
	bC = bB >> 31
	aa = bB ^ bC - bC
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB+306912+aa<<1))))
	*(*uint16)(unsafe.Add(a, uint32(J+-3))) = uint16(dC)
	bD = J + -2
	if 198 < uint32(Z+99) {
		J = bD
		Z = bA
		goto ax
	}
	bE = J + -3
	dD = base.B2i32(uint32(aa) < 10)
	if uint32(aa) < 10 {
		goto ay
	}
	aE = bE
az:
	bF = b + 94 - aE
	if -1 < aD {
		l = bF
		ab = aE
		goto aA
	}
	if uint32(aa) < 10 {
		goto aB
	}
	aF = J + -4
aC:
	dE = 45
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(dE)
	l = bF + 1
	ab = aF
aA:
	if l == 1 {
		goto aD
	}
	aG = 0
	if aG < l {
		goto aE
	}
	ac = aG
aF:
	D = m.Env.PyUnicode_New(m, ac, int32(127))
	a = m.M
	if D == 0 {
		t = aG
		u = f
		v = I
		goto c
	}
	ad = ac - l
	bG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bG&32 == 0 {
		goto aG
	}
	if bG&64 != 0 {
		goto aH
	}
	bH = 28
aI:
	ae = D + bH
aJ:
	if ad < 1 {
		goto G
	}
	if ad == 0 {
		goto G
	}
	base.MemoryFill(m, ae, int32(32), ad)
G:
	if l < 1 {
		p = D
		goto o
	}
	bI = l & 3
	if uint32(l) < 4 {
		aI = 0
		goto aK
	}
	af = 0
aL:
	ag = ae + ad + af
	ah = ab + af
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dG)
	bJ = 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bJ))) = uint8(dH)
	bK = 2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bK))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bK))) = uint8(dI)
	bL = 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bL))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bL))) = uint8(dJ)
	aH = af + 4
	if l&2147483644 != aH {
		af = aH
		goto aL
	}
	if bI == 0 {
		p = D
		goto o
	}
	aI = aH
aK:
	aJ = ae + (aI + ac - l)
	aK = ab + aI
	bM = bI
aM:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dK)
	bN = 1
	bO = bM + -1
	if bO != 0 {
		aJ = aJ + bN
		aK = aK + bN
		bM = bO
		goto aM
	}
	p = D
o:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = Fn3220(m, b+100, 3, dO+dP+10, bQ<<25>>31+int32(uint32(bQ)>>2)&7)
	a = m.M
	if bR != 0 {
		goto aN
	}
	t = p
	u = f
	v = I
	goto c
ay:
	aE = bD
	goto az
aB:
	aF = bE
	goto aC
aD:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bP = m.Env.PyUnicode_FromOrdinal(m, dL)
	a = m.M
	if bP == 0 {
		t = aC
		u = f
		v = I
		goto c
	}
	p = bP
	goto o
aE:
	ac = l
	goto aF
aG:
	dF = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ae = dF
	goto aJ
aH:
	bH = 20
	goto aI
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto H
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto I
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	q = bR
	goto E
av:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[78])))
	g = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, dW)
	a = m.M
	if g == 0 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = m.G17
	if aL != dX {
		goto aO
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b1 <= 1073741823 {
		goto aP
	}
	n = g
p:
	ea = m.G5
	if q != ea {
		o = q
		goto aQ
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[76])))
	o = ec
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b4 + 1
aR:
	aN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	b6 = 5
	eg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b8 = 25
	b9 = 31
	ca = 2
	cb = 7
	ak = Fn3220(m, b+80, b6, eg+eh+b6, b7<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b7)>>(uint(ca)%32))&cb|(b5<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b5)>>(uint(ca)%32))&cb))
	a = m.M
	if ak != 0 {
		goto aS
	}
	K = n
	L = o
	N = q
	O = 378
	goto m
K:
	if 1073741823 < aM {
		n = aj
		goto p
	}
	b3 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		n = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = aj
	goto p
aO:
	dY = m.G36
	if aL != dY {
		goto aT
	}
	dZ = m.G36
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ai = d1
L:
	if ai != 0 {
		goto aU
	}
	K = 0
	L = g
	N = q
	O = 378
	goto m
aP:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	aj = g
	aM = b2
	goto K
aT:
	d2 = m.G35
	if aL == d2 {
		d3 = m.G35
		d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
		d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ai = d5
		goto L
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[75])))
	d8 = m.Env.PyObject_Format(m, g, d7)
	a = m.M
	ai = d8
	goto L
aU:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = ai
	aM = d9
	goto K
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		w = ak
		x = b
		y = q
		H = i
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		w = ak
		x = b
		y = q
		H = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = ak
	x = b
	y = q
	H = i
	goto g
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cc, b, cd, ag, ah, az, ce, cf, t, E, cg, ch, ci, F, aA int32
	var d, u, cj, ck, cl, G, cm, cn, co, aB, aC, aD, aE, aF, H, ai int32
	var cp, cq, cr, aG, aH, cs, ct, j, aI, aJ, aK, aL, cu, cv, x, aM int32
	var aj, aN, aO, aP, cw, aQ, cx, aR, cy, cz, p, cA, aS, cB, aT, cC int32
	var cD, e, I, aU, aV, ak, cE, aW, aX, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, J, cQ, K, al, aY, L, cR, aZ, cS, a0, cT, cU int32
	var k, cV, cW, cX, cY, a1, a2, a3, a4, cZ, a5, c0, a6, c1, c2, f int32
	var am, c3, a7, a8, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, N int32
	var df, O, an, a9, i, dg, ba, dh, bb, di, dj, g, ao, dk, bc, bd int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, P, dw, Q, ap, be int32
	var n, bf, dx, dy, bg, dz, dA, bh, bi, bj, bk, bl, c, bm, bn, bo int32
	var bp, l, R, bq, br, S, bs, dB, dC, dD, dE, dF, dG, dH, aq, dI int32
	var dJ, bt, bu, bv, bw, dK, dL, bx, dM, ar, by, bz, bA, T, A, dN int32
	var U, as, bB, V, at, bC, bD, bE, bF, bG, dO, dP, dQ, dR, dS, dT int32
	var dU, h, au, dV, bH, bI, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, W, d7, X, av, bJ, o, aw, d8, ax, d9, ea, bK, bL, eb, ec int32
	var bM, bN, bO, bP, bQ, Y, bR, bS, q, r, s, bT, bU, Z, aa, ab int32
	var bV, bW, bX, bY, bZ, y, z, B, C, b0, b1, ac, b2, ad, b3, v int32
	var b4, b5, b6, b7, w, ae, b8, b9, af, ca, cb, D int32
	var ed int64
	_, _, _ = ci, co, dS
	ay = 0
	cc = m.G0
	b = cc - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cd = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == ay {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 98896
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, G+98279, b+16)
	a = m.M
b:
	b6 = m.G1
	Fn3033(m, b6+84738, 496, b6+1449)
	a = m.M
	D = 0
e:
	m.G0 = b + 144
	return D
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		D = w
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		D = w
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		D = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	D = w
	goto e
m:
	b7 = m.G1
	Fn3033(m, b7+84738, 497, b7+1449)
	a = m.M
	w = 0
	goto f
T:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = b + 84
	aF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	ai = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	if ai != cp {
		goto V
	}
	aG = 24
W:
	aH = *(*int32)(unsafe.Add(a, uint32(H+aG)))
	if aH == 0 {
		goto x
	}
	cs = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aE, -2147483646, 0)
	a = m.M
	j = cs
X:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if j == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
Y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	x = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto n
	}
	aj = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		aO = aj
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN
Z:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if x == 0 {
		goto m
	}
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[82])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto aa
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	p = cy
ab:
	if p != 0 {
		goto ac
	}
	ad = 498
o:
	b3 = m.G1
	Fn3033(m, b3+84738, ad, b3+1449)
	a = m.M
	v = 0
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		w = v
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		w = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	w = v
	goto f
ad:
	if t == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto T
	}
	cj = m.G1
	ck = m.G6
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+46286)
	a = m.M
	goto m
v:
	if l2 != 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	d = F
	goto p
w:
	ce = m.G1
	cf = Fn3205(m, l3, l1+l2<<2, b+80, b+76, l2, ag, ce+85637)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cf < 0 {
		goto ad
	}
	if l2 != 0 {
		d = t
		goto p
	}
	if t != 0 {
		d = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 98896
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, E+98279, b+48)
	a = m.M
	goto b
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto w
x:
	ct = m.Env.PyObject_VectorcallDict(m, H, aE, int32(-2147483646), int32(0))
	a = m.M
	j = ct
	goto X
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cq&8 == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aG = cr
	goto W
aa:
	cz = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	p = cz
	goto ab
ac:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[83])))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto ag
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, aS)
	a = m.M
	e = cC
ah:
	I = 0
	if e != 0 {
		goto ai
	}
	q = p
	r = I
	s = 498
c:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		y = r
		z = s
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU == 0 {
		bX = q
		bY = r
		bZ = s
		goto z
	}
	y = r
	z = s
h:
	if y == 0 {
		ac = z
		goto q
	}
	B = y
	C = z
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		ac = C
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		ac = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ac = C
q:
	b2 = m.G1
	Fn3033(m, b2+84738, ac, b2+1449)
	a = m.M
	v = 0
	goto g
ag:
	cD = m.Env.PyObject_GetAttr(m, p, aS)
	a = m.M
	e = cD
	goto ah
B:
	ad = 501
	goto o
z:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	y = bY
	z = bZ
	goto h
C:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		y = aa
		z = ab
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		y = aa
		z = ab
		goto h
	}
	bX = Z
	bY = aa
	bZ = ab
	goto z
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = m.G17
	if ak != cE {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto ak
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	cR = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[84])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a0 == 0 {
		goto al
	}
	cT = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	k = cT
am:
	if k != 0 {
		goto an
	}
	ad = 499
	goto o
E:
	if 1073741823 < al {
		L = K
		goto r
	}
	aY = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		L = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = K
	goto r
aj:
	cF = m.G36
	if ak != cF {
		goto ao
	}
	cG = m.G36
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = cI
F:
	if J != 0 {
		goto ap
	}
	B = e
	C = 498
	goto A
ak:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	K = e
	al = aX
	goto E
ao:
	cJ = m.G35
	if ak == cJ {
		cK = m.G35
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = cM
		goto F
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[75])))
	cP = m.Env.PyObject_Format(m, e, cO)
	a = m.M
	J = cP
	goto F
ap:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J
	al = cQ
	goto E
al:
	cU = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	k = cU
	goto am
an:
	cV = m.G31
	if k == cV {
		goto G
	}
	cW = m.G30
	if k == cW {
		goto G
	}
	cX = m.G5
	if k != cX {
		goto aq
	}
G:
	cY = m.G31
	a2 = base.B2i32(k == cY)
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if a2 != 0 {
		goto i
	}
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[85])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if a6 == 0 {
		goto as
	}
	c1 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	f = c1
at:
	if f != 0 {
		goto au
	}
	ad = 500
	goto o
aq:
	a1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ar
	}
	q = k
	r = 0
	s = 499
	goto c
i:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG != 0 {
		goto aw
	}
av:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+67404, b)
	a = m.M
	goto B
as:
	c2 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	f = c2
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = m.G17
	if am != c3 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 <= 1073741823 {
		goto ay
	}
	i = f
s:
	dg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[86])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bb == 0 {
		goto az
	}
	di = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	g = di
aA:
	if g != 0 {
		goto aB
	}
	B = i
	C = 500
	goto A
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto i
I:
	if 1073741823 < as {
		V = U
		goto j
	}
	bB = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		V = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = U
	goto j
d:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	U = A
	as = dN
	goto I
k:
	q = T
	r = I
	s = 500
	goto c
J:
	if 1073741823 < an {
		i = O
		goto s
	}
	a9 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		i = O
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = O
	goto s
ax:
	c4 = m.G36
	if am != c4 {
		goto aC
	}
	c5 = m.G36
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+44))
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = c7
K:
	if N == 0 {
		T = f
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	O = N
	an = df
	goto J
ay:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	O = f
	an = a8
	goto J
aC:
	c8 = m.G35
	if am == c8 {
		c9 = m.G35
		da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
		db = m.T0[da].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = db
		goto K
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	de = m.Env.PyObject_Format(m, f, dd)
	a = m.M
	N = de
	goto K
az:
	dj = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	g = dj
	goto aA
aB:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = m.G17
	if ao != dk {
		goto aD
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc <= 1073741823 {
		goto aE
	}
	n = g
t:
	bf = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	dz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = 25
	bj = 31
	bk = 2
	bl = 7
	c = Fn3220(m, b+112, 4, dz+dA+11, bh<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bh)>>(uint(bk)%32))&bl|(bg<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bg)>>(uint(bk)%32))&bl))
	a = m.M
	if c != 0 {
		goto aF
	}
	Z = n
	aa = i
	ab = 500
	goto C
L:
	if 1073741823 < ap {
		n = Q
		goto t
	}
	be = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		n = Q
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = Q
	goto t
aD:
	dl = m.G36
	if ao != dl {
		goto aG
	}
	dm = m.G36
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = do
M:
	if P != 0 {
		goto aH
	}
	q = g
	r = i
	s = 500
	goto c
aE:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	Q = g
	ap = bd
	goto L
aG:
	dp = m.G35
	if ao == dp {
		dq = m.G35
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = ds
		goto M
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
	dv = m.Env.PyObject_Format(m, g, du)
	a = m.M
	P = dv
	goto M
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = P
	ap = dw
	goto L
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto N
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if R != 0 {
		goto aI
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq <= 1073741823 {
		goto aJ
	}
	V = c
	goto j
aI:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		A = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bs + 1
	A = l
	goto d
aJ:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	U = c
	as = br
	goto I
aK:
	if !(R <= S^2147483647) {
		dB = m.G1
		dC = m.G44
		dD = *(*int32)(unsafe.Add(a, uint32(dC)))
		m.Env.PyErr_SetString(m, dD, dB+15873)
		a = m.M
		T = c
		goto k
	}
	if l == c {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if dE != 1 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dF != -1 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dH = m.G17
	if dG != dH {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq&3 != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G17
	if dI != dJ {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 2
	bv = 7
	if uint32(int32(uint32(aq)>>(uint(bu)%32))&bv) < uint32(int32(uint32(bt)>>(uint(bu)%32))&bv) {
		goto a
	}
	if aq&64 == 0 {
		goto aL
	}
	if bt&64 == 0 {
		goto a
	}
aL:
	bw = 500
	dK = m.Env.PyUnicode_Resize(m, b+140, S+R)
	a = m.M
	if dK != 0 {
		q = c
		r = I
		s = bw
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bx = 0
	dM = m.Env.PyUnicode_CopyCharacters(m, dL, R, c, bx, S)
	a = m.M
	if bx <= dM {
		goto aM
	}
	q = c
	r = 0
	s = bw
	goto c
a:
	bA = m.Env.PyUnicode_Concat(m, l, c)
	a = m.M
	if bA != 0 {
		A = bA
		goto d
	}
	T = c
	goto k
aM:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		A = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bz != 0 {
		A = bz
		goto d
	}
	T = c
	goto k
aw:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78])))
	h = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, x, dU)
	a = m.M
	if h == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dV = m.G17
	if au != dV {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bH <= 1073741823 {
		goto aO
	}
	o = h
u:
	aw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bL = 5
	eb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn3220(m, b+80, bL, eb+ec+bL, bK<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bK)>>(uint(bO)%32))&bP|(bQ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bQ)>>(uint(bO)%32))&bP))
	a = m.M
	if Y != 0 {
		goto aP
	}
	q = o
	r = I
	s = 501
	goto c
P:
	if 1073741823 < av {
		o = X
		goto u
	}
	bJ = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		o = X
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = X
	goto u
aN:
	dW = m.G36
	if au != dW {
		goto aQ
	}
	dX = m.G36
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+44))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	W = dZ
Q:
	if W != 0 {
		goto aR
	}
	Z = h
	aa = 0
	ab = 501
	goto C
aO:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	X = h
	av = bI
	goto P
aQ:
	d0 = m.G35
	if au == d0 {
		d1 = m.G35
		d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
		d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		W = d3
		goto Q
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[75])))
	d6 = m.Env.PyObject_Format(m, h, d5)
	a = m.M
	W = d6
	goto Q
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(h)))
	X = W
	av = d7
	goto P
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		v = Y
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		v = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = Y
	goto g
}
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ef = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 98896
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, O+98279, b)
	a = m.M
c:
	cE = m.G1
	Fn4538(m, cE+84805, 42, cE+1246)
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
	Fn4525(m, cv)
	a = m.M
	Fn4525(m, cu)
	a = m.M
	cx = m.G1
	Fn4538(m, cx+84805, cw, cx+1246)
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
	au = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		aV = au
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[89])))
	aV = cR
O:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aV
	cT = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[90])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[90])))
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
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+357280+Q<<1))))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[92])))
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
	cI = Fn4639(m, l3, l1+l2<<2, b+64, at, b+60, l2, ar, cH+85637, at)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, L+98279, b+32)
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
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[91])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[91])))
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
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw+357280+aa<<1))))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[93])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[94])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[95])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[96])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[97])))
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
	am = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[98])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[99])))
	k = eb
a1:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
a2:
	cp = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ee = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cr = Fn4646(m, b+64, 3, ee+11, cq<<25>>31+int32(uint32(cq)>>2)&7)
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
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dI = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 45738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 98896
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+98279, b)
	a = m.M
d:
	ci = m.G1
	Fn5247(m, ci+45701, 279, ci+910)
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
	Fn5247(m, cd+45701, E, cd+910)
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
	aC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[103])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[104])))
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
	cm = Fn5288(m, l3, l1+l2<<2, b+64, b+60, l2, Z, cl+45738)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 45738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 98896
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, K+98279, b+32)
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
	aE = Fn5320(m, t, p)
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
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[105])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105])))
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
	Fn5233(m, q)
	a = m.M
	Fn5233(m, q)
	a = m.M
	Fn5233(m, A)
	a = m.M
	Fn5233(m, B)
	a = m.M
	Fn5326(m, R, b+84, b+80, b+76)
	a = m.M
	Fn5322(m, R, b+96, b+92, b+88)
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
	Fn5325(m, R, dC, dD, dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5323(m, R, dF, dG, dH)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[106])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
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
	cX = m.G64
	x = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = m.G65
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
	Fn5247(m, bn+45701, 286, bn+910)
	a = m.M
	bo = b + 108
	bp = b + 100
	bq = b + 104
	Fn5322(m, u, bo, bp, bq)
	a = m.M
	c7 = m.Env.PyThreadState_Get(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5323(m, c7, c8, c9, da)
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
	db = m.G71
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn5324(m, u, dc)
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
	Fn5247(m, br+45701, 286, br+910)
	a = m.M
	Fn5322(m, u, b+104, b+100, b+108)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aJ:
	de = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[108])))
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
	Fn5233(m, dA)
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
	Fn5233(m, dB)
	a = m.M
	Fn5325(m, u, l, w, n)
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
	di = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	dj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[110])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[112])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[106])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[113])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[114])))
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
func Fn6376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, co, b, f, cp, cq, au, X, cr, cs, ct, D, cu, cv, cw, cx int32
	var av, aw, ax, cy, Y, ay, x, az, cz, cA, aA, aB, I, cB, aC, aD int32
	var aE, aF, aG, n, Z, o, cC, cD, aH, cE, aa, aI, ab, aJ, aK, ac int32
	var ad, aL, ae, aM, cF, cG, cH, aN, aO, cI, aP, af, cJ, aQ, cK, cL int32
	var i, cM, aR, aS, p, cN, aT, aU, cO, cP, aV, e, cQ, aW, aX, q int32
	var aY, aZ, a0, J, cR, r, a1, cS, K, ag, a2, a3, a4, a5, E, y int32
	var a6, a7, a8, F, a9, ba, bb, bc, bd, be, bf, bg, bh, cT, ah, s int32
	var cU, bi, ai, bj, aj, bk, cV, t, j, k, cW, bl, ak, cX, bm, cY int32
	var cZ, g, bn, c0, c1, c2, L, bo, al, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, c3, bC, c4, bD, c5, bE, am, z, an, A int32
	var c6, bF, c7, c8, c9, bG, da, db, dc, dd, h, bH, bI, bJ, bK, de int32
	var df, dg, dh, di, ao, bL, bM, dj, N, u, bN, O, bO, bP, bQ, bR int32
	var P, bS, bT, dk, dl, bU, dm, dn, do, dp, B, bV, bW, bX, bY, dq int32
	var dr, ap, aq, bZ, b0, b1, ar, b2, b3, v, ds, dt, b4, du, b5, dv int32
	var dw, dx, dy, G, Q, b6, b7, R, b8, S, b9, ca, C, cb, dz, dA int32
	var dB, T, cc, cd, ce, cf, cg, c, d, U, ch, ci, w, l, V, cj int32
	var ck, cl, cm, as, dC, cn, W, at int32
	H = 0
	co = m.G0
	b = co - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cp {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		at = H
	}
u:
	m.G0 = b + 32
	return at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	at = W
	goto u
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
d:
	if l == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		W = as
		goto c
	}
	cn = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, cn+23436, w, cn+2050)
	a = m.M
	W = as
	goto c
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U == 0 {
		w = c
		l = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		w = c
		l = d
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		w = c
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	w = c
	l = d
	goto b
v:
	c = 190
	d = 0
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cu = m.G31
	if D == cu {
		goto x
	}
	cv = m.G30
	if D == cv {
		goto x
	}
	cw = m.G5
	if D != cw {
		goto Z
	}
x:
	cx = m.G31
	ax = base.B2i32(D == cx)
aa:
	if ax == 0 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = Fn6377(m, cy, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ay = 0
	if Y != 0 {
		goto ac
	}
	w = 183
	l = ay
	goto b
Y:
	if l2 == 0 {
		goto v
	}
	goto w
X:
	cq = m.G5
	if l2 == cq {
		goto w
	}
	au = 171
	X = 0
	if l2 == X {
		c = au
		d = X
		goto a
	}
	cr = m.G1
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+30419)
	a = m.M
	c = au
	d = X
	goto a
Z:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if av <= aw {
		ax = aw
		goto aa
	}
	c = 182
	d = av
	goto a
y:
	o = aG
f:
	if Z != 0 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cC != cD {
		goto ae
	}
	if aH <= o {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(cE+o<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI < 1073741824 {
		aK = aI
		ac = aa
		goto A
	}
	ad = aa
B:
	R = o + 1
	b8 = ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b8
	if S == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cb + 1
ag:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	T = m.Env.PyObject_VectorcallMethod(m, dB, b+8, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto C
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if T == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		o = R
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		o = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = R
	goto f
ab:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		W = aD
		goto c
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	W = aF
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cz = m.G20
	if az == cz {
		goto ah
	}
	cA = m.G21
	if az != cA {
		goto ai
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		aB = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	aB = 0
aj:
	aG = 0
	n = x
	Z = aB
	goto y
ai:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if I == 0 {
		w = 184
		l = ay
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	if aC != 0 {
		aG = -1
		n = I
		Z = aC
		goto y
	}
	c = 184
	d = 0
	goto a
D:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg
	c = 185
	d = cg
	goto a
h:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cI = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[116])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aQ == 0 {
		goto ak
	}
	cK = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, af, aP)
	a = m.M
	i = cK
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto am
	}
	w = 186
	l = 0
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto h
ad:
	aL = m.T0[Z].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aL != 0 {
		R = o
		b8 = aL
		goto af
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == ae {
		goto h
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn6237(m, aM, cG)
	a = m.M
	if cH != 0 {
		goto an
	}
	c = 184
	d = ae
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
	ad = ac
	goto B
ae:
	if aH <= o {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+16+o<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		ad = ab
		goto B
	}
	aK = aJ
	ac = ab
	goto A
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ak:
	cL = m.Env.PyObject_GetAttr(m, af, aP)
	a = m.M
	i = cL
	goto al
am:
	cM = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[117])))
	p = m.Env.X_PyType_Lookup(m, aR, aS)
	a = m.M
	if p == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+136))
	if aT != 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = p
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
	e = p
F:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[118])))
	q = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if q == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	if aZ != 0 {
		goto ar
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = q
	a1 = aY
at:
	cS = m.G43
	if a1 == cS {
		goto au
	}
	E = r
	y = 0
	a6 = -2147483648
	a7 = b + 12
av:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	F = Fn6204(m, E, a7, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if y == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	if F == bd {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ah = cT
aw:
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto ax
	}
	cU = m.G5
	if s != cU {
		goto ay
	}
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bi != 0 {
		ah = bi
		goto aw
	}
	ai = 0
	t = ai
	j = ai
	k = ai
az:
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[119])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bm == 0 {
		goto aA
	}
	cY = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, ak, bl)
	a = m.M
	g = cY
aB:
	if g == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bn + 1
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	L = m.Env.PyObject_VectorcallMethod(m, c2, b+8, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
k:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	if L == bs {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	if j == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	c3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[120])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if bD != 0 {
		goto aE
	}
	c5 = m.Env.PyObject_Call(m, e, bC, int32(0))
	a = m.M
	B = c5
L:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if B == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = m.G20
	if ds != dt {
		goto aF
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	du = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b4 <= du>>1 {
		goto aG
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b5
	dv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+b5<<2)))
	G = dw
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if G == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = G
	goto u
o:
	c = 186
	d = 0
	goto a
ap:
	aV = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, p, i, aR)
	a = m.M
	if aV == 0 {
		goto o
	}
	e = aV
	goto F
ao:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aS)
	a = m.M
	goto o
aH:
	Fn6185(m, am)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	Fn6185(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	Fn6185(m, an)
	a = m.M
	Fn6346(m, l1, j, t, k)
	a = m.M
	goto p
j:
	ap = 186
	aq = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		c = ap
		d = aq
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		c = ap
		d = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ap
	d = aq
	goto a
aq:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto j
ar:
	J = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, q, i, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J == 0 {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	r = J
	a1 = cR
	goto at
au:
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + 1
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	E = K
	y = ag
	a6 = 1
	a7 = b + 8
	goto av
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aK:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aL:
	cV = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	j = aj
	k = cV
	goto az
aA:
	cZ = m.Env.PyObject_GetAttr(m, ak, bl)
	a = m.M
	g = cZ
	goto aB
aE:
	dk = m.G1
	dl = m.Env.Py_EnterRecursiveCall(m, dk+15237)
	a = m.M
	if dl != 0 {
		goto Q
	}
	bU = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, e, bC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		B = bU
		goto L
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm != 0 {
		goto Q
	}
	dn = m.G1
	do = m.G12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, dp, dn+46857)
	a = m.M
Q:
	B = 0
	goto L
J:
	bE = m.G1
	Fn6214(m, bE+23411, 187, bE+2050)
	a = m.M
	Fn6345(m, l1, b+28, b+20, b+24)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	A = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if A == 0 {
		u = z
		goto r
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if bF != 0 {
		goto aM
	}
	c7 = m.Env.PyObject_Call(m, e, A, int32(0))
	a = m.M
	h = c7
R:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if h == 0 {
		u = z
		goto r
	}
	de = m.G31
	if h == de {
		goto U
	}
	df = m.G30
	if h == df {
		goto U
	}
	dg = m.G5
	if h != dg {
		goto aN
	}
U:
	dh = m.G31
	ao = base.B2i32(h == dh)
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if ao < 0 {
		u = z
		goto r
	}
	if ao != 0 {
		goto aH
	}
	dj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, dj, am, z, an)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	u = N
r:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = t
	if O == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	P = 186
	if k == 0 {
		c = P
		d = u
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		c = P
		d = u
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		c = P
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = P
	d = u
	goto a
aD:
	al = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = al
aQ:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
aP:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp
	goto aQ
aM:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+15237)
	a = m.M
	if c9 != 0 {
		goto W
	}
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, e, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		h = bG
		goto R
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto W
	}
	db = m.G1
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+46857)
	a = m.M
W:
	h = 0
	goto R
aN:
	di = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ao = di
	goto aO
aF:
	dy = Fn6379(m, v)
	a = m.M
	G = dy
	goto O
aG:
	dx = Fn6378(m, v)
	a = m.M
	G = dx
	goto O
	goto D
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aO, cr, S, aP, an, aQ, ao, aR, cs, ct, ap, aS, aq, aT int32
	var T, cu, cv, cw, cx, cy, aU, ar, as, aV, cz, aW, aX, at, s, t int32
	var cA, cB, cC, cD, aY, i, U, au, B, cE, av, k, cF, aZ, aw, a0 int32
	var ax, a1, cG, l, n, o, a2, cH, ay, cI, C, a3, a4, cJ, cK, cL int32
	var a5, g, a6, a7, a8, a9, cM, cN, cO, cP, c, ba, bb, az, bc, bd int32
	var be, bf, bg, bh, bi, cQ, aA, cR, D, bj, bk, bl, cS, cT, cU, bm int32
	var V, cV, E, aB, bn, cW, cX, bo, cY, aC, cZ, F, bp, bq, br, c0 int32
	var c1, c2, bs, W, c3, G, aD, bt, bu, c4, c5, u, v, bv, bw, aE int32
	var aF, bx, by, p, X, H, Y, c6, c7, w, bz, bA, bB, bC, bD, bE int32
	var bF, c8, aG, c9, I, bG, bH, bI, da, db, dc, bJ, Z, dd, J, aH int32
	var bK, bL, de, aI, df, K, bM, bN, dg, dh, di, bO, aJ, aK, bP, x int32
	var aL, dj, dk, y, bQ, bR, bS, bT, bU, bV, bW, bX, aa, dl, dm, dn int32
	var bY, aM, ab, do, dp, dq, bZ, z, dr, ds, L, b0, b1, N, dt, du int32
	var O, b2, b3, b4, b5, h, ac, P, ad, b6, b7, d, e, f, ae, b8 int32
	var b9, A, q, j, af, ca, cb, cc, cd, ce, aN, ag, ah, cf, cg, r int32
	var ai, ch, ci, aj, cj, ck, Q, ak, dv, dw, dx, al, cl, cm, am, cn int32
	var co, cp, R int32
	var dy int64
	_, _ = cw, dx
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aO = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	dy = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	if l3 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto u
	}
	aP = l1 + l2<<2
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
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 70330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24710
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, T+98279, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	cp = m.G1
	Fn6573(m, cp+70293, 94, cp+1816)
	a = m.M
	R = 0
g:
	m.G0 = b + 96
	return R
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 70330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 24710
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ak+98279, b+32)
	a = m.M
	goto e
Z:
	Q = s + 2
	goto c
aa:
	Q = s + 3
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(B)+92))
	av = cE
ab:
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	if k == 0 {
		goto ac
	}
	cF = m.G5
	if k != cF {
		goto ad
	}
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aZ != 0 {
		av = aZ
		goto ab
	}
	aw = 0
	l = aw
	n = aw
	o = aw
ae:
	a2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[123])))
	ay = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[124])))
	cI = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ay, cI)
	a = m.M
	if C == 0 {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		g = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a3 + 1
	g = C
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if a8 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		goto x
	}
	cM = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	c = cM
y:
	if c == 0 {
		bX = g
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	if n == az {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125])))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aA, cR)
	a = m.M
	if D == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if bj < 1073741824 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c == D {
		goto m
	}
B:
	bo = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aC, cZ)
	a = m.M
	if F == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if bp < 1073741824 {
		goto aj
	}
	if c == F {
		goto n
	}
C:
	bF = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[123])))
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[127])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aG, c9)
	a = m.M
	if I == 0 {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c == I {
		goto o
	}
D:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	x = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto am
	}
	A = 107
	q = c
	j = bP
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ce = m.G1
	Fn6573(m, ce+70293, A, ce+1816)
	a = m.M
	aN = 0
	if q == aN {
		r = aN
		goto r
	}
	ag = aN
	ah = q
an:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		r = ag
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		r = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	r = ag
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		R = r
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		R = r
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		R = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = r
	goto g
E:
	aU = (2 - l2) & 3
	if aU == 0 {
		at = l2
		goto ao
	}
	ar = l2
	as = b + 72 + l2<<2
	aV = aU
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if cz == 0 {
		Q = ar
		goto c
	}
	aW = ar + 1
	aX = aV + -1
	if aX != 0 {
		ar = aW
		as = as + 4
		aV = aX
		goto ap
	}
	at = aW
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = at
	t = b + 72 + at<<2
aq:
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA == 0 {
		Q = s
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cB != 0 {
		goto ar
	}
	Q = s + 1
	goto c
W:
	cx = m.G1
	cy = Fn6616(m, l3, aP, b+56, b+72, l2, S, cx+70330)
	a = m.M
	if cy < 0 {
		goto e
	}
	goto E
u:
	if l2 != 2 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto h
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	cs = m.G1
	ct = Fn6616(m, l3, aP, b+56, b+72, l2, S, cs+70330)
	a = m.M
	if ct < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto v
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cC == 0 {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cD == 0 {
		goto aa
	}
	aY = s + 4
	if aY != 2 {
		s = aY
		t = t + 16
		goto aq
	}
	goto h
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a0 + 1
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
ax:
	cG = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	n = ax
	o = cG
	goto ae
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		A = d
		q = e
		j = f
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		A = d
		q = e
		j = f
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	if b9 != 0 {
		A = d
		q = e
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	A = d
	q = e
	j = f
	goto d
z:
	Fn6557(m, bX)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	dl = m.G54
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = Fn6634(m, B, dm)
	a = m.M
	if dn != 0 {
		goto ay
	}
	Fn6635(m, B, n, l, o)
	a = m.M
	bY = 0
	d = 96
	e = bY
	f = bY
	goto a
af:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto az
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, a4, cK)
	a = m.M
	if cL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a5 = Fn6579(m, ay)
	a = m.M
	if a5 != 0 {
		g = a5
		goto w
	}
aA:
	bX = 0
	goto z
x:
	if a7 == 0 {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if cN != 0 {
		cO = Fn6632(m, g, U)
		a = m.M
		c = cO
		goto y
	}
aB:
	cP = Fn6633(m, g, U)
	a = m.M
	c = cP
	goto y
m:
	cW = m.G57
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	Fn6622(m, cX)
	a = m.M
	d = 101
	e = c
	f = 0
	goto a
F:
	if 1073741823 < aB {
		goto G
	}
	bn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != E {
		goto B
	}
	goto m
ag:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto H
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bl, cT)
	a = m.M
	if cU != 0 {
		goto aC
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	d = 99
	e = c
	f = bm
	goto a
ah:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	E = D
	aB = bk
	goto F
H:
	V = Fn6579(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if V != 0 {
		goto aD
	}
	d = 99
	e = c
	f = 0
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	E = V
	aB = cV
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != E {
		goto B
	}
	goto m
n:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bu + 1
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c5 = m.G43
	if c4 == c5 {
		goto aF
	}
	p = i
	X = -2147483647
	H = 0
	Y = b + 60
t:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	w = Fn6569(m, p, Y, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	Fn6557(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if w != 0 {
		goto aG
	}
	A = 103
	q = c
	j = bB
	goto d
J:
	if 1073741823 < aD {
		goto K
	}
	bt = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	if c != G {
		goto C
	}
	goto n
ai:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto L
	}
	c0 = m.G11
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, br, c1)
	a = m.M
	if c2 != 0 {
		goto aH
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	d = 102
	e = c
	f = bs
	goto a
aj:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	G = F
	aD = bq
	goto J
L:
	W = Fn6579(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	if W != 0 {
		goto aI
	}
	d = 102
	e = c
	f = 0
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	G = W
	aD = c3
	goto J
K:
	if c != G {
		goto C
	}
	goto n
aF:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	aE = 2
	aF = b + 56
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		p = v
		X = aE
		H = u
		Y = aF
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		p = v
		X = aE
		H = u
		Y = aF
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = v
	X = aE
	H = u
	Y = aF
	goto t
aG:
	Fn6622(m, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	d = 103
	e = c
	f = bE
	goto a
o:
	bL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[123])))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[127])))
	df = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, de, aI, df)
	a = m.M
	if K == 0 {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		aK = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bM + 1
	aK = K
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ag = aK
	ah = c
	goto an
O:
	if 1073741823 < aH {
		goto P
	}
	bK = aH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != J {
		goto D
	}
	goto o
ak:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bI, db)
	a = m.M
	if dc != 0 {
		goto aM
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	d = 104
	e = c
	f = bJ
	goto a
al:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	J = I
	aH = bH
	goto O
Q:
	Z = Fn6579(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z != 0 {
		goto aN
	}
	d = 104
	e = c
	f = 0
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(Z)))
	J = Z
	aH = dd
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != J {
		goto D
	}
	goto o
aL:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto R
	}
	dg = m.G11
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bN, dh)
	a = m.M
	if di != 0 {
		goto aO
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	d = 105
	e = c
	f = bO
	goto a
R:
	aJ = Fn6579(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if aJ != 0 {
		aK = aJ
		goto N
	}
	d = 105
	e = c
	f = 0
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
am:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	dj = m.G57
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	y = Fn6569(m, dk, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	bT = 107
	if y == bS {
		d = bT
		e = c
		f = aL
		goto a
	}
	Fn6622(m, y)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	d = bT
	e = c
	f = bW
	goto a
ay:
	aM = m.G1
	Fn6573(m, aM+70293, 96, aM+1816)
	a = m.M
	Fn6636(m, B, b+88, b+92, b+84)
	a = m.M
	ab = m.Env.PyObject_Repr(m, U)
	a = m.M
	if ab == 0 {
		h = aa
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dq = m.G17
	if dp == dq {
		z = ab
		goto aP
	}
	bZ = Fn6637(m, ab, do)
	a = m.M
	if bZ == 0 {
		h = aa
		goto b
	}
	z = bZ
aP:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[130])))
	L = m.Env.PyUnicode_Concat(m, ds, z)
	a = m.M
	if L != 0 {
		goto aQ
	}
	h = z
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6635(m, B, n, l, o)
	a = m.M
	P = 0
	ad = 98
	if ac == P {
		d = ad
		e = P
		f = h
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		d = ad
		e = P
		f = h
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		d = ad
		e = P
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
	e = P
	f = h
	goto a
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	dt = m.G57
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	O = Fn6569(m, du, b+60, -2147483647)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if O == 0 {
		h = N
		goto b
	}
	Fn6622(m, O)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		h = N
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = N
	goto b
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aO, b, aP, B, C, L, aQ, aR, i, t, aS, aT, aU, u, N int32
	var D, g, v, aV, aW, aX, O, P, E, Q, R, S, T, U, w, x int32
	var aY, V, y, aZ, a0, a1, a2, W, a3, j, X, a4, a5, Y, f, Z int32
	var F, aa, ab, ac, a6, a7, a8, a9, ba, bb, bc, bd, r, n, d, o int32
	var ad, G, ae, af, H, ag, ah, ai, aj, be, c, bf, bg, ak, bh, al int32
	var am, an, bi, ao, ap, bj, bk, aq, bl, ar, as, bm, bn, at, au, bo int32
	var av, bp, aw, bq, ax, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var e, bC, ay, az, aA, aB, aC, aD, p, z, q, I, aE, aF, aG, aH int32
	var aI, J, k, l, aJ, aK, h, A, aL, aM, aN, s int32
	var bD int64
	var bE float64
	_, _, _ = aU, aX, bz
	K = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	aP = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == K {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 75771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 98896
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+98279, b+16)
	a = m.M
b:
	aN = m.G1
	Fn7806(m, aN+75750, 141, aN+1614)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		s = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		h = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto c
h:
	if p == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aI = m.G1
	Fn7806(m, aI+75750, I, aI+1614)
	a = m.M
	J = 0
	if z == J {
		h = J
		goto c
	}
	k = z
	l = J
	goto d
x:
	aD = m.G1
	Fn7806(m, aD+75750, 144, aD+1614)
	a = m.M
	k = r
	l = 0
	goto d
p:
	h = 0
	goto c
q:
	aC = m.G1
	Fn7806(m, aC+75750, 142, aC+1614)
	a = m.M
	goto p
k:
	if x&w != -1 {
		goto r
	}
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto r
	}
	V = m.G1
	Fn7806(m, V+75750, 142, V+1614)
	a = m.M
	goto p
y:
	if -1 < g {
		goto z
	}
	E = 3
	Q = base.I32_div_u_s(0-g, E)
	R = Q*E + g
	S = R >> 31
	w = S - Q
	x = S&E + R
	goto k
A:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	g = m.Env.PyObject_Size(m, D)
	a = m.M
	switch g + 1 {
	case 0:
		goto q
	case 1:
		w = g
		x = g
		goto k
	default:
		goto y
	}
n:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	D = u
	goto l
o:
	aQ = m.G1
	aR = Fn7891(m, l3, l1+l2<<2, b+80, b+88, l2, B, aQ+75771)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR < 0 {
		goto A
	}
	if l2 != 0 {
		D = i
		goto l
	}
	if i != 0 {
		D = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 75771
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+98279, b+48)
	a = m.M
	goto b
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
z:
	T = 3
	U = base.I32_div_u_s(g, T)
	w = U
	x = g - U*T
	goto k
r:
	y = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = m.G36
	if aZ != a0 {
		goto D
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[132])))
	f = y
	Z = a2
E:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F&1 == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	d = f
	o = f
H:
	if x == 0 {
		goto I
	}
	ad = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[132])))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ae {
		c = G
		goto s
	}
	ah = G
	ai = ae
	aj = ad + 835676
J:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = be
s:
	bf = m.G5
	if d == bf {
		goto K
	}
	bg = m.G5
	if c == bg {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ak) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bh * (1 - ak&3)
	if al != 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	e = c
a:
	if e != 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = bC
	z = o
	q = c
	I = 144
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n == 0 {
		goto x
	}
	d = n
	o = r
	goto H
O:
	ba = m.G36
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	r = f
	n = bd
	goto f
P:
	a7 = m.G35
	if X != a7 {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(j)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, float64(4)))
	a = m.M
	r = j
	n = a8
	goto f
D:
	W = 0
	a3 = Fn7914(m, b+92)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if !(W <= a3) {
		p = j
		z = 0
		q = W
		I = 142
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G36
	a5 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[132])))
	if X != a4 {
		goto P
	}
	f = j
	Z = Y
	goto E
F:
	if F&-8 != 8 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F&2 != 0 {
		goto R
	}
	ac = ab
S:
	a6 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ac)<<2)
	a = m.M
	r = f
	n = a6
	goto f
R:
	ac = 0 - ab
	goto S
Q:
	a9 = m.Env.PyNumber_Multiply(m, j, Y)
	a = m.M
	r = j
	n = a9
	goto f
I:
	af = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[133])))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		c = H
		goto s
	}
	ah = H
	ai = ag
	aj = af + 835668
	goto J
K:
	bA = m.G5
	bB = m.Env.PyNumber_Add(m, bA, c)
	a = m.M
	e = bB
	goto a
m:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto g
	}
	bo = m.G41
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bo != av {
		e = av
		goto a
	}
	bp = m.G41
	aw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aw {
		goto g
	}
	bq = m.G41
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ax
	if ax != 0 {
		goto g
	}
	br = m.G41
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 43
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, bw+98679, b)
	a = m.M
	p = d
	z = o
	q = c
	I = 144
	goto h
t:
	bl = m.G36
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if ar == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto m
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	e = bm
	goto a
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk&1 == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	e = d
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(an) {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = bi * (1 - an&3)
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
	e = d
	goto a
T:
	bj = m.Env.PyLong_FromSsize_t(m, ao+al)
	a = m.M
	e = bj
	goto a
N:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		k = o
		l = e
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		k = o
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = o
	l = e
	goto d
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bX, b, am, G, an, U, ao, V, ap, W, aq, X, bY, bZ, Y int32
	var ar, Z, as, aa, at, H, b0, b1, b2, ab, b3, b4, au, av, ac, ad int32
	var b5, ae, af, p, q, b6, b7, b8, b9, aw, ca, r, ax, e, cb, cc int32
	var c, ay, az, aA, cd, ce, cf, B, cg, ch, aB, aC, j, ci, cj, ck int32
	var aD, aE, aF, cl, cm, aG, cn, co, cp, d, aH, aI, cq, aJ, cr, aK int32
	var cs, ct, s, cu, cv, I, aL, aM, aN, aO, aP, aQ, aR, aS, cw, aT int32
	var cx, aU, cy, cz, t, aV, aW, aX, cA, aY, aZ, a0, cB, a1, cC, a2 int32
	var cD, cE, ag, k, cF, cG, cH, a3, a4, cI, a5, cJ, a6, cK, cL, l int32
	var cM, cN, cO, a7, a8, cP, a9, cQ, ba, cR, cS, u, bb, bc, cT, cU int32
	var g, bd, be, cV, cW, bf, cX, cY, cZ, n, bg, bh, c0, c1, bi, c2 int32
	var c3, c4, v, c5, c6, h, bj, bk, bl, bm, bn, bo, bp, c7, c8, bq int32
	var c9, da, db, dc, dd, de, df, br, bs, dg, dh, di, dj, bt, ah, J int32
	var K, L, bu, ai, bv, aj, ak, bw, w, x, bx, by, C, bz, bA, bB int32
	var bC, y, D, o, bD, bE, bF, bG, f, bH, z, A, bI, bJ, i, N int32
	var bK, bL, O, bM, bN, P, bO, bP, E, Q, dk, dl, dm, R, bQ, bR int32
	var S, bS, bT, T, bU, bV, bW, F int32
	var dn, do int64
	_, _, _ = b2, dc, dm
	al = 0
	bX = m.G0
	b = bX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	am = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == al {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+16)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bW = m.G1
	Fn9448(m, bW+60251, 406, bW+741)
	a = m.M
	F = 0
f:
	m.G0 = b + 112
	return F
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 24710
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Q+98279, b+48)
	a = m.M
	goto d
S:
	E = q + 2
	goto b
T:
	E = q + 3
	goto b
U:
	E = l2 + ad
	goto b
g:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+80, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if c != 0 {
		goto W
	}
	aA = m.G1
	Fn9448(m, aA+60251, 408, aA+741)
	a = m.M
	i = 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		F = i
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		F = i
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		F = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = i
	goto f
w:
	au = 3
	av = l2 & au
	if av == au {
		af = l2
		goto X
	}
	ac = b + 96 + l2<<2
	ad = 0
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 == 0 {
		goto U
	}
	ae = ad + 1
	if av^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Y
	}
	af = l2 + ae
X:
	if uint32(l2) < 3 {
		goto g
	}
	p = b + 96 + af<<2
	q = af
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b6 == 0 {
		E = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b7 != 0 {
		goto aa
	}
	E = q + 1
	goto b
P:
	ab = 0
	b3 = m.G1
	b4 = Fn9537(m, l3, an, b+80, ab, b+96, l2, G, b3+60525, ab)
	a = m.M
	if b4 < ab {
		goto d
	}
	goto w
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto g
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = 0
	bY = m.G1
	bZ = Fn9537(m, l3, an, b+80, X, b+96, l2, G, bY+60525, X)
	a = m.M
	if bZ < X {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto t
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	goto u
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b8 == 0 {
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if b9 == 0 {
		goto T
	}
	aw = q + 4
	if aw != 3 {
		p = p + 16
		q = aw
		goto Z
	}
	goto g
W:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[137])))
	cf = m.Env.PyObject_SetItem(m, e, ce, c)
	a = m.M
	if 0 <= cf {
		goto ah
	}
	y = 0
	D = 408
	o = c
i:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bF = m.G1
	Fn9448(m, bF+60251, D, bF+741)
	a = m.M
	bG = 0
	if y != 0 {
		z = y
		A = bG
		goto j
	}
	i = bG
	goto h
j:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		i = A
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		i = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	goto h
y:
	z = c
	A = 0
	goto j
a:
	bH = m.G1
	Fn9448(m, bH+60251, f, bH+741)
	a = m.M
	goto y
ah:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G17
	if cg != ch {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
	j = c
z:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[138])))
	ck = m.Env.PyObject_SetItem(m, e, cj, j)
	a = m.M
	if 0 <= ck {
		goto aj
	}
	y = c
	D = 409
	o = j
	goto i
ai:
	aC = m.Env.PyObject_Str(m, c)
	a = m.M
	if aC != 0 {
		j = aC
		goto z
	}
	f = 409
	goto a
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G9
	cm = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	if aF == cl {
		goto ak
	}
	cn = m.G28
	if aF != cn {
		goto al
	}
ak:
	co = Fn9573(m, e, aG)
	a = m.M
	d = co
am:
	aH = 410
	if d == 0 {
		f = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
an:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[140])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto ao
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	s = cs
ap:
	if s == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if I == 0 {
		f = aH
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[142])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aU == 0 {
		goto ar
	}
	cy = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	t = cy
as:
	aV = 411
	if t == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cA = m.G5
	if t != cA {
		goto at
	}
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
G:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[143])))
	cH = m.Env.PyObject_SetItem(m, e, cG, k)
	a = m.M
	if 0 <= cH {
		goto au
	}
	y = c
	D = 411
	o = k
	goto i
al:
	cp = m.Env.PyObject_GetItem(m, e, aG)
	a = m.M
	d = cp
	goto am
ao:
	ct = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	s = ct
	goto ap
H:
	y = c
	D = 414
	o = h
	goto i
k:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		z = c
		A = bA
		goto j
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	z = c
	A = bC
	goto j
c:
	bz = m.G1
	Fn9448(m, bz+60251, C, bz+741)
	a = m.M
	goto y
q:
	if w == 0 {
		C = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		C = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		C = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	C = x
	goto c
I:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw
	if bw != 0 {
		w = aj
		x = ak
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = aj
	x = ak
	goto q
r:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		w = K
		x = L
		goto q
	}
	ai = J
	bv = bu
	aj = K
	ak = L
	goto I
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		C = 410
		goto c
	}
	ah = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		goto av
	}
	ai = d
	bv = ah
	aj = 0
	ak = 410
	goto I
ar:
	cz = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	t = cz
	goto as
at:
	cB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[143])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if a2 == 0 {
		goto aw
	}
	cD = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	ag = cD
ax:
	if ag == 0 {
		f = aV
		goto a
	}
	k = ag
	goto G
aw:
	cE = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	ag = cE
	goto ax
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cI = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[142])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a6 == 0 {
		goto ay
	}
	cK = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	l = cK
az:
	if l != 0 {
		goto aA
	}
	f = 412
	goto a
ay:
	cL = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	l = cL
	goto az
aA:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[142])))
	cO = m.Env.PyObject_SetItem(m, e, cN, l)
	a = m.M
	if !(0 <= cO) {
		y = c
		D = 412
		o = l
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[142])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto aB
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	u = cR
aC:
	if u != 0 {
		goto aD
	}
	f = 413
	goto a
aB:
	cS = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	u = cS
	goto aC
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cT = m.G5
	if u == cT {
		goto aE
	}
	cU = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[144])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G9
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[143])))
	if be == cV {
		goto aG
	}
	cX = m.G28
	if be != cX {
		goto aH
	}
aG:
	cY = Fn9573(m, e, bf)
	a = m.M
	n = cY
aI:
	bg = 414
	if n != 0 {
		goto aJ
	}
	J = g
	K = 0
	L = bg
	goto r
aE:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[145])))
	di = m.G5
	dj = m.Env.PyObject_SetItem(m, e, dh, di)
	a = m.M
	if 0 <= dj {
		goto k
	}
	f = 416
	goto a
aH:
	cZ = m.Env.PyObject_GetItem(m, e, bf)
	a = m.M
	n = cZ
	goto aI
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = m.G9
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[142])))
	if bh == c0 {
		goto aK
	}
	c2 = m.G28
	if bh != c2 {
		goto aL
	}
aK:
	c3 = Fn9573(m, e, bi)
	a = m.M
	v = c3
aM:
	if v == 0 {
		J = g
		K = n
		L = bg
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = m.Env.PyObject_VectorcallMethod(m, c6, b+80, int32(-2147483645), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if h != 0 {
		goto aN
	}
	f = 414
	goto a
aL:
	c4 = m.Env.PyObject_GetItem(m, e, bi)
	a = m.M
	v = c4
	goto aM
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G17
	if bp == c7 {
		goto aO
	}
	c8 = m.G5
	if h != c8 {
		bq = m.G1
		c9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
		da = m.G10
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		dc = m.Env.PyErr_Format(m, db, bq+24481, b)
		a = m.M
		goto H
	}
aO:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[145])))
	df = m.Env.PyObject_SetItem(m, e, de, h)
	a = m.M
	if df < 0 {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = d
	K = 0
	L = 410
	goto r
}
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, cw, b, f, ao, ap, j, aq, ar, cx, ad, ae, as, at, au, cy int32
	var cz, k, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Q, aF, R, cA int32
	var cB, cC, c, w, cD, cE, cF, aG, aH, aI, S, af, cG, cH, cI, aJ int32
	var aK, cJ, cK, l, aL, aM, cL, aN, cM, aO, cN, cO, e, aP, aQ, aR int32
	var aS, i, cP, aT, ag, ah, cQ, cR, aU, cS, cT, cU, cV, aV, T, aW int32
	var aX, aY, aZ, a0, a1, a2, cW, ai, cX, H, a3, a4, cY, cZ, c0, a5 int32
	var n, c1, a6, c2, a7, c3, c4, g, a8, a9, c5, ba, c6, bb, c7, c8 int32
	var o, c9, bc, da, bd, db, dc, A, be, bf, dd, de, aj, ak, bg, bh int32
	var bi, bj, bk, bl, I, B, bm, x, bn, bo, bp, bq, br, bs, df, bt int32
	var dg, bu, dh, di, bv, bw, bx, by, dj, al, dk, J, bz, bA, dl, dm int32
	var dn, bB, p, do, bC, dp, bD, dq, dr, h, bE, bF, ds, bG, dt, bH int32
	var du, dv, q, bI, bJ, dw, bK, dx, bL, dy, dz, C, bM, bN, dA, dB int32
	var am, an, bO, bP, bQ, bR, bS, bT, K, D, bU, y, bV, bW, bX, bY int32
	var bZ, b0, dC, b1, dD, b2, dE, dF, b3, b4, b5, b6, b7, b8, U, V int32
	var b9, ca, s, r, t, u, cb, cc, L, E, N, O, cd, ce, W, X int32
	var Y, cf, cg, F, G, Z, aa, ch, ci, d, cj, P, ab, ck, cl, cm int32
	var cn, co, cp, cq, ac, dG, dH, dI, cr, cs, ct, cu, cv, z int32
	var dJ int64
	_, _ = cC, dI
	v = 0
	cw = m.G0
	b = cw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == v {
		z = v
		goto c
	}
	ao = 1
	if ao < l2 {
		goto R
	}
	ap = ao
S:
	j = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if j != 0 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		z = v
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		cq = v
		goto k
	}
	z = v
c:
	m.G0 = b + 80
	return z
b:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	cv = m.G1
	Fn9448(m, cv+12436, 470, cv+741)
	a = m.M
	z = v
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 98896
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, ac+98279, b+32)
	a = m.M
	goto b
k:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = cq
	goto c
T:
	cx = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto o
	}
	if l2 == 0 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
U:
	at = 1
	if l2 < at {
		goto W
	}
	au = at
X:
	cy = m.G1
	cz = Fn9537(m, l3, l1+l2<<2, b+64, f, b+60, au, ad, cy+12525, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz < 0 {
		goto Y
	}
	if 0 < l2 {
		c = k
		goto g
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto Z
	}
	aw = l2
	ax = av
aa:
	if k == 0 {
		goto n
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto aa
	}
	aA = ay
Z:
	if uint32(l2+6) < 7 {
		c = k
		goto g
	}
	aB = aA + -1
ab:
	if k == 0 {
		goto n
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto ab
	}
	c = k
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto ac
	}
	cD = m.G1
	cE = m.G6
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+46286)
	a = m.M
	d = 471
a:
	cj = m.G1
	Fn9448(m, cj+12436, d, cj+741)
	a = m.M
	P = 0
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		z = P
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		z = P
		goto c
	}
	cq = P
	goto k
R:
	ap = l2
	goto S
o:
	if l2 < 1 {
		goto ad
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	c = Q
	goto g
W:
	au = l2
	goto X
Y:
	if k == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 98896
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, R+98279, b)
	a = m.M
	goto b
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[148])))
	af = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	if af != cG {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(S+aJ)))
	if aK == 0 {
		goto r
	}
	cJ = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, aH, -2147483646, 0)
	a = m.M
	l = cJ
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if l != 0 {
		goto aj
	}
	d = 471
	goto a
r:
	cK = m.Env.PyObject_VectorcallDict(m, S, aH, int32(-2147483646), int32(0))
	a = m.M
	l = cK
	goto ai
ag:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cH&8 == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aJ = cI
	goto ah
aj:
	cL = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[150])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aO == 0 {
		goto ak
	}
	cN = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, aN)
	a = m.M
	e = cN
al:
	if e != 0 {
		goto am
	}
	aP = 0
	s = aP
	r = l
	t = 471
	u = aP
d:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s != 0 {
		goto an
	}
	F = u
	G = t
e:
	if F == 0 {
		d = G
		goto a
	}
	Z = F
	aa = G
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		d = aa
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		d = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = aa
	goto a
ak:
	cO = m.Env.PyObject_GetAttr(m, l, aN)
	a = m.M
	e = cO
	goto al
u:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		F = W
		G = Y
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		F = W
		G = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = W
	G = Y
	goto e
f:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if N == 0 {
		F = L
		G = O
		goto e
	}
	W = L
	X = N
	Y = O
	goto u
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aS = 0
	i = m.Env.PyDict_Copy(m, f)
	a = m.M
	if i == 0 {
		L = aS
		E = e
		N = 0
		O = 471
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if aT == 0 {
		goto ap
	}
	ag = 471
	ah = 0
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+15237)
	a = m.M
	if cR != 0 {
		s = e
		r = i
		t = ag
		u = ah
		goto d
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, e, j, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		T = aU
		goto x
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		s = e
		r = i
		t = ag
		u = ah
		goto d
	}
	cT = m.G1
	cU = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+46857)
	a = m.M
	s = e
	r = i
	t = ag
	u = ah
	goto d
x:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	a2 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152])))
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ai, cX)
	a = m.M
	if H == 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		n = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a3 + 1
	n = H
B:
	c1 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[153])))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if a7 == 0 {
		goto ar
	}
	c3 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, n, a6)
	a = m.M
	g = c3
as:
	if g != 0 {
		goto at
	}
	L = aS
	E = n
	N = 0
	O = 472
	goto f
ap:
	aV = m.Env.PyObject_Call(m, e, j, i)
	a = m.M
	if aV != 0 {
		T = aV
		goto x
	}
	s = e
	r = i
	t = 471
	u = 0
	goto d
aq:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto C
	}
	cY = m.G11
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, a4, cZ)
	a = m.M
	if c0 != 0 {
		goto au
	}
	d = 472
	goto a
C:
	a5 = Fn9455(m, ai)
	a = m.M
	if a5 != 0 {
		n = a5
		goto B
	}
	d = 472
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ar:
	c4 = m.Env.PyObject_GetAttr(m, n, a6)
	a = m.M
	g = c4
	goto as
at:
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
	c5 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[154])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bb == 0 {
		goto av
	}
	c7 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	o = c7
aw:
	if o != 0 {
		goto ax
	}
	W = 0
	X = g
	Y = 472
	goto u
av:
	c8 = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	o = c8
	goto aw
ax:
	c9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[155])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bd == 0 {
		goto ay
	}
	db = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, o, bc)
	a = m.M
	A = db
az:
	if A != 0 {
		goto aA
	}
	L = 0
	E = o
	N = g
	O = 472
	goto f
ay:
	dc = m.Env.PyObject_GetAttr(m, o, bc)
	a = m.M
	A = dc
	goto az
aA:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = m.G43
	if dd == de {
		goto aB
	}
	bk = -2147483647
	bl = b + 68
	I = g
	B = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bm = 0
	x = Fn9439(m, I, bl, bk, bm)
	a = m.M
	if B == bm {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if x != 0 {
		goto aD
	}
	d = 472
	goto a
aB:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bk = 2
	bl = b + 64
	I = aj
	B = ak
	goto aC
aD:
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[156])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bu == 0 {
		goto aG
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, x)
	a = m.M
	bv = dh
aH:
	if 0 <= bv {
		goto aI
	}
	U = x
	V = 472
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		d = V
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto a
aG:
	di = m.Env.PyObject_SetAttr(m, c, bt, x)
	a = m.M
	bv = di
	goto aH
aI:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	by = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
	al = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dj, al, dk)
	a = m.M
	if J == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		p = J
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz + 1
	p = J
J:
	do = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[153])))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bD == 0 {
		goto aL
	}
	dq = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, p, bC)
	a = m.M
	h = dq
aM:
	if h != 0 {
		goto aN
	}
	Z = p
	aa = 473
	goto ao
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto K
	}
	dl = m.G11
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bA, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	d = 473
	goto a
K:
	bB = Fn9455(m, al)
	a = m.M
	if bB != 0 {
		p = bB
		goto J
	}
	d = 473
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aL:
	dr = m.Env.PyObject_GetAttr(m, p, bC)
	a = m.M
	h = dr
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	ds = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[154])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bH == 0 {
		goto aP
	}
	du = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	q = du
aQ:
	bI = 473
	bJ = 0
	if q != 0 {
		goto aR
	}
	s = bJ
	r = h
	t = bI
	u = 0
	goto d
aP:
	dv = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	q = dv
	goto aQ
aR:
	dw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[157])))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bL == 0 {
		goto aS
	}
	dy = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, q, bK)
	a = m.M
	C = dy
aT:
	if C == 0 {
		s = bJ
		r = h
		t = bI
		u = q
		goto d
	}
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
	dA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = m.G43
	if dA == dB {
		goto aU
	}
	bS = -2147483647
	bT = b + 68
	K = h
	D = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bU = 0
	y = Fn9439(m, K, bT, bS, bU)
	a = m.M
	if D == bU {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if y != 0 {
		goto aW
	}
	d = 473
	goto a
aS:
	dz = m.Env.PyObject_GetAttr(m, q, bK)
	a = m.M
	C = dz
	goto aT
aU:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
aY:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bS = 2
	bT = b + 64
	K = am
	D = an
	goto aV
aW:
	dC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[158])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if b2 == 0 {
		goto aZ
	}
	dE = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, b1, y)
	a = m.M
	b3 = dE
a0:
	if 0 <= b3 {
		goto a1
	}
	U = y
	V = 473
	goto aJ
aZ:
	dF = m.Env.PyObject_SetAttr(m, c, b1, y)
	a = m.M
	b3 = dF
	goto a0
a1:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		P = b6
		goto p
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	P = b8
	goto p
an:
	L = u
	E = s
	N = 0
	O = t
	goto f
}
func Fn9935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, b, a3, c3, W, a4, aI, a5, aJ, a6, aK, c4, c5, aL, a7, aM int32
	var a8, X, c6, c7, c8, aN, c9, da, a9, aO, aP, ba, db, bb, bc, aQ int32
	var E, F, dc, dd, de, df, bd, k, Y, G, be, dg, dh, Z, bf, bg int32
	var bh, bi, l, di, bj, dj, bk, dk, dl, h, bl, aR, bm, dm, dn, bn int32
	var bo, bp, bq, br, aa, bs, do, bt, dp, aS, ab, ac, ad, bu, ae, c int32
	var I, bv, f, g, o, dq, dr, bw, ds, aT, bx, aU, by, bz, aV, aW int32
	var bA, bB, dt, du, dv, aX, bC, bD, dw, bE, dx, bF, dy, dz, bG, bH int32
	var bI, bJ, d, J, bK, dA, dB, bL, bM, af, bN, dC, bO, aY, bP, bQ int32
	var K, dD, dE, dF, dG, bR, bS, bT, dH, dI, dJ, ag, bU, aZ, bV, bW int32
	var a0, bX, L, N, bY, bZ, j, b0, b1, dK, a1, u, O, dL, dM, b2 int32
	var b3, b4, b5, b6, e, i, b7, b8, b9, ca, cb, cc, dN, dO, H, cd int32
	var ce, cf, cg, ch, n, ci, cj, ck, ah, cl, dP, dQ, cm, cn, co, cp int32
	var cq, cr, cs, ct, dR, cu, cv, dS, dT, dU, p, q, r, s, t, a2 int32
	var cw, cx, ai, aj, ak, al, am, cy, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, cz, cA, v, w, x, y, z, A, cB, cC int32
	var cD, cE, cF, cG, P, Q, R, cH, aB, B, C, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, S, aC, D, cR, cS, aD, cT, cU, aE, cV, cW, T int32
	var aF, dV, dW, dX, aG, cX, cY, aH, cZ, c0, c1, U, V int32
	var dY int64
	_, _, _, _, _ = c8, dG, dJ, dU, dX
	c2 = m.G0
	b = c2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	dY = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	if l3 == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto c
	}
	if W == 0 {
		goto w
	}
	a4 = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 88238
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 24710
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+98279, b+48)
	a = m.M
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	c1 = m.G1
	Fn9771(m, c1+88216, 451, c1+2156)
	a = m.M
	U = 0
	V = b
e:
	m.G0 = V + 128
	return U
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF + 88238
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aF+98279, b+80)
	a = m.M
	goto c
W:
	T = E + 2
	goto b
X:
	T = E + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	if Y == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 2
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	Z = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if Z != 0 {
		goto Y
	}
	cO = 456
	cP = k
Z:
	cQ = m.G1
	Fn9771(m, cQ+88216, cO, cQ+2156)
	a = m.M
	S = 0
	aC = cP
	D = b
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(D)+120))
	if aD == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(D)+124))
	if aE == 0 {
		U = S
		V = D
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		U = S
		V = D
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cW
	if cW != 0 {
		U = S
		V = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	U = S
	V = D
	goto e
B:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aQ = l2
		goto ab
	}
	aO = l2
	aP = b + 120 + l2<<2
	ba = a9
ac:
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	if db == 0 {
		T = aO
		goto b
	}
	bb = aO + 1
	bc = ba + -1
	if bc != 0 {
		aO = bb
		aP = aP + 4
		ba = bc
		goto ac
	}
	aQ = bb
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	E = aQ
	F = b + 120 + aQ<<2
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if dc == 0 {
		T = E
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dd != 0 {
		goto ae
	}
	T = E + 1
	goto b
T:
	aN = 0
	c9 = m.G1
	da = Fn9873(m, l3, a4, b+104, aN, b+120, l2, W, c9+88238, aN)
	a = m.M
	if da < aN {
		goto c
	}
	goto B
w:
	if l2 != 2 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a7 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto f
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = 0
	c4 = m.G1
	c5 = Fn9873(m, l3, a4, b+104, aK, b+120, l2, W, c4+88238, aK)
	a = m.M
	if c5 < aK {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	goto x
ae:
	de = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if de == 0 {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if df == 0 {
		goto X
	}
	bd = E + 4
	if bd != 2 {
		E = bd
		F = F + 16
		goto ad
	}
	goto f
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		cO = 457
		cP = Z
		goto Z
	}
	di = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[162])))
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bk == 0 {
		goto aj
	}
	dk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, G, bj)
	a = m.M
	h = dk
ak:
	if h != 0 {
		goto al
	}
	bl = m.G1
	Fn9771(m, bl+88216, 458, bl+2156)
	a = m.M
	aR = 0
	aB = aR
	B = aR
	C = aR
m:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if B == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	S = aB
	aC = Z
	D = b
	goto aa
aj:
	dl = m.Env.PyObject_GetAttr(m, G, bj)
	a = m.M
	h = dl
	goto ak
al:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = m.G20
	if bm == dm {
		goto am
	}
	dn = m.G21
	if bm != dn {
		goto an
	}
am:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn <= 1073741823 {
		goto ao
	}
	ae = 0
	c = h
	I = 0
p:
	bv = 0
	f = bv
	g = bv
	o = ae
g:
	if I != 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != dr {
		goto aq
	}
	if bw <= o {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ds+o<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bx < 1073741824 {
		bz = bx
		aV = aT
		goto E
	}
	aW = aT
F:
	d = aW
	J = o + 1
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G21
	if bK == dA {
		goto as
	}
	dB = m.G20
	if bK != dB {
		goto at
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		K = bL
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		bO = bM
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dC
au:
	aY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bP <= 1073741823 {
		bW = af
		a0 = aY
		bX = bP
		goto H
	}
	L = af
	N = aY
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = L
		i = N
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b4 = L
		b5 = d
		b6 = N
		goto J
	}
	e = L
	i = N
i:
	if f == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
av:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	H = m.Env.PyObject_VectorcallMethod(m, dO, b+104, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if H != 0 {
		goto aw
	}
	cq = 459
ax:
	ai = e
	aj = i
	ak = cq
	al = c
	am = 0
s:
	cy = 0
	an = cy
	ao = ai
	ap = cy
	aq = aj
	ar = ak
	as = al
	at = am
L:
	if as == 0 {
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = at
		goto t
	}
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = at
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cA
	if cA != 0 {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = au
	w = av
	x = aw
	y = ax
	z = ay
	A = aA
t:
	if v == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if A == 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		P = w
		Q = y
		R = z
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = w
	Q = y
	R = z
j:
	cH = m.G1
	Fn9771(m, cH+88216, R, cH+2156)
	a = m.M
	aB = 0
	B = P
	C = Q
	goto m
a:
	a2 = 0
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ai = p
	aj = r
	ak = s
	al = t
	am = a2
	goto s
M:
	if 1073741823 < aS {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	bu = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto p
an:
	bq = 458
	br = 0
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto az
	}
	bs = 0
	p = br
	q = h
	r = bs
	s = bq
	t = bs
	goto a
ao:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	bp = 0
	aS = bo
	ab = bp
	ac = h
	ad = bp
	goto M
az:
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bt == 0 {
		p = br
		q = h
		r = 0
		s = bq
		t = aa
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = dp
	ab = -1
	ac = aa
	ad = bt
	goto M
N:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dR = Fn9908(m)
	a = m.M
	if dR != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	cu = m.G1
	if u != 0 {
		goto aB
	}
	cv = 24710
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cu+49421, b+32)
	a = m.M
aA:
	an = u
	ao = f
	ap = 0
	aq = g
	ar = 458
	as = c
	at = 0
	goto L
aD:
	p = e
	q = co
	r = i
	s = cp
	t = c
	goto a
h:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dw = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[162])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bF == 0 {
		goto aE
	}
	dy = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, G, bE, l)
	a = m.M
	bG = dy
aF:
	if 0 <= bG {
		goto aG
	}
	P = f
	Q = g
	R = 461
	goto j
ap:
	bA = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bA != 0 {
		d = bA
		J = o
		goto ar
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto h
	}
	dt = m.G22
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = Fn9795(m, bB, du)
	a = m.M
	if dv != 0 {
		goto aH
	}
	aX = 0
	au = aX
	av = f
	aw = aX
	ax = g
	ay = 458
	az = c
	aA = aX
	goto ay
E:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
	aW = aV
	goto F
aq:
	if bw <= o {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		aW = aU
		goto F
	}
	bz = by
	aV = aU
	goto E
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aE:
	dz = m.Env.PyObject_SetAttr(m, G, bE, l)
	a = m.M
	bG = dz
	goto aF
aG:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aB = bH
		B = f
		C = g
		goto m
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aB = bJ
	B = f
	C = g
	goto m
J:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b4
	i = b6
	goto i
at:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
	L = bW
	N = a0
	goto I
aJ:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= bV {
		L = ag
		N = aZ
		goto I
	}
	bW = ag
	a0 = aZ
	bX = bV
	goto H
G:
	if K < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G25
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+98363, b)
	a = m.M
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aJ
	}
	K = bQ
	goto G
aL:
	bR = 458
	if K < 0 {
		p = f
		q = d
		r = g
		s = bR
		t = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bS = m.G1
	if K == 1 {
		goto aM
	}
	bT = 24710
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dH = m.G25
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bS+49421, b+16)
	a = m.M
	p = f
	q = d
	r = g
	s = bR
	t = c
	goto a
aM:
	bT = 98896
	goto aN
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	u = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		cr = 0
		goto N
	}
	O = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if O == 0 {
		cr = 1
		goto N
	}
	dL = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dM = Fn9907(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		an = u
		ao = f
		ap = O
		aq = g
		ar = 458
		as = c
		at = j
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		e = u
		i = O
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		e = u
		i = O
		goto i
	}
	b4 = u
	b5 = j
	b6 = O
	goto J
aw:
	cf = Fn9925(m, H, Z)
	a = m.M
	if 0 <= cf {
		goto aO
	}
	co = H
	cp = 459
aP:
	goto aD
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if cf == 0 {
		f = e
		g = i
		o = J
		goto g
	}
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		cq = 460
		goto ax
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ck <= ah {
		goto S
	}
	if ah <= ck>>1 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cl + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+ah<<2))) = n
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		f = e
		g = i
		o = J
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		f = e
		g = i
		o = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = e
	g = i
	o = J
	goto g
S:
	dQ = m.Env.PyList_Append(m, l, n)
	a = m.M
	if dQ != -1 {
		goto aT
	}
	co = n
	cp = 460
	goto aP
aB:
	cv = 98896
	goto aC
}
func Fn9944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, dh, b, a3, aC, aD, a4, aE, a5, aF, a6, aG, di, dj, a7, dk int32
	var a8, dl, a9, V, dm, aH, dn, W, ba, aI, aJ, bb, aK, bc, do, bd int32
	var dp, be, F, dq, bf, bg, dr, ds, dt, q, j, X, B, aL, du, dv int32
	var C, bh, bi, bj, bk, dw, bl, dx, bm, dy, dz, h, bn, dA, dB, bo int32
	var bp, bq, br, bs, Y, bt, dC, bu, dD, aM, Z, aa, ab, bv, ac, c int32
	var G, bw, f, r, g, dE, dF, bx, dG, aN, by, aO, bz, bA, aP, aQ int32
	var bB, bC, dH, dI, dJ, aR, bD, bE, bF, d, bG, bH, dK, dL, bI, bJ int32
	var ad, bK, dM, bL, aS, bM, bN, H, dN, dO, dP, dQ, bO, bP, bQ, dR int32
	var dS, dT, ae, bR, aT, bS, bT, aU, bU, I, J, bV, bW, i, bX, bY int32
	var dU, aV, p, K, dV, dW, bZ, b0, b1, b2, b3, e, n, b4, b5, b6 int32
	var b7, b8, b9, dX, dY, D, ca, cb, cc, cd, ce, cf, dZ, cg, d0, ch int32
	var d1, d2, k, ci, cj, d3, d4, ck, cl, cm, aW, cn, co, cp, cq, cr int32
	var aX, aY, cs, ct, cu, cv, cw, cx, d5, cy, cz, d6, d7, d8, o, s int32
	var t, u, v, cA, cB, cC, cD, cE, cF, cG, cH, L, N, O, P, Q int32
	var R, S, af, ag, ah, ai, aj, ak, al, cI, cJ, w, am, x, an, ao int32
	var y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, at, cX, cY, E, l, z, A, cZ, c0, c1 int32
	var c2, au, c3, c4, av, c5, c6, aw, c7, c8, c9, ax, d9, ea, eb, ay int32
	var da, db, az, dc, dd, aA, de, df, dg, T, U int32
	var ec, ed int64
	_, _, _, _, _, _ = dq, dt, dQ, dT, d8, eb
	aB = 0
	dh = m.G0
	b = dh - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	if l3 == aB {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 14739
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24710
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	bf = F + 5792
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 2 {
		goto ab
	}
	bg = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, F+98279, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dg = m.G1
	Fn9771(m, dg+14717, 506, dg+2156)
	a = m.M
	T = b
	U = 0
d:
	m.G0 = T + 144
	return U
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ay == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 14739
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 24710
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ax+98279, b+80)
	a = m.M
	goto g
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 2
B:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	C = m.Env.PyObject_VectorcallMethod(m, dv, b+112, int32(-2147483647), aL)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if C != 0 {
		goto ad
	}
	cQ = j
	cR = 512
ae:
	cS = aL
	cT = cQ
	cU = cR
	cV = 0
af:
	cW = m.G1
	Fn9771(m, cW+14717, cU, cW+2156)
	a = m.M
	aZ = cS
	a0 = cT
	a1 = 0
	a2 = cV
ag:
	if aZ == 0 {
		E = a0
		l = b
		z = a1
		A = a2
		goto j
	}
	ap = aZ
	aq = a0
	ar = b
	as = a1
	at = a2
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = aq
	l = ar
	z = as
	A = at
j:
	if A == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	au = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if au == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if av == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if aw == 0 {
		T = l
		U = z
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		T = l
		U = z
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		T = l
		U = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = l
	U = z
	goto d
w:
	switch l2 + -2 {
	case 0:
		aI = aB
		goto E
	case 1:
		goto ai
	default:
		goto Y
	}
x:
	aG = 0
	di = m.G1
	dj = Fn9873(m, l3, l1+l2<<2, b+112, aG, b+128, l2, aC, di+14739, aG)
	a = m.M
	if dj < aG {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		V = a7
		goto aj
	}
	dk = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto ak
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
ak:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	V = a9
aj:
	if 1 < uint32(l2) {
		q = V
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if dm == 0 {
		c9 = l2
		goto A
	}
	aH = l2 + 1
	if aH == 2 {
		q = V
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+128+aH<<2)))
	if dn == 0 {
		c9 = aH
		goto A
	}
	q = V
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	goto y
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	goto z
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	if aI != 0 {
		q = aI
		goto b
	}
	do = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bd {
		goto aq
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bd + 1
aq:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	q = be
	goto b
ai:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aI = W
	goto E
Z:
	bf = F + 6863
	goto aa
ab:
	bg = 2
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dw = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[162])))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bm == 0 {
		goto as
	}
	dy = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, B, bl)
	a = m.M
	h = dy
at:
	if h != 0 {
		goto au
	}
	cQ = C
	cR = 513
	goto ae
as:
	dz = m.Env.PyObject_GetAttr(m, B, bl)
	a = m.M
	h = dz
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G20
	if bn == dA {
		goto av
	}
	dB = m.G21
	if bn != dB {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo <= 1073741823 {
		goto ax
	}
	ac = 0
	c = h
	G = 0
n:
	bw = 0
	f = bw
	r = ac
	g = bw
ay:
	if G != 0 {
		goto az
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE != dF {
		goto aA
	}
	if bx <= r {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dG+r<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if by < 1073741824 {
		bA = by
		aP = aN
		goto G
	}
	aQ = aN
H:
	d = aQ
	bG = r + 1
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G21
	if bH == dK {
		goto aC
	}
	dL = m.G20
	if bH != dL {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI != 2 {
		H = bI
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		bL = bJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = dM
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bM <= 1073741823 {
		bT = ad
		aU = aS
		bU = bM
		goto J
	}
	I = ad
	J = aS
K:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		e = I
		n = J
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = I
		b2 = d
		b3 = J
		goto L
	}
	e = I
	n = J
f:
	if f == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aF:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	D = m.Env.PyObject_VectorcallMethod(m, dY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	cc = 0
	if D != 0 {
		goto aG
	}
	aX = 514
	aY = cc
N:
	cs = 0
	L = cs
	N = aX
	O = c
	P = cs
	Q = e
	R = n
	S = aY
q:
	if O == 0 {
		w = L
		am = N
		x = P
		an = Q
		ao = R
		y = S
		goto r
	}
	af = L
	ag = N
	ah = O
	ai = P
	aj = Q
	ak = R
	al = S
aH:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	w = af
	am = ag
	x = ai
	an = aj
	ao = ak
	y = al
r:
	if w == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cS = an
	cT = C
	cU = am
	cV = ao
	goto af
O:
	L = cC
	N = cD
	O = cE
	P = cF
	Q = cG
	R = cH
	S = 0
	goto q
a:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cC = 0
	cD = s
	cE = t
	cF = 0
	cG = u
	cH = v
	goto O
Q:
	if 1073741823 < aM {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	bv = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = Z
	c = aa
	G = ab
	goto n
aw:
	br = 513
	bs = 0
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if Y != 0 {
		goto aI
	}
	bt = 0
	o = h
	s = br
	t = bt
	u = bs
	v = bt
	goto a
ax:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	bq = 0
	aM = bp
	Z = bq
	aa = h
	ab = bq
	goto Q
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	if bu == 0 {
		o = h
		s = br
		t = Y
		u = bs
		v = 0
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dD
	Z = -1
	aa = Y
	ab = bu
	goto Q
R:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto S
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cw = 0
	cx = 513
	d5 = Fn9908(m)
	a = m.M
	if d5 != 0 {
		cC = p
		cD = cx
		cE = c
		cF = cw
		cG = f
		cH = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cy = m.G1
	if p != 0 {
		goto aJ
	}
	cz = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy + cz
	d6 = m.G25
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cy+49421, b+64)
	a = m.M
	L = p
	N = cx
	O = c
	P = cw
	Q = f
	R = g
	S = 0
	goto q
aL:
	dZ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[165])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if ch == 0 {
		goto aM
	}
	d1 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, B, cg)
	a = m.M
	k = d1
aN:
	ci = 515
	if k == 0 {
		aX = ci
		aY = cc
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = 0
	cl = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483645), ck)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto v
	}
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		co = aW
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto v
	}
	co = cn
aP:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if cl == 0 {
		aX = ci
		aY = ck
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	ap = e
	aq = C
	ar = b
	as = cl
	at = n
	goto ah
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
aQ:
	aZ = f
	a0 = C
	a1 = q
	a2 = g
	goto ag
az:
	bB = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bB != 0 {
		d = bB
		bG = r
		goto aB
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto e
	}
	dH = m.G22
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = Fn9795(m, bC, dI)
	a = m.M
	if dJ != 0 {
		goto aR
	}
	aR = 0
	af = aR
	ag = 513
	ah = c
	ai = aR
	aj = f
	ak = g
	al = aR
	goto aH
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bA + 1
	aQ = aP
	goto H
aA:
	if bx <= r {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		aQ = aO
		goto H
	}
	bA = bz
	aP = aO
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	e = b1
	n = b3
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aS
	}
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	I = bT
	J = aU
	goto K
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bS {
		I = ae
		J = aT
		goto K
	}
	bT = ae
	aU = aT
	bU = bS
	goto J
I:
	if H < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dN = m.G1
	dO = m.G25
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+98363, b+32)
	a = m.M
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 2 {
		goto aT
	}
	H = bN
	goto I
aV:
	bO = 513
	if H < 0 {
		o = d
		s = bO
		t = c
		u = f
		v = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	bP = m.G1
	if H == 1 {
		goto aW
	}
	bQ = 24710
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP + bQ
	dR = m.G25
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, bP+49421, b+48)
	a = m.M
	o = d
	s = bO
	t = c
	u = f
	v = g
	goto a
aW:
	bQ = 98896
	goto aX
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	p = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == 0 {
		ct = 0
		goto R
	}
	K = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		ct = 1
		goto R
	}
	dV = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dW = Fn9907(m, dV, 2)
	a = m.M
	if !(0 <= dW) {
		L = p
		N = 513
		O = c
		P = K
		Q = f
		R = g
		S = i
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		e = p
		n = K
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		e = p
		n = K
		goto f
	}
	b1 = p
	b2 = i
	b3 = K
	goto L
aG:
	cd = Fn9895(m, D, C)
	a = m.M
	if !(0 <= cd) {
		o = D
		s = 514
		t = c
		u = e
		v = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if cd == 0 {
		f = e
		r = bG
		g = n
		goto ay
	}
	goto aL
aM:
	d2 = m.Env.PyObject_GetAttr(m, B, cg)
	a = m.M
	k = d2
	goto aN
aJ:
	cz = 98896
	goto aK
}
