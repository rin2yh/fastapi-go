//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p99"
	"unsafe"
)

func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, n, b, as, at, w, au, av, aw, h, K, ax, ay, az, L, o int32
	var aA, aB, N, O, x, p, aC, P, q, y, Q, R, aD, i, z, d int32
	var aE, S, aF, A, T, B, U, C, V, D, W, j, E, X, Y, aG int32
	var aH, aI, Z, r, l, aa, s, ab, ac, aJ, c, aK, aL, F, ad, aM int32
	var aN, aO, aP, ae, aQ, e, G, af, ag, ah, ai, H, t, aj, ak, k int32
	var al, am, an, ao, ap, I, f, g, u, aR, aq, v, J int32
	_ = az
	ar = m.G0
	n = ar - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
g:
	m.G0 = n + 16
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	J = v
	goto g
a:
	Fn236(m, g)
	a = m.M
	u = 0
	Fn236(m, u)
	a = m.M
	Fn236(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aR == u {
		v = u
		goto b
	}
	aq = m.G1
	Fn474(m)
	a = m.M
	Fn277(m, aq+37049, 901, aq+2009)
	a = m.M
	v = u
	goto b
d:
	f = I
	g = 0
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		v = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	v = ap
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if s == 0 {
		c = r
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		c = r
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aJ
j:
	aK = m.G5
	if c != aK {
		goto u
	}
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		H = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	H = aN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = H
	goto g
l:
	X = m.T0[E].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		Z = W
		r = X
		l = j
		aa = E
		goto i
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = j
		goto c
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn276(m, Y, aH)
	a = m.M
	if aI != 0 {
		goto s
	}
	f = 0
	g = j
	goto a
f:
	aE = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != aE {
		goto v
	}
	if S <= i {
		k = d
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aF+i<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T < 1073741824 {
		C = A
		V = T
		goto m
	}
	D = A
n:
	Z = i + 1
	r = D
	l = d
	aa = 0
	goto i
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if l2 == y {
		f = y
		g = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		W = Q
		j = q
		E = R
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = Q
	z = aD
	d = q
	goto f
q:
	at = m.G5
	if l2 == at {
		goto w
	}
	w = 0
	if l2 == w {
		I = w
		goto d
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38691)
	a = m.M
	I = w
	goto d
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = K + 97778
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, K+10539, n)
		a = m.M
		L = 0
		f = L
		g = L
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = m.G11
	if o == aA {
		goto x
	}
	aB = m.G13
	if o != aB {
		goto y
	}
x:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		i = N
		z = o
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	i = N
	z = o
	d = h
	goto f
y:
	x = 0
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == x {
		I = x
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if P == 0 {
		f = x
		g = p
		goto a
	}
	W = -1
	j = p
	E = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	D = C
	goto n
v:
	if S <= i {
		k = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+i<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		D = B
		goto n
	}
	C = B
	V = U
	goto m
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G33
	if aO != aP {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	e = c
o:
	G = 0
	if e == G {
		f = G
		g = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af != -1 {
		goto A
	}
	f = e
	g = l
	goto a
z:
	aQ = m.Env.PyObject_Str(m, c)
	a = m.M
	e = aQ
	goto o
A:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ai = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if ai == 0 {
		f = G
		g = l
		goto a
	}
	H = ai
	goto k
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cs, b, ct, ad, ae, az, af, cu, cv, l, F, cw, cx, cy, G int32
	var aA, f, aB, aC, cz, ag, cA, s, aD, H, cB, cC, cD, aE, aF, aG int32
	var cE, cF, cG, aH, i, cH, cI, ah, ai, aI, aJ, aK, aL, aM, t, q int32
	var aN, aO, c, aP, aQ, aR, aS, aT, cJ, aj, cK, u, aU, aV, cL, cM int32
	var cN, aW, j, cO, cP, ak, al, aX, aY, aZ, a0, a1, v, r, a2, d int32
	var a3, a4, a5, a6, a7, cQ, cR, a8, a9, I, ba, cS, bb, am, bc, bd int32
	var w, cT, cU, cV, cW, be, bf, bg, cX, cY, cZ, J, bh, an, bi, bj int32
	var ao, bk, x, y, bl, bm, h, bn, bo, c0, ap, n, z, c1, c2, bp int32
	var bq, br, bs, bt, e, g, bu, bv, bw, bx, by, bz, c3, c4, c5, c6 int32
	var c7, c8, c9, A, da, db, K, bA, bB, bC, bD, bE, bF, dc, bG, dd int32
	var bH, de, df, k, bI, bJ, bK, dg, dh, di, dj, dk, dl, dm, o, bL int32
	var bM, dn, bN, do, bO, dp, dq, bP, bQ, bR, bS, L, bT, bU, bV, B int32
	var aq, ar, as, bW, bX, bY, bZ, b0, b1, dr, b2, b3, ds, dt, du, b4 int32
	var b5, b6, b7, at, au, av, N, aw, ax, b8, b9, O, P, Q, R, S int32
	var ca, cb, T, U, p, V, cc, cd, ce, cf, W, X, Y, cg, Z, aa int32
	var ch, C, ci, cj, ck, cl, cm, D, ab, cn, co, ac, cp, cq, cr, E int32
	var dv int64
	_, _, _, _, _, _, _ = cy, cD, cW, cZ, c7, dk, du
	ay = 0
	cs = m.G0
	b = cs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ct = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	if l3 == ay {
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
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 68732
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 106588
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, H+105968, b+80)
	a = m.M
a:
	cr = m.G1
	Fn778(m, cr+68705, 1791, cr+2244)
	a = m.M
	E = 0
b:
	m.G0 = b + 144
	return E
r:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		E = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		E = D
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		E = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto b
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if C == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = ch
	ab = ci
	goto r
c:
	ch = 0
	C = Z
	ci = aa
	goto t
d:
	cg = m.G1
	Fn778(m, cg+68705, W, cg+2244)
	a = m.M
	Z = X
	aa = Y
	goto c
h:
	W = 1800
	X = 0
	Y = f
	goto d
W:
	cf = m.G1
	Fn778(m, cf+68705, 1800, cf+2244)
	a = m.M
	Z = 0
	aa = f
	goto c
e:
	if p == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ce = m.G1
	Fn778(m, ce+68705, V, ce+2244)
	a = m.M
	Z = T
	aa = U
	goto c
v:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = P
	U = Q
	p = R
	V = S
	goto e
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if at == 0 {
		T = au
		U = av
		p = aw
		V = ax
		goto e
	}
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	goto v
y:
	at = b5
	au = 0
	av = f
	N = n
	aw = b6
	ax = b7
	goto w
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	dr = Fn1032(m)
	a = m.M
	if dr != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b2 = m.G1
	if n != 0 {
		goto Y
	}
	b3 = 29034
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2 + b3
	ds = m.G34
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, b2+55203, b+64)
	a = m.M
X:
	if n == 0 {
		goto W
	}
	b4 = 0
	b5 = b4
	b6 = b4
	b7 = 1800
	goto y
j:
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bY = m.G1
	Fn778(m, bY+68705, as, bY+2244)
	a = m.M
	Z = aq
	aa = ar
	goto c
C:
	B = k
	aq = e
	ar = g
	as = 1802
	goto j
k:
	bV = m.G1
	Fn778(m, bV+68705, 1799, bV+2244)
	a = m.M
	D = 0
	ab = f
	goto r
l:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G32
	if cH == cI {
		goto aa
	}
	aM = b + 140
	t = i
	q = 0
	aN = -2147483648
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	c = Fn770(m, t, aM, aN)
	a = m.M
	if q == aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c == 0 {
		goto k
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, aj, cK)
	a = m.M
	if u == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		j = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
	j = u
E:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G32
	if cO == cP {
		goto ad
	}
	a1 = b + 140
	v = j
	r = 0
	a2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	d = Fn770(m, v, a1, a2)
	a = m.M
	if r == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if d == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G13
	if a7 == cQ {
		goto af
	}
	cR = m.G11
	if a7 != cR {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != 2 {
		w = a8
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		bb = a9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cS
ah:
	am = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc <= 1073741823 {
		bj = I
		ao = am
		bk = bc
		goto H
	}
	x = I
	y = am
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		e = x
		g = y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		br = d
		bs = x
		bt = y
		goto J
	}
	e = x
	g = y
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto ak
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+71074, b)
	a = m.M
al:
	O = c
	P = e
	Q = g
	R = 0
	S = 1801
	goto v
am:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto an
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aG, cF)
	a = m.M
	if cG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aH = Fn781(m, ag)
	a = m.M
	if aH == 0 {
		goto k
	}
	i = aH
	goto l
ao:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
ap:
	aC = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if s == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	i = s
	goto l
p:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	f = G
	goto o
q:
	af = 0
	cu = m.G1
	cv = Fn924(m, l3, l1+l2<<2, b+136, af, b+132, l2, ad, cu+68732, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cv < af {
		goto ao
	}
	if l2 != 0 {
		f = l
		goto o
	}
	if l != 0 {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F + 68732
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F + 106588
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+105968, b+112)
	a = m.M
	goto a
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	goto q
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto L
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	aM = b + 136
	t = ah
	q = ai
	aN = 1
	goto ab
ac:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto au
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cN == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aW = Fn781(m, aj)
	a = m.M
	if aW == 0 {
		goto h
	}
	j = aW
	goto E
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	a1 = b + 136
	v = ak
	r = al
	a2 = 2
	goto ae
J:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bs
	g = bt
	goto f
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	n = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto ay
	}
	bZ = 0
	goto z
O:
	B = d
	aq = 0
	ar = f
	as = 1800
	goto j
ag:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ax
	}
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 1
	x = bj
	y = ao
	goto I
az:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= bi {
		x = J
		y = an
		goto I
	}
	bj = J
	ao = an
	bk = bi
	goto H
G:
	if w < 3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cT = m.G1
	cU = m.G34
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+106052, b+32)
	a = m.M
	goto O
af:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd == 2 {
		goto az
	}
	w = bd
	goto G
aB:
	be = 0
	if w < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 29034
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + bg
	cX = m.G34
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, bf+55203, b+48)
	a = m.M
aC:
	B = d
	aq = be
	ar = f
	as = 1800
	goto j
aD:
	bg = 106588
	goto aE
ay:
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		bZ = 1
		goto z
	}
	c1 = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c2 = Fn1035(m, c1, 2)
	a = m.M
	if !(0 <= c2) {
		b5 = z
		b6 = h
		b7 = 1800
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		e = n
		g = z
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		e = n
		g = z
		goto f
	}
	br = h
	bs = n
	bt = z
	goto J
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	K = m.Env.PyObject_VectorcallMethod(m, db, b+136, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if K != 0 {
		goto aG
	}
	W = 1801
	X = e
	Y = g
	goto d
ak:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[6])))
	A = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	if A != 0 {
		goto aF
	}
	goto al
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7])))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bH == 0 {
		goto aH
	}
	de = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	k = de
aI:
	if k != 0 {
		goto aJ
	}
	W = 1802
	X = e
	Y = g
	goto d
aH:
	df = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	k = df
	goto aI
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bJ == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK != 0 {
		goto aL
	}
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = m.G1
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+71074, b+16)
	a = m.M
	goto C
aL:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[6])))
	o = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, dm)
	a = m.M
	if o == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[7])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bO == 0 {
		goto aM
	}
	dp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dp
aN:
	bQ = 0
	if bQ <= bP {
		goto aO
	}
	at = 0
	au = e
	av = g
	N = o
	aw = bQ
	ax = 1802
	goto w
aM:
	dq = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dq
	goto aN
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		W = 1803
		X = e
		Y = g
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	ch = L
	C = e
	ci = g
	goto t
Y:
	b3 = 106588
	goto Z
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 106588
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+105968, b+32)
	a = m.M
c:
	ce = m.G1
	Fn778(m, ce+5853, 2360, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn778(m, b4+5853, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	k = Fn767(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2371
	goto a
g:
	aN = m.G1
	Fn778(m, aN+5853, 2369, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn770(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn781(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[8])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn924(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+5880, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 5880
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 106588
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+105968, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2370
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn778(m, b1+5853, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2375
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2376
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71074, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+28805, b)
	a = m.M
	Z = l
	ar = 2372
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2373
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[11])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2371
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[12])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2372
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn770(m, s, V, W)
	a = m.M
	Fn744(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2371
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn813(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2371
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2374
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn770(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[16])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn770(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2377
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn781(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn781(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 106588
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+105968, b+32)
	a = m.M
c:
	ce = m.G1
	Fn778(m, ce+5893, 2402, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn778(m, b4+5893, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	k = Fn767(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2412
	goto a
g:
	aN = m.G1
	Fn778(m, aN+5893, 2410, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn770(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn781(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn924(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+5920, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 5920
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 106588
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+105968, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2411
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn778(m, b1+5893, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2416
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2417
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71074, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+28805, b)
	a = m.M
	Z = l
	ar = 2413
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2414
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[11])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2412
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2413
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn770(m, s, V, W)
	a = m.M
	Fn744(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2412
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn813(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2412
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2415
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn770(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[16])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn770(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2418
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn781(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn781(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, cz, b, cA, ac, ad, aA, cB, cC, q, P, cD, cE, cF, Q, aB int32
	var c, cG, aC, cH, aD, cI, R, cJ, cK, cL, aE, aF, cM, j, aG, cN int32
	var ae, cO, F, aH, aI, cP, cQ, cR, aJ, k, cS, aK, cT, aL, cU, cV int32
	var r, aM, aN, aO, aP, aQ, aR, aS, aT, cW, aU, cX, aV, cY, cZ, l int32
	var c0, aW, c1, aX, c2, c3, f, aY, aZ, c4, c5, c6, c7, a0, a1, a2 int32
	var a3, a4, a5, c8, af, c9, G, a6, a7, da, db, dc, a8, n, dd, de int32
	var ag, ah, a9, ba, bb, bc, t, H, bd, be, bf, h, bg, bh, bi, bj int32
	var ai, df, dg, dh, di, bk, bl, bm, bn, bo, bp, dj, aj, dk, I, bq int32
	var br, dl, dm, dn, bs, g, do, bt, dp, bu, dq, dr, o, bv, bw, bx int32
	var by, bz, bA, ds, bB, dt, bC, du, dv, u, bD, bE, dw, dx, ak, al int32
	var bF, bG, bH, bI, J, v, bJ, bK, bL, s, bM, bN, bO, bP, bQ, bR int32
	var dy, am, bS, dz, dA, dB, dC, i, dD, bT, dE, bU, dF, dG, p, dH int32
	var dI, bV, dJ, bW, dK, dL, w, dM, bX, bY, dN, dO, an, ao, bZ, b0 int32
	var b1, b2, b3, ap, b4, K, b5, b6, b7, b8, b9, ca, cb, cc, cd, S int32
	var T, U, aq, ar, V, as, ce, cf, L, W, cg, ch, ci, cj, ck, cl int32
	var at, au, av, aw, N, x, y, z, A, cm, cn, co, cp, B, C, D int32
	var X, Y, Z, cq, cr, d, e, cs, ax, ay, aa, ct, cu, cv, E, ab int32
	var cw, cx, cy, O int32
	var dP int64
	_, _ = cF, cL
	az = 0
	cz = m.G0
	b = cz - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	cA = m.G1
	dP = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	if l3 == az {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 22102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 106588
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, R+105968, b)
	a = m.M
b:
	cy = m.G1
	Fn4640(m, cy+22075, 1167, cy+1823)
	a = m.M
	O = 0
c:
	m.G0 = b + 64
	return O
l:
	if j != 0 {
		goto T
	}
	d = 0
	e = 1169
a:
	cs = m.G1
	Fn4640(m, cs+22075, e, cs+1823)
	a = m.M
	ax = d
	ay = 0
U:
	if ax == 0 {
		E = ay
		goto m
	}
	aa = ax
	ct = ay
V:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	E = ct
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		O = E
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		O = E
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		O = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = E
	goto c
W:
	cM = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	j = cM
	goto l
X:
	if q == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
f:
	cG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[21])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aD == 0 {
		goto W
	}
	cI = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	j = cI
	goto l
j:
	if l2 != 1 {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	c = Q
	goto f
k:
	cB = m.G1
	cC = Fn4906(m, l3, l1+l2<<2, b+56, b+52, l2, ac, cB+22102)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cC < 0 {
		goto X
	}
	if l2 != 0 {
		c = q
		goto f
	}
	if q != 0 {
		c = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 22102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 106588
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, P+105968, b+32)
	a = m.M
	goto b
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto k
T:
	aG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23])))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ae, cO)
	a = m.M
	if F == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		k = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
	k = F
o:
	cS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[24])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aL == 0 {
		goto ab
	}
	cU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	r = cU
ac:
	aM = 1169
	if r == 0 {
		S = k
		T = j
		U = aM
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aP = m.Env.PyObject_IsInstance(m, j, r)
	a = m.M
	if aP != -1 {
		goto ad
	}
	aq = 0
	ar = r
	V = j
	as = aM
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	L = 0
	if aq == L {
		at = ar
		au = L
		av = as
		aw = L
		goto af
	}
	W = aq
	cg = ar
	ch = L
	ci = as
	cj = L
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	at = cg
	au = ch
	av = ci
	aw = cj
af:
	if at == 0 {
		B = au
		C = av
		D = aw
		goto e
	}
	N = at
	x = 0
	y = au
	z = av
	A = aw
s:
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if x == 0 {
		B = y
		C = z
		D = A
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		B = y
		C = z
		D = A
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		B = y
		C = z
		D = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	B = y
	C = z
	D = A
e:
	if D == 0 {
		d = B
		e = C
		goto a
	}
	X = B
	Y = C
	Z = D
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		d = X
		e = Y
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		d = X
		e = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = X
	e = Y
	goto a
d:
	aq = S
	ar = 0
	V = T
	as = U
	goto ae
u:
	S = 0
	T = j
	U = 1169
	goto d
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ai
	}
	cP = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aI, cQ)
	a = m.M
	if cR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aJ = Fn4647(m, ae)
	a = m.M
	if aJ == 0 {
		goto u
	}
	k = aJ
	goto o
ab:
	cV = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	r = cV
	goto ac
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if aP == 0 {
		goto g
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[21])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aV == 0 {
		goto aj
	}
	cY = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	l = cY
ak:
	if l != 0 {
		goto al
	}
	d = 0
	e = 1170
	goto a
g:
	cc = 0
	cd = m.Env.PyList_New(m, cc)
	a = m.M
	if cd != 0 {
		E = cd
		goto m
	}
	d = cc
	e = 1173
	goto a
aj:
	cZ = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	l = cZ
	goto ak
al:
	c0 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[25])))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aX == 0 {
		goto am
	}
	c2 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l, aW)
	a = m.M
	f = c2
an:
	if f != 0 {
		goto ao
	}
	bx = l
	by = 0
	bz = 1170
ap:
	bA = 0
	N = bx
	x = bA
	y = by
	z = bz
	A = bA
	goto s
am:
	c3 = m.Env.PyObject_GetAttr(m, l, aW)
	a = m.M
	f = c3
	goto an
x:
	d = 0
	e = 1171
	goto a
aq:
	ds = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[26])))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bC == 0 {
		goto ar
	}
	du = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, o, bB)
	a = m.M
	u = du
as:
	if u != 0 {
		goto at
	}
	N = g
	x = o
	y = bw
	z = bv
	A = 0
	goto s
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	c4 = m.G26
	if f == c4 {
		goto z
	}
	c5 = m.G14
	if f == c5 {
		goto z
	}
	c6 = m.G5
	if f != c6 {
		goto au
	}
z:
	c7 = m.G26
	a2 = base.B2i32(f == c7)
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if a2 != 0 {
		goto g
	}
	a5 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, af, c9)
	a = m.M
	if G == 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		n = G
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
	n = G
B:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = m.G32
	if dd == de {
		goto ax
	}
	t = 0
	H = n
	bd = b + 60
	be = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bf = 0
	h = Fn4636(m, H, bd, be, bf)
	a = m.M
	if t == bf {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ai = 0
	if h != 0 {
		goto az
	}
	d = ai
	e = 1171
	goto a
au:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto av
	}
	S = a0
	T = f
	U = 1170
	goto d
aw:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aA
	}
	da = m.G20
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a7, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a8 = Fn4647(m, af)
	a = m.M
	if a8 == 0 {
		goto x
	}
	n = a8
	goto B
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	t = ah
	H = ag
	bd = b + 56
	be = 2
	goto ay
az:
	df = m.G26
	if h == df {
		goto E
	}
	dg = m.G14
	if h == dg {
		goto E
	}
	dh = m.G5
	if h != dh {
		goto aD
	}
E:
	di = m.G26
	bm = base.B2i32(h == di)
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bm != 0 {
		goto g
	}
	bp = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[28])))
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aj, dk)
	a = m.M
	if I == 0 {
		goto aF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		g = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bq + 1
	g = I
G:
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[21])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bu == 0 {
		goto aG
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	o = dq
aH:
	bv = 1174
	bw = 0
	if o != 0 {
		goto aq
	}
	bx = g
	by = bw
	bz = bv
	goto ap
aD:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aE
	}
	S = bk
	T = h
	U = 1171
	goto d
aF:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto H
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, br, dm)
	a = m.M
	if dn != 0 {
		goto aI
	}
	d = ai
	e = 1174
	goto a
H:
	bs = Fn4647(m, aj)
	a = m.M
	if bs != 0 {
		g = bs
		goto G
	}
	d = ai
	e = 1174
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aG:
	dr = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	o = dr
	goto aH
ar:
	dv = m.Env.PyObject_GetAttr(m, o, bB)
	a = m.M
	u = dv
	goto as
at:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G32
	if dw == dx {
		goto aJ
	}
	J = g
	v = 0
	bJ = b + 60
	bK = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	bL = 0
	s = Fn4636(m, J, bJ, bK, bL)
	a = m.M
	if v == bL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if s != 0 {
		goto aL
	}
	d = 0
	e = 1174
	goto a
aJ:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG + 1
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	J = ak
	v = al
	bJ = b + 56
	bK = 2
	goto aK
aL:
	dy = m.G5
	if s == dy {
		goto aO
	}
	am = m.Env.PyList_New(m, int32(1))
	a = m.M
	if am != 0 {
		goto aP
	}
	d = s
	e = 1176
	goto a
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[29])))
	dC = m.G5
	i = Fn4635(m, dB)
	a = m.M
	if i == 0 {
		cb = dC
		goto M
	}
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[21])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bU == 0 {
		goto aQ
	}
	dF = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	p = dF
aR:
	dH = m.G5
	if p != 0 {
		goto aS
	}
	X = dH
	Y = 1177
	Z = i
	goto ah
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bS + 1
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(dz))) = s
	ax = s
	ay = am
	goto U
M:
	d = cb
	e = 1177
	goto a
aQ:
	dG = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	p = dG
	goto aR
aS:
	dI = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[26])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bW == 0 {
		goto aU
	}
	dK = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, p, bV)
	a = m.M
	w = dK
aV:
	dM = m.G5
	if w != 0 {
		goto aW
	}
	W = p
	cg = 0
	ch = dM
	ci = 1177
	cj = i
	goto ag
aU:
	dL = m.Env.PyObject_GetAttr(m, p, bV)
	a = m.M
	w = dL
	goto aV
aW:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aX
	}
	b3 = b + 60
	ap = 0
	b4 = -2147483647
	K = i
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	b5 = Fn4636(m, K, b3, b4, 0)
	a = m.M
	Fn4597(m, ap)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	ca = m.G5
	if b5 == 0 {
		cb = ca
		goto M
	}
	aa = ca
	ct = b5
	goto V
aX:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bZ + 1
aZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b0 + 1
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	b3 = b + 56
	ap = ao
	b4 = 2
	K = an
	goto aY
}
func Fn5354(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[30]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[33]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+87779, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 65688
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+78798, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[34]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+345264+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+345312+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+948244+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[37])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[38])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[41])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[42])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[43])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[45])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[46])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[47])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[49])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[50])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[31])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[30])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[30]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[30])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+104610)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+65688)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+65688, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[39])))
	v = Fn5355(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+3354, bA+65683, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+65683)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[49])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[50]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+3354, bI+65683, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[50])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[51])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[51]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[50])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[50]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5470(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[52])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[52]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[53]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[54]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[54])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+87779, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 18795
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+78798, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[56]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[57]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[58]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+346288+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+346336+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+948788+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[60])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[61])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[62])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[63])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[64])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[65])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[66])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[68])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[69])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[53])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[71])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[72])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[53])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[52])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[52]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[52])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+100626)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+18795)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[52])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+18795, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[61])))
	v = Fn5471(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[53])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[53])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1347, bA+18790, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+18790)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[71])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[71]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1347, bI+18790, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[72])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[73])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[73]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[71]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[72])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[72]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5475(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[74]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[75]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[77]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+87779, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 46025
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+78798, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[79]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+346464+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+346512+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+948900+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[81])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[82])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[83])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[84])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[85])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[86])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[87])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[88])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[89])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[90])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[91])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[74])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[74])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[93])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[94])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[75])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[74])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[74]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[74])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+103410)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+46025)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+46025, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[83])))
	v = Fn5476(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[75])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[75])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+2504, bA+46020, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+46020)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[93])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+2504, bI+46020, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[94])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[95])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[95]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[93]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[94])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[94]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5480(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[96])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[96]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[97]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+87779, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 13516
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+78798, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[100]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+346640+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+346688+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+949012+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[103])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[104])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[105])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[106])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[107])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[108])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[109])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[110])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[111])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[112])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[113])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[114])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[106])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[96])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[97])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[115])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[116])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[97])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[96])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[96]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[96])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+99886)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+13516)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[96])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+13516, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[113])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[105])))
	v = Fn5481(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[97])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[97])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[110])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+1112, bA+13511, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+13511)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[115])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+1112, bI+13511, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[116])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[117])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[117]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[116])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[116])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[116]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn5485(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[118])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[119]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[120]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[121]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[120])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+87779, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 7709
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+78798, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[122]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[124]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+346832+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+346880+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+949124+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[125])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[126])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[127])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[128])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[129])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[130])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[131])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[132])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[133])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[134])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[135])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[136])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[118])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[128])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[118])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[119])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[137])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[119])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[118])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[118]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[118])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+99471)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+7709)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+7709, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[127])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[135])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[127])))
	v = Fn5486(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[119])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[132])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+969, bA+7704, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+7704)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[137])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[137]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[138]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+969, bI+7704, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[138])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[139])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[139]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[137]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[138])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[138])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[138]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn6058(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, e, cd, aC, ce, cf, cg, aD, aE, I, J, aF, aG, aH, aI, aJ int32
	var aK, Y, ch, ci, cj, ck, Z, aL, aa, aM, cl, aN, ab, cm, ac, cn int32
	var aO, ad, aP, aQ, ae, aR, aS, af, K, ag, ah, aT, co, aU, aV, L int32
	var cp, N, cq, aW, g, h, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ai, c3, c4, c5 int32
	var c6, aj, c7, c8, aX, c9, da, aY, db, dc, n, aZ, dd, a0, x, de int32
	var df, dg, a1, a2, a3, a4, a5, dh, di, o, a6, dj, a7, y, dk, dl int32
	var dm, a8, a9, ba, bb, z, bc, bd, dn, do, dp, be, bf, p, bg, bh int32
	var A, q, r, bi, bj, O, bk, bl, bm, c, b, dq, dr, ds, dt, du int32
	var D, E, dv, P, bn, dw, Q, ak, F, al, am, an, dx, dy, dz, dA int32
	var dB, bo, bp, ao, bq, dC, R, br, j, ap, s, bs, i, bt, bu, aq int32
	var bv, bw, bx, by, bz, bA, dD, dE, bB, bC, bD, B, d, C, S, bE int32
	var bF, bG, bH, bI, bJ, dF, t, T, bK, bL, dG, k, bM, dH, U, ar int32
	var G, as, at, au, dI, bN, bO, H, av, dJ, aw, bP, bQ, bR, u, dK int32
	var dL, bS, ax, ay, dM, l, V, az, W, bT, bU, aA, v, bV, bW, bX int32
	var bY, bZ, dN, dO, b0, dP, b1, b2, f, dQ, dR, b3, w, dS, b4, b5 int32
	var b6, b7, b8, dT, X, dU, b9, ca, dV, dW, cb, aB int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = cl, dE, dS
	cc = m.G0
	e = cc - 240
	m.G0 = e
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
	if aC == 0 {
		goto B
	}
	if aC != l0 {
		goto C
	}
	aB = 0
n:
	m.G0 = e + 240
	return aB
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
D:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[140]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[141]))) = I
	J = 0
	if I == J {
		p = J
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
E:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142]))) = aH
	if aH == 0 {
		p = J
		goto e
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143]))) = aJ
	if aJ == 0 {
		p = J
		goto e
	}
	aK = 0
	Y = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	cj = m.Env.PyObject_SetAttrString(m, ch, Y+87779, ci)
	a = m.M
	if cj < aK {
		p = aK
		goto e
	}
	ck = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(e+aL))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 15738
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 57446
	aM = e + 32
	cl = m.Env.PyOS_snprintf(m, aM, int32(200), aa+78798, e)
	a = m.M
	aN = 1
	ab = 0
	cm = m.Env.PyErr_WarnEx(m, ab, aM, aN)
	a = m.M
	if cm < ab {
		c = ab
		b = aN
		goto a
	}
F:
	ac = 0
	cn = m.G1
	aO = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[144]))) = aO
	if aO == ac {
		p = ac
		goto e
	}
	ad = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+106588, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[145]))) = aQ
	if aQ == ad {
		p = ad
		goto e
	}
	ae = 0
	aR = m.G1
	aS = m.Env.PyUnicode_FromStringAndSize(m, aR+106588, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[146]))) = aS
	if aS == ae {
		c = ae
		b = 1
		goto a
	}
	af = 0
	K = af
	ag = af
	ah = af
G:
	aT = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aT+376928+K))))
	aU = co & 31
	aV = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aT+376976+ag, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	if L == aV {
		N = L
		goto o
	}
	if uint32(ah) < 2 {
		N = L
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = cp
o:
	if N == 0 {
		goto H
	}
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+955636+K+24))) = N
	aW = ah + 1
	if aW != 12 {
		K = K + 4
		ag = ag + aU
		ah = aW
		goto G
	}
	g = 0
	h = 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[147])))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = g
		b = h
		goto a
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[148])))
	cw = m.Env.PyObject_Hash(m, cv)
	a = m.M
	if cw == -1 {
		c = g
		b = h
		goto a
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[149])))
	cz = m.Env.PyObject_Hash(m, cy)
	a = m.M
	if cz == -1 {
		c = g
		b = h
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		c = g
		b = h
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[151])))
	cF = m.Env.PyObject_Hash(m, cE)
	a = m.M
	if cF == -1 {
		c = g
		b = h
		goto a
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[152])))
	cI = m.Env.PyObject_Hash(m, cH)
	a = m.M
	if cI == -1 {
		c = g
		b = h
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[153])))
	cL = m.Env.PyObject_Hash(m, cK)
	a = m.M
	if cL == -1 {
		c = g
		b = h
		goto a
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[155])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[156])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[157])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[158])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[159])))
	if c2 == 0 {
		goto I
	}
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	c6 = m.Env.PyObject_SetAttr(m, c3, c4, c5)
	a = m.M
	if c6 < 0 {
		goto f
	}
I:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyDict_GetItemString(m, aj, c7+15738)
	a = m.M
	if c8 != 0 {
		goto J
	}
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[140])))
	da = m.Env.PyDict_SetItemString(m, aj, aX+15738, c9)
	a = m.M
	if da < 0 {
		goto f
	}
J:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[158])))
	n = Fn6059(m, dc, e+32)
	a = m.M
	if n == 0 {
		goto f
	}
	aZ = 1
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[149])))
	x = Fn6060(m, n, a0)
	a = m.M
	if x == 0 {
		bg = n
		bh = aZ
		goto p
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[141])))
	dg = m.Env.PyDict_SetItem(m, df, a0, x)
	a = m.M
	if dg < 0 {
		A = n
		q = aZ
		r = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	o = Fn6059(m, di, e+32)
	a = m.M
	if o != 0 {
		goto K
	}
	c = 1
	b = 2
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[140])))
	if dr == 0 {
		goto L
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[141])))
	if c^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[160])))
	if E == 0 {
		goto h
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[161])))
	if P < 1 {
		goto s
	}
	bn = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(E+bn<<3)+4))
	if dw < b {
		goto h
	}
	if P == 1 {
		goto s
	}
	Q = 0
	ak = bn
M:
	F = int32(uint32(ak-Q)>>1) + Q
	al = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+4))
	if b < al {
		am = Q
		an = F
		goto N
	}
	if b <= al {
		ao = F
		goto O
	}
	am = F + 1
	an = ak
N:
	if am < an {
		Q = am
		ak = an
		goto M
	}
	bo = F
	bp = al
P:
	ao = bo + base.B2i32(bp < b)
O:
	if P <= ao {
		goto h
	}
	bq = E + ao<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if dC != b {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = br + 1
	f = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[141])))
	b3 = 0
	w = m.Env.PyFrame_New(m, D, f, dR, b3)
	a = m.M
	if w == b3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = b
	dS = m.Env.PyTraceBack_Here(m, w)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if w == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto c
	}
	b8 = w
R:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[140])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[140]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[140])))
	if dW != 0 {
		goto S
	}
	cb = -1
T:
	aB = cb
	goto n
C:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+100052)
	a = m.M
	aB = -1
	goto n
f:
	bm = 1
	c = bm
	b = bm
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	O = 1
	if r == 0 {
		c = O
		b = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		c = O
		b = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		c = O
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = O
	b = q
	goto a
p:
	A = bg
	q = bh
	r = 0
	goto g
e:
	c = p
	b = 1
	goto a
H:
	p = 0
	goto e
K:
	a6 = 2
	dj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150])))
	y = Fn6060(m, o, a7)
	a = m.M
	if y == 0 {
		bg = o
		bh = a6
		goto p
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[141])))
	dm = m.Env.PyDict_SetItem(m, dl, a7, y)
	a = m.M
	if dm < 0 {
		A = o
		q = a6
		r = y
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto f
	}
	bc = 0
	bd = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[141])))
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	dp = m.Env.PyDict_SetItem(m, dn, do, z)
	a = m.M
	if !(bc <= dp) {
		A = z
		q = 1
		r = bc
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ap
	if j == ap {
		goto U
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + 1
V:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
x:
	bu = m.G1
	aq = m.Env.PyCode_NewEmpty(m, bu+1155, bu+15733, b)
	a = m.M
	if aq != 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA == 0 {
		b8 = i
		goto R
	}
	goto c
s:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = 0
	bp = dB
	goto P
L:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+15733)
	a = m.M
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = j
	if S == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	dF = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[160])))
	if t != 0 {
		goto X
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[160]))) = T
	*(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[161]))) = 274877906945
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	f = d
	goto b
U:
	bB = 0
	bC = m.G1
	bD = m.Env.PyCode_NewEmpty(m, bC+1155, bC+15733, b)
	a = m.M
	if bD == bB {
		goto c
	}
	B = bB
	d = bD
	C = ap
	goto i
W:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == i {
		B = i
		d = aq
		C = s
		goto i
	}
	dE = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	B = i
	d = aq
	C = s
	goto i
X:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[161])))
	if k < 1 {
		goto A
	}
	bM = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(t+bM<<3)+4))
	if dH < b {
		u = k
		goto m
	}
	if k == 1 {
		goto A
	}
	U = 0
	ar = bM
Y:
	G = int32(uint32(ar-U)>>1) + U
	as = *(*int32)(unsafe.Add(a, uint32(t+G<<3)+4))
	if b < as {
		at = U
		au = G
		goto Z
	}
	if b <= as {
		H = G
		goto aa
	}
	at = G + 1
	au = ar
Z:
	if at < au {
		U = at
		ar = au
		goto Y
	}
	bN = G
	bO = as
ab:
	H = bN + base.B2i32(bO < b)
aa:
	if k <= H {
		u = H
		goto m
	}
	av = t + H<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dJ != b {
		u = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		f = d
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	if bR != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = d
	goto b
m:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[162])))
	if k != dL {
		l = k
		V = t
		goto ad
	}
	bS = k + 64
	ax = m.Env.PyMem_Realloc(m, t, bS<<3)
	a = m.M
	if ax == 0 {
		f = d
		goto b
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[162]))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[160]))) = ax
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[161])))
	l = dM
	V = ax
ad:
	if l <= u {
		b0 = l
		goto ae
	}
	az = (l - u) & 3
	if az == 0 {
		aA = l
		goto af
	}
	W = l<<3 + V + -8
	bT = az
ag:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	bU = bT + -1
	if bU != 0 {
		W = W + -8
		bT = bU
		goto ag
	}
	aA = l - az
af:
	if 4294967292 < uint32(u-l) {
		goto ah
	}
	v = aA<<3 + V + -32
	bV = aA
ai:
	bW = v + 24
	dY = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = dY
	bX = v + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(bX)))
	bY = v + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = d0
	*(*int64)(unsafe.Add(a, uint32(bW))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = d1
	bZ = bV + -4
	if u < bZ {
		v = v + -32
		bV = bZ
		goto ai
	}
ah:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[161])))
	b0 = dO
ae:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[161]))) = b0 + 1
	b1 = V + u<<3
	*(*int32)(unsafe.Add(a, uint32(b1))) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	f = d
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = 0
	bO = dI
	goto ab
S:
	cb = 0
	goto T
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, av, cj, L, aw, aa, ax, ab, ay, ac, ck, cl, ad, az, ae int32
	var aA, N, cm, cn, co, af, cp, cq, aB, ag, ah, aC, cr, aD, aE, ai int32
	var w, x, cs, ct, cu, cv, aF, aG, cw, cx, aj, cy, A, aH, aI, cz int32
	var cA, cB, aJ, k, cC, cD, ak, al, aK, aL, aM, aN, B, aO, y, aP int32
	var aQ, h, aR, aS, aT, aU, aV, aW, cE, am, cF, C, aX, aY, cG, cH int32
	var cI, aZ, z, a0, cJ, cK, c, a1, a2, a3, a4, a5, a6, cL, cM, cN int32
	var cO, cP, cQ, an, a7, cR, ao, cS, D, a8, a9, cT, cU, cV, ba, l int32
	var cW, bb, cX, bc, cY, cZ, d, bd, be, bf, bg, c0, ap, c1, E, bh int32
	var bi, c2, c3, c4, bj, n, c5, bk, c6, bl, c7, c8, o, u, bm, bn int32
	var c9, bo, da, bp, db, dc, e, bq, br, bs, bt, dd, de, i, bu, bv int32
	var df, dg, bw, bx, by, dh, O, aq, bz, g, di, bA, dj, dk, ar, bB int32
	var dl, dm, dn, do, as, bC, F, bD, bE, bF, bG, dp, dq, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, P, p, q, f int32
	var j, r, s, bW, at, bX, bY, bZ, b0, b1, Q, R, S, T, b2, b3 int32
	var G, v, U, b4, b5, b6, au, H, I, b7, b8, t, V, b9, ca, W int32
	var cb, cc, J, X, dr, ds, dt, Y, cd, ce, Z, cf, cg, ch, K int32
	var du int64
	_, _ = co, dt
	ci = m.G0
	b = ci - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	du = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto r
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 56108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 29034
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, N+105968, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn6231(m, ch+56071, 2308, ch+2714)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 56108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29034
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, X+105968, b+32)
	a = m.M
	goto c
Y:
	J = w + 2
	goto b
Z:
	J = w + 3
	goto b
f:
	aG = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[165])))
	aj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[166])))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aj, cy)
	a = m.M
	if A == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		k = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	k = A
t:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G32
	if cC == cD {
		goto ab
	}
	B = k
	aO = b + 68
	y = 0
	aP = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aQ = 0
	h = Fn6211(m, B, aO, aP, aQ)
	a = m.M
	if y == aQ {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
ad:
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[165])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[167])))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cE, am, cF)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		z = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	z = C
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	a0 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		goto g
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[170])))
	if cM == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+87)))
	if cO&16 != 0 {
		goto z
	}
	cP = m.G12
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = 0
	Fn6267(m, cQ, an, an, an)
	a = m.M
	bO = 2310
af:
	bP = m.G1
	Fn6231(m, bP+56071, bO, bP+2714)
	a = m.M
	H = 0
	I = c
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		t = H
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		t = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = H
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = t
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		K = t
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		K = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = t
	goto e
B:
	aB = (2 - l2) & 3
	if aB == 0 {
		ai = l2
		goto ag
	}
	ag = l2
	ah = b + 56 + l2<<2
	aC = aB
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cr == 0 {
		J = ag
		goto b
	}
	aD = ag + 1
	aE = aC + -1
	if aE != 0 {
		ag = aD
		ah = ah + 4
		aC = aE
		goto ah
	}
	ai = aD
ag:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = ai
	x = b + 56 + ai<<2
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if cs == 0 {
		J = w
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ct != 0 {
		goto aj
	}
	J = w + 1
	goto b
V:
	af = 0
	cp = m.G1
	cq = Fn6662(m, l3, aw, b+64, af, b+56, l2, L, cp+56108, af)
	a = m.M
	if cq < af {
		goto c
	}
	goto B
r:
	if l2 != 2 {
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	ck = m.G1
	cl = Fn6662(m, l3, aw, b+64, ac, b+56, l2, L, ck+56108, ac)
	a = m.M
	if cl < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto s
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cu == 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cv == 0 {
		goto Z
	}
	aF = w + 4
	if aF != 2 {
		w = aF
		x = x + 16
		goto ai
	}
	goto f
i:
	if v == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	b6 = m.G1
	Fn6231(m, b6+56071, U, b6+2714)
	a = m.M
	au = 0
	if G == au {
		t = au
		goto h
	}
	H = au
	I = G
	goto A
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		G = R
		v = S
		U = T
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		G = R
		v = S
		U = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
	v = S
	U = T
	goto i
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto n
	}
	at = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bY = at
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX
ao:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if p == 0 {
		G = q
		v = r
		U = s
		goto i
	}
	Q = p
	R = q
	S = r
	T = s
	goto C
D:
	P = 0
	p = P
	q = P
	f = h
	j = P
	r = P
	s = 2309
	goto a
E:
	bV = 0
	p = bV
	q = c
	f = d
	j = bT
	r = bV
	s = bU
	goto a
F:
	bT = 0
	bU = 2311
	goto E
G:
	bS = 0
	p = bR
	q = c
	f = d
	j = bS
	r = bS
	s = u
	goto a
g:
	bQ = m.G1
	Fn6231(m, bQ+56071, 2309, bQ+2714)
	a = m.M
	t = 0
	goto h
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aI, cA)
	a = m.M
	if cB == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn6234(m, aj)
	a = m.M
	if aJ == 0 {
		goto g
	}
	k = aJ
	goto t
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	B = ak
	aO = b + 64
	y = al
	aP = 2
	goto ac
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aY, cH)
	a = m.M
	if cI == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn6234(m, am)
	a = m.M
	if aZ == 0 {
		goto D
	}
	z = aZ
	goto v
z:
	a7 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[165])))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ao, cS)
	a = m.M
	if D == 0 {
		goto at
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		l = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
	l = D
I:
	cW = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[172])))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bc == 0 {
		goto au
	}
	cY = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	d = cY
av:
	if d != 0 {
		goto aw
	}
	Q = l
	R = c
	S = 0
	T = 2311
	goto C
p:
	bO = 2311
	goto af
at:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a9, cU)
	a = m.M
	if cV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn6234(m, ao)
	a = m.M
	if ba == 0 {
		goto p
	}
	l = ba
	goto I
au:
	cZ = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	d = cZ
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[165])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[171])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		n = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	n = E
K:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[172])))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, n, bk)
	a = m.M
	o = c7
aB:
	u = 2311
	if o == 0 {
		bR = n
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	c9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[173])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bp == 0 {
		goto aC
	}
	db = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, o, bo)
	a = m.M
	e = db
aD:
	if e == 0 {
		bT = o
		bU = u
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aE:
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if i == 0 {
		bR = e
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G13
	if df != dg {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw <= 1073741823 {
		goto aG
	}
	g = i
q:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bA == 0 {
		goto aH
	}
	dj = m.G1
	dk = m.Env.Py_EnterRecursiveCall(m, dj+14034)
	a = m.M
	if dk == 0 {
		goto aI
	}
	p = e
	q = c
	f = d
	j = 0
	r = g
	s = u
	goto a
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aJ
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn6234(m, ap)
	a = m.M
	if bj == 0 {
		goto F
	}
	n = bj
	goto K
aA:
	c8 = m.Env.PyObject_GetAttr(m, n, bk)
	a = m.M
	o = c8
	goto aB
aC:
	dc = m.Env.PyObject_GetAttr(m, o, bo)
	a = m.M
	e = dc
	goto aD
O:
	if 1073741823 < aq {
		g = O
		goto q
	}
	bz = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		g = O
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = O
	goto q
aF:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by != 0 {
		goto aK
	}
	p = e
	q = c
	f = d
	j = i
	r = 0
	s = u
	goto a
aG:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	O = i
	aq = bx
	goto O
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	O = by
	aq = dh
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if bH != 0 {
		H = bH
		I = c
		goto A
	}
	goto p
aH:
	as = 0
	bC = m.Env.PyObject_Call(m, e, g, as)
	a = m.M
	if bC == as {
		p = e
		q = c
		f = d
		j = as
		r = g
		s = u
		goto a
	}
	F = bC
	goto P
aI:
	ar = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, e, g, ar)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		F = bB
		goto P
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl != 0 {
		p = e
		q = c
		f = d
		j = ar
		r = g
		s = u
		goto a
	}
	dm = m.G1
	dn = m.G24
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	m.Env.PyErr_SetString(m, do, dm+52893)
	a = m.M
	p = e
	q = c
	f = d
	j = ar
	r = g
	s = u
	goto a
}
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, ad, b2, z, ae, P, af, Q, ag, b3, b4, R, ah, S, ai int32
	var A, b5, b6, b7, b8, b9, aj, T, U, ak, ca, al, am, V, p, q int32
	var cb, cc, cd, ce, an, cf, ao, ap, d, cg, aq, ch, ci, ar, as, at int32
	var cj, W, ck, t, au, av, cl, cm, cn, aw, k, co, ax, cp, ay, cq int32
	var cr, h, az, aA, cs, aB, ct, aC, cu, cv, aD, cw, cx, cy, cz, aE int32
	var aF, j, aG, aH, aI, aJ, cA, cB, c, aK, X, aL, aM, aN, cC, cD int32
	var cE, cF, aO, aP, aQ, aR, cG, cH, l, aS, aT, aU, B, aV, cI, aW int32
	var aX, n, cJ, cK, aY, aZ, a0, a1, a2, cL, Y, cM, u, a3, a4, cN int32
	var cO, cP, a5, o, a6, cQ, v, cR, cS, cT, cU, cV, g, a7, a8, a9 int32
	var ba, cW, cX, bb, bc, w, bd, be, bf, bg, bh, Z, bi, aa, bj, i int32
	var cY, bk, cZ, bl, c0, c1, bm, C, bn, c2, bo, c3, bp, c4, c5, c6 int32
	var c7, bq, c8, br, c9, bs, da, db, dc, dd, bt, de, bu, df, bv, dg int32
	var dh, di, dj, bw, dk, bx, dl, by, dm, dn, do, dp, bz, dq, bA, dr int32
	var bB, ds, dt, du, dv, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var ab, D, E, F, bN, bO, G, H, I, e, f, bP, r, s, bQ, bR int32
	var J, bS, bT, K, bU, bV, x, L, dw, dx, dy, N, bW, bX, O, bY int32
	var bZ, b0, y int32
	var dz, ac int64
	_, _, _ = b7, cJ, dy
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	dz = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29034
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+105968, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	b0 = m.G1
	Fn7800(m, b0+82224, 171, b0+2662)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29034
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, L+105968, b+32)
	a = m.M
	goto d
K:
	x = p + 2
	goto b
L:
	x = p + 3
	goto b
g:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[179])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aq == 0 {
		goto M
	}
	ch = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, ap)
	a = m.M
	ar = ch
N:
	as = 0
	if as <= ar {
		goto O
	}
	e = 172
	f = 0
a:
	bP = m.G1
	Fn7800(m, bP+82224, e, bP+2662)
	a = m.M
	r = f
	s = as
r:
	if r == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		y = s
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		y = s
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		y = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = s
	goto f
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if ca == 0 {
		x = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Q
	}
	V = al
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 72 + V<<2
R:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb == 0 {
		x = p
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cc != 0 {
		goto S
	}
	x = p + 1
	goto b
H:
	b8 = m.G1
	b9 = Fn7931(m, l3, ae, b+56, b+72, l2, z, b8+86488)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto s
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	b3 = m.G1
	b4 = Fn7931(m, l3, ae, b+56, b+72, l2, z, b3+86488)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
S:
	cd = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cd == 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ce == 0 {
		goto L
	}
	an = p + 4
	if an != 2 {
		p = an
		q = q + 16
		goto R
	}
	goto g
M:
	ci = m.Env.PyObject_SetAttr(m, d, ao, ap)
	a = m.M
	ar = ci
	goto N
O:
	at = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, W, ck)
	a = m.M
	if t == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		k = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
	k = t
t:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto Y
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	h = cq
Z:
	if h != 0 {
		goto aa
	}
	D = k
	E = 173
	F = 0
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		e = E
		f = F
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		e = E
		f = F
		goto a
	}
	G = D
	H = E
	I = F
l:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = H
	f = I
	goto a
h:
	e = 173
	f = 0
	goto a
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, av, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn7803(m, W)
	a = m.M
	if aw == 0 {
		goto h
	}
	k = aw
	goto t
Y:
	cr = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	h = cr
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[183])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if aC == 0 {
		goto ad
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+14034)
	a = m.M
	if cv != 0 {
		goto m
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, h, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto m
	}
	cx = m.G1
	cy = m.G24
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+52893)
	a = m.M
m:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	bM = 173
	ab = 0
	if bL == ab {
		G = h
		H = bM
		I = ab
		goto l
	}
	e = bM
	f = ab
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
ae:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	X = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		aM = X
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if c == 0 {
		goto h
	}
	cC = m.G26
	if c == cC {
		goto x
	}
	cD = m.G14
	if c == cD {
		goto x
	}
	cE = m.G5
	if c != cE {
		goto ag
	}
x:
	cF = m.G26
	aP = base.B2i32(c == cF)
ah:
	if aP == 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
aj:
	aR = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if l != 0 {
		goto ak
	}
	e = 176
	f = c
	goto a
ad:
	aE = 0
	aF = m.Env.PyObject_Call(m, h, aB, aE)
	a = m.M
	if aF == aE {
		goto m
	}
	j = aF
	goto v
ag:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto ah
	}
	e = 178
	f = c
	goto a
al:
	if Z <= 1073741823 {
		goto am
	}
	e = 175
	f = c
	goto a
c:
	cY = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[187])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bl == 0 {
		goto an
	}
	c0 = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, d, bk, i)
	a = m.M
	bm = c0
ao:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm < 0 {
		goto ap
	}
	if 1073741823 < C {
		goto z
	}
	bn = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	c2 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[188])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bp == 0 {
		goto aq
	}
	c4 = m.G5
	c5 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, bo, c4)
	a = m.M
	bq = c5
ar:
	if 0 <= bq {
		goto as
	}
	e = 181
	f = c
	goto a
A:
	if 1073741823 < aa {
		goto B
	}
	bj = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	i = bi
	goto c
at:
	bh = m.Env.PyFrozenSet_New(m, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh == 0 {
		goto al
	}
	bi = bh
	aa = Z
	goto A
o:
	bd = 176
	be = m.G1
	Fn7800(m, be+36740, bd, be+2662)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	D = l
	E = bd
	F = c
	goto ab
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
au:
	cQ = m.G2
	v = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	g = Fn7944(m, cR, cQ+4456, cS, o, cT, cU, cV)
	a = m.M
	if g == 0 {
		w = o
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G45
	if cW != cX {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		i = g
		goto c
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	bi = g
	aa = bc
	goto A
ai:
	a2 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[180])))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[194])))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cL, Y, cM)
	a = m.M
	if u == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		i = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
	i = u
	goto c
ak:
	aU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[195])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[196])))
	if aV < 1 {
		goto aw
	}
	cI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cI == 28 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[196]))) = aX
		n = *(*int32)(unsafe.Add(a, uint32(aW+971540+aX<<2)+1876))
		*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = ac
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ac
		*(*int64)(unsafe.Add(a, uint32(n))) = ac
		cJ = m.Env.PyObject_Init(m, n, B)
		a = m.M
		m.Env.PyObject_GC_Track(m, n)
		a = m.M
		o = n
		goto D
	}
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aY = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aY != 0 {
		o = aY
		goto D
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		w = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	w = a1
	goto o
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto G
	}
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a4, cO)
	a = m.M
	if cP != 0 {
		goto ax
	}
	e = 179
	f = c
	goto a
G:
	a5 = Fn7803(m, Y)
	a = m.M
	if a5 != 0 {
		i = a5
		goto c
	}
	e = 179
	f = c
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
an:
	c1 = m.Env.PyObject_SetAttr(m, d, bk, i)
	a = m.M
	bm = c1
	goto ao
ap:
	if C <= 1073741823 {
		goto ay
	}
	e = 174
	f = c
	goto a
aq:
	c6 = m.G5
	c7 = m.Env.PyObject_SetAttr(m, d, bo, c6)
	a = m.M
	bq = c7
	goto ar
as:
	c8 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[197])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bs == 0 {
		goto az
	}
	da = m.G5
	db = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, da)
	a = m.M
	bt = db
aA:
	if 0 <= bt {
		goto aB
	}
	e = 182
	f = c
	goto a
az:
	dc = m.G5
	dd = m.Env.PyObject_SetAttr(m, d, br, dc)
	a = m.M
	bt = dd
	goto aA
aB:
	de = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[198])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bv == 0 {
		goto aC
	}
	dg = m.G5
	dh = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, d, bu, dg)
	a = m.M
	bw = dh
aD:
	if 0 <= bw {
		goto aE
	}
	e = 183
	f = c
	goto a
aC:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, d, bu, di)
	a = m.M
	bw = dj
	goto aD
aE:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[199])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if by == 0 {
		goto aF
	}
	dm = m.G5
	dn = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, dm)
	a = m.M
	bz = dn
aG:
	if 0 <= bz {
		goto aH
	}
	e = 184
	f = c
	goto a
aF:
	do = m.G5
	dp = m.Env.PyObject_SetAttr(m, d, bx, do)
	a = m.M
	bz = dp
	goto aG
aH:
	dq = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[200])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bB == 0 {
		goto aI
	}
	ds = m.G5
	dt = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, d, bA, ds)
	a = m.M
	bC = dt
aJ:
	if 0 <= bC {
		goto aK
	}
	e = 185
	f = c
	goto a
aI:
	du = m.G5
	dv = m.Env.PyObject_SetAttr(m, d, bA, du)
	a = m.M
	bC = dv
	goto aJ
aK:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = c
		s = bD
		goto r
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = c
	s = bF
	goto r
ay:
	bG = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	bH = 174
	if bG == 0 {
		G = i
		H = bH
		I = c
		goto l
	}
	e = bH
	f = c
	goto a
am:
	bI = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	bJ = 175
	if bI != 0 {
		e = bJ
		f = c
		goto a
	}
	G = g
	H = bJ
	I = c
	goto l
}
func Fn9054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ci, b, f, ab, ap, cj, ck, cl, cm, aq, ar, o, cn, as, at int32
	var co, cp, au, c, av, cq, aw, ax, ay, p, ac, az, aA, ad, cr, i int32
	var ae, cs, H, af, aB, aC, aD, aE, B, aF, aG, aH, aI, ct, I, aJ int32
	var aK, aL, aM, J, aN, aO, C, cu, ag, q, cv, aP, ah, aQ, ai, aR int32
	var cw, K, d, e, L, aS, cx, cy, cz, aT, cA, j, cB, aU, cC, cD int32
	var cE, cF, aV, cG, cH, cI, cJ, aW, cK, cL, cM, N, aX, cN, cO, cP int32
	var aY, cQ, k, cR, cS, D, E, aZ, a0, aj, ak, a1, a2, l, r, O int32
	var P, a3, u, a4, a5, a6, a7, cT, cU, cV, v, F, a8, a9, al, am int32
	var ba, bb, Q, n, s, R, cW, G, bc, bd, be, bf, bg, bh, bi, bj int32
	var S, bk, bl, bm, bn, bo, bp, cX, bq, cY, br, cZ, T, bs, bt, U int32
	var bu, bv, V, bw, bx, by, h, w, x, y, c0, bz, c1, c2, c3, bA int32
	var c4, c5, c6, c7, g, bB, bC, bD, bE, c8, c9, da, db, dc, an, bF int32
	var bG, dd, ao, t, bH, W, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, X, bX, bY, bZ, b0, b1, b2, b3, b4, b5, de int32
	var df, b6, dg, dh, di, dj, z, b7, b8, b9, ca, dk, dl, cb, cc, Y int32
	var cd, ce, Z, cf, cg, ch, A int32
	var dm int64
	_, _, _, _, _, _ = cl, cz, cE, cI, cM, cP
	aa = 0
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ab != 0 {
		goto R
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 55107
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ap+67114, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f:
	ch = m.G1
	Fn8790(m, ch+46832, 720, ch+1770)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
R:
	cm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[201])))
	o = m.Env.X_PyType_Lookup(m, aq, ar)
	a = m.M
	if o == 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cn)+136))
	if as != 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
	c = o
B:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	cq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[202])))
	p = m.Env.X_PyType_Lookup(m, ax, ay)
	a = m.M
	if p == av {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)+136))
	if az != 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		i = p
		ae = ac
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	i = p
	ae = ac
C:
	cs = m.G32
	if ae == cs {
		goto W
	}
	B = i
	aF = 0
	aG = b + 100
	aH = -2147483648
X:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	ct = Fn8778(m, B, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ct
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ag = cu
Y:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto Z
	}
	cv = m.G5
	if q != cv {
		goto aa
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aP != 0 {
		ag = aP
		goto Y
	}
	ah = 0
	K = ah
	d = ah
	e = ah
ab:
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if L != 0 {
		goto ac
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 47038
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aS+67114, b+16)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn8790(m, by+46832, 721, by+1770)
	a = m.M
	Fn9001(m, C, b+124, b+120, b+116)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if y == 0 {
		t = h
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bz != 0 {
		goto ad
	}
	c1 = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	g = c1
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if g == 0 {
		t = h
		goto j
	}
	c8 = m.G26
	if g == c8 {
		goto I
	}
	c9 = m.G14
	if g == c9 {
		goto I
	}
	da = m.G5
	if g != da {
		goto ae
	}
I:
	db = m.G26
	an = base.B2i32(g == db)
af:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if an < 0 {
		t = h
		goto j
	}
	if an != 0 {
		goto ag
	}
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8799(m, dd, h, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	t = ao
j:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = K
	if W == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if t == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
T:
	au = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, o, ab, aq)
	a = m.M
	if au == 0 {
		goto a
	}
	c = au
	goto B
S:
	co = m.G4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetObject(m, cp, ar)
	a = m.M
	goto a
h:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
U:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, ay)
	a = m.M
	goto h
V:
	ad = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, p, aw, ax)
	a = m.M
	if ad == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = ad
	ae = cr
	goto C
W:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto K
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	B = af
	aF = H
	aG = b + 96
	aH = 1
	goto X
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ak:
	cw = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	K = q
	d = ai
	e = cw
	goto ab
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if z == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b9 {
		A = G
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ca
	if ca != 0 {
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = G
	goto c
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+14034)
	a = m.M
	if df != 0 {
		goto M
	}
	b6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b6 != 0 {
		z = b6
		goto n
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto M
	}
	dh = m.G1
	di = m.G24
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+52893)
	a = m.M
M:
	z = 0
	goto n
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		j = L
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = cA
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	cB = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if cB == 0 {
		aU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 17747
		cC = m.G17
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, aU+67114, b+32)
		a = m.M
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cF == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 24859
		cG = m.G17
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		cI = m.Env.PyErr_Format(m, cH, aV+67114, b+48)
		a = m.M
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if cJ == 0 {
		aW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW + 58970
		cK = m.G17
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		cM = m.Env.PyErr_Format(m, cL, aW+67114, b+64)
		a = m.M
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if N == 0 {
		aX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 50489
		cN = m.G17
		cO = *(*int32)(unsafe.Add(a, uint32(cN)))
		cP = m.Env.PyErr_Format(m, cO, aX+67114, b+80)
		a = m.M
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		k = N
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	k = cQ
an:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cS = m.G32
	if cR == cS {
		goto ao
	}
	l = 0
	r = k
	O = b + 100
	P = -2147483648
o:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	u = Fn8778(m, r, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if l == a3 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if u == 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G32
	if cT == cU {
		goto aq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = -2147483644
	n = 0
	s = cV
	R = b + 96 | 4
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	dm = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_rotl(dm, int64(32))
	G = Fn8778(m, s, R, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	if n == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if G == bi {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = K
	if S == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[203])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	if br != 0 {
		goto al
	}
	cZ = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	z = cZ
	goto n
ao:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
as:
	aj = 1
	ak = b + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = E
	r = D
	O = ak
	P = aj
	goto o
ap:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto b
aq:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	al = 5
	am = b + 96
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = al
	n = F
	s = v
	R = am
	goto q
ag:
	if h == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = K
	if X == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		A = b3
		goto c
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	A = b5
	goto c
ad:
	c2 = m.G1
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+14034)
	a = m.M
	if c3 != 0 {
		goto Q
	}
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bA != 0 {
		g = bA
		goto F
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto Q
	}
	c5 = m.G1
	c6 = m.G24
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+52893)
	a = m.M
Q:
	g = 0
	goto F
ae:
	dc = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = dc
	goto af
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aG, cr, U, aH, aj, aI, ak, aJ, al, cs, ct, am, aK, an int32
	var aL, V, cu, cv, cw, ao, cx, cy, aM, ap, aq, aN, cz, aO, aP, ar int32
	var z, A, cA, cB, cC, cD, aQ, aR, g, w, cE, as, cF, G, aS, aT int32
	var cG, cH, cI, aU, p, aV, at, cJ, cK, H, aW, aX, aY, cL, cM, au int32
	var av, aZ, a0, a1, a2, B, a3, I, a4, i, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cN, bd, cO, be, cP, cQ, bf, bg, bh, cR, W, cS, bi, cT int32
	var aw, ax, d, X, cU, e, j, q, cV, cW, bj, cX, ay, bk, az, bl int32
	var aA, bm, aB, bn, bo, cY, cZ, c0, bp, bq, br, c, J, bs, bt, c1 int32
	var Y, aC, aD, c2, bu, c3, bv, c4, c5, x, bw, bx, by, bz, c6, bA int32
	var c7, bB, c8, c9, y, bC, bD, bE, bF, bG, bH, bI, da, db, C, bJ int32
	var dc, dd, aE, r, bK, bL, D, bM, de, df, bN, dg, dh, di, dj, bO int32
	var dk, dl, K, bP, bQ, E, bR, bS, L, N, bT, dm, dn, bU, do, bV int32
	var dp, bW, dq, bX, bY, bZ, F, b0, dr, ds, b1, b2, b3, k, l, n int32
	var h, o, f, b4, b5, b6, b7, Z, aa, ab, ac, ad, b8, b9, aF, s int32
	var t, u, v, ca, O, P, Q, R, cb, cc, cd, ce, cf, cg, ae, ch int32
	var ci, af, cj, ck, S, ag, dt, du, dv, ah, cl, cm, ai, cn, co, cp int32
	var T int32
	var dw int64
	_, _, _ = cw, dj, dv
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	dw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	if l3 == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto u
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto v
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 52015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 29034
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, V+105968, b+16)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	cp = m.G1
	Fn8790(m, cp+52005, 870, cp+1770)
	a = m.M
	T = 0
h:
	m.G0 = b + 96
	return T
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 52015
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 29034
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ag+105968, b+48)
	a = m.M
	goto f
Q:
	S = z + 2
	goto c
R:
	S = z + 3
	goto c
i:
	aR = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[206])))
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[207])))
	cF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cE, as, cF)
	a = m.M
	if G == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		p = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	p = G
w:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
T:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	H = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483647), at)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if H != 0 {
		goto U
	}
	aY = 0
	Z = aY
	aa = aY
	ab = p
	ac = at
	ad = 880
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		s = Z
		t = aa
		u = ac
		v = ad
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		s = Z
		t = aa
		u = ac
		v = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = Z
	t = aa
	u = ac
	v = ad
b:
	ca = m.G1
	Fn8790(m, ca+52005, v, ca+1770)
	a = m.M
	O = s
	P = t
	Q = 0
	R = u
W:
	if R == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		T = Q
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		T = Q
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		T = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = Q
	goto h
y:
	aM = (2 - l2) & 3
	if aM == 0 {
		ar = l2
		goto X
	}
	ap = l2
	aq = b + 72 + l2<<2
	aN = aM
Y:
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cz == 0 {
		S = ap
		goto c
	}
	aO = ap + 1
	aP = aN + -1
	if aP != 0 {
		ap = aO
		aq = aq + 4
		aN = aP
		goto Y
	}
	ar = aO
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ar
	A = b + 72 + ar<<2
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if cA == 0 {
		S = z
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cB != 0 {
		goto aa
	}
	S = z + 1
	goto c
N:
	ao = 0
	cx = m.G1
	cy = Fn8950(m, l3, aH, b+80, ao, b+72, l2, U, cx+52015, ao)
	a = m.M
	if cy < ao {
		goto f
	}
	goto y
u:
	if l2 != 2 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = 0
	cs = m.G1
	ct = Fn8950(m, l3, aH, b+80, al, b+72, l2, U, cs+52015, al)
	a = m.M
	if ct < al {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
O:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto v
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cC == 0 {
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cD == 0 {
		goto R
	}
	aQ = z + 4
	if aQ != 2 {
		z = aQ
		A = A + 16
		goto Z
	}
	goto i
z:
	aF = 0
	s = aF
	t = aF
	u = aF
	v = 880
	goto b
S:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aT, cH)
	a = m.M
	if cI == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn8788(m, as)
	a = m.M
	if aU == 0 {
		goto z
	}
	p = aU
	goto w
U:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = m.G32
	if cL == cM {
		goto ag
	}
	B = 0
	a3 = b + 84
	I = p
	a4 = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	i = Fn8778(m, I, a3, a4)
	a = m.M
	if B == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	bb = 0
	if i != 0 {
		goto ai
	}
	bc = 0
	s = bc
	t = bb
	u = bc
	v = 880
	goto b
ag:
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	B = av
	a3 = b + 80
	I = au
	a4 = 3
	goto ah
ai:
	cN = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bd {
		goto al
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = bd + 1
al:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cP = m.G11
	if be == cP {
		goto am
	}
	cQ = m.G13
	if be != cQ {
		goto an
	}
am:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		ax = bf
		d = i
		X = bf
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	bh = 0
	ax = bh
	d = i
	X = bh
D:
	cU = m.G5
	e = cU
	j = 0
	q = ax
j:
	if X != 0 {
		goto ao
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != cW {
		goto ap
	}
	if bj <= q {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cX+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		aA = ay
		bm = bk
		goto E
	}
	aB = ay
F:
	c = aB
	J = q + 1
aq:
	if j == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	c1 = m.G5
	Y = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if e == c1 {
		goto ar
	}
	aC = 0
	aD = 886
	if Y < aC {
		L = aD
		N = aC
		goto d
	}
	if Y != 1 {
		goto l
	}
	c2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[209])))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bv == 0 {
		goto as
	}
	c4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, w, bu)
	a = m.M
	x = c4
at:
	if x == 0 {
		L = aD
		N = aC
		goto d
	}
	bw = 0
	bx = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if bx < bw {
		k = e
		l = c
		n = x
		h = d
		o = aD
		f = bw
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bx != 0 {
		goto l
	}
	c6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[209])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bB == 0 {
		goto au
	}
	c8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, w, bA)
	a = m.M
	y = c8
av:
	bC = 887
	if y != 0 {
		goto aw
	}
	bD = 0
	k = e
	l = c
	n = bD
	h = d
	o = bC
	f = bD
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto H
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if f == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if n == 0 {
		s = k
		t = l
		u = i
		v = o
		goto b
	}
	Z = k
	aa = l
	ab = n
	ac = i
	ad = o
	goto V
an:
	cR = m.G5
	W = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if W == 0 {
		s = cR
		t = bb
		u = i
		v = 882
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	cT = m.G5
	if bi != 0 {
		ax = -1
		d = W
		X = bi
		goto D
	}
	aw = 0
	k = cT
	l = aw
	n = aw
	h = W
	o = 882
	f = aw
	goto a
e:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	b1 = m.Env.PyObject_VectorcallMethod(m, ds, b+80, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if b1 == 0 {
		goto ay
	}
	O = e
	P = F
	Q = b1
	R = i
	goto W
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = bZ
	goto e
az:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX <= 1073741823 {
		goto aA
	}
	F = c
	goto e
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		F = j
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br == 0 {
		bZ = j
		goto J
	}
	F = j
	goto e
ao:
	bn = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		c = bn
		J = q
		goto aq
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto k
	}
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn8814(m, bo, cZ)
	a = m.M
	if c0 != 0 {
		goto aB
	}
	bp = 0
	k = e
	l = j
	n = bp
	h = d
	o = 882
	f = bp
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto F
ap:
	if bj <= q {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto F
	}
	aA = az
	bm = bl
	goto E
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
l:
	goto az
ar:
	bT = 0
	dm = m.G5
	if bT <= Y {
		goto aC
	}
	k = dm
	l = c
	n = 0
	h = d
	o = 892
	f = bT
	goto a
d:
	k = e
	l = c
	n = 0
	h = d
	o = L
	f = N
	goto a
as:
	c5 = m.Env.PyObject_GetAttr(m, w, bu)
	a = m.M
	x = c5
	goto at
au:
	c9 = m.Env.PyObject_GetAttr(m, w, bA)
	a = m.M
	y = c9
	goto av
aw:
	bE = 0
	bF = m.Env.PySequence_Contains(m, y, e)
	a = m.M
	if bF < bE {
		k = e
		l = c
		n = y
		h = d
		o = bC
		f = bE
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if bF != 0 {
		goto l
	}
	bI = 0
	da = m.Env.PyObject_IsSubclass(m, e, c)
	a = m.M
	switch da + 1 {
	case 0:
		k = e
		l = c
		n = bI
		h = d
		o = 888
		f = bI
		goto a
	case 1:
	default:
		goto l
	}
	db = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[211])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aE = 0
	r = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483645), aE)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	D = 889
	if r == 0 {
		k = e
		l = c
		n = aE
		h = d
		o = D
		f = 0
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	de = m.G33
	if bM == de {
		goto aE
	}
	df = m.G5
	if r != df {
		bN = m.G1
		dg = *(*int32)(unsafe.Add(a, uint32(bM)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bN + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
		dh = m.G16
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bN+28805, b)
		a = m.M
		k = e
		l = c
		n = aE
		h = d
		o = D
		f = r
		goto a
	}
aE:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dk = m.G6
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	K = Fn8778(m, dl, b+84, -2147483647)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if K == 0 {
		k = e
		l = c
		n = bO
		h = d
		o = D
		f = 0
		goto a
	}
	E = 0
	Fn8823(m, K, E, E, E)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		L = D
		N = E
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		L = D
		N = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = D
	N = E
	goto d
aC:
	dn = m.G5
	if Y != 1 {
		e = dn
		j = c
		q = J
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aF:
	do = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bV {
		e = c
		j = c
		q = J
		goto j
	}
	dp = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bW
	if bW != 0 {
		e = c
		j = c
		q = J
		goto j
	}
	dq = m.G5
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	e = c
	j = c
	q = J
	goto j
aA:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		F = c
		goto e
	}
	bZ = c
	goto J
ay:
	s = e
	t = F
	u = i
	v = 894
	goto b
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, av, b4, O, aw, Z, ax, aa, ay, b5, b6, ab, az, ac, aA int32
	var P, b7, b8, b9, ca, cb, aB, ad, ae, aC, cc, aD, aE, af, v, w int32
	var cd, ce, cf, cg, aF, ch, d, i, ci, cj, ck, aG, aH, aI, cl, aJ int32
	var cm, aK, cn, co, ag, aL, cp, cq, aM, cr, aN, cs, ct, cu, cv, c int32
	var n, cw, aO, cx, aP, cy, cz, j, ah, cA, cB, cC, cD, aQ, aR, aS int32
	var aT, cE, z, cF, cG, ai, cH, cI, cJ, cK, o, cL, cM, cN, cO, cP int32
	var aj, aU, aV, aW, aX, cQ, ak, cR, A, aY, aZ, cS, cT, cU, a0, s int32
	var a1, a2, a3, cV, Q, cW, a4, cX, cY, al, cZ, a5, c0, c1, k, B int32
	var c2, c3, c4, c5, a6, a7, a8, a9, ba, c6, am, c7, C, bb, bc, c8 int32
	var c9, da, bd, l, db, be, dc, bf, dd, de, p, R, bg, df, dg, an int32
	var ao, bh, bi, bj, bk, x, bl, D, bm, y, bn, bo, bp, bq, ap, br int32
	var bs, dh, di, dj, bt, dk, bu, dl, dm, aq, bv, bw, dn, bx, do, by int32
	var dp, dq, ar, t, E, F, bz, bA, bB, bC, dr, bD, ds, bE, dt, du int32
	var as, h, bF, dv, dw, G, H, bG, bH, at, au, bI, bJ, u, q, S int32
	var T, bK, bL, bM, bN, bO, e, f, g, bP, I, J, K, bQ, bR, bS int32
	var bT, r, U, bU, bV, V, bW, bX, L, W, dx, dy, dz, X, bY, bZ int32
	var Y, b0, b1, b2, N int32
	var dA int64
	_, _ = b9, dz
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	if l3 == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto t
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 37711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29034
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+105968, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	b2 = m.G1
	Fn9133(m, b2+37693, 385, b2+3054)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 37711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 29034
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+105968, b+32)
	a = m.M
	goto d
U:
	L = v + 2
	goto c
V:
	L = v + 3
	goto c
g:
	ch = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == i {
		goto u
	}
	ci = m.G14
	if i == ci {
		goto u
	}
	cj = m.G5
	if i != cj {
		goto W
	}
u:
	ck = m.G26
	aI = base.B2i32(i == ck)
X:
	if aI != 0 {
		goto Y
	}
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[215])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto Z
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	ag = cn
aa:
	if ag != 0 {
		r = ag
		goto h
	}
	aL = 0
	e = aL
	f = aL
	g = 390
a:
	bP = m.G1
	Fn9133(m, bP+37693, g, bP+3054)
	a = m.M
	I = 0
	J = e
	K = f
ab:
	if J == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if K == 0 {
		r = I
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		r = I
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		r = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	r = I
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		N = r
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		N = r
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		N = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	N = r
	goto f
v:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ac
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cc == 0 {
		L = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ad
	}
	af = aD
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = af
	w = b + 56 + af<<2
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd == 0 {
		L = v
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ce != 0 {
		goto af
	}
	L = v + 1
	goto c
R:
	ca = m.G1
	cb = Fn9283(m, l3, aw, b+64, b+56, l2, O, ca+37711)
	a = m.M
	if cb < 0 {
		goto d
	}
	goto v
s:
	if l2 != 2 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b5 = m.G1
	b6 = Fn9283(m, l3, aw, b+64, b+56, l2, O, b5+37711)
	a = m.M
	if b6 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto t
af:
	cf = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cf == 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cg == 0 {
		goto V
	}
	aF = v + 4
	if aF != 2 {
		v = aF
		w = w + 16
		goto ae
	}
	goto g
W:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aG <= aH {
		aI = aH
		goto X
	}
	e = 0
	f = aG
	g = 389
	goto a
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = m.G11
	if cp != cq {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM <= cr>>1 {
		goto al
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aN<<2)))
	c = ct
w:
	n = 0
	if c != 0 {
		goto am
	}
	e = 0
	f = n
	g = 391
	goto a
Z:
	co = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	ag = co
	goto aa
ak:
	cv = Fn9345(m, i)
	a = m.M
	c = cv
	goto w
al:
	cu = Fn9344(m, i)
	a = m.M
	c = cu
	goto w
am:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[216])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto an
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	j = cy
ao:
	ah = 392
	if j == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cA = m.G26
	if j == cA {
		goto x
	}
	cB = m.G14
	if j == cB {
		goto x
	}
	cC = m.G5
	if j != cC {
		goto ap
	}
x:
	cD = m.G26
	aR = base.B2i32(j == cD)
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aR == 0 {
		goto z
	}
	cE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[217])))
	cF = m.G5
	if z != cF {
		goto ar
	}
	cG = m.G5
	if c != cG {
		goto i
	}
n:
	dr = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[218])))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bE == 0 {
		goto as
	}
	dt = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	as = dt
at:
	if as != 0 {
		h = as
		goto j
	}
	e = c
	f = n
	g = 393
	goto a
an:
	cz = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	j = cz
	goto ao
j:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bF + 1
au:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = m.G32
	if dv == dw {
		goto av
	}
	u = h
	q = 0
	S = b + 68
	T = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bK = Fn9126(m, u, S, T)
	a = m.M
	if q == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bK == 0 {
		goto aw
	}
	I = bK
	J = c
	K = h
	goto ab
B:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	e = c
	f = n
	g = bC
	goto a
q:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		e = c
		f = n
		g = F
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		e = c
		f = n
		g = F
		goto a
	}
	bB = E
	bC = F
	goto B
ap:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aq
	}
	E = j
	F = 392
	goto q
b:
	e = c
	f = 0
	g = t
	goto a
z:
	aX = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[219])))
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[220])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if A == 0 {
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		s = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	s = A
C:
	a1 = m.Env.PySequence_Contains(m, s, c)
	a = m.M
	if 0 <= a1 {
		goto ay
	}
	E = s
	F = 394
	goto q
D:
	if aW != 0 {
		goto n
	}
	goto z
i:
	o = m.Env.PyObject_RichCompare(m, c, z, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = n
		g = ah
		goto a
	}
	cL = m.G26
	if o == cL {
		goto E
	}
	cM = m.G14
	if o == cM {
		goto E
	}
	cN = m.G5
	if o != cN {
		goto az
	}
E:
	cO = m.G26
	aj = base.B2i32(o == cO)
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if aj < 0 {
		t = ah
		goto b
	}
	aW = aj
	goto D
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G25
	if ai == cH {
		goto i
	}
	cI = m.G27
	if ai != cI {
		goto aB
	}
	if c == z {
		goto n
	}
	goto i
aB:
	cJ = m.G33
	if ai != cJ {
		goto i
	}
	if c == z {
		goto n
	}
	cK = m.Env.PyUnicode_Equal(m, c, z)
	a = m.M
	aW = base.B2i32(cK != 0)
	goto D
az:
	cP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aj = cP
	goto aA
ax:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aZ, cT)
	a = m.M
	if cU != 0 {
		goto aC
	}
	e = c
	f = n
	g = 394
	goto a
G:
	a0 = Fn9140(m, ak)
	a = m.M
	if a0 != 0 {
		s = a0
		goto C
	}
	e = c
	f = n
	g = 394
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a1 != 1 {
		goto aD
	}
	cW = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[221])))
	if Q == 0 {
		goto aE
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	al = cX
aF:
	if al != 0 {
		h = al
		goto j
	}
	e = c
	f = 0
	g = 395
	goto a
aD:
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[222])))
	if Q == 0 {
		goto aG
	}
	c0 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = c0
aH:
	B = 396
	if k == 0 {
		t = B
		goto b
	}
	c2 = m.G26
	if k == c2 {
		goto I
	}
	c3 = m.G14
	if k == c3 {
		goto I
	}
	c4 = m.G5
	if k != c4 {
		goto aI
	}
I:
	c5 = m.G26
	a7 = base.B2i32(k == c5)
aJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if a7 != 0 {
		goto K
	}
	ba = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[219])))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[223])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c6, am, c7)
	a = m.M
	if C == 0 {
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		l = C
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	l = C
L:
	db = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[224])))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bf == 0 {
		goto aL
	}
	dd = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	p = dd
aM:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto aN
	}
	if 1073741823 < R {
		goto M
	}
	bg = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = m.G32
	if df == dg {
		goto aO
	}
	x = 0
	bl = b + 68
	D = p
	bm = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn9126(m, D, bl, bm)
	a = m.M
	if x == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	ap = 0
	if y == ap {
		e = c
		f = ap
		g = B
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dh = m.G5
	if y == dh {
		goto P
	}
K:
	dn = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[225])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if by == 0 {
		goto aQ
	}
	dp = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	ar = dp
aR:
	if ar != 0 {
		h = ar
		goto j
	}
	t = 399
	goto b
aE:
	cY = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	al = cY
	goto aF
aG:
	c1 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = c1
	goto aH
aI:
	a6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aJ
	}
	E = k
	F = 396
	goto q
aK:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aS
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bc, c9)
	a = m.M
	if da == 0 {
		t = B
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bd = Fn9140(m, am)
	a = m.M
	if bd == 0 {
		t = B
		goto b
	}
	l = bd
	goto L
aL:
	de = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	p = de
	goto aM
aN:
	if 1073741823 < R {
		t = B
		goto b
	}
	bv = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	bw = 396
	if bv == 0 {
		bB = l
		bC = bw
		goto B
	}
	t = bw
	goto b
aO:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh + 1
aT:
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	x = ao
	bl = b + 64
	D = an
	bm = 2
	goto aP
P:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[226])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bu == 0 {
		goto aV
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	aq = dl
aW:
	if aq != 0 {
		h = aq
		goto j
	}
	e = c
	f = ap
	g = 397
	goto a
O:
	di = m.G5
	if y != di {
		goto K
	}
	goto P
aV:
	dm = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	aq = dm
	goto aW
aQ:
	dq = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	ar = dq
	goto aR
as:
	du = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	as = du
	goto at
av:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
aY:
	at = 3
	au = b + 64
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		u = G
		q = H
		S = au
		T = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = G
	q = H
	S = au
	T = at
	goto o
aw:
	e = c
	f = h
	g = 400
	goto a
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ce, b, cf, ae, af, ay, cg, ch, n, O, ci, cj, ck, P, az int32
	var ag, ah, aA, cl, ai, cm, G, aB, Q, cn, co, cp, aC, aD, aE, cq int32
	var cr, cs, aF, aj, aG, o, ct, aH, cu, aI, cv, cw, d, e, aJ, aK int32
	var aL, cx, cy, R, ak, aM, aN, aO, aP, H, B, aQ, aR, f, aS, aT int32
	var aU, aV, k, cz, aW, aX, p, cA, aY, aZ, a0, c, cB, a1, a2, q int32
	var a3, a4, a5, S, cC, a6, r, cD, T, al, a7, a8, a9, ba, C, I int32
	var bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, U, cE, am, s, cF int32
	var bl, an, bm, ao, bn, cG, t, u, v, l, bo, ap, aq, ar, J, h int32
	var bp, bq, br, bs, cH, cI, cJ, cK, bt, bu, bv, bw, bx, by, bz, cL int32
	var bA, cM, bB, cN, cO, as, bC, bD, cP, at, cQ, cR, bE, cS, cT, cU int32
	var cV, D, bF, bG, bH, bI, bJ, V, bK, cW, bL, bM, E, cX, cY, cZ int32
	var bN, bO, W, bP, c0, c1, c2, c3, bQ, bR, bS, bT, c4, c5, i, j int32
	var w, bU, c6, K, c7, c8, c9, da, db, bV, bW, bX, L, au, bY, bZ int32
	var b0, x, y, F, X, b1, b2, Y, b3, b4, Z, b5, b6, b7, av, aa int32
	var ab, ac, b8, b9, z, A, ca, cb, ad, cc, cd, N int32
	var dc, aw int64
	_, _, _, _ = ck, cp, cX, c2
	ax = 0
	ce = m.G0
	b = ce - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	cf = m.G1
	dc = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	if l3 == ax {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 40053
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 106588
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+105968, b+16)
	a = m.M
b:
	aG = m.G1
	Fn9133(m, aG+40007, 543, aG+3054)
	a = m.M
	N = 0
d:
	m.G0 = b + 96
	return N
e:
	if A == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		N = z
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		N = z
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = z
	goto d
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		z = aa
		A = ab
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9
	if b9 != 0 {
		z = aa
		A = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	z = aa
	A = ab
	goto e
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	b7 = m.G1
	Fn9133(m, b7+40007, F, b7+3054)
	a = m.M
	av = 0
	if y == av {
		z = av
		A = x
		goto e
	}
	aa = av
	ab = x
	ac = y
	goto v
j:
	au = 549
	bY = m.G1
	Fn9133(m, bY+35091, au, bY+3054)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	x = l
	y = g
	F = au
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bU + 1
S:
	c6 = m.G2
	K = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[228])))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	da = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	db = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	bV = Fn9295(m, c7, c6+5216, c8, w, c9, da, db)
	a = m.M
	if bV == 0 {
		L = w
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aa = bV
	ab = l
	ac = g
	goto v
a:
	x = i
	y = 0
	F = j
	goto c
z:
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[233])))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto T
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, aH)
	a = m.M
	d = cv
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	e = 547
	if d != 0 {
		goto V
	}
	i = 0
	j = e
	goto a
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto A
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aE, cr)
	a = m.M
	if cs != 0 {
		goto X
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	i = aF
	j = 547
	goto a
Y:
	if n == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[219])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[234])))
	cm = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ai, cm)
	a = m.M
	if G == ah {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	o = G
	goto z
t:
	if l2 != 1 {
		goto R
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ag = P
	goto k
u:
	cg = m.G1
	ch = Fn9283(m, l3, l1+l2<<2, b+72, b+68, l2, ae, cg+40053)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ch < 0 {
		goto Y
	}
	if l2 != 0 {
		ag = n
		goto k
	}
	if n != 0 {
		ag = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 40053
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 106588
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, O+105968, b+48)
	a = m.M
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto u
A:
	aj = Fn9140(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj != 0 {
		o = aj
		goto z
	}
	i = 0
	j = 547
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
T:
	cw = m.Env.PyObject_GetAttr(m, o, aH)
	a = m.M
	d = cw
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G32
	if cx == cy {
		goto ac
	}
	H = d
	B = aL
	aQ = b + 76
	aR = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	f = Fn9126(m, H, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if B == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if f == k {
		i = k
		j = e
		goto a
	}
	cz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[235])))
	p = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if p == 0 {
		goto ae
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cA)+136))
	if aY != 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		c = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
	c = p
D:
	cB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[236])))
	q = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if q == 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	a6 = a3
	r = q
aj:
	cD = m.G32
	if a6 == cD {
		goto ak
	}
	C = 0
	I = r
	bb = b + 76
	bc = -2147483648
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	g = Fn9126(m, I, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	if C == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if g == bi {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	am = cE
am:
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	if s == 0 {
		goto an
	}
	cF = m.G5
	if s != cF {
		goto ao
	}
an:
	bl = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bl != 0 {
		am = bl
		goto am
	}
	an = 0
	t = an
	u = an
	v = an
ap:
	l = m.Env.PySequence_List(m, g)
	a = m.M
	if l != 0 {
		goto aq
	}
	bo = m.G1
	Fn9133(m, bo+40007, 548, bo+3054)
	a = m.M
	Fn9306(m, U, b+88, b+92, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	J = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if J == 0 {
		goto o
	}
	h = Fn9169(m, c, J)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if h == 0 {
		goto o
	}
	cH = m.G26
	if h == cH {
		goto I
	}
	cI = m.G14
	if h == cI {
		goto I
	}
	cJ = m.G5
	if h != cJ {
		goto ar
	}
I:
	cK = m.G26
	as = base.B2i32(h == cK)
as:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if as < 0 {
		goto o
	}
	if as != 0 {
		goto at
	}
	cP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9158(m, cP, ap, aq, ar)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
o:
	Fn9291(m, U, v, u, t)
	a = m.M
	x = 0
	y = g
	F = e
	goto c
ac:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto K
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	H = R
	B = ak
	aQ = b + 72
	aR = 2
	goto ad
ae:
	c4 = m.G4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetObject(m, c5, aX)
	a = m.M
	i = k
	j = e
	goto a
af:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, p, f, aW)
	a = m.M
	if a0 == 0 {
		i = k
		j = e
		goto a
	}
	c = a0
	goto D
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bQ = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bQ != 0 {
		w = bQ
		goto x
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		L = bR
		goto j
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	L = bT
	goto j
at:
	Fn9101(m, ap)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9101(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	Fn9101(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	Fn9291(m, U, v, u, t)
	a = m.M
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 26493
	c0 = m.G43
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+10539, b)
	a = m.M
	x = W
	y = g
	F = 549
	goto c
n:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		i = k
		j = e
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		i = k
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = k
	j = e
	goto a
ag:
	cY = m.G4
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetObject(m, cZ, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto n
ah:
	S = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, q, f, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	if S == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6 = cC
	r = S
	goto aj
ak:
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto M
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	C = al
	I = T
	bb = b + 72
	bc = 1
	goto al
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bm + 1
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn + 1
az:
	cG = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = cG
	u = s
	v = ao
	goto ap
p:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if D == 0 {
		x = l
		y = g
		F = e
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bJ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[237])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[238])))
	if bK < 1 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cW != 24 {
		goto L
	}
	bL = m.G1
	bM = bK + -1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[238]))) = bM
	E = *(*int32)(unsafe.Add(a, uint32(bL+983044+bM<<2)+1988))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(E))) = aw
	cX = m.Env.PyObject_Init(m, E, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	w = E
	goto x
aA:
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+14034)
	a = m.M
	if cR != 0 {
		goto P
	}
	bE = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		D = bE
		goto p
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		goto P
	}
	cT = m.G1
	cU = m.G24
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+52893)
	a = m.M
P:
	D = 0
	goto p
ar:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	as = cO
	goto as
aq:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	if v == bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cL = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[239])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bB != 0 {
		goto aA
	}
	cN = m.Env.PyObject_Call(m, c, bA, int32(0))
	a = m.M
	D = cN
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	x = l
	y = g
	F = au
	goto c
}
func Fn10368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, G, an, T, ao, U, ap, b4, b5, V, aq, W, ar int32
	var H, b6, b7, b8, b9, ca, as, X, Y, at, cb, au, av, Z, w, x int32
	var cc, cd, ce, cf, aw, k, l, ax, cg, ch, ay, ci, cj, ck, n, az int32
	var cl, cm, aA, cn, co, cp, i, aB, cq, cr, aC, cs, ct, cu, c, aD int32
	var cv, aa, cw, z, aE, aF, cx, cy, cz, aG, aH, o, cA, cB, ab, ac int32
	var aI, aJ, aK, aL, A, aM, y, aN, f, aO, aP, aQ, aR, cC, cD, cE int32
	var cF, aS, aT, aU, aV, cG, cH, h, cI, ad, I, cJ, cK, cL, aW, g int32
	var cM, J, cN, cO, cP, aX, j, cQ, K, cR, cS, cT, aY, p, aZ, cU int32
	var a0, a1, a2, cV, cW, cX, ae, af, ag, ah, a3, B, a4, a5, a6, a7 int32
	var a8, a9, cY, cZ, ai, aj, ba, bb, bc, bd, ak, be, bf, C, D, bg int32
	var bh, bi, bj, L, bk, bl, bm, c0, bn, c1, bo, c2, c3, bp, c4, bq int32
	var c5, br, c6, c7, bs, c8, bt, c9, bu, da, db, bv, bw, bx, by, bz int32
	var bA, bB, d, e, bC, al, bD, r, s, t, N, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, u, v, bN, bO, bP, bQ, bR, bS, q, O, bT, bU int32
	var P, bV, bW, E, Q, dc, dd, de, R, bX, bY, S, bZ, b0, b1, F int32
	var df int64
	_, _ = b8, de
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	df = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 94776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29034
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+105968, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	b1 = m.G1
	Fn10234(m, b1+94725, 375, b1+2132)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 94776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29034
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Q+105968, b+32)
	a = m.M
	goto c
P:
	E = w + 2
	goto b
Q:
	E = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cg = m.G9
	ch = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[242])))
	if ax == cg {
		goto R
	}
	ci = m.G10
	if ax != ci {
		goto S
	}
R:
	cj = Fn10369(m, l, ay)
	a = m.M
	n = cj
T:
	if n == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = m.G9
	cm = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[243])))
	if az == cl {
		goto V
	}
	cn = m.G10
	if az != cn {
		goto W
	}
V:
	co = Fn10369(m, l, aA)
	a = m.M
	i = co
X:
	if i != 0 {
		goto Y
	}
	d = 0
	e = 377
a:
	bC = m.G1
	Fn10234(m, bC+94725, e, bC+2132)
	a = m.M
	u = d
	v = 0
j:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if i == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if u == 0 {
		q = v
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		q = v
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		q = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = q
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		F = q
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		F = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto e
v:
	as = (2 - l2) & 3
	if as == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 64 + l2<<2
	at = as
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cb == 0 {
		E = X
		goto b
	}
	au = X + 1
	av = at + -1
	if av != 0 {
		X = au
		Y = Y + 4
		at = av
		goto aa
	}
	Z = au
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = Z
	x = b + 64 + Z<<2
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if cc == 0 {
		E = w
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cd != 0 {
		goto ac
	}
	E = w + 1
	goto b
M:
	b9 = m.G1
	ca = Fn10325(m, l3, an, b+80, b+64, l2, G, b9+94776)
	a = m.M
	if ca < 0 {
		goto c
	}
	goto v
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	b4 = m.G1
	b5 = Fn10325(m, l3, an, b+80, b+64, l2, G, b4+94776)
	a = m.M
	if b5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto t
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ce == 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cf == 0 {
		goto Q
	}
	aw = w + 4
	if aw != 2 {
		w = aw
		x = x + 16
		goto ab
	}
	goto f
S:
	ck = m.Env.PyObject_GetItem(m, l, ay)
	a = m.M
	n = ck
	goto T
w:
	u = c
	v = 0
	goto j
h:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if r == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bM = m.G1
	Fn10234(m, bM+94725, N, bM+2132)
	a = m.M
	goto w
p:
	bD = 0
	r = al
	s = bD
	t = bD
	N = ad
	goto h
y:
	al = 0
	goto p
q:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = m.G32
	if cA == cB {
		goto ah
	}
	A = o
	aM = b + 80 | 4
	y = 0
	aN = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn10226(m, A, aM, aN)
	a = m.M
	if y == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if f != 0 {
		goto aj
	}
	d = c
	e = 379
	goto a
U:
	aH = m.G1
	Fn10234(m, aH+94725, 376, aH+2132)
	a = m.M
	q = 0
	goto g
W:
	cp = m.Env.PyObject_GetItem(m, l, aA)
	a = m.M
	i = cp
	goto X
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = m.G9
	cr = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[244])))
	if aB == cq {
		goto ak
	}
	cs = m.G10
	if aB != cs {
		goto al
	}
ak:
	ct = Fn10369(m, l, aC)
	a = m.M
	c = ct
am:
	if c != 0 {
		goto an
	}
	d = 0
	e = 378
	goto a
al:
	cu = m.Env.PyObject_GetItem(m, l, aC)
	a = m.M
	c = cu
	goto am
an:
	aD = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[245])))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[246])))
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cv, aa, cw)
	a = m.M
	if z == 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		o = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	o = z
	goto q
ao:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto A
	}
	cx = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aF, cy)
	a = m.M
	if cz != 0 {
		goto ap
	}
	d = c
	e = 379
	goto a
A:
	aG = Fn10227(m, aa)
	a = m.M
	if aG != 0 {
		o = aG
		goto q
	}
	d = c
	e = 379
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	A = ab
	aM = b + 80
	y = ac
	aN = 4
	goto ai
aj:
	cC = m.G26
	if f == cC {
		goto C
	}
	cD = m.G14
	if f == cD {
		goto C
	}
	cE = m.G5
	if f != cE {
		goto as
	}
C:
	cF = m.G26
	aT = base.B2i32(f == cF)
at:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aT == 0 {
		goto au
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[247])))
	h = Fn10224(m, cH)
	a = m.M
	if h != 0 {
		goto av
	}
	d = c
	e = 380
	goto a
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bB = m.G1
	Fn10234(m, bB+94725, 379, bB+2132)
	a = m.M
	goto w
as:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS < 0 {
		goto aw
	}
	aT = aS
	goto at
au:
	c0 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[248])))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bo == 0 {
		goto ax
	}
	c2 = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, k, bn, n)
	a = m.M
	bp = c2
ay:
	if 0 <= bp {
		goto az
	}
	d = c
	e = 382
	goto a
av:
	cI = m.G1
	ad = 381
	I = m.Env.PyObject_Repr(m, n)
	a = m.M
	if I == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[249])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cL = m.G33
	if cK == cL {
		g = I
		goto aA
	}
	aW = Fn10343(m, I, cJ)
	a = m.M
	if aW == 0 {
		goto y
	}
	g = aW
aA:
	cM = m.G1
	J = m.Env.PyObject_Repr(m, i)
	a = m.M
	if J == 0 {
		al = g
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[249])))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = m.G33
	if cO == cP {
		j = J
		goto aB
	}
	aX = Fn10343(m, J, cN)
	a = m.M
	if aX == 0 {
		al = g
		goto p
	}
	j = aX
aB:
	cQ = m.G1
	K = m.Env.PyObject_Repr(m, c)
	a = m.M
	if K == 0 {
		r = g
		s = j
		t = 0
		N = ad
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[249])))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cT = m.G33
	if cS == cT {
		p = K
		goto F
	}
	aY = Fn10343(m, K, cR)
	a = m.M
	if aY != 0 {
		p = aY
		goto F
	}
	r = g
	s = j
	t = 0
	N = ad
	goto h
F:
	aZ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	B = Fn10344(m, b+80, 6, cV+cW+cX+48, a2<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a2)>>(uint(ag)%32))&ah|(a1<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a1)>>(uint(ag)%32))&ah)|(a3<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a3)>>(uint(ag)%32))&ah))
	a = m.M
	if B == 0 {
		r = g
		s = j
		t = p
		N = 380
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = m.G32
	if cY == cZ {
		goto aC
	}
	ak = 0
	be = b + 76
	bf = -2147483647
	C = h
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	D = Fn10226(m, C, be, bf)
	a = m.M
	Fn10208(m, ak)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	L = 380
	if D == 0 {
		d = c
		e = L
		goto a
	}
	bk = 0
	Fn10265(m, D, bk, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		d = c
		e = L
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		d = c
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = c
	e = L
	goto a
aC:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	ak = aj
	be = b + 72
	bf = 2
	C = ai
	goto aD
ax:
	c3 = m.Env.PyObject_SetAttr(m, k, bn, n)
	a = m.M
	bp = c3
	goto ay
az:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[252])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto aG
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, k, bq, i)
	a = m.M
	bs = c6
aH:
	if 0 <= bs {
		goto aI
	}
	d = c
	e = 383
	goto a
aG:
	c7 = m.Env.PyObject_SetAttr(m, k, bq, i)
	a = m.M
	bs = c7
	goto aH
aI:
	c8 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[253])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bu == 0 {
		goto aJ
	}
	da = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, k, bt, c)
	a = m.M
	bv = da
aK:
	if 0 <= bv {
		goto aL
	}
	d = c
	e = 384
	goto a
aJ:
	db = m.Env.PyObject_SetAttr(m, k, bt, c)
	a = m.M
	bv = db
	goto aK
aL:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		u = c
		v = bw
		goto j
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	u = c
	v = by
	goto j
}
