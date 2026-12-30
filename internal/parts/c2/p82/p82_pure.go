//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p81"
	"unsafe"
)

func Fn230(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 944640+a, int32(0), int32(122520))
	return
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 24833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 125320
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ac+124861, b)
	a = m.M
b:
	dL = m.G1
	Fn435(m, dL+24823, 444, dL+2336)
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
	U = Fn445(m, T, bX, bY)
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
	c = Fn445(m, H, am, an)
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
	Fn435(m, cX+24823, I, cX+2336)
	a = m.M
	Fn436(m, V, b+84, b+92, b+88)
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
	Fn474(m, e4, O, P, Q)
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
	Fn435(m, dC+24823, o, dC+2336)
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
	dP = Fn540(m, l3, l1+l2<<2, b+64, b+60, l2, aA, dO+24833)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 24833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 125320
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+124861, b+32)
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
	d7 = Fn450(m, D, t)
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
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12782)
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
	m.Env.PyErr_SetString(m, eQ, eO+51519)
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
	aP = Fn452(m, aO)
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
	Y = Fn556(m, w, 1, 0)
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
	eU = m.Env.Py_EnterRecursiveCall(m, eT+12782)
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
	m.Env.PyErr_SetString(m, eY, eW+51519)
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
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fm = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 43816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 27635
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ae+124861, b)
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
	Fn1491(m, dT+43698, 576, dT+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 43816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27635
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+124861, b+32)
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
	bj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[14])))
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
	Fn1491(m, dG+43698, dD, dG+4270)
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
	d2 = Fn1540(m, l3, a5, b+64, b+56, l2, ad, d1+43816, bb)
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
	dX = Fn1540(m, l3, a5, b+64, b+56, l2, ad, dW+43816, a8)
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
	bp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[15])))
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[16])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[17])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[18])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[19])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[20])))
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
	U = Fn1483(m, T, bQ, bR, aP)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[21])))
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
	Fn1491(m, cQ+43698, B, cQ+4270)
	a = m.M
	Fn1546(m, ah, b+84, b+92, b+88)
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
	Fn1547(m, fi, N, O, q)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[22])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[23])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[24])))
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
	eR = Fn1550(m, ck, eQ)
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
	eW = m.Env.Py_EnterRecursiveCall(m, eV+12782)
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
	m.Env.PyErr_SetString(m, e0, eY+51519)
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
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+12782)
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
	m.Env.PyErr_SetString(m, fc, fa+51519)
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
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	e8 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6623
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	bw = C + 6745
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
	by = C + 27635
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, C+124861, b)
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
	Fn3457(m, bF+6610, 979, bF+4472)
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
	Fn3457(m, dG+6610, dz, dG+4472)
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
	bI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28])))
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
	et = Fn3468(m, L, bR, bS, bT)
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
	ee = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[29])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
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
	dX = Fn3584(m, l3, l1+l2<<2, b+80, aB, b+64, l2, aw, dW+6623, aB)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 6623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 125320
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, S+124861, b+32)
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
	bw = C + 7219
	goto at
au:
	bx = 1
	goto av
aw:
	by = C + 125320
	goto ax
T:
	aM = Fn3476(m, aL)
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
	eu = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[32])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[33])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[34])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[35])))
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
	c = Fn3468(m, N, cp, cq, aP)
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[36])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[37])))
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
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12782)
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
	m.Env.PyErr_SetString(m, e5, e3+51519)
	a = m.M
aj:
	I = 0
	goto af
bk:
	cQ = m.G1
	Fn3457(m, cQ+6610, 987, cQ+4472)
	a = m.M
	Fn3458(m, O, b+100, b+108, b+104)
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
	Fn3496(m, eZ, E, F, G)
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
	eP = m.Env.Py_EnterRecursiveCall(m, eO+12782)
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
	m.Env.PyErr_SetString(m, eT, eR+51519)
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
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aQ, cT, L, aR, af, aS, ag, aT, cU, cV, ah, aU, ai, aV int32
	var N, cW, cX, cY, cZ, c0, aW, aj, ak, aX, c1, aY, aZ, al, r, s int32
	var c2, c3, c4, c5, a0, am, c, a1, c6, c7, c8, a2, c9, a3, da, db int32
	var i, an, a4, dc, dd, a5, a6, a7, a8, de, df, ao, ap, a9, O, dg int32
	var dh, j, di, dj, h, dk, ba, dl, bb, dm, aq, ar, as, A, dn, d int32
	var at, do, bc, dp, bd, dq, dr, k, be, bf, au, bg, av, bh, bi, bj int32
	var bk, ds, aw, dt, B, bl, bm, du, dv, dw, bn, e, bo, dx, ax, dy int32
	var C, bp, bq, dz, dA, dB, br, f, dC, dD, ay, az, bs, bt, bu, bv int32
	var bw, t, D, bx, dE, dF, u, by, bz, bA, bB, aA, aB, E, bC, bD int32
	var bE, bF, F, dG, dH, bG, P, bH, bI, bJ, bK, bL, bM, bN, bO, dI int32
	var aC, dJ, Q, bP, bQ, dK, dL, dM, aD, bR, bS, dN, aE, dO, G, bT int32
	var bU, dP, dQ, dR, bV, g, dS, dT, aF, aG, bW, bX, bY, bZ, b0, H int32
	var v, b1, dU, dV, w, b2, b3, b4, b5, R, aH, S, x, b6, b7, b8 int32
	var b9, ca, I, cb, cc, dW, dX, T, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, aI, aJ, aK, U, V, W, cp, cq, cr, cs, ct, aL int32
	var aM, aN, aO, aP, l, X, n, o, Y, p, q, Z, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, y, z, cH, cI, aa, cJ, cK int32
	var ab, cL, cM, J, ac, dY, dZ, d0, ad, cN, cO, ae, cP, cQ, cR, K int32
	var d1 int64
	_, _ = cY, d0
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	d1 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto z
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto A
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 46217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 27635
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, N+124861, b)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cR = m.G1
	Fn4121(m, cR+46201, 886, cR+3506)
	a = m.M
	K = 0
d:
	m.G0 = b + 80
	return K
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 46217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27635
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ac+124861, b+32)
	a = m.M
	goto b
ah:
	J = r + 2
	goto a
ai:
	J = r + 3
	goto a
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[40])))
	if c7 == a1 {
		goto B
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto aj
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	i = da
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	an = 889
	if i == 0 {
		aq = an
		goto j
	}
	a4 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[42])))
	a5 = Fn4293(m, i, dd)
	a = m.M
	if a5 < a4 {
		ar = a4
		as = an
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	if a5 != 0 {
		goto B
	}
	de = m.G57
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ao = 0
	Fn4169(m, df, ao, ao, ao)
	a = m.M
	ar = a8
	as = an
C:
	A = 0
	l = A
	X = A
	n = A
	o = ar
	Y = as
	p = A
	q = A
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cG = m.G1
	Fn4121(m, cG+46201, Y, cG+3506)
	a = m.M
	y = 0
	z = X
E:
	if z == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		K = y
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		K = y
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		K = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = y
	goto d
F:
	aW = (2 - l2) & 3
	if aW == 0 {
		al = l2
		goto al
	}
	aj = l2
	ak = b + 56 + l2<<2
	aX = aW
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c1 == 0 {
		J = aj
		goto a
	}
	aY = aj + 1
	aZ = aX + -1
	if aZ != 0 {
		aj = aY
		ak = ak + 4
		aX = aZ
		goto am
	}
	al = aY
al:
	if uint32(l2+1) < 3 {
		goto e
	}
	r = al
	s = b + 56 + al<<2
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c2 == 0 {
		J = r
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if c3 != 0 {
		goto ao
	}
	J = r + 1
	goto a
ae:
	cZ = m.G1
	c0 = Fn4214(m, l3, aR, b+64, b+56, l2, L, cZ+46217)
	a = m.M
	if c0 < 0 {
		goto b
	}
	goto F
z:
	if l2 != 2 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto e
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	cU = m.G1
	cV = Fn4214(m, l3, aR, b+64, b+56, l2, L, cU+46217)
	a = m.M
	if cV < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto F
af:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto A
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c4 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if c5 == 0 {
		goto ai
	}
	a0 = r + 4
	if a0 != 2 {
		r = a0
		s = s + 16
		goto an
	}
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	at = 891
	if d == 0 {
		U = at
		goto f
	}
	do = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[43])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bd == 0 {
		goto at
	}
	dq = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	k = dq
au:
	if k == 0 {
		U = at
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bg = Fn4232(m, h, k)
	a = m.M
	if au <= bg {
		goto av
	}
	av = 0
	l = av
	X = h
	n = k
	o = av
	Y = at
	p = av
	q = au
	goto k
aw:
	dn = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	d = dn
	goto G
j:
	ar = 0
	as = aq
	goto C
B:
	ap = 890
	a9 = m.Env.PyObject_Size(m, am)
	a = m.M
	if a9 == -1 {
		aq = ap
		goto j
	}
	O = m.Env.PyLong_FromSsize_t(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	if O == 0 {
		aq = ap
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dh = m.G26
	if dg == dh {
		h = O
		goto ax
	}
	j = 0
	di = Fn4306(m, b+76)
	a = m.M
	if di < j {
		l = j
		X = j
		n = j
		o = j
		Y = ap
		p = j
		q = j
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = dj
ax:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bb == 0 {
		goto aw
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	d = dm
	goto G
aj:
	db = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	i = db
	goto ak
t:
	l = aL
	X = h
	n = 0
	o = aM
	Y = aN
	p = aO
	q = aP
	goto k
I:
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = 0
	goto t
g:
	cp = 0
	cq = cp
	cr = V
	cs = W
	ct = cp
	goto I
J:
	V = 0
	W = 892
	goto g
K:
	V = e
	W = 892
	goto g
f:
	V = 0
	W = U
	goto g
at:
	dr = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	k = dr
	goto au
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if bg == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
az:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[45])))
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aw, dt)
	a = m.M
	if B == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		e = B
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	e = B
M:
	bo = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[45])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47])))
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ax, dy)
	a = m.M
	if C == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		f = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bp + 1
	f = C
N:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = m.G12
	if dC == dD {
		goto aC
	}
	bw = b + 68
	t = 0
	D = f
	bx = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	u = Fn4130(m, D, bw, bx)
	a = m.M
	if t == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	aA = 892
	if u == 0 {
		V = e
		W = aA
		goto g
	}
	aB = 0
	E = Fn4233(m, e, u, aB)
	a = m.M
	if E == aB {
		cq = u
		cr = e
		cs = aA
		ct = aB
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[49])))
	bG = 0
	P = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483645), bG)
	a = m.M
	if F == bG {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if P == 0 {
		U = aA
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM == 0 {
		cj = P
		goto S
	}
h:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		z = h
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	z = h
	goto E
w:
	aL = aI
	aM = aJ
	aN = aK
	aO = 0
	aP = c
	goto t
T:
	co = 0
	aI = co
	aJ = co
	aK = cn
	goto w
x:
	cn = 894
	goto T
S:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto h
ay:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aE:
	bO = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[45])))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[46])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
aH:
	bS = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[45])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[47])))
	dO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aE, dO)
	a = m.M
	if G == 0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		g = G
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bT + 1
	g = G
U:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G12
	if dS == dT {
		goto aJ
	}
	b0 = b + 68
	H = g
	v = 0
	b1 = -2147483646
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	w = Fn4130(m, H, b0, b1)
	a = m.M
	if v == 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	R = 894
	if w == 0 {
		cn = R
		goto T
	}
	aH = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = Fn4233(m, S, w, aH)
	a = m.M
	if x == aH {
		aI = w
		aJ = aH
		aK = R
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	I = Fn4233(m, x, am, 0)
	a = m.M
	if I != 0 {
		goto aL
	}
	aL = 0
	aM = b8
	aN = R
	aO = x
	aP = c
	goto t
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn4134(m, aw)
	a = m.M
	if bn == 0 {
		goto J
	}
	e = bn
	goto M
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bq, dA)
	a = m.M
	if dB == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn4134(m, ax)
	a = m.M
	if br == 0 {
		goto K
	}
	f = br
	goto N
aC:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto Y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	bw = b + 64
	t = az
	D = ay
	bx = 3
	goto aD
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	dK = m.G22
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bQ, dL)
	a = m.M
	if dM != 0 {
		goto aQ
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aI = aD
	aJ = aD
	aK = 894
	goto w
Z:
	bR = Fn4134(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if bR == 0 {
		goto x
	}
	goto aH
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aR
	}
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bU, dQ)
	a = m.M
	if dR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bV = Fn4134(m, aE)
	a = m.M
	if bV == 0 {
		goto x
	}
	g = bV
	goto U
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b0 = b + 64
	H = aF
	v = aG
	b1 = 3
	goto aK
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto ab
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ac
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto ad
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	if T == 0 {
		U = R
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto h
	}
	cj = T
	goto S
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ed, b, bF, aD, bG, aX, bH, aY, bI, aZ, bJ, ee, ef, a0, bK int32
	var a1, bL, a2, bM, aE, eg, eh, ei, ej, ek, bN, bO, a3, a4, el, a5 int32
	var a6, P, Q, em, en, eo, ep, bP, eq, d, g, bQ, er, es, bR, et int32
	var eu, ev, h, ew, Z, ex, ey, a7, ez, eA, eB, bS, o, eC, eD, eE int32
	var eF, eG, a8, bT, bU, bV, eH, aa, bW, bX, bY, bZ, eI, b0, eJ, b1 int32
	var eK, eL, R, b2, b3, eM, eN, c, b4, b5, b6, b7, eO, eP, b8, eQ int32
	var eR, i, eS, a9, aF, aG, eT, eU, eV, b9, q, ca, eW, eX, eY, cb int32
	var S, cc, cd, ce, eZ, e0, ba, bb, cf, cg, ch, ci, T, cj, ck, aH int32
	var cl, e1, s, cm, ab, cn, co, cp, cq, cr, cs, bc, ct, cu, cv, cw int32
	var cx, cy, cz, e2, cA, e3, cB, e4, e5, U, cC, cD, e6, e7, aI, cE int32
	var cF, e8, e9, cG, cH, fa, fb, t, cI, cJ, cK, cL, fc, fd, e, fe int32
	var cM, ff, cN, fg, fh, r, bd, be, cO, fi, aJ, fj, fk, fl, cP, j int32
	var cQ, cR, bf, fm, cS, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var aK, bg, cT, cU, fy, fz, cV, fA, fB, fC, V, bh, fD, fE, cW, cX int32
	var cY, cZ, c0, k, fF, c1, fG, c2, fH, fI, f, c3, c4, bi, fJ, c5 int32
	var c6, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, aL, fV, aM, bj int32
	var c7, n, aN, fW, fX, fY, fZ, c8, aO, f0, f1, f2, c9, bk, bl, bm int32
	var da, W, db, dc, dd, de, df, dg, f3, f4, bn, bo, dh, di, dj, dk int32
	var aP, dl, X, dm, dn, f5, u, do, ac, dp, dq, dr, ds, dt, du, bp int32
	var dv, dw, dx, dy, bq, br, bs, bt, bu, bv, dz, dA, dB, dC, dD, l int32
	var dE, bw, bx, by, bz, bA, ad, ae, af, ag, ah, ai, aj, dF, dG, ak int32
	var al, am, an, ao, ap, bB, v, w, x, y, z, A, B, dH, dI, aq int32
	var ar, as, at, au, av, C, D, E, F, G, H, dJ, dK, I, J, K int32
	var L, N, dL, dM, dN, dO, dP, dQ, aw, ax, ay, dR, dS, dT, dU, dV int32
	var O, Y, dW, bC, az, aA, dX, dY, bD, dZ, p, aQ, d0, d1, aR, d2 int32
	var d3, aS, d4, d5, aB, aT, f6, f7, f8, aU, d6, d7, aV, d8, d9, aW int32
	var ea, eb, ec, aC int32
	var f9, ga int64
	_, _ = ei, f8
	bE = 0
	ed = m.G0
	b = ed - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bF = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	if l3 == bE {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto z
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 70242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 27635
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+124861, b)
	a = m.M
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d8 {
		goto m
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d9
	if d9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ea {
		goto n
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eb
	if eb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
n:
	ec = m.G1
	Fn5199(m, ec+70174, 434, ec+3164)
	a = m.M
	aC = 0
g:
	m.G0 = b + 112
	return aC
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d6 {
		goto f
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d7
	if d7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 70242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27635
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aT+124861, b+32)
	a = m.M
	goto e
an:
	aB = Q + 2
	goto c
ao:
	aB = Q + 3
	goto c
ap:
	aB = l2 + a4
	goto c
h:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = m.G16
	es = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[53])))
	if bQ == er {
		goto aq
	}
	et = m.G35
	if bQ != et {
		goto ar
	}
aq:
	eu = Fn5253(m, g, bR)
	a = m.M
	h = eu
as:
	if h != 0 {
		goto at
	}
	bD = 435
C:
	dZ = m.G1
	Fn5199(m, dZ+70174, bD, dZ+3164)
	a = m.M
	p = 0
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		aC = p
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		aC = p
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		aC = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aC = p
	goto g
D:
	bN = 3
	bO = l2 & bN
	if bO == bN {
		a6 = l2
		goto au
	}
	a3 = b + 56 + l2<<2
	a4 = 0
av:
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	if el == 0 {
		goto ap
	}
	a5 = a4 + 1
	if bO^a5 != 3 {
		a3 = a3 + 4
		a4 = a5
		goto av
	}
	a6 = l2 + a5
au:
	if uint32(l2) < 3 {
		goto h
	}
	P = b + 56 + a6<<2
	Q = a6
aw:
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if em == 0 {
		aB = Q
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if en != 0 {
		goto ax
	}
	aB = Q + 1
	goto c
ak:
	ej = m.G1
	ek = Fn5240(m, l3, bG, b+80, b+56, l2, aD, ej+70242)
	a = m.M
	if ek < 0 {
		goto e
	}
	goto D
z:
	if l2 != 3 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	goto h
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	ee = m.G1
	ef = Fn5240(m, l3, bG, b+80, b+56, l2, aD, ee+70242)
	a = m.M
	if ef < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto D
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto A
al:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto B
ax:
	eo = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if eo == 0 {
		goto an
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ep == 0 {
		goto ao
	}
	bP = Q + 4
	if bP != 3 {
		P = P + 16
		Q = bP
		goto aw
	}
	goto h
ar:
	ev = m.Env.PyObject_GetItem(m, g, bR)
	a = m.M
	h = ev
	goto as
at:
	ew = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[54])))
	ex = m.G5
	if Z != ex {
		goto aE
	}
	ey = m.G5
	if h != ey {
		goto i
	}
	aa = 1
j:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aa == 0 {
		goto aF
	}
	bY = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bY != 0 {
		p = bY
		goto d
	}
	bD = 437
	goto C
q:
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		p = az
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		p = az
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	p = az
	goto d
b:
	dW = m.G1
	Fn5199(m, dW+70174, Y, dW+3164)
	a = m.M
	bC = 0
	if O == bC {
		p = bC
		goto d
	}
	az = bC
	aA = O
	goto q
F:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	O = dU
	Y = dV
	goto b
r:
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		O = ax
		Y = ay
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		O = ax
		Y = ay
		goto b
	}
	dT = aw
	dU = ax
	dV = ay
	goto F
aG:
	eH = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(eH != 0)
	goto j
i:
	bS = 435
	o = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if o != 0 {
		goto aH
	}
	aw = h
	ax = 0
	ay = bS
	goto r
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = m.G10
	if a7 == ez {
		goto i
	}
	eA = m.G26
	if a7 != eA {
		goto aI
	}
	if h != Z {
		goto i
	}
	aa = 1
	goto j
aI:
	eB = m.G27
	if a7 != eB {
		goto i
	}
	if h != Z {
		goto aG
	}
	aa = 1
	goto j
aH:
	eC = m.G18
	if o == eC {
		goto G
	}
	eD = m.G17
	if o == eD {
		goto G
	}
	eE = m.G5
	if o != eE {
		goto aJ
	}
G:
	eF = m.G18
	a8 = base.B2i32(o == eF)
aK:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bV = 0
	if a8 < bV {
		aw = h
		ax = bV
		ay = bS
		goto r
	}
	aa = a8
	goto j
aJ:
	eG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	a8 = eG
	goto aK
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ + 1
aL:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[55])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b1 == 0 {
		goto aM
	}
	eK = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	R = eK
aN:
	if R != 0 {
		goto aO
	}
	b2 = 0
	bw = g
	bx = b2
	by = 438
	bz = b2
I:
	bA = 0
	ad = bw
	ae = bx
	af = bA
	ag = bA
	ah = by
	ai = bz
	aj = bA
J:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ak = ae
	al = af
	am = ag
	an = ah
	ao = ai
	ap = aj
s:
	bB = 0
	if ao == bB {
		aq = bB
		ar = ak
		as = al
		at = am
		au = an
		av = ap
		goto t
	}
	v = bB
	w = ak
	x = al
	y = am
	z = an
	A = ao
	B = ap
k:
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = v
	ar = w
	as = x
	at = y
	au = z
	av = B
t:
	if at == 0 {
		I = aq
		J = ar
		K = as
		L = au
		N = av
		goto u
	}
	C = aq
	D = ar
	E = as
	F = at
	G = au
	H = av
l:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	I = C
	J = D
	K = E
	L = G
	N = H
u:
	if K == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if I == 0 {
		O = J
		Y = L
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		O = J
		Y = L
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ == 0 {
		dT = I
		dU = J
		dV = L
		goto F
	}
	O = J
	Y = L
	goto b
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	R = eL
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	b3 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483645), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	if c == 0 {
		bD = 438
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+87)))
	if eP&16 != 0 {
		goto aP
	}
	b8 = 440
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[58])))
	i = Fn5192(m, eR)
	a = m.M
	if i == 0 {
		l = b8
		goto a
	}
	eS = m.G1
	a9 = 441
	aF = 0
	aG = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aG == aF {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eV = m.G27
	if eU == eV {
		q = aG
		goto aQ
	}
	b9 = Fn5241(m, aG, eT)
	a = m.M
	if b9 == 0 {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	q = b9
aQ:
	ca = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	eY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	S = Fn5278(m, b+80, 3, eY+48, cb<<25>>31+int32(uint32(cb)>>2)&7)
	a = m.M
	if S != 0 {
		goto aR
	}
	cc = 0
	ad = i
	ae = c
	af = cc
	ag = q
	ah = a9
	ai = aF
	aj = cc
	goto J
a:
	dE = m.G1
	Fn5199(m, dE+70174, l, dE+3164)
	a = m.M
	az = 0
	aA = c
	goto q
M:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	l = dD
	goto a
aS:
	Fn5250(m, ac)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		l = cL
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	dB = 446
	if dA != 0 {
		l = dB
		goto a
	}
	dC = ac
	dD = dB
	goto M
N:
	if bq == 0 {
		ak = c
		al = br
		am = bs
		an = bt
		ao = bu
		ap = bv
		goto s
	}
	ad = bq
	ae = c
	af = br
	ag = bs
	ah = bt
	ai = bu
	aj = bv
	goto J
aP:
	e2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[62])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cB == 0 {
		goto aT
	}
	e4 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	U = e4
aU:
	if U != 0 {
		goto aV
	}
	l = 443
	goto a
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e0 = m.G12
	if eZ == e0 {
		goto aW
	}
	T = i
	cj = b + 72
	ck = -2147483647
	aH = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	s = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[64])))
	if s == 0 {
		ct = T
		cu = S
		cv = aH
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cm + 1
aZ:
	ab = m.Env.PyObject_Vectorcall(m, T, cj, ck, s)
	a = m.M
	Fn5183(m, aH)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if ab != 0 {
		goto a0
	}
	bc = 0
	ct = bc
	cu = bc
	cv = bc
aY:
	cw = 0
	bq = ct
	br = cu
	bs = cw
	bt = 440
	bu = cv
	bv = cw
	goto N
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cg + 1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	T = ba
	cj = b + 68
	ck = 2
	aH = bb
	goto aX
a0:
	Fn5250(m, ab)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		l = b8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	cz = 440
	if cy == 0 {
		dC = ab
		dD = cz
		goto M
	}
	l = cz
	goto a
aT:
	e5 = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	U = e5
	goto aU
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e6 = m.G5
	e7 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[62])))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != e6 {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if cF == 0 {
		goto a4
	}
	e8 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, c)
	a = m.M
	cG = e8
a5:
	if 0 <= cG {
		goto U
	}
	l = 444
	goto a
x:
	fF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[62])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if c2 == 0 {
		goto a6
	}
	fH = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	f = fH
a7:
	c3 = 0
	c4 = 448
	if f != 0 {
		goto a8
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = c3
	goto k
U:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fy = m.G16
	fz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[65])))
	if cU == fy {
		goto ba
	}
	fA = m.G35
	if cU != fA {
		goto bb
	}
ba:
	fB = Fn5253(m, g, cV)
	a = m.M
	V = fB
bc:
	if V != 0 {
		goto bd
	}
	bh = 0
	C = bh
	D = c
	E = bh
	F = d
	G = 451
	H = bh
	goto l
a3:
	cH = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if cH == 0 {
		goto be
	}
	fa = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	t = fa
bf:
	if t != 0 {
		goto bg
	}
	l = 445
	goto a
a4:
	e9 = m.Env.PyObject_SetAttr(m, d, aI, c)
	a = m.M
	cG = e9
	goto a5
be:
	fb = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	t = fb
	goto bf
bg:
	cI = Fn5259(m, t, c)
	a = m.M
	if !(0 <= cI) {
		aw = t
		ax = c
		ay = 445
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if cI == 0 {
		goto U
	}
	cL = 446
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[58])))
	e = Fn5192(m, fd)
	a = m.M
	if e == 0 {
		l = cL
		goto a
	}
	fe = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[55])))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cN == 0 {
		goto bh
	}
	fg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fg
bi:
	bd = 447
	be = 0
	if r != 0 {
		goto bj
	}
	cO = 0
	C = cO
	D = c
	E = cO
	F = e
	G = bd
	H = be
	goto l
bh:
	fh = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fh
	goto bi
bj:
	fi = m.G1
	aJ = m.Env.PyObject_Repr(m, r)
	a = m.M
	if aJ == 0 {
		C = 0
		D = c
		E = r
		F = e
		G = bd
		H = be
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[59])))
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fl = m.G27
	if fk == fl {
		j = aJ
		goto W
	}
	cP = Fn5241(m, aJ, fj)
	a = m.M
	if cP != 0 {
		j = cP
		goto W
	}
	C = 0
	D = c
	E = r
	F = e
	G = bd
	H = be
	goto l
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = m.G27
	if bf != fm {
		goto bk
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		k = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
	k = c
	goto x
bk:
	fn = m.G26
	if bf != fn {
		goto bl
	}
	fo = m.G26
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
	fq = m.T0[fp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aK = fq
Y:
	if aK != 0 {
		k = aK
		goto x
	}
	bg = 0
	v = bg
	w = c
	x = bg
	y = e
	z = 448
	A = j
	B = bg
	goto k
bl:
	fr = m.G10
	if bf == fr {
		fs = m.G10
		ft = *(*int32)(unsafe.Add(a, uint32(fs)+44))
		fu = m.T0[ft].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aK = fu
		goto Y
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[59])))
	fx = m.Env.PyObject_Format(m, c, fw)
	a = m.M
	aK = fx
	goto Y
bb:
	fC = m.Env.PyObject_GetItem(m, g, cV)
	a = m.M
	V = fC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cW = m.Env.PyObject_VectorcallMethod(m, fE, b+80, int32(-2147483645), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	if cW != 0 {
		az = cW
		aA = c
		goto q
	}
	l = 451
	goto a
a6:
	fI = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	f = fI
	goto a7
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fJ = m.G27
	if bi != fJ {
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c5 <= 1073741823 {
		goto bn
	}
	n = f
y:
	aN = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	aO = 7
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = 25
	bl = 31
	bm = 2
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn5278(m, b+80, aO, f0+f1+f2+52, c9<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c9)>>(uint(bm)%32))&aO|(c8<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c8)>>(uint(bm)%32))&aO)|(da<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(da)>>(uint(bm)%32))&aO))
	a = m.M
	if W != 0 {
		goto bo
	}
	v = n
	w = c
	x = k
	y = e
	z = 447
	A = j
	B = c3
	goto k
ab:
	if 1073741823 < bj {
		n = aM
		goto y
	}
	c7 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		n = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = aM
	goto y
bm:
	fK = m.G26
	if bi != fK {
		goto bp
	}
	fL = m.G26
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aL = fN
ac:
	if aL != 0 {
		goto bq
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = f
	goto k
bn:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	aM = f
	bj = c6
	goto ab
bp:
	fO = m.G10
	if bi == fO {
		fP = m.G10
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aL = fR
		goto ac
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[59])))
	fU = m.Env.PyObject_Format(m, f, fT)
	a = m.M
	aL = fU
	goto ac
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = aL
	bj = fV
	goto ab
bo:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G12
	if f3 == f4 {
		goto br
	}
	aP = 0
	dl = b + 72
	X = e
	dm = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	dn = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	u = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[64])))
	if u != 0 {
		goto bt
	}
	dv = aP
	dw = X
	dx = W
bu:
	dy = 0
	bq = dv
	br = dy
	bs = dw
	bt = 446
	bu = dy
	bv = dx
	goto N
br:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dh {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dh + 1
bv:
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aP = bo
	dl = b + 68
	X = bn
	dm = 2
	goto bs
bt:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
bx:
	ac = m.Env.PyObject_Vectorcall(m, X, dl, dm, u)
	a = m.M
	Fn5183(m, aP)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	if ac != 0 {
		goto aS
	}
	bp = 0
	dv = bp
	dw = bp
	dx = bp
	goto bu
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fE = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 18590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 27635
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ap+124861, b+16)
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
	Fn5700(m, dX+18554, 318, dX+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 18590
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 27635
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, ay+124861, b+48)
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
	d5 = Fn5903(m, l3, ba, b+80, b+104, l2, ao, d4+18590)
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
	d0 = Fn5903(m, l3, ba, b+80, b+104, l2, ao, dZ+18590)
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
	Fn5700(m, dG+18554, D, dG+3818)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[74])))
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
	br = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[75])))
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
	ex = m.Env.PyErr_Format(m, ew, eu+65850, b)
	a = m.M
	a6 = B
	goto s
aK:
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[76])))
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
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[77])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[78])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[79])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[80])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[81])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[78])))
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
	b8 = Fn5703(m, aR)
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
	eX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[79])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[82])))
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
	j = Fn5687(m, I, b+80|4, -2147483648)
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
	ch = Fn5703(m, aS)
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
	ff = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	V = Fn5912(m, b+80, 3, fh+132, co<<25>>31+int32(uint32(co)>>2)&7)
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[85])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[79])))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[86])))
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
	as = Fn5687(m, ag, cz, cA)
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[87])))
	C = Fn5681(m, fq)
	a = m.M
	if C == 0 {
		c8 = at
		goto ae
	}
	fr = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[88])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fx
	J = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[90])))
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
	Fn5650(m, au)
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
	cu = Fn5703(m, aV)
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[74])))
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
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dZ
	fU = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as + 23449
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as + 27635
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, as+124861, c+48)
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
	Fn5700(m, dX+23398, 2500, dX+3818)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK + 23449
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aK + 27635
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aK+124861, c+80)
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
	Fn5700(m, bB+23398, 2502, bB+3818)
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
	d6 = Fn5903(m, l3, bq, c+104, c+120, l2, ar, d5+23449)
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
	d1 = Fn5903(m, l3, bq, c+104, c+120, l2, ar, d0+23449)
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
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	aV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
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
	Fn5700(m, dH+23398, Y, dH+3818)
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
	bF = Fn5703(m, aV)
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
	fM = Fn5919(m)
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
	eq = Fn5724(m, bU, ep)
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
	ex = m.Env.PyErr_Format(m, ew, eu+124945, c)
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
	b8 = 27635
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 + b8
	ey = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, b7+53039, c+16)
	a = m.M
	r = g
	w = h
	x = i
	y = f
	z = d
	A = b6
	goto a
a9:
	b8 = 125320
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
	eD = Fn5922(m, eC, 2)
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
	af = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[94])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[95])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[78])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[96])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[97])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[98])))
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
	al = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[99])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[100])))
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
	dr = 27635
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq + dr
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, dq+53039, c+32)
	a = m.M
	bj = 0
	bk = dp
	bl = bi
	goto D
bL:
	dr = 125320
	goto bM
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dT
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 48127
	d4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	bm = B + 6745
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
	bo = B + 27635
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, B+124861, b)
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
	Fn6750(m, br+48091, 113, br+2011)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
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
	Fn6750(m, dF+48091, L, dF+2011)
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
	Fn6750(m, bl+48091, 126, bl+2011)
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
	dV = Fn6833(m, l3, l1+l2<<2, b+96, b+88, l2, ay, dU+48127)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 48127
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 125320
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aj+124861, b+64)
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
	bm = B + 7219
	goto ax
ay:
	bn = 1
	goto az
aA:
	bo = B + 125320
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
	bz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[105])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[106])))
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+64))
	if bC == 0 {
		goto aT
	}
	bD = 140
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+12782)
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
	m.Env.PyErr_SetString(m, ep, en+51519)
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
	eL = m.Env.PyErr_Format(m, eK, eI+125165, b+32)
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
	e9 = m.Env.PyErr_Format(m, e8, e6+125165, b+48)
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
	dm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[107])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[108])))
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[109])))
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
	Q = Fn6749(m, P, cM, cL)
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
	fu = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[108])))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[110])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[108])))
	aS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[111])))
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
	fk = Fn6773(m, ct, fj)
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
	cG = Fn6752(m, aO)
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
	cU = Fn6752(m, aR)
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
	cY = Fn6752(m, aS)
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
	fG = m.Env.Py_EnterRecursiveCall(m, fF+12782)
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
	m.Env.PyErr_SetString(m, fK, fI+51519)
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
	dd = Fn6749(m, V, dc, db)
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
func Fn8972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bd, eb, ak, be, aC, bf, aD, bg, ec, ed, aE, bh, aF, bi int32
	var al, ee, ef, eg, eh, ei, bj, aG, aH, bk, ej, bl, bm, aI, G, H int32
	var ek, el, em, en, bn, c, i, P, d, bo, bp, eo, ep, eq, bq, br int32
	var er, es, et, eu, bs, ev, bt, ew, ex, k, ey, Q, ez, eA, aJ, eB int32
	var eC, eD, C, eE, eF, eG, eH, eI, aK, bu, bv, bw, bx, D, eJ, R int32
	var by, bz, am, bA, bB, eK, eL, bC, e, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, eM, eN, bN, f, bO, bP, bQ, bR, eO, eP, bS, g, bT int32
	var bU, aL, aM, aN, aO, aP, bV, bW, eQ, eR, bX, h, bY, bZ, z, b0 int32
	var b1, eS, aQ, eT, S, b2, b3, eU, eV, eW, b4, E, eX, b5, eY, b6 int32
	var eZ, e0, j, b7, an, aR, b8, b9, e1, ca, cb, cc, e2, e3, cd, e4 int32
	var I, ce, e5, e6, cf, e7, cg, ch, ci, e8, cj, A, e9, fa, ck, fb int32
	var fc, fd, fe, cl, ff, J, fg, fh, cm, fi, fj, cn, aS, fk, fl, co int32
	var fm, fn, fo, fp, cp, fq, K, fr, fs, cq, ft, fu, cr, aT, fv, cs int32
	var ct, cu, fw, fx, cv, fy, L, fz, fA, cw, fB, fC, T, fD, fE, aU int32
	var aV, cx, cy, cz, cA, N, ao, cB, cC, fF, U, cD, V, cE, cF, aW int32
	var cG, cH, aX, cI, cJ, aY, cK, cL, aZ, cM, cN, cO, cP, a0, cQ, cR int32
	var cS, cT, fG, fH, a1, cU, cV, cW, cX, cY, cZ, F, c0, c1, fI, c2 int32
	var c3, fJ, fK, fL, c4, c5, c6, c7, O, a2, a3, a4, a5, c8, c9, da int32
	var db, dc, dd, de, df, a6, a7, a8, dg, dh, di, dj, a9, dk, B, y int32
	var l, n, o, p, q, r, s, t, u, v, w, x, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, W, X, Y, Z, aa, ab int32
	var ap, aq, ar, as, ac, ba, at, dz, dA, au, dB, dC, av, dD, dE, aw int32
	var dF, dG, dH, fM, bb, dI, dJ, bc, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, ad, ae, af, ag, ah, dT, dU, dV, dW, dX, dY, dZ, d0, ax, d1 int32
	var d2, ay, d3, d4, ai, az, fN, fO, fP, aA, d5, d6, aB, d7, d8, d9 int32
	var aj int32
	var fQ int64
	_, _ = eg, fP
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bd = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	fQ = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	if l3 == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto A
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto B
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 79930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27635
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+124861, b)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	d9 = m.G1
	Fn8765(m, d9+79890, 691, d9+3787)
	a = m.M
	aj = 0
f:
	m.G0 = b + 112
	return aj
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 79930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27635
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, az+124861, b+32)
	a = m.M
	goto d
av:
	ai = G + 2
	goto b
aw:
	ai = G + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ax
	}
	bH = 0
	bI = P
	bJ = 701
ay:
	bK = 0
	aL = bH
	aM = bK
	aN = bK
	aO = bI
	aP = bJ
C:
	ap = aL
	aq = aM
	ar = aN
	as = 0
	ac = aO
	ba = aP
D:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dH = m.G1
	Fn8765(m, dH+79890, ba, dH+3787)
	a = m.M
	if ac != 0 {
		goto az
	}
	ad = ap
	ae = aq
	af = ar
	ag = as
	ah = 0
aA:
	if ad == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	if af == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto s
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		aj = ah
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d3 {
		aj = ah
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4
	if d4 != 0 {
		aj = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aj = ah
	goto f
E:
	bj = (2 - l2) & 3
	if bj == 0 {
		aI = l2
		goto aB
	}
	aG = l2
	aH = b + 56 + l2<<2
	bk = bj
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ej == 0 {
		ai = aG
		goto b
	}
	bl = aG + 1
	bm = bk + -1
	if bm != 0 {
		aG = bl
		aH = aH + 4
		bk = bm
		goto aC
	}
	aI = bl
aB:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aI
	H = b + 56 + aI<<2
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(H)))
	if ek == 0 {
		ai = G
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if el != 0 {
		goto aE
	}
	ai = G + 1
	goto b
as:
	eh = m.G1
	ei = Fn8903(m, l3, be, b+64, b+56, l2, ak, eh+79930)
	a = m.M
	if ei < 0 {
		goto d
	}
	goto E
A:
	if l2 != 2 {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto g
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	ec = m.G1
	ed = Fn8903(m, l3, be, b+64, b+56, l2, ak, ec+79930)
	a = m.M
	if ed < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
at:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto B
aE:
	em = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if em == 0 {
		goto av
	}
	en = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if en == 0 {
		goto aw
	}
	bn = G + 4
	if bn != 2 {
		G = bn
		H = H + 16
		goto aD
	}
	goto g
F:
	ad = dO
	ae = dP
	af = dQ
	ag = dR
	ah = dS
	goto aA
G:
	if 1073741823 < bc {
		goto H
	}
	dN = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
H:
	dO = dM
	dP = dK
	dQ = dL
	dR = dI
	dS = dJ
	goto F
c:
	ap = ab
	aq = Z
	ar = aa
	as = X
	ac = W
	ba = Y
	goto D
a:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if p == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto v
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if l == 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = n
	X = q
	Y = u
	Z = v
	aa = w
	ab = x
	goto c
J:
	B = 0
	y = d
	l = B
	n = B
	o = B
	p = B
	q = dk
	r = B
	s = B
	t = B
	u = 701
	v = B
	w = B
	x = B
	goto a
K:
	a9 = 0
	y = z
	l = a9
	n = d
	o = a9
	p = dg
	q = h
	r = dh
	s = di
	t = a9
	u = dj
	v = g
	w = f
	x = e
	goto a
y:
	dg = a6
	dh = a7
	di = 0
	dj = a8
	goto K
L:
	a6 = 0
	a7 = i
	a8 = 710
	goto y
M:
	y = z
	l = j
	n = d
	o = A
	p = de
	q = h
	r = i
	s = df
	t = 0
	u = 712
	v = g
	w = f
	x = e
	goto a
N:
	y = z
	l = j
	n = d
	o = A
	p = dc
	q = h
	r = i
	s = dd
	t = 0
	u = 713
	v = g
	w = f
	x = e
	goto a
O:
	db = 0
	y = z
	l = j
	n = d
	o = A
	p = da
	q = h
	r = i
	s = db
	t = db
	u = 714
	v = g
	w = f
	x = e
	goto a
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c8 <= 1073741823 {
		goto aJ
	}
	dO = a5
	dP = a3
	dQ = a4
	dR = a2
	dS = O
	goto F
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aL:
	bW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bX = 0
	h = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483646), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if h != 0 {
		goto aM
	}
	ap = e
	aq = g
	ar = f
	as = bX
	ac = d
	ba = 706
	goto D
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
aO:
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bN = 0
	f = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if f != 0 {
		goto aP
	}
	aL = e
	aM = 0
	aN = bN
	aO = d
	aP = 704
	goto C
ax:
	bo = 0
	bp = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[117])))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	eq = m.Env.PyDict_SetItem(m, d, eo, ep)
	a = m.M
	if eq < bo {
		dk = bo
		goto J
	}
	bq = 0
	br = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[119])))
	es = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
	et = m.Env.PyDict_SetItem(m, d, er, es)
	a = m.M
	if et < bq {
		dk = bq
		goto J
	}
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[121])))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bt == 0 {
		goto aQ
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, i, bs)
	a = m.M
	k = ew
aR:
	if k != 0 {
		goto aS
	}
	bF = 0
	bG = 702
aT:
	bH = bF
	bI = d
	bJ = bG
	goto ay
aQ:
	ex = m.Env.PyObject_GetAttr(m, i, bs)
	a = m.M
	k = ex
	goto aR
aS:
	ey = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[122])))
	ez = m.G5
	if Q != ez {
		goto aU
	}
	eA = m.G5
	if k != eA {
		goto h
	}
	R = 1
i:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	if R != 0 {
		goto aV
	}
	am = 0
	O = d
	a2 = am
	a3 = am
	a4 = am
	a5 = am
	goto P
aW:
	eJ = m.Env.PyUnicode_Equal(m, k, Q)
	a = m.M
	R = base.B2i32(eJ != 0)
	goto i
h:
	C = m.Env.PyObject_RichCompare(m, k, Q, int32(2))
	a = m.M
	if C != 0 {
		goto aX
	}
	bx = 0
aY:
	D = 0
	y = k
	l = D
	n = d
	o = D
	p = D
	q = bx
	r = D
	s = D
	t = D
	u = 702
	v = D
	w = D
	x = D
	goto a
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G10
	if aJ == eB {
		goto h
	}
	eC = m.G26
	if aJ != eC {
		goto aZ
	}
	if k != Q {
		goto h
	}
	R = 1
	goto i
aZ:
	eD = m.G27
	if aJ != eD {
		goto h
	}
	if k != Q {
		goto aW
	}
	R = 1
	goto i
aX:
	eE = m.G18
	if C == eE {
		goto T
	}
	eF = m.G17
	if C == eF {
		goto T
	}
	eG = m.G5
	if C != eG {
		goto a0
	}
T:
	eH = m.G18
	aK = base.B2i32(C == eH)
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	bw = 0
	if bw <= aK {
		R = aK
		goto i
	}
	bx = bw
	goto aY
a0:
	eI = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	aK = eI
	goto a1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
a2:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bC = 0
	e = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if e != 0 {
		goto aN
	}
	bF = bC
	bG = 703
	goto aT
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
a3:
	bR = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = 0
	g = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if g != 0 {
		goto aK
	}
	aL = e
	aM = bS
	aN = f
	aO = d
	aP = 705
	goto C
aM:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		W = d
		X = h
		Y = 708
		Z = g
		aa = f
		ab = e
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
a4:
	b1 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[125])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[126])))
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aQ, eT)
	a = m.M
	if S == 0 {
		goto a5
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		E = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b2 + 1
	E = S
X:
	eX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[127])))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b6 == 0 {
		goto a6
	}
	eZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, E, b5)
	a = m.M
	j = eZ
a7:
	b7 = 710
	an = 0
	if j != 0 {
		goto a8
	}
	aR = 0
	y = z
	l = aR
	n = d
	o = E
	p = an
	q = h
	r = i
	s = aR
	t = aR
	u = b7
	v = g
	w = f
	x = e
	goto a
a5:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a9
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b3, eV)
	a = m.M
	if eW == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b4 = Fn8768(m, aQ)
	a = m.M
	if b4 == 0 {
		goto L
	}
	E = b4
	goto X
a6:
	e0 = m.Env.PyObject_GetAttr(m, E, b5)
	a = m.M
	j = e0
	goto a7
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	e1 = m.G5
	if e != e1 {
		goto ba
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		A = ca
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	A = cc
Z:
	e9 = m.G5
	if f != e9 {
		goto bb
	}
	fa = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ck {
		goto bc
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = ck + 1
bc:
	fc = m.G5
	aS = fc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	fk = m.G5
	if g != fk {
		goto be
	}
	fl = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < co {
		goto bf
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = co + 1
bf:
	fn = m.G5
	aT = fn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	fv = m.G5
	if h != fv {
		goto bh
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		T = cs
		goto z
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	T = cu
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = m.G12
	if fD == fE {
		goto bi
	}
	N = j
	ao = 0
	cB = b + 64 | 4
	cC = -2147483648
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	fF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if U == 0 {
		cQ = N
		cR = A
		cS = ao
		goto bk
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
bl:
	V = m.Env.PyObject_Vectorcall(m, N, cB, cC, U)
	a = m.M
	Fn8733(m, ao)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if V != 0 {
		goto bm
	}
	a0 = 0
	cQ = a0
	cR = a0
	cS = a0
bk:
	cT = 0
	y = z
	l = cQ
	n = d
	o = cR
	p = cT
	q = h
	r = i
	s = cT
	t = cS
	u = b7
	v = g
	w = f
	x = e
	goto a
ba:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = m.G10
	if e2 != e3 {
		goto bn
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		I = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
	I = e
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto bo
	}
	ce = 0
	cg = ce
	ch = ce
bp:
	ci = 0
	y = z
	l = j
	n = d
	o = ci
	p = cg
	q = h
	r = i
	s = ch
	t = ci
	u = 711
	v = g
	w = f
	x = e
	goto a
bn:
	e4 = Fn8973(m, e)
	a = m.M
	I = e4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	A = cj
	goto Z
bq:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = e8
	goto ah
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = m.G10
	if e5 == e6 {
		cj = I
		goto ah
	}
	cf = 0
	e7 = Fn8974(m, b+108)
	a = m.M
	if cf <= e7 {
		goto bq
	}
	cg = 0
	ch = cf
	goto bp
bb:
	fd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fe = m.G10
	if fd != fe {
		goto br
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		J = f
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
	J = f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto bs
	}
	de = an
	df = 0
	goto M
br:
	ff = Fn8973(m, f)
	a = m.M
	J = ff
	goto ai
bs:
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fh = m.G10
	if fg == fh {
		cn = J
		goto aj
	}
	cm = 0
	fi = Fn8974(m, b+104)
	a = m.M
	if cm <= fi {
		goto bt
	}
	de = 0
	df = cm
	goto M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = cn
	goto bd
bt:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = fj
	goto aj
be:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G10
	if fo != fp {
		goto bu
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		K = g
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cp + 1
	K = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	if K != 0 {
		goto bv
	}
	dc = an
	dd = 0
	goto N
bu:
	fq = Fn8973(m, g)
	a = m.M
	K = fq
	goto ak
bv:
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fs = m.G10
	if fr == fs {
		cr = K
		goto al
	}
	cq = 0
	ft = Fn8974(m, b+100)
	a = m.M
	if cq <= ft {
		goto bw
	}
	dc = 0
	dd = cq
	goto N
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aT = cr
	goto bg
bw:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cr = fu
	goto al
bh:
	fw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fx = m.G10
	if fw != fx {
		goto bx
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		L = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cv + 1
	L = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if L == 0 {
		da = an
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fA = m.G10
	if fz == fA {
		T = L
		goto z
	}
	cw = 0
	fB = Fn8974(m, b+96)
	a = m.M
	if fB < cw {
		da = cw
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = fC
	goto z
bx:
	fy = Fn8973(m, h)
	a = m.M
	L = fy
	goto am
bi:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
by:
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cy + 1
bz:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	N = aU
	ao = aV
	cB = b + 64
	cC = 1
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a1 = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto ao
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	cY = 0
	if a1 == 0 {
		a6 = 0
		a7 = cY
		a8 = 709
		goto y
	}
	cZ = 708
	F = m.Env.PyList_New(m, int32(2))
	a = m.M
	if F == 0 {
		a6 = a1
		a7 = cY
		a8 = cZ
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		c2 = c0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = fI
bA:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = d
	c3 = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	fL = m.Env.PyDict_SetItem(m, z, fK, F)
	a = m.M
	if !(c3 <= fL) {
		dg = c3
		dh = 0
		di = F
		dj = cZ
		goto K
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	O = z
	a2 = h
	a3 = g
	a4 = f
	a5 = e
	goto P
aJ:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	bb = O
	dI = a2
	dJ = O
	bc = c9
	dK = a3
	dL = a4
	dM = a5
	goto G
az:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = ac
	dI = as
	dJ = 0
	bc = fM
	dK = aq
	dL = ar
	dM = ap
	goto G
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 64056
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ah+124861, b)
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
	Fn8765(m, dL+64016, 1688, dL+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 64056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27635
	fs = m.G15
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, ay+124861, b+32)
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
	bo = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[117])))
	if bn == dZ {
		goto aw
	}
	d1 = m.G35
	if bn != d1 {
		goto ax
	}
aw:
	d2 = Fn8924(m, d, bo)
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
	Fn8765(m, dq+64016, o, dq+3787)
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
	dT = Fn8903(m, l3, bc, b+64, b+80, l2, ag, dS+64056)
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
	dO = Fn8903(m, l3, bc, b+64, b+80, l2, ag, dN+64056)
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
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[115])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[121])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[122])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[135])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[136])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[137])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[115])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[135])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[125])))
	if cc&33554432 == 0 {
		goto bl
	}
	eY = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[139])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	f = Fn8758(m, U, co, cp)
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
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[141])))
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
	am = Fn8758(m, W, cJ, cK)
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
	cj = Fn8768(m, aU)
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
	cE = Fn8768(m, aX)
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
	ap = Fn8897(m, h, c5, c5)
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
	fm = Fn8789(m, cX, fl)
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
	X = Fn8897(m, h, a5, a5)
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
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	e3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 81073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 27635
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+124861, b+16)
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
	Fn8765(m, dB+81033, 1754, dB+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 81073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 27635
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+124861, b+48)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[142])))
	if a2 == dV {
		goto ap
	}
	dX = m.G35
	if a2 != dX {
		goto aq
	}
ap:
	dY = Fn8924(m, z, a3)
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
	Fn8765(m, dm+81033, df, dm+3787)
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
	dK = Fn8903(m, l3, aO, b+80, b+72, l2, W, dJ+81073)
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
	dF = Fn8903(m, l3, aO, b+80, b+72, l2, W, dE+81073)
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
	a1 = Fn8768(m, aB)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	d4 = Fn8758(m, J, a9, ba)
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
	bn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[144])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[145])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[146])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[147])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[148])))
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
	L = Fn8758(m, K, bK, bL)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[149])))
	if b0 == en {
		goto a6
	}
	ep = m.G35
	if b0 != ep {
		goto a7
	}
a6:
	eq = Fn8924(m, z, b1)
	a = m.M
	B = eq
a8:
	if B == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[150])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 79878
	eV = m.G41
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cY+9038, b)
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
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12782)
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
	m.Env.PyErr_SetString(m, eQ, eO+51519)
	a = m.M
aa:
	H = 0
	goto W
h:
	ci = m.G1
	Fn8765(m, ci+81033, 1769, ci+3787)
	a = m.M
	Fn8918(m, ae, b+108, b+104, b+100)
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
	Fn8790(m, eK, D, E, F)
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
	eA = m.Env.Py_EnterRecursiveCall(m, ez+12782)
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
	m.Env.PyErr_SetString(m, eE, eC+51519)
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[152])))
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
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dX, b, v, dY, aX, aY, bk, dZ, d0, H, aq, d1, d2, d3, ar int32
	var bl, f, T, d4, d5, d6, as, d7, d8, d9, bm, bn, at, ea, eb, ec int32
	var ed, Y, bo, Z, aZ, bp, bq, br, bs, ee, a0, ef, aa, bt, bu, eg int32
	var eh, ei, bv, w, ej, ek, au, a1, bw, bx, by, bz, ab, bA, bB, bC int32
	var bD, t, av, bE, bF, aw, bG, bH, el, em, en, eo, bI, bJ, bK, bL int32
	var bM, ep, bN, eq, bO, er, es, x, a2, bP, ax, bQ, et, bR, bS, ac int32
	var eu, ev, bT, bU, bV, bW, y, bX, ad, ay, az, aA, aB, ew, c, ex int32
	var bY, aC, bZ, b0, b1, b2, b3, b4, b5, b6, ey, ez, a3, eA, eB, eC int32
	var b7, ae, b8, b9, ca, cb, eD, eE, cc, u, cd, ce, cf, eF, eG, eH int32
	var eI, cg, ch, ci, cj, ck, aD, eJ, eK, aE, eL, eM, af, ag, cl, cm int32
	var eN, cn, eO, co, eP, eQ, e, d, cp, cq, eR, cr, eS, cs, eT, eU int32
	var g, aF, aG, eV, ct, eW, eX, eY, cu, eZ, e0, cv, e1, cw, cx, cy int32
	var cz, I, cA, cB, e2, e3, a4, a5, cC, cD, e4, aH, aI, ah, a6, a7 int32
	var z, cE, cF, cG, cH, a8, i, j, e5, U, cI, cJ, cK, J, cL, cM int32
	var cN, cO, cP, e6, aJ, e7, aK, cQ, cR, e8, e9, fa, fb, fc, fd, cS int32
	var fe, ff, fg, fh, fi, a9, cT, ba, cU, ai, B, cV, fj, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, fk, bb, fl, aj, c5, c6, fm, fn, fo, c7 int32
	var bc, c8, C, fp, c9, fq, da, fr, fs, D, E, db, bd, ft, fu, fv int32
	var fw, fx, fy, dc, dd, de, fz, fA, aL, be, df, dg, dh, di, V, dj int32
	var ak, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, bf, al, am, an, du int32
	var dv, dw, dx, k, h, l, n, dy, dz, bg, bh, F, G, bi, o, p int32
	var q, r, s, dA, aM, aN, aO, aP, aQ, aR, dB, dC, K, L, N, O int32
	var P, dD, dE, Q, R, A, W, aS, dF, dG, dH, dI, dJ, bj, aT, aU int32
	var aV, dK, dL, X, S, dM, dN, aW, dO, dP, dQ, dR, dS, dT, dU, ao int32
	var fB, dV, dW int64
	_, _, _, _, _, _, _ = d3, d9, eu, eE, eY, fd, fi
	ap = 0
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == ap {
		ao = ap
		goto f
	}
	dY = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fB
	if l3 == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 12234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 125320
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, as+124861, b+32)
	a = m.M
d:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	dU = m.G1
	Fn9941(m, dU+12206, 22, dU+2356)
	a = m.M
	ao = ap
f:
	m.G0 = b + 112
	return ao
g:
	if S == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		ao = X
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		ao = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ao = X
	goto f
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		X = aU
		S = aV
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		X = aU
		S = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	X = aU
	S = aV
	goto g
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	dJ = m.G1
	Fn9941(m, dJ+12206, W, dJ+2356)
	a = m.M
	bj = 0
	if Q == bj {
		X = bj
		S = R
		goto g
	}
	aT = Q
	aU = bj
	aV = R
	goto C
h:
	if K == 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = L
	R = N
	A = O
	W = P
	goto e
D:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	K = aN
	L = aO
	N = aP
	O = aQ
	P = aR
	goto h
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA == 0 {
		K = o
		L = p
		N = q
		O = r
		P = s
		goto h
	}
	aM = dA
	aN = o
	aO = p
	aP = q
	aQ = r
	aR = s
	goto D
c:
	bi = 0
	o = bi
	p = F
	q = bi
	r = bi
	s = G
	goto b
an:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[155])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if aa == br {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		w = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
	w = aa
E:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = m.G12
	if ej == ek {
		goto ap
	}
	ab = w
	bA = 0
	bB = b + 92
	bC = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bD = 0
	t = Fn9965(m, ab, bB, bC, bD)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	if t != 0 {
		goto ar
	}
	bg = 41
G:
	bh = 0
	o = bh
	p = bh
	q = bh
	r = aw
	s = bg
	goto b
as:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Y = Fn9965(m, ed, b+92, -2147483647, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if Y != 0 {
		goto at
	}
	bo = 0
	Q = at
	R = bo
	A = bo
	W = 36
	goto e
au:
	if H == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
p:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[157])))
	d6 = m.Env.PyObject_HasAttrWithError(m, f, d5)
	a = m.M
	switch d6 + 1 {
	case 0:
		o = T
		p = T
		q = T
		r = T
		s = 35
		goto b
	case 1:
		goto as
	default:
		goto an
	}
z:
	if l2 != 1 {
		goto am
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	f = ar
	goto p
A:
	dZ = m.G1
	d0 = Fn10018(m, l3, l1+l2<<2, b+88, v, b+84, l2, aX, dZ+12234, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		f = H
		goto p
	}
	if H != 0 {
		f = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 12234
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 125320
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aq+124861, b+64)
	a = m.M
	goto d
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	goto A
at:
	Z = 0
	Fn9974(m, Y, Z, Z)
	a = m.M
	aZ = 36
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		F = Z
		G = aZ
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	if bq != 0 {
		F = Z
		G = aZ
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = Z
	G = aZ
	goto c
H:
	F = 0
	G = 41
	goto c
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto ax
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bu, eh)
	a = m.M
	if ei == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bv = Fn9943(m, a0)
	a = m.M
	if bv == 0 {
		goto H
	}
	w = bv
	goto E
ap:
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
az:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ab = a1
	bA = au
	bB = b + 88
	bC = 2
	goto aq
ar:
	el = m.G18
	if t == el {
		goto J
	}
	em = m.G17
	if t == em {
		goto J
	}
	en = m.G5
	if t != en {
		goto aA
	}
J:
	eo = m.G18
	bK = base.B2i32(t == eo)
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if bK == 0 {
		goto L
	}
	ep = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[158])))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bO == 0 {
		goto aC
	}
	er = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, f, bN)
	a = m.M
	x = er
aD:
	a2 = 42
	if x == 0 {
		bg = a2
		goto G
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[159])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[160])))
	if bQ < 1 {
		goto M
	}
	et = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if et != 16 {
		goto M
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[160]))) = bS
	ac = *(*int32)(unsafe.Add(a, uint32(bR+1048852+bS<<2)+436))
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(ac))) = dV
	eu = m.Env.PyObject_Init(m, ac, ax)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	y = ac
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 1
aF:
	ad = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	az = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[165])))
	c = m.Env.X_PyObject_GC_New(m, ew)
	a = m.M
	if c == 0 {
		ae = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	ex = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ex + 5488
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bY + 1
aG:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aC)
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	if az == aC {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bZ + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	if aA == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	if ay == 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	if aB == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ez)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	if ey == a3 {
		goto aH
	}
	eA = m.G1
	eB = m.G9
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+54900)
	a = m.M
	b7 = 0
	o = c
	p = a3
	q = b7
	r = b7
	s = a2
	goto b
a:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto T
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	o = k
	p = 0
	q = l
	r = aw
	s = n
	goto b
aA:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aB
	}
	k = 0
	h = t
	l = bI
	n = 41
	goto a
L:
	eN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[157])))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if co == 0 {
		goto aI
	}
	eP = m.T0[co].(func(*base.Module, int32, int32) int32)(m, f, cn)
	a = m.M
	e = eP
aJ:
	if e != 0 {
		goto aK
	}
	bg = 49
	goto G
aC:
	es = m.Env.PyObject_GetAttr(m, f, bN)
	a = m.M
	x = es
	goto aD
aH:
	eD = m.G5
	eE = Fn9956(m, c, eD, b+88)
	a = m.M
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cc)
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u != 0 {
		goto aL
	}
	cd = 0
	o = c
	p = cd
	q = cc
	r = cd
	s = a2
	goto b
q:
	b8 = 42
	b9 = m.G1
	Fn9941(m, b9+32864, b8, b9+2356)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	k = 0
	h = x
	l = 0
	n = b8
	goto a
M:
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+152))
	bT = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, ax, 0)
	a = m.M
	if bT != 0 {
		y = bT
		goto aE
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ae = bU
		goto q
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ae = bW
	goto q
aL:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	eF = m.G18
	if u == eF {
		goto W
	}
	eG = m.G17
	if u == eG {
		goto W
	}
	eH = m.G5
	if u != eH {
		goto aM
	}
W:
	eI = m.G18
	ci = base.B2i32(u == eI)
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ci == 0 {
		goto L
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	aE = 44
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	af = Fn9965(m, eM, b+92, -2147483647, aD)
	a = m.M
	if af == aD {
		F = aD
		G = aE
		goto c
	}
	ag = 0
	Fn9974(m, af, ag, ag)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		F = ag
		G = aE
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		F = ag
		G = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = ag
	G = aE
	goto c
aM:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aN
	}
	k = 0
	h = u
	l = cg
	n = 42
	goto a
aI:
	eQ = m.Env.PyObject_GetAttr(m, f, cn)
	a = m.M
	e = eQ
	goto aJ
aK:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		cp = 0
		o = cp
		p = cp
		q = e
		r = aw
		s = 50
		goto b
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	eR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[158])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cs == cq {
		goto aO
	}
	eT = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	g = eT
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aF = 0
	aG = 52
	if g == aF {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	eV = m.G5
	if g != eV {
		goto aQ
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 20102
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ct+125025, b)
	a = m.M
	k = aF
	h = d
	l = e
	n = aG
	goto a
aO:
	eU = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	g = eU
	goto aP
aQ:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eZ = m.G16
	e0 = m.G1
	if cu == eZ {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[167])))
	e1 = m.G35
	if cu != e1 {
		goto aS
	}
aR:
	cw = m.Env.PyDict_Size(m, g)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if cx <= 1073741823 {
		goto aT
	}
	ah = g
	a6 = cw
	a7 = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	z = ah
	cE = a6
	cF = a7
aU:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	i = a8
	j = a8
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = Fn10027(m, z, cE, b+104, b+100, b+108, cF)
	a = m.M
	switch e5 + 1 {
	case 0:
		al = i
		am = j
		an = 52
		goto aa
	case 1:
		goto aV
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == cK {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto t
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.Env.PySequence_Contains(m, e, U)
	a = m.M
	if cO < cN {
		goto i
	}
	if cO != 1 {
		goto aW
	}
	cP = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[154])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[168])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if aK == 0 {
		goto aX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cQ < 1073741824 {
		ba = aK
		cU = cQ
		goto ab
	}
	ai = aK
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fj = m.Env.PyDict_SetItem(m, d, U, B)
	a = m.M
	if fj != 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		i = J
		j = U
		goto r
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		i = J
		j = U
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = J
	j = U
	goto r
ac:
	z = I
	cE = 0
	cF = cz
	goto aU
aS:
	if cv == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cz = 0
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+88, int32(-2147483647), cz)
	a = m.M
	if I != 0 {
		goto a0
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	k = cA
	h = d
	l = e
	n = aG
	goto a
aT:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + cy
	ah = g
	a6 = cw
	a7 = cy
	goto Y
j:
	ah = aH
	a6 = aI
	a7 = 0
	goto Y
aZ:
	e4 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	aH = e4
	aI = 0
	goto j
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e2 = m.G13
	if cB == e2 {
		goto ac
	}
	e3 = m.G14
	if cB == e3 {
		goto ac
	}
	a4 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	a5 = 0
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		aH = a4
		aI = a5
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		aH = a4
		aI = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aH = a4
	aI = a5
	goto j
aa:
	if am == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al != 0 {
		goto a1
	}
	k = z
	h = d
	l = e
	n = an
	goto a
i:
	al = J
	am = U
	an = 51
	goto aa
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if j == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c4 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[154])))
	bb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[169])))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bb, fl)
	a = m.M
	if aj == 0 {
		goto a2
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	C = aj
a4:
	fp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[170])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if da == 0 {
		goto a5
	}
	fr = m.T0[da].(func(*base.Module, int32, int32) int32)(m, f, c9)
	a = m.M
	D = fr
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto a7
	}
	Q = d
	R = e
	A = 0
	W = 55
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
	ai = ba
	goto u
aW:
	a9 = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		ai = a9
		goto u
	}
	ba = a9
	cU = cT
	goto ab
aX:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto a8
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cR, e9)
	a = m.M
	if fa == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[171])))
	fd = m.Env.PyObject_GetOptionalAttr(m, fc, aJ, b+88)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cS != 0 {
		ai = cS
		goto u
	}
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	ff = m.G1
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+71504, b+16)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto i
a2:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto af
	}
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, c6, fn)
	a = m.M
	if fo != 0 {
		goto a9
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = c7
ba:
	o = 0
	p = d
	q = e
	r = c8
	s = 55
	goto b
af:
	bc = Fn9943(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if bc != 0 {
		C = bc
		goto a4
	}
	c8 = 0
	goto ba
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a5:
	fs = m.Env.PyObject_GetAttr(m, f, c9)
	a = m.M
	D = fs
	goto a6
a7:
	E = m.Env.PyDict_Copy(m, v)
	a = m.M
	if E == 0 {
		db = 0
		aM = D
		aN = db
		aO = d
		aP = e
		aQ = db
		aR = 55
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+84))
	fu = m.G35
	if bd == fu {
		goto ag
	}
	if ft&536870912 != 0 {
		goto ag
	}
	fv = m.G35
	fw = m.Env.PyType_IsSubtype(m, bd, fv)
	a = m.M
	if fw == 0 {
		goto bb
	}
ag:
	fx = Fn10028(m, E, d)
	a = m.M
	dc = fx
bc:
	dd = 0
	de = 55
	if dc < dd {
		o = dd
		p = d
		q = e
		r = E
		s = de
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fA = m.G12
	if fz == fA {
		goto bd
	}
	V = 0
	dj = -2147483647
	ak = C
	dk = b + 92
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	dl = m.Env.PyObject_VectorcallDict(m, ak, dk, dj, E)
	a = m.M
	if V == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if dl != 0 {
		aT = d
		aU = dl
		aV = e
		goto C
	}
	o = bf
	p = d
	q = e
	r = bf
	s = de
	goto b
bb:
	fy = Fn10029(m, E, d)
	a = m.M
	dc = fy
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = df + 1
bf:
	dg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	V = be
	dj = 2
	ak = aL
	dk = b + 88
	goto be
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(dw <= 1073741823) {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	k = z
	h = d
	l = e
	n = an
	goto a
}
