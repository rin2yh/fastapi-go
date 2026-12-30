//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p81"
	"unsafe"
)

func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, dM, b, dN, aA, aB, aY, dO, dP, x, aa, dQ, dR, dS, ab, aZ int32
	var aC, a0, y, dT, aD, z, dU, a1, aE, ac, dV, dW, dX, a2, a3, a4 int32
	var aF, a5, dY, A, f, g, a6, aG, dZ, d0, B, a7, d1, d2, d, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, d3, bi, bj, C, d4, bk, bl int32
	var ad, S, d5, D, t, d6, bm, d7, d8, d9, ea, eb, aH, bn, aI, bo int32
	var ec, bp, aJ, bq, ed, ee, aK, ef, ae, br, af, bs, bt, eg, bu, eh int32
	var bv, ag, bw, bx, by, bz, ei, bA, ej, bB, bC, bD, ah, bE, bF, bG int32
	var bH, bI, bJ, bK, ek, el, bL, e, bM, em, bN, bO, E, bP, bQ, bR int32
	var ai, en, bS, F, eo, aj, ak, bT, bU, bV, bW, J, T, bX, bY, bZ int32
	var U, b0, b1, b2, b3, b4, b5, b6, V, ep, aL, G, eq, b7, aM, b8 int32
	var aN, b9, er, al, h, i, ca, cb, es, aO, et, W, cc, cd, eu, ev int32
	var ew, ce, aP, ex, ey, aQ, aR, cf, cg, u, ez, eA, K, L, ch, ci int32
	var aS, aT, cj, ck, v, H, am, an, cl, c, cm, cn, co, cp, cq, cr int32
	var eB, eC, eD, X, cs, ct, cu, cv, eE, cw, eF, cx, eG, eH, w, Y int32
	var cy, cz, cA, ao, aU, cB, cC, cD, cE, cF, cG, eI, cH, eJ, cI, eK int32
	var cJ, cK, cL, eL, eM, cM, eN, eO, eP, eQ, N, cN, cO, cP, cQ, ap int32
	var aq, cR, cS, j, I, ar, cT, cU, as, cV, cW, cX, O, P, Q, R int32
	var eR, cY, eS, eT, eU, cZ, eV, eW, eX, eY, k, c0, c1, c2, c3, eZ int32
	var e0, e1, e2, e3, aV, c4, c5, e4, aW, c6, at, c7, c8, c9, da, au int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, av, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, l, n, o, aw, dw, dx, ax, dy, dz, ay int32
	var dA, dB, dC, q, r, s, dD, dE, dF, dG, dH, dI, p, az, dJ, dK int32
	var dL, Z int32
	var e5 int64
	_, _ = dS, dX
	aX = 0
	dM = m.G0
	b = dM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	dN = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	if l3 == aX {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto b
	}
	if aA == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 24742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 124857
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ac+124398, b)
	a = m.M
b:
	dL = m.G1
	Fn433(m, dL+24732, 444, dL+2336)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	aG = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	B = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	if B == a6 {
		goto S
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
as:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[4])))
	d = m.Env.PyObject_Vectorcall(m, d2, b+64|4, int32(-2147483647), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto T
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	if d == ba {
		goto S
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	if g == bb {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	d3 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[5])))
	C = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if C == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d4)+136))
	if bk != 0 {
		goto au
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		e = C
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bl + 1
	e = C
U:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	em = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[6])))
	E = m.Env.X_PyType_Lookup(m, bN, bO)
	a = m.M
	if E == bM {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+136))
	if bQ != 0 {
		goto aw
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bS = bP
	F = E
ay:
	eo = m.G12
	if bS == eo {
		goto az
	}
	J = 0
	T = F
	bX = a0
	bY = -2147483648
aA:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	U = Fn443(m, T, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if J == bZ {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if U == b4 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = ep
aB:
	G = *(*int32)(unsafe.Add(a, uint32(aL)))
	if G == 0 {
		goto aC
	}
	eq = m.G5
	if G != eq {
		goto aD
	}
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if b7 != 0 {
		aL = b7
		goto aB
	}
	aM = 0
	al = aM
	h = aM
	i = aM
aE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[7])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[8])))
	et = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, es, aO, et)
	a = m.M
	if W == ca {
		goto aF
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	u = W
aH:
	ez = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eA = m.G12
	if ez == eA {
		goto aI
	}
	v = 0
	H = u
	am = a0
	an = -2147483648
n:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn443(m, H, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if v == cl {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	if c == cq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aK:
	eB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if X != 0 {
		goto aL
	}
	j = c
	I = 451
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	cX = m.G1
	Fn433(m, cX+24732, I, cX+2336)
	a = m.M
	Fn434(m, V, b+84, b+92, b+88)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if R == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eR)+64))
	if cY != 0 {
		goto aM
	}
	eS = m.Env.PyObject_Call(m, e, R, int32(0))
	a = m.M
	k = eS
Z:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if k == 0 {
		goto r
	}
	eZ = m.G18
	if k == eZ {
		goto ac
	}
	e0 = m.G17
	if k == e0 {
		goto ac
	}
	e1 = m.G5
	if k != e1 {
		goto aN
	}
ac:
	e2 = m.G18
	aV = base.B2i32(k == e2)
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if aV < 0 {
		goto r
	}
	if aV != 0 {
		goto aP
	}
	e4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn472(m, e4, O, P, Q)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
r:
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	at = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = al
	if at == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	au = 449
	if h == 0 {
		l = d
		n = j
		o = au
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		l = d
		n = j
		o = au
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		l = d
		n = j
		o = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	n = j
	o = au
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	dC = m.G1
	Fn433(m, dC+24732, o, dC+2336)
	a = m.M
	q = l
	r = n
	s = 0
e:
	if q == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		p = s
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		p = s
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		p = s
		goto d
	}
	dH = r
	dI = s
aQ:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	p = dI
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		Z = p
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		Z = p
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		Z = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Z = p
	goto f
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
aS:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
aT:
	dY = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = dY
	g = aF
	goto R
aU:
	if x == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
y:
	a0 = b + 68
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aD = dT
aV:
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	if z == 0 {
		goto aW
	}
	dU = m.G5
	if z != dU {
		goto aR
	}
aW:
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if a1 != 0 {
		aD = a1
		goto aV
	}
	aE = 0
	A = aE
	f = aE
	g = aE
	goto R
P:
	if l2 != 1 {
		goto ar
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aC = ab
	goto y
Q:
	dO = m.G1
	dP = Fn537(m, l3, l1+l2<<2, b+64, b+60, l2, aA, dO+24742)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dP < 0 {
		goto aU
	}
	if l2 != 0 {
		aC = x
		goto y
	}
	if x != 0 {
		aC = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 24742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 124857
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+124398, b+32)
	a = m.M
	goto b
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto Q
ae:
	l = d
	n = 0
	o = 449
	goto a
au:
	bL = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, C, d, bi)
	a = m.M
	if bL != 0 {
		e = bL
		goto U
	}
	goto ae
at:
	ek = m.G4
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	m.Env.PyErr_SetObject(m, el, bj)
	a = m.M
	goto ae
S:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	d5 = m.G42
	if S == ad {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d5)))
	if D != t {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	af = S
a0:
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	eg = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bu {
		goto a1
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bu + 1
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = A
	if ag == 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ei = m.G5
	if f == 0 {
		p = ei
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = m.G5
	if 1073741823 < bA {
		p = ej
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	bC = m.G5
	if bB == 0 {
		dH = f
		dI = bC
		goto aQ
	}
	p = bC
	goto d
g:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = A
	if ah == 0 {
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bE {
		goto C
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF
	if bF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bI = 0
	if f == bI {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	l = bI
	n = 0
	o = 446
	goto a
aZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+84))
	if bm&67108864 == 0 {
		goto a2
	}
	d7 = Fn448(m, D, t)
	a = m.M
	aK = d7
af:
	if aK == 0 {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ae = ef
ag:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = br
	if ae == br {
		goto z
	}
	af = ae
	goto a0
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if -1 < d9 {
		goto h
	}
	if -1 < bm {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if ea&1073741824 == 0 {
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if eb&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aH == 0 {
		goto a3
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bn < 1 {
		goto g
	}
	aI = aH + 16
	bo = bn
a4:
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ec == t {
		ae = S
		goto ag
	}
	bp = bo + -1
	if bp == 0 {
		goto g
	}
	aI = aI + 4
	bo = bp
	goto a4
h:
	ee = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	aK = ee
	goto af
a3:
	aJ = D
a5:
	if aJ == 0 {
		goto a6
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if bq != t {
		aJ = bq
		goto a5
	}
	ae = S
	goto ag
a6:
	ed = m.G24
	aK = base.B2i32(t == ed)
	goto af
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		j = c
		I = aq
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		j = c
		I = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	j = c
	I = aq
	goto c
F:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if N != 0 {
		goto a7
	}
	l = d
	n = c
	o = 449
	goto a
a8:
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12755)
	a = m.M
	if eM != 0 {
		goto aj
	}
	cM = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, e, cH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM != 0 {
		N = cM
		goto F
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto aj
	}
	eO = m.G1
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+51292)
	a = m.M
aj:
	N = 0
	goto F
ak:
	j = 0
	I = cL
	goto c
m:
	aQ = 0
	aR = 449
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		l = d
		n = aQ
		o = aR
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		l = d
		n = aQ
		o = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = d
	n = aQ
	o = aR
	goto a
av:
	ex = m.G4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetObject(m, ey, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto m
aw:
	ai = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, E, d, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	if ai == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bS = en
	F = ai
	goto ay
az:
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
a9:
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto al
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	J = aj
	T = ak
	bX = b + 64
	bY = 1
	goto aA
aD:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b8 + 1
bb:
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9 + 1
bc:
	er = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	al = G
	h = er
	i = aN
	goto aE
aF:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto am
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cd, ev)
	a = m.M
	if ew != 0 {
		goto bd
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	j = ce
	I = 450
	goto c
am:
	aP = Fn450(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP != 0 {
		u = aP
		goto aH
	}
	cL = 450
	goto ak
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aI:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ch + 1
be:
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ci + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aS = 1
	aT = b + 64
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		v = K
		H = L
		am = aT
		an = aS
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		v = K
		H = L
		am = aT
		an = aS
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = K
	H = L
	am = aT
	an = aS
	goto n
aJ:
	cJ = 450
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cK != 0 {
		ap = cK
		aq = cJ
		goto ah
	}
	cL = cJ
	goto ak
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto an
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	eE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[10])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cx == 0 {
		goto bg
	}
	eG = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	w = eG
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto bi
	}
	j = c
	I = 452
	goto c
bg:
	eH = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	w = eH
	goto bh
bi:
	Y = Fn553(m, w, 1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		ap = w
		aq = 452
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ao
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(V)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	if ao == aU {
		goto G
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	eI = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[11])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eJ)+64))
	if cI != 0 {
		goto a8
	}
	eK = m.Env.PyObject_Call(m, e, cH, int32(0))
	a = m.M
	N = eK
	goto F
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		q = d
		r = c
		s = Y
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		q = d
		r = c
		s = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	q = d
	r = c
	s = Y
	goto e
aP:
	if O == 0 {
		goto J
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dd {
		goto J
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = de
	if de != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	if P == df {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	if Q == di {
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk
	if dk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = al
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	if av == dm {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	if i == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		q = d
		r = j
		s = dt
		goto e
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	q = d
	r = j
	s = dv
	goto e
aM:
	eT = m.G1
	eU = m.Env.Py_EnterRecursiveCall(m, eT+12755)
	a = m.M
	if eU != 0 {
		goto ap
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, e, R, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		k = cZ
		goto Z
	}
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV != 0 {
		goto ap
	}
	eW = m.G1
	eX = m.G20
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+51292)
	a = m.M
ap:
	k = 0
	goto Z
aN:
	e3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aV = e3
	goto aO
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, v, ds, I, ab, ac, aG, dt, aH, du, aI, dv, aJ, dw, aK int32
	var ad, aL, dx, aM, dy, aN, ae, aO, dz, aP, dA, aQ, af, aR, dB, aS int32
	var dC, aT, ag, aU, dD, aV, dE, aW, ah, aX, dF, aY, dG, aZ, ai, a0 int32
	var dH, a1, dI, a2, aj, a3, dJ, a4, dK, a5, ak, a6, dL, a7, dM, a8 int32
	var al, dN, J, dO, dP, dQ, am, a9, dR, w, dS, ba, bb, dT, bc, dU int32
	var dV, bd, an, dW, dX, be, K, dY, dZ, d0, L, ao, N, bf, bg, bh int32
	var bi, d1, d2, ap, d3, d4, bj, d5, d6, aq, d7, d8, bk, d9, ea, ar int32
	var eb, ec, bl, ed, ee, as, ef, eg, bm, eh, ei, at, ej, ek, i, p int32
	var d, O, P, Q, R, S, T, U, c, bn, bo, el, em, en, eo, bp int32
	var bq, br, ep, au, eq, A, bs, bt, er, es, et, bu, l, eu, ev, av int32
	var aw, bv, bw, bx, by, x, B, bz, bA, bB, V, bC, bD, bE, bF, bG int32
	var bH, j, bI, ew, ax, ex, C, bJ, bK, ey, ez, eA, bL, n, eB, eC int32
	var ay, az, bM, bN, bO, bP, y, bQ, D, bR, k, bS, bT, bU, bV, bW int32
	var bX, bY, eD, eE, h, bZ, aA, b0, b1, b2, eF, b3, eG, b4, eH, eI int32
	var b5, b6, eJ, b7, eK, aB, eL, E, b8, b9, eM, eN, eO, eP, eQ, ca int32
	var o, eR, eS, aC, aD, cb, cc, cd, ce, z, F, cf, cg, ch, ci, cj int32
	var ck, cl, cm, eT, eU, cn, eV, co, eW, e, eX, cp, eY, cq, eZ, e0 int32
	var cr, e1, cs, e2, ct, e3, e4, cu, e5, cv, e6, cw, e7, e8, q, e9 int32
	var cx, fa, cy, fb, fc, cz, cA, cB, fd, cC, fe, cD, ff, fg, r, fh int32
	var cE, fi, cF, fj, fk, cG, cH, cI, fl, cJ, fm, cK, fn, fo, s, fp int32
	var cL, fq, cM, fr, fs, cN, cO, cP, ft, cQ, fu, cR, fv, fw, cS, fx int32
	var cT, fy, cU, fz, fA, cV, fB, cW, fC, cX, fD, fE, cY, fF, cZ, fG int32
	var c0, fH, fI, c1, fJ, c2, fK, c3, fL, fM, c4, fN, c5, fO, c6, fP int32
	var fQ, c7, c8, c9, da, aE, G, db, dc, dd, f, g, de, W, X, df int32
	var dg, t, u, dh, Y, di, Z, dj, dk, dl, dm, aF, aa, dn, do, dp int32
	var dq int32
	var H, fR, fS, fT, fU, fV int64
	_, _ = dQ, d0
	dr = m.G0
	b = dr - 160
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	v = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	fR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	if l3 == 0 {
		goto m
	}
	I = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < I {
		L = I
		goto c
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+124398, b)
	a = m.M
	L = 0
c:
	ao = L
P:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if N == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
d:
	bh = ao + 4
	if bh != 40 {
		ao = bh
		goto P
	}
	bi = m.G1
	Fn1382(m, bi+93334, 111, bi+4195)
	a = m.M
	dq = 0
Q:
	m.G0 = b + 160
	return dq
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
S:
	el = m.G18
	if d == el {
		goto o
	}
	em = m.G17
	if d == em {
		goto o
	}
	en = m.G5
	if d != en {
		goto T
	}
o:
	eo = m.G18
	bq = base.B2i32(d == eo)
U:
	if bq == 0 {
		goto V
	}
	j = d
f:
	bI = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[19])))
	ex = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ew, ax, ex)
	a = m.M
	if C == 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
p:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eC = m.G12
	if eB == eC {
		goto X
	}
	y = 0
	bQ = b + 68
	D = n
	bR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	k = Fn1375(m, D, bQ, bR)
	a = m.M
	if y == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	bW = 126
	if k != 0 {
		goto Z
	}
	t = bW
	u = j
b:
	dh = m.G1
	Fn1382(m, dh+93334, t, dh+4195)
	a = m.M
	Y = p
	di = 0
	Z = u
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	aF = 0
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(b+112+aF)))
	if aa == 0 {
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto h
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	dp = aF + 4
	if dp != 40 {
		aF = dp
		goto ab
	}
	dq = di
	goto Q
t:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	if 1073741823 < ap {
		goto ac
	}
	d4 = m.G5
	bj = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bj
	aq = bj
ad:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if 1073741823 < aq {
		goto ae
	}
	d8 = m.G5
	bk = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = bk
	ar = bk
af:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eb
	if 1073741823 < ar {
		goto ag
	}
	ec = m.G5
	bl = ar + 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bl
	as = bl
ah:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	if 1073741823 < as {
		goto ai
	}
	eg = m.G5
	bm = as + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = bm
	at = bm
aj:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ej
	if 1073741823 < at {
		goto ak
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = at + 1
ak:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	p = i
	d = i
	O = i
	P = i
	Q = i
	R = i
	S = i
	T = i
	U = i
	goto e
u:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ap = d2
	goto t
m:
	if l2 != 1 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dR = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(dR)))
	if w < 1073741824 {
		goto am
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
an:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	dT = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = dT
ao:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	if 1073741823 < an {
		goto u
	}
	dX = m.G5
	be = an + 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = be
	ap = be
	goto t
n:
	dt = m.G1
	aH = 0
	du = Fn1428(m, l3, l1+l2<<2, b+64, b+112, l2, ab, dt+93776, aH)
	a = m.M
	if du < aH {
		L = I
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI != 0 {
		ad = aI
		goto ap
	}
	dv = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aJ {
		goto aq
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ + 1
aq:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	ad = aK
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		ae = aL
		goto ar
	}
	dx = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aM {
		goto as
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aM + 1
as:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	ae = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		af = aO
		goto at
	}
	dz = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aP {
		goto au
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	af = aQ
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		ag = aR
		goto av
	}
	dB = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aS {
		goto aw
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aS + 1
aw:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	ag = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		ah = aU
		goto ax
	}
	dD = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aV {
		goto ay
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aV + 1
ay:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	ah = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		ai = aX
		goto az
	}
	dF = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aY {
		goto aA
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aY + 1
aA:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	ai = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		aj = a0
		goto aB
	}
	dH = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a1 {
		goto aC
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a1 + 1
aC:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	aj = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 != 0 {
		ak = a3
		goto aD
	}
	dJ = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a4 {
		goto aE
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	ak = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 != 0 {
		al = a6
		goto aF
	}
	dL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a7 {
		goto aG
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	al = a8
aF:
	if l2 != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 124857
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, J+124398, b+32)
	a = m.M
	L = I
	goto c
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto n
aI:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if w < 1073741822 {
		goto aJ
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dU
	goto u
am:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	if w != 1073741823 {
		goto aI
	}
	goto an
aJ:
	dV = m.G5
	bd = w + 3
	*(*int32)(unsafe.Add(a, uint32(dV))) = bd
	an = bd
	goto ao
ac:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aq = d6
	goto ad
ae:
	d9 = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto af
ag:
	ed = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	as = ee
	goto ah
ai:
	eh = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aj
T:
	bp = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto U
	}
	t = 124
	u = d
	goto b
V:
	br = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[20])))
	eq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ep, au, eq)
	a = m.M
	if A == 0 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		l = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bs + 1
	l = A
v:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G12
	if eu == ev {
		goto aL
	}
	x = 0
	B = l
	bz = b + 68
	bA = -2147483648
aM:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	V = Fn1375(m, B, bz, bA)
	a = m.M
	if x == bB {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if V != 0 {
		goto aN
	}
	t = 125
	u = d
	goto b
aK:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto x
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bt, es)
	a = m.M
	if et != 0 {
		goto aO
	}
	t = 125
	u = d
	goto b
x:
	bu = Fn1384(m, au)
	a = m.M
	if bu != 0 {
		l = bu
		goto v
	}
	t = 125
	u = d
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aL:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bw + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	x = aw
	B = av
	bz = b + 64
	bA = 1
	goto aM
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		j = V
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		j = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = V
	goto f
z:
	t = 126
	u = j
	goto b
W:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aR
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bK, ez)
	a = m.M
	if eA == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bL = Fn1384(m, ax)
	a = m.M
	if bL == 0 {
		goto z
	}
	n = bL
	goto p
X:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	y = az
	bQ = b + 64
	D = ay
	bR = 2
	goto Y
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
aU:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.Env.PyObject_VectorcallMethod(m, eE, b+64, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto j
	}
	aA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		b1 = aA
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0
aV:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if h == 0 {
		t = bW
		u = j
		goto b
	}
	eF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[22])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b4 == 0 {
		goto aW
	}
	eH = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, O)
	a = m.M
	b5 = eH
aX:
	b6 = 0
	if b6 <= b5 {
		goto aY
	}
	f = p
	g = 127
a:
	de = m.G1
	Fn1382(m, de+93334, g, de+4195)
	a = m.M
	W = f
	X = b6
k:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	Y = W
	di = X
	Z = j
	goto aa
aW:
	eI = m.Env.PyObject_SetAttr(m, c, b3, O)
	a = m.M
	b5 = eI
	goto aX
aY:
	eJ = m.G5
	if p != eJ {
		e = p
		goto C
	}
	b7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[18])))
	aB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[23])))
	eL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aB, eL)
	a = m.M
	if E == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		o = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b8 + 1
	o = E
D:
	eR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eS = m.G12
	if eR == eS {
		goto a0
	}
	z = 0
	F = o
	cf = b + 68
	cg = -2147483648
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ci = Fn1375(m, F, cf, cg)
	a = m.M
	if z == ch {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	eT = m.G5
	if ci != 0 {
		goto a2
	}
	f = eT
	g = 129
	goto a
C:
	eX = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[24])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cq == 0 {
		goto a3
	}
	eZ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, e)
	a = m.M
	cr = eZ
a4:
	if 0 <= cr {
		goto a5
	}
	f = e
	g = 130
	goto a
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto F
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.G5
	eP = m.Env.PyErr_GivenExceptionMatches(m, b9, eN)
	a = m.M
	if eP != 0 {
		goto a6
	}
	f = eO
	g = 129
	goto a
F:
	eQ = m.G5
	ca = Fn1384(m, aB)
	a = m.M
	if ca != 0 {
		o = ca
		goto D
	}
	f = eQ
	g = 129
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cb + 1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cc + 1
a8:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	z = aD
	F = aC
	cf = b + 64
	cg = 1
	goto a1
a2:
	eU = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cn {
		goto H
	}
	eV = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = co
	if co != 0 {
		goto H
	}
	eW = m.G5
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
H:
	e = ci
	goto C
a3:
	e0 = m.Env.PyObject_SetAttr(m, c, cp, e)
	a = m.M
	cr = e0
	goto a4
a5:
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	if ct == 0 {
		goto a9
	}
	e3 = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, j)
	a = m.M
	cu = e3
ba:
	if 0 <= cu {
		goto bb
	}
	f = e
	g = 131
	goto a
a9:
	e4 = m.Env.PyObject_SetAttr(m, c, cs, j)
	a = m.M
	cu = e4
	goto ba
bb:
	e5 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[26])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cw == 0 {
		goto bc
	}
	e7 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, h, cv)
	a = m.M
	q = e7
bd:
	if q != 0 {
		goto be
	}
	f = e
	g = 132
	goto a
bc:
	e8 = m.Env.PyObject_GetAttr(m, h, cv)
	a = m.M
	q = e8
	goto bd
be:
	e9 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[26])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cy == 0 {
		goto bf
	}
	fb = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, q)
	a = m.M
	cz = fb
bg:
	if 0 <= cz {
		goto bh
	}
	aE = 132
	G = q
I:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto J
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	dd = m.G1
	Fn1382(m, dd+93334, aE, dd+4195)
	a = m.M
	W = e
	X = 0
	goto k
bf:
	fc = m.Env.PyObject_SetAttr(m, c, cx, q)
	a = m.M
	cz = fc
	goto bg
bh:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	fd = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[27])))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cD == 0 {
		goto bi
	}
	ff = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	r = ff
bj:
	if r != 0 {
		goto bk
	}
	f = e
	g = 133
	goto a
bi:
	fg = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	r = fg
	goto bj
bk:
	fh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[27])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cF == 0 {
		goto bl
	}
	fj = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, r)
	a = m.M
	cG = fj
bm:
	if 0 <= cG {
		goto bn
	}
	aE = 133
	G = r
	goto I
bl:
	fk = m.Env.PyObject_SetAttr(m, c, cE, r)
	a = m.M
	cG = fk
	goto bm
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	fl = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[28])))
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cK == 0 {
		goto bo
	}
	fn = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, h, cJ)
	a = m.M
	s = fn
bp:
	if s != 0 {
		goto bq
	}
	f = e
	g = 134
	goto a
bo:
	fo = m.Env.PyObject_GetAttr(m, h, cJ)
	a = m.M
	s = fo
	goto bp
bq:
	fp = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[28])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cM == 0 {
		goto br
	}
	fr = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, s)
	a = m.M
	cN = fr
bs:
	if 0 <= cN {
		goto bt
	}
	aE = 134
	G = s
	goto I
br:
	fs = m.Env.PyObject_SetAttr(m, c, cL, s)
	a = m.M
	cN = fs
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ft = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[29])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if cR == 0 {
		goto bu
	}
	fv = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, P)
	a = m.M
	cS = fv
bv:
	if 0 <= cS {
		goto bw
	}
	f = e
	g = 135
	goto a
bu:
	fw = m.Env.PyObject_SetAttr(m, c, cQ, P)
	a = m.M
	cS = fw
	goto bv
bw:
	fx = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[30])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if cU == 0 {
		goto bx
	}
	fz = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, Q)
	a = m.M
	cV = fz
by:
	if 0 <= cV {
		goto bz
	}
	f = e
	g = 136
	goto a
bx:
	fA = m.Env.PyObject_SetAttr(m, c, cT, Q)
	a = m.M
	cV = fA
	goto by
bz:
	fB = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[31])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cX == 0 {
		goto bA
	}
	fD = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, c, cW, R)
	a = m.M
	cY = fD
bB:
	if 0 <= cY {
		goto bC
	}
	f = e
	g = 137
	goto a
bA:
	fE = m.Env.PyObject_SetAttr(m, c, cW, R)
	a = m.M
	cY = fE
	goto bB
bC:
	fF = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[32])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if c0 == 0 {
		goto bD
	}
	fH = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, S)
	a = m.M
	c1 = fH
bE:
	if 0 <= c1 {
		goto bF
	}
	f = e
	g = 138
	goto a
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cZ, S)
	a = m.M
	c1 = fI
	goto bE
bF:
	fJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[33])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if c3 == 0 {
		goto bG
	}
	fL = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, T)
	a = m.M
	c4 = fL
bH:
	if 0 <= c4 {
		goto bI
	}
	f = e
	g = 139
	goto a
bG:
	fM = m.Env.PyObject_SetAttr(m, c, c2, T)
	a = m.M
	c4 = fM
	goto bH
bI:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[34])))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bJ
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, U)
	a = m.M
	c7 = fP
bK:
	if 0 <= c7 {
		goto bL
	}
	f = e
	g = 140
	goto a
bJ:
	fQ = m.Env.PyObject_SetAttr(m, c, c5, U)
	a = m.M
	c7 = fQ
	goto bK
bL:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < c9 {
		W = e
		X = c8
		goto k
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	W = e
	X = da
	goto k
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, a4, dV, ad, a5, aH, a6, aI, a7, dW, a8, dX, aJ, a9, aK int32
	var ba, ae, dY, dZ, d0, d1, bb, d2, bc, aL, aM, bd, d3, be, bf, aN int32
	var H, I, d4, d5, d6, d7, bg, c, s, bh, bi, d8, bj, d9, bk, ea int32
	var eb, o, bl, ec, bm, ed, bn, ee, ef, t, bo, eg, bp, eh, bq, ei int32
	var ej, u, ek, el, l, br, bs, bt, bu, bv, bw, bx, by, v, em, bz int32
	var en, bA, eo, ep, n, eq, bB, bC, w, er, bD, bE, es, et, bF, d int32
	var eu, bG, bH, x, bI, bJ, bK, af, ev, bL, y, ew, ag, aO, bM, bN int32
	var bO, bP, J, T, bQ, bR, aP, U, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ah, ex, aQ, z, ey, b1, aR, b2, aS, b3, ez, A, g, h, eA int32
	var b4, eB, b5, eC, eD, b6, K, eE, b7, eF, b8, eG, eH, e, V, b9 int32
	var eI, eJ, ca, cb, cc, ai, eK, cd, eL, aT, aj, ak, al, ce, am, r int32
	var W, i, p, eM, eN, cf, eO, aU, cg, aV, ch, ci, aW, aX, cj, aY int32
	var ck, eP, eQ, eR, cl, aZ, cm, cn, co, cp, cq, cr, cs, ct, cu, eS int32
	var cv, eT, cw, eU, eV, eW, cx, eX, eY, eZ, e0, L, cy, cz, cA, cB int32
	var cC, j, an, cD, cE, cF, e1, e2, ao, cG, cH, cI, cJ, e3, e4, a0 int32
	var a1, cK, cL, ap, aq, a2, cM, cN, f, B, ar, cO, cP, cQ, N, O int32
	var q, P, e5, cR, e6, e7, e8, cS, e9, fa, fb, fc, k, cT, cU, cV int32
	var cW, fd, fe, ff, fg, fh, a3, cX, cY, fi, as, C, cZ, at, c0, c1 int32
	var c2, c3, au, av, c4, c5, c6, c7, c8, c9, da, db, dc, aw, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, D, do, dp, dq, X, Y, Z int32
	var aa, dr, ds, ax, E, F, G, ay, az, aA, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, aB, dE, dF, dG, Q, R, S, dH, dI, dJ, dK int32
	var aC, dL, dM, aD, dN, dO, ab, aE, fj, fk, fl, aF, dP, dQ, aG, dR int32
	var dS, dT, ac int32
	var fm int64
	_, _ = d0, fl
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a4 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fm = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto d
	}
	if ad == 0 {
		goto L
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto M
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 43611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 27538
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ae+124398, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	dT = m.G1
	Fn1486(m, dT+43493, 576, dT+4243)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 43611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27538
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+124398, b+32)
	a = m.M
	goto d
at:
	ab = H + 2
	goto c
au:
	ab = H + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
av:
	d8 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[37])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bk == 0 {
		goto aw
	}
	ea = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	o = ea
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	bl = 582
	if o != 0 {
		goto ay
	}
	bo = 0
az:
	dr = bo
	ds = 0
aA:
	ax = 0
	E = s
	F = dr
	G = ds
	ay = 0
	az = bl
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	dB = ax
	dC = ay
	dD = az
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	dG = m.G1
	Fn1486(m, dG+43493, dD, dG+4243)
	a = m.M
	Q = dB
	R = 0
	S = dC
N:
	if S == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = R
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = R
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = R
	goto f
O:
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto aC
	}
	aL = l2
	aM = b + 56 + l2<<2
	bd = bc
aD:
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if d3 == 0 {
		ab = aL
		goto c
	}
	be = aL + 1
	bf = bd + -1
	if bf != 0 {
		aL = be
		aM = aM + 4
		bd = bf
		goto aD
	}
	aN = be
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	H = aN
	I = b + 56 + aN<<2
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d4 == 0 {
		ab = H
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if d5 != 0 {
		goto aF
	}
	ab = H + 1
	goto c
aq:
	d1 = m.G1
	bb = 0
	d2 = Fn1535(m, l3, a5, b+64, b+56, l2, ad, d1+43611, bb)
	a = m.M
	if d2 < bb {
		goto d
	}
	goto O
L:
	if l2 != 2 {
		goto as
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto g
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dW = m.G1
	a8 = 0
	dX = Fn1535(m, l3, a5, b+64, b+56, l2, ad, dW+43611, a8)
	a = m.M
	if dX < a8 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto M
aF:
	d6 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if d6 == 0 {
		goto at
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if d7 == 0 {
		goto au
	}
	bg = H + 4
	if bg != 2 {
		H = bg
		I = I + 16
		goto aE
	}
	goto g
aw:
	eb = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	o = eb
	goto ax
aK:
	eg = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[38])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bq == 0 {
		goto aL
	}
	ei = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	u = ei
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u == 0 {
		dr = o
		ds = t
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	l = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if l == v {
		ax = v
		E = v
		F = v
		G = v
		ay = v
		az = bl
		goto k
	}
	em = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[40])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bA == 0 {
		goto aN
	}
	eo = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	n = eo
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aP
	}
	dB = 0
	dC = l
	dD = 584
	goto aB
ay:
	ec = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[41])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bn == 0 {
		goto aQ
	}
	ee = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	t = ee
aR:
	if t != 0 {
		goto aK
	}
	bo = o
	goto az
aQ:
	ef = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	t = ef
	goto aR
aL:
	ej = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	u = ej
	goto aM
aN:
	ep = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	n = ep
	goto aO
aP:
	eq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[42])))
	w = m.Env.X_PyType_Lookup(m, bB, bC)
	a = m.M
	if w == 0 {
		goto aS
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(er)+136))
	if bD != 0 {
		goto aT
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		d = w
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	d = w
T:
	eu = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[43])))
	x = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if x == 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+136))
	if bJ != 0 {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bK + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	bL = bI
	y = x
aX:
	ew = m.G12
	if bL == ew {
		goto aY
	}
	J = 0
	T = y
	bQ = b + 68
	bR = -2147483648
aZ:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	U = Fn1478(m, T, bQ, bR, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if J == aP {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	if U == bW {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aQ = ex
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == 0 {
		goto a1
	}
	ey = m.G5
	if z != ey {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if b1 != 0 {
		aQ = b1
		goto a0
	}
	aR = 0
	A = aR
	g = aR
	h = aR
a3:
	eA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[44])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if b5 == 0 {
		goto a4
	}
	eC = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, l)
	a = m.M
	b6 = eC
a5:
	K = 0
	if K <= b6 {
		goto a6
	}
	f = K
	B = 585
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	cQ = m.G1
	Fn1486(m, cQ+43493, B, cQ+4243)
	a = m.M
	Fn1541(m, ah, b+84, b+92, b+88)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	P = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if P == 0 {
		C = q
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e5)+64))
	if cR != 0 {
		goto a7
	}
	e6 = m.Env.PyObject_Call(m, d, P, int32(0))
	a = m.M
	k = e6
X:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if k == 0 {
		C = q
		goto w
	}
	fd = m.G18
	if k == fd {
		goto aa
	}
	fe = m.G17
	if k == fe {
		goto aa
	}
	ff = m.G5
	if k != ff {
		goto a8
	}
aa:
	fg = m.G18
	a3 = base.B2i32(k == fg)
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if a3 < 0 {
		C = q
		goto w
	}
	if a3 != 0 {
		goto ba
	}
	fi = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, fi, N, O, q)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	C = as
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	at = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = A
	if at == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if h == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	au = 0
	av = 584
	if g != 0 {
		goto bb
	}
	X = f
	Y = C
	Z = au
	aa = av
h:
	ax = X
	E = 0
	F = Y
	G = Z
	ay = l
	az = aa
	goto k
b:
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		Q = D
		R = do
		S = l
		goto N
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	Q = D
	R = dq
	S = l
	goto N
ac:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	D = dm
	goto b
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		f = K
		B = V
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		f = K
		B = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = K
	B = V
	goto a
i:
	a2 = 0
	ax = a2
	E = a2
	F = ap
	G = a2
	ay = l
	az = aq
	goto k
ae:
	ap = 0
	aq = 584
	goto i
aT:
	bF = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, w, n, bB)
	a = m.M
	if bF != 0 {
		d = bF
		goto T
	}
	goto ae
aS:
	es = m.G4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetObject(m, et, bC)
	a = m.M
	goto ae
u:
	a0 = 584
	a1 = 0
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		ap = a1
		aq = a0
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		ap = a1
		aq = a0
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = a1
	aq = a0
	goto i
aU:
	e3 = m.G4
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetObject(m, e4, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto u
aV:
	af = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, x, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = ev
	y = af
	goto aX
aY:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
bc:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	J = aO
	T = ag
	bQ = b + 64
	bR = 1
	goto aZ
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
be:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
bf:
	ez = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	g = ez
	h = aS
	goto a3
a4:
	eD = m.Env.PyObject_SetAttr(m, c, b4, l)
	a = m.M
	b6 = eD
	goto a5
a6:
	eE = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[45])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b8 == 0 {
		goto bg
	}
	eG = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	e = eG
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	V = 588
	if e == 0 {
		f = K
		B = V
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eI = m.G14
	if b9 == eI {
		goto bi
	}
	eJ = m.G13
	if b9 != eJ {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bk
	}
	am = 0
	r = e
	W = 0
z:
	i = 0
	p = am
A:
	if W != 0 {
		goto bl
	}
	eM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eN = m.G14
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eM != eN {
		goto bm
	}
	if cf <= p {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(eO+p<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cg < 1073741824 {
		ci = cg
		aW = aU
		goto ah
	}
	aX = aU
ai:
	j = aX
	an = p + 1
bn:
	if i == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if ao != 0 {
		goto bp
	}
	f = j
	B = 589
	goto a
bg:
	eH = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	e = eH
	goto bh
ak:
	if 1073741823 < aT {
		am = aj
		r = ak
		W = al
		goto z
	}
	ce = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		am = aj
		r = ak
		W = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = aj
	r = ak
	W = al
	goto z
bj:
	ai = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	if ai == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if cd == 0 {
		goto ad
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = eL
	aj = -1
	ak = ai
	al = cd
	goto ak
bk:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cc = 0
	aT = cb
	aj = cc
	ak = e
	al = cc
	goto ak
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	if h == co {
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if A == 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto E
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	eS = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[47])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eT)+64))
	if cw != 0 {
		goto bq
	}
	eU = m.Env.PyObject_Call(m, d, cv, int32(0))
	a = m.M
	L = eU
am:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if L != 0 {
		goto br
	}
	cA = 0
	X = i
	Y = cA
	Z = cA
	aa = 584
	goto h
ag:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	goto C
bl:
	cj = m.T0[W].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cj != 0 {
		j = cj
		an = p
		goto bn
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == aY {
		goto C
	}
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn1545(m, ck, eQ)
	a = m.M
	if eR == 0 {
		f = i
		B = V
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ah:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ci + 1
	aX = aW
	goto ai
bm:
	if cf <= p {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+16+p<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ch {
		aX = aV
		goto ai
	}
	ci = ch
	aW = aV
	goto ah
bq:
	eV = m.G1
	eW = m.Env.Py_EnterRecursiveCall(m, eV+12755)
	a = m.M
	if eW != 0 {
		goto ao
	}
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, d, cv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cx != 0 {
		L = cx
		goto am
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX != 0 {
		goto ao
	}
	eY = m.G1
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+51292)
	a = m.M
ao:
	L = 0
	goto am
br:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		D = i
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		D = i
		goto b
	}
	dm = i
	dn = L
	goto ac
bp:
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		i = j
		p = an
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		i = j
		p = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	i = j
	p = an
	goto A
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		X = f
		Y = C
		Z = au
		aa = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = f
	Y = C
	Z = au
	aa = av
	goto h
ba:
	if N == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	if O == c6 {
		goto H
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	if q == c9 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	if aw == dd {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		D = f
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		D = f
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj == 0 {
		dm = f
		dn = g
		goto ac
	}
	D = f
	goto b
a7:
	e7 = m.G1
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+12755)
	a = m.M
	if e8 != 0 {
		goto ap
	}
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, d, P, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cS != 0 {
		k = cS
		goto X
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		goto ap
	}
	fa = m.G1
	fb = m.G20
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetString(m, fc, fa+51292)
	a = m.M
ap:
	k = 0
	goto X
a8:
	fh = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a3 = fh
	goto a9
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, av, dV, aw, ax, a0, ay, a1, az, a2, aA, a3, aB, dW, dX int32
	var a4, dY, a5, dZ, a6, aC, a7, d0, a8, d1, a9, aD, ba, d2, bb, d3 int32
	var bc, aE, d4, S, d5, d6, d7, T, bd, be, B, U, bf, bg, V, bh int32
	var bi, bj, W, bk, aF, aG, aH, aI, bl, d8, bm, d9, bn, aJ, ea, bo int32
	var eb, bp, aK, ec, bq, ed, br, h, X, Y, u, bs, bt, bu, ee, aL int32
	var ef, K, bv, C, eg, bw, bx, by, eh, ei, ej, Z, bz, bA, aa, bB int32
	var bC, ab, bD, bE, bF, bG, ek, el, em, bH, aM, v, en, bI, eo, bJ int32
	var ep, eq, j, bK, bL, er, es, ac, aN, bM, bN, bO, bP, bQ, bR, L int32
	var bS, bT, et, ad, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, eu, l int32
	var b3, ev, ew, k, b4, b5, b6, b7, b8, b9, ex, ca, cb, w, ey, cc int32
	var cd, ez, eA, ce, d, eB, cf, cg, x, ch, ci, cj, ae, eC, ck, y int32
	var eD, af, aO, cl, cm, cn, co, D, N, cp, cq, aP, c, cr, cs, ct int32
	var cu, cv, cw, cx, O, eE, aQ, z, eF, cy, aR, cz, aS, cA, eG, ag int32
	var f, g, cB, cC, eH, eI, ah, cD, cE, cF, cG, ai, cH, cI, cJ, cK int32
	var cL, cM, cN, eJ, cO, eK, cP, eL, cQ, E, F, G, H, eM, cR, eN int32
	var eO, eP, cS, eQ, eR, eS, eT, i, cT, cU, cV, cW, eU, eV, eW, eX int32
	var eY, aT, cX, cY, eZ, aU, cZ, aj, c0, c1, c2, c3, P, ak, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, al, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, e0, e1, do, e2, e3, e4, e5, I, dp, dq, dr, ds, e6 int32
	var e7, aV, aW, dt, du, am, an, dv, dw, n, o, p, q, ao, dx, dy int32
	var aX, Q, aY, dz, ap, dA, dB, aq, dC, dD, dE, dF, dG, aZ, r, s int32
	var t, dH, dI, A, J, dJ, dK, ar, dL, dM, as, dN, dO, at, dP, dQ int32
	var au, dR, dS, R int32
	var dT, e8, e9 int64
	_, _, _ = d7, eg, ej
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	av = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	e8 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e9
	if l3 == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto h
	}
	if aw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6596
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	bw = C + 6718
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 1 {
		goto au
	}
	bx = 4
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	if l2 < 1 {
		goto aw
	}
	by = C + 27538
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, C+124398, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bF = m.G1
	Fn3445(m, bF+6583, 979, bF+4445)
	a = m.M
	R = 0
d:
	m.G0 = b + 112
	return R
e:
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto M
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		R = A
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		R = A
		goto d
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		R = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	R = A
	goto d
b:
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		A = s
		J = t
		goto e
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		A = s
		J = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = s
	J = t
	goto e
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto p
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	dG = m.G1
	Fn3445(m, dG+6583, dz, dG+4445)
	a = m.M
	aZ = 0
	if aX == aZ {
		A = aZ
		J = aY
		goto e
	}
	r = aX
	s = aZ
	t = aY
	goto b
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	aX = n
	Q = o
	aY = q
	dz = p
	goto N
O:
	n = 0
	o = dw
	p = 985
	q = h
	goto a
P:
	dw = 0
	goto O
Q:
	en = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[51])))
	eo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bJ == 0 {
		goto ay
	}
	ep = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, v, bI)
	a = m.M
	j = ep
az:
	if j == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = m.G12
	if er == es {
		goto aA
	}
	bQ = 0
	bR = b + 84
	L = j
	bS = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bT = 0
	et = Fn3456(m, L, bR, bS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = et
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == bT {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e != 0 {
		goto aC
	}
	aX = bW
	Q = 0
	aY = h
	dz = 985
	goto N
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto T
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bG, el)
	a = m.M
	if em != 0 {
		goto aE
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	dw = bH
	goto O
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aF:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[52])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[53])))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aL, ef)
	a = m.M
	if K == bt {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto Q
H:
	B = 0
	switch l2 + -1 {
	case 0:
		aF = B
		aG = B
		aH = B
		goto U
	case 1:
		bi = B
		bj = B
		goto V
	case 2:
		bg = B
		goto W
	case 3:
		goto aH
	default:
		goto ar
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
I:
	aB = 0
	dW = m.G1
	dX = Fn3571(m, l3, l1+l2<<2, b+80, aB, b+64, l2, aw, dW+6596, aB)
	a = m.M
	if dX < aB {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 != 0 {
		aC = a4
		goto aI
	}
	dY = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < a5 {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a5 + 1
aJ:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	aC = a6
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 != 0 {
		aD = a7
		goto aK
	}
	d0 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < a8 {
		goto aL
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = a8 + 1
aL:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	aD = a9
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ba != 0 {
		aE = ba
		goto aM
	}
	d2 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bb {
		goto aN
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bb + 1
aN:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	aE = bc
aM:
	if l2 != 0 {
		h = aC
		X = aD
		Y = aE
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d4 != 0 {
		h = aC
		X = aD
		Y = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 6596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 124857
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, S+124398, b+32)
	a = m.M
	goto h
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	goto J
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	goto K
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto L
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if aF != 0 {
		aJ = aF
		goto aT
	}
	d8 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bm {
		goto aU
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm + 1
aU:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	aJ = bn
aT:
	if aG != 0 {
		aK = aG
		goto aV
	}
	ea = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bo {
		goto aW
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bo + 1
aW:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	aK = bp
aV:
	if aH != 0 {
		h = aJ
		X = aK
		Y = aH
		goto f
	}
	ec = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bq {
		goto aX
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bq + 1
aX:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	h = aJ
	X = aK
	Y = br
	goto f
V:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bk {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bk + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aF = W
	aG = bi
	aH = bj
	goto U
W:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bh {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bh + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bi = V
	bj = bg
	goto V
aH:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bg = U
	goto W
as:
	bw = C + 7192
	goto at
au:
	bx = 1
	goto av
aw:
	by = C + 124857
	goto ax
T:
	aM = Fn3464(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	if aM == 0 {
		goto P
	}
	v = aM
	goto Q
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ay:
	eq = m.Env.PyObject_GetAttr(m, v, bI)
	a = m.M
	j = eq
	goto az
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM + 1
a1:
	bN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bN + 1
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	bQ = ac
	bR = b + 80
	L = aN
	bS = 2
	goto aB
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b1 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	b2 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		b9 = u
		goto a4
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
a5:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[56])))
	k = m.Env.PyObject_VectorcallMethod(m, ew, b+80, int32(-2147483647), l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if k != 0 {
		goto a6
	}
	b9 = b8
a4:
	n = 0
	o = b9
	p = 986
	q = e
	goto a
a6:
	ex = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[57])))
	w = m.Env.X_PyType_Lookup(m, ca, cb)
	a = m.M
	if w == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+136))
	if cc != 0 {
		goto a8
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		d = w
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cd + 1
	d = w
ab:
	eB = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[58])))
	x = m.Env.X_PyType_Lookup(m, cf, cg)
	a = m.M
	if x == 0 {
		goto a9
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+136))
	if ci != 0 {
		goto ba
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	ck = ch
	y = x
bc:
	eD = m.G12
	if ck == eD {
		goto bd
	}
	D = 0
	N = y
	cp = b + 84
	cq = -2147483648
be:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	c = Fn3456(m, N, cp, cq, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if D == aP {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	if c == cv {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aQ = eE
bf:
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == 0 {
		goto bg
	}
	eF = m.G5
	if z != eF {
		goto bh
	}
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cy != 0 {
		aQ = cy
		goto bf
	}
	aR = 0
	ag = aR
	f = aR
	g = aR
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bj:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483647), cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ae
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if ah == cF {
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ag
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	if ai == cH {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	eJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[60])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cP != 0 {
		goto bl
	}
	eL = m.Env.PyObject_Call(m, d, cO, int32(0))
	a = m.M
	I = eL
af:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if I != 0 {
		goto bm
	}
	n = c
	o = 0
	p = 986
	q = e
	goto a
bn:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = dn + 1
	r = c
	s = dv
	t = e
	goto b
g:
	n = 0
	o = am
	p = an
	q = e
	goto a
ah:
	am = 0
	an = 986
	goto g
a8:
	ce = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, w, k, ca)
	a = m.M
	if ce != 0 {
		d = ce
		goto ab
	}
	goto ah
a7:
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, cb)
	a = m.M
	goto ah
u:
	aV = 0
	aW = 986
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		am = aV
		an = aW
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		am = aV
		an = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = aV
	an = aW
	goto g
a9:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto u
ba:
	ae = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, x, k, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if ae == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ck = eC
	y = ae
	goto bc
bd:
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cm + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	D = aO
	N = af
	cp = b + 80
	cq = 1
	goto be
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cz + 1
bq:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cA + 1
br:
	eG = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	ag = z
	f = aS
	g = eG
	goto bi
bl:
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12755)
	a = m.M
	if e1 != 0 {
		goto aj
	}
	do = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		I = do
		goto af
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto aj
	}
	e3 = m.G1
	e4 = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+51292)
	a = m.M
aj:
	I = 0
	goto af
bk:
	cQ = m.G1
	Fn3445(m, cQ+6583, 987, cQ+4445)
	a = m.M
	Fn3446(m, O, b+100, b+108, b+104)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if H == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+64))
	if cR != 0 {
		goto bs
	}
	eN = m.Env.PyObject_Call(m, d, H, int32(0))
	a = m.M
	i = eN
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	if i == 0 {
		goto y
	}
	eU = m.G18
	if i == eU {
		goto an
	}
	eV = m.G17
	if i == eV {
		goto an
	}
	eW = m.G5
	if i != eW {
		goto bt
	}
an:
	eX = m.G18
	aT = base.B2i32(i == eX)
bu:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if aT < 0 {
		goto y
	}
	if aT != 0 {
		goto bv
	}
	eZ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, eZ, E, F, G)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ag
	if aj == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	P = 0
	ak = 986
	if g == P {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = c
	o = P
	p = ak
	q = e
	goto a
bv:
	if E == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	if F == c8 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if G == db {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	de = *(*int32)(unsafe.Add(a, uint32(O)+92))
	al = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ag
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	if al == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn <= 1073741823 {
		goto bn
	}
	r = c
	s = dm
	t = e
	goto b
bs:
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+12755)
	a = m.M
	if eP != 0 {
		goto ap
	}
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, d, H, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cS != 0 {
		i = cS
		goto ak
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto ap
	}
	eR = m.G1
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+51292)
	a = m.M
ap:
	i = 0
	goto ak
bt:
	eY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aT = eY
	goto bu
bm:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(dr <= 1073741823) {
		r = c
		s = ah
		t = e
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		r = c
		s = ah
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = c
	s = ah
	t = e
	goto b
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aw, dV, ax, ay, a6, az, a7, aA, a8, aB, a9, aC, dW, dX int32
	var ba, dY, bb, dZ, bc, V, bd, d0, be, d1, bf, W, d2, aD, d3, aE int32
	var X, bg, bh, Y, bi, aF, aG, aH, bj, aI, bk, d4, bl, d5, bm, aJ int32
	var d6, bn, d7, bo, L, d8, bp, bq, d9, ea, eb, p, k, ec, h, d int32
	var ed, ee, ef, br, bs, bt, eg, bu, eh, bv, ei, ej, l, bw, bx, aK int32
	var ek, el, q, by, aL, bz, bA, bB, bC, em, en, eo, ep, bD, bE, bF int32
	var bG, bH, bI, eq, er, bJ, Z, bK, bL, bM, bN, N, es, bO, et, bP int32
	var eu, ev, n, bQ, bR, aM, ew, ex, r, bS, aN, bT, bU, bV, bW, ey int32
	var ez, eA, eB, bX, bY, bZ, b0, b1, b2, O, eC, eD, c, b3, b4, b5 int32
	var eE, aO, eF, P, b6, b7, eG, eH, eI, b8, b9, eJ, eK, ca, aa, cb int32
	var cc, cd, ce, ab, t, eL, cf, eM, cg, eN, eO, u, ch, ci, eP, eQ int32
	var aP, aQ, cj, ck, cl, cm, F, Q, cn, co, cp, ac, cq, cr, cs, ct int32
	var cu, cv, cw, cx, eR, eS, cy, cz, cA, ad, eT, cB, j, aR, ae, i int32
	var v, eU, eV, cC, eW, aS, cD, aT, cE, aU, cF, aV, cG, cH, eX, eY int32
	var eZ, cI, cJ, e0, e1, e2, e3, cK, cL, e4, e5, w, e6, cM, e7, cN int32
	var e8, e9, G, fa, fb, R, S, cO, cP, aW, aX, cQ, cR, af, D, T int32
	var ag, ah, cS, cT, cU, cV, cW, cX, o, ai, cY, cZ, c0, fc, c1, fd int32
	var c2, fe, ff, H, aY, fg, fh, s, c3, c4, c5, c6, c7, c8, fi, fj int32
	var aj, c9, aZ, da, db, dc, dd, de, a0, a1, a2, ak, al, am, df, dg int32
	var dh, x, y, di, dj, dk, a3, a4, a5, dl, z, E, A, B, C, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, e, f, g, dw, I, J, K int32
	var dx, dy, dz, dA, an, dB, dC, ao, dD, dE, ap, dF, dG, aq, dH, dI int32
	var dJ, ar, fk, fl, fm, as, dK, dL, at, dM, dN, au, dO, dP, av, dQ int32
	var dR, dS, U int32
	var dT, fn, fo int64
	_, _, _ = d8, eb, fm
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	aw = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fn = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	if l3 == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto h
	}
	if ax == 0 {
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
		goto E
	case 4:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 50375
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27538
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bp = L + 6718
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto ap
	}
	bq = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, L+124398, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at == 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	dS = m.G1
	Fn3445(m, dS+50362, 1320, dS+4445)
	a = m.M
	U = 0
f:
	m.G0 = b + 112
	return U
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 50375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27538
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, ar+124398, b+32)
	a = m.M
	goto h
c:
	ec = m.G18
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == ec {
		goto G
	}
	ed = m.G17
	if p == ed {
		goto G
	}
	ee = m.G5
	if p != ee {
		goto ar
	}
G:
	ef = m.G18
	bt = base.B2i32(p == ef)
as:
	if bt != 0 {
		goto H
	}
	eg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[64])))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bv == 0 {
		goto at
	}
	ei = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	l = ei
au:
	bw = 1324
	if l == 0 {
		du = bw
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
av:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	q = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), aK)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto l
	}
	aL = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		bA = aL
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz
aw:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	bC = 0
	if q == bC {
		e = bC
		f = aK
		g = bw
		goto a
	}
	em = m.G18
	if q == em {
		goto J
	}
	en = m.G17
	if q == en {
		goto J
	}
	eo = m.G5
	if q != eo {
		goto ax
	}
J:
	ep = m.G18
	bF = base.B2i32(q == ep)
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if bF == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bJ = 0
	Z = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if Z != 0 {
		goto aA
	}
	e = 0
	f = bJ
	g = 1325
a:
	dw = m.G1
	Fn3445(m, dw+50362, g, dw+4445)
	a = m.M
	I = e
	J = 0
	K = f
M:
	if K == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		U = J
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		U = J
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		U = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	U = J
	goto f
A:
	aE = 0
	switch l2 + -2 {
	case 0:
		aF = aE
		aG = aE
		goto N
	case 1:
		bh = aE
		goto O
	case 2:
		goto aB
	default:
		goto am
	}
B:
	aC = 0
	dW = m.G1
	dX = Fn3571(m, l3, l1+l2<<2, b+64, aC, b+96, l2, ax, dW+50375, aC)
	a = m.M
	if dX < aC {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba != 0 {
		V = ba
		goto aC
	}
	dY = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bb {
		goto aD
	}
	dZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb + 1
aD:
	bc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	V = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd != 0 {
		W = bd
		goto aE
	}
	d0 = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < be {
		goto aF
	}
	d1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(d1))) = be + 1
aF:
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	W = bf
aE:
	if 1 < uint32(l2) {
		p = V
		k = W
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d2 == 0 {
		dJ = l2
		goto F
	}
	aD = l2 + 1
	if aD == 2 {
		p = V
		k = W
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+96+aD<<2)))
	if d3 == 0 {
		dJ = aD
		goto F
	}
	p = V
	k = W
	goto c
C:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto B
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto C
E:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto D
al:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto E
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aF != 0 {
		aJ = aF
		goto aM
	}
	d4 = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bl {
		goto aN
	}
	d5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d5))) = bl + 1
aN:
	bm = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	aJ = bm
aM:
	if aG != 0 {
		p = aJ
		k = aG
		goto c
	}
	d6 = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bn {
		goto aO
	}
	d7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(d7))) = bn + 1
aO:
	bo = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	p = aJ
	k = bo
	goto c
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aF = Y
	aG = bh
	goto N
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bh = X
	goto O
an:
	bp = L + 7192
	goto ao
ap:
	bq = 2
	goto aq
ar:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if br <= bs {
		bt = bs
		goto as
	}
	e = 0
	f = br
	g = 1324
	goto a
I:
	dv = 0
	e = dv
	f = dv
	g = du
	goto a
P:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	e = dq
	f = dr
	g = ds
	goto a
d:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if C == 0 {
		e = z
		f = A
		g = B
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		e = z
		f = A
		g = B
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dq = z
	dr = A
	ds = B
	dt = C
	goto P
r:
	dl = 0
	z = dl
	E = a3
	A = a4
	B = a5
	C = dl
	goto d
b:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < dj {
		I = x
		J = di
		K = y
		goto M
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = x
	J = dk
	K = y
	goto M
R:
	dh = 0
	x = dh
	y = dh
	goto b
S:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		e = ak
		f = c
		g = al
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg == 0 {
		dq = ak
		dr = c
		ds = al
		dt = am
		goto P
	}
	e = ak
	f = c
	g = al
	goto a
s:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = a0
	y = a2
	goto b
H:
	es = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[64])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bP == 0 {
		goto aR
	}
	eu = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, h, bO)
	a = m.M
	n = eu
aS:
	bQ = 1326
	if n == 0 {
		du = bQ
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bR + 1
aT:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	r = m.Env.PyObject_VectorcallMethod(m, ex, b+64, int32(-2147483647), aM)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto t
	}
	aN = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		bU = aN
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT
aU:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bW = 0
	if r == bW {
		e = bW
		f = aM
		g = bQ
		goto a
	}
	ey = m.G18
	if r == ey {
		goto T
	}
	ez = m.G17
	if r == ez {
		goto T
	}
	eA = m.G5
	if r != eA {
		goto aV
	}
T:
	eB = m.G18
	bZ = base.B2i32(r == eB)
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bZ == 0 {
		goto aX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
aY:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483647), O)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if c != 0 {
		goto aZ
	}
	e = O
	f = 0
	g = 1327
	goto a
at:
	ej = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	l = ej
	goto au
ax:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bD <= bE {
		bF = bE
		goto ay
	}
	a3 = q
	a4 = bD
	a5 = 1324
	goto r
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	N = 0
	if bN == N {
		a0 = N
		a1 = Z
		a2 = N
		goto s
	}
	x = N
	y = N
	goto b
aR:
	ev = m.Env.PyObject_GetAttr(m, h, bO)
	a = m.M
	n = ev
	goto aS
aV:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aW
	}
	a3 = r
	a4 = bX
	a5 = 1326
	goto r
u:
	eL = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[69])))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cg == 0 {
		goto a0
	}
	eN = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, t, cf)
	a = m.M
	u = eN
a1:
	if u != 0 {
		goto a2
	}
	ak = 0
	al = 1328
	am = t
	goto S
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ca = 0
	aa = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483645), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if aa != 0 {
		goto a4
	}
	e = 0
	f = ca
	g = 1335
	goto a
aZ:
	b5 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[52])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
	eF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aO, eF)
	a = m.M
	if P == 0 {
		goto a5
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		t = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b6 + 1
	t = P
	goto u
a5:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto X
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b7, eH)
	a = m.M
	if eI != 0 {
		goto a6
	}
	e = O
	f = c
	g = 1328
	goto a
X:
	b8 = Fn3464(m, aO)
	a = m.M
	if b8 != 0 {
		t = b8
		goto u
	}
	e = O
	f = c
	g = 1328
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	ab = 0
	if ce != 0 {
		x = ab
		y = ab
		goto b
	}
	a0 = ab
	a1 = aa
	a2 = ab
	goto s
a0:
	eO = m.Env.PyObject_GetAttr(m, t, cf)
	a = m.M
	u = eO
	goto a1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = m.G12
	if eP == eQ {
		goto a7
	}
	F = 0
	Q = u
	cn = b + 68
	co = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cp = 0
	ac = Fn3456(m, Q, cn, co, cp)
	a = m.M
	if F == cp {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cu = 0
	if ac != 0 {
		goto a9
	}
	e = cu
	f = c
	g = 1328
	goto a
a7:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj + 1
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
bb:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	F = aQ
	Q = aP
	cn = b + 64
	co = 2
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G14
	if cx == eR {
		goto bc
	}
	eS = m.G13
	if cx != eS {
		goto bd
	}
bc:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		j = c
		aR = cy
		ae = cy
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
	cA = 0
	j = c
	aR = cA
	ae = cA
ac:
	i = 0
	v = aR
w:
	if ae != 0 {
		goto be
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G14
	cC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eU != eV {
		goto bf
	}
	if cC <= v {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(eW+v<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cD < 1073741824 {
		aU = aS
		cF = cD
		goto ad
	}
	aV = aS
ae:
	o = aV
	ai = v + 1
bg:
	if i == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bh:
	fc = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[72])))
	fd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if c2 == 0 {
		goto bi
	}
	fe = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, o, c1)
	a = m.M
	H = fe
bj:
	aY = 1330
	if H != 0 {
		goto bk
	}
	z = o
	E = j
	A = c
	B = aY
	C = d
	goto d
bd:
	ad = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ad == 0 {
		e = cu
		f = c
		g = 1329
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cB != 0 {
		j = ad
		aR = -1
		ae = cB
		goto ac
	}
	a3 = ad
	a4 = c
	a5 = 1329
	goto r
g:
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
	e0 = m.G18
	if k == e0 {
		goto ag
	}
	e1 = m.G17
	if k == e1 {
		goto ag
	}
	e2 = m.G5
	if k != e2 {
		goto bl
	}
ag:
	e3 = m.G18
	cL = base.B2i32(k == e3)
bm:
	if cL == 0 {
		x = i
		y = c
		goto b
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[73])))
	w = Fn3453(m, e5)
	a = m.M
	if w != 0 {
		goto bn
	}
	e = i
	f = c
	g = 1333
	goto a
be:
	cG = m.T0[ae].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cG != 0 {
		o = cG
		ai = v
		goto bg
	}
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto g
	}
	eX = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn3483(m, cH, eY)
	a = m.M
	if eZ != 0 {
		goto bo
	}
	z = i
	E = j
	A = c
	B = 1329
	C = 0
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
	aV = aU
	goto ae
bf:
	if cC <= v {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+16+v<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cE {
		aV = aT
		goto ae
	}
	aU = aT
	cF = cE
	goto ad
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bl:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bm
	}
	e = i
	f = c
	g = 1332
	goto a
bn:
	e6 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[64])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cN == 0 {
		goto bp
	}
	e8 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, h, cM)
	a = m.M
	G = e8
bq:
	if G != 0 {
		goto br
	}
	ak = i
	al = 1333
	am = w
	goto S
bp:
	e9 = m.Env.PyObject_GetAttr(m, h, cM)
	a = m.M
	G = e9
	goto bq
br:
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fb = m.G12
	if fa == fb {
		goto bs
	}
	af = -2147483646
	D = w
	T = 0
	ag = b + 68
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ah = Fn3456(m, D, ag, af, 0)
	a = m.M
	Fn3426(m, T)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if ah != 0 {
		goto bt
	}
	e = i
	f = c
	g = 1333
	goto a
bs:
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cO + 1
bu:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cP + 1
bv:
	aW = 3
	aX = b + 64
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	af = aW
	D = R
	T = S
	ag = aX
	goto y
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		x = i
		y = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX == 0 {
		a0 = i
		a1 = ah
		a2 = c
		goto s
	}
	x = i
	y = c
	goto b
bi:
	ff = m.Env.PyObject_GetAttr(m, o, c1)
	a = m.M
	H = ff
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c7 = 0
	if s == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aj = m.Env.PyObject_VectorcallMethod(m, fj, b+64, int32(-2147483644), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto z
	}
	aZ = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		db = aZ
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto z
	}
	db = da
bx:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aj == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		i = o
		v = ai
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		i = o
		v = ai
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = o
	v = ai
	goto w
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dY, b, a9, ao, ba, aC, bb, aD, bc, aE, bd, dZ, d0, aF, be int32
	var aG, bf, aH, bg, ap, d1, d2, d3, d4, d5, bh, bi, aI, aJ, d6, aK int32
	var aL, P, Q, d7, d8, d9, ea, bj, eb, d, H, e, ec, ed, ee, bk int32
	var bl, bm, bn, aM, ef, eg, bo, bp, t, bq, eh, ei, br, ej, bs, ek int32
	var el, v, bt, aN, em, bu, en, bv, eo, ep, w, bw, bx, eq, er, es int32
	var by, bz, bA, bB, B, bC, bD, bE, bF, bG, et, eu, ev, ew, ex, ey int32
	var ez, R, bH, bI, bJ, eA, bK, bL, bM, c, bN, bO, ab, eB, bP, S int32
	var bQ, bR, eC, eD, T, aO, bS, bT, bU, eE, aP, ac, bV, eF, eG, bW int32
	var U, bX, bY, bZ, b0, eH, eI, aQ, b1, b2, eJ, eK, b3, eL, b4, eM int32
	var eN, f, g, b5, eO, aR, eP, ad, b6, b7, eQ, eR, eS, b8, x, eT int32
	var b9, eU, ca, eV, eW, h, cb, cc, cd, ce, eX, aS, eY, ae, cf, cg int32
	var eZ, e0, e1, ch, I, j, ci, cj, aT, e2, ck, cl, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, aq, fe, ar, aU, cm, u, cn, ff, fg int32
	var fh, co, V, cp, cq, cr, fi, aV, fj, af, cs, ct, fk, fl, fm, cu int32
	var W, fn, fo, aW, aX, cv, cw, cx, cy, ag, X, cz, cA, as, cB, cC int32
	var cD, cE, cF, cG, cH, cI, aY, cJ, cK, at, fp, fq, C, fr, cL, fs int32
	var cM, ft, fu, y, cN, cO, fv, fw, aZ, a0, cP, cQ, cR, cS, au, cT int32
	var Y, cU, cV, fx, J, cW, Z, cX, cY, cZ, c0, c1, c2, fy, fz, fA int32
	var c3, c4, c5, c6, c7, c8, c9, a1, a2, a3, da, db, dc, dd, a4, a5 int32
	var de, df, dg, a6, dh, ah, K, ai, aj, aa, ak, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, r, k, l, n, o, p int32
	var q, dx, dy, dz, dA, dB, dC, dD, dE, dF, z, A, D, dG, a7, L int32
	var N, O, dH, dI, E, F, G, dJ, dK, s, i, av, dL, dM, aw, dN int32
	var dO, ax, dP, dQ, al, ay, fB, fC, fD, az, dR, dS, aA, dT, dU, aB int32
	var dV, dW, dX, am, an int32
	var fE, fF int64
	_, _, _ = d3, ex, fD
	a8 = 0
	dY = m.G0
	b = dY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fF
	if l3 == a8 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto x
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 18499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 27538
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ap+124398, b+16)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	dX = m.G1
	Fn5680(m, dX+18463, 318, dX+3791)
	a = m.M
	am = 0
	an = b
i:
	m.G0 = an + 128
	return am
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dR {
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dS
	if dS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 18499
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 27538
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, ay+124398, b+48)
	a = m.M
	goto g
aq:
	al = Q + 2
	goto d
ar:
	al = Q + 3
	goto d
as:
	al = l2 + aJ
	goto d
j:
	eb = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eb == e {
		goto A
	}
	ec = m.G17
	if e == ec {
		goto A
	}
	ed = m.G5
	if e != ed {
		goto at
	}
A:
	ee = m.G18
	bm = base.B2i32(e == ee)
au:
	if bm != 0 {
		goto av
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		s = d
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
	s = d
	i = b
c:
	av = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if av == 0 {
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if aw == 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dN {
		goto n
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dO
	if dO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ax == 0 {
		am = s
		an = i
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		am = s
		an = i
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		am = s
		an = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	am = s
	an = i
	goto i
B:
	bh = 3
	bi = l2 & bh
	if bi == bh {
		aL = l2
		goto aw
	}
	aI = b + 104 + l2<<2
	aJ = 0
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d6 == 0 {
		goto as
	}
	aK = aJ + 1
	if bi^aK != 3 {
		aI = aI + 4
		aJ = aK
		goto ax
	}
	aL = l2 + aK
aw:
	if uint32(l2) < 3 {
		goto j
	}
	P = b + 104 + aL<<2
	Q = aL
ay:
	d7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if d7 == 0 {
		al = Q
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d8 != 0 {
		goto az
	}
	al = Q + 1
	goto d
an:
	d4 = m.G1
	d5 = Fn5882(m, l3, ba, b+80, b+104, l2, ao, d4+18499)
	a = m.M
	if d5 < 0 {
		goto g
	}
	goto B
x:
	if l2 != 3 {
		goto ap
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	goto j
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dZ = m.G1
	d0 = Fn5882(m, l3, ba, b+80, b+104, l2, ao, dZ+18499)
	a = m.M
	if d0 < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto B
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto y
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	goto z
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if d9 == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ea == 0 {
		goto ar
	}
	bj = Q + 4
	if bj != 3 {
		P = P + 16
		Q = bj
		goto ay
	}
	goto j
e:
	if G == 0 {
		s = E
		i = F
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		s = E
		i = F
		goto c
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		s = E
		i = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = E
	i = F
	goto c
f:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		E = L
		F = b
		G = N
		goto e
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		E = L
		F = b
		G = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	E = L
	F = b
	G = N
	goto e
a:
	dG = m.G1
	Fn5680(m, dG+18463, D, dG+3791)
	a = m.M
	a7 = 0
	if A == a7 {
		E = a7
		F = b
		G = z
		goto e
	}
	L = a7
	N = z
	O = A
	goto f
at:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bk <= bl {
		bm = bl
		goto au
	}
	z = bk
	A = 0
	D = 328
	goto a
av:
	aM = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[78])))
	bo = m.Env.PySequence_Contains(m, d, eg)
	a = m.M
	if !(aM <= bo) {
		z = aM
		A = 0
		D = 330
		goto a
	}
	if bo != 1 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		s = d
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
	s = d
	i = b
	goto c
aG:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		dF = aM
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(eh))) = H
	ei = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[79])))
	ej = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bs == 0 {
		goto aI
	}
	ek = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, H, br)
	a = m.M
	v = ek
aJ:
	bt = 0
	aN = 335
	if v != 0 {
		goto aK
	}
	bA = 0
aL:
	bB = 0
	ah = bA
	K = bB
	ai = bt
	aj = bB
	aa = t
	ak = aN
o:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if K == 0 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if ah == 0 {
		z = ai
		A = aj
		D = ak
		goto a
	}
	dm = ah
	dn = 0
	do = ai
	dp = aj
	dq = ak
aM:
	dr = dm
	ds = dn
	dt = 0
	du = do
	dv = dp
	dw = dq
aN:
	r = dr
	k = ds
	l = dt
	n = du
	o = dv
	p = dw
	q = 0
b:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto E
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if k == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if q == 0 {
		z = n
		A = o
		D = p
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		z = n
		A = o
		D = p
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		z = n
		A = o
		D = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = n
	A = o
	D = p
	goto a
C:
	z = dF
	A = 0
	D = 335
	goto a
aI:
	el = m.Env.PyObject_GetAttr(m, H, br)
	a = m.M
	v = el
	goto aJ
s:
	dh = 0
	ah = dh
	K = a6
	ai = bt
	aj = dh
	aa = t
	ak = aN
	goto o
F:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG != 0 {
		goto aP
	}
aO:
	et = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	eu = m.G1
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+65605, b)
	a = m.M
	a6 = B
	goto s
aK:
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[80])))
	en = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto aQ
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, v, bu)
	a = m.M
	w = eo
aR:
	if w == 0 {
		a6 = v
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[80])))
	es = m.Env.PyObject_GetOptionalAttr(m, H, er, b+80)
	a = m.M
	if es != 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = by + 1
aT:
	B = w
	goto F
aQ:
	ep = m.Env.PyObject_GetAttr(m, v, bu)
	a = m.M
	w = ep
	goto aR
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz != 0 {
		B = bz
		goto F
	}
	bA = w
	goto aL
aP:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[81])))
	R = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, B, ez)
	a = m.M
	if R == 0 {
		a6 = B
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bJ = 0
	eA = m.Env.PyList_Extend(m, t, R)
	a = m.M
	if !(bJ <= eA) {
		bK = 0
		ah = R
		K = bJ
		ai = bK
		aj = bK
		aa = t
		ak = aN
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	c = m.Env.PyList_AsTuple(m, t)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if c == 0 {
		dF = 0
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	if ab == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eB {
		goto aU
	}
	bP = 0
	a4 = bP
	a5 = bP
aV:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
aW:
	if a5 != 0 {
		L = d
		N = a4
		O = a5
		goto f
	}
	E = d
	F = b
	G = a4
	goto e
aU:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ + 1
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = 0
	aO = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483646), T)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	bU = 336
	if aO != 0 {
		goto aZ
	}
	da = 0
	db = S
	dc = bU
a0:
	dd = 0
	r = c
	k = dd
	l = dd
	n = da
	o = db
	p = dc
	q = T
	goto b
aZ:
	eE = m.G5
	if aO != eE {
		f = aO
		g = S
		goto N
	}
	aP = c + 20
	ac = S
	bV = 0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = m.G5
	bW = bV + 1
	if bW < eF {
		goto a2
	}
	a4 = eG
	a5 = ac
	goto aV
N:
	b5 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[83])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[84])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aR, eP)
	a = m.M
	if ad == 0 {
		goto a3
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		x = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
	x = ad
O:
	eT = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[85])))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if ca == 0 {
		goto a4
	}
	eV = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, x, b9)
	a = m.M
	h = eV
a5:
	cb = 340
	if h != 0 {
		goto a6
	}
	r = c
	k = x
	l = 0
	n = f
	o = g
	p = cb
	q = T
	goto b
a7:
	f = aQ
	g = U
	goto N
a2:
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
a8:
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483646), int32(0))
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	eJ = m.G5
	if aQ == 0 {
		dm = c
		dn = 0
		do = eJ
		dp = U
		dq = bU
		goto aM
	}
	eK = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < b3 {
		goto R
	}
	eL = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = b4
	if b4 != 0 {
		goto R
	}
	eM = m.G5
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
R:
	eN = m.G5
	if aQ == eN {
		aP = aP + 4
		ac = U
		bV = bW
		goto a1
	}
	goto a7
S:
	da = f
	db = g
	dc = 340
	goto a0
a3:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto ba
	}
	eQ = m.G22
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, b7, eR)
	a = m.M
	if eS == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b8 = Fn5683(m, aR)
	a = m.M
	if b8 == 0 {
		goto S
	}
	x = b8
	goto O
a4:
	eW = m.Env.PyObject_GetAttr(m, x, b9)
	a = m.M
	h = eW
	goto a5
a6:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	ce = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[86])))
	eY = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aS, eY)
	a = m.M
	if ae == 0 {
		goto bb
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		I = ae
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	I = ae
U:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	j = Fn5667(m, I, b+80|4, -2147483648)
	a = m.M
	if j != 0 {
		goto bc
	}
	r = c
	k = I
	l = h
	n = f
	o = g
	p = 341
	q = T
	goto b
u:
	r = c
	k = 0
	l = a1
	n = f
	o = g
	p = a2
	q = a3
	goto b
V:
	a1 = h
	a2 = 341
	a3 = T
	goto u
bb:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bd
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cg, e0)
	a = m.M
	if e1 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ch = Fn5683(m, aS)
	a = m.M
	if ch == 0 {
		goto V
	}
	I = ch
	goto U
bc:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e2 = m.G27
	if aT != e2 {
		goto be
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto bf
	}
	u = j
v:
	cn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	V = Fn5891(m, b+80, 3, fh+132, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	if V != 0 {
		goto bg
	}
	r = c
	k = u
	l = h
	n = f
	o = g
	p = 341
	q = T
	goto b
X:
	if 1073741823 < aU {
		u = ar
		goto v
	}
	cm = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		u = ar
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = ar
	goto v
be:
	e3 = m.G26
	if aT != e3 {
		goto bh
	}
	e4 = m.G26
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+44))
	e6 = m.T0[e5].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aq = e6
Y:
	if aq != 0 {
		goto bi
	}
	r = c
	k = 0
	l = h
	n = f
	o = g
	p = 341
	q = j
	goto b
bf:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ar = j
	aU = cl
	goto X
bh:
	e7 = m.G10
	if aT == e7 {
		e8 = m.G10
		e9 = *(*int32)(unsafe.Add(a, uint32(e8)+44))
		fa = m.T0[e9].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aq = fa
		goto Y
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[89])))
	fd = m.Env.PyObject_Format(m, j, fc)
	a = m.M
	aq = fd
	goto Y
bi:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = aq
	aU = fe
	goto X
bg:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	fj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aV, fj)
	a = m.M
	if af == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		W = af
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	W = af
aa:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = m.G12
	if fn == fo {
		goto bk
	}
	ag = h
	X = 0
	cz = b + 120
	cA = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	as = Fn5667(m, ag, cz, cA)
	a = m.M
	if X == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto ac
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ad:
	aY = 0
	if as == aY {
		c8 = cb
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto af
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	at = 346
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[91])))
	C = Fn5661(m, fq)
	a = m.M
	if C == 0 {
		c8 = at
		goto ae
	}
	fr = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[92])))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cM == 0 {
		goto bm
	}
	ft = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, C, cL)
	a = m.M
	y = ft
bn:
	if y == 0 {
		dr = c
		ds = C
		dt = aY
		du = f
		dv = g
		dw = at
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	fv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fw = m.G12
	if fv == fw {
		goto bo
	}
	au = 0
	cT = b + 120
	Y = y
	cU = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	cV = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fx
	J = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94])))
	if J == 0 {
		a1 = au
		a2 = at
		a3 = Y
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
bq:
	Z = m.Env.PyObject_Vectorcall(m, Y, cT, cU, J)
	a = m.M
	Fn5630(m, au)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if Z != 0 {
		goto br
	}
	c1 = 0
	a1 = c1
	a2 = at
	a3 = c1
	goto u
aj:
	r = c
	k = 0
	l = h
	n = f
	o = g
	p = 342
	q = V
	goto b
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bs
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ct, fl)
	a = m.M
	if fm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cu = Fn5683(m, aV)
	a = m.M
	if cu == 0 {
		goto aj
	}
	W = cu
	goto aa
bk:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cv + 1
bt:
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	ag = aW
	X = aX
	cz = b + 116
	cA = 3
	goto bl
ae:
	c9 = 0
	r = c
	k = c9
	l = aY
	n = f
	o = g
	p = c8
	q = c9
	goto b
bm:
	fu = m.Env.PyObject_GetAttr(m, C, cL)
	a = m.M
	y = fu
	goto bn
bo:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP + 1
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cQ + 1
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	au = a0
	cT = b + 116
	Y = aZ
	cU = 2
	goto bp
br:
	c2 = 0
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[78])))
	fA = m.Env.PyObject_SetItem(m, d, fz, Z)
	a = m.M
	if !(c2 <= fA) {
		ah = c
		K = c2
		ai = f
		aj = g
		aa = Z
		ak = 346
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c5 + 1
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		L = d
		N = f
		O = g
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		L = d
		N = f
		O = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = d
	N = f
	O = g
	goto f
}
func Fn6105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, c, bp, dZ, ar, bq, aN, br, aO, bs, d0, d1, aP, bt, aQ, bu int32
	var as, d2, d3, d4, d5, d6, bv, aR, aS, bw, d7, bx, by, aT, J, K int32
	var d8, d9, ea, eb, bz, L, aU, bA, k, bB, bC, ec, aV, ed, Z, bD int32
	var bE, ee, ef, eg, bF, l, bG, eh, ei, bH, bI, bJ, bK, bL, at, aW int32
	var ej, bM, bN, ek, aX, au, av, aw, bO, ax, d, aa, aY, h, i, f int32
	var n, el, em, bP, en, aZ, bQ, a0, bR, a1, bS, a2, bT, bU, eo, ep int32
	var eq, bV, bW, bX, bY, g, D, bZ, er, es, b0, b1, ay, b2, et, b3 int32
	var a3, b4, b5, ab, eu, ev, ew, ex, b6, b7, b8, ey, ez, eA, az, b9 int32
	var a4, ca, a5, cb, cc, ac, ad, cd, ce, o, cf, cg, eB, a6, N, ae int32
	var eC, eD, ch, ci, cj, ck, cl, j, b, cm, cn, co, cp, eE, eF, eG int32
	var cq, eH, eI, e, cr, cs, ct, cu, cv, cw, a7, cx, aA, eJ, af, eK int32
	var eL, a8, eM, eN, eO, eP, cy, s, eQ, eR, eS, eT, eU, a9, cz, cA int32
	var cB, eV, eW, ag, eX, eY, ba, eZ, e0, e1, cC, t, e2, e3, e4, e5 int32
	var e6, bb, cD, cE, e7, ah, cF, cG, ai, cH, e8, cI, e9, cJ, fa, fb int32
	var p, cK, cL, cM, fc, fd, aj, cN, bc, cO, cP, cQ, cR, cS, fe, bd int32
	var cT, aB, ff, ak, fg, fh, be, fi, fj, fk, fl, cU, u, fm, fn, fo int32
	var fp, fq, bf, cV, cW, cX, fr, fs, al, ft, fu, bg, fv, fw, fx, cY int32
	var v, fy, fz, fA, fB, fC, bh, cZ, c0, fD, am, c1, c2, an, c3, fE int32
	var c4, fF, c5, fG, fH, E, fI, fJ, c6, c7, c8, q, c9, da, db, aC int32
	var dc, fK, fL, dd, de, df, dg, aD, dh, B, di, dj, dk, dl, dm, dn int32
	var do, dp, bi, fM, dq, dr, fN, fO, fP, bj, bk, bl, r, w, x, y int32
	var z, A, ds, dt, du, dv, dw, dx, dy, bm, O, P, Q, R, S, ao int32
	var T, U, dz, dA, dB, dC, dD, dE, dF, dG, bn, V, W, X, Y, dH int32
	var fQ, bo, aE, aF, aG, aH, dI, F, G, H, I, dJ, dK, dL, dM, dN int32
	var dO, C, aI, dP, dQ, aJ, dR, dS, ap, aK, fR, fS, fT, aL, dT, dU int32
	var aM, dV, dW, dX, aq int32
	var fU int64
	_, _, _, _, _ = d4, ex, eA, fP, fT
	dY = m.G0
	c = dY - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	bp = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dZ
	fU = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fU
	if l3 == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto f
	}
	if ar == 0 {
		goto K
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto L
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as + 23358
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as + 27538
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, as+124398, c+48)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aM == 0 {
		goto t
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dV {
		goto t
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW
	if dW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	dX = m.G1
	Fn5680(m, dX+23307, 2500, dX+3791)
	a = m.M
	aq = 0
h:
	m.G0 = c + 128
	return aq
f:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aL == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dT {
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dU
	if dU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK + 23358
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aK + 27538
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aK+124398, c+80)
	a = m.M
	goto f
aA:
	ap = J + 2
	goto d
aB:
	ap = J + 3
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bA = 0
	k = m.Env.PyList_New(m, bA)
	a = m.M
	if k != 0 {
		goto aC
	}
	bB = m.G1
	Fn5680(m, bB+23307, 2502, bB+3791)
	a = m.M
	C = bA
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aI == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aJ == 0 {
		aq = C
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dR {
		aq = C
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dS
	if dS != 0 {
		aq = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = C
	goto h
M:
	bv = (2 - l2) & 3
	if bv == 0 {
		aT = l2
		goto aD
	}
	aR = l2
	aS = c + 120 + l2<<2
	bw = bv
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d7 == 0 {
		ap = aR
		goto d
	}
	bx = aR + 1
	by = bw + -1
	if by != 0 {
		aR = bx
		aS = aS + 4
		bw = by
		goto aE
	}
	aT = bx
aD:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = aT
	K = c + 120 + aT<<2
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d8 == 0 {
		ap = J
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if d9 != 0 {
		goto aG
	}
	ap = J + 1
	goto d
ax:
	d5 = m.G1
	d6 = Fn5882(m, l3, bq, c+104, c+120, l2, ar, d5+23358)
	a = m.M
	if d6 < 0 {
		goto f
	}
	goto M
K:
	if l2 != 2 {
		goto az
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aQ
	goto i
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aO
	d0 = m.G1
	d1 = Fn5882(m, l3, bq, c+104, c+120, l2, ar, d0+23358)
	a = m.M
	if d1 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto M
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aN
	goto L
aG:
	ea = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ea == 0 {
		goto aA
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eb == 0 {
		goto aB
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aF
	}
	goto i
aC:
	bC = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[97])))
	ed = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aV, ed)
	a = m.M
	if Z == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		l = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD + 1
	l = Z
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eh = m.G14
	if bG == eh {
		goto aM
	}
	ei = m.G13
	if bG != ei {
		goto aN
	}
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH <= 1073741823 {
		goto aO
	}
	ax = 0
	d = l
	aa = 0
v:
	aY = 0
	h = aY
	i = aY
	f = aY
	n = ax
c:
	if aa != 0 {
		goto aP
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G14
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if el != em {
		goto aQ
	}
	if bP <= n {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(en+n<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bQ < 1073741824 {
		a1 = aZ
		bS = bQ
		goto O
	}
	a2 = aZ
P:
	g = a2
	D = n + 1
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = m.G13
	if bZ == er {
		goto aS
	}
	es = m.G14
	if bZ != es {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b0 != 2 {
		ab = b0
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		b3 = b1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b2 + 1
	et = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = et
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b4 <= 1073741823 {
		a5 = a3
		cb = ay
		cc = b4
		goto R
	}
	ac = a3
	ad = ay
S:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		j = ac
		b = ad
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce == 0 {
		cj = g
		ck = ac
		cl = ad
		goto T
	}
	j = ac
	b = ad
l:
	if h == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+87)))
	if eF&16 == 0 {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cq == 0 {
		goto U
	}
	eH = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, L, b)
	a = m.M
	e = eH
aV:
	if e != 0 {
		goto aW
	}
	cr = 0
	di = cr
	dj = f
	dk = cr
	dl = 2505
aX:
	O = di
	P = b
	Q = j
	R = dj
	S = dk
	ao = d
	T = dl
	U = 0
V:
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto W
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if S == 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if U == 0 {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		V = P
		W = Q
		X = R
		Y = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = P
	W = Q
	X = R
	Y = T
e:
	dH = m.G1
	Fn5680(m, dH+23307, Y, dH+3791)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = fQ
	aE = 0
	aF = V
	aG = W
	aH = X
aY:
	if 1073741823 < bo {
		F = aE
		G = aF
		H = aG
		I = aH
		goto A
	}
	dI = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		F = aE
		G = aF
		H = aG
		I = aH
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = aE
	G = aF
	H = aG
	I = aH
A:
	if G == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if I == 0 {
		C = F
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dN {
		C = F
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO != 0 {
		C = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = F
	goto j
X:
	bn = 0
	V = bn
	W = bn
	X = bn
	Y = 2503
	goto e
aL:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aZ
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bE, ef)
	a = m.M
	if eg == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bF = Fn5683(m, aV)
	a = m.M
	if bF == 0 {
		goto X
	}
	l = bF
	goto N
Y:
	bm = 0
	O = bm
	P = du
	Q = dv
	R = dw
	S = bm
	ao = dx
	T = dy
	U = bm
	goto V
a:
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if z == 0 {
		V = w
		W = x
		X = y
		Y = A
		goto e
	}
	du = w
	dv = x
	dw = y
	dx = z
	dy = A
	goto Y
aa:
	if 1073741823 < aX {
		ax = au
		d = av
		aa = aw
		goto v
	}
	bO = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		ax = au
		d = av
		aa = aw
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = au
	d = av
	aa = aw
	goto v
aN:
	bK = 2503
	bL = 0
	at = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if at != 0 {
		goto a0
	}
	aW = 0
	r = l
	w = bL
	x = aW
	y = aW
	z = aW
	A = bK
	goto a
aO:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bJ = 0
	aX = bI
	au = bJ
	av = l
	aw = bJ
	goto aa
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(ej)+112))
	if bM == 0 {
		bN = 0
		r = l
		w = bL
		x = bN
		y = bN
		z = at
		A = bK
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = ek
	au = -1
	av = at
	aw = bM
	goto aa
D:
	O = bj
	P = h
	Q = i
	R = f
	S = N
	ao = d
	T = bk
	U = bl
	goto V
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto ac
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	dp = 2503
	bi = 0
	fM = Fn5898(m)
	a = m.M
	if fM == bi {
		goto a1
	}
	bj = 0
	bk = dp
	bl = bi
	goto D
b:
	r = b
	w = b
	x = j
	y = e
	z = d
	A = B
	goto a
m:
	dh = 0
	di = dh
	dj = e
	dk = dh
	dl = aD
	goto aX
a2:
	r = df
	w = b
	x = j
	y = e
	z = d
	A = dg
	goto a
k:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto ad
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if bX <= 1073741823 {
		goto a3
	}
	F = k
	G = h
	H = i
	I = f
	goto A
aP:
	bT = m.T0[aa].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bT != 0 {
		g = bT
		D = n
		goto aR
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto k
	}
	eo = m.G25
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn5704(m, bU, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	du = h
	dv = i
	dw = f
	dx = d
	dy = 2503
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
	a2 = a1
	goto P
aQ:
	if bP <= n {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		a2 = a0
		goto P
	}
	a1 = a0
	bS = bR
	goto O
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a3:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	bo = bY
	aE = k
	aF = h
	aG = i
	aH = f
	goto aY
T:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	j = ck
	b = cl
	goto l
aT:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto a5
	}
	r = g
	w = h
	x = i
	y = f
	z = d
	A = 2503
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
	ac = a5
	ad = cb
	goto S
a6:
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b9 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b9 + 1
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= ca {
		ac = a4
		ad = az
		goto S
	}
	a5 = a4
	cb = az
	cc = ca
	goto R
Q:
	if ab < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	eu = m.G1
	ev = m.G9
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+124482, c)
	a = m.M
	r = g
	w = h
	x = i
	y = f
	z = d
	A = 2503
	goto a
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 == 2 {
		goto a6
	}
	ab = b5
	goto Q
a8:
	b6 = 2503
	if ab < 0 {
		r = g
		w = h
		x = i
		y = f
		z = d
		A = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	b7 = m.G1
	if ab == 1 {
		goto a9
	}
	b8 = 27538
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 + b8
	ey = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, b7+52812, c+16)
	a = m.M
	r = g
	w = h
	x = i
	y = f
	z = d
	A = b6
	goto a
a9:
	b8 = 124857
	goto ba
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eB)+112))
	N = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if N == 0 {
		dm = 0
		goto ab
	}
	ae = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ae == 0 {
		dm = 1
		goto ab
	}
	eC = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eD = Fn5901(m, eC, 2)
	a = m.M
	if !(0 <= eD) {
		bj = ae
		bk = 2503
		bl = o
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		j = ae
		b = N
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		j = ae
		b = N
		goto l
	}
	cj = o
	ck = ae
	cl = N
	goto T
U:
	eI = m.Env.PyObject_GetAttr(m, L, b)
	a = m.M
	e = eI
	goto aV
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
bb:
	if f == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if e == j {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		aA = a7
		goto bc
	}
	cx = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	aA = cx
bc:
	eJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[98])))
	eK = m.G5
	if af != eK {
		goto bd
	}
	eL = m.G5
	if b != eL {
		goto n
	}
	ai = aA
F:
	if 1073741823 < ai {
		goto G
	}
	cH = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	e8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[99])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cJ == 0 {
		goto be
	}
	fa = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, aU, cI)
	a = m.M
	p = fa
bf:
	cK = 2510
	if p == 0 {
		aD = cK
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
bg:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cM
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	aj = m.Env.PyObject_VectorcallMethod(m, fd, c+104, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto H
	}
	bc = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		cP = bc
		goto bh
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO
bh:
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if aj == 0 {
		aD = cK
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	fe = m.G5
	if aj == fe {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		aB = bd
		goto bj
	}
	cT = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	aB = cT
bj:
	ff = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[100])))
	fg = m.G5
	if ak != fg {
		goto bk
	}
	fh = m.G5
	if b != fh {
		goto o
	}
	an = aB
I:
	if 1073741823 < an {
		goto J
	}
	c3 = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
J:
	fE = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[101])))
	fF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if c5 == 0 {
		goto bl
	}
	fG = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, L, c4)
	a = m.M
	E = fG
bm:
	if E != 0 {
		goto bn
	}
	aD = 2515
	goto m
ah:
	if cB != 0 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = eV
	goto F
n:
	cy = 2509
	s = m.Env.PyObject_RichCompare(m, b, af, int32(3))
	a = m.M
	if s == 0 {
		B = cy
		goto b
	}
	eQ = m.G18
	if s == eQ {
		goto ai
	}
	eR = m.G17
	if s == eR {
		goto ai
	}
	eS = m.G5
	if s != eS {
		goto bp
	}
ai:
	eT = m.G18
	a9 = base.B2i32(s == eT)
bq:
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	if a9 < 0 {
		B = cy
		goto b
	}
	cB = a9
	goto ah
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eM = m.G10
	if a8 == eM {
		goto n
	}
	eN = m.G26
	if a8 != eN {
		goto br
	}
	if b == af {
		ai = aA
		goto F
	}
	goto n
br:
	eO = m.G27
	if a8 != eO {
		goto n
	}
	if b == af {
		ai = aA
		goto F
	}
	eP = m.Env.PyUnicode_Equal(m, b, af)
	a = m.M
	cB = base.B2i32(eP == 0)
	goto ah
bp:
	eU = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a9 = eU
	goto bq
bo:
	eW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	eX = m.G5
	if ag != eX {
		goto bs
	}
	eY = m.G5
	if b != eY {
		goto p
	}
	ah = 0
q:
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if ah != 0 {
		goto bi
	}
	goto G
bt:
	e7 = m.Env.PyUnicode_Equal(m, b, ag)
	a = m.M
	ah = base.B2i32(e7 == 0)
	goto q
p:
	cC = 2509
	t = m.Env.PyObject_RichCompare(m, b, ag, int32(3))
	a = m.M
	if t == 0 {
		B = cC
		goto b
	}
	e2 = m.G18
	if t == e2 {
		goto al
	}
	e3 = m.G17
	if t == e3 {
		goto al
	}
	e4 = m.G5
	if t != e4 {
		goto bu
	}
al:
	e5 = m.G18
	bb = base.B2i32(t == e5)
bv:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto am
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	if bb < 0 {
		B = cC
		goto b
	}
	ah = bb
	goto q
bs:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eZ = m.G10
	if ba == eZ {
		goto p
	}
	e0 = m.G26
	if ba != e0 {
		goto bw
	}
	if b != ag {
		goto p
	}
	ah = 0
	goto q
bw:
	e1 = m.G27
	if ba != e1 {
		goto p
	}
	if b != ag {
		goto bt
	}
	ah = 0
	goto q
bu:
	e6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bb = e6
	goto bv
be:
	fb = m.Env.PyObject_GetAttr(m, aU, cI)
	a = m.M
	p = fb
	goto bf
an:
	goto a2
ao:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto bx
	}
	aD = 2518
	goto m
ap:
	if cX != 0 {
		goto by
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	an = fr
	goto I
o:
	cU = 2514
	u = m.Env.PyObject_RichCompare(m, b, ak, int32(3))
	a = m.M
	if u == 0 {
		B = cU
		goto b
	}
	fm = m.G18
	if u == fm {
		goto aq
	}
	fn = m.G17
	if u == fn {
		goto aq
	}
	fo = m.G5
	if u != fo {
		goto bz
	}
aq:
	fp = m.G18
	bf = base.B2i32(u == fp)
bA:
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto ar
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if bf < 0 {
		B = cU
		goto b
	}
	cX = bf
	goto ap
bk:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = m.G10
	if be == fi {
		goto o
	}
	fj = m.G26
	if be != fj {
		goto bB
	}
	if b == ak {
		an = aB
		goto I
	}
	goto o
bB:
	fk = m.G27
	if be != fk {
		goto o
	}
	if b == ak {
		an = aB
		goto I
	}
	fl = m.Env.PyUnicode_Equal(m, b, ak)
	a = m.M
	cX = base.B2i32(fl == 0)
	goto ap
bz:
	fq = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bf = fq
	goto bA
by:
	fs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[103])))
	ft = m.G5
	if al != ft {
		goto bC
	}
	fu = m.G5
	if b != fu {
		goto r
	}
	am = 0
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c1 {
		goto as
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	if c2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
as:
	if am != 0 {
		goto ao
	}
	goto J
bD:
	fD = m.Env.PyUnicode_Equal(m, b, al)
	a = m.M
	am = base.B2i32(fD == 0)
	goto s
r:
	cY = 2514
	v = m.Env.PyObject_RichCompare(m, b, al, int32(3))
	a = m.M
	if v == 0 {
		B = cY
		goto b
	}
	fy = m.G18
	if v == fy {
		goto at
	}
	fz = m.G17
	if v == fz {
		goto at
	}
	fA = m.G5
	if v != fA {
		goto bE
	}
at:
	fB = m.G18
	bh = base.B2i32(v == fB)
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	if bh < 0 {
		B = cY
		goto b
	}
	am = bh
	goto s
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = m.G10
	if bg == fv {
		goto r
	}
	fw = m.G26
	if bg != fw {
		goto bG
	}
	if b != al {
		goto r
	}
	am = 0
	goto s
bG:
	fx = m.G27
	if bg != fx {
		goto r
	}
	if b != al {
		goto bD
	}
	am = 0
	goto s
bE:
	fC = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bh = fC
	goto bF
bl:
	fH = m.Env.PyObject_GetAttr(m, L, c4)
	a = m.M
	E = fH
	goto bm
bn:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[104])))
	c6 = m.Env.PySequence_Contains(m, E, fJ)
	a = m.M
	if !(0 <= c6) {
		df = E
		dg = 2515
		goto an
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto av
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	if c6 != 0 {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	goto ao
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e
	db = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if db <= aC {
		goto aw
	}
	if aC <= db>>1 {
		goto aw
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dc {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dc + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC + 1
	fK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(fK+aC<<2))) = q
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		h = b
		i = j
		f = e
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = b
	i = j
	f = e
	n = D
	goto c
aw:
	fL = m.Env.PyList_Append(m, k, q)
	a = m.M
	if fL != -1 {
		goto bK
	}
	df = q
	dg = 2518
	goto an
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dm
	dq = m.G1
	if N != 0 {
		goto bL
	}
	dr = 27538
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq + dr
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, dq+52812, c+32)
	a = m.M
	bj = 0
	bk = dp
	bl = bi
	goto D
bL:
	dr = 124857
	goto bM
}
func Fn6137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, aO, dJ, am, bj, aP, bk, aQ, bl, aR, bm, aS, bn, dK, dL int32
	var aT, bo, aU, bp, aV, bq, aW, br, an, dM, dN, dO, dP, dQ, bs, bt int32
	var aX, bu, aY, dR, bv, bw, aZ, B, C, dS, dT, dU, dV, bx, by, dW int32
	var f, s, bz, bA, bB, bC, bD, dX, dY, dZ, d0, e, ao, bE, d1, d2 int32
	var bF, d3, d4, d5, g, bG, bH, bI, d6, S, d7, d8, a0, d9, ea, eb int32
	var bJ, l, bK, ec, ed, ee, ef, eg, a1, bL, bM, bN, eh, T, bO, bP int32
	var bQ, bR, bS, bT, j, bU, bV, c, k, bW, ei, ej, bX, ek, el, em int32
	var h, en, U, eo, ep, a2, eq, er, es, bY, n, et, eu, ev, ew, ex int32
	var a3, bZ, b0, ey, V, b1, b2, b3, ez, a4, eA, W, b4, b5, eB, eC int32
	var eD, b6, o, eE, eF, a5, a6, b7, b8, b9, ca, cb, D, X, cc, i int32
	var cd, ce, cf, cg, eG, Y, eH, eI, a7, eJ, eK, eL, ch, p, eM, eN int32
	var eO, eP, eQ, a8, ci, cj, eR, Z, ck, cl, cm, eS, eT, cn, eU, eV int32
	var eW, d, co, cp, cq, cr, cs, eX, eY, eZ, e0, e1, e2, e3, ct, cu int32
	var e4, cv, ap, e5, e6, e7, cw, cx, cy, aa, e8, e9, q, a9, fa, cz int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aq, fm, cA, cB, cC int32
	var cD, fn, fo, fp, fq, E, cE, cF, fr, fs, ft, fu, fv, fw, fx, cG int32
	var cH, fy, cI, ar, fz, fA, fB, cJ, cK, ab, ac, F, G, H, I, J int32
	var cL, cM, fC, fD, K, ba, cN, cO, cP, fE, fF, cQ, ad, ae, cR, cS int32
	var bb, bc, cT, cU, t, L, as, at, cV, fG, af, cW, fH, cX, ag, cY int32
	var cZ, bd, c0, c1, c2, c3, c4, N, c5, c6, au, ah, ai, aj, c7, c8 int32
	var c9, da, u, v, av, aw, ax, ay, az, x, db, dc, dd, de, df, O int32
	var P, Q, r, R, aA, dg, dh, di, dj, dk, be, aB, bf, bg, fI, aC int32
	var bh, bi, aD, aE, dl, y, z, A, dm, dn, do, dp, w, aF, dq, dr int32
	var aG, ds, dt, aH, du, dv, aI, dw, dx, ak, aJ, fJ, fK, fL, aK, dy int32
	var dz, aL, dA, dB, aM, dC, dD, aN, dE, dF, dG, al int32
	var dH, fM, fN int64
	_, _ = dO, fL
	dI = m.G0
	b = dI - 128
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	aO = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	fM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto H
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 47659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27538
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+124398, b)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	dG = m.G1
	Fn5680(m, dG+47610, 2987, dG+3791)
	a = m.M
	al = 0
h:
	m.G0 = b + 128
	return al
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dz
	if dz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 47659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 27538
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aJ+124398, b+32)
	a = m.M
	goto f
az:
	ak = C + 2
	goto c
aA:
	ak = C + 3
	goto c
i:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == bz {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto L
	}
	dX = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, s, f)
	a = m.M
	e = dX
M:
	ao = 0
	if e != 0 {
		goto aB
	}
	bG = 0
	bH = 2988
aC:
	bI = 0
	O = bG
	P = bI
	Q = bH
	r = ao
	R = bI
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dk = m.G1
	Fn5680(m, dk+47610, Q, dk+3791)
	a = m.M
	be = 0
	aB = O
	bf = P
	bg = R
aD:
	if aB == 0 {
		y = be
		z = bf
		A = bg
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = be
	bh = aB
	bi = fI
	aD = bf
	aE = bg
aE:
	if 1073741823 < bi {
		y = aC
		z = aD
		A = aE
		goto z
	}
	dl = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dl
	if dl != 0 {
		y = aC
		z = aD
		A = aE
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	y = aC
	z = aD
	A = aE
z:
	if A == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if z == 0 {
		w = y
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		w = y
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		w = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = y
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		al = w
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		al = w
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		al = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = w
	goto h
N:
	bs = 0
	bt = (bs - l2) & 3
	if bt == bs {
		aZ = l2
		goto aF
	}
	aX = b + 96 + l2<<2
	bu = bt
	aY = l2
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dR == 0 {
		ak = aY
		goto c
	}
	bv = aY + 1
	bw = bu + -1
	if bw != 0 {
		aX = aX + 4
		bu = bw
		aY = bv
		goto aG
	}
	aZ = bv
aF:
	if uint32(l2+-1) < 3 {
		goto i
	}
	B = b + 96 + aZ<<2
	C = aZ
aH:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		ak = C
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dT != 0 {
		goto aI
	}
	ak = C + 1
	goto c
aw:
	dP = m.G1
	dQ = Fn5882(m, l3, bj, b+64, b+96, l2, am, dP+47659)
	a = m.M
	if dQ < 0 {
		goto f
	}
	goto N
H:
	if l2 != 4 {
		goto ay
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto i
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	dK = m.G1
	dL = Fn5882(m, l3, bj, b+64, b+96, l2, am, dK+47659)
	a = m.M
	if dL < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto N
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto I
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	goto J
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	goto K
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dU == 0 {
		goto az
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dV == 0 {
		goto aA
	}
	bx = 4
	by = C + bx
	if by != bx {
		B = B + 16
		C = by
		goto aH
	}
	goto i
L:
	if bB == 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if dY != 0 {
		dZ = Fn5684(m, s, f)
		a = m.M
		e = dZ
		goto M
	}
aR:
	d0 = Fn5685(m, s, f)
	a = m.M
	e = d0
	goto M
aS:
	d6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[108])))
	d7 = m.G5
	if S != d7 {
		goto aT
	}
	d8 = m.G5
	if g != d8 {
		goto k
	}
	T = 0
l:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if T == 0 {
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ <= 1073741823 {
		goto aV
	}
	w = e
	goto j
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = m.G16
	d2 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[109])))
	if bE == d1 {
		goto aW
	}
	d3 = m.G35
	if bE != d3 {
		goto aX
	}
aW:
	d4 = Fn5666(m, e, bF)
	a = m.M
	g = d4
aY:
	if g != 0 {
		goto aS
	}
	bG = e
	bH = 2989
	goto aC
aX:
	d5 = m.Env.PyObject_GetItem(m, e, bF)
	a = m.M
	g = d5
	goto aY
m:
	O = c
	P = k
	Q = 2995
	r = 0
	R = j
	goto d
P:
	O = de
	P = k
	Q = df
	r = 0
	R = j
	goto d
Q:
	de = c
	df = dd
	goto P
R:
	O = db
	P = d
	Q = dc
	r = 0
	R = j
	goto d
b:
	db = c
	dc = x
	goto R
S:
	x = 3004
	goto b
n:
	O = av
	P = aw
	Q = ax
	r = ay
	R = az
	goto d
a:
	av = c
	aw = d
	ax = u
	ay = v
	az = j
	goto n
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	if ah == 0 {
		u = ai
		v = aj
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		u = ai
		v = aj
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		u = ai
		v = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ai
	v = aj
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	af = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af == 0 {
		goto aZ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		cX = af
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cW + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = fH
a0:
	ag = m.Env.PyObject_Vectorcall(m, t, at, as, cX)
	a = m.M
	Fn5630(m, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if ag == 0 {
		u = aa
		v = c2
		goto a
	}
	N = 0
	Fn5715(m, ag, N, N, N)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		u = aa
		v = N
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		u = aa
		v = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = aa
	v = N
	goto a
a1:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS + 1
a3:
	bb = 2
	bc = b + 64
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = ad
	L = ae
	as = bb
	at = bc
	goto o
Y:
	cQ = 0
	au = q
	ah = cQ
	ai = 3007
	aj = cQ
	goto T
Z:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[112])))
	K = Fn6004(m, b+124, fD)
	a = m.M
	if K == 0 {
		goto Y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cN {
		goto aa
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO
	if cO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fF = m.G12
	if fE == fF {
		goto a1
	}
	t = q
	L = cP
	as = -2147483647
	at = bV
	goto o
ab:
	dd = 3011
	goto Q
p:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	av = G
	aw = H
	ax = I
	ay = ao
	az = J
	goto n
a4:
	eh = m.Env.PyUnicode_Equal(m, g, S)
	a = m.M
	T = base.B2i32(eh == 0)
	goto l
k:
	bJ = 2989
	l = m.Env.PyObject_RichCompare(m, g, S, int32(3))
	a = m.M
	if l != 0 {
		goto a5
	}
	bK = 0
	F = g
	G = e
	H = bK
	I = bJ
	J = bK
	goto p
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = m.G10
	if a0 == d9 {
		goto k
	}
	ea = m.G26
	if a0 != ea {
		goto a6
	}
	if g != S {
		goto k
	}
	T = 0
	goto l
a6:
	eb = m.G27
	if a0 != eb {
		goto k
	}
	if g != S {
		goto a4
	}
	T = 0
	goto l
a5:
	ec = m.G18
	if l == ec {
		goto ac
	}
	ed = m.G17
	if l == ed {
		goto ac
	}
	ee = m.G5
	if l != ee {
		goto a7
	}
ac:
	ef = m.G18
	a1 = base.B2i32(l == ef)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	bN = 0
	if bN <= a1 {
		T = a1
		goto l
	}
	F = g
	G = e
	H = 0
	I = bJ
	J = bN
	goto p
a7:
	eg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a1 = eg
	goto a8
aU:
	bT = 0
	j = m.Env.PySet_New(m, bT)
	a = m.M
	if j != 0 {
		goto a9
	}
	bU = 0
	O = e
	P = bU
	Q = 2994
	r = bU
	R = bT
	goto d
aV:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	bS = 0
	aC = e
	bh = e
	bi = bR
	aD = bS
	aE = bS
	goto aE
a9:
	bV = b + 68
	c = e
	k = 0
E:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = m.G16
	ej = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[109])))
	if bW == ei {
		goto ba
	}
	ek = m.G35
	if bW != ek {
		goto bb
	}
ba:
	el = Fn5666(m, c, bX)
	a = m.M
	h = el
bc:
	if h == 0 {
		goto m
	}
	en = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[108])))
	eo = m.G5
	if U != eo {
		goto bd
	}
	ep = m.G5
	if h != ep {
		goto q
	}
	V = 1
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if V == 0 {
		goto af
	}
	b3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[83])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[113])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if W == 0 {
		goto be
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		o = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	o = W
ag:
	eE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eF = m.G12
	if eE == eF {
		goto bf
	}
	cb = -2147483647
	D = 0
	X = o
	cc = bV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	i = Fn5667(m, X, cc, cb)
	a = m.M
	if D == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto ah
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	if i == 0 {
		goto m
	}
	eG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[114])))
	eH = m.G5
	if Y != eH {
		goto bh
	}
	eI = m.G5
	if i != eI {
		goto s
	}
	Z = 1
t:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	if Z == 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = m.G16
	eT = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[115])))
	if cm == eS {
		goto bi
	}
	eU = m.G35
	if cm != eU {
		goto bj
	}
bi:
	eV = Fn5666(m, c, cn)
	a = m.M
	d = eV
bk:
	if d != 0 {
		goto bl
	}
	dd = 2996
	goto Q
e:
	F = ab
	G = c
	H = k
	I = ac
	J = j
	goto p
bm:
	ab = ar
	ac = 3011
	goto e
aj:
	be = cJ
	aB = c
	bf = cK
	bg = j
	goto aD
bn:
	fr = m.G5
	if c != fr {
		goto bo
	}
	fs = m.G1
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetString(m, fu, fs+62359)
	a = m.M
	fv = m.G5
	de = fv
	df = 3011
	goto P
bb:
	em = m.Env.PyObject_GetItem(m, c, bX)
	a = m.M
	h = em
	goto bc
bp:
	ey = m.Env.PyUnicode_Equal(m, h, U)
	a = m.M
	V = base.B2i32(ey != 0)
	goto r
q:
	bY = 2995
	n = m.Env.PyObject_RichCompare(m, h, U, int32(2))
	a = m.M
	if n == 0 {
		ab = h
		ac = bY
		goto e
	}
	et = m.G18
	if n == et {
		goto ak
	}
	eu = m.G17
	if n == eu {
		goto ak
	}
	ev = m.G5
	if n != ev {
		goto bq
	}
ak:
	ew = m.G18
	a3 = base.B2i32(n == ew)
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto al
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if 0 <= a3 {
		V = a3
		goto r
	}
	ab = h
	ac = bY
	goto e
bd:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G10
	if a2 == eq {
		goto q
	}
	er = m.G26
	if a2 != er {
		goto bs
	}
	if h != U {
		goto q
	}
	V = 1
	goto r
bs:
	es = m.G27
	if a2 != es {
		goto q
	}
	if h != U {
		goto bp
	}
	V = 1
	goto r
bq:
	ex = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	a3 = ex
	goto br
af:
	goto bn
be:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bt
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b5, eC)
	a = m.M
	if eD == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	b6 = Fn5683(m, a4)
	a = m.M
	if b6 == 0 {
		goto m
	}
	o = b6
	goto ag
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b7 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b7 + 1
bu:
	b8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cb = 2
	D = a6
	X = a5
	cc = b + 64
	goto bg
bw:
	eR = m.Env.PyUnicode_Equal(m, i, Y)
	a = m.M
	Z = base.B2i32(eR != 0)
	goto t
s:
	ch = 2995
	p = m.Env.PyObject_RichCompare(m, i, Y, int32(2))
	a = m.M
	if p == 0 {
		ab = i
		ac = ch
		goto e
	}
	eM = m.G18
	if p == eM {
		goto an
	}
	eN = m.G17
	if p == eN {
		goto an
	}
	eO = m.G5
	if p != eO {
		goto bx
	}
an:
	eP = m.G18
	a8 = base.B2i32(p == eP)
by:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ao
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if 0 <= a8 {
		Z = a8
		goto t
	}
	ab = i
	ac = ch
	goto e
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eJ = m.G10
	if a7 == eJ {
		goto s
	}
	eK = m.G26
	if a7 != eK {
		goto bz
	}
	if i != Y {
		goto s
	}
	Z = 1
	goto t
bz:
	eL = m.G27
	if a7 != eL {
		goto s
	}
	if i != Y {
		goto bw
	}
	Z = 1
	goto t
bx:
	eQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a8 = eQ
	goto by
bj:
	eW = m.Env.PyObject_GetItem(m, c, cn)
	a = m.M
	d = eW
	goto bk
bl:
	if k == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cq = 2997
	cr = m.Env.PySequence_Contains(m, dW, d)
	a = m.M
	if cr < 0 {
		x = cq
		goto b
	}
	if cr != 1 {
		goto ap
	}
	cs = Fn6078(m, d, f)
	a = m.M
	if cs < 0 {
		x = cq
		goto b
	}
	if cs == 0 {
		goto ap
	}
	eX = m.G5
	if c != eX {
		goto bA
	}
	eY = m.G1
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+62359)
	a = m.M
	e1 = m.G5
	db = e1
	dc = 3004
	goto R
ap:
	cw = m.Env.PySet_Contains(m, j, d)
	a = m.M
	if -1 < cw {
		cy = cw
		goto aq
	}
	cx = Fn6138(m, j, d)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto aq
	}
	x = 3005
	goto b
bA:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G16
	if e2 != e3 {
		goto bB
	}
	ct = m.Env.PyDict_Copy(m, c)
	a = m.M
	if ct != 0 {
		ap = ct
		goto ar
	}
	goto S
ar:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[116])))
	e7 = m.Env.PyDict_SetItem(m, ap, e6, f)
	a = m.M
	if e7 < 0 {
		goto bC
	}
	cJ = ap
	cK = d
	goto aj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	e4 = m.G16
	cv = Fn5667(m, e4, b+68, -2147483647)
	a = m.M
	if cv == cu {
		goto S
	}
	ap = cv
	goto ar
bC:
	F = ap
	G = c
	H = d
	I = 3004
	J = j
	goto p
aq:
	if cy != 1 {
		goto bD
	}
	aa = 3006
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[117])))
	q = Fn5661(m, e9)
	a = m.M
	if q == 0 {
		x = aa
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G27
	if a9 != fa {
		goto bE
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	goto Z
bD:
	fm = m.Env.PySet_Add(m, j, d)
	a = m.M
	if fm != -1 {
		goto bG
	}
	x = 3009
	goto b
bE:
	fb = m.G26
	if a9 != fb {
		goto bH
	}
	fc = m.G26
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aq = fe
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	if aq != 0 {
		goto Z
	}
	goto Y
bH:
	ff = m.G10
	if a9 == ff {
		fg = m.G10
		fh = *(*int32)(unsafe.Add(a, uint32(fg)+44))
		fi = m.T0[fh].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aq = fi
		goto as
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[89])))
	fl = m.Env.PyObject_Format(m, f, fk)
	a = m.M
	aq = fl
	goto as
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+56))
	if cC == 0 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto at
	}
	fn = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	E = fn
au:
	if E != 0 {
		goto bI
	}
	x = 3010
	goto b
at:
	if cB == 0 {
		goto bJ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if fo != 0 {
		fp = Fn5684(m, s, d)
		a = m.M
		E = fp
		goto au
	}
bJ:
	fq = Fn5685(m, s, d)
	a = m.M
	E = fq
	goto au
bI:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		c = E
		k = d
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		c = E
		k = d
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = E
	k = d
	goto E
bo:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G16
	if fw != fx {
		goto bK
	}
	cG = m.Env.PyDict_Copy(m, c)
	a = m.M
	if cG != 0 {
		ar = cG
		goto av
	}
	goto ab
av:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[116])))
	fB = m.Env.PyDict_SetItem(m, ar, fA, f)
	a = m.M
	if fB <= -1 {
		goto bm
	}
	cJ = ar
	cK = k
	goto aj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	fy = m.G16
	cI = Fn5667(m, fy, b+68, -2147483647)
	a = m.M
	if cI == cH {
		goto ab
	}
	ar = cI
	goto av
aZ:
	au = t
	ah = L
	ai = 3006
	aj = K
	goto T
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dS, b, a7, dT, ay, az, a8, aA, a9, dU, dV, ba, dW, bb, dX, bc int32
	var aB, dY, aj, dZ, d0, d1, ak, bd, be, al, bf, aC, aD, bg, d2, bh int32
	var d3, bi, j, bj, bk, f, bl, B, d4, bm, bn, bo, d5, d6, d7, am int32
	var bp, bq, br, d8, bs, an, bt, d9, ea, bu, ao, eb, ec, bv, bw, bx int32
	var by, c, ed, ee, bz, ef, bA, eg, eh, l, ei, bB, ej, bC, bD, ek int32
	var el, bE, bF, bG, em, en, eo, ep, bH, bI, d, bJ, bK, bL, eq, ap int32
	var er, es, et, bM, eu, bN, bO, ev, ew, ex, ey, bP, bQ, ez, bR, bS int32
	var eA, bT, eB, bU, eC, bV, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var aE, eN, bW, eO, bX, bY, bZ, eP, b0, b1, eQ, eR, b2, eS, b3, b4 int32
	var eT, eU, b5, eV, b6, b7, eW, eX, b8, b9, eY, ca, eZ, cb, e0, cc int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, n, aF, N, fb, aG, aH int32
	var aq, cd, v, ce, cf, e, k, cg, fc, fd, ch, ci, cj, ck, cl, ar int32
	var fe, cm, aI, g, as, cn, r, h, ff, fg, co, fh, aJ, cp, aK, cq int32
	var aL, cr, aM, cs, ct, fi, fj, fk, cu, cv, cw, cx, cy, at, cz, fl int32
	var fm, cA, aN, cB, cC, cD, fn, aO, fo, O, cE, cF, fp, fq, fr, cG int32
	var s, fs, ft, aP, aQ, cH, cI, cJ, cK, cL, P, C, cM, Q, cN, cO int32
	var cP, cQ, cR, fu, aR, fv, R, cS, cT, fw, fx, fy, cU, o, cV, fz int32
	var aS, fA, S, cW, cX, fB, fC, fD, cY, i, T, cZ, p, fE, c0, fF int32
	var fG, aT, c1, fH, fI, fJ, fK, aU, c2, U, c3, c4, c5, c6, fL, fM int32
	var aV, aW, c7, c8, c9, da, D, db, V, dc, dd, de, df, dg, dh, di int32
	var dj, aX, E, F, G, H, au, q, dk, dl, fN, dm, fO, dn, fP, fQ int32
	var w, fR, do, dp, W, X, aY, dq, dr, Y, Z, aa, x, y, z, A int32
	var t, ds, dt, I, av, aZ, a0, a1, a2, ab, a3, a4, du, dv, dw, ac int32
	var ad, dx, dy, ae, dz, dA, dB, dC, dD, dE, J, K, L, dF, af, ag int32
	var ah, dG, dH, dI, dJ, dK, dL, u, aw, dM, dN, ax, dO, dP, ai int32
	var fS int64
	var fT, fU, dQ, a5, fV, dR, a6, fW float64
	_, _, _, _, _ = d1, d4, d7, eL, e9
	dS = m.G0
	b = dS - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dT
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	if l3 == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto p
	}
	if ay == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47900
	d4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	bm = B + 6718
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	if l2 < 1 {
		goto ay
	}
	bn = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if l2 < 1 {
		goto aA
	}
	bo = B + 27538
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, B+124398, b)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	br = m.G1
	Fn6727(m, br+47864, 113, br+2011)
	a = m.M
	ai = 0
h:
	m.G0 = b + 112
	return ai
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax == 0 {
		ai = u
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		ai = u
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dP
	if dP != 0 {
		ai = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ai = u
	goto h
aC:
	d8 = m.G5
	if j == d8 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs <= an {
		goto O
	}
	if an <= bs>>1 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bt + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d9+an<<2))) = j
N:
	bu = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[120])))
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121])))
	ec = m.Env.PyObject_GetOptionalAttr(m, bj, eb, b+96)
	a = m.M
	if ec != 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		c = ao
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
	c = ao
P:
	ed = m.G5
	if j != ed {
		goto aF
	}
	e = c
s:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aG
	}
	J = 0
	K = e
	L = 142
d:
	dF = m.G1
	Fn6727(m, dF+47864, L, dF+2011)
	a = m.M
	af = J
	ag = K
	ah = 0
aH:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if ag == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		u = ah
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dK {
		u = ah
		goto c
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dL
	if dL != 0 {
		u = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = ah
	goto c
i:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	f = m.Env.PyList_New(m, bk)
	a = m.M
	if f != 0 {
		goto aC
	}
	bl = m.G1
	Fn6727(m, bl+47864, 126, bl+2011)
	a = m.M
	u = bk
	goto c
K:
	switch l2 + -1 {
	case 0:
		aC = 0
		goto R
	case 1:
		goto aI
	default:
		goto av
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
L:
	dU = m.G1
	dV = Fn6809(m, l3, l1+l2<<2, b+96, b+88, l2, ay, dU+47900)
	a = m.M
	if dV < 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba != 0 {
		aB = ba
		goto aJ
	}
	dW = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bb {
		goto aK
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bb + 1
aK:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	aB = bc
aJ:
	if l2 != 0 {
		j = aB
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dY != 0 {
		j = aB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 47900
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 124857
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aj+124398, b+64)
	a = m.M
	goto p
M:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	goto L
au:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	goto M
R:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aC != 0 {
		j = aC
		goto i
	}
	d2 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bh {
		goto aO
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bh + 1
aO:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	j = bi
	goto i
aI:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	aC = al
	goto R
aw:
	bm = B + 7192
	goto ax
ay:
	bn = 1
	goto az
aA:
	bo = B + 124857
	goto aB
S:
	J = 0
	K = bx
	L = by
	goto d
O:
	ea = m.Env.PyList_Append(m, f, j)
	a = m.M
	if ea != -1 {
		goto N
	}
	bx = 0
	by = 128
	goto S
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw != 0 {
		c = bw
		goto P
	}
	bx = 0
	by = 135
	goto S
T:
	if ac == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if ad == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	J = dy
	K = dw
	L = dx
	goto d
x:
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	dw = a0
	ac = a1
	ad = a2
	dx = a3
	dy = aZ
	ae = a4
	goto T
e:
	av = 0
	aZ = av
	a0 = c
	a1 = av
	a2 = av
	ab = d
	a3 = 140
	a4 = av
	goto x
b:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	I = 0
	if z != 0 {
		aZ = I
		a0 = x
		a1 = y
		a2 = I
		ab = z
		a3 = A
		a4 = I
		goto x
	}
	dw = x
	ac = y
	ad = I
	dx = A
	dy = I
	ae = I
	goto T
aF:
	ee = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[122])))
	ef = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bA == 0 {
		goto aQ
	}
	eg = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	l = eg
aR:
	if l != 0 {
		goto aS
	}
	J = 0
	K = c
	L = 140
	goto d
aQ:
	eh = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	l = eh
	goto aR
aS:
	ei = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[123])))
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+64))
	if bC == 0 {
		goto aT
	}
	bD = 140
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+12755)
	a = m.M
	if el == 0 {
		goto aU
	}
	bE = 0
	x = c
	y = bE
	z = bE
	A = bD
	t = l
	goto b
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto X
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = m.G10
	if bL != eq {
		goto aV
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G10
	if ap != er {
		goto aW
	}
	fT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	es = m.Env.PyFloat_FromDouble(m, base.F64_add(fT, fU))
	a = m.M
	n = es
a:
	if n == 0 {
		goto e
	}
	N = n
j:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = fb
	aq = N
aX:
	if 1073741823 < aH {
		v = aq
		goto k
	}
	cd = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		v = aq
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = aq
k:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		e = v
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		e = v
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = v
	goto s
aT:
	bH = 0
	bI = m.Env.PyObject_Call(m, l, bB, bH)
	a = m.M
	if bI != 0 {
		d = bI
		goto W
	}
	x = c
	y = bH
	z = 0
	A = 140
	t = l
	goto b
aU:
	bF = 0
	bG = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, bF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		d = bG
		goto W
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto aY
	}
	en = m.G1
	eo = m.G20
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+51292)
	a = m.M
aY:
	x = c
	y = bF
	z = 0
	A = bD
	t = l
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = aG
	aq = d
	goto aX
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	N = c
	goto j
aV:
	eM = m.G26
	if bL != eM {
		goto aZ
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G26
	if aE != eN {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bW) {
		goto a1
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = eO * (1 - bW&3)
	if bX != 0 {
		goto a2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto a3
	}
	v = d
	goto k
aW:
	et = m.G26
	if ap != et {
		goto a4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bM) {
		goto a5
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = eu * (1 - bM&3)
	if bN != 0 {
		goto a6
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO < 1073741824 {
		aF = bO
		goto y
	}
	N = c
	goto j
a4:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if ex&1 == 0 {
		goto z
	}
	ey = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	if bP == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto z
	}
	ez = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	n = ez
	goto a
A:
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ew = m.Env.PyFloat_FromDouble(m, base.F64_add(a5, fV))
	a = m.M
	n = ew
	goto a
a6:
	a5 = base.F64_convert_i32_s(bN)
	goto A
a5:
	dQ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dQ, float64(-1)) != 0 {
		a5 = dQ
		goto A
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		a5 = float64(-1)
		goto A
	}
	goto e
z:
	bR = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if bR == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		goto l
	}
	eA = m.G33
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eA != bT {
		n = bT
		goto a
	}
	eB = m.G33
	bU = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bU {
		goto l
	}
	eC = m.G33
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = bV
	if bV != 0 {
		goto l
	}
	eD = m.G33
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eF
	eI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+124702, b+32)
	a = m.M
	goto e
aZ:
	fa = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	n = fa
	goto a
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if b8 == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 == 0 {
		goto m
	}
	eY = m.G33
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eY != ca {
		n = ca
		goto a
	}
	eZ = m.G33
	cb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < cb {
		goto m
	}
	e0 = m.G33
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cc
	if cc != 0 {
		goto m
	}
	e1 = m.G33
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	e6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+124702, b+48)
	a = m.M
	goto e
a0:
	eU = m.G10
	if aE != eU {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b5) {
		goto a7
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = eV * (1 - b5&3)
	if b6 != 0 {
		goto a8
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7 <= 1073741823 {
		goto a9
	}
	v = d
	goto k
Z:
	eS = m.G26
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	if b3 == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 0 {
		goto B
	}
	eT = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	n = eT
	goto a
a1:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eR&1 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 < 1073741824 {
		aF = b2
		goto y
	}
	N = c
	goto j
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bZ) {
		goto Z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eP * (1 - bZ&3)
	if b0 != 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b1 {
		N = c
		goto j
	}
	aF = b1
	goto y
a3:
	aG = bY + 1
	goto Y
ba:
	eQ = m.Env.PyLong_FromSsize_t(m, b0+bX)
	a = m.M
	n = eQ
	goto a
C:
	fW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(a6, fW))
	a = m.M
	n = eX
	goto a
a8:
	a6 = base.F64_convert_i32_s(b6)
	goto C
a7:
	dR = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dR, float64(-1)) != 0 {
		a6 = dR
		goto C
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto e
	}
	a6 = float64(-1)
	goto C
a9:
	aG = b7 + 1
	goto Y
aG:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = m.G14
	if cg == fc {
		goto bb
	}
	fd = m.G13
	if cg != fd {
		goto bc
	}
bb:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		aI = ch
		g = e
		as = ch
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
	cj = 0
	aI = cj
	g = e
	as = cj
aa:
	cn = b + 100
	r = aI
	h = 0
D:
	if as != 0 {
		goto bd
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G14
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ff != fg {
		goto be
	}
	if co <= r {
		goto n
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(fh+r<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cp < 1073741824 {
		aL = aJ
		cr = cp
		goto ab
	}
	aM = aJ
ac:
	au = r + 1
	q = aM
bf:
	if h == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	fN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[124])))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dn == 0 {
		goto bg
	}
	fP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, q, dm)
	a = m.M
	w = fP
bh:
	if w != 0 {
		goto bi
	}
	W = q
	X = 0
ad:
	aY = 142
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		Y = X
		Z = g
		aa = aY
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		Y = X
		Z = g
		aa = aY
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	Y = X
	Z = g
	aa = aY
o:
	x = e
	y = Y
	z = Z
	A = aa
	t = k
	goto b
bc:
	ck = 142
	cl = 0
	ar = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ar == 0 {
		x = e
		y = cl
		z = 0
		A = ck
		t = k
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if cm == 0 {
		Y = cl
		Z = ar
		aa = ck
		goto o
	}
	aI = -1
	g = ar
	as = cm
	goto aa
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	cD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[125])))
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[126])))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fn, aO, fo)
	a = m.M
	if O == 0 {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		s = O
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cE + 1
	s = O
ag:
	fs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ft = m.G12
	if fs == ft {
		goto bk
	}
	cL = -2147483647
	P = s
	C = 0
	cM = cn
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	Q = Fn6726(m, P, cM, cL)
	a = m.M
	if C == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	if Q == 0 {
		goto G
	}
	cR = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[125])))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
	fv = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aR, fv)
	a = m.M
	if R == 0 {
		goto bm
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		o = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	o = R
ai:
	cV = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[125])))
	aS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[128])))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fz, aS, fA)
	a = m.M
	if S == 0 {
		goto bn
	}
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		i = S
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cW + 1
	i = S
aj:
	T = 147
	cZ = 0
	p = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if p != 0 {
		goto bo
	}
	E = cZ
	F = i
	G = T
	H = 0
f:
	aZ = Q
	a0 = e
	a1 = E
	a2 = F
	ab = o
	a3 = G
	a4 = H
	goto x
bp:
	aN = 0
	if h == aN {
		goto bq
	}
	W = h
	X = aN
	goto ad
n:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto ak
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	if h == 0 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cy <= at {
		goto al
	}
	if at <= cy>>1 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + 1
	fl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fl+at<<2))) = k
	goto ae
bd:
	cs = m.T0[as].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cs != 0 {
		au = r
		q = cs
		goto bf
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto n
	}
	fi = m.G25
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn6750(m, ct, fj)
	a = m.M
	if fk == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ab:
	*(*int32)(unsafe.Add(a, uint32(aL))) = cr + 1
	aM = aL
	goto ac
be:
	if co <= r {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+16+r<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		aM = aK
		goto ac
	}
	aL = aK
	cr = cq
	goto ab
al:
	fm = m.Env.PyList_Append(m, f, k)
	a = m.M
	if fm != -1 {
		goto ae
	}
	cA = 0
	x = e
	y = cA
	z = cA
	A = 142
	t = k
	goto b
bq:
	Y = aN
	Z = g
	aa = 142
	goto o
G:
	J = 0
	K = e
	L = 145
	goto d
bj:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bs
	}
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cF, fq)
	a = m.M
	if fr == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cG = Fn6729(m, aO)
	a = m.M
	if cG == 0 {
		goto G
	}
	s = cG
	goto ag
bk:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cH {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cH + 1
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cI + 1
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto am
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	cL = 2
	P = aP
	C = aQ
	cM = b + 96
	goto bl
I:
	J = Q
	K = e
	L = 147
	goto d
bm:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bv
	}
	fw = m.G22
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cT, fx)
	a = m.M
	if fy == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cU = Fn6729(m, aR)
	a = m.M
	if cU == 0 {
		goto I
	}
	o = cU
	goto ai
an:
	aX = 0
	E = aX
	F = aX
	G = 147
	H = aX
	goto f
bn:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bw
	}
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cX, fC)
	a = m.M
	if fD == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cY = Fn6729(m, aS)
	a = m.M
	if cY == 0 {
		goto an
	}
	i = cY
	goto aj
bo:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fE)+64))
	if c0 == 0 {
		goto bx
	}
	fF = m.G1
	fG = m.Env.Py_EnterRecursiveCall(m, fF+12755)
	a = m.M
	if fG != 0 {
		E = cZ
		F = i
		G = T
		H = p
		goto f
	}
	aT = 0
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, i, p, aT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		U = c1
		goto ao
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		E = aT
		F = i
		G = T
		H = p
		goto f
	}
	fI = m.G1
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+51292)
	a = m.M
	E = aT
	F = i
	G = T
	H = p
	goto f
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ap
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fM = m.G12
	if fL == fM {
		goto by
	}
	D = 0
	db = -2147483646
	V = o
	dc = cn
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	dd = Fn6726(m, V, dc, db)
	a = m.M
	if D == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto as
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	if dd == 0 {
		goto I
	}
	af = Q
	ag = e
	ah = dd
	goto aH
bx:
	aU = 0
	c2 = m.Env.PyObject_Call(m, i, p, aU)
	a = m.M
	if c2 == aU {
		E = aU
		F = i
		G = T
		H = p
		goto f
	}
	U = c2
	goto ao
by:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c8 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8 + 1
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto at
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	D = aW
	db = 3
	V = aV
	dc = b + 96
	goto bz
bg:
	fQ = m.Env.PyObject_GetAttr(m, q, dm)
	a = m.M
	w = fQ
	goto bh
bi:
	fR = m.Env.PyDict_SetItem(m, k, w, q)
	a = m.M
	if fR != 0 {
		W = q
		X = w
		goto ad
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		r = au
		h = q
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		r = au
		h = q
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = au
	h = q
	goto D
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dM, b, bb, ag, bc, aC, bd, aD, be, aE, bf, dN, dO, aF, bg int32
	var aG, bh, aH, bi, ah, dP, dQ, dR, dS, dT, bj, bk, aI, aJ, dU, aK int32
	var aL, H, I, dV, dW, dX, dY, bl, d, e, bm, r, bn, dZ, d0, bo int32
	var d1, d2, d3, i, d4, O, d5, d6, aM, d7, d8, d9, bp, v, ea, eb int32
	var ec, ed, ee, aN, bq, br, bs, ef, P, bt, bu, bv, bw, eg, eh, bx int32
	var by, bz, bA, ei, bB, ej, bC, ek, el, j, em, Q, en, eo, aO, ep int32
	var eq, er, bD, w, es, et, eu, ev, ew, aP, bE, bF, bG, ex, R, bH int32
	var bI, ey, bJ, ez, bK, eA, eB, J, aQ, bL, bM, eC, eD, ai, eE, bN int32
	var eF, eG, u, eH, bO, eI, bP, eJ, eK, S, aj, bQ, eL, bR, eM, eN int32
	var aR, ak, s, eO, eP, eQ, eR, bS, bT, bU, bV, eS, eT, bW, bX, bY int32
	var bZ, b0, aS, b1, K, b2, b3, b4, b5, eU, eV, b6, b7, b8, b9, ca int32
	var cb, c, k, eW, cc, cd, ce, cf, aT, eX, cg, eY, aU, eZ, T, ch int32
	var ci, e0, e1, e2, cj, x, e3, e4, aV, aW, ck, cl, cm, cn, U, co int32
	var L, cp, e5, e6, f, cq, cr, cs, ct, cu, cv, cw, cx, e7, e8, cy int32
	var cz, cA, al, e9, cB, fa, aX, fb, V, cC, cD, fc, fd, fe, cE, y int32
	var ff, fg, aY, aZ, cF, cG, cH, cI, cJ, N, W, cK, am, cL, cM, cN int32
	var cO, cP, cQ, cR, g, a0, an, z, t, fh, fi, cS, fj, a1, cT, a2 int32
	var cU, a3, cV, a4, cW, cX, fk, fl, fm, cY, cZ, ao, h, c0, c1, fn int32
	var fo, c2, fp, a5, X, fq, fr, c3, c4, c5, ap, c6, c7, c8, c9, aq int32
	var ar, as, at, l, A, B, da, db, Y, Z, dc, dd, de, df, dg, dh int32
	var di, a6, a7, a8, a9, C, D, E, F, G, dj, dk, dl, dm, dn, do int32
	var dp, n, o, p, q, dq, aa, au, ab, ac, ad, dr, ds, dt, du, dv int32
	var dw, dx, dy, av, dz, dA, aw, dB, dC, ax, dD, dE, ae, ay, fs, ft int32
	var fu, az, dF, dG, aA, dH, dI, aB, dJ, dK, dL, af int32
	var fv, fw int64
	_, _ = dR, fu
	ba = 0
	dM = m.G0
	b = dM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bb = m.G1
	fv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	if l3 == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto e
	}
	if ag == 0 {
		goto E
	}
	bc = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 63811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27538
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ah+124398, b)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	dL = m.G1
	Fn8736(m, dL+63771, 1688, dL+3760)
	a = m.M
	af = 0
g:
	m.G0 = b + 96
	return af
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 63811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27538
	fs = m.G15
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, ay+124398, b+32)
	a = m.M
	goto e
as:
	ae = I + 2
	goto c
at:
	ae = I + 3
	goto c
au:
	ae = l2 + aJ
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
av:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = m.G16
	d0 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[131])))
	if bn == dZ {
		goto aw
	}
	d1 = m.G35
	if bn != d1 {
		goto ax
	}
aw:
	d2 = Fn8894(m, d, bo)
	a = m.M
	i = d2
ay:
	if i != 0 {
		goto az
	}
	Y = 0
	Z = 1689
i:
	dc = 0
	n = Y
	o = Z
	p = dc
	q = dc
a:
	dq = m.G1
	Fn8736(m, dq+63771, o, dq+3760)
	a = m.M
	aa = n
	au = e
	ab = 0
	ac = p
	ad = q
aA:
	if ac == 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		af = ab
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		af = ab
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		af = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	af = ab
	goto g
I:
	bj = 3
	bk = l2 & bj
	if bk == bj {
		aL = l2
		goto aB
	}
	aI = b + 80 + l2<<2
	aJ = 0
aC:
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dU == 0 {
		goto au
	}
	aK = aJ + 1
	if bk^aK != 3 {
		aI = aI + 4
		aJ = aK
		goto aC
	}
	aL = l2 + aK
aB:
	if uint32(l2) < 3 {
		goto h
	}
	H = b + 80 + aL<<2
	I = aL
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if dV == 0 {
		ae = I
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dW != 0 {
		goto aE
	}
	ae = I + 1
	goto c
ap:
	dS = m.G1
	dT = Fn8873(m, l3, bc, b+64, b+80, l2, ag, dS+63811)
	a = m.M
	if dT < 0 {
		goto e
	}
	goto I
E:
	if l2 != 3 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	goto h
F:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	dN = m.G1
	dO = Fn8873(m, l3, bc, b+64, b+80, l2, ag, dN+63811)
	a = m.M
	if dO < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto I
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	goto F
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto G
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dX == 0 {
		goto as
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dY == 0 {
		goto at
	}
	bl = I + 4
	if bl != 3 {
		H = H + 16
		I = bl
		goto aD
	}
	goto h
ax:
	d3 = m.Env.PyObject_GetItem(m, d, bo)
	a = m.M
	i = d3
	goto ay
J:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	n = dm
	o = dn
	p = do
	q = dp
	goto a
d:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dl = C
	dm = D
	dn = E
	do = F
	dp = G
	goto J
w:
	C = a6
	D = 0
	E = a7
	F = a8
	G = a9
	goto d
K:
	di = 0
	a6 = dg
	a7 = dh
	a8 = di
	a9 = di
	goto w
L:
	a6 = dd
	a7 = de
	a8 = df
	a9 = 0
	goto w
az:
	d4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[132])))
	d5 = m.G5
	if O != d5 {
		goto aL
	}
	d6 = m.G5
	if i != d6 {
		goto j
	}
	P = 1
k:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if P == 0 {
		goto aM
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bw = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = 0
	by = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), bx)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto N
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if by != 0 {
		b0 = by
		goto O
	}
	Y = bx
	Z = 1690
	goto i
aO:
	ef = m.Env.PyUnicode_Equal(m, i, O)
	a = m.M
	P = base.B2i32(ef != 0)
	goto k
j:
	bp = 1689
	v = m.Env.PyObject_RichCompare(m, i, O, int32(2))
	a = m.M
	if v == 0 {
		dg = i
		dh = bp
		goto K
	}
	ea = m.G18
	if v == ea {
		goto P
	}
	eb = m.G17
	if v == eb {
		goto P
	}
	ec = m.G5
	if v != ec {
		goto aP
	}
P:
	ed = m.G18
	aN = base.B2i32(v == ed)
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bs = 0
	if bs <= aN {
		P = aN
		goto k
	}
	dd = i
	de = bp
	df = bs
	goto L
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d7 = m.G10
	if aM == d7 {
		goto j
	}
	d8 = m.G26
	if aM != d8 {
		goto aR
	}
	if i != O {
		goto j
	}
	P = 1
	goto k
aR:
	d9 = m.G27
	if aM != d9 {
		goto j
	}
	if i != O {
		goto aO
	}
	P = 1
	goto k
aP:
	ee = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aN = ee
	goto aQ
R:
	Y = 0
	Z = aQ
	goto i
x:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if cc&268435456 == 0 {
		goto aS
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if ce <= 1073741823 {
		goto aU
	}
	l = c
	A = 0
	B = c
b:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = da + 1
aV:
	aa = A
	au = l
	ab = l
	ac = B
	ad = k
	goto aA
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
aX:
	c = e
	k = s
	goto x
S:
	n = ca
	o = 1693
	p = 0
	q = s
	goto a
T:
	if b3 == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	b5 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b6 = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, eV, b+64, int32(-2147483645), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if b7 == 0 {
		ca = b6
		goto S
	}
	c = b7
	k = s
	goto x
aZ:
	Y = bW
	Z = 1695
	goto i
a0:
	aS = 0
	if 1073741823 < aj {
		n = aS
		o = aQ
		p = aS
		q = aS
		goto a
	}
	b1 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	K = 0
	b2 = 1692
	if b1 != 0 {
		n = K
		o = b2
		p = K
		q = K
		goto a
	}
	dl = u
	dm = K
	dn = b2
	do = K
	dp = K
	goto J
O:
	c = b0
	k = 0
	goto x
aM:
	ei = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[136])))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bC == 0 {
		goto a1
	}
	ek = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, r, bB)
	a = m.M
	j = ek
a2:
	if j != 0 {
		goto a3
	}
	Y = 0
	Z = 1691
	goto i
a1:
	el = m.Env.PyObject_GetAttr(m, r, bB)
	a = m.M
	j = el
	goto a2
a3:
	em = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[137])))
	en = m.G5
	if Q != en {
		goto a4
	}
	eo = m.G5
	if j != eo {
		goto l
	}
	R = 1
m:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if R == 0 {
		goto a5
	}
	ey = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[138])))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bK == 0 {
		goto a6
	}
	eA = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, r, bJ)
	a = m.M
	J = eA
a7:
	aQ = 1692
	if J == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if J != eC {
		goto a8
	}
	eE = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[139])))
	if ai == 0 {
		goto a9
	}
	eF = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	u = eF
ba:
	if u == 0 {
		goto R
	}
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[140])))
	eI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto bb
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, u, bO)
	a = m.M
	S = eJ
bc:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if S == 0 {
		goto a0
	}
	if 1073741823 < aj {
		s = S
		goto y
	}
	bQ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		s = S
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	s = S
y:
	eO = m.G18
	if s == eO {
		goto X
	}
	eP = m.G17
	if s == eP {
		goto X
	}
	eQ = m.G5
	if s != eQ {
		goto bd
	}
X:
	eR = m.G18
	b3 = base.B2i32(s == eR)
	goto T
be:
	ex = m.Env.PyUnicode_Equal(m, j, Q)
	a = m.M
	R = base.B2i32(ex != 0)
	goto m
l:
	bD = 1691
	w = m.Env.PyObject_RichCompare(m, j, Q, int32(2))
	a = m.M
	if w == 0 {
		dg = j
		dh = bD
		goto K
	}
	es = m.G18
	if w == es {
		goto Y
	}
	et = m.G17
	if w == et {
		goto Y
	}
	eu = m.G5
	if w != eu {
		goto bf
	}
Y:
	ev = m.G18
	aP = base.B2i32(w == ev)
bg:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto Z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	bG = 0
	if aP < bG {
		dd = j
		de = bD
		df = bG
		goto L
	}
	R = aP
	goto m
a4:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G10
	if aO == ep {
		goto l
	}
	eq = m.G26
	if aO != eq {
		goto bh
	}
	if j != Q {
		goto l
	}
	R = 1
	goto m
bh:
	er = m.G27
	if aO != er {
		goto l
	}
	if j != Q {
		goto be
	}
	R = 1
	goto m
bf:
	ew = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aP = ew
	goto bg
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bV = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = 0
	bX = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), bW)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if bX == 0 {
		goto aZ
	}
	b0 = bX
	goto O
a6:
	eB = m.Env.PyObject_GetAttr(m, r, bJ)
	a = m.M
	J = eB
	goto a7
a8:
	eL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[138])))
	if ai == 0 {
		goto bj
	}
	eM = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bR)
	a = m.M
	aR = eM
bk:
	ak = 0
	if aR == ak {
		n = ak
		o = aQ
		p = ak
		q = ak
		goto a
	}
	s = aR
	goto y
a9:
	eG = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	u = eG
	goto ba
bb:
	eK = m.Env.PyObject_GetAttr(m, u, bO)
	a = m.M
	S = eK
	goto bc
bj:
	eN = m.Env.PyObject_GetAttr(m, r, bR)
	a = m.M
	aR = eN
	goto bk
bd:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bS <= bT {
		b3 = bT
		goto T
	}
	ca = bS
	goto S
ab:
	n = 0
	o = db
	p = c
	q = k
	goto a
ac:
	db = 1699
	goto ab
n:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	l = ar
	A = as
	B = at
	goto b
aS:
	eX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[142])))
	if cc&33554432 == 0 {
		goto bl
	}
	eY = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[143])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aU, eZ)
	a = m.M
	if T == 0 {
		goto bm
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		x = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ch + 1
	x = T
ad:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e4 = m.G12
	if e3 == e4 {
		goto bn
	}
	U = x
	co = b + 68
	L = 0
	cp = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	f = Fn8729(m, U, co, cp)
	a = m.M
	if L == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	cu = 0
	if f != 0 {
		goto bp
	}
	n = cu
	o = 1699
	p = c
	q = k
	goto a
aU:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	aT = 0
	if cf == aT {
		aq = e
		ar = c
		as = aT
		at = c
		goto n
	}
	l = c
	A = aT
	B = c
	goto b
A:
	z = a0
	t = 0
B:
	if an != 0 {
		goto bq
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G14
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto br
	}
	if cS <= z {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj+z<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cT < 1073741824 {
		a3 = a1
		cV = cT
		goto af
	}
	a4 = a1
ag:
	ao = z + 1
	h = a4
bs:
	if t == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+87)))
	if fo&2 == 0 {
		z = ao
		t = h
		goto B
	}
	c2 = 1701
	fp = m.Env.PyObject_Size(m, h)
	a = m.M
	switch fp + 1 {
	case 0:
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	default:
		z = ao
		t = h
		goto B
	case 2:
		goto bt
	}
bl:
	fa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[145])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aX, fb)
	a = m.M
	if V == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		y = V
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	y = V
ah:
	ff = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fg = m.G12
	if ff == fg {
		goto bv
	}
	cJ = b + 68
	N = 0
	W = y
	cK = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	am = Fn8729(m, W, cJ, cK)
	a = m.M
	if N == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	if am != 0 {
		goto bx
	}
	n = 0
	o = 1707
	p = c
	q = k
	goto a
bm:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto by
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, ci, e1)
	a = m.M
	if e2 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cj = Fn8739(m, aU)
	a = m.M
	if cj == 0 {
		goto ac
	}
	x = cj
	goto ad
bn:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto aj
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	U = aV
	co = b + 64
	L = aW
	cp = 3
	goto bo
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = m.G14
	if cx == e7 {
		goto bB
	}
	e8 = m.G13
	if cx != e8 {
		goto bC
	}
bB:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		g = f
		a0 = cy
		an = cy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
	cA = 0
	g = f
	a0 = cA
	an = cA
	goto A
bC:
	al = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if al == 0 {
		n = cu
		o = 1700
		p = f
		q = k
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	if cB != 0 {
		g = al
		a0 = -1
		an = cB
		goto A
	}
	a6 = al
	a7 = 1700
	a8 = f
	a9 = k
	goto w
al:
	db = 1707
	goto ab
bu:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bD
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cD, fd)
	a = m.M
	if fe == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cE = Fn8739(m, aX)
	a = m.M
	if cE == 0 {
		goto al
	}
	y = cE
	goto ah
bv:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF + 1
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cG + 1
bF:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cJ = b + 64
	N = aZ
	W = aY
	cK = 2
	goto bw
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(cP <= 1073741823) {
		l = e
		A = 0
		B = c
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	cR = 0
	if cQ != 0 {
		l = e
		A = cR
		B = c
		goto b
	}
	aq = am
	ar = e
	as = cR
	at = c
	goto n
bG:
	c5 = 0
	ap = Fn8867(m, h, c5, c5)
	a = m.M
	if ap != 0 {
		goto bH
	}
	C = g
	D = h
	E = 1704
	F = f
	G = k
	goto d
o:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY <= 1073741823 {
		goto bI
	}
	l = e
	A = t
	B = f
	goto b
bq:
	cW = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cW != 0 {
		ao = z
		h = cW
		goto bs
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto o
	}
	fk = m.G25
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8760(m, cX, fl)
	a = m.M
	if fm != 0 {
		goto bJ
	}
	C = g
	D = t
	E = 1700
	F = f
	G = k
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV + 1
	a4 = a3
	goto ag
br:
	if cS <= z {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cU {
		a4 = a2
		goto ag
	}
	a3 = a2
	cV = cU
	goto af
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bI:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ == 0 {
		aq = g
		ar = e
		as = t
		at = f
		goto n
	}
	l = e
	A = t
	B = f
	goto b
bt:
	a5 = 0
	X = Fn8867(m, h, a5, a5)
	a = m.M
	if X == a5 {
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if fr&268435456 == 0 {
		z = ao
		t = h
		goto B
	}
	goto bG
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c8 <= 1073741823) {
		l = ap
		A = h
		B = f
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		l = ap
		A = h
		B = f
		goto b
	}
	aq = g
	ar = ap
	as = h
	at = f
	goto n
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, b, aN, dD, W, aO, au, aP, av, aQ, dE, dF, aw, aR, ax, aS int32
	var X, dG, dH, dI, dJ, dK, aT, ay, az, aU, dL, aV, aW, aA, x, y int32
	var dM, dN, dO, dP, aX, z, c, Y, aY, dQ, aB, dR, I, aZ, a0, dS int32
	var dT, dU, a1, n, a2, dV, dW, a3, dX, dY, dZ, Z, d0, d1, aa, aC int32
	var a4, a5, a6, a7, J, a8, a9, ba, d2, d3, d4, ab, bb, bc, aD, bd int32
	var be, bf, bg, o, d5, bh, d6, bi, d7, d8, p, bj, bk, bl, bm, d9 int32
	var bn, ea, bo, eb, ec, g, h, bp, ed, ee, r, q, bq, aE, br, bs int32
	var bt, bu, ef, bv, bw, s, eg, bx, by, bz, d, eh, bA, bB, t, bC int32
	var bD, bE, ac, ei, u, bF, ej, ad, aF, bG, bH, bI, bJ, K, A, bK int32
	var bL, bM, L, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ae, ek, aG, v int32
	var el, bW, aH, bX, aI, bY, em, w, e, f, bZ, b0, en, eo, b1, ep int32
	var eq, er, B, es, et, C, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, eu, ce, ev, cf, ew, cg, ch, ci, D, E, F, G, ex, cj int32
	var ey, ez, eA, ck, eB, eC, eD, eE, l, cl, cm, cn, co, eF, eG, eH int32
	var eI, eJ, aJ, cp, cq, eK, aK, cr, af, cs, ct, cu, cv, N, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ag, cH, cI, cJ, cK, cL, aL int32
	var cM, cN, aM, eL, eM, cO, eN, eO, eP, eQ, H, cP, cQ, cR, cS, cT int32
	var cU, eR, eS, cV, cW, eT, eU, i, cX, cY, eV, eW, eX, eY, eZ, cZ int32
	var O, c0, c1, c2, c3, c4, j, k, c5, c6, c7, c8, c9, ah, ai, aj int32
	var ak, al, am, da, db, dc, P, dd, de, df, an, dg, dh, di, dj, ao int32
	var dk, dl, dm, Q, R, S, T, dn, do, dp, dq, dr, ds, ap, dt, du int32
	var aq, dv, dw, U, ar, e0, e1, e2, as, dx, dy, at, dz, dA, dB, V int32
	var e3 int64
	_, _, _ = dI, eX, e2
	dC = m.G0
	b = dC - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	e3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	if l3 == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto H
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto I
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 80828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 27538
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+124398, b+16)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto i
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	dB = m.G1
	Fn8736(m, dB+80788, 1754, dB+3760)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 80828
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 27538
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+124398, b+48)
	a = m.M
	goto d
am:
	U = x + 2
	goto c
an:
	U = x + 3
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	aY = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[142])))
	aB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[143])))
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aB, dR)
	a = m.M
	if I == Y {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		n = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ + 1
	n = I
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = m.G16
	dW = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[148])))
	if a2 == dV {
		goto ap
	}
	dX = m.G35
	if a2 != dX {
		goto aq
	}
ap:
	dY = Fn8894(m, z, a3)
	a = m.M
	Z = dY
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if Z != 0 {
		goto as
	}
	c6 = 0
	c7 = n
	c8 = 1765
at:
	c9 = 0
	ah = c6
	ai = c7
	aj = c9
	ak = c9
	al = c8
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dc = ak
	P = ai
	dd = aj
	de = ah
	df = al
au:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dh
	if dh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto m
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	dm = m.G1
	Fn8736(m, dm+80788, df, dm+3760)
	a = m.M
	Q = dc
	R = 0
	S = dd
	T = de
av:
	if S == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ds
	if ds != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		V = R
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		V = R
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		V = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = R
	goto f
K:
	aT = (2 - l2) & 3
	if aT == 0 {
		aA = l2
		goto aw
	}
	ay = l2
	az = b + 72 + l2<<2
	aU = aT
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if dL == 0 {
		U = ay
		goto c
	}
	aV = ay + 1
	aW = aU + -1
	if aW != 0 {
		ay = aV
		az = az + 4
		aU = aW
		goto ax
	}
	aA = aV
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 72 + aA<<2
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if dM == 0 {
		U = x
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dN != 0 {
		goto az
	}
	U = x + 1
	goto c
aj:
	dJ = m.G1
	dK = Fn8873(m, l3, aO, b+80, b+72, l2, W, dJ+80828)
	a = m.M
	if dK < 0 {
		goto d
	}
	goto K
H:
	if l2 != 2 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	dE = m.G1
	dF = Fn8873(m, l3, aO, b+80, b+72, l2, W, dE+80828)
	a = m.M
	if dF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto K
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto I
az:
	dO = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dO == 0 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dP == 0 {
		goto an
	}
	aX = x + 4
	if aX != 2 {
		x = aX
		y = y + 16
		goto ay
	}
	goto g
L:
	c5 = 0
	c6 = c5
	c7 = c5
	c8 = 1765
	goto at
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aE
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, a0, dT)
	a = m.M
	if dU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a1 = Fn8739(m, aB)
	a = m.M
	if a1 == 0 {
		goto L
	}
	n = a1
	goto J
aq:
	dZ = m.Env.PyObject_GetItem(m, z, a3)
	a = m.M
	Z = dZ
	goto ar
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aF
	}
	J = n
	a8 = 0
	a9 = b + 84
	ba = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	d4 = Fn8729(m, J, a9, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		goto aH
	}
	bj = 0
	bk = 1765
aI:
	bl = 0
	dc = 0
	P = bl
	dd = bj
	de = bl
	df = bk
	goto au
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
aJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto O
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	J = aC
	a8 = aa
	a9 = b + 80
	ba = 3
	goto aG
aL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	d9 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[150])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bo == bm {
		goto aM
	}
	eb = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = eb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	h = 1768
	if g != 0 {
		goto aO
	}
	j = 0
	k = h
a:
	ah = 0
	ai = j
	aj = o
	ak = p
	al = k
	goto j
aH:
	d5 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[151])))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bi == 0 {
		goto aP
	}
	d7 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, o, bh)
	a = m.M
	p = d7
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto aL
	}
	bj = o
	bk = 1766
	goto aI
aP:
	d8 = m.Env.PyObject_GetAttr(m, o, bh)
	a = m.M
	p = d8
	goto aQ
aM:
	ec = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = ec
	goto aN
P:
	Q = p
	R = i
	S = o
	T = i
	goto av
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	r = 0
	q = m.Env.PyObject_VectorcallMethod(m, ee, b+80, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto t
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		bs = aE
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aS:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if q == bu {
		j = r
		k = h
		goto a
	}
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[153])))
	s = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if s == 0 {
		goto aT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eg)+136))
	if bx != 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = s
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = by + 1
	d = s
Q:
	eh = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[154])))
	t = m.Env.X_PyType_Lookup(m, bA, bB)
	a = m.M
	if t == 0 {
		goto aV
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+136))
	if bD != 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	u = t
	bF = bC
aY:
	ej = m.G12
	if bF == ej {
		goto aZ
	}
	K = u
	A = 0
	bK = b + 84
	bL = -2147483648
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	L = Fn8729(m, K, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	if A == bM {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	if L == bR {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = ek
a1:
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	if v == 0 {
		goto a2
	}
	el = m.G5
	if v != el {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bW != 0 {
		aG = bW
		goto a1
	}
	aH = 0
	w = aH
	e = aH
	f = aH
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	en = m.G16
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[155])))
	if b0 == en {
		goto a6
	}
	ep = m.G35
	if b0 != ep {
		goto a7
	}
a6:
	eq = Fn8894(m, z, b1)
	a = m.M
	B = eq
a8:
	if B == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	C = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if C == b6 {
		goto h
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if f == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	eu = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[157])))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cf != 0 {
		goto ba
	}
	ew = m.Env.PyObject_Call(m, d, ce, int32(0))
	a = m.M
	H = ew
W:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if H != 0 {
		goto bb
	}
	ah = C
	ai = 0
	aj = o
	ak = p
	al = h
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
bc:
	if i != 0 {
		goto bd
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 79633
	eV = m.G41
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cY+9011, b)
	a = m.M
	j = 0
	k = 1771
	goto a
aT:
	eT = m.G4
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetObject(m, eU, bw)
	a = m.M
	j = r
	k = h
	goto a
aU:
	bz = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, s, q, bv)
	a = m.M
	if bz == 0 {
		j = r
		k = h
		goto a
	}
	d = bz
	goto Q
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		j = r
		k = h
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		j = r
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = r
	k = h
	goto a
aV:
	eR = m.G4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetObject(m, eS, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto v
aW:
	ac = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	if ac == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = ac
	bF = ei
	goto aY
aZ:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bG + 1
be:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	K = ad
	A = aF
	bK = b + 80
	bL = 1
	goto a0
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bX + 1
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY + 1
bh:
	em = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	e = em
	f = aI
	goto a4
a7:
	er = m.Env.PyObject_GetItem(m, z, b1)
	a = m.M
	B = er
	goto a8
Z:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	i = cT
	goto b
ba:
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12755)
	a = m.M
	if eM != 0 {
		goto aa
	}
	cO = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cO != 0 {
		H = cO
		goto W
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto aa
	}
	eO = m.G1
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+51292)
	a = m.M
aa:
	H = 0
	goto W
h:
	ci = m.G1
	Fn8736(m, ci+80788, 1769, ci+3760)
	a = m.M
	Fn8888(m, ae, b+108, b+104, b+100)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	G = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if G == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cj != 0 {
		goto bi
	}
	ey = m.Env.PyObject_Call(m, d, G, int32(0))
	a = m.M
	l = ey
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if l == 0 {
		goto z
	}
	eF = m.G18
	if l == eF {
		goto ae
	}
	eG = m.G17
	if l == eG {
		goto ae
	}
	eH = m.G5
	if l != eH {
		goto bj
	}
ae:
	eI = m.G18
	aJ = base.B2i32(l == eI)
bk:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	if aJ < 0 {
		goto z
	}
	if aJ != 0 {
		goto bl
	}
	eK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8761(m, eK, D, E, F)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
z:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = w
	if af == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	N = 0
	if e == N {
		j = N
		k = h
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		j = N
		k = h
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		j = N
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = N
	k = h
	goto a
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
bl:
	if D == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if E == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if F == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = w
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	if ag == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aL = 0
	if e == aL {
		i = aL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		i = aL
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	aM = 0
	if cN == aM {
		cT = aM
		cU = e
		goto Z
	}
	i = aM
	goto b
bi:
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+12755)
	a = m.M
	if eA != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, d, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		l = ck
		goto ab
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto ag
	}
	eC = m.G1
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+51292)
	a = m.M
ag:
	l = 0
	goto ab
bj:
	eJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aJ = eJ
	goto bk
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cR {
		i = C
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cS
	if cS != 0 {
		i = C
		goto b
	}
	cT = C
	cU = H
	goto Z
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	O = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483644), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if O == 0 {
		ah = i
		ai = cZ
		aj = o
		ak = p
		al = 1771
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c4 + 1
	goto P
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c4, b, f, c5, aI, aJ, a6, c6, c7, z, ak, c8, c9, da, al int32
	var a7, n, O, db, dc, dd, de, a8, df, dg, am, dh, di, dj, a9, ba int32
	var k, bb, bc, aK, dk, dl, bd, be, bf, bg, bh, P, e, A, bi, l int32
	var dm, bj, dn, bk, do, dp, g, Q, bl, dq, dr, bm, bn, an, ds, bo int32
	var G, aL, bp, bq, h, dt, du, br, H, dv, aM, bs, aN, bt, aO, bu int32
	var dw, aP, aQ, bv, bw, bx, dx, dy, dz, aR, by, bz, bA, bB, bC, R int32
	var I, bD, bE, bF, dA, aS, dB, S, bG, bH, dC, dD, dE, bI, B, dF int32
	var bJ, bK, bL, J, K, aT, c, d, bM, dG, bN, dH, dI, dJ, bO, dK int32
	var dL, bP, dM, bQ, bR, bS, bT, C, bU, bV, dN, dO, aU, aV, bW, bX int32
	var dP, ao, ap, T, aW, aX, o, bY, bZ, b0, i, j, dQ, U, b1, b2 int32
	var b3, D, b4, b5, b6, dR, aq, dS, V, b7, b8, dT, dU, dV, dW, dX int32
	var dY, b9, dZ, d0, d1, d2, d3, ca, cb, cc, cd, ce, cf, cg, d4, aY int32
	var d5, W, ch, ci, d6, d7, d8, cj, aZ, p, d9, ck, ea, cl, eb, ec int32
	var q, r, a0, ed, ee, ef, eg, eh, ei, cm, cn, co, ej, ek, L, X int32
	var cp, cq, a1, a2, cr, cs, s, E, ar, as, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, at, t, cD, el, cE, cF, Y, Z, cG, cH, cI, cJ int32
	var F, cK, cL, a3, a4, a5, au, av, aw, cM, cN, ax, ay, u, v, w int32
	var x, cO, az, aA, aB, aC, aD, cP, cQ, aa, N, ab, ac, y, ad, aE int32
	var cR, cS, cT, cU, cV, ae, af, aF, aG, ag, cW, cX, cY, cZ, aH, c0 int32
	var c1, c2, c3, ah, ai int32
	var em int64
	_, _, _, _, _ = da, dj, dJ, dY, d3
	aj = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == aj {
		ah = b
		ai = aj
		goto h
	}
	c5 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em
	if l3 == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 64632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 124857
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, am+124398, b+32)
	a = m.M
c:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bh = m.G1
	Fn9909(m, bh+64604, 58, bh+2356)
	a = m.M
	ah = b
	ai = aj
h:
	m.G0 = ah + 112
	return ai
G:
	if ag == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if ae == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if aH == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		ah = af
		ai = aF
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3
	if c3 != 0 {
		ah = af
		ai = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ah = af
	ai = aF
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+104))
	if aE == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	cV = m.G1
	Fn9909(m, cV+64604, ad, cV+2356)
	a = m.M
	ae = aa
	af = N
	aF = 0
	aG = ab
	ag = ac
	goto G
H:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ
	if cQ != 0 {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = aA
	N = b
	ab = f
	ac = aB
	y = aC
	ad = aD
	goto e
a:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cO == 0 {
		aa = u
		N = b
		ab = f
		ac = v
		y = w
		ad = x
		goto e
	}
	az = cO
	aA = u
	aB = v
	aC = w
	aD = x
	goto H
i:
	u = 0
	v = ay
	w = O
	x = ax
	goto a
I:
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		ax = av
		ay = aw
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		ax = av
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ax = av
	ay = aw
	goto i
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto ah
	}
	if 1073741823 < A {
		goto J
	}
	bi = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ai
	}
	J = 0
	K = 66
g:
	Fn9897(m, J)
	a = m.M
	a3 = l
	a4 = K
	a5 = 0
aj:
	if a3 == 0 {
		ax = a4
		ay = a5
		goto i
	}
	au = a3
	av = a4
	aw = a5
	goto I
ak:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != 0 {
		goto al
	}
	bb = 0
	u = bb
	v = bb
	w = O
	x = 66
	goto a
am:
	if z == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[160])))
	dd = m.Env.PyObject_GetOptionalAttr(m, n, dc, b+88)
	a = m.M
	if dd != 0 {
		goto ak
	}
	de = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a8 {
		goto an
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a8 + 1
an:
	dg = m.G5
	P = 0
	e = dg
	goto f
D:
	if l2 != 1 {
		goto ag
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	n = al
	goto p
E:
	c6 = m.G1
	c7 = Fn9985(m, l3, l1+l2<<2, b+88, f, b+84, l2, aI, c6+64632, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c7 < 0 {
		goto am
	}
	if l2 != 0 {
		n = z
		goto p
	}
	if z != 0 {
		n = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 64632
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 124857
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ak+124398, b+64)
	a = m.M
	goto c
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto E
al:
	bc = m.G18
	aK = base.B2i32(k == bc)
	if k == bc {
		P = aK
		e = k
		goto f
	}
	dk = m.G17
	if k == dk {
		P = aK
		e = k
		goto f
	}
	dl = m.G5
	if k == dl {
		P = aK
		e = k
		goto f
	}
	bd = 0
	be = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bd <= be {
		P = be
		e = k
		goto f
	}
	au = k
	av = 66
	aw = bd
	goto I
b:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aq
	}
	u = 0
	v = c
	w = O
	x = 69
	goto a
K:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c = aT
	goto b
ai:
	dm = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[161])))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bk == 0 {
		goto ar
	}
	do = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, bj)
	a = m.M
	g = do
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	Q = 67
	if g != 0 {
		goto at
	}
	J = 0
	K = Q
	goto g
ah:
	if 1073741823 < A {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		aT = e
		goto K
	}
	c = e
	goto b
ar:
	dp = m.Env.PyObject_GetAttr(m, n, bj)
	a = m.M
	g = dp
	goto as
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = m.G14
	if bl == dq {
		goto au
	}
	dr = m.G13
	if bl != dr {
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	G = g
	aL = bn
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	h = 0
q:
	if aL != 0 {
		goto ay
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt != du {
		goto az
	}
	if br <= H {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bs < 1073741824 {
		aO = aM
		bu = bs
		goto N
	}
	aP = aM
	aQ = H
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 1
	I = aP
aA:
	if h == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[162])))
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[163])))
	dB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aS, dB)
	a = m.M
	if S == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		B = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
	B = S
P:
	dF = m.Env.PyDict_SetItem(m, l, I, B)
	a = m.M
	if dF != 0 {
		bL = B
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		h = I
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		h = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = I
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if an == 0 {
		J = 0
		K = Q
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bo != 0 {
		G = an
		aL = bo
		goto ax
	}
	J = 0
	K = Q
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	J = I
	K = Q
	goto g
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if h == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	if R == 1073741823 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		c = l
		goto b
	}
	aT = l
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
ay:
	bv = m.T0[aL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bv != 0 {
		I = bv
		goto aA
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == bw {
		goto s
	}
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn9930(m, bx, dy)
	a = m.M
	if dz != 0 {
		goto aD
	}
	J = h
	K = Q
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aP = aO
	aQ = dw
	goto O
az:
	if br <= H {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G+16+H<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		aP = aN
		aQ = H
		goto O
	}
	aO = aN
	bu = bt
	goto N
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	goto aC
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aE
	}
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bH, dD)
	a = m.M
	if dE == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bI = Fn9911(m, aS)
	a = m.M
	if bI != 0 {
		B = bI
		goto P
	}
aF:
	bL = 0
	goto Q
aq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	dG = m.G5
	if c != dG {
		goto aG
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 20011
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bN+124562, b)
	a = m.M
	F = bM
d:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	a3 = F
	a4 = 70
	a5 = c
	goto aj
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = m.G16
	dL = m.G1
	if bO == dK {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[164])))
	dM = m.G35
	if bO != dM {
		goto aI
	}
aH:
	bQ = m.Env.PyDict_Size(m, c)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR <= 1073741823 {
		goto aJ
	}
	T = c
	aW = 1
	aX = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T != 0 {
		o = T
		bY = aW
		bZ = aX
		goto U
	}
	F = 0
	goto d
U:
	b0 = 0
	i = b0
	j = b0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dQ = Fn9994(m, o, bZ, b+100, b+104, b+108, bY)
	a = m.M
	switch dQ + 1 {
	case 0:
		Y = i
		Z = j
		goto V
	case 1:
		goto aK
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == b3 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	b6 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[162])))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[165])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aq, dS)
	a = m.M
	if V == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		at = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	at = V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = m.Env.PyDict_SetItem(m, d, U, t)
	a = m.M
	if el != 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		i = U
		j = D
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		i = U
		j = D
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = U
	j = D
	goto u
X:
	o = C
	bY = bT
	bZ = 0
	goto U
aI:
	if bP == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bT = 0
	C = m.Env.PyObject_VectorcallMethod(m, bP, b+88, int32(-2147483647), bT)
	a = m.M
	if C != 0 {
		goto aO
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	F = bU
	goto d
aJ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + bS
	T = c
	aW = bS
	aX = bQ
	goto T
j:
	T = ao
	aW = 0
	aX = ap
	goto T
aN:
	dP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ao = dP
	ap = 0
	goto j
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dN = m.G13
	if bV == dN {
		goto X
	}
	dO = m.G14
	if bV == dO {
		goto X
	}
	aU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		ao = aU
		ap = aV
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		ao = aU
		ap = aV
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ao = aU
	ap = aV
	goto j
V:
	if Y == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if Z == 0 {
		F = o
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		F = o
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = o
	goto d
x:
	Y = U
	Z = D
	goto V
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if i == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cg = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[162])))
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[166])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aY, d5)
	a = m.M
	if W == 0 {
		goto aP
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	p = W
aR:
	d9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[167])))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cl == 0 {
		goto aS
	}
	eb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	q = eb
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto aU
	}
	aa = d
	N = b
	ab = f
	ac = c
	y = 0
	ad = 72
	goto e
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aV
	}
	dT = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b8, dU)
	a = m.M
	if dV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[168])))
	dY = m.Env.PyObject_GetOptionalAttr(m, dX, aq, b+88)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b9 != 0 {
		at = b9
		goto W
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	d0 = m.G1
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, d0+71259, b+16)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
aP:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aa
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, ci, d7)
	a = m.M
	if d8 != 0 {
		goto aW
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	u = d
	v = c
	w = cj
	x = 72
	goto a
aa:
	aZ = Fn9911(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		p = aZ
		goto aR
	}
	u = d
	v = c
	w = 0
	x = 72
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aS:
	ec = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	q = ec
	goto aT
aU:
	r = m.Env.PyDict_Copy(m, f)
	a = m.M
	if r == 0 {
		az = q
		aA = d
		aB = c
		aC = 0
		aD = 72
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	ee = m.G35
	if a0 == ee {
		goto ab
	}
	if ed&536870912 != 0 {
		goto ab
	}
	ef = m.G35
	eg = m.Env.PyType_IsSubtype(m, a0, ef)
	a = m.M
	if eg == 0 {
		goto aX
	}
ab:
	eh = Fn9995(m, r, d)
	a = m.M
	cm = eh
aY:
	cn = 0
	co = 72
	if cm < cn {
		u = d
		v = c
		w = r
		x = co
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G12
	if ej == ek {
		goto aZ
	}
	s = cn
	E = p
	ar = -2147483647
	as = b + 92
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ct = m.Env.PyObject_VectorcallDict(m, E, as, ar, r)
	a = m.M
	if s == 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto C
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	if ct != 0 {
		ae = d
		af = b
		aF = ct
		aG = f
		ag = c
		goto G
	}
	u = d
	v = c
	w = cC
	x = co
	goto a
aX:
	ei = Fn9996(m, r, d)
	a = m.M
	cm = ei
	goto aY
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	a1 = 2
	a2 = b + 88
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = X
	E = L
	ar = a1
	as = a2
	goto B
}
