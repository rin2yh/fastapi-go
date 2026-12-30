//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p72"
	"unsafe"
)

func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, e, az, o, h, B, aA, aB, aC, C, aD, aE, D, E, p, aF int32
	var F, b, s, G, f, aG, aH, H, aI, t, I, u, J, v, K, w int32
	var L, N, aJ, aK, aL, O, P, Q, R, S, T, U, q, V, W, X int32
	var aM, x, aN, j, Y, Z, aO, aP, aQ, aa, d, aR, aS, y, z, ab int32
	var ac, ad, ae, k, af, i, ag, aT, c, ah, ai, aj, ak, aU, aV, aW int32
	var aX, al, am, an, ao, aY, ap, aZ, aq, a0, ar, a1, a2, l, n, r int32
	var as, at, au, av, A, a3, aw, g, ax int32
	_ = aC
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if az != 0 {
		ax = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 85806
	aA = m.G37
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, B+9457, e)
	a = m.M
a:
	A = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == A {
		g = A
		goto b
	}
	aw = m.G1
	Fn912(m)
	a = m.M
	Fn814(m, aw+31976, 95, aw+3294)
	a = m.M
	g = A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn827(m, l0)
	a = m.M
	ax = g
q:
	m.G0 = e + 16
	return ax
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = m.G30
	if C == aD {
		goto s
	}
	aE = m.G31
	if C != aE {
		goto t
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
u:
	b = h
	s = E
	G = 0
v:
	f = G
w:
	if s != 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != aH {
		goto y
	}
	if H <= f {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aI+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I < 1073741824 {
		v = t
		K = I
		goto g
	}
	w = t
h:
	T = w
	U = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if q == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	d = j
i:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G21
	if aR == aS {
		goto B
	}
	k = d
	af = -2147483647
	i = 0
	ag = e + 12
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	c = Fn811(m, k, ag, af)
	a = m.M
	if i == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aU = m.G12
	if c == aU {
		goto k
	}
	aV = m.G11
	if c == aV {
		goto k
	}
	aW = m.G5
	if c != aW {
		goto D
	}
k:
	aX = m.G12
	am = base.B2i32(c == aX)
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = U
		goto w
	}
	aY = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ap {
		goto F
	}
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = m.G12
	if 1073741823 < aq {
		g = a0
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a1 = m.G12
	if ar != 0 {
		g = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a2 = m.G12
	g = a2
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	if F == 0 {
		l = p
		goto c
	}
	b = p
	s = F
	G = -1
	goto v
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	Q = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		g = Q
		goto b
	}
	S = m.G11
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	g = S
	goto b
x:
	L = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		T = L
		U = f
		goto z
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto d
	}
	aJ = m.G25
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn838(m, N, aK)
	a = m.M
	if aL == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	w = v
	goto h
y:
	if H <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		w = u
		goto h
	}
	v = u
	K = J
	goto g
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn817(m, x)
	a = m.M
	if aa == 0 {
		l = b
		goto c
	}
	d = aa
	goto i
B:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	af = 2
	i = z
	ag = e + 8
	goto C
D:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto E
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dP = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 19097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 95378
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, R+94797, b)
	a = m.M
b:
	cy = m.G1
	Fn1806(m, cy+19070, 1167, cy+2056)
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
	Fn1806(m, cs+19070, e, cs+2056)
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
	aC = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[3])))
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
	cC = Fn2072(m, l3, l1+l2<<2, b+56, b+52, l2, ac, cB+19097)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 19097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 95378
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, P+94797, b+32)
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
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[6])))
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
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aI, cQ)
	a = m.M
	if cR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aJ = Fn1813(m, ae)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[3])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[7])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[8])))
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
	c4 = m.G12
	if f == c4 {
		goto z
	}
	c5 = m.G11
	if f == c5 {
		goto z
	}
	c6 = m.G5
	if f != c6 {
		goto au
	}
z:
	c7 = m.G12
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
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9])))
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
	de = m.G21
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
	h = Fn1802(m, H, bd, be, bf)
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
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a7, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a8 = Fn1813(m, af)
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
	df = m.G12
	if h == df {
		goto E
	}
	dg = m.G11
	if h == dg {
		goto E
	}
	dh = m.G5
	if h != dh {
		goto aD
	}
E:
	di = m.G12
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
	dj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[3])))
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
	dl = m.G15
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
	bs = Fn1813(m, aj)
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
	dx = m.G21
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
	s = Fn1802(m, J, bJ, bK, bL)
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[11])))
	dC = m.G5
	i = Fn1801(m, dB)
	a = m.M
	if i == 0 {
		cb = dC
		goto M
	}
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[8])))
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
	dO = m.G21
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
	b5 = Fn1802(m, K, b3, b4, 0)
	a = m.M
	Fn1763(m, ap)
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
func Fn2520(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[13]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[15]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+76223, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 54940
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[17]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+160832+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+160880+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+833540+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[19])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[20])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[24])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[25])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[26])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[29])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[30])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[12])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[13])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[32])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[13])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[12])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[12]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[12])))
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
	m.Env.PyErr_SetString(m, co, cm+93208)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+54940)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+54940, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21])))
	v = Fn2521(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[13])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[26])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+4131, bA+54935, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+54935)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[32]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+4131, bI+54935, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[32])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[33]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[32])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[32]))) = b7 + b8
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
func Fn2636(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[36]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+76223, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 16296
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[38]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[39]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+161856+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+161904+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+834084+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[41])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[43])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[44])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[45])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[46])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[47])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[49])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[50])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[52])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[34])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[35])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[53])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[54])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[35])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[34]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[34])))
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
	m.Env.PyErr_SetString(m, co, cm+88745)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+16296)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[34])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+16296, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	v = Fn2637(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+1578, bA+16291, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+16291)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[53]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[54]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+1578, bI+16291, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[54])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[53]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[54])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[54])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[54]))) = b7 + b8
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
func Fn2641(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[56]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[58]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+76223, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 39979
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[60]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+162032+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+162080+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+834196+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[63])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[64])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[65])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[67])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[68])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[69])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[71])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[72])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[74])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[56])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[56])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[57])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[75])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[76])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[57])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[56])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[56]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[56])))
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
	m.Env.PyErr_SetString(m, co, cm+91679)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+39979)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+39979, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[65])))
	v = Fn2642(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[57])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+2698, bA+39974, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+39974)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[75]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[76]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+2698, bI+39974, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[76])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[77]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[75]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[76])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[76])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[76]))) = b7 + b8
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
func Fn2646(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[78]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[79]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+76223, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 11969
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[82]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[83]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[84]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+162208+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+162256+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+834308+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[85])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[86])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[87])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[88])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[89])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[90])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[93])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[94])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[95])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[96])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[78])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[79])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[97])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[98])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[79])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[78])))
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
	m.Env.PyErr_SetString(m, co, cm+88087)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+11969)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+11969, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	v = Fn2647(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[79])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[79])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[92])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+1318, bA+11964, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+11964)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[98]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+1318, bI+11964, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[98])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[97]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[98]))) = b7 + b8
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
func Fn2651(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[100]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[101]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[102]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+76223, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 7261
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[104]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[105]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+162400+J))))
	aW = cw & 63
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+162448+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+834420+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[107])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[109])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[110])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[111])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[112])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[113])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[116])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[117])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[118])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[100])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[100])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[101])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[119])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[120])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[101])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[100])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[100]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[100])))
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
	m.Env.PyErr_SetString(m, co, cm+87669)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+7261)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+7261, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[109])))
	v = Fn2652(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[101])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+1146, bA+7256, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+7256)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+1146, bI+7256, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[120])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[121]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[119]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[120])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[120])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[120]))) = b7 + b8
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
func Fn3224(m *base.Module, l0 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[122]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123]))) = I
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
	aH = m.Env.PyImport_AddModuleRef(m, aG+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[124]))) = aH
	if aH == 0 {
		p = J
		goto e
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125]))) = aJ
	if aJ == 0 {
		p = J
		goto e
	}
	aK = 0
	Y = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[122])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	cj = m.Env.PyObject_SetAttrString(m, ch, Y+76223, ci)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 14132
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 49329
	aM = e + 32
	cl = m.Env.PyOS_snprintf(m, aM, int32(200), aa+66380, e)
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
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[126]))) = aO
	if aO == ac {
		p = ac
		goto e
	}
	ad = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+95378, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[127]))) = aQ
	if aQ == ad {
		p = ad
		goto e
	}
	ae = 0
	aR = m.G1
	aS = m.Env.PyUnicode_FromStringAndSize(m, aR+95378, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128]))) = aS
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
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aT+192496+K))))
	aU = co & 31
	aV = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aT+192544+ag, aU, aV)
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
	*(*int32)(unsafe.Add(a, uint32(cq+840932+K+24))) = N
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[129])))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = g
		b = h
		goto a
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[130])))
	cw = m.Env.PyObject_Hash(m, cv)
	a = m.M
	if cw == -1 {
		c = g
		b = h
		goto a
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[131])))
	cz = m.Env.PyObject_Hash(m, cy)
	a = m.M
	if cz == -1 {
		c = g
		b = h
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[132])))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		c = g
		b = h
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[133])))
	cF = m.Env.PyObject_Hash(m, cE)
	a = m.M
	if cF == -1 {
		c = g
		b = h
		goto a
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[134])))
	cI = m.Env.PyObject_Hash(m, cH)
	a = m.M
	if cI == -1 {
		c = g
		b = h
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[135])))
	cL = m.Env.PyObject_Hash(m, cK)
	a = m.M
	if cL == -1 {
		c = g
		b = h
		goto a
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[136])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[137])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[138])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[139])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[140])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[141])))
	if c2 == 0 {
		goto I
	}
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[122])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[135])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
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
	c8 = m.Env.PyDict_GetItemString(m, aj, c7+14132)
	a = m.M
	if c8 != 0 {
		goto J
	}
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	da = m.Env.PyDict_SetItemString(m, aj, aX+14132, c9)
	a = m.M
	if da < 0 {
		goto f
	}
J:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
	n = Fn3225(m, dc, e+32)
	a = m.M
	if n == 0 {
		goto f
	}
	aZ = 1
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[131])))
	x = Fn3226(m, n, a0)
	a = m.M
	if x == 0 {
		bg = n
		bh = aZ
		goto p
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[123])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
	o = Fn3225(m, di, e+32)
	a = m.M
	if o != 0 {
		goto K
	}
	c = 1
	b = 2
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[122])))
	if dr == 0 {
		goto L
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[123])))
	if c^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[142])))
	if E == 0 {
		goto h
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[143])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[122])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[122]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[122])))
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
	m.Env.PyErr_SetString(m, cg, ce+88332)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[132])))
	y = Fn3226(m, o, a7)
	a = m.M
	if y == 0 {
		bg = o
		bh = a6
		goto p
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[123])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[137])))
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
	aq = m.Env.PyCode_NewEmpty(m, bu+1435, bu+14127, b)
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
	m.Env.PyErr_SetString(m, dA, dy+14127)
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
	t = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[142])))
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
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142]))) = T
	*(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[143]))) = 274877906945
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
	bD = m.Env.PyCode_NewEmpty(m, bC+1435, bC+14127, b)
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[143])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144]))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[142]))) = ax
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[143])))
	b0 = dO
ae:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[143]))) = b0 + 1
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
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	dz = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+94797, b)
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
	Fn4144(m, b0+69511, 171, b0+2989)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24961
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, L+94797, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[147])))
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
	Fn4144(m, bP+69511, e, bP+2989)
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
	b9 = Fn4275(m, l3, ae, b+56, b+72, l2, z, b8+74495)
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
	b4 = Fn4275(m, l3, ae, b+56, b+72, l2, z, b3+74495)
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
	cj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[148])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[150])))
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
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, av, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn4147(m, W)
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
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[151])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if aC == 0 {
		goto ad
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+12646)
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
	cy = m.G14
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+45831)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[152])))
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
	cC = m.G12
	if c == cC {
		goto x
	}
	cD = m.G11
	if c == cD {
		goto x
	}
	cE = m.G5
	if c != cE {
		goto ag
	}
x:
	cF = m.G12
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
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[155])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[156])))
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
	Fn4144(m, be+31868, bd, be+2989)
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
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	g = Fn4288(m, cR, cQ+2227, cS, o, cT, cU, cV)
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
	cX = m.G48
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
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[148])))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[162])))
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
	B = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[163])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[164])))
	if aV < 1 {
		goto aw
	}
	cI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cI == 28 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[164]))) = aX
		n = *(*int32)(unsafe.Add(a, uint32(aW+847380+aX<<2)+1876))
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
	cN = m.G15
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
	a5 = Fn4147(m, Y)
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
	br = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[165])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[166])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[167])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[168])))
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
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, az, cv, S, aA, ae, aB, af, aC, cw, cx, ag, aD, ah, aE int32
	var T, cy, cz, cA, cB, cC, aF, ai, aj, aG, cD, aH, aI, ak, z, A int32
	var cE, cF, cG, cH, aJ, aK, h, c, cI, al, cJ, H, aL, aM, cK, cL int32
	var cM, aN, o, cN, aO, cO, aP, cP, cQ, w, aQ, aR, aS, aT, aU, aV int32
	var cR, cS, am, an, aW, aX, aY, aZ, a0, B, I, a1, a2, a3, a4, a5 int32
	var a6, a7, cT, cU, cV, cW, a8, cX, a9, cY, cZ, x, c0, ba, U, c1 int32
	var c2, c3, bb, e, bc, bd, c4, be, bf, V, c5, c6, c7, bg, i, c8 int32
	var bh, ao, c9, bi, da, db, s, ap, bj, bk, bl, bm, dc, W, dd, de int32
	var df, bn, t, bo, bp, aq, dg, dh, di, bq, br, dj, dk, dl, ar, as int32
	var at, au, bs, J, bt, bu, bv, bw, bx, by, dm, dn, K, bz, bA, bB int32
	var bC, bD, bE, bF, do, bG, dp, bH, dq, dr, d, bI, bJ, ds, dt, j int32
	var bK, bL, C, bM, bN, bO, du, dv, bP, bQ, bR, dw, av, X, bS, f int32
	var dx, bT, dy, dz, aw, bU, dA, dB, dC, dD, ax, bV, Y, bW, bX, bY int32
	var bZ, u, p, q, r, b0, b1, ay, b2, b3, b4, b5, y, D, E, F int32
	var G, b6, b7, L, N, O, P, b8, b9, ca, cb, cc, cd, k, l, n int32
	var ce, cf, cg, ch, ci, cj, g, ck, v, Z, cl, cm, aa, cn, co, Q int32
	var ab, dE, dF, dG, ac, cp, cq, ad, cr, cs, ct, R int32
	var dH int64
	_, _ = cA, dG
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	dH = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto p
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto q
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 13279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+94797, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ct = m.G1
	Fn4859(m, ct+13260, 335, ct+1878)
	a = m.M
	R = 0
g:
	m.G0 = b + 112
	return R
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 13279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 24961
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ab+94797, b+32)
	a = m.M
	goto e
T:
	Q = z + 2
	goto d
U:
	Q = z + 3
	goto d
h:
	aK = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[171])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[172])))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cI, al, cJ)
	a = m.M
	if H == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aL {
		o = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
	o = H
r:
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[173])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aP == 0 {
		goto W
	}
	cP = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	w = cP
X:
	if w != 0 {
		goto Y
	}
	bj = o
	bk = 0
	bl = 342
Z:
	bm = 0
	y = bj
	D = bm
	E = bm
	F = bk
	G = bl
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if F == 0 {
		k = D
		l = E
		n = G
		goto b
	}
	L = D
	N = E
	O = F
	P = G
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		k = L
		l = N
		n = P
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		k = L
		l = N
		n = P
		goto b
	}
	ca = L
	cb = N
	cc = O
	cd = P
aa:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	k = ca
	l = cb
	n = cd
b:
	if l == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		g = n
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		g = n
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		g = n
		goto a
	}
	ci = k
	cj = n
ab:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	g = cj
a:
	ck = m.G1
	Fn4859(m, ck+13260, g, ck+1878)
	a = m.M
	v = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		R = v
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		R = v
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		R = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	R = v
	goto g
u:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 64 + l2<<2
	aG = aF
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cD == 0 {
		Q = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ak
	A = b + 64 + ak<<2
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if cE == 0 {
		Q = z
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cF != 0 {
		goto af
	}
	Q = z + 1
	goto d
Q:
	cB = m.G1
	cC = Fn4959(m, l3, aA, b+80, b+64, l2, S, cB+13279)
	a = m.M
	if cC < 0 {
		goto e
	}
	goto u
p:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cw = m.G1
	cx = Fn4959(m, l3, aA, b+80, b+64, l2, S, cw+13279)
	a = m.M
	if cx < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto q
af:
	cG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cG == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cH == 0 {
		goto U
	}
	aJ = z + 4
	if aJ != 2 {
		z = aJ
		A = A + 16
		goto ae
	}
	goto h
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto v
	}
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aM, cL)
	a = m.M
	if cM != 0 {
		goto ak
	}
	g = 342
	goto a
v:
	aN = Fn4855(m, al)
	a = m.M
	if aN != 0 {
		o = aN
		goto r
	}
	g = 342
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
W:
	cQ = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	w = cQ
	goto X
w:
	b5 = 0
	y = x
	D = b5
	E = ba
	F = b5
	G = 346
	goto i
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	ay = 0
	if q == ay {
		k = ay
		l = p
		n = r
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		k = ay
		l = p
		n = r
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = 0
	if b3 != 0 {
		k = b4
		l = p
		n = r
		goto b
	}
	ca = b4
	cb = p
	cc = q
	cd = r
	goto aa
al:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G31
	if du != dv {
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP <= 1073741823 {
		goto an
	}
	f = j
n:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bT == 0 {
		goto ao
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12646)
	a = m.M
	if dz == 0 {
		goto ap
	}
	u = d
	p = 0
	q = f
	r = C
	goto c
y:
	bO = 0
	u = bM
	p = bO
	q = bO
	r = bN
	goto c
z:
	do = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[174])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bH == 0 {
		goto aq
	}
	dq = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	d = dq
ar:
	if d != 0 {
		goto as
	}
	g = 347
	goto a
at:
	dc = m.G1
	W = m.Env.PyObject_Str(m, s)
	a = m.M
	if W != 0 {
		goto au
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aS = m.Env.PyObject_IsInstance(m, h, w)
	a = m.M
	if aS == -1 {
		bM = w
		bN = 342
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aS == 0 {
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G21
	if cR == cS {
		goto ax
	}
	a0 = b + 84
	B = 0
	I = c
	a1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	a2 = Fn4845(m, I, a0, a1)
	a = m.M
	if B == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if a2 != 0 {
		v = a2
		goto j
	}
	g = 343
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G33
	if a7 == cT {
		goto z
	}
	cU = m.G33
	cV = m.Env.PyType_IsSubtype(m, a7, cU)
	a = m.M
	if cV != 0 {
		goto z
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[175])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto az
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = cY
aA:
	if x != 0 {
		goto aB
	}
	g = 346
	goto a
ax:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a0 = b + 80
	B = an
	I = am
	a1 = 2
	goto ay
az:
	cZ = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = cZ
	goto aA
aB:
	c0 = m.G1
	ba = 0
	U = m.Env.PyObject_Str(m, x)
	a = m.M
	if U == ba {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[176])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c3 = m.G20
	if c2 == c3 {
		e = U
		goto aE
	}
	bb = Fn4995(m, U, c1)
	a = m.M
	if bb == 0 {
		goto w
	}
	e = bb
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c4 = m.G1
	be = 0
	bf = 346
	V = m.Env.PyObject_Repr(m, h)
	a = m.M
	if V == 0 {
		L = be
		N = 0
		O = e
		P = bf
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[176])))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c7 = m.G20
	if c6 == c7 {
		i = V
		goto F
	}
	bg = Fn4995(m, V, c5)
	a = m.M
	if bg != 0 {
		i = bg
		goto F
	}
	L = be
	N = 0
	O = e
	P = bf
	goto t
F:
	c8 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[175])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bi == 0 {
		goto aF
	}
	da = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ao, bh)
	a = m.M
	s = da
aG:
	ap = 346
	if s != 0 {
		goto at
	}
	bj = i
	bk = e
	bl = ap
	goto Z
aF:
	db = m.Env.PyObject_GetAttr(m, ao, bh)
	a = m.M
	s = db
	goto aG
au:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[176])))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = m.G20
	if de == df {
		t = W
		goto G
	}
	bn = Fn4995(m, W, dd)
	a = m.M
	if bn != 0 {
		t = bn
		goto G
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
G:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	aq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = 25
	as = 31
	at = 2
	au = 7
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = Fn4996(m, b+80, 6, dj+dk+dl+40, br<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(br)>>(uint(at)%32))&au|(bq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bq)>>(uint(at)%32))&au)|(bs<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bs)>>(uint(at)%32))&au))
	a = m.M
	if J == 0 {
		y = i
		D = t
		E = 0
		F = e
		G = 345
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	K = Fn4845(m, dn, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	bB = 345
	if K == 0 {
		g = bB
		goto a
	}
	bC = 0
	Fn4891(m, K, bC, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		g = bB
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	bF = 345
	if bE != 0 {
		g = bF
		goto a
	}
	ci = K
	cj = bF
	goto ab
aq:
	dr = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	d = dr
	goto ar
as:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
aH:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	j = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = 347
	if j != 0 {
		goto al
	}
	bM = d
	bN = C
	goto y
N:
	if 1073741823 < av {
		f = X
		goto n
	}
	bS = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		f = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = X
	goto n
am:
	bR = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if bR != 0 {
		goto aI
	}
	u = d
	p = j
	q = 0
	r = C
	goto c
an:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	av = bQ
	X = j
	goto N
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	av = dw
	X = bR
	goto N
O:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		v = Y
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		v = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = Y
	goto j
ao:
	ax = 0
	bV = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if bV == ax {
		u = d
		p = ax
		q = f
		r = C
		goto c
	}
	Y = bV
	goto O
ap:
	aw = 0
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, d, f, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		Y = bU
		goto O
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		u = d
		p = aw
		q = f
		r = C
		goto c
	}
	dB = m.G1
	dC = m.G14
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+45831)
	a = m.M
	u = d
	p = aw
	q = f
	r = C
	goto c
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	dw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 24961
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, V+94797, b+16)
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
	Fn5134(m, cp+45360, 870, cp+2003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 24961
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ag+94797, b+48)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[185])))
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
	Fn5134(m, ca+45360, v, ca+2003)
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
	cy = Fn5294(m, l3, aH, b+80, ao, b+72, l2, U, cx+45370, ao)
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
	ct = Fn5294(m, l3, aH, b+80, al, b+72, l2, U, cs+45370, al)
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
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aT, cH)
	a = m.M
	if cI == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn5132(m, as)
	a = m.M
	if aU == 0 {
		goto z
	}
	p = aU
	goto w
U:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = m.G21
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
	i = Fn5122(m, I, a3, a4)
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
	cP = m.G30
	if be == cP {
		goto am
	}
	cQ = m.G31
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
	cW = m.G30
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
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[186])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[186])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[187])))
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
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn5158(m, bo, cZ)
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
	C = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[188])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[189])))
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
	de = m.G20
	if bM == de {
		goto aE
	}
	df = m.G5
	if r != df {
		bN = m.G1
		dg = *(*int32)(unsafe.Add(a, uint32(bM)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bN + 25192
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
		dh = m.G10
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bN+24732, b)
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
	K = Fn5122(m, dl, b+84, -2147483647)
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
	Fn5167(m, K, E, E, E)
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
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b2, b, L, N, O, an, P, ao, Q, ap, R, aq, S, ar, b3 int32
	var b4, b5, b6, as, b7, b8, b9, T, ca, U, cb, V, cc, W, at, au int32
	var X, av, Y, aw, Z, ax, aa, ay, cd, az, ce, cf, o, cg, aA, aB int32
	var ch, ci, cj, ck, aC, aD, d, cl, cm, cn, aE, aF, co, aG, cp, ab int32
	var cq, p, aH, aI, cr, cs, ct, aJ, cu, ac, cv, q, aK, aL, cw, cx int32
	var cy, aM, h, cz, cA, ad, ae, aN, aO, aP, aQ, aR, k, r, aS, f int32
	var aT, aU, aV, aW, cB, cC, cD, cE, aX, aY, aZ, a0, af, a1, cF, e int32
	var a2, cG, ag, cH, s, a3, a4, cI, cJ, cK, a5, i, cL, cM, ah, ai int32
	var a6, a7, a8, a9, l, t, ba, bb, u, bc, bd, be, bf, cN, cO, aj int32
	var ak, bg, bh, bi, bj, v, n, bk, bl, g, bm, bn, bo, bp, bq, br int32
	var cP, cQ, cR, cS, bs, x, y, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, al, bD, cT, bE, c, bF, j, z, bG, bH, A, bI, bJ, B, bK int32
	var bL, C, bM, bN, D, bO, bP, E, F, cU, cV, cW, G, bQ, bR, H int32
	var bS, bT, I, bU, bV, J, bW, bX, K, bY, bZ, b0, w int32
	var b1, cX, cY, cZ int64
	_, _, _ = cg, cj, cW
	am = 0
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	L = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == am {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85799
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	cg = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aA = o + 7248
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto Z
	}
	aB = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, o+94797, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	b0 = m.G1
	Fn5477(m, b0+85794, 141, b0+3391)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 85799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, F+94797, b+32)
	a = m.M
	goto f
b:
	ck = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ck == d {
		goto z
	}
	cl = m.G11
	if d == cl {
		goto z
	}
	cm = m.G5
	if d != cm {
		goto ab
	}
z:
	cn = m.G12
	aF = base.B2i32(d == cn)
ac:
	co = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[193])))
	if aF == 0 {
		goto ad
	}
	cp = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[195])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ab, cq)
	a = m.M
	if p == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		e = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	e = p
A:
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[193])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[196])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if s == 0 {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		i = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a3 + 1
	i = s
B:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G21
	if cL == cM {
		goto ag
	}
	l = 0
	t = i
	ba = b + 68
	bb = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	u = Fn5470(m, t, ba, bb)
	a = m.M
	if l == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if u == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G21
	if cN == cO {
		goto ai
	}
	v = e
	n = 0
	bk = b + 68
	bl = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn5470(m, v, bk, bl)
	a = m.M
	if n == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if g != 0 {
		goto ak
	}
	c = 143
a:
	bF = m.G1
	Fn5477(m, bF+85794, c, bF+3391)
	a = m.M
	j = 0
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		w = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		w = j
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
t:
	switch l2 + -4 {
	case 0:
		au = 1
		goto F
	case 1:
		goto al
	default:
		goto W
	}
u:
	b3 = m.G1
	b4 = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, N, b3+85799)
	a = m.M
	if b4 < 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b5 != 0 {
		goto am
	}
	b6 = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < as {
		goto an
	}
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b7))) = as + 1
an:
	b8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
am:
	if 3 < uint32(l2) {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b9 != 0 {
		goto ao
	}
	E = l2
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto x
V:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto y
ao:
	T = l2 + 1
	if T == 4 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if ca == 0 {
		E = T
		goto e
	}
	U = l2 + 2
	if U == 4 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if cb == 0 {
		E = U
		goto e
	}
	V = l2 + 3
	if V == 4 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if cc == 0 {
		E = V
		goto e
	}
	goto b
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if au == 0 {
		goto b
	}
	cd = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < az {
		goto ay
	}
	ce = m.G11
	*(*int32)(unsafe.Add(a, uint32(ce))) = az + 1
ay:
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	goto b
al:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	au = 0
	goto F
X:
	aA = o + 7675
	goto Y
Z:
	aB = 4
	goto aa
ab:
	aE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto ac
	}
	c = 142
	goto a
G:
	bE = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bE != 0 {
		j = bE
		goto n
	}
	c = 150
	goto a
H:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bA == 0 {
		goto G
	}
	al = m.Env.PyList_New(m, int32(1))
	a = m.M
	if al != 0 {
		goto aA
	}
	c = 144
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c = bz
	goto a
l:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv <= 1073741823 {
		goto aB
	}
	c = 143
	goto a
K:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		c = y
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu == 0 {
		by = x
		bz = y
		goto J
	}
	c = y
	goto a
ad:
	cu = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[194])))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cv)
	a = m.M
	if q == 0 {
		goto aC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		h = q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	h = q
L:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = m.G21
	if cz == cA {
		goto aD
	}
	aR = b + 68
	k = 0
	r = h
	aS = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn5470(m, r, aR, aS)
	a = m.M
	if k == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto M
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if f != 0 {
		goto aF
	}
	c = 148
	goto a
ae:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto N
	}
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aI, cs)
	a = m.M
	if ct != 0 {
		goto aG
	}
	c = 143
	goto a
N:
	aJ = Fn5484(m, ab)
	a = m.M
	if aJ != 0 {
		e = aJ
		goto A
	}
	c = 143
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aC:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto O
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy != 0 {
		goto aH
	}
	c = 148
	goto a
O:
	aM = Fn5484(m, ac)
	a = m.M
	if aM != 0 {
		h = aM
		goto L
	}
	c = 148
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto P
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	aR = b + 64
	k = ae
	r = ad
	aS = 3
	goto aE
aF:
	cB = m.G12
	if f == cB {
		goto Q
	}
	cC = m.G11
	if f == cC {
		goto Q
	}
	cD = m.G5
	if f != cD {
		goto aK
	}
Q:
	cE = m.G12
	aY = base.B2i32(f == cE)
aL:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aY == 0 {
		goto G
	}
	af = m.Env.PyList_New(m, int32(1))
	a = m.M
	if af != 0 {
		goto aM
	}
	c = 149
	goto a
aK:
	aX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto aL
	}
	x = f
	y = 148
	goto K
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d
	j = af
	goto n
af:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aO
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a4, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a5 = Fn5484(m, ag)
	a = m.M
	if a5 == 0 {
		goto l
	}
	i = a5
	goto B
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aP:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aQ:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto S
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	l = ai
	t = ah
	ba = b + 64
	bb = 3
	goto ah
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg + 1
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	v = aj
	n = ak
	bk = b + 64
	bl = 3
	goto aj
ak:
	cP = m.G12
	if g == cP {
		goto U
	}
	cQ = m.G11
	if g == cQ {
		goto U
	}
	cR = m.G5
	if g != cR {
		goto aT
	}
U:
	cS = m.G12
	bA = base.B2i32(g == cS)
	goto H
aT:
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bs {
		bA = bs
		goto H
	}
	x = g
	y = 143
	goto K
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	bx = 143
	if bw != 0 {
		c = bx
		goto a
	}
	by = e
	bz = bx
	goto J
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = d
	j = al
	goto n
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 32586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 24961
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+94797, b)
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
	Fn5477(m, b2+32568, 385, b2+3391)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 32586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 24961
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+94797, b+32)
	a = m.M
	goto d
U:
	L = v + 2
	goto c
V:
	L = v + 3
	goto c
g:
	ch = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == i {
		goto u
	}
	ci = m.G11
	if i == ci {
		goto u
	}
	cj = m.G5
	if i != cj {
		goto W
	}
u:
	ck = m.G12
	aI = base.B2i32(i == ck)
X:
	if aI != 0 {
		goto Y
	}
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[199])))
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
	Fn5477(m, bP+32568, g, bP+3391)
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
	cb = Fn5627(m, l3, aw, b+64, b+56, l2, O, ca+32586)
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
	b6 = Fn5627(m, l3, aw, b+64, b+56, l2, O, b5+32586)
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
	cq = m.G30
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
	cv = Fn5689(m, i)
	a = m.M
	c = cv
	goto w
al:
	cu = Fn5688(m, i)
	a = m.M
	c = cu
	goto w
am:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[200])))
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
	cA = m.G12
	if j == cA {
		goto x
	}
	cB = m.G11
	if j == cB {
		goto x
	}
	cC = m.G5
	if j != cC {
		goto ap
	}
x:
	cD = m.G12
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
	z = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[201])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[202])))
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
	dw = m.G21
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
	bK = Fn5470(m, u, S, T)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[193])))
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[203])))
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
	cL = m.G12
	if o == cL {
		goto E
	}
	cM = m.G11
	if o == cM {
		goto E
	}
	cN = m.G5
	if o != cN {
		goto az
	}
E:
	cO = m.G12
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
	cH = m.G33
	if ai == cH {
		goto i
	}
	cI = m.G34
	if ai != cI {
		goto aB
	}
	if c == z {
		goto n
	}
	goto i
aB:
	cJ = m.G20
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
	cS = m.G15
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
	a0 = Fn5484(m, ak)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[204])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[205])))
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
	c2 = m.G12
	if k == c2 {
		goto I
	}
	c3 = m.G11
	if k == c3 {
		goto I
	}
	c4 = m.G5
	if k != c4 {
		goto aI
	}
I:
	c5 = m.G12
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
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[193])))
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[206])))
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
	be = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[207])))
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
	dg = m.G21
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
	y = Fn5470(m, D, bl, bm)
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
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[208])))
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
	c8 = m.G15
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
	bd = Fn5484(m, am)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[209])))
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
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 34029
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 95378
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+94797, b+16)
	a = m.M
b:
	aG = m.G1
	Fn5477(m, aG+33983, 543, aG+3391)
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
	Fn5477(m, b7+33983, F, b7+3391)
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
	Fn5477(m, bY+30163, au, bY+3391)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[212])))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	da = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	db = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[215])))
	bV = Fn5639(m, c7, c6+2987, c8, w, c9, da, db)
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
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[216])))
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
	cq = m.G15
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
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[193])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[217])))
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
	ch = Fn5627(m, l3, l1+l2<<2, b+72, b+68, l2, ae, cg+34029)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 34029
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 95378
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, O+94797, b+48)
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
	aj = Fn5484(m, ai)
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
	cy = m.G21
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
	f = Fn5470(m, H, aQ, aR)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[218])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[219])))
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
	cD = m.G21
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
	g = Fn5470(m, I, bb, bc)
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
	Fn5477(m, bo+33983, 548, bo+3391)
	a = m.M
	Fn5650(m, U, b+88, b+92, b+84)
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
	h = Fn5513(m, c, J)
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
	cH = m.G12
	if h == cH {
		goto I
	}
	cI = m.G11
	if h == cI {
		goto I
	}
	cJ = m.G5
	if h != cJ {
		goto ar
	}
I:
	cK = m.G12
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
	Fn5502(m, cP, ap, aq, ar)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
o:
	Fn5635(m, U, v, u, t)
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
	Fn5445(m, ap)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	Fn5445(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	Fn5445(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	Fn5635(m, U, v, u, t)
	a = m.M
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 22853
	c0 = m.G37
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+9457, b)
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
	V = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[220])))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[221])))
	if bK < 1 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cW != 24 {
		goto L
	}
	bL = m.G1
	bM = bK + -1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[221]))) = bM
	E = *(*int32)(unsafe.Add(a, uint32(bL+858884+bM<<2)+1988))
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
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+12646)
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
	cU = m.G14
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+45831)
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
	bA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[222])))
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
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	df = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[224])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 82996
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24961
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+94797, b)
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
	Fn6578(m, b1+82945, 375, b1+2443)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Q+94797, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[225])))
	if ax == cg {
		goto R
	}
	ci = m.G32
	if ax != ci {
		goto S
	}
R:
	cj = Fn6713(m, l, ay)
	a = m.M
	n = cj
T:
	if n == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = m.G9
	cm = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[226])))
	if az == cl {
		goto V
	}
	cn = m.G32
	if az != cn {
		goto W
	}
V:
	co = Fn6713(m, l, aA)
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
	Fn6578(m, bC+82945, e, bC+2443)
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
	ca = Fn6669(m, l3, an, b+80, b+64, l2, G, b9+82996)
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
	b5 = Fn6669(m, l3, an, b+80, b+64, l2, G, b4+82996)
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
	Fn6578(m, bM+82945, N, bM+2443)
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
	cB = m.G21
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
	f = Fn6570(m, A, aM, aN)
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
	Fn6578(m, aH+82945, 376, aH+2443)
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
	aC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[227])))
	if aB == cq {
		goto ak
	}
	cs = m.G32
	if aB != cs {
		goto al
	}
ak:
	ct = Fn6713(m, l, aC)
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
	cv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[228])))
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[229])))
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
	cx = m.G15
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
	aG = Fn6571(m, aa)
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
	cC = m.G12
	if f == cC {
		goto C
	}
	cD = m.G11
	if f == cD {
		goto C
	}
	cE = m.G5
	if f != cE {
		goto as
	}
C:
	cF = m.G12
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[230])))
	h = Fn6568(m, cH)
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
	Fn6578(m, bB+82945, 379, bB+2443)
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
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[231])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[232])))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cL = m.G20
	if cK == cL {
		g = I
		goto aA
	}
	aW = Fn6687(m, I, cJ)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[232])))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = m.G20
	if cO == cP {
		j = J
		goto aB
	}
	aX = Fn6687(m, J, cN)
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[232])))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cT = m.G20
	if cS == cT {
		p = K
		goto F
	}
	aY = Fn6687(m, K, cR)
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
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[234])))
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
	B = Fn6688(m, b+80, 6, cV+cW+cX+48, a2<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a2)>>(uint(ag)%32))&ah|(a1<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a1)>>(uint(ag)%32))&ah)|(a3<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(a3)>>(uint(ag)%32))&ah))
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
	cZ = m.G21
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
	D = Fn6570(m, C, be, bf)
	a = m.M
	Fn6552(m, ak)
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
	Fn6609(m, D, bk, bk)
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
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[235])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[236])))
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
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, b, K, aq, cb, cc, cd, ar, as, A, at, aa, au, B, ce, ab int32
	var cf, C, av, aw, cg, ch, ci, ax, ac, k, L, ay, cj, ck, cl, cm int32
	var az, cn, aA, co, cp, u, ad, cq, cr, N, O, aB, aC, aD, aE, D int32
	var aF, v, aG, e, aH, aI, aJ, aK, aL, aM, aN, cs, aO, aP, l, ct int32
	var aQ, aR, aS, c, cu, aT, aU, n, aV, aW, aX, P, cv, aY, o, cw int32
	var Q, ae, aZ, a0, a1, a2, E, w, a3, a4, a5, f, a6, a7, a8, a9 int32
	var ba, bb, bc, R, cx, af, p, cy, bd, ag, be, ah, bf, cz, q, r int32
	var s, cA, bg, cB, cC, cD, d, ai, cE, bh, cF, cG, aj, cH, cI, cJ int32
	var cK, bi, S, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, cL, bu int32
	var cM, bv, cN, cO, cP, bw, cQ, cR, cS, cT, x, bx, by, bz, bA, cU int32
	var cV, bB, bC, cW, cX, y, bD, ak, al, am, F, g, bE, bF, bG, bH int32
	var cY, cZ, c0, c1, c2, an, bI, bJ, c3, ao, bK, T, bL, c4, c5, c6 int32
	var bM, c7, h, c8, c9, U, V, bN, bO, bP, bQ, G, bR, z, bS, ap int32
	var bT, bU, bV, bW, i, j, W, bX, bY, H, I, X, bZ, b0, Y, b1 int32
	var b2, b3, J, Z, b4, b5, b6, b7, b8, b9, t int32
	_, _, _ = cl, cD, c6
	ca = m.G0
	b = ca - 64
	m.G0 = b
	if l2 == 0 {
		goto r
	}
	K = 0
	aq = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aq < K {
		t = K
		goto b
	}
	if aq == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&4 != 0 {
		goto M
	}
	cd = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if cd == 0 {
		t = K
		goto b
	}
M:
	ar = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if ar == 0 {
		t = K
		goto b
	}
	A = ar
N:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
O:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	au = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[238])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ab, cf)
	a = m.M
	if C == aa {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	k = C
R:
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 0 {
		goto S
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 51033
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ay+55760, b)
	a = m.M
T:
	i = 0
	j = 93
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		H = i
		I = j
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		H = i
		I = j
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		H = i
		I = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	H = i
	I = j
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	b3 = m.G1
	Fn7540(m, b3+36167, I, b3+1033)
	a = m.M
	J = H
	Z = 0
U:
	if J == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		t = Z
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = Z
b:
	m.G0 = b + 64
	return t
r:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as != 0 {
		A = as
		goto N
	}
	t = 0
	goto b
S:
	cm = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[239])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aA == 0 {
		goto V
	}
	co = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, L, az)
	a = m.M
	u = co
W:
	ad = 93
	if u == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G21
	if cq == cr {
		goto X
	}
	D = k
	aF = b + 44
	v = 0
	aG = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	e = Fn7537(m, D, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if v == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if e == aN {
		goto a
	}
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[240])))
	l = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if l == 0 {
		goto Z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+136))
	if aQ != 0 {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		c = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
	c = l
v:
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[241])))
	n = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if n == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aY = aV
	o = n
ae:
	cw = m.G21
	if aY == cw {
		goto af
	}
	E = o
	w = 0
	a3 = b + 44
	a4 = -2147483648
ag:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	f = Fn7537(m, E, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if w == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	if f == ba {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(R)+92))
	af = cx
ah:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
		goto ai
	}
	cy = m.G5
	if p != cy {
		goto aj
	}
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bd != 0 {
		af = bd
		goto ah
	}
	ag = 0
	q = ag
	r = ag
	s = ag
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cA != 0 {
		goto al
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 66733
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bg+55760, b+32)
	a = m.M
	y = 0
d:
	Fn7524(m, y)
	a = m.M
	bD = m.G1
	Fn7540(m, bD+36167, 94, bD+1033)
	a = m.M
	Fn7612(m, R, b+60, b+56, b+52)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	F = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	g = Fn7605(m, c, F, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if g == 0 {
		goto m
	}
	cY = m.G12
	if g == cY {
		goto A
	}
	cZ = m.G11
	if g == cZ {
		goto A
	}
	c0 = m.G5
	if g != c0 {
		goto am
	}
A:
	c1 = m.G12
	an = base.B2i32(g == c1)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if an < 0 {
		goto m
	}
	if an != 0 {
		goto ao
	}
	c3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7613(m, c3, ak, al, am)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
m:
	Fn7614(m, R, r, q, s)
	a = m.M
	i = f
	j = ad
	goto c
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto C
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci != 0 {
		goto ap
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	i = ax
	j = 93
	goto c
C:
	ac = Fn7549(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	if ac == 0 {
		goto T
	}
	k = ac
	goto R
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
V:
	cp = m.Env.PyObject_GetAttr(m, L, az)
	a = m.M
	u = cp
	goto W
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if T != 0 {
		goto aq
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL + 7569
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, bL+55760, b+16)
	a = m.M
	i = f
	j = 95
	goto c
a:
	i = 0
	j = ad
	goto c
X:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aB + 1
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	D = O
	aF = b + 40
	v = N
	aG = 2
	goto Y
Z:
	cW = m.G4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetObject(m, cX, aP)
	a = m.M
	goto a
aa:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, e, aO)
	a = m.M
	if aS == 0 {
		goto a
	}
	c = aS
	goto v
l:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ab:
	cU = m.G4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetObject(m, cV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto l
ac:
	P = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, n, e, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if P == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aY = cv
	o = P
	goto ae
af:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	E = Q
	w = ae
	a3 = b + 40
	a4 = 1
	goto ag
aj:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = be + 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
aw:
	cz = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	r = ah
	s = cz
	goto ak
al:
	d = m.Env.PyDict_Copy(m, A)
	a = m.M
	if d == 0 {
		y = 0
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if bh == 0 {
		goto ax
	}
	cF = m.G1
	cG = m.Env.Py_EnterRecursiveCall(m, cF+12646)
	a = m.M
	if cG != 0 {
		y = d
		goto d
	}
	aj = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	S = aj
az:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if r == bn {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[242])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bv != 0 {
		goto aA
	}
	cN = m.Env.PyObject_Call(m, c, bu, int32(0))
	a = m.M
	x = cN
H:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if x == 0 {
		i = f
		j = ad
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
ax:
	bi = m.Env.PyObject_Call(m, ai, l1, d)
	a = m.M
	if bi == 0 {
		y = d
		goto d
	}
	S = bi
	goto az
ay:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH != 0 {
		y = d
		goto d
	}
	cI = m.G1
	cJ = m.G14
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+45831)
	a = m.M
	y = d
	goto d
aA:
	cO = m.G1
	cP = m.Env.Py_EnterRecursiveCall(m, cO+12646)
	a = m.M
	if cP != 0 {
		goto J
	}
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		x = bw
		goto H
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ != 0 {
		goto J
	}
	cR = m.G1
	cS = m.G14
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetString(m, cT, cR+45831)
	a = m.M
J:
	x = 0
	goto H
ao:
	Fn7524(m, ak)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	Fn7524(m, al)
	a = m.M
	Fn7524(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	Fn7614(m, R, r, q, s)
	a = m.M
	goto f
am:
	c2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c2
	goto an
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		h = T
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h = c7
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = m.G21
	if c8 == c9 {
		goto aC
	}
	G = h
	bR = -2147483647
	z = 0
	bS = b + 44
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	ap = Fn7537(m, G, bS, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if z == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if ap != 0 {
		goto aE
	}
	H = f
	I = 95
	goto e
aC:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	G = V
	bR = 2
	z = U
	bS = b + 40
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	J = f
	Z = ap
	goto U
}
func Fn9152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, cz, b, aL, ao, ap, aM, aq, aN, ar, aO, cA, cB, aP, cC, aQ int32
	var cD, aR, K, cE, as, cF, L, aS, at, au, aT, av, aU, cG, aV, cH int32
	var aW, B, cI, aX, aY, cJ, cK, cL, l, i, N, z, aZ, cM, cN, C int32
	var a0, a1, a2, a3, cO, a4, cP, a5, cQ, cR, s, a6, e, a7, a8, a9 int32
	var ba, D, cS, cT, f, bb, bc, bd, be, bf, bg, cU, cV, cW, bh, bi int32
	var bj, bk, cX, aw, O, bl, c, cY, cZ, c0, c1, bm, bn, c2, bo, c3 int32
	var bp, c4, c5, t, bq, g, br, bs, bt, E, c6, c7, h, bu, bv, bw int32
	var bx, by, bz, bA, c8, c9, bB, bC, bD, P, da, bE, db, Q, R, ax int32
	var S, bF, T, d, F, n, j, dc, dd, bG, de, ay, bH, az, bI, aA int32
	var bJ, aB, bK, bL, df, dg, dh, bM, bN, U, k, bO, bP, aC, bQ, bR int32
	var V, bS, di, dj, G, bT, bU, aD, bV, W, aE, aF, aG, bW, bX, X int32
	var o, u, v, w, x, bY, bZ, Y, Z, aa, ab, b0, b1, ac, ad, ae int32
	var b2, b3, b4, b5, b6, b7, b8, p, y, q, b9, ca, aH, dk, aI, cb int32
	var cc, aJ, cd, aK, A, ce, cf, cg, ch, ci, af, r, H, cj, ck, ag int32
	var cl, cm, ah, cn, co, ai, cp, cq, cr, aj, dl, dm, dn, ak, cs, ct int32
	var al, cu, cv, am, cw, cx, cy, I, J int32
	var do, dp int64
	_, _, _ = cI, cL, dn
	an = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	if l3 == an {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto h
	}
	if ao == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 18137
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aX = B + 7248
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto ab
	}
	aY = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, B+94797, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto j
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cx
	if cx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cy = m.G1
	Fn9023(m, cy+18117, 210, cy+2340)
	a = m.M
	I = b
	J = 0
e:
	m.G0 = I + 96
	return J
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 18137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 24961
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, aj+94797, b+32)
	a = m.M
	goto h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	if N == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 2
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	C = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if C != 0 {
		goto ad
	}
	cg = i
	ch = 221
ae:
	ci = m.G1
	Fn9023(m, ci+18117, ch, ci+2340)
	a = m.M
	af = cg
	r = b
	H = 0
af:
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if ag == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if ah == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if ai == 0 {
		I = r
		J = H
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cp {
		I = r
		J = H
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		I = r
		J = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	I = r
	J = H
	goto e
r:
	switch l2 + -2 {
	case 0:
		at = an
		goto z
	case 1:
		goto ag
	default:
		goto Y
	}
s:
	cA = m.G1
	cB = Fn9127(m, l3, l1+l2<<2, b+64, b+80, l2, ao, cA+18137)
	a = m.M
	if cB < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		K = aP
		goto ah
	}
	cC = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aQ {
		goto ai
	}
	cD = m.G12
	*(*int32)(unsafe.Add(a, uint32(cD))) = aQ + 1
ai:
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	K = aR
ah:
	if 1 < uint32(l2) {
		l = K
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	as = l2 + 1
	if as == 2 {
		l = K
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+80+as<<2)))
	if cF == 0 {
		cr = as
		goto v
	}
	l = K
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aO + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	goto s
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	goto t
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto u
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if at != 0 {
		l = at
		goto b
	}
	cG = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aV {
		goto ao
	}
	cH = m.G12
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV + 1
ao:
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	l = aW
	goto b
ag:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	at = L
	goto z
Z:
	aX = B + 7675
	goto aa
ab:
	aY = 2
	goto ac
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cO = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[246])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a5 == 0 {
		goto aq
	}
	cQ = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, z, a4)
	a = m.M
	s = cQ
ar:
	if s == 0 {
		goto B
	}
	a6 = 0
	e = Fn9143(m, s, 1, a6)
	a = m.M
	if e != 0 {
		goto as
	}
	ac = 0
	ad = s
	ae = 222
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		p = ac
		y = ae
		q = a6
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	b4 = 0
	if b3 != 0 {
		p = ac
		y = ae
		q = b4
		goto a
	}
	b5 = ac
	b6 = ad
	b7 = ae
	b8 = b4
au:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	p = b5
	y = b7
	q = b8
a:
	b9 = m.G1
	Fn9023(m, b9+18117, y, b9+2340)
	a = m.M
	if p == 0 {
		goto av
	}
	ca = q
	aH = p
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = dk
	cb = ca
	cc = 0
	aJ = aH
ax:
	if 1073741823 < aI {
		goto C
	}
	cd = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	aK = cc
	A = cb
D:
	if A == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	af = C
	r = b
	H = aK
	goto af
aq:
	cR = m.Env.PyObject_GetAttr(m, z, a4)
	a = m.M
	s = cR
	goto ar
B:
	cg = C
	ch = 222
	goto ae
av:
	aK = 0
	A = q
	goto D
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
ay:
	ba = 0
	D = m.Env.PyList_New(m, ba)
	a = m.M
	if D != 0 {
		goto az
	}
	o = e
	u = ba
	v = 0
	w = e
	x = 222
c:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if w == 0 {
		p = v
		y = x
		q = u
		goto a
	}
	Y = u
	Z = v
	aa = w
	ab = x
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b0 <= 1073741823 {
		goto aB
	}
	p = Z
	y = ab
	q = Y
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if f == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cV = m.G30
	if cU != cV {
		goto J
	}
	cW = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if cW == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto aC
	}
	c = f
n:
	cY = m.G12
	if l == cY {
		goto K
	}
	cZ = m.G11
	if l == cZ {
		goto K
	}
	c0 = m.G5
	if l != c0 {
		goto aD
	}
K:
	c1 = m.G12
	bn = base.B2i32(l == c1)
aE:
	if bn != 0 {
		G = 0
		goto f
	}
	c2 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[246])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bp == 0 {
		goto aF
	}
	c4 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, z, bo)
	a = m.M
	t = c4
aG:
	if t != 0 {
		goto aH
	}
	aD = 224
L:
	bV = m.G1
	Fn9023(m, bV+18117, aD, bV+2340)
	a = m.M
	ca = 0
	aH = c
	goto aw
M:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	X = 0
	if aE == X {
		p = aF
		y = aG
		q = X
		goto a
	}
	o = aE
	u = X
	v = aF
	w = X
	x = aG
	goto c
O:
	if 1073741823 < aw {
		c = O
		goto n
	}
	bl = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		c = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = O
	goto n
J:
	bj = m.Env.PySequence_List(m, f)
	a = m.M
	if bj != 0 {
		goto aI
	}
	bk = 0
	W = f
	aE = bk
	aF = bk
	aG = 222
	goto M
aC:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	aw = bi
	O = f
	goto O
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cX
	O = bj
	goto O
aD:
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto aE
	}
	aD = 223
	goto L
f:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT <= 1073741823 {
		goto aJ
	}
	aK = c
	A = G
	goto D
aF:
	c5 = m.Env.PyObject_GetAttr(m, z, bo)
	a = m.M
	t = c5
	goto aG
aH:
	bq = 0
	g = Fn9143(m, t, bq, bq)
	a = m.M
	if g == 0 {
		ac = c
		ad = t
		ae = 224
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 1
aK:
	E = m.Env.PyList_New(m, int32(0))
	a = m.M
	if E == 0 {
		W = g
		aE = g
		aF = c
		aG = 224
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	h = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483645), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto Q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto R
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if h == 0 {
		aD = 224
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G30
	if bA == c8 {
		goto aL
	}
	c9 = m.G31
	if bA != c9 {
		goto aM
	}
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if bB <= 1073741823 {
		goto aN
	}
	T = 0
	d = h
	F = 0
o:
	n = T
	j = 0
p:
	if F != 0 {
		goto aO
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G30
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto aP
	}
	if bG <= n {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(de+n<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bH < 1073741824 {
		aA = ay
		bJ = bH
		goto T
	}
	aB = ay
U:
	U = n + 1
	k = aB
aQ:
	if j == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aC = 0
	bQ = m.Env.PySequence_Contains(m, c, k)
	a = m.M
	if aC <= bQ {
		goto aR
	}
	o = d
	u = k
	v = c
	w = aC
	x = 225
	goto c
V:
	if 1073741823 < ax {
		T = Q
		d = R
		F = S
		goto o
	}
	bF = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		T = Q
		d = R
		F = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = Q
	d = R
	F = S
	goto o
aM:
	P = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if P != 0 {
		goto aS
	}
	Y = 0
	Z = c
	aa = h
	ab = 224
	goto aA
aN:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	bD = 0
	Q = bD
	R = h
	ax = bC
	S = bD
	goto V
aS:
	da = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if bE == 0 {
		o = P
		u = 0
		v = c
		w = h
		x = 224
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = -1
	R = P
	ax = db
	S = bE
	goto V
aT:
	o = d
	u = k
	v = c
	w = aC
	x = 226
	goto c
g:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		G = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		G = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	G = j
	goto f
aO:
	bK = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bK != 0 {
		U = n
		k = bK
		goto aQ
	}
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto g
	}
	df = m.G25
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn9061(m, bL, dg)
	a = m.M
	if dh != 0 {
		goto aU
	}
	o = d
	u = j
	v = c
	w = 0
	x = 224
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
	aB = aA
	goto U
aP:
	if bG <= n {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bI {
		aB = az
		goto U
	}
	aA = az
	bJ = bI
	goto T
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aR:
	if bQ != 0 {
		n = U
		j = k
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bR <= V {
		goto W
	}
	if V <= bR>>1 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+V<<2))) = k
	n = U
	j = k
	goto p
W:
	dj = m.Env.PyList_Append(m, c, k)
	a = m.M
	if dj != -1 {
		n = U
		j = k
		goto p
	}
	goto aT
aJ:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	aI = bU
	cb = G
	cc = c
	aJ = c
	goto ax
aB:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		p = Z
		y = ab
		q = Y
		goto a
	}
	b5 = Z
	b6 = aa
	b7 = ab
	b8 = Y
	goto au
}
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cY, b, c, cZ, c0, aP, c1, c2, c3, F, aQ, c4, c5, aR, aS, T int32
	var c6, aT, U, aU, ap, c7, c8, aV, aq, d, G, aW, aX, aY, e, c9 int32
	var da, aZ, db, ar, a0, as, a1, a2, at, au, a3, a4, dc, dd, de, av int32
	var a5, a6, a7, a8, a9, q, ba, V, bb, bc, H, df, dg, dh, di, bd int32
	var be, bf, z, bg, bh, dj, dk, g, bi, bj, r, bk, dl, dm, dn, do int32
	var bl, bm, bn, bo, bp, bq, br, dp, aw, dq, I, bs, bt, dr, ds, dt int32
	var bu, h, bv, du, ax, dv, J, bw, bx, dw, dx, dy, by, i, dz, dA int32
	var ay, az, bz, bA, bB, bC, K, bD, A, bE, dB, L, bF, bG, bH, bI int32
	var dC, dD, aA, aB, bJ, bK, bL, bM, bN, bO, B, N, dE, bP, dF, dG int32
	var W, bQ, bR, bS, bT, bU, bV, bW, bX, aC, dH, bY, C, bZ, dI, b0 int32
	var b1, b2, b3, b4, dJ, aD, dK, O, b5, b6, dL, dM, dN, b7, f, b8 int32
	var dO, aE, dP, P, b9, ca, dQ, dR, dS, cb, j, dT, dU, aF, aG, cc int32
	var cd, ce, cf, Q, cg, ch, D, dV, s, ci, cj, ck, cl, X, cm, dW int32
	var cn, R, dX, dY, aH, aI, co, cp, cq, cr, cs, E, S, ct, dZ, cu int32
	var d0, d1, Y, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG int32
	var d2, cH, Z, cI, cJ, cK, aK, aL, aM, cL, aa, ab, cM, k, l, n int32
	var o, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, cN, cO int32
	var t, u, v, w, x, cP, cQ, cR, cS, cT, cU, cV, cW, y, aN, d3 int32
	var cX, ao, aO int32
	cY = m.G0
	b = cY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cZ {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		aO = 0
	}
u:
	m.G0 = b + 32
	return aO
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9593(m, l0)
	a = m.M
	aO = ao
	goto u
b:
	aN = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == aN {
		ao = aN
		goto d
	}
	cX = m.G1
	Fn9693(m)
	a = m.M
	Fn9582(m, cX+22839, y, cX+3834)
	a = m.M
	ao = aN
	goto d
e:
	if t == 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		y = u
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		y = u
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		y = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = u
	goto b
v:
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		t = ai
		u = aj
		v = al
		w = am
		x = an
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		t = ai
		u = aj
		v = al
		w = am
		x = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	t = ai
	u = aj
	v = al
	w = am
	x = an
	goto e
k:
	if ae == 0 {
		t = ac
		u = ad
		v = af
		w = ag
		x = ah
		goto e
	}
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	an = ah
	goto v
a:
	ac = 0
	ad = k
	ae = l
	af = n
	ag = o
	ah = p
	goto k
l:
	aW = 4
	aX = b + aW
	aY = b | aW
	e = aq
c:
	if G != 0 {
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c9 != da {
		goto aa
	}
	if aZ <= e {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(db+e<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if a0 < 1073741824 {
		a2 = a0
		at = ar
		goto w
	}
	au = ar
x:
	q = e + 1
	ba = au
ab:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if V == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = m.G12
	if H == df {
		goto y
	}
	dg = m.G11
	if H == dg {
		goto y
	}
	dh = m.G5
	if H != dh {
		goto ac
	}
y:
	di = m.G12
	bf = base.B2i32(H == di)
ad:
	if bf == 0 {
		e = q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
ae:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	g = m.Env.PyObject_VectorcallMethod(m, dk, b, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	r = 0
	bk = 59
	if g == r {
		aa = bk
		ab = r
		goto g
	}
	dl = m.G12
	if g == dl {
		goto A
	}
	dm = m.G11
	if g == dm {
		goto A
	}
	dn = m.G5
	if g != dn {
		goto af
	}
A:
	do = m.G12
	bo = base.B2i32(g == do)
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if bo != 0 {
		goto ah
	}
	br = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[249])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[250])))
	dq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aw, dq)
	a = m.M
	if I == 0 {
		goto ai
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		h = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
	h = I
C:
	bv = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[249])))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[251])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, du, ax, dv)
	a = m.M
	if J == 0 {
		goto aj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		i = J
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw + 1
	i = J
D:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G21
	if dz == dA {
		goto ak
	}
	K = i
	bD = aX
	A = 0
	bE = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	L = Fn9572(m, K, bD, bE)
	a = m.M
	if A == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if L != 0 {
		goto am
	}
	aL = 0
F:
	k = 64
	l = d
	n = 0
	o = h
	p = aL
	goto a
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	if l2 == ap {
		goto an
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = c8
	d = aU
	G = c7
	goto l
X:
	c0 = m.G5
	if l2 == c0 {
		goto ao
	}
	aP = 51
	if l2 == 0 {
		y = aP
		goto b
	}
	c1 = m.G1
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+32934)
	a = m.M
	y = aP
	goto b
ao:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c4 = m.G30
	if aQ == c4 {
		goto ap
	}
	c5 = m.G31
	if aQ != c5 {
		goto aq
	}
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		aS = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	aS = 0
ar:
	aq = 0
	d = F
	G = aS
	goto l
aq:
	T = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if T == 0 {
		y = 56
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	if aT != 0 {
		aq = -1
		d = T
		G = aT
		goto l
	}
	U = 0
	ai = U
	aj = 56
	ak = T
	al = U
	am = U
	an = U
	goto v
an:
	aV = 0
	k = 76
	l = aU
	n = aV
	o = aV
	p = ap
	goto a
g:
	cM = 0
	k = aa
	l = d
	n = cM
	o = cM
	p = ab
	goto a
o:
	cL = 0
	k = 60
	l = d
	n = cL
	o = cL
	p = aM
	goto a
p:
	aK = 0
	k = 68
	l = d
	n = aK
	o = aK
	p = aK
	goto a
G:
	k = 72
	l = d
	n = 0
	o = cK
	p = f
	goto a
H:
	cK = 0
	goto G
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cG {
		cH = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cG + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = d2
at:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aO = cH
	goto u
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		ao = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	ao = a9
	goto d
Z:
	a3 = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a3 != 0 {
		q = e
		ba = a3
		goto ab
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto f
	}
	dc = m.G25
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = Fn9604(m, a4, dd)
	a = m.M
	if de != 0 {
		goto au
	}
	av = 0
	k = 56
	l = d
	n = av
	o = av
	p = av
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
	au = at
	goto x
aa:
	if aZ <= e {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16+e<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		au = as
		goto x
	}
	a2 = a1
	at = as
	goto w
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ac:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if bd <= be {
		bf = be
		goto ad
	}
	aa = 57
	ab = bd
	goto g
af:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bl <= bm {
		bo = bm
		goto ag
	}
	bn = 0
	ac = g
	ad = bk
	ae = d
	af = bn
	ag = bl
	ah = bn
	goto k
J:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	e = q
	goto c
ah:
	aC = 67
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = m.Env.PyObject_Size(m, dH)
	a = m.M
	if bY == -1 {
		aa = aC
		ab = r
		goto g
	}
	C = m.Env.PyLong_FromSsize_t(m, bY)
	a = m.M
	if C == 0 {
		aa = aC
		ab = r
		goto g
	}
	bZ = 0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = Fn9692(m, C, dI)
	a = m.M
	if bZ <= b0 {
		goto av
	}
	b1 = 0
	ac = C
	ad = aC
	ae = d
	af = b1
	ag = b1
	ah = bZ
	goto k
ai:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aw
	}
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bt, ds)
	a = m.M
	if dt == 0 {
		aM = r
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bu = Fn9585(m, aw)
	a = m.M
	if bu == 0 {
		aM = r
		goto o
	}
	h = bu
	goto C
aj:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ax
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bx, dx)
	a = m.M
	if dy == 0 {
		aL = r
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	by = Fn9585(m, ax)
	a = m.M
	if by == 0 {
		aL = r
		goto F
	}
	i = by
	goto D
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bz + 1
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA + 1
az:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	K = ay
	bD = b
	A = az
	bE = 2
	goto al
am:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dD = m.G21
	if dC == dD {
		goto aA
	}
	bN = -2147483644
	bO = aY
	B = 0
	N = h
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	bP = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	W = Fn9572(m, N, bO, bN)
	a = m.M
	if B == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if W != 0 {
		goto aC
	}
	aM = 0
	goto o
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bN = 5
	bO = b
	B = aB
	N = aA
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		e = q
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		e = q
		goto c
	}
	cF = W
	goto J
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if b0 == 0 {
		goto as
	}
	b4 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[249])))
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[250])))
	dK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aD, dK)
	a = m.M
	if O == 0 {
		goto aF
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		f = O
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b5 + 1
	f = O
P:
	b8 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[249])))
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[251])))
	dP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aE, dP)
	a = m.M
	if P == 0 {
		goto aG
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		j = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b9 + 1
	j = P
Q:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G21
	if dT == dU {
		goto aH
	}
	Q = j
	cg = aX
	ch = -2147483647
	D = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	s = Fn9572(m, Q, cg, ch)
	a = m.M
	if D == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto s
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	X = 0
	if s == X {
		cK = X
		goto G
	}
	cm = 73
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = m.Env.PyObject_Size(m, dW)
	a = m.M
	if cn == -1 {
		k = cm
		l = d
		n = s
		o = X
		p = f
		goto a
	}
	R = m.Env.PyLong_FromSsize_t(m, cn)
	a = m.M
	if R == 0 {
		k = cm
		l = d
		n = s
		o = X
		p = f
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = m.G21
	if dX == dY {
		goto aJ
	}
	cs = -2147483643
	E = 0
	S = f
	ct = aY
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	cu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	Y = Fn9572(m, S, ct, cs)
	a = m.M
	if E == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	cz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	if Y == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		e = q
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		e = q
		goto c
	}
	cF = Y
	goto J
aF:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aL
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, b6, dM)
	a = m.M
	if dN == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	b7 = Fn9585(m, aD)
	a = m.M
	if b7 == 0 {
		goto p
	}
	f = b7
	goto P
aG:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aM
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, ca, dR)
	a = m.M
	if dS == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	cb = Fn9585(m, aE)
	a = m.M
	if cb == 0 {
		goto H
	}
	j = cb
	goto Q
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cc + 1
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cd + 1
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	Q = aF
	cg = b
	ch = 2
	D = aG
	goto aI
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
aP:
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cs = 6
	E = aI
	S = aH
	ct = b
	goto aK
}
