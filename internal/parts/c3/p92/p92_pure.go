//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p91"
	"unsafe"
)

func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 64450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 100125
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+99579, b)
	a = m.M
a:
	be = m.G1
	Fn942(m, be+64414, 1013, be+1742)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn942(m, a9+64414, B, a9+1742)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 1016
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn942(m, aU+64414, 1015, aU+1742)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 1015
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 1016
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G12
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn1284(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn1153(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+64450)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 100125
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+99579, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G14
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 1016
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G12
	if X != bx {
		goto W
	}
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 1016
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G34
	if X == bB {
		bC = m.G34
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn1151(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn1285(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G14
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn1266(m, b+64, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G12
	if ac != bW {
		goto ac
	}
	bX = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G34
	if ac == b0 {
		b1 = m.G34
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[4])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn942(m, aT+64414, 1015, aT+1742)
	a = m.M
	goto s
}
func Fn2248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cp, b, az, cq, aj, cr, K, aA, aB, cs, ct, cu, aC, q, cv, cw int32
	var ak, al, aD, aE, aF, aG, aH, L, aI, y, aJ, k, aK, aL, aM, aN int32
	var cx, cy, cz, cA, aO, aP, aQ, aR, aS, aT, aU, cB, am, cC, N, aV int32
	var aW, cD, cE, cF, aX, r, cG, aY, cH, aZ, cI, cJ, t, a0, a1, a2 int32
	var cK, cL, s, cM, cN, cO, cP, cQ, an, a3, a4, a5, a6, a7, a8, a9 int32
	var cR, ao, cS, z, cT, cU, c, O, ba, bb, bc, cV, cW, P, Q, bd int32
	var be, ap, aq, bf, bg, u, w, V, W, cX, cY, i, bh, bi, bj, bk int32
	var cZ, bl, c0, bm, c1, c2, x, bn, c3, c4, c5, c6, bo, c7, c8, bp int32
	var v, bq, br, c9, da, db, dc, bs, dd, de, bt, l, bu, bv, df, dg int32
	var dh, di, bw, bx, by, bz, bA, bB, bC, n, o, dj, dk, g, ar, dl int32
	var bD, bE, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, X, dx, as int32
	var Y, bF, j, dy, dz, h, at, dA, bG, bH, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, Z, dM, aa, au, bI, p, av, dN, dO, dP, bJ int32
	var dQ, dR, bK, bL, bM, bN, bO, R, bP, bQ, bR, bS, dS, dT, S, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, A, B, C, D, b3, b4, b5 int32
	var b6, b7, b8, T, ab, ac, ad, ae, b9, ca, E, F, G, H, U, cb int32
	var cc, cd, ce, af, ag, ah, ai, aw, ax, cf, cg, ch, ci, cj, d, e int32
	var f, ck, ay, I, J, cl, cm, cn, co int32
	cp = m.G0
	b = cp - 48
	m.G0 = b
	az = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	aj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if K == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		q = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
	q = K
m:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = m.G23
	if cv == cw {
		goto S
	}
	aH = b + 20
	L = q
	aI = -2147483648
	y = 0
T:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = Fn2180(m, L, aH, aI)
	a = m.M
	if y == aJ {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if k == 0 {
		goto c
	}
	cx = m.G9
	if k == cx {
		goto o
	}
	cy = m.G10
	if k == cy {
		goto o
	}
	cz = m.G5
	if k != cz {
		goto U
	}
o:
	cA = m.G9
	aQ = base.B2i32(k == cA)
V:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aT = 0
	if aQ != 0 {
		aw = aT
		ax = aT
		goto q
	}
	aU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cB, am, cC)
	a = m.M
	if N == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		r = N
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
	r = N
r:
	cG = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[8])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aZ == 0 {
		goto X
	}
	cI = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, r, aY)
	a = m.M
	t = cI
Y:
	if t != 0 {
		goto Z
	}
	b5 = r
	b6 = 0
	b7 = 86
aa:
	b8 = 0
	T = b5
	ab = b6
	ac = b8
	ad = b7
	ae = b8
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if ae == 0 {
		d = ab
		e = ac
		f = ad
		goto a
	}
	E = ab
	F = 0
	G = ac
	H = ad
	U = ae
u:
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if F == 0 {
		d = E
		e = G
		f = H
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		d = E
		e = G
		f = H
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		d = E
		e = G
		f = H
		goto a
	}
	af = E
	ag = F
	ah = G
	ai = H
d:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = af
	e = ah
	f = ai
a:
	ck = m.G1
	Fn2157(m, ck+38475, f, ck+2030)
	a = m.M
	ay = 0
	I = d
	J = e
w:
	if I == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cm
	if cm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	if J == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	m.G0 = b + 48
	return ay
x:
	cj = 0
	d = cj
	e = cj
	f = ci
	goto a
c:
	ci = 83
	goto x
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	cs = m.G18
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn2181(m, aj)
	a = m.M
	if aC == 0 {
		goto c
	}
	q = aC
	goto m
S:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aH = b + 16
	L = ak
	aI = 1
	y = al
	goto T
q:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		ay = cf
		I = aw
		J = ax
		goto w
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	ay = ch
	I = aw
	J = ax
	goto w
U:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto V
	}
	b5 = k
	b6 = aO
	b7 = 83
	goto aa
z:
	ci = 86
	goto x
W:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ae
	}
	cD = m.G18
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aW, cE)
	a = m.M
	if cF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aX = Fn2181(m, am)
	a = m.M
	if aX == 0 {
		goto z
	}
	r = aX
	goto r
X:
	cJ = m.Env.PyObject_GetAttr(m, r, aY)
	a = m.M
	t = cJ
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	a2 = 86
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[9])))
	s = m.Env.PyObject_RichCompare(m, t, cL, int32(5))
	a = m.M
	if s != 0 {
		goto af
	}
	b0 = t
	b1 = 0
	b2 = a2
ag:
	A = 0
	B = b0
	C = b1
	D = b2
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		d = A
		e = C
		f = D
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 == 0 {
		af = A
		ag = B
		ah = C
		ai = D
		goto d
	}
	d = A
	e = C
	f = D
	goto a
af:
	cM = m.G9
	if s == cM {
		goto B
	}
	cN = m.G10
	if s == cN {
		goto B
	}
	cO = m.G5
	if s != cO {
		goto ah
	}
B:
	cP = m.G9
	an = base.B2i32(s == cP)
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	a5 = 0
	if a5 <= an {
		goto aj
	}
	A = a5
	B = t
	C = 0
	D = a2
	goto g
ah:
	cQ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	an = cQ
	goto ai
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if an != 0 {
		goto ak
	}
	a8 = 0
	n = a8
	o = a8
al:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[10])))
	g = Fn2233(m, dk)
	a = m.M
	if g != 0 {
		goto am
	}
	d = n
	e = o
	f = 95
	goto a
ak:
	a9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	ao = 0
	cS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[12])))
	z = Fn2154(m, cS, b+16, 1, ao, ao)
	a = m.M
	if z == 0 {
		d = ao
		e = 0
		f = 87
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[11])))
	c = Fn2155(m, z, cU)
	a = m.M
	if c == 0 {
		b0 = z
		b1 = 0
		b2 = 87
		goto ag
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	if O == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
an:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G23
	if cV == cW {
		goto ao
	}
	u = 0
	w = c
	V = b + 20
	W = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY
	i = Fn2180(m, w, V, W)
	a = m.M
	if u == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if i != 0 {
		goto ap
	}
	d = c
	e = 0
	f = 89
	goto a
ao:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
ar:
	ap = 2
	aq = b + 16
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		u = Q
		w = P
		V = aq
		W = ap
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		u = Q
		w = P
		V = aq
		W = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = Q
	w = P
	V = aq
	W = ap
	goto i
ap:
	cZ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[14])))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bm == 0 {
		goto as
	}
	c1 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, i, bl)
	a = m.M
	x = c1
at:
	bn = 90
	if x == 0 {
		d = c
		e = i
		f = bn
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, x, c4, b+16)
	a = m.M
	if c5 != 0 {
		goto au
	}
	c6 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bo {
		goto av
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bo + 1
av:
	c8 = m.G5
	v = c8
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	db = m.Env.PyObject_GetOptionalAttr(m, v, da, b+16)
	a = m.M
	if db != 0 {
		goto ax
	}
	dc = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bs {
		goto ay
	}
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(dd))) = bs + 1
ay:
	de = m.G10
	l = de
az:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	df = m.G9
	if l == df {
		goto I
	}
	dg = m.G10
	if l == dg {
		goto I
	}
	dh = m.G5
	if l != dh {
		goto aA
	}
I:
	di = m.G9
	bA = base.B2i32(l == di)
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bA != 0 {
		aw = c
		ax = i
		goto q
	}
	n = c
	o = i
	goto al
as:
	c2 = m.Env.PyObject_GetAttr(m, i, bl)
	a = m.M
	x = c2
	goto at
au:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp != 0 {
		v = bp
		goto aw
	}
	A = c
	B = x
	C = i
	D = 90
	goto g
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		d = c
		e = i
		f = bn
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	bz = 90
	if by != 0 {
		d = c
		e = i
		f = bz
		goto a
	}
	af = c
	ag = v
	ah = i
	ai = bz
	goto d
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bt == 0 {
		goto aC
	}
	l = bt
	goto az
aA:
	bw = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bw {
		bA = bw
		goto aB
	}
	A = c
	B = l
	C = i
	D = 90
	goto g
am:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G14
	if ar != dl {
		goto aD
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD <= 1073741823 {
		goto aE
	}
	j = g
k:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[17])))
	h = Fn2233(m, dz)
	a = m.M
	if h != 0 {
		goto aF
	}
	E = n
	F = 0
	G = o
	H = 96
	U = j
	goto u
K:
	if 1073741823 < as {
		j = Y
		goto k
	}
	bF = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		j = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = Y
	goto k
aD:
	dm = m.G12
	if ar != dm {
		goto aG
	}
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
	dp = m.T0[do].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	X = dp
L:
	if X != 0 {
		goto aH
	}
	T = g
	ab = n
	ac = o
	ad = 95
	ae = 0
	goto s
aE:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	as = bE
	Y = g
	goto K
aG:
	dq = m.G34
	if ar == dq {
		dr = m.G34
		ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
		dt = m.T0[ds].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		X = dt
		goto L
	}
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[18])))
	dw = m.Env.PyObject_Format(m, g, dv)
	a = m.M
	X = dw
	goto L
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dx
	Y = X
	goto K
aF:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G14
	if at != dA {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG <= 1073741823 {
		goto aJ
	}
	p = h
l:
	av = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bL = 25
	bM = 31
	bN = 2
	bO = 7
	R = Fn2240(m, b+16, 5, dQ+dR+195, bK<<(uint(bL)%32)>>(uint(bM)%32)+int32(uint32(bK)>>(uint(bN)%32))&bO|(bJ<<(uint(bL)%32)>>(uint(bM)%32)+int32(uint32(bJ)>>(uint(bN)%32))&bO))
	a = m.M
	if R != 0 {
		goto aK
	}
	E = n
	F = p
	G = o
	H = 95
	U = j
	goto u
M:
	if 1073741823 < au {
		p = aa
		goto l
	}
	bI = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		p = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aa
	goto l
aI:
	dB = m.G12
	if at != dB {
		goto aL
	}
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	Z = dE
N:
	if Z != 0 {
		goto aM
	}
	T = h
	ab = n
	ac = o
	ad = 96
	ae = j
	goto s
aJ:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	aa = h
	au = bH
	goto M
aL:
	dF = m.G34
	if at == dF {
		dG = m.G34
		dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
		dI = m.T0[dH].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Z = dI
		goto N
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	dL = m.Env.PyObject_Format(m, h, dK)
	a = m.M
	Z = dL
	goto N
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Z
	au = dM
	goto M
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	dS = m.G19
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	S = Fn2180(m, dT, b+12, -2147483647)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bV = 94
	if S == 0 {
		d = n
		e = o
		f = bV
		goto a
	}
	bW = 0
	Fn2190(m, S, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		d = n
		e = o
		f = bV
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	bZ = 94
	if bY == 0 {
		af = n
		ag = S
		ah = o
		ai = bZ
		goto d
	}
	d = n
	e = o
	f = bZ
	goto a
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bO, b, bP, L, N, W, bQ, bR, p, y, bS, bT, bU, z, X int32
	var c, bV, Y, bW, Z, bX, A, bY, bZ, b0, aa, ab, b1, e, B, b2 int32
	var b3, b4, b5, ac, ad, ae, af, b6, C, b7, ag, b8, b9, g, ah, ai int32
	var aj, ca, cb, D, ak, O, al, am, an, ao, ap, aq, ar, as, cc, at int32
	var cd, ce, h, au, av, aw, cf, cg, E, ax, P, ay, az, aA, aB, aC int32
	var aD, aE, ch, ci, d, aF, aG, aH, cj, Q, ck, t, aI, aJ, cl, cm int32
	var cn, aK, i, co, aL, cp, aM, cq, cr, j, F, aN, cs, aO, ct, aP int32
	var cu, cv, q, cw, cx, R, S, aQ, aR, aS, aT, u, r, aU, aV, aW int32
	var G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cy, a6, cz, a7, cA, cB int32
	var s, cC, cD, H, a8, a9, ba, bb, bc, bd, be, cE, bf, cF, bg, cG int32
	var cH, f, cI, bh, cJ, bi, cK, cL, bj, cM, bk, cN, bl, cO, cP, cQ int32
	var cR, bm, bn, bo, cS, cT, I, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, l, bz, T, U, bA, bB, J, bC, bD, bE, n, o, bF, bG, v int32
	var w, bH, bI, bJ, bK, k, K, bL, bM, bN, x int32
	var cU int64
	_, _ = bU, b0
	V = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bP = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == V {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, A+99579, b)
	a = m.M
c:
	bN = m.G1
	Fn2794(m, bN+41836, 505, bN+779)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
m:
	B = 513
	if e == 0 {
		l = B
		goto a
	}
	b2 = m.G9
	if e == b2 {
		goto n
	}
	b3 = m.G10
	if e == b3 {
		goto n
	}
	b4 = m.G5
	if e != b4 {
		goto K
	}
n:
	b5 = m.G9
	ad = base.B2i32(e == b5)
L:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ad != 0 {
		goto M
	}
	b7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[25])))
	if C == 0 {
		goto N
	}
	b8 = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = b8
O:
	ah = 514
	if g == 0 {
		l = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
P:
	aj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	D = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto f
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		am = O
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto f
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if D == 0 {
		l = ah
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		k = aq
		goto d
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	k = as
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = k
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		x = k
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = k
	goto e
R:
	b1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	e = b1
	goto m
S:
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
g:
	bV = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if Z == 0 {
		goto R
	}
	bX = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	e = bX
	goto m
k:
	if l2 != 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto g
l:
	bQ = m.G1
	bR = Fn2901(m, l3, l1+l2<<2, b+64, b+60, l2, L, bQ+41868)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR < 0 {
		goto S
	}
	if l2 != 0 {
		c = p
		goto g
	}
	if p != 0 {
		c = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 100125
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+99579, b+32)
	a = m.M
	goto c
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
q:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if w == 0 {
		k = v
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		k = v
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		k = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
	goto d
s:
	v = 0
	w = bG
	goto q
b:
	bF = m.G1
	Fn2794(m, bF+41836, n, bF+779)
	a = m.M
	bG = o
	goto s
h:
	n = 524
	o = 0
	goto b
t:
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bE = m.G1
	Fn2794(m, bE+41836, bB, bE+779)
	a = m.M
	bG = 0
	goto s
V:
	T = 524
	U = 0
	if 1073741823 < F {
		n = T
		o = U
		goto b
	}
	bA = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		n = T
		o = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = T
	o = U
	goto b
a:
	bz = m.G1
	Fn2794(m, bz+41836, l, bz+779)
	a = m.M
	k = 0
	goto d
W:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		l = B
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		l = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	goto a
K:
	ac = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ac < 0 {
		goto W
	}
	ad = ac
	goto L
M:
	cc = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[24])))
	if C == 0 {
		goto X
	}
	cd = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	h = cd
Y:
	au = 518
	if h == 0 {
		l = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Z:
	aw = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto i
	}
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		az = P
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto i
	}
	az = ay
aa:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if E == 0 {
		l = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ab:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d != 0 {
		goto ac
	}
	l = 521
	goto a
N:
	b9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = b9
	goto O
X:
	ce = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	h = ce
	goto Y
ac:
	aH = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31])))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[32])))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, Q, ck)
	a = m.M
	if t == 0 {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		i = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
	i = t
x:
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[33])))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto ae
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	j = cq
af:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto V
	}
	if 1073741823 < F {
		goto y
	}
	aN = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[24])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aP == 0 {
		goto ag
	}
	cu = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	q = cu
ah:
	if q != 0 {
		goto ai
	}
	bB = 524
	J = j
	goto t
ad:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aj
	}
	cl = m.G18
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aJ, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn2797(m, Q)
	a = m.M
	if aK == 0 {
		goto h
	}
	i = aK
	goto x
ae:
	cr = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	j = cr
	goto af
ag:
	cv = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	q = cv
	goto ah
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = m.G23
	if cw == cx {
		goto ak
	}
	u = j
	r = 0
	aU = b + 68
	aV = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aW = 0
	G = Fn2784(m, u, aU, aV, aW)
	a = m.M
	if r == aW {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if G == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
am:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto an
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	s = cA
ao:
	if s != 0 {
		goto ap
	}
	bB = 527
	J = d
	goto t
ak:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	u = R
	r = S
	aU = b + 64
	aV = 3
	goto al
an:
	cB = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	s = cB
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	H = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bc = 0
	if H == 0 {
		n = 527
		o = bc
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	cE = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[24])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bg == 0 {
		goto as
	}
	cG = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	f = cG
at:
	if f != 0 {
		goto au
	}
	n = 530
	o = bc
	goto b
as:
	cH = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	f = cH
	goto at
au:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[24])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bi == 0 {
		goto av
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, d)
	a = m.M
	bj = cK
aw:
	if 0 <= bj {
		goto ax
	}
	n = 531
	o = f
	goto b
av:
	cL = m.Env.PyObject_SetAttr(m, c, bh, d)
	a = m.M
	bj = cL
	goto aw
ax:
	cM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[23])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bl == 0 {
		goto ay
	}
	cO = m.G10
	cP = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, cO)
	a = m.M
	bm = cP
az:
	if 0 <= bm {
		goto aA
	}
	n = 534
	o = f
	goto b
ay:
	cQ = m.G10
	cR = m.Env.PyObject_SetAttr(m, c, bk, cQ)
	a = m.M
	bm = cR
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + 1
aB:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	I = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if I == 0 {
		n = 537
		o = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		bw = bt
		goto aC
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	bw = bv
aC:
	v = bw
	w = f
	goto q
}
func Fn4287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cj, b, ck, ah, ai, ax, cl, ay, cm, r, U, cn, co, cp, V int32
	var az, g, aA, aB, cq, aj, cr, x, aC, W, cs, ct, cu, aD, aE, aF int32
	var cv, cw, cx, aG, i, cy, aH, cz, aI, cA, cB, j, aJ, aK, aL, cC int32
	var cD, ak, al, aM, aN, aO, aP, y, u, aQ, aR, aS, d, aT, aU, aV int32
	var aW, aX, aY, aZ, cE, am, cF, z, a0, a1, cG, cH, cI, a2, k, cJ int32
	var a3, cK, a4, cL, cM, l, a5, a6, cN, a7, cO, a8, cP, cQ, f, a9 int32
	var ba, bb, cR, an, cS, A, bc, bd, cT, cU, cV, be, n, cW, bf, cX int32
	var bg, cY, cZ, o, ao, bh, bi, c0, bj, c1, bk, c2, c3, c, bl, bm int32
	var c4, c5, c6, c7, bn, bo, bp, bq, br, bs, s, bt, c8, ap, bu, c9 int32
	var da, h, bv, v, bw, bx, by, bz, bA, db, aq, dc, B, bB, bC, dd int32
	var de, df, bD, p, dg, bE, dh, bF, di, dj, e, ar, bG, bH, bI, bJ int32
	var dk, dl, C, bK, bL, dm, dn, bM, bN, bO, bP, bQ, bR, bS, bT, as int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, D, w, X, Y, Z, aa, b2, b3 int32
	var b4, b5, E, F, G, H, I, b6, b7, J, K, L, N, ab, ac, ad int32
	var ae, b8, b9, O, P, af, ca, at, Q, R, S, cb, cc, au, av, cd int32
	var q, t, ce, cf, ag, cg, ch, ci, T int32
	var do int64
	_, _ = cp, cu
	aw = 0
	cj = m.G0
	b = cj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ck = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	if l3 == aw {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto a
	}
	if ah == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 55238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 100125
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, W+99579, b)
	a = m.M
a:
	ci = m.G1
	Fn4056(m, ci+55231, 865, ci+2134)
	a = m.M
	T = 0
d:
	m.G0 = b + 64
	return T
b:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		T = q
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		T = q
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		T = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = q
	goto d
f:
	cd = m.G1
	Fn4056(m, cd+55231, au, cd+2134)
	a = m.M
	q = 0
	t = av
	goto b
g:
	au = 879
	av = g
	goto f
h:
	cy = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[39])))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aI == 0 {
		goto V
	}
	cA = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	j = cA
W:
	if j != 0 {
		goto X
	}
	aJ = 0
	E = i
	F = aJ
	G = g
	H = aJ
	I = 879
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b6 {
		J = F
		K = G
		L = H
		N = I
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b7
	if b7 != 0 {
		J = F
		K = G
		L = H
		N = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	J = F
	K = G
	L = H
	N = I
i:
	if J == 0 {
		O = K
		P = L
		af = N
		goto j
	}
	ab = J
	ac = K
	ad = L
	ae = N
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		O = ac
		P = ad
		af = ae
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		O = ac
		P = ad
		af = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = ac
	P = ad
	af = ae
j:
	ca = m.G1
	Fn4056(m, ca+55231, af, ca+2134)
	a = m.M
	at = 0
	if P == at {
		q = at
		t = O
		goto b
	}
	Q = at
	R = O
	S = P
t:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		q = Q
		t = R
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		q = Q
		t = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	q = Q
	t = R
	goto b
Z:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aa
	}
	cv = m.G18
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aF, cw)
	a = m.M
	if cx == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aG = Fn4080(m, aj)
	a = m.M
	if aG == 0 {
		goto g
	}
	i = aG
	goto h
ab:
	if r == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
ac:
	aB = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[37])))
	aj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[38])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if x == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		i = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	i = x
	goto h
p:
	if l2 != 1 {
		goto U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	g = V
	goto k
q:
	cl = m.G1
	ay = 0
	cm = Fn4199(m, l3, l1+l2<<2, b+56, b+52, l2, ah, cl+55238, ay)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm < ay {
		goto ab
	}
	if l2 != 0 {
		g = r
		goto k
	}
	if r != 0 {
		g = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 55238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 100125
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, U+99579, b+32)
	a = m.M
	goto a
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	goto q
V:
	cB = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	j = cB
	goto W
X:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = m.G23
	if cC == cD {
		goto af
	}
	y = j
	u = 0
	aQ = b + 60
	aR = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aS = 0
	d = Fn4081(m, y, aQ, aR, aS)
	a = m.M
	if u == aS {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cE, am, cF)
	a = m.M
	if z == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		k = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	k = z
x:
	cJ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[40])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a4 == 0 {
		goto ai
	}
	cL = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	l = cL
aj:
	if l == 0 {
		as = k
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	cN = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[41])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a8 == 0 {
		goto ak
	}
	cP = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	f = cP
al:
	if f != 0 {
		goto am
	}
	ab = l
	ac = d
	ad = 0
	ae = 880
	goto Y
af:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	y = ak
	u = al
	aQ = b + 56
	aR = 2
	goto ag
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cG = m.G18
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a1, cH)
	a = m.M
	if cI != 0 {
		goto ap
	}
	au = 880
	av = d
	goto f
A:
	a2 = Fn4080(m, am)
	a = m.M
	if a2 != 0 {
		k = a2
		goto x
	}
	au = 880
	av = d
	goto f
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	cM = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	l = cM
	goto aj
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if w == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if X == 0 {
		J = Y
		K = d
		L = Z
		N = aa
		goto i
	}
	E = X
	F = Y
	G = d
	H = Z
	I = aa
	goto s
C:
	b1 = 0
	D = bX
	w = b1
	X = bY
	Y = bZ
	Z = b1
	aa = b0
	goto n
D:
	bX = bU
	bY = bV
	bZ = 0
	b0 = bW
	goto C
m:
	bU = as
	bV = 0
	bW = 880
	goto D
ak:
	cQ = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	f = cQ
	goto al
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bb = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[37])))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[38])))
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cR, an, cS)
	a = m.M
	if A == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		n = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc + 1
	n = A
F:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[40])))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ar
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, n, bf)
	a = m.M
	o = cY
as:
	ao = 880
	if o != 0 {
		goto at
	}
	bp = n
	bq = 0
au:
	br = 0
	D = f
	w = bp
	X = bq
	Y = br
	Z = br
	aa = ao
	goto n
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto av
	}
	cT = m.G18
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bd, cU)
	a = m.M
	if cV == 0 {
		as = f
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	be = Fn4080(m, an)
	a = m.M
	if be == 0 {
		as = f
		goto m
	}
	n = be
	goto F
ar:
	cZ = m.Env.PyObject_GetAttr(m, n, bf)
	a = m.M
	o = cZ
	goto as
G:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs != 0 {
		goto aw
	}
	if 1073741823 < s {
		goto H
	}
	bt = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	c8 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bu {
		h = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bu + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[42])))
	h = da
c:
	bv = 0
	v = Fn4219(m, f, h, bv)
	a = m.M
	if v != 0 {
		goto ax
	}
	bX = f
	bY = bv
	bZ = h
	b0 = ao
	goto C
at:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	c0 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[43])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bk == 0 {
		goto ay
	}
	c2 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, o, bj)
	a = m.M
	c = c2
az:
	if c == 0 {
		bU = f
		bV = o
		bW = ao
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	c4 = m.G9
	if c == c4 {
		goto K
	}
	c5 = m.G10
	if c == c5 {
		goto K
	}
	c6 = m.G5
	if c != c6 {
		goto aA
	}
K:
	c7 = m.G9
	bs = base.B2i32(c == c7)
	goto G
ay:
	c3 = m.Env.PyObject_GetAttr(m, o, bj)
	a = m.M
	c = c3
	goto az
aA:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bn <= bo {
		bs = bo
		goto G
	}
	bp = c
	bq = bn
	goto au
aw:
	if 1073741823 < s {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
	goto c
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bA = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, db, aq, dc)
	a = m.M
	if B == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		p = B
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bB + 1
	p = B
N:
	dg = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[40])))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bF == 0 {
		goto aC
	}
	di = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, p, bE)
	a = m.M
	e = di
aD:
	if e != 0 {
		goto aE
	}
	ar = 0
	D = p
	w = ar
	X = ar
	Y = ar
	Z = v
	aa = 881
	goto n
e:
	bT = m.G1
	Fn4056(m, bT+55231, 881, bT+2134)
	a = m.M
	Q = 0
	R = d
	S = v
	goto t
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aF
	}
	dd = m.G18
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bC, de)
	a = m.M
	if df == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bD = Fn4080(m, aq)
	a = m.M
	if bD == 0 {
		goto e
	}
	p = bD
	goto N
aC:
	dj = m.Env.PyObject_GetAttr(m, p, bE)
	a = m.M
	e = dj
	goto aD
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	C = m.Env.PyObject_VectorcallMethod(m, dl, b+56, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if C == 0 {
		E = e
		F = e
		G = d
		H = v
		I = 881
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bM = m.Env.PyObject_VectorcallMethod(m, dn, b+56, int32(-2147483646), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if bM != 0 {
		Q = bM
		R = d
		S = v
		goto t
	}
	goto e
	goto e
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, al, b6, I, am, R, an, S, ao, b7, b8, T, ap, U, aq int32
	var J, b9, ca, cb, cc, cd, ar, V, W, as, ce, at, au, X, l, n int32
	var cf, cg, ch, ci, av, c, aw, cj, ax, ck, Y, cl, v, ay, az, cm int32
	var cn, co, aA, f, cp, aB, cq, aC, cr, cs, d, aD, aE, aF, ct, Z int32
	var cu, w, aG, aH, cv, cw, cx, aI, g, cy, cz, aa, ab, aJ, aK, aL int32
	var aM, x, aN, o, aO, k, aP, aQ, aR, aS, aT, cA, ac, cB, y, aU int32
	var aV, cC, cD, cE, aW, h, cF, cG, ad, ae, aX, aY, aZ, a0, z, p int32
	var a1, a2, A, a3, a4, a5, a6, cH, cI, af, ag, a7, a8, a9, ba, q int32
	var B, bb, bc, r, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, cJ int32
	var ah, cK, C, bo, bp, cL, cM, cN, bq, e, br, cO, ai, cP, D, bs int32
	var bt, cQ, cR, cS, bu, s, cT, cU, aj, ak, bv, bw, bx, by, t, bz int32
	var E, bA, bB, bC, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, i, j, bT, K, F, bU, bV, L, bW, bX, N int32
	var bY, bZ, G, O, cV, cW, cX, P, b0, b1, Q, b2, b3, b4, H int32
	var cY int64
	_, _ = cb, cX
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	cY = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto p
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 41684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 20997
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+99579, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b4 = m.G1
	Fn4354(m, b4+41665, 56, b4+2151)
	a = m.M
	H = 0
e:
	m.G0 = b + 80
	return H
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 41684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 20997
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, O+99579, b+32)
	a = m.M
	goto c
S:
	G = l + 2
	goto b
T:
	G = l + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
U:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	Y = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ck, Y, cl)
	a = m.M
	if v == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		f = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	f = v
r:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[50])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aC == 0 {
		goto W
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	d = cr
X:
	if d == 0 {
		u = f
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	Z = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51])))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ct, Z, cu)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
t:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G23
	if cy == cz {
		goto Z
	}
	x = g
	aN = b + 68
	o = 0
	aO = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = Fn4353(m, x, aN, aO)
	a = m.M
	if o == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	aT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[48])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[51])))
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ac, cB)
	a = m.M
	if y == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		h = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	h = y
v:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = m.G23
	if cF == cG {
		goto ac
	}
	z = h
	p = 0
	a1 = b + 68
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	A = Fn4353(m, z, a1, a2)
	a = m.M
	if p == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if A == 0 {
		u = k
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G23
	if cH == cI {
		goto ae
	}
	q = 0
	B = d
	bb = b + 68
	bc = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	r = Fn4353(m, B, bb, bc)
	a = m.M
	if q == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ag
	}
	i = c
	j = 58
a:
	bT = m.G1
	Fn4354(m, bT+41665, j, bT+2151)
	a = m.M
	K = i
	F = 0
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		H = F
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		H = F
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = F
	goto e
B:
	ar = (2 - l2) & 3
	if ar == 0 {
		X = l2
		goto ai
	}
	V = l2
	W = b + 56 + l2<<2
	as = ar
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if ce == 0 {
		G = V
		goto b
	}
	at = V + 1
	au = as + -1
	if au != 0 {
		V = at
		W = W + 4
		as = au
		goto aj
	}
	X = at
ai:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = X
	n = b + 56 + X<<2
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if cf == 0 {
		G = l
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cg != 0 {
		goto al
	}
	G = l + 1
	goto b
P:
	cc = m.G1
	cd = Fn4438(m, l3, am, b+64, b+56, l2, I, cc+41684)
	a = m.M
	if cd < 0 {
		goto c
	}
	goto B
p:
	if l2 != 2 {
		goto R
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	b7 = m.G1
	b8 = Fn4438(m, l3, am, b+64, b+56, l2, I, b7+41684)
	a = m.M
	if b8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
al:
	ch = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ch == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ci == 0 {
		goto T
	}
	av = l + 4
	if av != 2 {
		l = av
		n = n + 16
		goto ak
	}
	goto f
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto C
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, az, cn)
	a = m.M
	if co != 0 {
		goto aq
	}
	i = c
	j = 58
	goto a
C:
	aA = Fn4357(m, Y)
	a = m.M
	if aA != 0 {
		f = aA
		goto r
	}
	i = c
	j = 58
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	cs = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	d = cs
	goto X
i:
	i = r
	j = 59
	goto a
D:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bQ
	j = bR
	goto a
E:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 59
	if bO != 0 {
		i = r
		j = bP
		goto a
	}
	bQ = r
	bR = bP
	bS = e
	goto D
h:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK <= 1073741823 {
		goto ar
	}
	i = c
	j = 58
	goto a
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if d != 0 {
		goto h
	}
	i = c
	j = 58
	goto a
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto as
	}
	cv = m.G18
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aH, cw)
	a = m.M
	if cx == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aI = Fn4357(m, Z)
	a = m.M
	if aI == 0 {
		goto h
	}
	g = aI
	goto t
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
au:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto G
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	x = aa
	aN = b + 64
	o = ab
	aO = 2
	goto aa
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto av
	}
	cC = m.G18
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aV, cD)
	a = m.M
	if cE == 0 {
		u = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aW = Fn4357(m, ac)
	a = m.M
	if aW == 0 {
		u = k
		goto g
	}
	h = aW
	goto v
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	z = ad
	p = ae
	a1 = b + 64
	a2 = 2
	goto ad
ae:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	q = ag
	B = af
	bb = b + 64
	bc = 3
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if C == 0 {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		e = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
	e = C
K:
	br = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[53])))
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ai, cP)
	a = m.M
	if D == 0 {
		goto aB
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		s = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
	s = D
L:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G23
	if cT == cU {
		goto aC
	}
	t = 0
	bz = b + 68
	E = e
	bA = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bB = Fn4353(m, E, bz, bA)
	a = m.M
	if t == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bB == 0 {
		goto i
	}
	K = r
	F = bB
	goto ah
aA:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aE
	}
	cL = m.G18
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bp, cM)
	a = m.M
	if cN == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bq = Fn4357(m, ah)
	a = m.M
	if bq == 0 {
		goto i
	}
	e = bq
	goto K
aB:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aF
	}
	cQ = m.G18
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bt, cR)
	a = m.M
	if cS == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bu = Fn4357(m, ai)
	a = m.M
	if bu == 0 {
		goto E
	}
	s = bu
	goto L
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	t = ak
	bz = b + 64
	E = aj
	bA = 3
	goto aD
ar:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	bM = 58
	if bL == 0 {
		bQ = c
		bR = bM
		bS = d
		goto D
	}
	i = c
	j = bM
	goto a
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, X, cv, Y, Z, aF, aa, aG, ab, aH, ac, aI, cw, cx, aJ int32
	var cy, A, aK, B, aL, cz, aM, cA, aN, C, cB, ad, cC, ae, D, aO int32
	var aP, E, aQ, af, ag, ah, aR, ai, aS, cD, F, aT, aj, cE, aU, cF int32
	var aV, t, cG, aW, aX, cH, cI, cJ, i, o, p, e, aY, j, cK, ak int32
	var n, cL, aZ, al, a0, am, a1, cM, G, f, g, a2, cN, cO, u, a3 int32
	var a4, a5, H, a6, a7, a8, a9, ba, bb, l, an, bc, q, bd, r, be int32
	var k, c, bf, cP, ao, cQ, v, bg, bh, cR, cS, cT, bi, d, cU, cV int32
	var cW, cX, bj, cY, bk, ap, bl, aq, ar, bm, bn, as, bo, cZ, w, bp int32
	var at, au, bq, c0, br, av, s, c1, c2, c3, I, aw, bs, ax, bt, c4 int32
	var bu, ay, bv, c5, bw, x, az, c6, J, bx, by, c7, c8, K, bz, bA int32
	var bB, bC, bD, bE, aA, bF, bG, c9, da, y, bH, bI, aB, bJ, bK, aC int32
	var bL, bM, aD, bN, bO, bP, L, bQ, bR, bS, bT, bU, bV, bW, aE, bX int32
	var N, bY, bZ, b0, b1, b2, b3, O, b4, b5, P, b6, b7, Q, b8, b9 int32
	var ca, h, cb, cc, cd, ce, cf, cg, R, ch, ci, cj, S, db, dc, dd int32
	var T, ck, cl, U, cm, cn, V, co, cp, W, cq, cr, cs, z int32
	var ct, de, df int64
	_, _, _, _ = cG, cJ, c8, dd
	cu = m.G0
	b = cu - 128
	m.G0 = b
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	X = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	de = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = t + 4790
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+99579, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	cs = m.G1
	Fn4474(m, cs+56912, 483, cs+858)
	a = m.M
	z = 0
g:
	m.G0 = b + 128
	return z
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 56926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 20997
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, S+99579, b+32)
	a = m.M
	goto h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ak = cK
ae:
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	if n == 0 {
		goto af
	}
	cL = m.G5
	if n != cL {
		goto ag
	}
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aZ != 0 {
		ak = aZ
		goto ae
	}
	al = 0
	G = al
	f = al
	g = al
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+64, int32(-2147483644), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if u == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	if H == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		h = u
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		h = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb == 0 {
		bW = u
		goto K
	}
	h = u
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if p == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		z = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		z = h
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	z = h
	goto g
D:
	ae = 0
	switch l2 + -2 {
	case 0:
		af = ae
		ag = ae
		goto N
	case 1:
		aP = ae
		goto O
	case 2:
		goto ak
	default:
		goto Z
	}
E:
	cw = m.G1
	cx = Fn4553(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cw+56926)
	a = m.M
	if cx < 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ != 0 {
		B = aJ
		goto al
	}
	cy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[58])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = A
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		C = aL
		goto an
	}
	cz = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aM {
		goto ao
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	C = aN
an:
	if 1 < uint32(l2) {
		i = B
		o = C
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB == 0 {
		cj = l2
		goto I
	}
	ad = l2 + 1
	if ad == 2 {
		i = B
		o = C
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ad<<2)))
	if cC == 0 {
		cj = ad
		goto I
	}
	i = B
	o = C
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto E
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto F
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto G
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto H
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	if af != 0 {
		aj = af
		goto av
	}
	cD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aj = F
av:
	if ag != 0 {
		i = aj
		o = ag
		goto b
	}
	cE = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aU {
		goto ax
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aU + 1
ax:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	i = aj
	o = aV
	goto b
O:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	af = E
	ag = aP
	goto N
ak:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	aP = D
	goto O
aa:
	aW = t + 5543
	goto ab
ac:
	aX = 2
	goto ad
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
aA:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
aB:
	cM = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	f = am
	g = cM
	goto ah
o:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = G
	if N == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	ca = m.G1
	Fn4474(m, ca+56912, aE, ca+858)
	a = m.M
	h = 0
	goto a
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = bW
	goto a
aj:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	if l != 0 {
		goto aC
	}
	bc = 0
	k = bc
	c = bc
v:
	bf = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	ao = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ao, cQ)
	a = m.M
	if v == 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		d = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bg + 1
	d = v
P:
	if c == d {
		J = 1
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto x
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cW&64 == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+84))
	if -1 < bj {
		goto Q
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cY&64 == 0 {
		goto Q
	}
	bk = 1
	if c == d {
		w = bk
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 1 <= bl {
		goto aF
	}
	bp = 0
aG:
	J = bp
w:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if c7 == k {
		goto S
	}
	c8 = m.Env.PyException_SetTraceback(m, l, k)
	a = m.M
S:
	K = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l
	if K == 0 {
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if J != 0 {
		goto aH
	}
	aE = 502
	goto o
aC:
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bd + 1
aI:
	r = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r == 0 {
		k = 0
		c = q
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		k = r
		c = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	k = r
	c = q
	goto v
aD:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aJ
	}
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bh, cS)
	a = m.M
	if cT == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bi = Fn4498(m, ao)
	a = m.M
	if bi != 0 {
		d = bi
		goto P
	}
aK:
	aE = 503
	goto o
x:
	c6 = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	J = c6
	goto w
Q:
	if bj&67108864 == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= at {
		goto aL
	}
	az = 0
T:
	J = az
	goto w
c:
	bp = w
	goto aG
aE:
	as = c
aM:
	if as == 0 {
		goto aN
	}
	bo = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bo != d {
		as = bo
		goto aM
	}
	w = bk
	goto c
aF:
	aq = ap + 16
	ar = bl + -1
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = base.B2i32(bm == d)
	if bm == d {
		w = bn
		goto c
	}
	if ar != 0 {
		aq = aq + 4
		ar = ar + -1
		goto aO
	}
	w = bn
	goto c
aN:
	cZ = m.G21
	w = base.B2i32(d == cZ)
	goto c
aL:
	au = d + 16
	bq = at
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c == c0 {
		goto aQ
	}
	br = bq + -1
	if br != 0 {
		au = au + 4
		bq = br
		goto aP
	}
	av = 0
aR:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+av<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if c3&64 == 0 {
		goto d
	}
	I = 1
	if c == s {
		x = I
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw == 0 {
		goto aS
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bs < 1 {
		goto d
	}
	ax = aw + 16
	bt = bs
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c4 == s {
		x = I
		goto e
	}
	bu = bt + -1
	if bu == 0 {
		goto d
	}
	ax = ax + 4
	bt = bu
	goto aT
aQ:
	az = 1
	goto T
e:
	az = x
	goto T
aU:
	x = 0
	goto e
d:
	bw = av + 1
	if bw != at {
		av = bw
		goto aR
	}
	goto aU
aS:
	ay = c
aV:
	if ay == 0 {
		goto aW
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bv != s {
		ay = bv
		goto aV
	}
	x = I
	goto e
aW:
	c5 = m.G21
	if s == c5 {
		x = I
		goto e
	}
	goto d
aH:
	bF = m.G1
	Fn4474(m, bF+56912, 502, bF+858)
	a = m.M
	Fn4475(m, j, b+116, b+120, b+124)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483644), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto U
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if y == 0 {
		aE = 504
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	if L == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if g == 0 {
		h = y
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		h = y
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		h = y
		goto a
	}
	bW = y
	goto K
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aN, cA, K, aO, ai, aP, aj, aQ, ak, cB, cC, al, aR, am int32
	var aS, L, cD, cE, cF, an, cG, cH, aT, ao, ap, aU, cI, aV, aW, aq int32
	var v, w, cJ, cK, cL, cM, aX, aY, l, aZ, c, a0, cN, a1, cO, a2 int32
	var cP, cQ, f, a3, a4, cR, cS, a5, a6, a7, N, cT, a8, ar, as, a9 int32
	var cU, at, O, P, Q, ba, R, e, x, bb, n, g, h, cV, cW, bc int32
	var cX, au, bd, av, be, bf, aw, ax, bg, bh, cY, cZ, c0, ay, bi, bj int32
	var bk, bl, bm, bn, bo, c1, c2, S, bp, bq, br, bs, bt, bu, bv, c3 int32
	var az, T, bw, U, d, bx, c4, c5, by, bz, V, bA, c6, bB, aA, bC int32
	var bD, y, c7, c8, c9, da, aB, bE, bF, db, dc, dd, W, bG, aC, bH int32
	var aD, bI, bJ, z, A, bK, bL, j, bM, bN, de, aE, u, B, bO, df int32
	var dg, bP, bQ, bR, bS, bT, i, k, bU, bV, bW, bX, aF, bY, aG, dh int32
	var aH, bZ, di, X, dj, b0, b1, b2, dk, b3, b4, dl, dm, dn, Y, b5 int32
	var b6, b7, b8, Z, aa, ab, ac, aI, aJ, C, aK, aL, aM, b9, ca, D int32
	var E, F, G, H, cb, cc, p, q, r, s, t, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, o, ad, cq, cr, ae, cs, ct, I int32
	var af, do, dp, dq, ag, cu, cv, ah, cw, cx, cy, J int32
	var dr int64
	_, _, _, _, _ = cF, da, dd, dn, dq
	cz = m.G0
	b = cz - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cA
	dr = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	if l3 == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto y
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto z
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 5199
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 20997
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, L+99579, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cy = m.G1
	Fn5423(m, cy+5164, 363, cy+1681)
	a = m.M
	J = 0
e:
	m.G0 = b + 128
	return J
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 5199
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 20997
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, af+99579, b+80)
	a = m.M
	goto c
X:
	I = v + 2
	goto a
Y:
	I = v + 3
	goto a
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto Z
	}
	a0 = m.G1
	Fn5423(m, a0+5164, 364, a0+1681)
	a = m.M
	o = aZ
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		J = o
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		J = o
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	J = o
	goto e
A:
	aT = (2 - l2) & 3
	if aT == 0 {
		aq = l2
		goto aa
	}
	ao = l2
	ap = b + 120 + l2<<2
	aU = aT
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cI == 0 {
		I = ao
		goto a
	}
	aV = ao + 1
	aW = aU + -1
	if aW != 0 {
		ao = aV
		ap = ap + 4
		aU = aW
		goto ab
	}
	aq = aV
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = aq
	w = b + 120 + aq<<2
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ == 0 {
		I = v
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cK != 0 {
		goto ad
	}
	I = v + 1
	goto a
U:
	an = 0
	cG = m.G1
	cH = Fn5541(m, l3, aO, b+104, an, b+120, l2, K, cG+5199, an)
	a = m.M
	if cH < an {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	goto f
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = 0
	cB = m.G1
	cC = Fn5541(m, l3, aO, b+104, ak, b+120, l2, K, cB+5199, ak)
	a = m.M
	if cC < ak {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto z
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cM == 0 {
		goto Y
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ac
	}
	goto f
Z:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a2 == 0 {
		goto ai
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	f = cP
aj:
	if f != 0 {
		goto ak
	}
	a3 = 0
	ar = a3
	as = a3
B:
	a9 = 0
	p = ar
	q = as
	r = 0
	s = a9
	t = a9
g:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if p == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = m.G1
	Fn5423(m, cp+5164, 364, cp+1681)
	a = m.M
	o = 0
	goto b
ai:
	cQ = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	f = cQ
	goto aj
h:
	bb = 0
	n = R
	g = bb
	h = bb
s:
	if x != 0 {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G31
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cV != cW {
		goto am
	}
	if bc <= n {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cX+n<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd < 1073741824 {
		bf = bd
		aw = au
		goto D
	}
	ax = au
E:
	U = n + 1
	d = ax
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G32
	if bx == c4 {
		goto ao
	}
	c5 = m.G31
	if bx != c5 {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		y = by
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = c6
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bC <= 1073741823 {
		aD = aA
		bI = V
		bJ = bC
		goto G
	}
	z = aA
	A = V
H:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		i = z
		k = A
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL == 0 {
		bR = z
		bS = d
		bT = A
		goto I
	}
	i = z
	k = A
j:
	if h == 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aF = 0
	bY = Fn5549(m, k, aY)
	a = m.M
	if aF <= bY {
		goto ar
	}
	aG = 0
	aI = i
	aJ = aF
	C = k
	aK = aG
	aL = aG
	aM = aG
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	D = aJ
	E = aI
	F = aK
	G = aL
	H = aM
as:
	if E == 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = D
	q = e
	r = F
	s = G
	t = H
	goto g
L:
	if 1073741823 < at {
		R = O
		e = P
		x = Q
		goto h
	}
	ba = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		R = O
		e = P
		x = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	e = P
	x = Q
	goto h
at:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	at = cU
	O = -1
	P = N
	Q = a8
	goto L
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G31
	if a4 == cR {
		goto au
	}
	cS = m.G32
	if a4 != cS {
		goto av
	}
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 <= 1073741823 {
		goto aw
	}
	R = 0
	e = f
	x = 0
	goto h
av:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto ax
	}
	ar = f
	as = 0
	goto B
aw:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	a7 = 0
	at = a6
	O = a7
	P = f
	Q = a7
	goto L
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a8 != 0 {
		goto at
	}
	ar = f
	as = N
	goto B
v:
	if h == 0 {
		D = Z
		E = g
		F = aa
		G = ab
		H = ac
		goto as
	}
	aI = g
	aJ = Z
	C = h
	aK = aa
	aL = ab
	aM = ac
	goto J
M:
	Z = 0
	aa = b6
	ab = b7
	ac = b8
	goto v
k:
	b5 = 0
	Z = d
	aa = b5
	ab = b5
	ac = Y
	goto v
ay:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dk = Fn5550(m)
	a = m.M
	if dk != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0
	b3 = m.G1
	if u != 0 {
		goto aA
	}
	b4 = 20997
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3 + b4
	dl = m.G26
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, b3+42843, b+32)
	a = m.M
az:
	b6 = u
	b7 = 0
	b8 = 0
	goto M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto O
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if h == 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	S = m.Env.PyObject_VectorcallMethod(m, c2, b+104, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if S == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto aE
	}
	o = c
	goto b
al:
	bg = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		U = n
		d = bg
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	cY = m.G27
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn5458(m, bh, cZ)
	a = m.M
	if c0 != 0 {
		goto aF
	}
	ay = 0
	b6 = ay
	b7 = ay
	b8 = ay
	goto M
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
	ax = aw
	goto E
am:
	if bc <= n {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		ax = av
		goto E
	}
	bf = be
	aw = av
	goto D
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
R:
	if 1073741823 < az {
		o = T
		goto b
	}
	bw = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		o = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = T
	goto b
aD:
	bv = m.G1
	Fn5423(m, bv+5164, 365, bv+1681)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	az = c3
	T = 0
	goto R
aE:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	az = bu
	T = c
	goto R
S:
	goto ay
I:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bR
	k = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aG
	}
	Y = 0
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	z = aD
	A = bI
	goto H
aH:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
aI:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bH {
		z = aC
		A = W
		goto H
	}
	aD = aC
	bI = W
	bJ = bH
	goto G
F:
	if y < 3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c7 = m.G1
	c8 = m.G26
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+99663, b)
	a = m.M
	Y = 0
	goto k
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aH
	}
	y = bD
	goto F
aJ:
	aB = 0
	if y < aB {
		Y = aB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bE = m.G1
	if y == 1 {
		goto aK
	}
	bF = 20997
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + bF
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bE+42843, b+16)
	a = m.M
	Y = aB
	goto k
aK:
	bF = 100125
	goto aL
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(de)+112))
	u = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		b0 = 0
		goto S
	}
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if B == 0 {
		b0 = 1
		goto S
	}
	bO = 0
	df = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dg = Fn5547(m, df, 2)
	a = m.M
	if !(bO <= dg) {
		Z = bO
		aa = u
		ab = j
		ac = B
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		i = B
		k = u
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		i = B
		k = u
		goto j
	}
	bR = B
	bS = j
	bT = u
	goto I
ar:
	if bY == 0 {
		n = U
		g = i
		h = k
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dh <= aH {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+aH<<2))) = i
	n = U
	g = i
	h = k
	goto s
aM:
	X = 0
	dj = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dj == X {
		n = U
		g = i
		h = k
		goto s
	}
	aI = i
	aJ = aF
	C = k
	aK = X
	aL = X
	aM = X
	goto J
aA:
	b4 = 100125
	goto aB
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, bY, b, e, bZ, b0, Z, K, b1, b2, b3, aa, b4, ab, A, b5 int32
	var b6, ac, b7, b8, ad, b9, ae, L, ca, af, cb, cc, s, ag, ah, cd int32
	var ce, ai, N, cf, aj, cg, ch, c, ak, ci, d, cj, al, ck, am, an int32
	var cl, cm, cn, co, ao, ap, cp, cq, aq, cr, ar, cs, as, ct, cu, cv int32
	var cw, at, cx, au, av, aw, cy, ax, ay, cz, cA, az, cB, aA, aB, cC int32
	var cD, aC, aD, cE, aE, cF, aF, cG, aG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, o, cR, B, C, O, aH, f, aI, cS, aJ, P, cT, aK int32
	var cU, cV, aL, aM, aN, aO, r, aP, cW, cX, cY, i, aQ, aR, cZ, c0 int32
	var c1, c2, aS, aT, aU, aV, aW, aX, aY, c3, Q, c4, x, aZ, a0, c5 int32
	var c6, c7, a1, g, c8, a2, R, c9, a3, da, db, p, D, a4, dc, a5 int32
	var dd, a6, de, df, t, a7, a8, dg, dh, E, S, a9, ba, bb, bc, bd int32
	var be, y, bf, di, bg, z, F, bh, bi, bj, bk, bl, bm, T, bn, bo int32
	var bp, bq, U, br, bs, G, bt, bu, dj, bv, V, dk, bw, dl, dm, h int32
	var bx, by, dn, do, dp, bz, H, bA, W, bB, bC, bD, X, bE, bF, bG int32
	var bH, bI, dq, bJ, bK, bL, bM, u, v, w, j, k, l, n, I, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, q, dr, bV, ds, bW int32
	var bX, Y, dt float64
	_ = cP
	J = 0
	bY = m.G0
	b = bY - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bZ {
	case 0:
		goto M
	case 1:
		goto N
	default:
		bW = J
	}
O:
	m.G0 = b + 32
	return bW
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = ds
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5436(m, l0)
	a = m.M
	goto v
a:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dr == 0 {
		goto g
	}
	bV = m.G1
	Fn5605(m)
	a = m.M
	Fn5423(m, bV+48604, q, bV+1681)
	a = m.M
	goto g
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if j == 0 {
		q = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		q = l
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		q = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	goto a
d:
	j = u
	k = 0
	l = v
	n = w
	goto c
w:
	u = 0
	v = bL
	w = bM
	goto d
x:
	bK = 0
	u = bK
	v = bJ
	w = bK
	goto d
o:
	bJ = 481
	goto x
e:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		goto g
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bI + 1
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP + 1
P:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+12, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto Q
	}
	q = 480
	goto a
f:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	cS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[66])))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if aK == aI {
		goto R
	}
	cU = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, P, aJ, f)
	a = m.M
	aL = cU
S:
	aM = 0
	if aM <= aL {
		goto T
	}
	j = 0
	k = f
	l = 478
	n = aM
	goto c
z:
	if 1073741823 < O {
		f = C
		goto f
	}
	aH = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = C
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c
	O = B
	goto z
i:
	u = 0
	v = 478
	w = aa
	goto d
N:
	if l2 == 0 {
		goto o
	}
	goto e
M:
	b0 = m.G5
	if l2 == b0 {
		goto U
	}
	Z = 475
	K = 0
	if l2 == K {
		bL = Z
		bM = K
		goto w
	}
	b1 = m.G1
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+54604)
	a = m.M
	u = 0
	v = Z
	w = K
	goto d
U:
	aa = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = m.Env.PyObject_Size(m, b4)
	a = m.M
	if ab == -1 {
		u = 0
		v = 476
		w = aa
		goto d
	}
	A = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if A == 0 {
		q = 476
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = m.G12
	if b5 == b6 {
		ad = A
		goto A
	}
	ac = 0
	b7 = Fn5653(m, b+24)
	a = m.M
	if ac <= b7 {
		goto V
	}
	u = ac
	v = 476
	w = 0
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	b9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[66])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if af == 0 {
		goto W
	}
	cb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, L, ae)
	a = m.M
	s = cb
X:
	if s != 0 {
		goto Y
	}
	q = 477
	goto a
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = b8
	goto A
W:
	cc = m.Env.PyObject_GetAttr(m, L, ae)
	a = m.M
	s = cc
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto B
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cd = m.G5
	if s == cd {
		goto h
	}
	ce = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[66])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aj == 0 {
		goto Z
	}
	cg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, N, ai)
	a = m.M
	c = cg
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto ab
	}
	q = 478
	goto a
Z:
	ch = m.Env.PyObject_GetAttr(m, N, ai)
	a = m.M
	c = ch
	goto aa
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G34
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != ci {
		goto ac
	}
	cj = m.G5
	if d == cj {
		goto ad
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(al) {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = ck * (1 - al&3)
	if am != 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ag
	}
	f = c
	goto f
b:
	if o == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	C = o
	O = cR
	goto z
ac:
	cv = m.G12
	if ak != cv {
		goto ah
	}
	cw = m.G5
	if d == cw {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(at) {
		goto ai
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cx * (1 - at&3)
	if au != 0 {
		goto aj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto ak
	}
	o = d
	goto b
ad:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(co)+48))
	if ao == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto j
	}
	cp = m.G35
	cq = m.G5
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	if cp != aq {
		o = aq
		goto b
	}
	cr = m.G35
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ar {
		goto j
	}
	cs = m.G35
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = as
	if as != 0 {
		goto j
	}
	ct = m.G35
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j:
	cu = m.G5
	Fn5609(m, c, cu, 1)
	a = m.M
	goto i
r:
	dt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, dt))
	a = m.M
	o = cm
	goto b
af:
	Y = base.F64_convert_i32_s(am)
	goto r
ae:
	bX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bX, float64(-1)) != 0 {
		Y = bX
		goto r
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		Y = float64(-1)
		goto r
	}
	goto i
ag:
	B = an + 1
	goto p
ah:
	cQ = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	o = cQ
	goto b
q:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if aC == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto k
	}
	cE = m.G35
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cE != aE {
		o = aE
		goto b
	}
	cF = m.G35
	aF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aF {
		goto k
	}
	cG = m.G35
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG
	if aG != 0 {
		goto k
	}
	cH = m.G35
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15659
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+99970, b)
	a = m.M
	goto i
C:
	cB = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if aA == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto q
	}
	cC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	o = cC
	goto b
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA&1 == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto al
	}
	f = c
	goto f
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aw) {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = cy * (1 - aw&3)
	if ax != 0 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto an
	}
	f = c
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	o = d
	goto b
am:
	cz = m.Env.PyLong_FromSsize_t(m, ax+au)
	a = m.M
	o = cz
	goto b
an:
	B = ay + 1
	goto p
al:
	B = az + 1
	goto p
R:
	cV = m.Env.PyObject_SetAttr(m, P, aJ, f)
	a = m.M
	aL = cV
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
Q:
	cZ = m.G9
	if i == cZ {
		goto D
	}
	c0 = m.G10
	if i == c0 {
		goto D
	}
	c1 = m.G5
	if i != c1 {
		goto ao
	}
D:
	c2 = m.G9
	aU = base.B2i32(i == c2)
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if aU == 0 {
		goto aq
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[70])))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[71])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c3, Q, c4)
	a = m.M
	if x == aX {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		g = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
	g = x
F:
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[68])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto as
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, R, a2)
	a = m.M
	p = da
at:
	D = 481
	a4 = 0
	if p != 0 {
		goto au
	}
	j = 0
	k = a4
	l = D
	n = g
	goto c
ao:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ap
	}
	j = 0
	k = i
	l = 480
	n = aS
	goto c
G:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto e
aq:
	dj = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[68])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bw == 0 {
		goto av
	}
	dl = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, V, bv)
	a = m.M
	h = dl
aw:
	bx = 483
	if h == 0 {
		bJ = bx
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	bz = 0
	H = m.Env.PyObject_VectorcallMethod(m, dp, b+12, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto s
	}
	W = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		bC = W
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB
ay:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	X = 0
	if H == X {
		j = X
		k = X
		l = bx
		n = bz
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto e
	}
	bG = H
	goto G
ar:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto az
	}
	c5 = m.G18
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a1 = Fn5426(m, Q)
	a = m.M
	if a1 == 0 {
		goto o
	}
	g = a1
	goto F
as:
	db = m.Env.PyObject_GetAttr(m, R, a2)
	a = m.M
	p = db
	goto at
au:
	dc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a6 == 0 {
		goto aA
	}
	de = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	t = de
aB:
	if t == 0 {
		j = p
		k = a4
		l = D
		n = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dh = m.G23
	if dg == dh {
		goto aC
	}
	bd = b + 16
	be = 0
	y = g
	bf = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	bg = 0
	z = Fn5418(m, y, bd, bf, bg)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	T = 0
	if z == T {
		bL = D
		bM = T
		goto w
	}
	bn = Fn5654(m, l0, z, b+28)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	if bn == 1 {
		goto aE
	}
	bq = 0
	if bn != 0 {
		j = bq
		k = bq
		l = D
		n = T
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	if bs == 0 {
		bG = U
		goto G
	}
	goto e
aA:
	df = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	t = df
	goto aB
aC:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bd = b + 12
	be = E
	y = S
	bf = 3
	goto aD
aE:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
av:
	dm = m.Env.PyObject_GetAttr(m, V, bv)
	a = m.M
	h = dm
	goto aw
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aK, cy, K, aL, ae, aM, af, aN, ag, cz, cA, ah, aO, ai int32
	var aP, L, cB, cC, cD, aj, cE, cF, aQ, ak, al, aR, cG, aS, aT, am int32
	var v, w, cH, cI, cJ, cK, aU, x, aV, an, aW, cL, cM, i, aX, aY int32
	var aZ, a0, cN, cO, C, a1, ao, a2, a3, a4, a5, cP, a6, cQ, a7, cR int32
	var cS, g, a8, ap, a9, cT, cU, ba, bb, bc, bd, N, be, cV, bf, cW int32
	var O, P, aq, Q, bg, R, c, D, bh, s, e, f, cX, cY, bi, cZ int32
	var ar, bj, as, bk, at, bl, au, bm, bn, c0, c1, c2, bo, bp, bq, br int32
	var bs, bt, bu, d, bv, c3, c4, bw, bx, S, by, c5, bz, av, bA, bB int32
	var E, c6, c7, c8, c9, bC, bD, da, db, dc, T, bE, aw, bF, bG, ax int32
	var bH, F, G, bI, bJ, h, bK, bL, dd, ay, k, H, de, df, bM, bN int32
	var bO, bP, bQ, j, l, bR, bS, bT, bU, bV, dg, bW, dh, bX, di, bY int32
	var dj, dk, bZ, b0, b1, dl, b2, b3, dm, dn, do, az, U, V, aA, b4 int32
	var b5, y, q, z, A, b6, b7, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var W, B, t, X, Y, u, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var n, o, p, ci, cj, ck, cl, cm, cn, r, Z, co, cp, aa, cq, cr int32
	var I, ab, dp, dq, dr, ac, cs, ct, ad, cu, cv, cw, J int32
	var ds int64
	_, _, _, _, _ = cD, c9, dc, do, dr
	cx = m.G0
	b = cx - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	ds = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	if l3 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto u
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto v
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 80751
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 20997
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, L+99579, b+48)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cw = m.G1
	Fn5423(m, cw+80718, 575, cw+1681)
	a = m.M
	J = 0
f:
	m.G0 = b + 128
	return J
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ac == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 80751
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab + 20997
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ab+99579, b+80)
	a = m.M
	goto d
R:
	I = v + 2
	goto b
S:
	I = v + 3
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	i = m.Env.PyObject_VectorcallMethod(m, cM, b+104, int32(-2147483647), aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if i == 0 {
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
V:
	a0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	C = m.Env.PyObject_VectorcallMethod(m, cO, b+104, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto l
	}
	ao = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		a3 = ao
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2
W:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if C != 0 {
		goto X
	}
U:
	a5 = m.G1
	Fn5423(m, a5+80718, 576, a5+1681)
	a = m.M
	r = 0
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		J = r
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		J = r
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	J = r
	goto f
x:
	aQ = (2 - l2) & 3
	if aQ == 0 {
		am = l2
		goto Y
	}
	ak = l2
	al = b + 120 + l2<<2
	aR = aQ
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if cG == 0 {
		I = ak
		goto b
	}
	aS = ak + 1
	aT = aR + -1
	if aT != 0 {
		ak = aS
		al = al + 4
		aR = aT
		goto Z
	}
	am = aS
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = am
	w = b + 120 + am<<2
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH == 0 {
		I = v
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cI != 0 {
		goto ab
	}
	I = v + 1
	goto b
O:
	aj = 0
	cE = m.G1
	cF = Fn5541(m, l3, aL, b+104, aj, b+120, l2, K, cE+80751, aj)
	a = m.M
	if cF < aj {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ag = 0
	cz = m.G1
	cA = Fn5541(m, l3, aL, b+104, ag, b+120, l2, K, cz+80751, ag)
	a = m.M
	if cA < ag {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	goto v
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cJ == 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cK == 0 {
		goto S
	}
	aU = v + 4
	if aU != 2 {
		v = aU
		w = w + 16
		goto aa
	}
	goto g
X:
	cP = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[64])))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a7 == 0 {
		goto ag
	}
	cR = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, an, a6)
	a = m.M
	g = cR
ah:
	if g != 0 {
		goto ai
	}
	a8 = m.G1
	Fn5423(m, a8+80718, 577, a8+1681)
	a = m.M
	ap = 0
	n = ap
	o = ap
	p = ap
c:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if o == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		r = n
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		r = n
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		r = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = n
	goto h
ag:
	cS = m.Env.PyObject_GetAttr(m, an, a6)
	a = m.M
	g = cS
	goto ah
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = m.G31
	if a9 == cT {
		goto aj
	}
	cU = m.G32
	if a9 != cU {
		goto ak
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba <= 1073741823 {
		goto al
	}
	R = 0
	c = g
	D = 0
o:
	bh = 0
	s = R
	e = bh
	f = bh
am:
	if D != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G31
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX != cY {
		goto ao
	}
	if bi <= s {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cZ+s<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj < 1073741824 {
		at = ar
		bl = bj
		goto z
	}
	au = ar
A:
	bu = s + 1
	d = au
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G32
	if bv == c3 {
		goto aq
	}
	c4 = m.G31
	if bv != c4 {
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw != 2 {
		E = bw
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		bz = bx
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = by + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = c5
as:
	av = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if bA <= 1073741823 {
		bG = S
		ax = av
		bH = bA
		goto C
	}
	F = S
	G = av
D:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		j = F
		l = G
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ == 0 {
		bO = d
		bP = F
		bQ = G
		goto E
	}
	j = F
	l = G
j:
	if e == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bV = Fn5549(m, j, C)
	a = m.M
	if 0 <= bV {
		goto at
	}
	aB = 578
	aC = c
	aD = j
	aE = l
au:
	if aC == 0 {
		ce = aB
		cf = aD
		cg = aE
		goto av
	}
	aF = aB
	aG = aC
	aH = 0
	aI = aD
	aJ = aE
F:
	W = aF
	B = aG
	t = aH
	X = aI
	Y = aJ
	u = 0
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if t == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto s
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ce = W
	cf = X
	cg = Y
av:
	ch = m.G1
	Fn5423(m, ch+80718, ce, ch+1681)
	a = m.M
	n = 0
	o = cf
	p = cg
	goto c
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	aB = 577
	aC = y
	aD = z
	aE = A
	goto au
I:
	if 1073741823 < aq {
		R = O
		c = P
		D = Q
		goto o
	}
	bg = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		R = O
		c = P
		D = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = O
	c = P
	D = Q
	goto o
ak:
	bd = 0
	N = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if N != 0 {
		goto aw
	}
	be = 0
	y = be
	q = g
	z = bd
	A = be
	goto a
al:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	bc = 0
	O = bc
	P = g
	aq = bb
	Q = bc
	goto I
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if bf == 0 {
		y = N
		q = g
		z = bd
		A = 0
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	O = -1
	P = N
	aq = cW
	Q = bf
	goto I
ax:
	aF = 577
	aG = c
	aH = az
	aI = e
	aJ = f
	goto F
J:
	aA = 577
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		W = aA
		B = c
		t = U
		X = e
		Y = f
		u = V
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		W = aA
		B = c
		t = U
		X = e
		Y = f
		u = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	W = aA
	B = c
	t = U
	X = e
	Y = f
	u = V
	goto r
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dl = Fn5550(m)
	a = m.M
	if dl != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b2 = m.G1
	if k != 0 {
		goto az
	}
	b3 = 20997
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2 + b3
	dm = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, b2+42843, b+32)
	a = m.M
ay:
	az = 0
	if k == az {
		goto ax
	}
	U = az
	V = 0
	goto J
aB:
	dg = m.G9
	bW = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bW {
		goto aC
	}
	dh = m.G9
	*(*int32)(unsafe.Add(a, uint32(dh))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	di = m.G9
	if 1073741823 < bX {
		n = di
		o = j
		p = l
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dj = m.G9
	if bY != 0 {
		n = dj
		o = j
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dk = m.G9
	n = dk
	o = j
	p = l
	goto c
i:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G10
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	bt = bs
aD:
	n = bt
	o = e
	p = f
	goto c
an:
	bm = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bm != 0 {
		bu = s
		d = bm
		goto ap
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto i
	}
	c0 = m.G27
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn5458(m, bn, c1)
	a = m.M
	if c2 != 0 {
		goto aE
	}
	aF = 577
	aG = c
	aH = 0
	aI = e
	aJ = f
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(at))) = bl + 1
	au = at
	goto A
ao:
	if bi <= s {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		au = as
		goto A
	}
	at = as
	bl = bk
	goto z
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	j = bP
	l = bQ
	goto j
ar:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		y = c
		q = d
		z = e
		A = f
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dd)+112))
	k = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bZ = 0
	goto K
C:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
	F = bG
	G = ax
	goto D
aG:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bE + 1
aH:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bF {
		F = T
		G = aw
		goto D
	}
	bG = T
	ax = aw
	bH = bF
	goto C
B:
	if E < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c6 = m.G1
	c7 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, c6+99663, b)
	a = m.M
	y = c
	q = d
	z = e
	A = f
	goto a
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB == 2 {
		goto aG
	}
	E = bB
	goto B
aI:
	if E < 0 {
		y = c
		q = d
		z = e
		A = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	bC = m.G1
	if E == 1 {
		goto aJ
	}
	bD = 20997
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC + bD
	da = m.G26
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, bC+42843, b+16)
	a = m.M
	y = c
	q = d
	z = e
	A = f
	goto a
aJ:
	bD = 100125
	goto aK
aF:
	H = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if H == 0 {
		bZ = 1
		goto K
	}
	de = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	df = Fn5547(m, de, 2)
	a = m.M
	if !(0 <= df) {
		U = H
		V = h
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		j = k
		l = H
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		j = k
		l = H
		goto j
	}
	bO = h
	bP = k
	bQ = H
	goto E
at:
	if bV == 0 {
		s = bu
		e = j
		f = l
		goto am
	}
	goto aB
az:
	b3 = 100125
	goto aA
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cu, d, cv, r, y, aP, cw, cx, cy, aQ, cz, cA, aR, aS, R, cB int32
	var aT, e, an, aU, s, cC, cD, aV, cE, ao, aW, ap, aX, aq, aY, ar int32
	var aZ, a0, cF, cG, cH, a1, a2, a3, a4, a5, g, a6, a7, cI, cJ, a8 int32
	var a9, S, ba, cK, bb, as, bc, bd, C, cL, cM, cN, cO, at, be, bf int32
	var cP, cQ, cR, T, bg, au, bh, av, bi, bj, D, E, bk, bl, h, bm int32
	var bn, cS, aw, l, F, bo, cT, cU, bp, bq, br, bs, bt, G, H, U int32
	var bu, bv, V, bw, bx, c, I, cV, b, by, cW, cX, ax, cY, bz, i int32
	var cZ, c0, c1, c2, c3, W, bA, bB, c4, bC, c5, J, ay, bD, az, bE int32
	var bF, bG, bH, K, bI, bJ, aA, aB, aC, c6, c7, aD, bK, c8, aE, c9 int32
	var bL, j, da, db, dc, dd, de, X, bM, bN, df, dg, dh, bO, di, dj int32
	var bP, dk, Y, aF, Z, dl, dm, aG, bQ, dn, aa, bR, do, ab, aH, ac int32
	var dp, bS, dq, aI, dr, ad, bT, ds, bU, dt, ae, aJ, af, bV, du, bW int32
	var dv, aK, dw, ag, bX, dx, ah, aL, ai, bY, dy, dz, aM, dA, aj, bZ int32
	var k, dB, dC, dD, dE, dF, ak, b0, b1, aN, aO, n, b2, dG, dH, L int32
	var b3, al, f, dI, b4, dJ, b5, dK, b6, dL, dM, b7, b8, b9, ca, dN int32
	var cb, cc, dO, dP, dQ, cd, z, ce, t, u, v, cf, N, am, O, P int32
	var Q, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, o, p, dR, cq, cr int32
	var q, w, x, cs, ct int32
	var dS, dT, A, B float64
	_, _, _, _ = cy, cO, cR, dQ
	cu = m.G0
	d = cu - 64
	m.G0 = d
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cv != 0 {
		cs = d
		ct = 0
		goto N
	}
	if l2 == 0 {
		o = l0
		p = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if y != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 93017
	cw = m.G39
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, aP+7102, d)
	a = m.M
	o = l0
	p = d
e:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dR != 0 {
		goto P
	}
	q = o
	w = p
	x = 0
f:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn7387(m, q)
	a = m.M
	cs = w
	ct = x
N:
	m.G0 = cs + 64
	return ct
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = m.G31
	if aQ == cz {
		goto Q
	}
	cA = m.G32
	if aQ != cA {
		goto R
	}
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		aS = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	aS = 0
S:
	e = y
	an = aS
	aU = 0
T:
	s = aU
U:
	if an != 0 {
		goto V
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = m.G31
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cC != cD {
		goto W
	}
	if aV <= s {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cE+s<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aW < 1073741824 {
		aq = ao
		aY = aW
		goto s
	}
	ar = ao
t:
	g = ar
	a6 = s + 1
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G32
	if a7 == cI {
		goto Y
	}
	cJ = m.G31
	if a7 != cJ {
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a8 != 2 {
		C = a8
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		bb = a9
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = cK
aa:
	as = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if bc <= 1073741823 {
		av = as
		bi = S
		bj = bc
		goto v
	}
	D = as
	E = S
w:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		G = D
		H = E
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl == 0 {
		br = g
		bs = D
		bt = E
		goto x
	}
	G = D
	H = E
j:
	U = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	if V == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	c = *(*int32)(unsafe.Add(a, uint32(r)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G34
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if I != cV {
		goto ab
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cW = m.G34
	if by != cW {
		goto ac
	}
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(dS, dT) != 0 {
		goto a
	}
	f = 0
b:
	if f == 0 {
		s = a6
		goto U
	}
a:
	dI = m.G9
	b4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < b4 {
		goto ad
	}
	dJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(dJ))) = b4 + 1
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = m.G9
	if 1073741823 < b5 {
		q = l0
		w = d
		x = dK
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	dL = m.G9
	if b6 != 0 {
		q = l0
		w = d
		x = dL
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dM = m.G9
	q = l0
	w = d
	x = dM
	goto f
y:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if N == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if Q == 0 {
		o = l0
		p = d
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < co {
		o = l0
		p = d
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp
	if cp != 0 {
		o = l0
		p = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	o = l0
	p = d
	goto e
c:
	cf = 0
	N = t
	am = u
	O = cf
	P = v
	Q = cf
	goto y
g:
	ce = 0
	t = ce
	u = z
	v = ce
	goto c
R:
	R = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if R == 0 {
		o = l0
		p = d
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	if aT == 0 {
		z = R
		goto g
	}
	e = R
	an = aT
	aU = -1
	goto T
A:
	t = cd
	u = e
	v = 0
	goto c
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto C
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	ca = 0
	dN = Fn7591(m)
	a = m.M
	if dN != 0 {
		t = ca
		u = e
		v = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7
	cb = m.G1
	if l != 0 {
		goto ae
	}
	cc = 20997
af:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cb + cc
	dO = m.G26
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cb+42843, d+48)
	a = m.M
	t = ca
	u = e
	v = l
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		q = l0
		w = d
		x = a3
		goto f
	}
	a5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 + 1
	q = l0
	w = d
	x = a5
	goto f
V:
	aZ = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aZ != 0 {
		g = aZ
		a6 = s
		goto X
	}
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto i
	}
	cF = m.G27
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn7411(m, a0, cG)
	a = m.M
	if cH == 0 {
		z = e
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
	ar = aq
	goto t
W:
	if aV <= s {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		ar = ap
		goto t
	}
	aq = ap
	aY = aX
	goto s
x:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	G = bs
	H = bt
	goto j
Z:
	h = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if h == 0 {
		cd = g
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	l = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto ag
	}
	b7 = 0
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	D = av
	E = bi
	goto w
ah:
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
ai:
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bh {
		D = au
		E = T
		goto w
	}
	av = au
	bi = T
	bj = bh
	goto v
u:
	if C < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	cL = m.G1
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+99663, d+16)
	a = m.M
	t = g
	u = e
	v = 0
	goto c
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bd == 2 {
		goto ah
	}
	C = bd
	goto u
aj:
	at = 0
	if C < at {
		t = g
		u = e
		v = at
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	be = m.G1
	if C == 1 {
		goto ak
	}
	bf = 20997
al:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = be + bf
	cP = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, be+42843, d+32)
	a = m.M
	t = g
	u = e
	v = at
	goto c
ak:
	bf = 100125
	goto al
ag:
	F = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if F == 0 {
		b7 = 1
		goto B
	}
	bo = 0
	cT = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn7602(m, cT)
	a = m.M
	if cU < bo {
		N = bo
		am = e
		O = F
		P = l
		Q = h
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		G = F
		H = l
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		G = F
		H = l
		goto j
	}
	br = h
	bs = F
	bt = l
	goto x
k:
	f = int32(uint32(al^-1) >> 31)
	goto b
q:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto am
	}
	b3 = L
an:
	al = b3
	goto k
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = dG - dH
	goto q
d:
	b2 = 0
	if n < b2 {
		cd = b2
		goto A
	}
	f = n
	goto b
r:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n = aO
	goto d
h:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if k == 0 {
		z = e
		goto g
	}
	dB = m.G9
	if k == dB {
		goto F
	}
	dC = m.G10
	if k == dC {
		goto F
	}
	dD = m.G5
	if k != dD {
		goto ap
	}
F:
	dE = m.G9
	ak = base.B2i32(k == dE)
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		n = ak
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		n = ak
		goto d
	}
	aN = k
	aO = ak
	goto r
ab:
	c4 = m.G12
	if I != c4 {
		goto ar
	}
	if c == b {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = m.G12
	if bC != c5 {
		goto as
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != ay {
		goto at
	}
	K = int32(uint32(J) >> 3)
au:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto ao
	}
	bI = K << 2
	bJ = 8
	aA = b + bI + bJ
	aB = K
	aC = c + bI + bJ
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = c6 - c7
	if uint32(aB) < 2 {
		L = aD
		goto q
	}
	bK = -4
	if aD == 0 {
		aA = aA + bK
		aB = aB + -1
		aC = aC + bK
		goto av
	}
	L = aD
	goto q
ac:
	cX = m.G12
	if by != cX {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ax) {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(A, base.F64_convert_i32_s(cY*(1-ax&3))) != 0 {
		goto a
	}
	f = 0
	goto b
aw:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_ge(A, float64(0)) != 0 {
		goto a
	}
	f = 0
	goto b
ax:
	bz = ax & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto ay
	}
	if 1 < uint32(bz) {
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		f = 0
		goto b
	}
az:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if i == 0 {
		z = e
		goto g
	}
	cZ = m.G9
	if i == cZ {
		goto G
	}
	c0 = m.G10
	if i == c0 {
		goto G
	}
	c1 = m.G5
	if i != c1 {
		goto aA
	}
G:
	c2 = m.G9
	W = base.B2i32(i == c2)
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		n = W
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		aN = i
		aO = W
		goto r
	}
	n = W
	goto d
ay:
	if bz == 0 {
		f = 0
		goto b
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto az
aA:
	c3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = c3
	goto aB
ar:
	df = m.G14
	if I != df {
		goto aC
	}
	if c == b {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G14
	if dg != dh {
		goto h
	}
	bO = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if bO != -1 {
		goto aD
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		z = e
		goto g
	}
aD:
	f = int32(uint32(bO^-1) >> 31)
	goto b
as:
	c8 = m.G34
	if bC != c8 {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aE) {
		goto aE
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(B, base.F64_convert_i32_s(c9*(1-aE&3))) != 0 {
		goto a
	}
	f = 0
	goto b
at:
	bD = 3
	az = J & bD
	bE = ay & bD
	if !(uint32(az) <= uint32(bE)) {
		al = -1
		goto k
	}
	if !(uint32(bE) <= uint32(az)) {
		al = 1
		goto k
	}
	bF = 3
	bG = int32(uint32(J) >> (uint(bF) % 32))
	bH = (bG - int32(uint32(ay)>>(uint(bF)%32))) * (1 - az)
	if bH != 0 {
		al = bH
		goto k
	}
	K = bG
	goto au
aE:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_le(B, float64(0)) != 0 {
		goto a
	}
	f = 0
	goto b
aF:
	bL = aE & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aG
	}
	if uint32(bL) <= 1 {
		goto aH
	}
	f = 0
	goto b
H:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if j == 0 {
		z = e
		goto g
	}
	da = m.G9
	if j == da {
		goto I
	}
	db = m.G10
	if j == db {
		goto I
	}
	dc = m.G5
	if j != dc {
		goto aI
	}
I:
	dd = m.G9
	X = base.B2i32(j == dd)
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		n = X
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN == 0 {
		aN = j
		aO = X
		goto r
	}
	n = X
	goto d
aH:
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto H
aG:
	if bL == 0 {
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) == 0 {
		goto H
	}
	f = 0
	goto b
aI:
	de = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	X = de
	goto aJ
aC:
	dj = m.G13
	if I != dj {
		goto aK
	}
	if c == b {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G13
	if bP != dk {
		goto aL
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y < aF {
		goto aM
	}
	Z = aF
aN:
	if Z != 0 {
		goto aO
	}
	if Y != 0 {
		goto a
	}
	f = 0
	goto b
aK:
	ds = m.G36
	if I != ds {
		goto h
	}
	if c == b {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G36
	if bU != dt {
		goto aP
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae < aJ {
		goto aQ
	}
	af = aJ
aR:
	if af != 0 {
		goto aS
	}
	if ae != 0 {
		goto a
	}
	f = 0
	goto b
aL:
	do = m.G36
	if bP != do {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab < aH {
		goto aT
	}
	ac = aH
aU:
	if ac != 0 {
		goto aV
	}
	if ab != 0 {
		goto a
	}
	f = 0
	goto b
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aG = dl - dm
	if Z < 2 {
		aa = aG
		goto J
	}
	if aG != 0 {
		aa = aG
		goto J
	}
	bQ = 16
	dn = m.Env.Memcmp(m, c+bQ, b+bQ, Z)
	a = m.M
	aa = dn
J:
	if aa != 0 {
		goto aW
	}
	bR = Y - aF
aX:
	if -1 < bR {
		goto a
	}
	f = 0
	goto b
aM:
	Z = Y
	goto aN
aW:
	bR = aa
	goto aX
aV:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aI = dp - dq
	if ac < 2 {
		ad = aI
		goto K
	}
	if aI != 0 {
		ad = aI
		goto K
	}
	dr = m.Env.Memcmp(m, c+16, bS, ac)
	a = m.M
	ad = dr
K:
	if ad != 0 {
		goto aY
	}
	bT = ab - aH
aZ:
	if -1 < bT {
		goto a
	}
	f = 0
	goto b
aT:
	ac = ab
	goto aU
aY:
	bT = ad
	goto aZ
aP:
	dx = m.G13
	if bU != dx {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah < aL {
		goto a0
	}
	ai = aL
a1:
	if ai != 0 {
		goto a2
	}
	if ah != 0 {
		goto a
	}
	f = 0
	goto b
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	aK = du - dv
	if af < 2 {
		ag = aK
		goto L
	}
	if aK != 0 {
		ag = aK
		goto L
	}
	dw = m.Env.Memcmp(m, bV, bW, af)
	a = m.M
	ag = dw
L:
	if ag != 0 {
		goto a3
	}
	bX = ae - aJ
a4:
	if -1 < bX {
		goto a
	}
	f = 0
	goto b
aQ:
	af = ae
	goto aR
a3:
	bX = ag
	goto a4
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = dy - dz
	if ai < 2 {
		aj = aM
		goto M
	}
	if aM != 0 {
		aj = aM
		goto M
	}
	dA = m.Env.Memcmp(m, bY, b+16, ai)
	a = m.M
	aj = dA
M:
	if aj != 0 {
		goto a5
	}
	bZ = ah - aL
a6:
	if -1 < bZ {
		goto a
	}
	f = 0
	goto b
a0:
	ai = ah
	goto a1
a5:
	bZ = aj
	goto a6
ap:
	dF = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ak = dF
	goto aq
am:
	b3 = 0 - L
	goto an
ae:
	cc = 100125
	goto af
P:
	cq = 0
	Fn7614(m, cq)
	a = m.M
	cr = m.G1
	Fn7374(m, cr+25400, 565, cr+1651)
	a = m.M
	q = o
	w = p
	x = cq
	goto f
}
func Fn7966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bR, b, as, G, at, Z, au, aa, av, ab, aw, ac, bS, bT, ad int32
	var ax, ae, ay, af, az, H, bU, bV, bW, ag, bX, bY, aA, aB, ah, ai int32
	var bZ, aj, ak, n, o, b0, b1, b2, b3, aC, b4, I, J, c, b5, b6 int32
	var b7, aD, aE, K, aF, aG, aH, b8, al, b9, z, aI, aJ, ca, cb, cc int32
	var aK, f, cd, aL, ce, aM, cf, cg, i, L, aN, ch, ci, am, an, aO int32
	var aP, aQ, aR, p, A, aS, aT, aU, j, aV, aW, aX, aY, ao, q, B int32
	var d, aZ, a0, a1, a2, a3, a4, a5, cj, ck, cl, cm, e, a6, a7, cn int32
	var co, C, a8, a9, cp, cq, r, ba, bb, bc, bd, be, bf, cr, bg, bh int32
	var cs, ct, s, cu, cv, t, bi, bj, bk, cw, bl, bm, bn, bo, N, cx int32
	var cy, ap, O, bp, aq, bq, l, br, P, Q, bs, bt, R, bu, u, v int32
	var w, D, bv, bw, bx, by, g, h, bz, x, y, bA, bB, bC, bD, k int32
	var S, bE, bF, T, bG, bH, U, bI, bJ, E, V, cz, cA, cB, W, bK int32
	var bL, X, bM, bN, Y, bO, bP, bQ, F int32
	var cC, cD int64
	_, _ = bW, cB
	ar = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ar {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto s
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 16076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 20997
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+99579, b)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	bQ = m.G1
	Fn7746(m, bQ+16058, 93, bQ+2212)
	a = m.M
	F = 0
h:
	m.G0 = b + 96
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 16076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 20997
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+99579, b+32)
	a = m.M
	goto f
R:
	E = o + 2
	goto c
S:
	E = o + 3
	goto c
T:
	E = l2 + ai
	goto c
i:
	b4 = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b4 == c {
		goto v
	}
	b5 = m.G10
	if c == b5 {
		goto v
	}
	b6 = m.G5
	if c != b6 {
		goto U
	}
v:
	b7 = m.G9
	aE = base.B2i32(c == b7)
V:
	if aE != 0 {
		goto W
	}
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	l = 99
b:
	br = m.G1
	Fn7746(m, br+16058, l, br+2212)
	a = m.M
	k = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		F = k
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		F = k
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		F = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = k
	goto h
w:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ak = l2
		goto Y
	}
	ah = b + 80 + l2<<2
	ai = 0
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bZ == 0 {
		goto T
	}
	aj = ai + 1
	if aB^aj != 3 {
		ah = ah + 4
		ai = aj
		goto Z
	}
	ak = l2 + aj
Y:
	if uint32(l2) < 3 {
		goto i
	}
	n = b + 80 + ak<<2
	o = ak
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b0 == 0 {
		E = o
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b1 != 0 {
		goto ab
	}
	E = o + 1
	goto c
O:
	ag = 0
	bX = m.G1
	bY = Fn7943(m, l3, at, b+64, ag, b+80, l2, G, bX+16076, ag)
	a = m.M
	if bY < ag {
		goto f
	}
	goto w
s:
	if l2 != 3 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = 0
	bS = m.G1
	bT = Fn7943(m, l3, at, b+64, ac, b+80, l2, G, bS+16076, ac)
	a = m.M
	if bT < ac {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto w
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	goto t
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto u
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b2 == 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b3 == 0 {
		goto S
	}
	aC = o + 4
	if aC != 3 {
		n = n + 16
		o = aC
		goto aa
	}
	goto i
o:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if x == 0 {
		k = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		k = y
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = y
	goto d
a:
	bz = m.G1
	Fn7746(m, bz+16058, h, bz+2212)
	a = m.M
	x = g
	y = 0
	goto o
p:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if v == 0 {
		g = u
		h = w
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = u
		h = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = u
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = u
	h = w
	goto a
j:
	bu = m.G1
	Fn7746(m, bu+16058, R, bu+2212)
	a = m.M
	x = d
	y = 0
	goto o
z:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		R = P
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		R = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	R = P
	goto j
U:
	aD = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto V
	}
	l = 98
	goto b
W:
	aH = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[77])))
	al = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[78])))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b8, al, b9)
	a = m.M
	if z == 0 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		f = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	f = z
A:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[79])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto aj
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	i = cf
ak:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto al
	}
	if 1073741823 < L {
		goto B
	}
	aN = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G23
	if ch == ci {
		goto am
	}
	p = 0
	A = i
	aS = b + 68
	aT = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aU = 0
	j = Fn7744(m, A, aS, aT, aU)
	a = m.M
	if p == aU {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if j != 0 {
		goto ao
	}
	l = 100
	goto b
X:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	k = K
	goto d
ai:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto D
	}
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto ar
	}
	l = 100
	goto b
D:
	aK = Fn7753(m, al)
	a = m.M
	if aK != 0 {
		f = aK
		goto A
	}
	l = 100
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aj:
	cg = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	i = cg
	goto ak
al:
	aq = 100
	if 1073741823 < L {
		l = aq
		goto b
	}
	bq = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		l = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = aq
	goto b
am:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
as:
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	p = an
	A = am
	aS = b + 64
	aT = 2
	goto an
ao:
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao == -1 {
		g = 0
		h = 101
		goto a
	}
	if ao < 2 {
		N = 0
		goto F
	}
	q = 0
	B = 1
au:
	d = Fn7967(m, j, B, 1)
	a = m.M
	if d != 0 {
		goto av
	}
	g = q
	h = 102
	goto a
F:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	ap = m.Env.PyUnicode_Join(m, cy, j)
	a = m.M
	if ap != 0 {
		goto aw
	}
	g = N
	h = 107
	goto a
ax:
	N = d
	goto F
av:
	if q == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	a1 = m.Env.PySequence_Contains(m, c, d)
	a = m.M
	if !(0 <= a1) {
		g = d
		h = 103
		goto a
	}
	if a1 != 1 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if a4 == 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto G
	}
	cj = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, I, d)
	a = m.M
	e = cj
H:
	if e != 0 {
		goto az
	}
	g = d
	h = 104
	goto a
e:
	bo = B + 2
	if bo < ao {
		q = d
		B = bo
		goto au
	}
	goto ax
I:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto e
ay:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[81])))
	s = m.Env.PyNumber_Add(m, ct, d)
	a = m.M
	if s != 0 {
		goto aA
	}
	R = 106
	goto j
G:
	if a3 == 0 {
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if ck != 0 {
		cl = Fn7754(m, I, d)
		a = m.M
		e = cl
		goto H
	}
aB:
	cm = Fn7755(m, I, d)
	a = m.M
	e = cm
	goto H
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 + 1
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if C == 0 {
		u = d
		v = e
		w = 104
		D = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if r == 0 {
		g = d
		h = 104
		goto a
	}
	cr = Fn7968(m, j, B, r)
	a = m.M
	if !(0 <= cr) {
		P = 104
		Q = r
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh == 0 {
		bn = r
		goto I
	}
	goto e
aA:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[84])))
	t = m.Env.PyNumber_Add(m, s, cv)
	a = m.M
	if t == 0 {
		P = 106
		Q = s
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bk = 0
	cw = Fn7968(m, j, B, t)
	a = m.M
	if !(bk <= cw) {
		u = d
		v = bk
		w = 106
		D = t
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto e
	}
	bn = t
	goto I
aw:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O == 0 {
		u = N
		v = 0
		w = 107
		D = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ap
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = c
	x = N
	y = O
	goto o
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cg, b, ch, ah, ai, aD, aj, ci, cj, w, R, ck, cl, cm, S int32
	var aE, s, aF, o, aG, T, cn, co, cp, aH, aI, cq, aJ, cr, aK, cs int32
	var ct, f, aL, aM, aN, cu, aO, cv, aP, cw, cx, C, cy, cz, p, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cA, cB, aY, aZ, a0, I, cC, a1, cD int32
	var U, ak, V, W, a2, X, d, J, a3, r, g, q, cE, cF, a4, cG int32
	var al, a5, am, a6, an, a7, ao, a8, a9, cH, cI, cJ, ba, bb, bc, bd int32
	var x, c, be, bf, bg, bh, cK, cL, h, bi, bj, D, ap, cM, cN, cO int32
	var cP, bk, bl, y, bm, bn, bo, cQ, cR, u, bp, bq, K, aq, e, br int32
	var bs, cS, ar, bt, bu, Y, bv, cT, cU, bw, bx, cV, cW, L, by, bz int32
	var cX, bA, bB, cY, bC, bD, cZ, c0, E, bE, bF, c1, bG, bH, c2, c3 int32
	var c4, bI, c5, bJ, c6, c7, F, c8, Z, c9, da, db, dc, N, bK, bL int32
	var bM, dd, bN, de, bO, bP, bQ, bR, bS, as, bT, O, bU, bV, bW, bX int32
	var bY, bZ, b0, G, b1, i, j, k, l, n, b2, b3, at, au, av, aw int32
	var ax, b4, ay, az, aA, H, b5, b6, aa, ab, ac, b7, df, ad, ae, aB int32
	var af, b8, z, A, B, b9, ca, cb, cc, t, v, ag, cd, ce, cf, P int32
	var Q int32
	var dg int64
	_, _ = cm, cp
	aC = 0
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	ch = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == aC {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 100125
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, T+99579, b)
	a = m.M
b:
	cf = m.G1
	Fn8629(m, cf+14139, 183, cf+2648)
	a = m.M
	P = b
	Q = 0
f:
	m.G0 = P + 80
	return Q
e:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if ag == 0 {
		P = t
		Q = v
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		P = t
		Q = v
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		P = t
		Q = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	P = t
	Q = v
	goto f
Q:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[86])))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto R
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cs
S:
	aL = 0
	aM = 185
	if f == aL {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
U:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[87])))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aP == 0 {
		goto V
	}
	cw = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, s, aO)
	a = m.M
	C = cw
W:
	if C == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p != 0 {
		goto Y
	}
T:
	aW = 0
	aa = aW
	ab = aW
	ac = aM
h:
	b7 = m.G1
	Fn8629(m, b7+14139, ac, b7+2648)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aa
	ae = ab
	aB = df
	af = aL
Z:
	if 1073741823 < aB {
		z = ad
		A = ae
		B = af
		goto i
	}
	b8 = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		z = ad
		A = ae
		B = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	z = ad
	A = ae
	B = af
i:
	if A == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if z == 0 {
		t = b
		v = B
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		t = b
		v = B
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		t = b
		v = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = b
	v = B
	goto e
aa:
	if w == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
k:
	aF = 0
	o = m.Env.PyList_New(m, aF)
	a = m.M
	if o != 0 {
		goto Q
	}
	aG = m.G1
	Fn8629(m, aG+14139, 184, aG+2648)
	a = m.M
	t = b
	v = aF
	goto e
q:
	if l2 != 1 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	s = S
	goto k
r:
	aj = 0
	ci = m.G1
	cj = Fn8691(m, l3, l1+l2<<2, b+64, aj, b+60, l2, ah, ci+14155, aj)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cj < aj {
		goto aa
	}
	if l2 != 0 {
		s = w
		goto k
	}
	if w != 0 {
		s = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 14155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+99579, b+32)
	a = m.M
	goto b
O:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto r
R:
	ct = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = ct
	goto S
l:
	if H == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	aa = az
	ab = ay
	ac = aA
	goto h
v:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		ay = at
		az = au
		aA = aw
		H = ax
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ay = at
	az = au
	aA = aw
	H = ax
	goto l
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		ay = i
		az = j
		aA = l
		H = n
		goto l
	}
	b3 = b2
	at = i
	au = j
	av = k
	aw = l
	ax = n
	goto v
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	G = 0
	b1 = 185
	if I == G {
		aa = G
		ab = G
		ac = b1
		goto h
	}
	i = G
	j = G
	k = I
	l = b1
	n = G
	goto a
y:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	i = bU
	j = bW
	k = bX
	l = bY
	n = 0
	goto a
X:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		aa = bR
		ab = bR
		ac = aM
		goto h
	}
	as = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	bT = 185
	O = 0
	if as != 0 {
		b3 = as
		at = O
		au = O
		av = f
		aw = bT
		ax = O
		goto v
	}
	bU = O
	bV = f
	bW = O
	bX = f
	bY = bT
	goto y
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = m.G31
	if aX == cA {
		goto ad
	}
	cB = m.G32
	if aX != cB {
		goto ae
	}
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY <= 1073741823 {
		goto af
	}
	X = 0
	d = p
	J = 0
n:
	a3 = 0
	r = X
	g = a3
	q = a3
c:
	if J != 0 {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G31
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != cF {
		goto ah
	}
	if a4 <= r {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cG+r<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a5 < 1073741824 {
		an = al
		a7 = a5
		goto z
	}
	ao = al
A:
	x = r + 1
	c = ao
ai:
	if q == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
aj:
	bh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	D = 0
	ap = 186
	if h == D {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	cM = m.G9
	if h == cM {
		goto C
	}
	cN = m.G10
	if h == cN {
		goto C
	}
	cO = m.G5
	if h != cO {
		goto ak
	}
C:
	cP = m.G9
	bl = base.B2i32(h == cP)
al:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl != 0 {
		goto am
	}
	if 1073741823 < y {
		goto D
	}
	bm = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
an:
	bo = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	if K == 1073741823 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	if K == 0 {
		aq = u
		goto F
	}
	e = u
d:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cS = m.G5
	if e == cS {
		goto ao
	}
	ar = 0
	bt = m.Env.PySequence_Contains(m, o, e)
	a = m.M
	if ar <= bt {
		goto ap
	}
	i = c
	j = e
	k = d
	l = 187
	n = ar
	goto a
V:
	cx = m.Env.PyObject_GetAttr(m, s, aO)
	a = m.M
	C = cx
	goto W
G:
	if 1073741823 < ak {
		X = U
		d = V
		J = W
		goto n
	}
	a2 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		X = U
		d = V
		J = W
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	X = U
	d = V
	J = W
	goto n
ae:
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if I == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a1 == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -1
	ak = cD
	V = I
	W = a1
	goto G
af:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a0 = 0
	U = a0
	ak = aZ
	V = p
	W = a0
	goto G
aq:
	c4 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[86])))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bJ == 0 {
		goto ar
	}
	c6 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, s, bI)
	a = m.M
	F = c6
as:
	c8 = m.G5
	if F != 0 {
		goto at
	}
	i = c
	j = c8
	k = d
	l = 196
	n = D
	goto a
g:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if bc <= 1073741823 {
		goto au
	}
	z = g
	A = q
	B = o
	goto i
ag:
	a8 = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a8 != 0 {
		x = r
		c = a8
		goto ai
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto g
	}
	cH = m.G27
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn8721(m, a9, cI)
	a = m.M
	if cJ != 0 {
		goto av
	}
	i = q
	j = g
	k = d
	l = 185
	n = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	ao = an
	goto A
ah:
	if a4 <= r {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		ao = am
		goto A
	}
	an = am
	a7 = a6
	goto z
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
au:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	ad = g
	ae = q
	aB = bd
	af = o
	goto Z
ak:
	bk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto al
	}
	i = c
	j = g
	k = d
	l = ap
	n = h
	goto a
F:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = aq
	goto d
am:
	if 1073741823 < y {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	if y == 1073741823 {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		e = h
		goto d
	}
	aq = h
	goto F
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aw:
	bx = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cX = m.G5
	if L != 0 {
		goto ax
	}
	i = c
	j = cX
	k = d
	l = 191
	n = D
	goto a
ap:
	if bt != 0 {
		r = x
		g = e
		q = c
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu <= Y {
		goto J
	}
	if Y <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y + 1
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(cT+Y<<2))) = e
	r = x
	g = e
	q = c
	goto c
J:
	cU = m.Env.PyList_Append(m, o, e)
	a = m.M
	if cU != -1 {
		r = x
		g = e
		q = c
		goto c
	}
	i = c
	j = e
	k = d
	l = 189
	n = ar
	goto a
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	cY = m.G5
	if L != cY {
		r = x
		g = e
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
az:
	bD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	c1 = m.G5
	if E == 0 {
		i = c
		j = c1
		k = d
		l = 192
		n = D
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c2 = m.G5
	if E != c2 {
		r = x
		g = e
		q = c
		goto c
	}
aA:
	goto aq
M:
	c3 = m.G5
	if E != c3 {
		r = x
		g = e
		q = c
		goto c
	}
	goto aA
ar:
	c7 = m.Env.PyObject_GetAttr(m, s, bI)
	a = m.M
	F = c7
	goto as
at:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	N = Fn8624(m, dc, b+68, -2147483646)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bM = 195
	dd = m.G5
	if N == 0 {
		i = c
		j = dd
		k = d
		l = bM
		n = Z
		goto a
	}
	Fn8704(m, N)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	de = m.G5
	if 1073741823 < bN {
		i = c
		j = de
		k = d
		l = bM
		n = Z
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	bP = 195
	bQ = m.G5
	if bO == 0 {
		bU = c
		bV = N
		bW = bQ
		bX = d
		bY = bP
		goto y
	}
	i = c
	j = bQ
	k = d
	l = bP
	n = Z
	goto a
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, b, ap, b1, K, aq, Z, ar, aa, as, b2, b3, ab, at, ac, au int32
	var L, b4, b5, b6, b7, b8, av, ad, ae, aw, b9, ax, ay, af, t, u int32
	var ca, cb, cc, cd, az, aA, N, O, r, aB, ce, aC, aD, C, cf, cg int32
	var aE, aF, aG, aH, aI, g, ch, aJ, ci, aK, cj, ck, j, P, aL, cl int32
	var cm, aM, cn, co, cp, o, Q, aN, cq, cr, cs, aO, ct, cu, c, aP int32
	var R, cv, cw, cx, aQ, aR, cy, ag, cz, D, aS, aT, cA, cB, cC, aU int32
	var aV, k, cD, aW, cE, aX, cF, cG, l, S, aY, cH, cI, ah, ai, aZ int32
	var a0, a1, a2, E, a3, v, a4, cJ, i, a5, a6, a7, a8, aj, ak, F int32
	var cK, cL, cM, cN, G, cO, cP, al, am, a9, ba, bb, bc, bd, H, w int32
	var be, h, bf, bg, bh, bi, bj, bk, cQ, bl, cR, bm, cS, cT, n, bn int32
	var cU, bo, cV, bp, cW, cX, bq, T, br, bs, bt, bu, an, p, cY, cZ int32
	var c0, bv, bw, bx, by, bz, ao, bA, bB, bC, bD, bE, bF, bG, d, e int32
	var f, bH, x, y, z, bI, bJ, bK, bL, bM, bN, A, B, bO, s, q int32
	var bP, bQ, U, bR, bS, V, bT, bU, I, W, c1, c2, c3, X, bV, bW int32
	var Y, bX, bY, bZ, J int32
	var c4 int64
	_, _, _ = b6, cf, c3
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	c4 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 20997
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, L+99579, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bZ = m.G1
	Fn8917(m, bZ+81112, 564, bZ+2374)
	a = m.M
	J = 0
f:
	m.G0 = b + 80
	return J
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 20997
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+99579, b+32)
	a = m.M
	goto d
N:
	I = t + 2
	goto c
O:
	I = t + 3
	goto c
g:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[97])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[98])))
	if aB < 1 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ce != 12 {
		goto q
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[98]))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(aC+912356+aD<<2)+2348))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	cf = m.Env.PyObject_Init(m, C, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	g = C
P:
	ch = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[99])))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aK == 0 {
		goto Q
	}
	cj = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, r, aJ)
	a = m.M
	j = cj
R:
	P = 568
	if j == 0 {
		A = g
		B = P
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G11
	cm = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[100])))
	if aL == cl {
		goto S
	}
	cn = m.G33
	if aL != cn {
		goto T
	}
S:
	co = Fn9094(m, j, aM)
	a = m.M
	o = co
U:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto V
	}
	if 1073741823 < Q {
		goto r
	}
	aN = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr&16 == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aO == 0 {
		goto s
	}
	ct = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, O)
	a = m.M
	c = ct
W:
	if c != 0 {
		goto X
	}
	aP = 0
	d = aP
	e = aP
	f = 569
a:
	bH = m.G1
	Fn8917(m, bH+81112, f, bH+2374)
	a = m.M
	x = d
	y = e
	z = 0
t:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if y == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		s = g
		q = z
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		s = g
		q = z
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		s = g
		q = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = g
	q = z
h:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		J = q
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		J = q
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		J = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	J = q
	goto f
w:
	av = (2 - l2) & 3
	if av == 0 {
		af = l2
		goto Y
	}
	ad = l2
	ae = b + 72 + l2<<2
	aw = av
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 == 0 {
		I = ad
		goto c
	}
	ax = ad + 1
	ay = aw + -1
	if ay != 0 {
		ad = ax
		ae = ae + 4
		aw = ay
		goto Z
	}
	af = ax
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = af
	u = b + 72 + af<<2
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if ca == 0 {
		I = t
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cb != 0 {
		goto ab
	}
	I = t + 1
	goto c
K:
	b7 = m.G1
	b8 = Fn9042(m, l3, aq, b+56, b+72, l2, K, b7+81264)
	a = m.M
	if b8 < 0 {
		goto d
	}
	goto w
o:
	if l2 != 2 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto g
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	b2 = m.G1
	b3 = Fn9042(m, l3, aq, b+56, b+72, l2, K, b2+81264)
	a = m.M
	if b3 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
L:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto p
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cc == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cd == 0 {
		goto O
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto aa
	}
	goto g
b:
	bO = m.G1
	Fn8917(m, bO+81112, B, bO+2374)
	a = m.M
	s = A
	q = 0
	goto h
q:
	cg = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aE = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aE != 0 {
		g = aE
		goto P
	}
	aF = 564
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		B = aF
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	B = aF
	goto b
Q:
	ck = m.Env.PyObject_GetAttr(m, r, aJ)
	a = m.M
	j = ck
	goto R
T:
	cp = m.Env.PyObject_GetItem(m, j, aM)
	a = m.M
	o = cp
	goto U
x:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	d = bE
	e = c
	f = bG
	goto a
ag:
	if 1073741823 < S {
		goto y
	}
	bB = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bC = m.G1
	Fn8917(m, bC+81112, 572, bC+2374)
	a = m.M
	bD = 0
	x = bD
	y = c
	z = bD
	goto t
ah:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by <= 1073741823 {
		goto ai
	}
	d = 0
	e = c
	f = aj
	goto a
aj:
	if 1073741823 < T {
		d = h
		e = c
		f = bn
		goto a
	}
	bw = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	bx = 577
	if bw != 0 {
		d = h
		e = c
		f = bx
		goto a
	}
	bE = h
	bF = n
	bG = bx
	goto x
z:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if cZ&1 != 0 {
		goto A
	}
	c0 = m.Env.PyObject_SetAttr(m, r, O, p)
	a = m.M
	if c0 != -1 {
		goto A
	}
	d = an
	e = p
	f = 580
	goto a
l:
	cD = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[101])))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aX == 0 {
		goto ak
	}
	cF = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, k, aW)
	a = m.M
	l = cF
al:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto ag
	}
	if 1073741823 < S {
		goto B
	}
	aY = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cI = m.G23
	if cH == cI {
		goto am
	}
	E = l
	a3 = b + 60
	v = 0
	a4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	i = Fn8911(m, E, a3, a4)
	a = m.M
	if v == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aj = 572
	if i != 0 {
		goto ao
	}
	d = 0
	e = c
	f = aj
	goto a
V:
	if 1073741823 < Q {
		A = g
		B = P
		goto b
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		A = g
		B = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = g
	B = P
	goto b
s:
	cu = m.Env.PyObject_GetAttr(m, o, O)
	a = m.M
	c = cu
	goto W
X:
	R = 0
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
	cx = m.Env.PyObject_HasAttrWithError(m, c, cw)
	a = m.M
	switch cx + 1 {
	case 0:
		d = R
		e = c
		f = 570
		goto a
	case 1:
		an = R
		p = c
		goto z
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aR = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[103])))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104])))
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ag, cz)
	a = m.M
	if D == 0 {
		goto aq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		k = D
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
	k = D
	goto l
aq:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto D
	}
	cA = m.G18
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aT, cB)
	a = m.M
	if cC != 0 {
		goto ar
	}
	d = R
	e = c
	f = 572
	goto a
D:
	aU = Fn8930(m, ag)
	a = m.M
	if aU != 0 {
		k = aU
		goto l
	}
	d = R
	e = c
	f = 572
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ak:
	cG = m.Env.PyObject_GetAttr(m, k, aW)
	a = m.M
	l = cG
	goto al
am:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	E = ah
	a3 = b + 56
	v = ai
	a4 = 2
	goto an
ao:
	ak = 0
	F = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	G = Fn8912(m, F+793604, ak, cK, g, cL, cM, cN)
	a = m.M
	if G == ak {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cP = m.G23
	if cO == cP {
		goto au
	}
	bd = b + 60
	H = i
	w = ak
	be = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = Fn8911(m, H, bd, be)
	a = m.M
	if w == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if h != 0 {
		goto aw
	}
	d = 0
	e = c
	f = aj
	goto a
au:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
ax:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bd = b + 56
	H = al
	w = am
	be = 2
	goto av
aw:
	cQ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[108])))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bm == 0 {
		goto az
	}
	cS = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, r, bl)
	a = m.M
	n = cS
aA:
	bn = 577
	if n == 0 {
		d = h
		e = c
		f = bn
		goto a
	}
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[108])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto aB
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, h, bo, n)
	a = m.M
	bq = cW
aC:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if bq < 0 {
		goto aj
	}
	if 1073741823 < T {
		goto I
	}
	br = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	an = h
	p = h
	goto z
az:
	cT = m.Env.PyObject_GetAttr(m, r, bl)
	a = m.M
	n = cT
	goto aA
aB:
	cX = m.Env.PyObject_SetAttr(m, h, bo, n)
	a = m.M
	bq = cX
	goto aC
A:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bv + 1
aE:
	x = an
	y = p
	z = p
	goto t
ai:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	ao = 0
	bA = 572
	if bz == ao {
		bE = ao
		bF = i
		bG = bA
		goto x
	}
	d = ao
	e = c
	f = bA
	goto a
}
func Fn9547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, aa, ab, ac, bZ, b0, b1, ad, ae, b2, b3, D, af, b4, z int32
	var ag, b5, b6, b7, R, ah, ai, f, aj, t, ak, S, b8, al, b9, am int32
	var ca, E, cb, cc, cd, an, ce, j, cf, ao, ap, o, cg, aq, ar, as int32
	var c, ch, at, au, p, av, aw, ax, F, ci, q, ay, cj, G, T, az int32
	var aA, aB, aC, A, u, aD, aE, aF, B, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, C, ck, U, r, cl, aP, V, aQ, W, aR, cm, H, d, e int32
	var cn, aS, co, aT, cp, cq, g, aU, cr, cs, I, aV, X, aW, aX, aY int32
	var aZ, a0, J, a1, a2, a3, a4, a5, a6, a7, ct, a8, cu, a9, cv, ba int32
	var v, k, w, x, cw, bb, cx, cy, cz, bc, cA, cB, cC, cD, h, bd int32
	var be, bf, bg, cE, cF, cG, cH, cI, Y, bh, bi, cJ, K, s, bj, L int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, cK, cL, bG, cM, cN, cO, cP, y, bH int32
	var bI, bJ, bK, cQ, cR, Z, bL, bM, cS, cT, i, O, bN, bO, l, P int32
	var bP, bQ, bR, bS, bT, n, bU, bV, bW, bX, Q int32
	_, _ = b7, cd
	bY = m.G0
	b = bY - 64
	m.G0 = b
	if l3 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto y
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if bZ&4 == ab {
		goto Q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	z = ad
e:
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 62088
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, ag+100081, b+32)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	an = m.G1
	Fn9343(m, an+61950, 879, an+2269)
	a = m.M
	Q = 0
f:
	m.G0 = b + 64
	return Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto R
	}
	l = 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bT = m.G1
	Fn9343(m, bT+61950, 884, bT+2269)
	a = m.M
	n = 0
c:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		Q = n
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		Q = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Q = n
	goto f
S:
	ce = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	j = ce
	goto z
y:
	if l2 != 2 {
		goto T
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
U:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
V:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	b8 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if am == S {
		goto S
	}
	ca = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	j = ca
	goto z
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	b2 = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if b2 == ae {
		goto b
	}
	b3 = m.Env.PyDict_Next(m, l3, b+60, b+40, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 != 1 {
		z = D
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		z = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = b4
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 62088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, E+99579, b)
	a = m.M
	goto b
R:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[110])))
	o = m.Env.X_PyType_Lookup(m, ao, ap)
	a = m.M
	if o == 0 {
		goto W
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+136))
	if aq != 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
	c = o
B:
	ch = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[111])))
	p = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if p == 0 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if aw != 0 {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = p
	ay = av
ab:
	cj = m.G23
	if ay == cj {
		goto ac
	}
	A = q
	u = 0
	aD = b + 44
	aE = -2147483648
ad:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	B = Fn9355(m, A, aD, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if u == aF {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if B == aK {
		goto j
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	U = ck
ae:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	if r == 0 {
		goto af
	}
	cl = m.G5
	if r != cl {
		goto ag
	}
af:
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP != 0 {
		U = aP
		goto ae
	}
	V = 0
	H = V
	d = V
	e = V
ah:
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[112])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aT == 0 {
		goto ai
	}
	cp = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	g = cp
aj:
	if g == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	I = m.Env.PyObject_VectorcallMethod(m, cs, b+40, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
k:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	if I == aZ {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = H
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if J == a1 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ct = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[114])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a9 != 0 {
		goto am
	}
	cv = m.Env.PyObject_Call(m, c, a8, int32(0))
	a = m.M
	y = cv
G:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		n = I
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = I
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		l = i
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		l = i
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = i
	goto d
o:
	i = 0
	goto a
W:
	cS = m.G4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetObject(m, cT, ap)
	a = m.M
	goto o
X:
	as = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, o, j, ao)
	a = m.M
	if as == 0 {
		goto o
	}
	c = as
	goto B
j:
	Z = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		i = Z
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		i = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = Z
	goto a
Y:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
Z:
	F = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, p, j, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = F
	ay = ci
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
an:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto I
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	A = G
	u = T
	aD = b + 40
	aE = 1
	goto ad
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
ap:
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	H = r
	d = W
	e = cm
	goto ah
ai:
	cq = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	g = cq
	goto aj
am:
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+10430)
	a = m.M
	if cL != 0 {
		goto J
	}
	bG = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		y = bG
		goto G
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		goto J
	}
	cN = m.G1
	cO = m.G19
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+41256)
	a = m.M
J:
	y = 0
	goto G
F:
	ba = m.G1
	Fn9343(m, ba+61950, 885, ba+2269)
	a = m.M
	Fn9344(m, C, b+60, b+52, b+56)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	x = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if x == 0 {
		s = k
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bb != 0 {
		goto ar
	}
	cx = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	h = cx
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if h == 0 {
		s = k
		goto p
	}
	cE = m.G9
	if h == cE {
		goto N
	}
	cF = m.G10
	if h == cF {
		goto N
	}
	cG = m.G5
	if h != cG {
		goto as
	}
N:
	cH = m.G9
	Y = base.B2i32(h == cH)
at:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto O
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if Y < 0 {
		s = k
		goto p
	}
	if Y != 0 {
		goto au
	}
	cJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, cJ, v, k, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	s = K
p:
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = H
	if L == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		i = s
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		i = s
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = s
	goto a
al:
	X = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aX = X
aw:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW
	goto aw
au:
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	if N == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		n = bD
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	n = bF
	goto c
ar:
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+10430)
	a = m.M
	if cz != 0 {
		goto P
	}
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc != 0 {
		h = bc
		goto K
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto P
	}
	cB = m.G1
	cC = m.G19
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+41256)
	a = m.M
P:
	h = 0
	goto K
as:
	cI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Y = cI
	goto at
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bU, b, bV, S, T, ae, U, bW, bX, o, D, bY, bZ, b0, E int32
	var af, l, V, b1, ag, b2, ah, b3, F, b4, b5, b6, ai, aj, b7, i int32
	var b8, ak, al, p, b9, am, an, ao, c, ca, ap, aq, q, ar, as, at int32
	var G, cb, r, au, cc, H, W, av, aw, ax, ay, z, u, az, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, B, cd, X, s, ce, aL int32
	var Y, aM, Z, aN, cf, I, d, e, cg, aO, ch, aP, ci, cj, f, aQ int32
	var aR, ck, cl, J, aS, aa, aT, aU, aV, aW, aX, K, aY, aZ, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, a7, v, j, w, x, cp, a8, cq int32
	var cr, cs, a9, ct, cu, cv, cw, g, ba, bb, bc, bd, cx, cy, cz, cA int32
	var cB, ab, be, bf, cC, L, t, bg, N, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var cD, cE, bD, cF, cG, cH, cI, y, bE, bF, bG, bH, cJ, cK, ac, bI int32
	var bJ, cL, cM, h, P, bK, bL, n, Q, bM, bN, bO, bP, bQ, k, R int32
	var bR, bS, bT, C int32
	var cN int64
	_, _ = b0, b6
	ad = 0
	bU = m.G0
	b = bU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bV = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == ad {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+99579, b)
	a = m.M
b:
	bT = m.G1
	Fn9343(m, bT+50905, 895, bT+2269)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto S
	}
	n = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	bQ = m.G1
	Fn9343(m, bQ+50905, 900, bQ+2269)
	a = m.M
	k = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		C = k
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		C = k
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		C = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = k
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, l, ag)
	a = m.M
	i = b7
	goto A
U:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	b1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[109])))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if ah == V {
		goto T
	}
	b3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, ag)
	a = m.M
	i = b3
	goto A
y:
	if l2 != 1 {
		goto R
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	l = E
	goto h
z:
	U = 0
	bW = m.G1
	bX = Fn9435(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bW+51614, U)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX < U {
		goto U
	}
	if l2 != 0 {
		l = o
		goto h
	}
	if o != 0 {
		l = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+99579, b+32)
	a = m.M
	goto b
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
S:
	b8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110])))
	p = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if p == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	if am != 0 {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		c = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	c = p
B:
	ca = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[111])))
	q = m.Env.X_PyType_Lookup(m, ap, aq)
	a = m.M
	if q == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	if as != 0 {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	au = ar
ac:
	cc = m.G23
	if au == cc {
		goto ad
	}
	z = r
	u = 0
	az = b + 60
	aA = -2147483648
ae:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	A = Fn9355(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if u == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if A == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cd
af:
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	if s == 0 {
		goto ag
	}
	ce = m.G5
	if s != ce {
		goto ah
	}
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aL != 0 {
		X = aL
		goto af
	}
	Y = 0
	I = Y
	d = Y
	e = Y
ai:
	cg = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aP == 0 {
		goto aj
	}
	ci = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, aO)
	a = m.M
	f = ci
ak:
	if f == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 1073741824 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	if J == aW {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if K == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[114])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a6 != 0 {
		goto an
	}
	co = m.Env.PyObject_Call(m, c, a5, int32(0))
	a = m.M
	y = co
G:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		k = J
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		k = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = J
	goto c
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		n = h
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		n = h
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = h
	goto e
o:
	h = 0
	goto a
X:
	cL = m.G4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetObject(m, cM, al)
	a = m.M
	goto o
Y:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, p, i, ak)
	a = m.M
	if ao == 0 {
		goto o
	}
	c = ao
	goto B
j:
	ac = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		h = ac
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	goto a
Z:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
aa:
	G = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, i, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = G
	au = cb
	goto ac
ad:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto I
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	z = H
	u = W
	az = b + 56
	aA = 1
	goto ae
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aM + 1
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ar:
	cf = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	I = s
	d = Z
	e = cf
	goto ai
aj:
	cj = m.Env.PyObject_GetAttr(m, l, aO)
	a = m.M
	f = cj
	goto ak
an:
	cD = m.G1
	cE = m.Env.Py_EnterRecursiveCall(m, cD+10430)
	a = m.M
	if cE != 0 {
		goto J
	}
	bD = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		y = bD
		goto G
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF != 0 {
		goto J
	}
	cG = m.G1
	cH = m.G19
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+41256)
	a = m.M
J:
	y = 0
	goto G
F:
	a7 = m.G1
	Fn9343(m, a7+50905, 901, a7+2269)
	a = m.M
	Fn9344(m, B, b+76, b+68, b+72)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if x == 0 {
		t = j
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if a8 != 0 {
		goto as
	}
	cq = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	g = cq
K:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if g == 0 {
		t = j
		goto p
	}
	cx = m.G9
	if g == cx {
		goto N
	}
	cy = m.G10
	if g == cy {
		goto N
	}
	cz = m.G5
	if g != cz {
		goto at
	}
N:
	cA = m.G9
	ab = base.B2i32(g == cA)
au:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if ab < 0 {
		t = j
		goto p
	}
	if ab != 0 {
		goto av
	}
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, cC, v, j, w)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	t = L
p:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = I
	if N == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		h = t
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		h = t
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = t
	goto a
am:
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = aa
ax:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT
	goto ax
av:
	if v == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bt = *(*int32)(unsafe.Add(a, uint32(B)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = I
	if O == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		k = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	k = bC
	goto c
as:
	cr = m.G1
	cs = m.Env.Py_EnterRecursiveCall(m, cr+10430)
	a = m.M
	if cs != 0 {
		goto P
	}
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto K
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto P
	}
	cu = m.G1
	cv = m.G19
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+41256)
	a = m.M
P:
	g = 0
	goto K
at:
	cB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ab = cB
	goto au
}
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, aC, cn, ag, ah, aD, ai, aE, aj, co, cp, aF, cq, T, aG int32
	var ak, cr, U, cs, ct, cu, V, aH, aI, W, aJ, al, am, aK, cv, X int32
	var aL, c, cw, cx, aM, cy, aN, r, cz, aO, aP, aQ, cA, cB, cC, Y int32
	var aR, aS, aT, an, cD, cE, aU, cF, cG, z, Z, aV, aW, s, aX, cH int32
	var aY, aZ, cI, cJ, cK, a0, cL, a1, ao, cM, ap, a2, cN, cO, a3, cP int32
	var aq, cQ, A, a4, a5, cR, cS, cT, a6, i, cU, cV, ar, as, a7, a8 int32
	var a9, ba, B, t, bb, bc, e, bd, be, bf, bg, at, d, bh, cW, bi int32
	var cX, cY, bj, au, cZ, bk, bl, c0, c1, c2, c3, c4, c5, c6, c7, bm int32
	var bn, c8, h, bo, bp, c9, n, bq, br, av, bs, f, da, aw, bt, bu int32
	var bv, o, ax, C, ay, bw, bx, by, db, az, dc, D, bz, bA, dd, de int32
	var df, bB, j, dg, dh, aA, aB, bC, bD, bE, bF, u, bG, E, bH, k int32
	var bI, bJ, bK, bL, bM, aa, bN, di, dj, bO, bP, bQ, ab, F, ac, bR int32
	var bS, ad, bT, dk, dl, dm, p, q, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, v, w, x, y, b4, b5, b6, b7, G, H, b8, I, J, K int32
	var L, b9, N, O, P, Q, ca, cb, cc, cd, ce, cf, g, l, ae, cg int32
	var ch, af, ci, cj, R, S int32
	var dn, do, dp, ck, cl int64
	var dq, dr float64
	_, _, _ = cu, cz, cC
	cm = m.G0
	b = cm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dn = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto j
	}
	if ag == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 59186
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	aO = r + 4790
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto R
	}
	aP = 2
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto T
	}
	aQ = r + 20997
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, r+99579, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	aT = m.G1
	Fn9343(m, aT+59176, 937, aT+2269)
	a = m.M
	R = b
	S = 0
g:
	m.G0 = R + 80
	return S
a:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if af == 0 {
		R = g
		S = l
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		R = g
		S = l
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		R = g
		S = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	R = g
	S = l
	goto g
v:
	if N == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if P == 0 {
		g = b
		l = Q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		g = b
		l = Q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		g = b
		l = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = b
	l = Q
	goto a
b:
	b9 = m.G1
	Fn9343(m, b9+59176, I, b9+2269)
	a = m.M
	N = J
	O = K
	P = L
	Q = aM
	goto v
c:
	b8 = 0
	I = G
	J = b8
	K = b8
	L = H
	goto b
V:
	if aN == 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	aU = 950
	cF = m.G26
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	z = Fn9355(m, cG, b+60, -2147483647)
	a = m.M
	if z == an {
		G = aU
		H = an
		goto c
	}
	Z = 0
	Fn9469(m, z, Z)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		I = aU
		J = Z
		K = Z
		L = Z
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	s = 0
	aX = 950
	if aW != 0 {
		I = aX
		J = s
		K = s
		L = s
		goto b
	}
	bZ = aX
	b0 = s
	b1 = s
	b2 = z
	b3 = s
X:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	v = bZ
	w = b0
	x = b1
	y = b3
d:
	b4 = v
	b5 = w
	b6 = x
	b7 = y
Y:
	I = b4
	J = b7
	K = b5
	L = b6
	goto b
h:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = 0
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[120])))
	aN = Fn9507(m, c, cy)
	a = m.M
	if aM <= aN {
		goto V
	}
	G = 949
	H = 0
	goto c
s:
	switch l2 + -1 {
	case 0:
		al = 0
		goto w
	case 1:
		goto Z
	default:
		goto O
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
t:
	aj = 0
	co = m.G1
	cp = Fn9435(m, l3, l1+l2<<2, b+56, aj, b+72, l2, ag, co+59186, aj)
	a = m.M
	if cp < aj {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF != 0 {
		ak = aF
		goto aa
	}
	cq = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[121])))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	ak = T
aa:
	if l2 != 0 {
		c = ak
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cr != 0 {
		c = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 59186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 100125
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, U+99579, b+32)
	a = m.M
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if al != 0 {
		c = al
		goto h
	}
	cv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[121])))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	c = X
	goto h
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	al = W
	goto w
P:
	aO = r + 5543
	goto Q
R:
	aP = 1
	goto S
T:
	aQ = r + 100125
	goto U
W:
	cH = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[120])))
	if c == aY {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G12
	if aZ != cI {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = cJ & 1
x:
	if ao == 0 {
		goto aj
	}
ah:
	cM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[122])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		g = b
		l = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[122])))
	g = b
	l = cO
	goto a
aj:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	aq = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aq, cQ)
	a = m.M
	if A == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		i = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	i = A
y:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G23
	if cU == cV {
		goto al
	}
	B = i
	t = 0
	bb = b + 60
	bc = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn9355(m, B, bb, bc)
	a = m.M
	if t == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	at = 0
	if e != 0 {
		goto an
	}
	G = 953
	H = at
	goto c
ai:
	cK = m.G34
	if aZ == cK {
		dq = *(*float64)(unsafe.Add(a, uint32(c)+8))
		ao = base.F64_eq(dq, float64(0))
		goto x
	}
	a0 = 0
	cL = m.Env.PyObject_RichCompare(m, c, aY, int32(2))
	a = m.M
	a1 = Fn9466(m, cL)
	a = m.M
	if a0 <= a1 {
		ao = a1
		goto x
	}
	G = 951
	H = a0
	goto c
A:
	G = 953
	H = 0
	goto c
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ao
	}
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a6 = Fn9362(m, aq)
	a = m.M
	if a6 == 0 {
		goto A
	}
	i = a6
	goto y
al:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8 + 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	B = ar
	t = as
	bb = b + 56
	bc = 2
	goto am
an:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		b4 = 954
		b5 = 0
		b6 = at
		b7 = e
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G12
	cY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	if bi != cX {
		goto as
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au&1 == 0 {
		goto at
	}
	cZ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = cZ
e:
	bo = 955
	if h == 0 {
		v = bo
		w = d
		x = at
		y = e
		goto d
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c9 = m.G49
	n = Fn9355(m, c9, b+60, -2147483647)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if n == 0 {
		v = bo
		w = d
		x = bp
		y = e
		goto d
	}
	av = 0
	bs = 955
	f = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if f == av {
		ab = bs
		F = n
		ac = av
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if aw == 0 {
		ab = bs
		F = n
		ac = av
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bv = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bv != 0 {
		goto au
	}
	ad = 0
av:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto E
	}
	dk = m.G27
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = Fn9432(m, bT, dl)
	a = m.M
	if dm != 0 {
		goto aw
	}
	p = 955
	q = ad
i:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		v = p
		w = d
		x = q
		y = e
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV == 0 {
		bZ = p
		b0 = d
		b1 = q
		b2 = f
		b3 = e
		goto X
	}
	I = p
	J = e
	K = d
	L = q
	goto b
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bk != 0 {
		goto ay
	}
	bn = bm
az:
	c8 = m.Env.PyLong_FromLong(m, bn+-1)
	a = m.M
	h = c8
	goto e
as:
	c5 = m.G34
	if bi != c5 {
		goto aA
	}
	dr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c6 = m.Env.PyFloat_FromDouble(m, base.F64_add(dr, float64(-1)))
	a = m.M
	h = c6
	goto e
at:
	bk = au & 2
	bl = int32(uint32(au) >> 3)
	if bl == 1 {
		goto ax
	}
	if bl != 2 {
		goto aB
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ck = do<<30 | dp
	if bk != 0 {
		goto aC
	}
	cl = ck
aD:
	c0 = m.Env.PyLong_FromLongLong(m, cl+-1)
	a = m.M
	h = c0
	goto e
aB:
	c1 = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	h = c4
	goto e
aC:
	cl = 0 - ck
	goto aD
aA:
	c7 = m.Env.PyNumber_Subtract(m, c, bj)
	a = m.M
	h = c7
	goto e
ay:
	bn = 0 - bm
	goto az
E:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bY = m.Env.PyList_AsTuple(m, d)
	a = m.M
	if bY == 0 {
		goto aE
	}
	N = e
	O = d
	P = ad
	Q = bY
	goto v
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
p:
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if f == 0 {
		v = ab
		w = d
		x = ac
		y = e
		goto d
	}
	p = ab
	q = ac
	goto i
au:
	ax = bv
	ay = 0
	o = ax
	C = ay
aF:
	if C == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	by = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123])))
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[124])))
	dc = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, db, az, dc)
	a = m.M
	if D == 0 {
		goto aG
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		j = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	j = D
H:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = m.G23
	if dg == dh {
		goto aH
	}
	u = 0
	bG = -2147483647
	E = j
	bH = b + 60
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	k = Fn9355(m, E, bH, bG)
	a = m.M
	if u == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if k != 0 {
		goto aJ
	}
	p = 956
	q = o
	goto i
aG:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto J
	}
	dd = m.G18
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bA, de)
	a = m.M
	if df != 0 {
		goto aK
	}
	p = 956
	q = o
	goto i
J:
	bB = Fn9362(m, az)
	a = m.M
	if bB != 0 {
		j = bB
		goto H
	}
	p = 956
	q = o
	goto i
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	u = aB
	bG = 2
	E = aA
	bH = b + 56
	goto aI
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM <= aa {
		goto L
	}
	if aa <= bM>>1 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa + 1
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(di+aa<<2))) = k
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bQ = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bQ == 0 {
		ad = o
		goto av
	}
	ax = bQ
	ay = o
	o = ax
	C = ay
	goto aF
L:
	dj = m.Env.PyList_Append(m, d, k)
	a = m.M
	if dj != -1 {
		goto aO
	}
	ab = 956
	F = k
	ac = o
	goto p
aE:
	v = 957
	w = d
	x = ad
	y = e
	goto d
}
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, W, cn, X, Y, au, Z, av, aa, aw, ab, ax, ac, co, cp int32
	var ay, cq, G, az, ad, aA, cr, aB, cs, aC, ae, aD, ct, aE, cu, aF int32
	var af, cv, H, cw, cx, cy, I, aG, aH, o, J, aI, aJ, K, aK, aL int32
	var aM, L, aN, ag, ah, ai, aj, aO, cz, N, aP, ak, cA, aQ, cB, aR int32
	var al, cC, aS, cD, aT, p, t, u, c, aU, cE, aV, aW, cF, cG, aX int32
	var q, cH, aY, aZ, a0, cI, cJ, cK, O, a1, a2, P, a3, a4, Q, a5 int32
	var a6, a7, cL, cM, a8, a9, cN, cO, ba, bb, cP, am, cQ, v, bc, bd int32
	var cR, cS, cT, be, h, cU, cV, an, ao, bf, bg, bh, bi, w, r, bj int32
	var bk, bl, bm, bn, bo, bp, cW, cX, bq, ap, br, bs, aq, bt, bu, bv int32
	var bw, cY, d, bx, cZ, ar, c0, x, by, bz, c1, c2, c3, bA, e, y int32
	var c4, c5, as, at, bB, bC, bD, bE, z, bF, s, bG, f, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, c6, bP, c7, bQ, c8, c9, g, bR, da, bS, db int32
	var bT, dc, dd, bU, de, df, dg, dh, bV, bW, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, A, B, C, D, E, b8, j, k, l, b9 int32
	var ca, n, i, cb, cc, S, cd, ce, T, cf, cg, U, ch, ci, V, cj int32
	var ck, F int32
	var cl, di, dj int64
	_, _, _ = cy, cH, cK
	cm = m.G0
	b = cm - 112
	m.G0 = b
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	W = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	di = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto i
	}
	if X == 0 {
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
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11463
	cH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aY = q + 4790
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto T
	}
	aZ = 4
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto V
	}
	a0 = q + 20997
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, q+99579, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	a7 = m.G1
	Fn9973(m, a7+11450, 1074, a7+2323)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
a:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		F = i
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		F = i
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		F = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = i
	goto e
f:
	if j == 0 {
		n = k
		i = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		n = k
		i = l
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		n = k
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	i = l
	goto a
b:
	b8 = m.G1
	Fn9973(m, b8+11450, E, b8+2323)
	a = m.M
	j = C
	k = D
	l = 0
	goto f
c:
	C = A
	D = c
	E = B
	goto b
p:
	A = 0
	B = 1083
	goto c
z:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+87)))
	if cX&16 == 0 {
		goto X
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= br {
		d = ap
		goto A
	}
	bu = br
	bv = ap
	bw = bq + 923464
Y:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	cY = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = cY
A:
	bx = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[132])))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[133])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ar, c0)
	a = m.M
	if x == 0 {
		goto Z
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		e = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by + 1
	e = x
B:
	y = Fn10134(m, p, d)
	a = m.M
	if y == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G23
	if c4 == c5 {
		goto ab
	}
	z = e
	bF = b + 80 | 4
	s = 0
	bG = -2147483644
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	f = Fn9963(m, z, bF, bG)
	a = m.M
	if s == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto C
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if f == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto E
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	c6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[134])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bQ == 0 {
		goto ad
	}
	c8 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, f, bP)
	a = m.M
	g = c8
ae:
	bR = 1089
	if g == 0 {
		C = d
		D = f
		E = bR
		goto b
	}
	da = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[135])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(db)+64))
	if bT == 0 {
		goto af
	}
	dc = m.G1
	dd = m.Env.Py_EnterRecursiveCall(m, dc+10430)
	a = m.M
	if dd != 0 {
		goto r
	}
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, g, bS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		R = bU
		goto F
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de != 0 {
		goto r
	}
	df = m.G1
	dg = m.G19
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+41256)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		C = d
		D = f
		E = bR
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 1089
	if b3 != 0 {
		C = d
		D = f
		E = b4
		goto b
	}
	b5 = g
	b6 = f
	b7 = b4
ag:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	C = d
	D = b6
	E = b7
	goto b
G:
	bb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[132])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[133])))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, am, cQ)
	a = m.M
	if v == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		h = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bc + 1
	h = v
H:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cV = m.G23
	if cU == cV {
		goto ai
	}
	w = h
	r = 0
	bj = b + 80 | 4
	bk = -2147483644
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bl = Fn9963(m, w, bj, bk)
	a = m.M
	if r == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bl == 0 {
		goto p
	}
	n = c
	i = bl
	goto a
J:
	if a8&134217728 == 0 {
		goto z
	}
	a9 = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[130])))
	ba = m.Env.PySequence_Contains(m, c, cO)
	a = m.M
	if a9 <= ba {
		goto ak
	}
	A = a9
	B = 1082
	goto c
al:
	if aX == 0 {
		goto G
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+84))
	a8 = cM
	goto J
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
am:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+84))
	if aV&268435456 == 0 {
		a8 = aV
		goto J
	}
	aW = 0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[131])))
	aX = m.Env.PySequence_Contains(m, c, cG)
	a = m.M
	if aW <= aX {
		goto al
	}
	A = aW
	B = 1081
	goto c
t:
	o = 0
	switch l2 + -1 {
	case 0:
		ag = o
		ah = o
		ai = o
		goto K
	case 1:
		aL = o
		aM = o
		goto L
	case 2:
		aJ = o
		goto M
	case 3:
		goto an
	default:
		goto Q
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
u:
	ac = 0
	co = m.G1
	cp = Fn10103(m, l3, l1+l2<<2, b+80, ac, b+64, l2, X, co+11463, ac)
	a = m.M
	if cp < ac {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		ad = ay
		goto ao
	}
	cq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[129])))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ad = G
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ae = aA
		goto aq
	}
	cr = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aB {
		goto ar
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aB + 1
ar:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	ae = aC
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		af = aD
		goto as
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto at
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	af = aF
as:
	if l2 != 0 {
		p = ad
		t = ae
		u = af
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		p = ad
		t = ae
		u = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 11463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 100125
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, H+99579, b+32)
	a = m.M
	goto i
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto u
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto w
P:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto x
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if ag != 0 {
		ak = ag
		goto az
	}
	cz = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[129])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ak = N
az:
	if ah != 0 {
		al = ah
		goto aB
	}
	cA = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aQ {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aQ + 1
aC:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	al = aR
aB:
	if ai != 0 {
		p = ak
		t = al
		u = ai
		goto h
	}
	cC = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aS {
		goto aD
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS + 1
aD:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	p = ak
	t = al
	u = aT
	goto h
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	ag = L
	ah = aL
	ai = aM
	goto K
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aL = K
	aM = aJ
	goto L
an:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aJ = J
	goto M
R:
	aY = q + 5543
	goto S
T:
	aZ = 1
	goto U
V:
	a0 = q + 100125
	goto W
ak:
	if ba != 0 {
		goto z
	}
	goto G
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aH
	}
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	be = Fn9980(m, am)
	a = m.M
	if be == 0 {
		goto p
	}
	h = be
	goto H
ai:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	w = an
	r = ao
	bj = b + 80
	bk = 5
	goto aj
X:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[130])))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bt {
		d = aq
		goto A
	}
	bu = bt
	bv = aq
	bw = bs + 925260
	goto Y
g:
	A = d
	B = 1088
	goto c
Z:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aK
	}
	c1 = m.G18
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bz, c2)
	a = m.M
	if c3 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bA = Fn9980(m, ar)
	a = m.M
	if bA == 0 {
		goto g
	}
	e = bA
	goto B
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 1088
	if b0 == 0 {
		b5 = e
		b6 = c
		b7 = b1
		goto ag
	}
	A = d
	B = b1
	goto c
ab:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bC + 1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	z = as
	bF = b + 80
	s = at
	bG = 5
	goto ac
ad:
	c9 = m.Env.PyObject_GetAttr(m, f, bP)
	a = m.M
	g = c9
	goto ae
F:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		j = d
		k = f
		l = R
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		j = d
		k = f
		l = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = d
	k = f
	l = R
	goto f
af:
	bV = 0
	bW = m.Env.PyObject_Call(m, g, bS, bV)
	a = m.M
	if bW == bV {
		goto r
	}
	R = bW
	goto F
}
func Fn11225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, az, cn, N, aA, ad, aB, ae, aC, co, cp, af, aD, ag, aE int32
	var O, cq, cr, cs, ct, cu, aF, ah, ai, aG, cv, aH, aI, aj, q, r int32
	var cw, cx, cy, cz, aJ, c, aK, P, cA, cB, aL, cC, aM, cD, cE, h int32
	var cF, ak, cG, aN, cH, cI, cJ, cK, s, aO, aP, aQ, aR, cL, cM, z int32
	var aS, aT, aU, Q, aV, aW, aX, al, t, aY, aZ, a0, k, a1, cN, am int32
	var cO, A, a2, a3, cP, cQ, cR, a4, l, a5, a6, a7, a8, a9, ba, bb int32
	var cS, cT, R, d, bc, bd, cU, an, cV, B, be, bf, cW, cX, cY, bg int32
	var i, cZ, ao, c0, bh, c1, c2, c3, c4, n, bi, bj, bk, c5, o, bl int32
	var c6, c7, S, bm, bn, bo, bp, bq, br, bs, bt, bu, c8, ap, c9, C int32
	var bv, bw, da, db, dc, bx, j, by, aq, dd, bz, bA, D, de, bB, bC int32
	var bD, bE, bF, bG, bH, df, dg, dh, di, dj, bI, ar, as, at, p, E int32
	var dk, bJ, dl, bK, dm, dn, bL, do, bM, dp, bN, dq, dr, ds, dt, bO int32
	var bP, bQ, bR, au, bS, bT, bU, bV, bW, F, av, aw, T, ax, ay, bX int32
	var bY, bZ, b0, U, V, W, X, b1, b2, G, H, I, u, v, w, b3 int32
	var b4, b5, b6, b7, e, f, g, b8, J, x, y, b9, ca, cb, cc, Y int32
	var cd, ce, Z, cf, cg, K, aa, du, dv, dw, ab, ch, ci, ac, cj, ck int32
	var cl, L int32
	var dx int64
	_, _, _ = cs, dj, dw
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	az = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	dx = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto o
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 7217
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 20997
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, O+99579, b+16)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cl = m.G1
	Fn10885(m, cl+7201, 1699, cl+2805)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 7217
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa + 20997
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aa+99579, b+48)
	a = m.M
	goto c
U:
	K = q + 2
	goto b
V:
	K = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
W:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if cA&8 != 0 {
		goto X
	}
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[138])))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto Y
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, P, aL)
	a = m.M
	h = cD
Z:
	if h != 0 {
		goto aa
	}
	e = c
	f = 0
	g = 1702
a:
	b8 = m.G1
	Fn10885(m, b8+7201, g, b8+2805)
	a = m.M
	J = e
	x = 0
	y = f
p:
	if y == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		L = x
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		L = x
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		L = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = x
	goto e
r:
	aF = (2 - l2) & 3
	if aF == 0 {
		aj = l2
		goto ab
	}
	ah = l2
	ai = b + 72 + l2<<2
	aG = aF
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cv == 0 {
		K = ah
		goto b
	}
	aH = ah + 1
	aI = aG + -1
	if aI != 0 {
		ah = aH
		ai = ai + 4
		aG = aI
		goto ac
	}
	aj = aH
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = aj
	r = b + 72 + aj<<2
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if cw == 0 {
		K = q
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cx != 0 {
		goto ae
	}
	K = q + 1
	goto b
R:
	ct = m.G1
	cu = Fn11038(m, l3, aA, b+80, b+72, l2, N, ct+7217)
	a = m.M
	if cu < 0 {
		goto c
	}
	goto r
n:
	if l2 != 2 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto f
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	co = m.G1
	cp = Fn11038(m, l3, aA, b+80, b+72, l2, N, co+7217)
	a = m.M
	if cp < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto o
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cz == 0 {
		goto V
	}
	aJ = q + 4
	if aJ != 2 {
		q = aJ
		r = r + 16
		goto ad
	}
	goto f
s:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = c
	f = b6
	g = b7
	goto a
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		e = c
		f = v
		g = w
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		e = c
		f = v
		g = w
		goto a
	}
	b5 = u
	b6 = v
	b7 = w
	goto s
h:
	if G == 0 {
		e = c
		f = H
		g = I
		goto a
	}
	u = G
	v = H
	w = I
	goto g
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		G = U
		H = V
		I = X
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		G = U
		H = V
		I = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = U
	H = V
	I = X
	goto h
X:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 1704
	aZ = 0
	a0 = m.Env.PyObject_Size(m, c)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	k = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if k == 0 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[139])))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
	cO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cN, am, cO)
	a = m.M
	if A == 0 {
		goto aj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		l = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	l = A
u:
	a5 = 0
	a6 = Fn11111(m, k, l)
	a = m.M
	if a5 <= a6 {
		goto ak
	}
	a7 = 0
	F = a7
	av = l
	aw = a5
	T = k
	ax = a7
	ay = 1704
al:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if F == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if ax == 0 {
		G = av
		H = aw
		I = ay
		goto h
	}
	U = av
	V = aw
	W = ax
	X = ay
	goto t
Y:
	cE = m.Env.PyObject_GetAttr(m, P, aL)
	a = m.M
	h = cE
	goto Z
aa:
	cF = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[141])))
	cG = m.G5
	if ak == cG {
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	cI = m.G14
	if aN == cI {
		goto w
	}
	if cH&268435456 == 0 {
		goto w
	}
am:
	cJ = m.Env.PyNumber_Remainder(m, ak, h)
	a = m.M
	s = cJ
an:
	if s != 0 {
		goto ao
	}
	aO = 0
	U = aO
	V = aO
	W = h
	X = 1702
	goto t
w:
	cK = m.Env.PyUnicode_Format(m, ak, h)
	a = m.M
	s = cK
	goto an
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	z = Fn10894(m, cM, b+84, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aU = 1702
	if z == 0 {
		e = c
		f = aR
		g = aU
		goto a
	}
	Q = 0
	Fn10935(m, z, Q, Q, Q)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		e = c
		f = Q
		g = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1702
	al = 0
	if aW == al {
		b5 = z
		b6 = al
		b7 = aX
		goto s
	}
	e = c
	f = al
	g = aX
	goto a
z:
	F = bS
	av = 0
	aw = bT
	T = bU
	ax = bV
	ay = bW
	goto al
A:
	au = 0
	bS = au
	bT = au
	bU = k
	bV = au
	bW = 1704
	goto z
aj:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ap
	}
	cP = m.G18
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a3, cQ)
	a = m.M
	if cR == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn10904(m, am)
	a = m.M
	if a4 == 0 {
		goto A
	}
	l = a4
	goto u
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if a6 != 0 {
		goto aq
	}
	p = c
	E = 0
ar:
	dk = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[142])))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bK == 0 {
		goto as
	}
	dm = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, t, bJ, p)
	a = m.M
	bL = dm
at:
	if 0 <= bL {
		goto au
	}
	e = p
	f = E
	g = 1709
	goto a
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[143])))
	R = 0
	d = Fn10881(m, cT, R, R, R, R)
	a = m.M
	if d == 0 {
		e = c
		f = 0
		g = 1705
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
av:
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[139])))
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[140])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, an, cV)
	a = m.M
	if B == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		i = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = be + 1
	i = B
D:
	cZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[144])))
	c0 = m.G5
	if ao == c0 {
		goto ax
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	c2 = m.G14
	if bh == c2 {
		goto E
	}
	if c1&268435456 == 0 {
		goto E
	}
ax:
	c3 = m.Env.PyNumber_Remainder(m, ao, i)
	a = m.M
	n = c3
ay:
	if n != 0 {
		goto az
	}
	ar = i
	as = 0
	at = 1707
F:
	bS = ar
	bT = d
	bU = d
	bV = as
	bW = at
	goto z
G:
	bI = 0
	ar = bI
	as = bI
	at = 1707
	goto F
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aA
	}
	cW = m.G18
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bf, cX)
	a = m.M
	if cY == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bg = Fn10904(m, an)
	a = m.M
	if bg == 0 {
		goto G
	}
	i = bg
	goto D
E:
	c4 = m.Env.PyUnicode_Format(m, ao, i)
	a = m.M
	n = c4
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	o = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146])))
	if o == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bl + 1
aC:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[147])))
	S = m.Env.PyObject_VectorcallMethod(m, c7, b+80, int32(-2147483646), o)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if S != 0 {
		goto aD
	}
	e = c
	f = d
	g = 1706
	goto a
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+56))
	if aq == 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if dd == 0 {
		goto L
	}
	bz = 1708
	bA = m.G5
	D = m.Env.PySlice_New(m, bA, j, bA)
	a = m.M
	if D == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bB = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if bB == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	p = bB
	E = d
	goto ar
aB:
	ar = 0
	as = n
	at = 1706
	goto F
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bu = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[139])))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[140])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if C == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		j = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
	j = C
	goto m
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto Q
	}
	da = m.G18
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bw, db)
	a = m.M
	if dc != 0 {
		goto aF
	}
	e = c
	f = d
	g = 1708
	goto a
Q:
	bx = Fn10904(m, ap)
	a = m.M
	if bx != 0 {
		j = bx
		goto m
	}
	e = c
	f = d
	g = 1708
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
L:
	df = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+58385, b)
	a = m.M
	u = j
	v = d
	w = 1708
	goto g
as:
	dn = m.Env.PyObject_SetAttr(m, t, bJ, p)
	a = m.M
	bL = dn
	goto at
au:
	do = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[148])))
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bN == 0 {
		goto aG
	}
	dq = m.G9
	dr = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, t, bM, dq)
	a = m.M
	bO = dr
aH:
	if 0 <= bO {
		goto aI
	}
	e = p
	f = E
	g = 1710
	goto a
aG:
	ds = m.G9
	dt = m.Env.PyObject_SetAttr(m, t, bM, ds)
	a = m.M
	bO = dt
	goto aH
aI:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		J = p
		x = bP
		y = E
		goto p
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	J = p
	x = bR
	y = E
	goto p
}
func Fn11419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bV, b, bW, T, U, ae, V, bX, bY, o, E, bZ, b0, b1, F int32
	var af, h, ag, ah, b2, b3, i, ai, aj, W, b4, ak, al, p, b5, am int32
	var an, G, b6, b7, b8, ao, ap, aq, d, b9, ar, as, q, at, au, av int32
	var H, ca, aw, r, cb, I, X, ax, ay, az, aA, B, w, aB, aC, aD int32
	var c, aE, aF, aG, aH, aI, aJ, aK, C, cc, Y, s, cd, aL, Z, aM int32
	var aa, aN, ce, J, e, f, aO, aP, cf, cg, K, aQ, aR, aS, aT, L int32
	var aU, aV, aW, aX, aY, aZ, a0, ch, a1, ci, a2, cj, a3, j, x, y int32
	var z, ck, a4, cl, cm, cn, a5, co, cp, cq, cr, g, a6, a7, a8, a9 int32
	var cs, ct, cu, cv, cw, ab, ba, bb, cx, N, t, bc, O, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, P, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, cy, cz, bC, cA, cB, cC, cD, A, bD int32
	var bE, bF, bG, cE, cF, bH, bI, cG, cH, u, k, Q, bJ, bK, R, bL int32
	var bM, bN, bO, bP, ac, l, n, bQ, bR, v, S, bS, bT, bU, D int32
	var cI int64
	_, _ = b1, b8
	ad = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bW = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == ad {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 18604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 100125
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, G+99579, b)
	a = m.M
a:
	bU = m.G1
	Fn11290(m, bU+18585, 385, bU+2615)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		D = v
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		D = v
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		D = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = v
	goto e
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		v = n
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		v = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = n
	goto f
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	bP = m.G1
	Fn11290(m, bP+18585, 386, bP+2615)
	a = m.M
	ac = 0
	if u == ac {
		v = ac
		goto f
	}
	l = u
	n = ac
	goto b
d:
	u = 0
	k = W
	goto c
R:
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetObject(m, cH, al)
	a = m.M
	goto d
j:
	b9 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[150])))
	q = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if q == 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aw = at
	r = q
V:
	cb = m.G23
	if aw == cb {
		goto W
	}
	B = r
	w = 0
	aB = b + 60
	aC = -2147483648
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	c = Fn11284(m, B, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if w == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if c == aI {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = cc
Y:
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	if s == 0 {
		goto Z
	}
	cd = m.G5
	if s != cd {
		goto aa
	}
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aL != 0 {
		Y = aL
		goto Y
	}
	Z = 0
	J = Z
	e = Z
	f = Z
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ac:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if K == aS {
		goto ad
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	if L == aU {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ch = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[152])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	if a2 != 0 {
		goto ae
	}
	cj = m.Env.PyObject_Call(m, d, a1, int32(0))
	a = m.M
	A = cj
E:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A != 0 {
		goto af
	}
	u = c
	k = 0
	goto c
ag:
	aq = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, p, i, ak)
	a = m.M
	if aq == 0 {
		goto d
	}
	d = aq
	goto j
ah:
	if o == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
ai:
	ah = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto G
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if i == W {
		goto d
	}
	b4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[155])))
	p = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if p == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if am != 0 {
		goto ag
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		d = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	d = p
	goto j
z:
	if l2 != 1 {
		goto Q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	h = F
	goto p
A:
	V = 0
	bX = m.G1
	bY = Fn11373(m, l3, l1+l2<<2, b+56, V, b+52, l2, T, bX+18604, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < V {
		goto ah
	}
	if l2 != 0 {
		h = o
		goto p
	}
	if o != 0 {
		h = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 18604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+99579, b+32)
	a = m.M
	goto a
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ae {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ae + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto A
l:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
S:
	cE = m.G4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetObject(m, cF, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto l
T:
	H = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, q, i, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	if H == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = ca
	r = H
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
al:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto H
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	B = I
	w = X
	aB = b + 56
	aC = 1
	goto X
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aM + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
ao:
	ce = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	J = s
	e = aa
	f = ce
	goto ab
ae:
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+10430)
	a = m.M
	if cz != 0 {
		goto I
	}
	bC = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bC != 0 {
		A = bC
		goto E
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto I
	}
	cB = m.G1
	cC = m.G19
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+41256)
	a = m.M
I:
	A = 0
	goto E
ad:
	a3 = m.G1
	Fn11290(m, a3+18585, 387, a3+2615)
	a = m.M
	Fn11385(m, C, b+68, b+76, b+72)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		t = j
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+64))
	if a4 != 0 {
		goto ap
	}
	cl = m.Env.PyObject_Call(m, d, z, int32(0))
	a = m.M
	g = cl
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if g == 0 {
		t = j
		goto q
	}
	cs = m.G9
	if g == cs {
		goto M
	}
	ct = m.G10
	if g == ct {
		goto M
	}
	cu = m.G5
	if g != cu {
		goto aq
	}
M:
	cv = m.G9
	ab = base.B2i32(g == cv)
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if ab < 0 {
		t = j
		goto q
	}
	if ab != 0 {
		goto as
	}
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11313(m, cx, j, x, y)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	t = N
q:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = J
	if O == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		u = c
		k = t
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		u = c
		k = t
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		u = c
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	k = t
	goto c
as:
	if j == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	if x == bl {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	if y == bo {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(C)+92))
	P = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = J
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if P == bs {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		l = c
		n = bz
		goto b
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	l = c
	n = bB
	goto b
ap:
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+10430)
	a = m.M
	if cn != 0 {
		goto O
	}
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		g = a5
		goto J
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		goto O
	}
	cp = m.G1
	cq = m.G19
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+41256)
	a = m.M
O:
	g = 0
	goto J
aq:
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ab = cw
	goto ar
af:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		l = c
		n = K
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		l = c
		n = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = c
	n = K
	goto b
}
