//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p95"
	"unsafe"
)

func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, c, ap, cs, Q, aq, aa, ar, ab, as, ct, cu, ac, at, ad, au int32
	var R, cv, cw, cx, cy, cz, av, ae, af, aw, cA, ax, ay, ag, t, u int32
	var cB, cC, cD, cE, az, b, aA, f, cF, cG, cH, cI, aB, aC, aD, aE int32
	var cJ, aF, cK, aG, cL, cM, q, aH, cN, ah, cO, E, aI, aJ, cP, cQ int32
	var cR, aK, v, aL, aM, aN, aO, cS, cT, aP, cU, aQ, cV, aR, cW, cX int32
	var w, cY, cZ, S, aS, aT, aU, aV, aW, aX, n, aY, c0, ai, c1, F int32
	var aZ, a0, c2, c3, c4, a1, k, c5, a2, c6, a3, c7, c8, h, a4, a5 int32
	var a6, c9, da, a7, a8, aj, a9, ba, bb, db, dc, bc, dd, bd, de, df int32
	var r, be, dg, ak, dh, G, bf, bg, di, dj, dk, bh, x, bi, bj, bk int32
	var bl, dl, dm, bm, bn, dn, bo, do, bp, dp, dq, y, dr, ds, T, bq int32
	var br, bs, bt, bu, bv, g, bw, bx, dt, du, s, by, bz, bA, bB, bC int32
	var dv, al, dw, H, bD, bE, dx, dy, dz, bF, bG, dA, bH, dB, bI, dC int32
	var dD, z, dE, dF, j, bJ, bK, bL, bM, bN, bO, bP, dG, dH, U, bQ int32
	var am, bR, bS, bT, bU, bV, o, bW, bX, l, dI, bY, dJ, bZ, dK, dL int32
	var i, b0, b1, b2, dM, dN, b3, b4, an, b5, b6, b7, A, B, C, b8 int32
	var b9, I, J, K, ca, cb, cc, cd, ce, d, e, cf, cg, ao, dO, D int32
	var L, N, ch, p, V, ci, cj, W, ck, cl, O, X, dP, dQ, dR, Y int32
	var cm, cn, Z, co, cp, cq, P int32
	var dS int64
	_, _ = cx, dR
	cr = m.G0
	c = cr - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ap = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cs
	dS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dS
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto t
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto u
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 73661
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 29282
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+107279, c)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Z == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cq = m.G1
	Fn1541(m, cq+73610, 413, cq+1088)
	a = m.M
	P = 0
e:
	m.G0 = c + 80
	return P
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Y == 0 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 73661
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 29282
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, X+107279, c+32)
	a = m.M
	goto c
U:
	O = t + 2
	goto b
V:
	O = t + 3
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
W:
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cF = m.G26
	if b == cF {
		goto v
	}
	cG = m.G14
	if b == cG {
		goto v
	}
	cH = m.G5
	if b != cH {
		goto X
	}
v:
	cI = m.G26
	aC = base.B2i32(b == cI)
Y:
	if aC != 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	p = b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		P = p
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		P = p
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = p
	goto e
w:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto ab
	}
	ae = l2
	af = c + 72 + l2<<2
	aw = av
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if cA == 0 {
		O = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ac
	}
	ag = ax
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = c + 72 + ag<<2
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if cB == 0 {
		O = t
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cC != 0 {
		goto ae
	}
	O = t + 1
	goto b
R:
	cy = m.G1
	cz = Fn1588(m, l3, aq, c+56, c+72, l2, Q, cy+73661)
	a = m.M
	if cz < 0 {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	goto f
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	ct = m.G1
	cu = Fn1588(m, l3, aq, c+56, c+72, l2, Q, ct+73661)
	a = m.M
	if cu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto u
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cD == 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cE == 0 {
		goto V
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto ad
	}
	goto f
h:
	if 1073741823 < N {
		p = D
		goto g
	}
	ch = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = D
	goto g
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	D = cg
	L = ao
	N = dO
	goto h
a:
	cf = m.G1
	Fn1541(m, cf+73610, d, cf+1088)
	a = m.M
	cg = 0
	ao = e
	goto x
X:
	aB = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Y
	}
	d = 422
	e = b
	goto a
Z:
	cJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aG == 0 {
		goto aj
	}
	cL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	q = cL
ak:
	if q != 0 {
		goto al
	}
	d = 424
	e = b
	goto a
aa:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	D = b
	L = b
	N = aE
	goto h
aj:
	cM = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	q = cM
	goto ak
al:
	aH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ah, cO)
	a = m.M
	if E == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		v = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	v = E
y:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if q != v {
		goto an
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&16 != 0 {
		goto ao
	}
	n = b
l:
	aY = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ai, c1)
	a = m.M
	if F == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		k = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
	k = F
B:
	c5 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[6])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a3 == 0 {
		goto aq
	}
	c7 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	h = c7
ar:
	if h != 0 {
		goto as
	}
	I = k
	J = 427
	K = n
C:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		d = J
		e = K
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		d = J
		e = K
		goto a
	}
	cc = I
	cd = J
	ce = K
at:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	d = cd
	e = ce
	goto a
am:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto au
	}
	cP = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aJ, cQ)
	a = m.M
	if cR == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aK = Fn1543(m, ah)
	a = m.M
	if aK != 0 {
		v = aK
		goto y
	}
av:
	I = q
	J = 424
	K = b
	goto C
m:
	d = 427
	e = n
	goto a
an:
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[2])))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bd == 0 {
		goto aw
	}
	de = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, f, bc)
	a = m.M
	r = de
ax:
	if r != 0 {
		goto ay
	}
	d = 428
	e = b
	goto a
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
az:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[7])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto aA
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, aQ)
	a = m.M
	w = cW
aB:
	if w != 0 {
		goto aC
	}
	I = b
	J = 426
	K = b
	goto C
aA:
	cX = m.Env.PyObject_GetAttr(m, f, aQ)
	a = m.M
	w = cX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	S = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if S == 0 {
		d = 426
		e = b
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		n = S
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		n = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = S
	goto l
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a0, c3)
	a = m.M
	if c4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a1 = Fn1543(m, ai)
	a = m.M
	if a1 == 0 {
		goto m
	}
	k = a1
	goto B
aq:
	c8 = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	h = c8
	goto ar
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a7 = m.Env.PyObject_VectorcallMethod(m, da, c+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	aj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		ba = aj
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9
aF:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if a7 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	D = a7
	L = n
	N = db
	goto h
aw:
	df = m.Env.PyObject_GetAttr(m, f, bc)
	a = m.M
	r = df
	goto ax
ay:
	be = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ak, dh)
	a = m.M
	if G == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		x = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	x = G
G:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	bm = dm & 268435456
	if r != x {
		goto aH
	}
	if bm != 0 {
		goto aI
	}
	g = b
o:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
aJ:
	bx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, du, c+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if s != 0 {
		goto aK
	}
	d = 437
	e = g
	goto a
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		d = B
		e = C
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		d = B
		e = C
		goto a
	}
	cc = A
	cd = B
	ce = C
	goto at
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aL
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bg, dj)
	a = m.M
	if dk == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bh = Fn1543(m, ak)
	a = m.M
	if bh != 0 {
		x = bh
		goto G
	}
aM:
	A = r
	B = 428
	C = b
	goto i
p:
	dI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[13])))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bZ == 0 {
		goto aN
	}
	dK = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, l, bY)
	a = m.M
	i = dK
aO:
	if i != 0 {
		goto aP
	}
	A = l
	B = 438
	C = s
	goto i
aH:
	if bm != 0 {
		goto aQ
	}
	o = b
q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		p = o
		goto g
	}
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	D = o
	L = o
	N = bX
	goto h
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aR:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[7])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aS
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, f, bo)
	a = m.M
	y = dp
aT:
	if y != 0 {
		goto aU
	}
	A = b
	B = 436
	C = b
	goto i
aS:
	dq = m.Env.PyObject_GetAttr(m, f, bo)
	a = m.M
	y = dq
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	T = m.Env.PyObject_VectorcallMethod(m, ds, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if T == 0 {
		d = 436
		e = b
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		g = T
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		g = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = T
	goto o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3])))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[5])))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, al, dw)
	a = m.M
	if H == 0 {
		goto aV
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		l = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	l = H
	goto p
aV:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bE, dy)
	a = m.M
	if dz != 0 {
		goto aW
	}
	d = 438
	e = s
	goto a
N:
	bF = Fn1543(m, al)
	a = m.M
	if bF != 0 {
		l = bF
		goto p
	}
	d = 438
	e = s
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
aX:
	dA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[7])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bI == 0 {
		goto aY
	}
	dC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, f, bH)
	a = m.M
	z = dC
aZ:
	if z != 0 {
		goto a0
	}
	A = b
	B = 441
	C = b
	goto i
aY:
	dD = m.Env.PyObject_GetAttr(m, f, bH)
	a = m.M
	z = dD
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	j = m.Env.PyObject_VectorcallMethod(m, dF, c+56, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bN = 441
	if j == 0 {
		d = bN
		e = b
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
a1:
	bP = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	U = m.Env.PyObject_VectorcallMethod(m, dH, c+56, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto r
	}
	am = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		bS = am
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR
a2:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if U == 0 {
		d = bN
		e = b
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		o = U
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		o = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = U
	goto q
aN:
	dL = m.Env.PyObject_GetAttr(m, l, bY)
	a = m.M
	i = dL
	goto aO
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b3 = m.Env.PyObject_VectorcallMethod(m, dN, c+56, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto s
	}
	an = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		b6 = an
		goto a4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5
a4:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if b3 != 0 {
		cg = b3
		ao = s
		goto x
	}
	d = 438
	e = s
	goto a
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, c2, b, c3, aq, ar, aN, c4, c5, v, ac, c6, c7, c8, ad, aO int32
	var c, aP, aQ, c9, da, aR, h, aS, aT, ae, db, dc, dd, aU, aV, de int32
	var L, df, dg, as, dh, di, dj, aW, q, dk, dl, dm, dn, do, at, aX int32
	var aY, aZ, dp, N, a0, a1, au, dq, dr, a2, ds, a3, dt, a4, du, dv int32
	var i, dw, a5, dx, a6, av, dy, dz, aw, a7, dA, dB, dC, dD, a8, a9 int32
	var af, ba, bb, bc, bd, be, bf, dE, dF, ax, d, bg, bh, O, ag, dG int32
	var dH, dI, dJ, dK, bi, bj, bk, ay, bl, ah, bm, dL, az, dM, P, bn int32
	var bo, dN, dO, dP, bp, r, dQ, dR, aA, aB, bq, br, bs, bt, bu, B int32
	var Q, bv, bw, ai, bx, by, bz, bA, bB, bC, dS, f, bD, aC, w, bE int32
	var C, bF, e, bG, bH, dT, dU, bI, dV, dW, dX, dY, bJ, bK, bL, bM int32
	var bN, R, S, dZ, d0, j, bO, bP, bQ, bR, T, bS, d1, d2, bT, bU int32
	var bV, aj, d3, bW, d4, ak, al, aD, am, bX, an, g, U, l, k, d5 int32
	var d6, bY, d7, aE, bZ, aF, b0, aG, b1, aH, b2, b3, d8, d9, ea, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, V, u, cc, cd, eb, ec, ce, ed, aI int32
	var ee, W, cf, cg, ef, eg, eh, ch, s, ei, ej, aJ, aK, ci, cj, ck int32
	var cl, X, D, cm, cn, co, ao, cp, cq, cr, cs, ct, cu, cv, cw, E int32
	var F, G, cx, cy, Y, Z, aa, aL, cz, cA, cB, cC, cD, cE, cF, x int32
	var y, n, z, t, A, o, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, H, I, J, K, cT, cU, cV, cW, cX, cY, ap, cZ int32
	var c0, c1, ab int32
	var ek int64
	_, _, _ = c8, dd, dY
	aM = 0
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	c3 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	if l3 == aM {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 14719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 107899
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ae+107279, b+16)
	a = m.M
b:
	c1 = m.G1
	Fn3552(m, c1+14700, 417, c1+3459)
	a = m.M
	ab = 0
f:
	m.G0 = b + 96
	return ab
l:
	if K == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if J == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		ab = I
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		ab = I
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		ab = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = I
	goto f
C:
	cS = m.G1
	Fn3552(m, cS+14700, cQ, cS+3459)
	a = m.M
	H = cO
	I = 0
	J = cP
	K = cR
	goto l
a:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cO = y
	cP = z
	cQ = A
	cR = x
	goto C
E:
	cF = 0
	x = cz
	y = cA
	n = cF
	z = cB
	t = cC
	A = cD
	o = cF
	p = cE
	goto a
d:
	aL = 0
	cz = Y
	cA = aL
	cB = aL
	cC = Z
	cD = aa
	cE = aL
	goto E
F:
	Y = 0
	Z = cx
	aa = cy
	goto d
c:
	cO = E
	cP = F
	cQ = G
	cR = 0
	goto C
ag:
	de = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[16])))
	df = m.G5
	if L != df {
		goto ah
	}
	dg = m.G5
	if h != dg {
		goto g
	}
	N = 1
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if N == 0 {
		goto e
	}
	au = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[17])))
	a2 = m.Env.PySequence_Contains(m, c, dr)
	a = m.M
	if au <= a2 {
		goto ai
	}
	E = 0
	F = au
	G = 422
	goto c
aj:
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ak:
	aQ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aR = 0
	h = m.Env.PyObject_VectorcallMethod(m, da, b+80, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if h != 0 {
		goto ag
	}
	E = 0
	F = aR
	G = 421
	goto c
A:
	if l2 != 1 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	c = ad
	goto s
B:
	c4 = m.G1
	c5 = Fn3650(m, l3, l1+l2<<2, b+80, b+76, l2, aq, c4+14719)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 < 0 {
		goto aj
	}
	if l2 != 0 {
		c = v
		goto s
	}
	if v != 0 {
		c = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 14719
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 107899
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ac+107279, b+48)
	a = m.M
	goto b
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
an:
	dp = m.Env.PyUnicode_Equal(m, h, L)
	a = m.M
	N = base.B2i32(dp != 0)
	goto h
g:
	aW = 421
	q = m.Env.PyObject_RichCompare(m, h, L, int32(2))
	a = m.M
	if q == 0 {
		cx = h
		cy = aW
		goto F
	}
	dk = m.G26
	if q == dk {
		goto I
	}
	dl = m.G14
	if q == dl {
		goto I
	}
	dm = m.G5
	if q != dm {
		goto ao
	}
I:
	dn = m.G26
	at = base.B2i32(q == dn)
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aZ = 0
	if aZ <= at {
		N = at
		goto h
	}
	Y = aZ
	Z = h
	aa = aW
	goto d
ah:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G25
	if as == dh {
		goto g
	}
	di = m.G27
	if as != di {
		goto aq
	}
	if h != L {
		goto g
	}
	N = 1
	goto h
aq:
	dj = m.G33
	if as != dj {
		goto g
	}
	if h != L {
		goto an
	}
	N = 1
	goto h
ao:
	do = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = do
	goto ap
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	bf = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ax = 0
	d = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483646), ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d != 0 {
		goto as
	}
	E = ax
	F = 0
	G = 425
	goto c
ai:
	if a2 != 0 {
		goto e
	}
	ds = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if a4 == 0 {
		goto at
	}
	du = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	i = du
au:
	if i != 0 {
		goto av
	}
	E = 0
	F = au
	G = 424
	goto c
at:
	dv = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	i = dv
	goto au
av:
	dw = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if a6 == 0 {
		goto aw
	}
	av = 424
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+14230)
	a = m.M
	if dz != 0 {
		cx = i
		cy = av
		goto F
	}
	aw = 0
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, a5, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		af = a7
		goto L
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		Y = aw
		Z = i
		aa = av
		goto d
	}
	dB = m.G1
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+53532)
	a = m.M
	Y = aw
	Z = i
	aa = av
	goto d
L:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aw:
	a8 = 0
	a9 = m.Env.PyObject_Call(m, i, a5, a8)
	a = m.M
	if a9 != 0 {
		af = a9
		goto L
	}
	Y = a8
	Z = i
	aa = 424
	goto d
as:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	ag = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if O == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 2
	if 1073741821 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	bk = ag
	ay = dH
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		ah = ay
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ay
u:
	if ah&536870912 == 0 {
		goto i
	}
	bm = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[23])))
	az = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[24])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if P == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		r = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	r = P
N:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = m.G32
	if dQ == dR {
		goto aA
	}
	bu = b + 84
	B = 0
	Q = r
	bv = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bw = 0
	ai = Fn3548(m, Q, bu, bv, bw)
	a = m.M
	if B == bw {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if ai != 0 {
		goto aC
	}
	E = 0
	F = d
	G = 426
	goto c
ax:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		ah = bi
		goto u
	}
	bk = bj
	ay = bi
	goto ay
t:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+84))
	ah = dJ
	goto u
P:
	E = ax
	F = d
	G = 426
	goto c
i:
	dS = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[25])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
aD:
	aC = 0
	w = aC
	bE = aC
	C = aC
	bF = 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(f+16+bE<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dT = m.G33
	if bH == dT {
		goto Q
	}
	dU = m.G5
	if e == dU {
		goto Q
	}
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, bI+29047, b)
	a = m.M
	bJ = 0
	x = C
	y = w
	n = bJ
	z = d
	t = f
	A = 427
	o = e
	p = bJ
	goto a
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aG
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bo, dO)
	a = m.M
	if dP == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bp = Fn3555(m, az)
	a = m.M
	if bp == 0 {
		goto P
	}
	r = bp
	goto N
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aI:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	bu = b + 80
	B = aB
	Q = aA
	bv = 2
	goto aB
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto i
S:
	x = e
	y = u
	n = g
	z = d
	t = f
	A = cv
	o = 0
	p = cw
	goto a
aJ:
	cv = 430
	cw = T
	goto S
Q:
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aK:
	bN = 0
	R = 428
	S = m.Env.PyList_New(m, bN)
	a = m.M
	if S == 0 {
		x = e
		y = w
		n = bN
		z = d
		t = f
		A = R
		o = 0
		p = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	T = 0
	if j == 0 {
		cz = e
		cA = w
		cB = d
		cC = f
		cD = R
		cE = T
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = m.G11
	if bS == d1 {
		goto aL
	}
	d2 = m.G13
	if bS != d2 {
		goto aM
	}
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= 1073741823 {
		goto aN
	}
	an = 0
	g = j
	U = 0
x:
	l = an
	k = w
j:
	if U != 0 {
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != d6 {
		goto aP
	}
	if bY <= l {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d7+l<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ < 1073741824 {
		aG = aE
		b1 = bZ
		goto V
	}
	aH = aE
W:
	V = l + 1
	u = aH
aQ:
	if k == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		l = V
		k = u
		goto j
	}
	ce = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23])))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[24])))
	ee = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aI, ee)
	a = m.M
	if W == 0 {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		s = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cf + 1
	s = W
X:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G32
	if ei == ej {
		goto aS
	}
	X = s
	D = 0
	cm = -2147483647
	cn = b + 84
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	co = 0
	ao = Fn3548(m, X, cn, cm, co)
	a = m.M
	if D == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if ao != 0 {
		goto aU
	}
	cv = 430
	cw = 0
	goto S
Z:
	if 1073741823 < aD {
		an = ak
		g = al
		U = am
		goto x
	}
	bX = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		an = ak
		g = al
		U = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	an = ak
	g = al
	U = am
	goto x
aM:
	aj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aj != 0 {
		goto aV
	}
	x = e
	y = w
	n = 0
	z = d
	t = f
	A = R
	o = j
	p = T
	goto a
aN:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	bV = 0
	ak = bV
	al = j
	aD = bU
	am = bV
	goto Z
aV:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	if bW == 0 {
		x = e
		y = w
		n = aj
		z = d
		t = f
		A = R
		o = j
		p = T
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = -1
	al = aj
	aD = d4
	am = bW
	goto Z
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b6 = 1
	if bF&b6 != 0 {
		w = k
		bE = b6
		C = e
		bF = 0
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		H = k
		I = b9
		J = d
		K = e
		goto l
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	H = k
	I = cb
	J = d
	K = e
	goto l
aO:
	b2 = m.T0[U].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b2 != 0 {
		V = l
		u = b2
		goto aQ
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto k
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = Fn3576(m, b3, d9)
	a = m.M
	if ea != 0 {
		goto aW
	}
	x = e
	y = k
	n = g
	z = d
	t = f
	A = R
	o = 0
	p = T
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
	aH = aG
	goto W
aP:
	if bY <= l {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		aH = aF
		goto W
	}
	aG = aF
	b1 = b0
	goto V
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	goto aJ
aR:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	ef = m.G20
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cg, eg)
	a = m.M
	if eh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ch = Fn3555(m, aI)
	a = m.M
	if ch == 0 {
		goto ac
	}
	s = ch
	goto X
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	X = aJ
	D = aK
	cm = 2
	cn = b + 80
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ct {
		l = V
		k = u
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	if cu != 0 {
		l = V
		k = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	l = V
	k = u
	goto j
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, c6, b, c7, ar, as, aR, c8, c9, w, aa, da, db, dc, ab, aS int32
	var k, dd, aT, de, aU, df, ac, dg, dh, di, aV, aW, dj, l, aX, dk int32
	var aY, dl, aZ, dm, dn, e, at, a0, a1, a2, do, a3, dp, a4, dq, dr int32
	var c, a5, ds, au, dt, I, a6, a7, du, dv, dw, a8, n, dx, a9, dy int32
	var ba, dz, dA, f, av, bb, bc, bd, dB, aw, dC, J, be, bf, dD, dE int32
	var dF, bg, o, dG, bh, dH, bi, dI, dJ, g, bj, bk, bl, dK, ax, dL int32
	var K, bm, bn, dM, dN, dO, bo, p, dP, bp, dQ, bq, dR, dS, q, br int32
	var bs, dT, dU, dV, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, dW, ay, dX, L, bK, bL, dY, dZ, d0, bM, r int32
	var d1, d2, az, aA, bN, bO, bP, bQ, bR, D, N, bS, bT, ad, bU, bV int32
	var bW, bX, bY, bZ, d, b0, d3, aB, d4, O, b1, b2, d5, d6, d7, b3 int32
	var h, b4, d8, aC, d9, P, b5, b6, ea, eb, ec, b7, E, ed, ee, aD int32
	var aE, b8, b9, ca, cb, Q, cc, F, cd, ce, i, cf, cg, ch, ci, cj int32
	var ck, ae, ef, eg, eh, ei, cl, cm, cn, co, cp, cq, ej, aF, ek, R int32
	var cr, cs, el, em, en, ct, s, eo, ep, aG, aH, cu, cv, cw, cx, S int32
	var cy, G, cz, cA, j, cB, cC, cD, cE, eq, er, es, et, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, t, u, cS, af, ag, H int32
	var ah, ai, cT, cU, aI, aJ, aK, aL, aM, x, y, z, A, B, cV, cW int32
	var T, U, V, W, aj, ak, al, am, cX, cY, X, an, C, cZ, c0, c1 int32
	var aN, Y, ao, eu, aO, aP, ap, c2, v, aq, c3, c4, c5, Z int32
	var ev int64
	_, _ = dc, di
	aQ = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	c7 = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == aQ {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto b
	}
	if ar == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 54065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 107899
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ac+107279, b)
	a = m.M
b:
	c5 = m.G1
	Fn4659(m, c5+54038, 218, c5+1823)
	a = m.M
	Z = 0
d:
	m.G0 = b + 80
	return Z
s:
	if l != 0 {
		goto aj
	}
	aX = m.G1
	Fn4659(m, aX+54038, 219, aX+1823)
	a = m.M
	v = 0
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		Z = v
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		Z = v
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		Z = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Z = v
	goto d
ak:
	dj = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	l = dj
	goto s
al:
	if w == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
g:
	dd = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[27])))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aU == 0 {
		goto ak
	}
	df = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	l = df
	goto s
q:
	if l2 != 1 {
		goto ai
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	k = ab
	goto g
r:
	c8 = m.G1
	c9 = Fn4926(m, l3, l1+l2<<2, b+64, b+60, l2, ar, c8+54065)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c9 < 0 {
		goto al
	}
	if l2 != 0 {
		k = w
		goto g
	}
	if w != 0 {
		k = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 54065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107899
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, aa+107279, b+32)
	a = m.M
	goto b
ah:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto r
aj:
	dk = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[28])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if aZ == 0 {
		goto ao
	}
	dm = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l, aY)
	a = m.M
	e = dm
ap:
	at = 0
	if e != 0 {
		goto aq
	}
	a0 = 0
	af = a0
	ag = a0
	H = l
	ah = at
	ai = 219
h:
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		goto t
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	aI = af
	aJ = ag
	aK = e
	aL = ai
	aM = ah
ar:
	if aJ == 0 {
		T = aI
		U = aK
		V = aL
		W = aM
		goto i
	}
	x = aI
	y = aJ
	z = aK
	A = aL
	B = aM
e:
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		T = x
		U = z
		V = A
		W = B
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		T = x
		U = z
		V = A
		W = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	T = x
	U = z
	V = A
	W = B
i:
	if T == 0 {
		X = U
		an = V
		C = W
		goto j
	}
	aj = T
	ak = U
	al = V
	am = W
as:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		X = ak
		an = al
		C = am
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		X = ak
		an = al
		C = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	X = ak
	an = al
	C = am
j:
	if C == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	c1 = m.G1
	Fn4659(m, c1+54038, an, c1+1823)
	a = m.M
	aN = 0
	if X == aN {
		v = aN
		goto c
	}
	Y = X
	ao = aN
l:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	aO = eu
	aP = Y
	ap = ao
at:
	if 1073741823 < aO {
		v = ap
		goto c
	}
	c2 = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c2
	if c2 != 0 {
		v = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	v = ap
	goto c
ao:
	dn = m.Env.PyObject_GetAttr(m, l, aY)
	a = m.M
	e = dn
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	do = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[27])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if a4 == 0 {
		goto au
	}
	dq = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	c = dq
av:
	if c != 0 {
		goto aw
	}
	t = 220
	u = e
a:
	cS = m.G1
	Fn4659(m, cS+54038, t, cS+1823)
	a = m.M
	Y = u
	ao = 0
	goto l
au:
	dr = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	c = dr
	goto av
aw:
	a5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	dt = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ds, au, dt)
	a = m.M
	if I == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		n = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a6 + 1
	n = I
v:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if ba == 0 {
		goto ay
	}
	dz = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, a9)
	a = m.M
	f = dz
az:
	av = 220
	if f != 0 {
		goto aA
	}
	af = 0
	ag = c
	H = n
	ah = at
	ai = av
	goto h
w:
	cR = 0
	x = cR
	y = c
	z = e
	A = 220
	B = cR
	goto e
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aB
	}
	du = m.G20
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, a7, dv)
	a = m.M
	if dw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a8 = Fn4666(m, au)
	a = m.M
	if a8 == 0 {
		goto w
	}
	n = a8
	goto v
ay:
	dA = m.Env.PyObject_GetAttr(m, n, a9)
	a = m.M
	f = dA
	goto az
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[29])))
	aw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[30])))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aw, dC)
	a = m.M
	if J == 0 {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		o = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	o = J
y:
	dG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[32])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bi == 0 {
		goto aD
	}
	dI = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, o, bh)
	a = m.M
	g = dI
aE:
	if g == 0 {
		af = f
		ag = c
		H = o
		ah = at
		ai = av
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bl = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[29])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ax, dL)
	a = m.M
	if K == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		p = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bm + 1
	p = K
A:
	dP = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[33])))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bq == 0 {
		goto aG
	}
	dR = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, bp)
	a = m.M
	q = dR
aH:
	if q != 0 {
		goto aI
	}
	af = f
	ag = c
	H = p
	ah = g
	ai = av
	goto h
B:
	x = f
	y = c
	z = e
	A = 220
	B = 0
	goto e
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	dD = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bf, dE)
	a = m.M
	if dF == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn4666(m, aw)
	a = m.M
	if bg == 0 {
		goto B
	}
	o = bg
	goto y
aD:
	dJ = m.Env.PyObject_GetAttr(m, o, bh)
	a = m.M
	g = dJ
	goto aE
aF:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto C
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bn, dN)
	a = m.M
	if dO != 0 {
		goto aK
	}
	x = f
	y = c
	z = e
	A = 220
	B = g
	goto e
C:
	bo = Fn4666(m, ax)
	a = m.M
	if bo != 0 {
		p = bo
		goto A
	}
	x = f
	y = c
	z = e
	A = 220
	B = g
	goto e
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aG:
	dS = m.Env.PyObject_GetAttr(m, p, bp)
	a = m.M
	q = dS
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	dT = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	if dT != 0 {
		goto E
	}
	dU = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if dU != 0 {
		goto E
	}
	dV = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if dV != 0 {
		goto f
	}
	d = e
m:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[29])))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aB, d4)
	a = m.M
	if O == 0 {
		goto aL
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		h = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	h = O
J:
	b4 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aC, d9)
	a = m.M
	if P == 0 {
		goto aM
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		E = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b5 + 1
	E = P
K:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = m.G32
	if ed == ee {
		goto aN
	}
	Q = h
	cc = b + 68
	F = 0
	cd = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	ce = 0
	i = Fn4655(m, Q, cc, cd, ce)
	a = m.M
	if F == ce {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	ae = 222
	if i != 0 {
		goto aP
	}
	t = ae
	u = d
	goto a
f:
	bJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[29])))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ay, dX)
	a = m.M
	if L == 0 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		r = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
	r = L
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aR
	}
	bR = b + 68
	D = 0
	N = r
	bS = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bT = 0
	ad = Fn4655(m, N, bR, bS, bT)
	a = m.M
	if D == bT {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if ad != 0 {
		goto aT
	}
	t = 221
	u = e
	goto a
E:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aQ:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto S
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bL, dZ)
	a = m.M
	if d0 != 0 {
		goto aU
	}
	t = 221
	u = e
	goto a
S:
	bM = Fn4666(m, ay)
	a = m.M
	if bM != 0 {
		r = bM
		goto N
	}
	t = 221
	u = e
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aR:
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bO + 1
aW:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bR = b + 64
	D = aA
	N = az
	bS = 2
	goto aS
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		d = ad
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		d = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = ad
	goto m
U:
	t = 222
	u = d
	goto a
aL:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn4666(m, aB)
	a = m.M
	if b3 == 0 {
		goto U
	}
	h = b3
	goto J
V:
	aj = h
	ak = d
	al = 222
	am = 0
	goto as
aM:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aY
	}
	ea = m.G20
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b6, eb)
	a = m.M
	if ec == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b7 = Fn4666(m, aC)
	a = m.M
	if b7 == 0 {
		goto V
	}
	E = b7
	goto K
aN:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b9 + 1
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	Q = aD
	cc = b + 64
	F = aE
	cd = 3
	goto aO
aP:
	ef = m.G26
	if i == ef {
		goto X
	}
	eg = m.G14
	if i == eg {
		goto X
	}
	eh = m.G5
	if i != eh {
		goto a1
	}
X:
	ei = m.G26
	cn = base.B2i32(i == ei)
a2:
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if cn == 0 {
		goto Z
	}
	cq = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[29])))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
	ek = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aF, ek)
	a = m.M
	if R == 0 {
		goto a3
	}
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		s = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
	s = R
aa:
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = m.G32
	if eo == ep {
		goto a4
	}
	S = s
	cy = b + 68
	G = 0
	cz = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cA = 0
	j = Fn4655(m, S, cy, cz, cA)
	a = m.M
	if G == cA {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if j != 0 {
		goto a6
	}
	t = ae
	u = d
	goto a
Z:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP <= 1073741823 {
		goto a7
	}
	Y = d
	ao = cO
	goto l
ac:
	aI = cM
	aJ = cN
	aK = d
	aL = 222
	aM = 0
	goto ar
a1:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cm < cl {
		cM = cl
		cN = i
		goto ac
	}
	cn = cm
	goto a2
a3:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ad
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cs, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	t = ae
	u = d
	goto a
ad:
	ct = Fn4666(m, aF)
	a = m.M
	if ct != 0 {
		s = ct
		goto aa
	}
	t = ae
	u = d
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a4:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cv + 1
ba:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	S = aG
	cy = b + 64
	G = aH
	cz = 2
	goto a5
a6:
	eq = m.G26
	if j == eq {
		goto af
	}
	er = m.G14
	if j == er {
		goto af
	}
	es = m.G5
	if j != es {
		goto bb
	}
af:
	et = m.G26
	cH = base.B2i32(j == et)
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if cH != 0 {
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		v = d
		goto c
	}
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	aO = cL
	aP = d
	ap = d
	goto at
bb:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < cF {
		cM = cF
		cN = j
		goto ac
	}
	cH = cG
	goto bc
a7:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	Y = d
	ao = cQ
	goto l
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cZ, b, c0, ao, ap, aN, aq, c1, c2, x, X, c3, c4, c5, Y int32
	var aO, c, aP, aQ, c6, c7, c8, aR, aS, c9, ar, da, H, aT, Z, db int32
	var dc, dd, aU, aV, aW, de, df, dg, aX, k, dh, aY, di, aZ, dj, dk int32
	var i, a0, a1, a2, dl, dm, aa, ab, a3, a4, a5, a6, F, I, a7, a8 int32
	var a9, j, ba, bb, bc, bd, be, bf, dn, do, dp, dq, bg, dr, bh, l int32
	var bi, ds, bj, dt, du, dv, bk, dw, dx, bl, dy, bm, bn, bo, bp, y int32
	var bq, br, bs, dz, dA, as, at, bt, bu, dB, ac, ad, J, au, av, bv int32
	var d, bw, dC, dD, bx, by, bz, ae, dE, bA, e, bB, aw, f, t, dF int32
	var dG, bC, dH, ax, bD, ay, bE, bF, az, aA, bG, aB, bH, dI, dJ, dK int32
	var bI, bJ, bK, bL, bM, aC, K, bN, bO, bP, dL, aD, dM, L, bQ, bR int32
	var dN, dO, dP, bS, n, dQ, dR, aE, aF, bT, bU, bV, bW, N, G, bX int32
	var bY, bZ, z, b0, b1, b2, b3, dS, aG, dT, dU, b4, b5, af, ag, aH int32
	var b6, b7, b8, o, b9, ca, cb, p, q, ah, dV, O, cc, cd, P, ce int32
	var cf, aI, cg, dW, aJ, dX, Q, ch, ci, dY, dZ, d0, cj, r, d1, d2 int32
	var ai, aK, ck, cl, cm, cn, R, co, cp, cq, cr, d3, aj, cs, ct, cu int32
	var cv, S, d4, aL, cw, cx, cy, cz, T, U, cA, cB, ak, cC, cD, A int32
	var B, C, u, v, w, cE, cF, D, E, V, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, g, s, al, cP, cQ, cR, cS, am, cT, cU, cV, h, an int32
	var cW, cX, cY, W int32
	var d5 int64
	_, _, _ = c5, dd, dv
	aM = 0
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	c0 = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	if l3 == aM {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 18361
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 107899
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, Z+107279, b+16)
	a = m.M
d:
	cY = m.G1
	Fn6255(m, cY+18345, 347, cY+2714)
	a = m.M
	W = 0
f:
	m.G0 = b + 96
	return W
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		W = h
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		W = h
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cX
	if cX != 0 {
		W = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = h
	goto f
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	cV = m.G1
	Fn6255(m, cV+18345, s, cV+2714)
	a = m.M
	h = 0
	goto a
C:
	g = 0
	s = 350
	goto b
g:
	h = c
	goto a
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if cI == 0 {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
	goto g
h:
	V = 0
	if D == V {
		g = V
		s = E
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		g = V
		s = E
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		g = V
		s = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = V
	s = E
	goto b
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if bh&536870912 == 0 {
		goto ae
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto af
	}
	g = 0
	s = 352
	goto b
n:
	dh = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[39])))
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aZ == 0 {
		goto ag
	}
	dj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, k, aY)
	a = m.M
	i = dj
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	a0 = 350
	if i == 0 {
		g = k
		s = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G32
	if dl == dm {
		goto ai
	}
	F = 0
	I = i
	a7 = b + 76
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a9 = 0
	j = Fn6235(m, I, a7, a8, a9)
	a = m.M
	if F == a9 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if j == bf {
		g = bc
		s = a0
		goto b
	}
	dn = m.G26
	if j == dn {
		goto H
	}
	do = m.G14
	if j == do {
		goto H
	}
	dp = m.G5
	if j != dp {
		goto ak
	}
H:
	dq = m.G26
	cI = base.B2i32(j == dq)
	goto D
al:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto am
	}
	de = m.G20
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aW, df)
	a = m.M
	if dg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aX = Fn6258(m, ar)
	a = m.M
	if aX == 0 {
		goto C
	}
	k = aX
	goto n
an:
	if x == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
p:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = m.G25
	if aQ == c6 {
		goto ao
	}
	c7 = m.G25
	c8 = m.Env.PyType_IsSubtype(m, aQ, c7)
	a = m.M
	if c8 == 0 {
		goto ad
	}
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	aS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	ar = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	da = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ar, da)
	a = m.M
	if H == aR {
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		k = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
	k = H
	goto n
A:
	if l2 != 1 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	c = Y
	goto p
B:
	aq = 0
	c1 = m.G1
	c2 = Fn6687(m, l3, l1+l2<<2, b+72, aq, b+68, l2, ao, c1+18361, aq)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 < aq {
		goto an
	}
	if l2 != 0 {
		c = x
		goto p
	}
	if x != 0 {
		c = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 18361
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 107899
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+107279, b+48)
	a = m.M
	goto d
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto B
ag:
	dk = m.Env.PyObject_GetAttr(m, k, aY)
	a = m.M
	i = dk
	goto ah
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	F = aa
	I = ab
	a7 = b + 72
	a8 = 2
	goto aj
ak:
	bg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bg {
		cI = bg
		goto D
	}
	D = j
	E = 350
	goto h
e:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		D = v
		E = w
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		D = v
		E = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = v
	E = w
	goto h
c:
	u = A
	v = B
	w = C
	goto e
J:
	cb = 0
	p = cb
	q = cb
	ah = b + 88
q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	dV = Fn6736(m, o, b9, b+84, b+88, b+92, ca)
	a = m.M
	switch dV + 1 {
	case 0:
		T = p
		U = q
		goto K
	case 1:
		goto at
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	cg = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[40])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[42])))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aJ, dX)
	a = m.M
	if Q == aI {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		r = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch + 1
	r = Q
L:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G32
	if d1 == d2 {
		goto av
	}
	R = r
	co = 0
	cp = -2147483647
	cq = b + 76
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	cr = 0
	d3 = Fn6235(m, R, cq, cp, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d3
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == cr {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto M
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto i
	}
	d4 = m.Env.PyDict_SetItem(m, l, O, S)
	a = m.M
	if d4 != 0 {
		goto i
	}
	aL = b + 92
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		p = P
		q = O
		ah = aL
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		p = P
		q = O
		ah = aL
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = P
	q = O
	ah = aL
	goto q
N:
	o = y
	b9 = 0
	ca = bp
	goto J
ae:
	if bh&33554432 == 0 {
		goto ax
	}
	bv = 0
	d = m.Env.PyList_New(m, bv)
	a = m.M
	if d != 0 {
		goto ay
	}
	g = bv
	s = 354
	goto b
af:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	ds = m.G5
	if c != ds {
		goto az
	}
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 21364
	dt = m.G4
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bj+107539, b)
	a = m.M
	br = bi
aA:
	u = l
	v = br
	w = 352
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	if J != 0 {
		o = J
		b9 = au
		ca = av
		goto J
	}
	u = l
	v = 0
	w = 352
	goto e
j:
	J = ac
	au = ad
	av = 0
	goto u
aB:
	dB = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ac = dB
	ad = 0
	goto j
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dz = m.G13
	if bs == dz {
		goto N
	}
	dA = m.G11
	if bs == dA {
		goto N
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		ac = as
		ad = at
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		ac = as
		ad = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ac = as
	ad = at
	goto j
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G9
	dx = m.G1
	if bk == dw {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[43])))
	dy = m.G10
	if bk != dy {
		goto aE
	}
aD:
	bm = m.Env.PyDict_Size(m, c)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		J = c
		au = bm
		av = 1
		goto u
	}
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + bo
	J = c
	au = bm
	av = bo
	goto u
aE:
	if bl == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bp = 0
	y = m.Env.PyObject_VectorcallMethod(m, bl, b+72, int32(-2147483647), bp)
	a = m.M
	if y != 0 {
		goto aC
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = bq
	goto aA
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	goto g
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G11
	if bw == dC {
		goto aF
	}
	dD = m.G13
	if bw != dD {
		goto aG
	}
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		by = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
	by = 0
aH:
	e = c
	bB = by
	aw = 0
aI:
	f = 0
	t = bB
O:
	if aw != 0 {
		goto aJ
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF != dG {
		goto aK
	}
	if bC <= t {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dH+t<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bD < 1073741824 {
		bF = bD
		az = ax
		goto Q
	}
	aA = ax
R:
	aC = t + 1
	K = aA
aL:
	if f == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bP = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	aD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[42])))
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aD, dM)
	a = m.M
	if L == 0 {
		goto aM
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		n = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ + 1
	n = L
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G32
	if dQ == dR {
		goto aN
	}
	N = n
	G = 0
	bX = -2147483647
	bY = b + 76
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bZ = 0
	z = Fn6235(m, N, bY, bX, bZ)
	a = m.M
	if G == bZ {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if z != 0 {
		goto aP
	}
	af = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	ag = K
aQ:
	aH = 354
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		A = d
		B = e
		C = aH
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		A = d
		B = e
		C = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = d
	v = e
	w = aH
	goto e
aG:
	bz = 354
	ae = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ae == 0 {
		u = d
		v = 0
		w = bz
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	if bA == 0 {
		A = d
		B = ae
		C = bz
		goto c
	}
	e = ae
	bB = -1
	aw = bA
	goto aI
aR:
	if f != 0 {
		ag = f
		goto aQ
	}
	u = d
	v = e
	w = 354
	goto e
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		h = d
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		h = d
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = d
	goto a
P:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	goto y
aJ:
	bG = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bG != 0 {
		aC = t
		K = bG
		goto aL
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == aB {
		goto y
	}
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = Fn6292(m, bH, dJ)
	a = m.M
	if dK == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
	aA = az
	goto R
aK:
	if bC <= t {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bE {
		aA = ay
		goto R
	}
	bF = bE
	az = ay
	goto Q
aM:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto V
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bR, dO)
	a = m.M
	if dP != 0 {
		goto aS
	}
	af = 0
	goto x
V:
	bS = Fn6258(m, aD)
	a = m.M
	if bS != 0 {
		n = bS
		goto S
	}
	af = 0
	goto x
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aN:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	N = aE
	G = aF
	bX = 2
	bY = b + 72
	goto aO
aP:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(dS <= aG) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG + 1
		dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(dT+aG<<2))) = z
		f = K
		t = aC
		goto O
	}
	dU = m.Env.PyList_Append(m, d, z)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	if dU == 0 {
		f = K
		t = aC
		goto O
	}
	af = z
	goto x
K:
	if U == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	ak = 352
	if T == 0 {
		A = l
		B = o
		C = ak
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cC {
		A = l
		B = o
		C = ak
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cD
	if cD != 0 {
		A = l
		B = o
		C = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = l
	B = o
	C = ak
	goto c
i:
	T = P
	U = O
	goto K
at:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	Fn6160(m, q)
	a = m.M
	Fn6160(m, p)
	a = m.M
	h = l
	goto a
au:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aV
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ci, dZ)
	a = m.M
	if d0 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cj = Fn6258(m, aJ)
	a = m.M
	if cj == 0 {
		goto i
	}
	r = cj
	goto L
av:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ck + 1
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cl + 1
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	R = aK
	co = ai
	cp = 2
	cq = b + 72
	goto aw
ac:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		h = cM
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN + 1
	h = cO
	goto a
}
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bh, b, bi, c, q, r, P, s, Q, t, R, u, bj, bk, bl int32
	var bm, S, bn, bo, bp, v, T, bq, br, U, bs, bt, bu, bv, V, bw int32
	var bx, by, bz, W, bA, bB, bC, bD, X, bE, bF, bG, bH, Y, bI, bJ int32
	var bK, bL, w, Z, bM, bN, aa, bO, bP, bQ, bR, ab, bS, bT, bU, bV int32
	var ac, bW, bX, bY, bZ, ad, b0, b1, b2, b3, ae, b4, b5, b6, b7, af int32
	var b8, b9, ca, cb, ag, cc, cd, ce, cf, ah, cg, ch, ci, cj, ai, ck int32
	var cl, cm, cn, aj, co, cp, cq, cr, ak, cs, ct, cu, cv, al, cw, cx int32
	var cy, x, am, cz, cA, an, cB, cC, cD, cE, ao, cF, cG, cH, cI, ap int32
	var cJ, cK, cL, y, aq, ar, j, as, g, at, cM, au, cN, av, h, aw int32
	var cO, ax, cP, ay, i, cQ, z, cR, A, cS, B, az, C, aA, D, aB int32
	var cT, cU, aC, cV, cW, cX, E, aD, cY, cZ, aE, c0, c1, c2, c3, aF int32
	var c4, c5, c6, c7, aG, c8, c9, da, db, aH, dc, dd, de, df, aI, dg int32
	var dh, di, dj, F, aJ, dk, dl, aK, dm, dn, do, dp, aL, dq, dr, ds int32
	var dt, aM, du, dv, dw, dx, aN, dy, dz, dA, dB, aO, dC, dD, dE, dF int32
	var aP, dG, dH, dI, dJ, aQ, dK, dL, dM, dN, aR, dO, dP, dQ, dR, aS int32
	var dS, dT, dU, dV, aT, dW, dX, dY, dZ, aU, d0, d1, d2, d3, aV, d4 int32
	var d5, d6, G, aW, d7, d8, aX, d9, ea, eb, ec, aY, ed, ee, ef, eg int32
	var aZ, eh, ei, ej, H, a0, a1, k, a2, I, a3, ek, a4, el, a5, J int32
	var a6, em, a7, en, a8, l, eo, ep, eq, d, e, f, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, K, n, a9, ba, bb, L, o int32
	var eU, eV, eW, N, p, bc, bd, be, bf, bg int32
	_, _ = eq, eW
	O = 0
	bh = m.G0
	b = bh - 320
	m.G0 = b
	base.MemoryFill(m, b+192, O, int32(124))
	bi = m.G1
	base.MemoryCopy(m, b+64, bi+821088, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, l+107279, b)
	a = m.M
b:
	N = 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(b+192+N)))
	if p == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	be = N + 4
	if be != 124 {
		N = be
		goto l
	}
	bf = m.G1
	Fn6255(m, bf+63977, 1085, bf+2714)
	a = m.M
	bg = 0
m:
	m.G0 = b + 320
	return bg
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 63993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, o+107279, b+32)
	a = m.M
	goto b
a:
	er = *(*int32)(unsafe.Add(a, uint32(b)+192))
	es = *(*int32)(unsafe.Add(a, uint32(b)+196))
	et = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eT = Fn6807(m, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, e, d, f)
	a = m.M
	K = 0
n:
	n = *(*int32)(unsafe.Add(a, uint32(b+192+K)))
	if n == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bb = K + 4
	if bb != 124 {
		K = bb
		goto n
	}
	bg = eT
	goto m
f:
	if l2 != 3 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	cT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cT != 0 {
		goto r
	}
	cU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aC {
		goto s
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aC + 1
s:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cX != 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = E
t:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cY != 0 {
		goto v
	}
	cZ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aE {
		goto w
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aE + 1
w:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
v:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 != 0 {
		goto x
	}
	c3 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aF {
		goto y
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aF + 1
y:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c5
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c6 != 0 {
		goto z
	}
	c7 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aG {
		goto A
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aG + 1
A:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c9
z:
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if da != 0 {
		goto B
	}
	db = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aH {
		goto C
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aH + 1
C:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dd
B:
	de = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if de != 0 {
		goto D
	}
	df = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aI {
		goto E
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aI + 1
E:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dh
D:
	di = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if di != 0 {
		goto F
	}
	dj = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[44])))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
F:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dk != 0 {
		goto H
	}
	dl = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aK {
		goto I
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aK + 1
I:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
H:
	do = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if do != 0 {
		goto J
	}
	dp = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aL {
		goto K
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aL + 1
K:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
J:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ds != 0 {
		goto L
	}
	dt = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aM {
		goto M
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = aM + 1
M:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dv
L:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dw != 0 {
		goto N
	}
	dx = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aN {
		goto O
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aN + 1
O:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dz
N:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dA != 0 {
		goto P
	}
	dB = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aO {
		goto Q
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aO + 1
Q:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dD
P:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dE != 0 {
		goto R
	}
	dF = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aP {
		goto S
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aP + 1
S:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dH
R:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dI != 0 {
		goto T
	}
	dJ = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aQ {
		goto U
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = aQ + 1
U:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
T:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dM != 0 {
		goto V
	}
	dN = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < aR {
		goto W
	}
	dO = m.G26
	*(*int32)(unsafe.Add(a, uint32(dO))) = aR + 1
W:
	dP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dP
V:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dQ != 0 {
		goto X
	}
	dR = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aS {
		goto Y
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = aS + 1
Y:
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dT
X:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dU != 0 {
		goto Z
	}
	dV = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aT {
		goto aa
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = aT + 1
aa:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dX
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dY != 0 {
		goto ab
	}
	dZ = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aU {
		goto ac
	}
	d0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d0))) = aU + 1
ac:
	d1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d1
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d2 != 0 {
		goto ad
	}
	d3 = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aV {
		goto ae
	}
	d4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d4))) = aV + 1
ae:
	d5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d6 != 0 {
		goto af
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
af:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d7 != 0 {
		goto ah
	}
	d8 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aX {
		goto ai
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = aX + 1
ai:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ea
ah:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if eb != 0 {
		goto aj
	}
	ec = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aY {
		goto ak
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = aY + 1
ak:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ee
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto al
	}
	eg = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < aZ {
		goto am
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = aZ + 1
am:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
al:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ej != 0 {
		goto an
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = H
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if a1 != 0 {
		I = a1
		goto ap
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	I = k
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a3 != 0 {
		J = a3
		goto ar
	}
	ek = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < a4 {
		goto as
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	J = a5
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if a6 != 0 {
		d = J
		e = I
		f = a6
		goto a
	}
	em = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < a7 {
		goto at
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = a7 + 1
at:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a8
	d = J
	e = I
	f = a8
	goto a
g:
	u = 0
	bj = m.G1
	bk = Fn6687(m, l3, l1+l2<<2, b+64, u, b+192, l2, q, bj+63993, u)
	a = m.M
	if bk < u {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bl != 0 {
		goto au
	}
	bm = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < S {
		goto av
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = S + 1
av:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
au:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bp != 0 {
		goto aw
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bq != 0 {
		goto ay
	}
	br = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < U {
		goto az
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = U + 1
az:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bt
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bu != 0 {
		goto aA
	}
	bv = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < V {
		goto aB
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = V + 1
aB:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bx
aA:
	by = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if by != 0 {
		goto aC
	}
	bz = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < W {
		goto aD
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = W + 1
aD:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bC != 0 {
		goto aE
	}
	bD = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < X {
		goto aF
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = X + 1
aF:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bG != 0 {
		goto aG
	}
	bH = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Y {
		goto aH
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = Y + 1
aH:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != 0 {
		goto aI
	}
	bL = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bM != 0 {
		goto aK
	}
	bN = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aa {
		goto aL
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aa + 1
aL:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bP
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bQ != 0 {
		goto aM
	}
	bR = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ab {
		goto aN
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab + 1
aN:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
aM:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bU != 0 {
		goto aO
	}
	bV = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ac {
		goto aP
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ac + 1
aP:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
aO:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bY != 0 {
		goto aQ
	}
	bZ = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ad {
		goto aR
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ad + 1
aR:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b1
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b2 != 0 {
		goto aS
	}
	b3 = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ae {
		goto aT
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ae + 1
aT:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b5
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if b6 != 0 {
		goto aU
	}
	b7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < af {
		goto aV
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = af + 1
aV:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b9
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ca != 0 {
		goto aW
	}
	cb = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ag {
		goto aX
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = ag + 1
aX:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cd
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ce != 0 {
		goto aY
	}
	cf = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ah {
		goto aZ
	}
	cg = m.G26
	*(*int32)(unsafe.Add(a, uint32(cg))) = ah + 1
aZ:
	ch = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ch
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ci != 0 {
		goto a0
	}
	cj = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ai {
		goto a1
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = ai + 1
a1:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
a0:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cm != 0 {
		goto a2
	}
	cn = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aj {
		goto a3
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = aj + 1
a3:
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq != 0 {
		goto a4
	}
	cr = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ak {
		goto a5
	}
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(cs))) = ak + 1
a5:
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ct
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cu != 0 {
		goto a6
	}
	cv = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < al {
		goto a7
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = al + 1
a7:
	cx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cy != 0 {
		goto a8
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
a8:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cz != 0 {
		goto ba
	}
	cA = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < an {
		goto bb
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = an + 1
bb:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
ba:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cD != 0 {
		goto bc
	}
	cE = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ao {
		goto bd
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = ao + 1
bd:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cH != 0 {
		goto be
	}
	cI = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ap {
		goto bf
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ap + 1
bf:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cK
be:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cL != 0 {
		goto bg
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = y
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ar != 0 {
		g = ar
		goto bi
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	g = j
bi:
	at = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if at != 0 {
		h = at
		goto bk
	}
	cM = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < au {
		goto bl
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = au + 1
bl:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = av
	h = av
bk:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aw != 0 {
		i = aw
		goto bm
	}
	cO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ax {
		goto bn
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ax + 1
bn:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ay
	i = ay
bm:
	if 2 < uint32(l2) {
		d = h
		e = g
		f = i
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if cQ != 0 {
		goto bo
	}
	L = l2
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r
	goto i
bo:
	z = l2 + 1
	if z == 3 {
		d = h
		e = g
		f = i
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+192+z<<2)))
	if cR == 0 {
		L = z
		goto d
	}
	A = l2 + 2
	if A == 3 {
		d = h
		e = g
		f = i
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+192+A<<2)))
	if cS == 0 {
		L = A
		goto d
	}
	d = h
	e = g
	f = i
	goto a
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cJ, c, b, cK, cL, aO, cM, cN, cO, I, aP, aQ, cP, cQ, h, aR int32
	var aS, aT, cR, cS, aU, aV, aW, aX, aY, T, aZ, cT, a0, cU, aq, U int32
	var V, W, a1, a2, ar, cV, cW, q, Q, J, s, K, cX, cY, a3, cZ int32
	var as, a4, at, a5, au, a6, av, a7, a8, c0, c1, c2, L, a9, ba, bb int32
	var bc, bd, be, d, bf, bg, X, bh, bi, bj, c3, aw, c4, R, bk, bl int32
	var c5, c6, c7, bm, r, c8, bn, c9, bo, da, db, i, bp, bq, br, bs int32
	var bt, ax, dc, dd, bu, bv, ay, bw, bx, by, Y, bz, bA, N, bB, az int32
	var de, df, O, bC, bD, dg, bE, dh, di, dj, bF, bG, P, bH, bI, dk int32
	var dl, Z, bJ, bK, bL, aa, bM, bN, bO, bP, dm, dn, aA, w, do, bQ int32
	var aB, bR, aC, bS, dp, bT, dq, x, y, ab, aD, z, dr, ds, dt, du int32
	var dv, dw, ac, bU, bV, bW, bX, bY, bZ, b0, b1, b2, dx, b3, aE, dy int32
	var b4, dz, dA, A, aF, S, e, b5, b6, aG, dB, b7, b8, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, ad, b9, dN, aH, ae, ca, f, dO int32
	var cb, aI, dP, cc, dQ, dR, B, cd, g, ce, cf, aJ, dS, cg, ch, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, af, d4, aK, ag, ci, p int32
	var d5, d6, cj, d7, d8, ck, cl, cm, cn, co, ah, cp, cq, cr, cs, ct int32
	var aL, ai, aj, cu, cv, ak, al, am, an, C, D, E, F, G, aM, cw int32
	var cx, t, u, v, cy, j, k, l, n, o, cz, cA, cB, cC, cD, cE int32
	var cF, cG, H, d9, cH, cI, ao, aN int32
	var ea, eb, ec, ap, ed float64
	cJ = m.G0
	c = cJ - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cK {
	case 0:
		goto U
	case 1:
		goto V
	default:
		aN = 0
	}
w:
	m.G0 = c + 16
	return aN
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	aN = ao
	goto w
c:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 != 0 {
		goto W
	}
	ao = 0
	goto f
a:
	if l == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if n == 0 {
		H = k
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		H = k
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		H = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = k
	goto c
b:
	cy = 0
	j = cy
	k = t
	l = u
	n = cy
	o = v
	goto a
x:
	t = 2398
	u = d
	v = 0
	goto b
d:
	aM = 0
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = aM
	k = D
	l = E
	n = F
	o = G
	goto a
g:
	C = ak
	D = al
	E = am
	F = an
	G = 0
	goto d
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	if X == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	bj = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aw, c4)
	a = m.M
	if R == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		r = R
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
	r = R
z:
	c8 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[46])))
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bo == 0 {
		goto Y
	}
	da = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, r, bn)
	a = m.M
	i = da
Z:
	bp = 2398
	if i != 0 {
		goto aa
	}
	bq = 0
	j = r
	k = bp
	l = d
	n = bq
	o = bq
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		ao = bb
		goto f
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	ao = bd
	goto f
ab:
	a7 = m.T0[J].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if a7 != 0 {
		be = a7
		d = q
		bf = Q
		bg = J
		goto y
	}
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		L = q
		goto h
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn6292(m, a8, c1)
	a = m.M
	if c2 != 0 {
		goto ac
	}
	t = 2397
	u = q
	v = 0
	goto b
B:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cX != cY {
		goto ad
	}
	if a3 <= K {
		L = s
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cZ+K<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a4 < 1073741824 {
		au = as
		a6 = a4
		goto C
	}
	av = as
D:
	be = av
	d = s
	bf = K + 1
	bg = 0
	goto y
i:
	if J != 0 {
		goto ab
	}
	s = q
	K = Q
	goto B
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if l2 == ar {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = a2
	Q = cW
	J = cV
	goto i
U:
	cL = m.G5
	if l2 == cL {
		goto af
	}
	aO = 2396
	if l2 == 0 {
		H = aO
		goto c
	}
	cM = m.G1
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+38944)
	a = m.M
	H = aO
	goto c
af:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
ag:
	aQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	h = m.Env.PyObject_VectorcallMethod(m, cQ, c, int32(-2147483646), int32(0))
	a = m.M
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
	if h == 0 {
		H = 2397
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G11
	if aT == cR {
		goto ah
	}
	cS = m.G13
	if aT != cS {
		goto ai
	}
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU <= 1073741823 {
		goto aj
	}
	s = h
	K = 0
	goto B
F:
	if 1073741823 < aq {
		q = U
		Q = V
		J = W
		goto i
	}
	a1 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		q = U
		Q = V
		J = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = U
	Q = V
	J = W
	goto i
ai:
	aX = 2397
	aY = 0
	T = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if T != 0 {
		goto ak
	}
	aZ = 0
	C = h
	D = aX
	E = aZ
	F = aY
	G = aZ
	goto d
aj:
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 0
	aq = aV
	U = h
	V = aW
	W = aW
	goto F
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a0 == 0 {
		ak = h
		al = aX
		am = T
		an = aY
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = cU
	U = T
	V = -1
	W = a0
	goto F
ae:
	t = 2407
	u = a2
	v = ar
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
	av = au
	goto D
ad:
	if a3 <= K {
		L = s
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s+K<<2+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		av = at
		goto D
	}
	au = at
	a6 = a5
	goto C
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	L = q
	goto h
X:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto al
	}
	c5 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bl, c6)
	a = m.M
	if c7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	bm = Fn6258(m, aw)
	a = m.M
	if bm == 0 {
		goto x
	}
	r = bm
	goto z
Y:
	db = m.Env.PyObject_GetAttr(m, r, bn)
	a = m.M
	i = db
	goto Z
aa:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
am:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bu = m.Env.PyObject_VectorcallMethod(m, dd, c, int32(-2147483647), ax)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto n
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		bx = ay
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw
an:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if bu == 0 {
		t = bp
		u = d
		v = ax
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if Y == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
ao:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = m.Env.PyObject_VectorcallMethod(m, df, c, int32(-2147483647), az)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if O == 0 {
		t = 2399
		u = d
		v = az
		goto b
	}
	dg = m.G1
	bE = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[51])))
	dj = m.Env.PyObject_SetItem(m, dh, di, O)
	a = m.M
	if !(bE <= dj) {
		ak = O
		al = 2399
		am = d
		an = bE
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
ap:
	bI = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Z = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, dl, c, int32(-2147483646), Z)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if bJ == 0 {
		t = 2400
		u = d
		v = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if aa == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto p
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if dm&16 == 0 {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dn
aq:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	if w == 0 {
		goto ar
	}
	do = m.G5
	if w != do {
		goto as
	}
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bQ != 0 {
		aA = bQ
		goto aq
	}
	aB = 0
	x = aB
	y = aB
	ab = bO
	aD = bP
	z = aB
at:
	dr = m.G25
	if aD != dr {
		goto au
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	ap = ea
K:
	if base.F64_ne(ap, float64(-1)) != 0 {
		goto L
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto L
	}
	du = m.G34
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = Fn6734(m, l1, dv)
	a = m.M
	if dw == 0 {
		goto av
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bU
	if ac == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	Fn6707(m, l1, y, x, z)
	a = m.M
e:
	dx = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[54])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if b4 == 0 {
		goto aw
	}
	dz = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, aE, b3)
	a = m.M
	A = dz
ax:
	if A != 0 {
		goto ay
	}
	t = 2408
	u = d
	v = Z
	goto b
av:
	Fn6707(m, l1, y, x, z)
	a = m.M
	t = 2404
	u = d
	v = Z
	goto b
as:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bR + 1
az:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS + 1
aA:
	dp = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = w
	y = aC
	ab = bT
	aD = dq
	z = dp
	goto at
au:
	ds = m.G27
	if aD == ds {
		eb = m.Env.PyLong_AsDouble(m, ab)
		a = m.M
		ap = eb
		goto K
	}
	ec = Fn6906(m, ab)
	a = m.M
	ap = ec
	goto K
L:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ap
	if y == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if z == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
aw:
	dA = m.Env.PyObject_GetAttr(m, aE, b3)
	a = m.M
	A = dA
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aF = 0
	S = 2408
	e = Fn6235(m, A, c|4, -2147483648, aF)
	a = m.M
	if e == 0 {
		C = A
		D = S
		E = d
		F = 0
		G = aF
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = m.G33
	if aG != dB {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b7 <= 1073741823 {
		goto aC
	}
	f = e
t:
	dO = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[55])))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if cc == 0 {
		goto aD
	}
	dQ = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aI, cb)
	a = m.M
	B = dQ
aE:
	if B != 0 {
		goto aF
	}
	C = f
	D = S
	E = d
	F = 0
	G = aF
	goto d
N:
	if 1073741823 < aH {
		f = ae
		goto t
	}
	ca = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		f = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = ae
	goto t
aB:
	dC = m.G27
	if aG != dC {
		goto aG
	}
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = dF
O:
	if ad != 0 {
		goto aH
	}
	b9 = 0
	j = b9
	k = 2408
	l = d
	n = e
	o = b9
	goto a
aC:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	aH = b8
	ae = e
	goto N
aG:
	dG = m.G25
	if aG == dG {
		dH = m.G25
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ad = dJ
		goto O
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[56])))
	dM = m.Env.PyObject_Format(m, e, dL)
	a = m.M
	ad = dM
	goto O
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = dN
	ae = ad
	goto N
aD:
	dR = m.Env.PyObject_GetAttr(m, aI, cb)
	a = m.M
	B = dR
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cd = 0
	g = Fn6235(m, B, c|4, -2147483648, cd)
	a = m.M
	if g == cd {
		ak = f
		al = S
		am = d
		an = B
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G33
	if aJ != dS {
		goto aI
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg <= 1073741823 {
		goto aJ
	}
	p = g
u:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = 25
	cm = 31
	cn = 2
	co = 7
	ah = Fn6750(m, c, 3, d7+d8+1, ck<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(ck)>>(uint(cn)%32))&co|(cj<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(cj)>>(uint(cn)%32))&co))
	a = m.M
	if ah == 0 {
		ak = f
		al = S
		am = d
		an = p
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	ct = 0
	ed = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aL = m.Env.PyFloat_FromDouble(m, ed)
	a = m.M
	if aL != 0 {
		goto aK
	}
	j = ct
	k = 2409
	l = d
	n = 0
	o = ah
	goto a
S:
	if 1073741823 < aK {
		p = ag
		goto u
	}
	ci = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		p = ag
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ag
	goto u
aI:
	dT = m.G27
	if aJ != dT {
		goto aL
	}
	dU = m.G27
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	af = dW
T:
	if af != 0 {
		goto aM
	}
	C = f
	D = S
	E = d
	F = 0
	G = g
	goto d
aJ:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	aK = ch
	ag = g
	goto S
aL:
	dX = m.G25
	if aJ == dX {
		dY = m.G25
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		af = d0
		goto T
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[56])))
	d3 = m.Env.PyObject_Format(m, g, d2)
	a = m.M
	af = d3
	goto T
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = d4
	ag = af
	goto S
aK:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai == 0 {
		j = ct
		k = 2408
		l = d
		n = aL
		o = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aN = ai
	goto w
W:
	cH = 0
	Fn6696(m, cH)
	a = m.M
	cI = m.G1
	Fn6255(m, cI+25877, H, cI+2714)
	a = m.M
	ao = cH
	goto f
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, dc, b, aW, au, av, aX, aw, dd, de, aY, df, aZ, dg, a0, ax int32
	var a1, dh, a2, di, a3, ay, dj, X, dk, dl, dm, Y, a4, a5, az, a6 int32
	var dn, Z, do, a7, dp, aA, g, aa, d, a8, y, ab, dq, dr, ds, ac int32
	var a9, ba, ad, bb, bc, bd, dt, be, du, bf, dv, dw, bg, aB, bh, bi int32
	var dx, dy, dz, dA, bj, bk, bl, k, J, e, dB, dC, dD, bm, bn, bo int32
	var dE, aC, ae, bp, l, dF, bq, dG, br, dH, dI, bs, bt, bu, dJ, bv int32
	var dK, bw, dL, dM, bx, by, dN, aD, dO, K, bz, bA, dP, dQ, dR, bB int32
	var h, bC, dS, aE, dT, L, bD, bE, dU, dV, dW, bF, n, dX, bG, dY int32
	var bH, dZ, d0, u, bI, d1, d2, aF, aG, bJ, bK, bL, bM, v, z, bN int32
	var bO, bP, d3, A, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, d4, d5, b2, b3, af, b4, d6, aH, ag, b5, d7, b6, aI, b7, b8 int32
	var N, d8, d9, ea, eb, b9, ca, cb, ec, ed, ee, ah, cc, ai, cd, aJ int32
	var ce, cf, cg, aK, ch, O, P, Q, ci, cj, f, ck, cl, ef, eg, aj int32
	var B, cm, eh, F, ei, R, ej, ek, cn, co, cp, cq, cr, cs, j, i int32
	var w, el, ct, em, cu, en, eo, cv, cw, cx, cy, ep, cz, eq, cA, er int32
	var es, cB, cC, cD, cE, cF, cG, cH, aL, aM, ak, cI, cJ, cK, cL, et int32
	var eu, ev, ew, ex, cM, S, C, cN, cO, cP, aN, cQ, cR, aO, al, aP int32
	var aQ, aR, aS, cS, cT, o, p, q, r, s, cU, cV, G, H, x, I int32
	var cW, cX, aT, am, an, ao, ap, cY, cZ, aq, T, D, c0, c1, c2, aU int32
	var U, V, c3, c4, E, c5, t, ar, c6, c7, as, c8, c9, at, da, db int32
	var W int32
	var ey, ez int64
	_, _, _, _, _ = dm, ds, eb, ee, ex
	aV = 0
	dc = m.G0
	b = dc - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aW = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ez
	if l3 == aV {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto j
	}
	if au == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 107899
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ab+107279, b+48)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	bd = m.G1
	Fn6255(m, bd+85600, 2480, bd+2714)
	a = m.M
	W = 0
f:
	m.G0 = b + 144
	return W
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		W = t
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		W = t
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		W = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = t
	goto f
a:
	c5 = m.G1
	Fn6255(m, c5+85600, E, c5+2714)
	a = m.M
	t = a8
	goto b
Z:
	dt = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[60])))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bf == 0 {
		goto aa
	}
	dv = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, y)
	a = m.M
	bg = dv
ab:
	aB = 0
	if aB <= bg {
		goto ac
	}
	cQ = y
	cR = 2486
ad:
	aO = 0
	al = cQ
	aP = cR
	aQ = aO
	aR = aO
	aS = aO
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if aQ == 0 {
		G = aP
		H = aR
		x = aS
		I = aB
		goto g
	}
	o = aP
	p = aQ
	q = aR
	r = aS
	s = aB
c:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		G = o
		H = q
		x = r
		I = s
		goto g
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		G = o
		H = q
		x = r
		I = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	G = o
	H = q
	x = r
	I = s
g:
	if x == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aT = 0
	if H == aT {
		aq = G
		T = aT
		D = I
		goto p
	}
	am = G
	an = aT
	ao = H
	ap = I
af:
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		aq = am
		T = an
		D = ap
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		aq = am
		T = an
		D = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aq = am
	T = an
	D = ap
p:
	if D == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	c2 = m.G1
	Fn6255(m, c2+85600, aq, c2+2714)
	a = m.M
	aU = 0
	if T == aU {
		t = aU
		goto b
	}
	U = T
	V = aU
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		t = V
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		t = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	t = V
	goto b
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = 0
	y = m.Env.PyList_New(m, a8)
	a = m.M
	if y != 0 {
		goto Z
	}
	E = 2486
	goto a
v:
	if l2 != 1 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	dn = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(dn)))
	if Z < 1073741824 {
		goto ah
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = do
z:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	g = aA
	aa = aA
	goto r
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
w:
	aw = 0
	dd = m.G1
	de = Fn6687(m, l3, l1+l2<<2, b+128, aw, b+112, l2, au, dd+87756, aw)
	a = m.M
	if de < aw {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY != 0 {
		ax = aY
		goto ai
	}
	df = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aj
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aj:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	ax = a0
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 != 0 {
		ay = a1
		goto ak
	}
	dh = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a2 {
		goto al
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a2 + 1
al:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	ay = a3
ak:
	if l2 != 0 {
		g = ax
		aa = ay
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dj != 0 {
		g = ax
		aa = ay
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 107899
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, X+107279, b+80)
	a = m.M
	goto j
X:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto w
ah:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	if Z == 1073741823 {
		goto z
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = Z + 2
	goto z
aa:
	dw = m.Env.PyObject_SetAttr(m, d, be, y)
	a = m.M
	bg = dw
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	dx = m.G26
	if g == dx {
		goto B
	}
	dy = m.G14
	if g == dy {
		goto B
	}
	dz = m.G5
	if g != dz {
		goto an
	}
B:
	dA = m.G26
	bk = base.B2i32(g == dA)
ao:
	if bk == 0 {
		goto ap
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
	e = g
d:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dC = m.G11
	if dB != dC {
		goto C
	}
	dD = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dD == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto aq
	}
	l = e
s:
	dF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[61])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if br == 0 {
		goto ar
	}
	dH = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, d, bq, l)
	a = m.M
	bs = dH
as:
	if 0 <= bs {
		goto at
	}
	S = 2487
	C = l
h:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cP = m.G1
	Fn6255(m, cP+85600, S, cP+2714)
	a = m.M
	t = 0
	goto b
an:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ao
	}
	E = 2487
	goto a
ap:
	k = m.Env.PyList_New(m, int32(0))
	a = m.M
	if k == 0 {
		E = 2487
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	if J == 1073741823 {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		e = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = k
	goto d
E:
	if 1073741823 < aC {
		l = ae
		goto s
	}
	bp = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		l = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = ae
	goto s
C:
	bo = m.Env.PySequence_List(m, e)
	a = m.M
	if bo != 0 {
		goto au
	}
	cQ = e
	cR = 2487
	goto ad
aq:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	aC = bn
	ae = e
	goto E
au:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = dE
	ae = bo
	goto E
ar:
	dI = m.Env.PyObject_SetAttr(m, d, bq, l)
	a = m.M
	bs = dI
	goto as
F:
	aN = 0
	o = 2495
	p = h
	q = aN
	r = aN
	s = aN
	goto c
at:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	dJ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[62])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bw == 0 {
		goto av
	}
	dL = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, d, bv, aa)
	a = m.M
	bx = dL
aw:
	if 0 <= bx {
		goto ax
	}
	E = 2488
	goto a
av:
	dM = m.Env.PyObject_SetAttr(m, d, bv, aa)
	a = m.M
	bx = dM
	goto aw
ax:
	by = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[40])))
	aD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[63])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if K == 0 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		h = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	h = K
H:
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[40])))
	aE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[64])))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aE, dT)
	a = m.M
	if L == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		n = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bD + 1
	n = L
I:
	dX = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[61])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bH == 0 {
		goto aA
	}
	dZ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	u = dZ
aB:
	if u != 0 {
		goto aC
	}
	bI = 0
	o = 2496
	p = h
	q = bI
	r = n
	s = bI
	goto c
ay:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto J
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bA, dQ)
	a = m.M
	if dR != 0 {
		goto aD
	}
	E = 2493
	goto a
J:
	bB = Fn6258(m, aD)
	a = m.M
	if bB != 0 {
		h = bB
		goto H
	}
	E = 2493
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aE
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bE, dV)
	a = m.M
	if dW == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bF = Fn6258(m, aE)
	a = m.M
	if bF == 0 {
		goto F
	}
	n = bF
	goto I
aA:
	d0 = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	u = d0
	goto aB
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aF
	}
	v = 0
	z = h
	bN = b + 128 | 4
	bO = -2147483648
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	bP = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	A = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
	if A == 0 {
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aI:
	c = m.Env.PyObject_Vectorcall(m, z, bN, bO, A)
	a = m.M
	if v == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto t
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if c != 0 {
		goto aJ
	}
	E = 2493
	goto a
aF:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ + 1
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	v = aG
	z = aF
	bN = b + 128
	bO = 1
	goto aG
u:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto P
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	cK = 2490
	cL = 0
	et = Fn6738(m)
	a = m.M
	if et != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	eu = m.G1
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+56102, b+32)
	a = m.M
aM:
	cM = 0
	if B != 0 {
		o = cK
		p = B
		q = cM
		r = cL
		s = ak
		goto c
	}
	G = cK
	H = cM
	x = cL
	I = ak
	goto g
aH:
	cH = 2493
	if v != 0 {
		al = v
		aP = cH
		aQ = z
		aR = u
		aS = n
		goto ae
	}
	o = cH
	p = z
	q = u
	r = n
	s = 0
	goto c
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G13
	if b1 == d4 {
		goto aN
	}
	d5 = m.G11
	if b1 != d5 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != 3 {
		N = b2
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		aH = b3
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = d6
aP:
	ag = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b5 {
		b6 = aH
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b5 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = d7
aQ:
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b7 <= 1073741823 {
		cf = b7
		cg = af
		aK = aI
		ch = ag
		goto R
	}
	O = af
	P = aI
	Q = ag
S:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		j = O
		i = P
		w = Q
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj == 0 {
		cp = O
		cq = c
		cr = P
		cs = Q
		goto T
	}
	j = O
	i = P
	w = Q
i:
	el = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[67])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cu == 0 {
		goto aR
	}
	en = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, d, ct, j)
	a = m.M
	cv = en
aS:
	cw = 0
	if cw <= cv {
		goto aT
	}
	o = 2490
	p = j
	q = i
	r = cw
	s = w
	goto c
T:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	j = cp
	i = cr
	w = cs
	goto i
aO:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aU
	}
	S = 2490
	C = c
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf + 1
	O = cg
	P = aK
	Q = ch
	goto S
aV:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc + 1
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd + 1
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= ce {
		O = ah
		P = aJ
		Q = ai
		goto S
	}
	cf = ce
	cg = ah
	aK = aJ
	ch = ai
	goto R
Q:
	if N < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G34
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+107363, b)
	a = m.M
	S = 2490
	C = c
	goto h
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b8 == 3 {
		goto aV
	}
	N = b8
	goto Q
aY:
	b9 = 2490
	if N < 0 {
		S = b9
		C = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	ca = m.G1
	if N == 1 {
		goto aZ
	}
	cb = 29282
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca + cb
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ca+56102, b+16)
	a = m.M
	S = b9
	C = c
	goto h
aZ:
	cb = 107899
	goto a0
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	B = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if B == 0 {
		cm = 0
		aL = ef + 29282
		aM = cm
		ak = cm
		goto u
	}
	eh = m.G1
	F = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		aL = eh + 107899
		aM = 1
		ak = 0
		goto u
	}
	ei = m.G1
	R = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aL = ei + 29282
		aM = 2
		ak = F
		goto u
	}
	ej = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ek = Fn6741(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		o = 2490
		p = B
		q = R
		r = f
		s = F
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = B
		i = R
		w = F
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		j = B
		i = R
		w = F
		goto i
	}
	cp = B
	cq = f
	cr = R
	cs = F
	goto T
aR:
	eo = m.Env.PyObject_SetAttr(m, d, ct, j)
	a = m.M
	cv = eo
	goto aS
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	ep = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[68])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cA == 0 {
		goto a1
	}
	er = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, d, cz, i)
	a = m.M
	cB = er
a2:
	if 0 <= cB {
		goto a3
	}
	am = 2492
	an = w
	ao = i
	ap = 0
	goto af
a1:
	es = m.Env.PyObject_SetAttr(m, d, cz, i)
	a = m.M
	cB = es
	goto a2
a3:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if !(cF <= 1073741823) {
		U = w
		V = cE
		goto y
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	U = w
	V = cG
	goto y
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cI, b, aL, P, aM, aj, aN, ak, aO, al, aP, am, cJ, cK, an int32
	var aQ, ao, aR, ap, aS, Q, cL, cM, cN, aq, cO, cP, aT, aU, ar, as int32
	var cQ, at, au, q, r, cR, cS, cT, cU, aV, e, aW, cV, cW, aX, cX int32
	var cY, f, aY, aZ, a0, w, cZ, c0, c1, x, c2, c3, l, c4, c5, av int32
	var aw, a1, a2, a3, a4, y, a5, ax, a6, z, a7, a8, A, a9, ba, bb int32
	var bc, bd, c6, c7, be, c, bf, bg, B, c8, c9, da, bh, db, ay, dc int32
	var C, bi, bj, dd, de, df, bk, j, dg, bl, dh, bm, di, dj, h, az int32
	var bn, bo, bp, dk, dl, bq, dm, dn, do, s, br, dp, dq, aA, aB, bs int32
	var bt, bu, bv, D, t, bw, bx, by, g, bz, bA, bB, bC, bD, bE, dr int32
	var bF, ds, bG, dt, du, d, bH, bI, dv, aC, dw, E, bJ, bK, dx, dy int32
	var dz, bL, i, bM, dA, dB, bN, dC, dD, dE, u, bO, dF, dG, aD, aE int32
	var bP, bQ, bR, bS, F, v, bT, bU, bV, G, bW, bX, bY, bZ, b0, b1 int32
	var dH, dI, R, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, S int32
	var H, T, U, V, ce, cf, W, X, Y, Z, cg, ch, I, n, aa, ci int32
	var cj, ck, aF, dJ, ab, aG, aH, cl, J, cm, cn, aI, co, o, p, cp int32
	var cq, cr, dK, K, aJ, L, cs, ct, cu, k, ac, cv, cw, ad, cx, cy int32
	var ae, cz, cA, N, af, dL, dM, dN, ag, cB, cC, ah, cD, cE, ai, cF int32
	var cG, cH, O int32
	var dO, dP int64
	_, _ = cN, dN
	aK = 0
	cI = m.G0
	b = cI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	if l3 == aK {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto t
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29282
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, Q+107279, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	cH = m.G1
	Fn8167(m, cH+11172, 310, cH+1010)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC
	if cC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, af+107279, b+32)
	a = m.M
	goto d
ad:
	N = r + 2
	goto b
ae:
	N = r + 3
	goto b
af:
	N = l2 + as
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f != 0 {
		goto ah
	}
	a0 = m.G1
	Fn8167(m, a0+11172, 311, a0+1010)
	a = m.M
	k = 0
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		O = k
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		O = k
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		O = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = k
	goto f
x:
	aT = 3
	aU = l2 & aT
	if aU == aT {
		au = l2
		goto ai
	}
	ar = b + 80 + l2<<2
	as = 0
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cQ == 0 {
		goto af
	}
	at = as + 1
	if aU^at != 3 {
		ar = ar + 4
		as = at
		goto aj
	}
	au = l2 + at
ai:
	if uint32(l2) < 3 {
		goto g
	}
	q = b + 80 + au<<2
	r = au
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if cR == 0 {
		N = r
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cS != 0 {
		goto al
	}
	N = r + 1
	goto b
aa:
	aq = 0
	cO = m.G1
	cP = Fn8404(m, l3, aM, b+64, aq, b+80, l2, P, cO+11188, aq)
	a = m.M
	if cP < aq {
		goto d
	}
	goto x
t:
	if l2 != 3 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto g
u:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = 0
	cJ = m.G1
	cK = Fn8404(m, l3, aM, b+64, am, b+80, l2, P, cJ+11188, am)
	a = m.M
	if cK < am {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto u
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto v
al:
	cT = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cT == 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cU == 0 {
		goto ae
	}
	aV = r + 4
	if aV != 3 {
		q = q + 16
		r = aV
		goto ak
	}
	goto g
ah:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w < 1073741824 {
		goto as
	}
	cZ = m.G5
	if f != cZ {
		goto m
	}
y:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
at:
	bd = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	be = 0
	c = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483646), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c != 0 {
		goto au
	}
	o = 313
	p = be
a:
	cp = m.G1
	Fn8167(m, cp+11172, o, cp+1010)
	a = m.M
	cq = 0
	cr = p
av:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	K = cq
	aJ = dK
	L = cr
aw:
	if 1073741823 < aJ {
		goto A
	}
	cs = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if L == 0 {
		k = K
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		k = K
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		k = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = K
	goto c
m:
	x = 312
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[74])))
	l = Fn8159(m, c3)
	a = m.M
	if l != 0 {
		goto ax
	}
	o = x
	p = 0
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c0 = m.G5
	if f == c0 {
		goto y
	}
	goto m
B:
	c1 = m.G5
	if f == c1 {
		goto y
	}
	goto m
ax:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c5 = m.G32
	if c4 == c5 {
		goto ay
	}
	y = l
	a5 = b + 68
	ax = 0
	a6 = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	z = Fn8160(m, y, a5, a6, 0)
	a = m.M
	Fn8127(m, ax)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	A = 0
	if z == A {
		o = x
		p = A
		goto a
	}
	a9 = 0
	Fn8201(m, z, a9, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		o = x
		p = A
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		o = x
		p = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = x
	p = A
	goto a
ay:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a1 + 1
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	y = av
	a5 = b + 64
	ax = aw
	a6 = 3
	goto az
au:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B < 1073741824 {
		goto aC
	}
	c8 = m.G5
	if c != c8 {
		goto n
	}
E:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		k = cm
		goto c
	}
	aI = m.G5
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = co
	K = aI
	aJ = co
	L = aI
	goto aw
n:
	bh = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
	ay = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, db, ay, dc)
	a = m.M
	if C == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		j = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bi + 1
	j = C
F:
	dg = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[77])))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bm == 0 {
		goto aE
	}
	di = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, j, bl)
	a = m.M
	h = di
aF:
	if h != 0 {
		goto aG
	}
	az = 0
	S = az
	H = j
	T = az
	U = az
	V = 314
G:
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto H
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if S == 0 {
		I = T
		n = U
		aa = V
		goto o
	}
	W = S
	X = T
	Y = U
	Z = V
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		I = X
		n = Y
		aa = Z
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		I = X
		n = Y
		aa = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	I = X
	n = Y
	aa = Z
o:
	if n == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ck = m.G1
	Fn8167(m, ck+11172, aa, ck+1010)
	a = m.M
	if I != 0 {
		aF = I
		goto I
	}
	J = 0
h:
	cq = J
	cr = c
	goto av
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c9 = m.G5
	if c == c9 {
		goto E
	}
	goto n
J:
	da = m.G5
	if c == da {
		goto E
	}
	goto n
q:
	o = 314
	p = c
	goto a
aD:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aI
	}
	dd = m.G20
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bj, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bk = Fn8170(m, ay)
	a = m.M
	if bk == 0 {
		goto q
	}
	j = bk
	goto F
aE:
	dj = m.Env.PyObject_GetAttr(m, j, bl)
	a = m.M
	h = dj
	goto aF
K:
	if 1073741823 < aG {
		J = ab
		goto h
	}
	cl = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl
	if cl != 0 {
		J = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	J = ab
	goto h
I:
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ab = 0
	aG = dJ
	aH = aF
	goto K
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G9
	dl = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[78])))
	if bp == dk {
		goto aJ
	}
	dm = m.G10
	if bp != dm {
		goto aK
	}
aJ:
	dn = Fn8438(m, c, bq)
	a = m.M
	s = dn
aL:
	if s != 0 {
		goto aM
	}
	br = 0
	W = h
	X = br
	Y = br
	Z = 314
	goto aH
aK:
	do = m.Env.PyObject_GetItem(m, c, bq)
	a = m.M
	s = do
	goto aL
aM:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dq = m.G32
	if dp == dq {
		goto aN
	}
	D = h
	t = 0
	bw = b + 68
	bx = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	by = 0
	g = Fn8160(m, D, bw, bx, by)
	a = m.M
	if t == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if g == 0 {
		goto q
	}
	dr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[79])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bG == 0 {
		goto aP
	}
	dt = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, g, bF)
	a = m.M
	d = dt
aQ:
	if d == 0 {
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aR:
	bI = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[75])))
	aC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80])))
	dw = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aC, dw)
	a = m.M
	if E == 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		i = E
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ + 1
	i = E
P:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = m.G9
	dB = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81])))
	if bM == dA {
		goto aT
	}
	dC = m.G10
	if bM != dC {
		goto aU
	}
aT:
	dD = Fn8438(m, c, bN)
	a = m.M
	u = dD
aV:
	bO = 315
	if u != 0 {
		goto aW
	}
	S = d
	H = d
	T = g
	U = i
	V = bO
	goto G
aN:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs + 1
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bt {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
aY:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto Q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	D = aA
	t = aB
	bw = b + 64
	bx = 3
	goto aO
aP:
	du = m.Env.PyObject_GetAttr(m, g, bF)
	a = m.M
	d = du
	goto aQ
R:
	S = d
	H = d
	T = g
	U = 0
	V = cd
	goto G
S:
	cd = 315
	goto R
O:
	cc = m.G1
	Fn8167(m, cc+11172, 315, cc+1010)
	a = m.M
	aF = g
	goto I
aS:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aZ
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bK, dy)
	a = m.M
	if dz == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bL = Fn8170(m, aC)
	a = m.M
	if bL == 0 {
		goto S
	}
	i = bL
	goto P
aU:
	dE = m.Env.PyObject_GetItem(m, c, bN)
	a = m.M
	u = dE
	goto aV
aW:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G32
	if dF == dG {
		goto a0
	}
	F = i
	v = 0
	bT = b + 68
	bU = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bV = 0
	G = Fn8160(m, F, bT, bU, bV)
	a = m.M
	if v == bV {
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto s
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if G == 0 {
		cd = bO
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	R = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if R == 0 {
		goto O
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca <= 1073741823 {
		goto a2
	}
	J = g
	goto h
a0:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
a3:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ + 1
a4:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	F = aD
	v = aE
	bT = b + 64
	bU = 2
	goto a1
a2:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	ab = g
	aG = cb
	aH = g
	goto K
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a1, dc, ad, a2, aH, a3, aI, a4, dd, de, aJ, a5, aK, a6 int32
	var ae, df, dg, dh, di, dj, a7, aL, aM, a8, dk, a9, ba, aN, B, C int32
	var dl, dm, dn, do, bb, dp, bc, D, E, dq, bd, dr, ds, d, dt, be int32
	var du, bf, dv, dw, c, dx, bg, dy, bh, dz, dA, e, af, dB, bi, dC int32
	var bj, dD, dE, f, K, bk, dF, aO, dG, L, bl, bm, dH, dI, dJ, bn int32
	var p, dK, bo, dL, bp, dM, dN, u, ag, bq, dO, dP, aP, aQ, br, bs int32
	var bt, bu, N, F, bv, bw, g, bx, by, bz, bA, G, dQ, dR, bB, O int32
	var bC, bD, ah, bE, bF, q, r, bG, dS, aR, dT, P, bH, bI, dU, dV int32
	var dW, bJ, v, dX, bK, dY, bL, dZ, d0, w, bM, bN, bO, d1, d2, aS int32
	var aT, bP, bQ, bR, bS, H, bT, Q, bU, s, bV, bW, bX, bY, d3, d4 int32
	var bZ, R, b0, b1, ai, b2, b3, y, z, b4, d5, aU, d6, S, b5, b6 int32
	var d7, d8, d9, b7, x, ea, b8, eb, b9, ec, ed, t, ca, cb, aV, I int32
	var cc, T, ee, ef, aW, aX, cd, ce, cf, cg, U, J, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aj, cx, cy, cz int32
	var cA, cB, aY, aZ, a0, cC, ak, V, al, am, an, ao, ap, aq, ar, cD int32
	var cE, as, at, au, av, aw, ax, ay, az, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, h, i, j, k, l, n, o, cP, W, aA, X, Y, aB int32
	var Z, aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, A, aC int32
	var c2, c3, aD, c4, c5, ab, aE, eg, eh, ei, aF, c6, c7, aG, c8, c9 int32
	var da, ac int32
	var ej int64
	_, _ = dh, ei
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a1 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto x
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto y
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 52565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 29282
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+107279, b)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
i:
	da = m.G1
	Fn8677(m, da+52546, 826, da+1614)
	a = m.M
	ac = 0
e:
	m.G0 = b + 80
	return ac
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 52565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 29282
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+107279, b+32)
	a = m.M
	goto c
aa:
	ab = B + 2
	goto b
ab:
	ab = B + 3
	goto b
f:
	dp = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bd == 0 {
		goto ac
	}
	dr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, E, bc)
	a = m.M
	d = dr
ad:
	if d == 0 {
		goto g
	}
	dt = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[86])))
	du = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bf == 0 {
		goto ae
	}
	dv = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, E, be)
	a = m.M
	c = dv
af:
	if c == 0 {
		goto ag
	}
	dx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bh == 0 {
		goto ah
	}
	dz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, D, bg)
	a = m.M
	e = dz
ai:
	if e != 0 {
		goto aj
	}
	af = 0
	h = af
	i = d
	j = af
	k = af
	l = c
	n = 829
	o = af
a:
	cP = m.G1
	Fn8677(m, cP+52546, n, cP+1614)
	a = m.M
	W = h
	aA = i
	X = j
	Y = k
	aB = l
	Z = 0
	aa = o
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if X == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if W == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if Y == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aa == 0 {
		A = Z
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		A = Z
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1
	if c1 != 0 {
		A = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	A = Z
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto m
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = A
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c4 {
		ac = A
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	if c5 != 0 {
		ac = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = A
	goto e
B:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aN = l2
		goto al
	}
	aL = l2
	aM = b + 56 + l2<<2
	a8 = a7
am:
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if dk == 0 {
		ab = aL
		goto b
	}
	a9 = aL + 1
	ba = a8 + -1
	if ba != 0 {
		aL = a9
		aM = aM + 4
		a8 = ba
		goto am
	}
	aN = a9
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aN
	C = b + 56 + aN<<2
an:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		ab = B
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto ao
	}
	ab = B + 1
	goto b
X:
	di = m.G1
	dj = Fn8778(m, l3, a2, b+64, b+56, l2, ad, di+52565)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto B
x:
	if l2 != 2 {
		goto Z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto f
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dd = m.G1
	de = Fn8778(m, l3, a2, b+64, b+56, l2, ad, dd+52565)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto y
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto ab
	}
	bb = B + 4
	if bb != 2 {
		B = bb
		C = C + 16
		goto an
	}
	goto f
ac:
	ds = m.Env.PyObject_GetAttr(m, E, bc)
	a = m.M
	d = ds
	goto ad
C:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	h = cH
	i = cK
	j = cL
	k = cM
	l = cN
	n = cO
	o = cI
	goto a
D:
	cF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cF {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cG
	if cG != 0 {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cH = as
	cI = az
	cJ = at
	cK = au
	cL = av
	cM = aw
	cN = ax
	cO = ay
	goto C
n:
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if al == 0 {
		h = ak
		i = am
		j = an
		k = ao
		l = ap
		n = aq
		o = ar
		goto a
	}
	as = ak
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	goto D
o:
	cC = 0
	h = f
	i = d
	j = e
	k = cC
	l = c
	n = 830
	o = cC
	goto a
p:
	h = r
	i = q
	j = e
	k = g
	l = c
	n = aZ
	o = a0
	goto a
q:
	aZ = 834
	a0 = aY
	goto p
F:
	h = r
	i = q
	j = cB
	k = g
	l = cz
	n = cA
	o = s
	goto a
r:
	cz = z
	cA = 838
	cB = y
	goto F
G:
	ak = r
	V = t
	al = cy
	am = q
	an = y
	ao = g
	ap = z
	aq = 838
	ar = s
	goto n
at:
	if ag <= 1073741823 {
		goto au
	}
	cv = 0
	h = f
	i = d
	j = e
	k = cv
	l = c
	n = 830
	o = cv
	goto a
g:
	cu = m.G1
	Fn8677(m, cu+52546, 828, cu+1614)
	a = m.M
	A = 0
	goto h
ae:
	dw = m.Env.PyObject_GetAttr(m, E, be)
	a = m.M
	c = dw
	goto af
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
ah:
	dA = m.Env.PyObject_GetAttr(m, D, bg)
	a = m.M
	e = dA
	goto ai
aj:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[86])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto av
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, D, bi)
	a = m.M
	f = dD
aw:
	if f != 0 {
		goto ax
	}
	K = 0
	ak = K
	V = e
	al = K
	am = d
	an = K
	ao = K
	ap = c
	aq = 829
	ar = K
	goto n
av:
	dE = m.Env.PyObject_GetAttr(m, D, bi)
	a = m.M
	f = dE
	goto aw
ax:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[87])))
	aO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[88])))
	dG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aO, dG)
	a = m.M
	if L == 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		p = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	p = L
H:
	dK = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[89])))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bp == 0 {
		goto az
	}
	dM = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, p, bo)
	a = m.M
	u = dM
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto I
	}
	bq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = m.G32
	if dO == dP {
		goto aB
	}
	N = u
	F = 0
	bv = b + 68
	bw = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	g = Fn8663(m, N, bv, bw)
	a = m.M
	if F == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if g == 0 {
		goto o
	}
	G = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[90])))
	bB = Fn8839(m, g, dR)
	a = m.M
	if G <= bB {
		goto aD
	}
	h = f
	i = d
	j = e
	k = g
	l = c
	n = 831
	o = G
	goto a
ay:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dH = m.G20
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bm, dI)
	a = m.M
	if dJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn8673(m, aO)
	a = m.M
	if bn == 0 {
		goto o
	}
	p = bn
	goto H
az:
	dN = m.Env.PyObject_GetAttr(m, p, bo)
	a = m.M
	u = dN
	goto aA
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	N = aP
	F = aQ
	bv = b + 64
	bw = 3
	goto aC
aD:
	if bB != 0 {
		goto aH
	}
	q = d
	r = f
t:
	bG = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aR, dT)
	a = m.M
	if P == 0 {
		goto aI
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		v = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
	v = P
L:
	dX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[89])))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bL == 0 {
		goto aJ
	}
	dZ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	w = dZ
aK:
	if w != 0 {
		goto aL
	}
	bM = 0
	ak = r
	V = v
	al = bM
	am = q
	an = e
	ao = g
	ap = c
	aq = 834
	ar = bM
	goto n
aH:
	O = m.Env.PyNumber_InPlaceFloorDivide(m, d, g)
	a = m.M
	if O == 0 {
		h = f
		i = d
		j = e
		k = g
		l = c
		n = 832
		o = G
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	ah = m.Env.PyNumber_InPlaceFloorDivide(m, f, g)
	a = m.M
	if ah == 0 {
		h = f
		i = O
		j = e
		k = g
		l = c
		n = 833
		o = G
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		q = O
		r = ah
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		q = O
		r = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = O
	r = ah
	goto t
aI:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aM
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bI, dV)
	a = m.M
	if dW == 0 {
		aY = G
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bJ = Fn8673(m, aR)
	a = m.M
	if bJ == 0 {
		aY = G
		goto q
	}
	v = bJ
	goto L
aJ:
	d0 = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	w = d0
	goto aK
aL:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aN
	}
	H = 0
	bT = -2147483646
	Q = w
	bU = b + 68
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	s = Fn8663(m, Q, bU, bT)
	a = m.M
	if H == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if s != 0 {
		goto aP
	}
	aY = 0
	goto q
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	H = aT
	bT = 3
	Q = aS
	bU = b + 64
	goto aO
aP:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
	bZ = Fn8839(m, s, d4)
	a = m.M
	if !(0 <= bZ) {
		aZ = 835
		a0 = s
		goto p
	}
	if bZ != 0 {
		goto aS
	}
	y = e
	z = c
v:
	b4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[87])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aU, d6)
	a = m.M
	if S == 0 {
		goto aT
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		x = S
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b5 + 1
	x = S
Q:
	ea = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[92])))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b9 == 0 {
		goto aU
	}
	ec = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, x, b8)
	a = m.M
	t = ec
aV:
	if t != 0 {
		goto aW
	}
	as = r
	at = x
	au = q
	av = y
	aw = g
	ax = z
	ay = 838
	az = s
	goto D
aS:
	R = m.Env.PyNumber_InPlaceFloorDivide(m, e, s)
	a = m.M
	if R == 0 {
		aZ = 836
		a0 = s
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	ai = m.Env.PyNumber_InPlaceFloorDivide(m, c, s)
	a = m.M
	if ai == 0 {
		cz = c
		cA = 837
		cB = R
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		y = R
		z = ai
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		y = R
		z = ai
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = R
	z = ai
	goto v
aT:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aX
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b6, d8)
	a = m.M
	if d9 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b7 = Fn8673(m, aU)
	a = m.M
	if b7 == 0 {
		goto r
	}
	x = b7
	goto Q
aU:
	ed = m.Env.PyObject_GetAttr(m, x, b8)
	a = m.M
	t = ed
	goto aV
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	aV = 0
	I = Fn8794(m, q, y, aV)
	a = m.M
	if I == aV {
		cy = aV
		goto G
	}
	cc = 0
	T = Fn8794(m, r, z, cc)
	a = m.M
	if T == 0 {
		cy = I
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G32
	if ee == ef {
		goto aY
	}
	U = t
	J = cc
	ch = b + 68
	ci = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	cj = Fn8663(m, U, ch, ci)
	a = m.M
	if J == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	if cj == 0 {
		goto r
	}
	W = r
	aA = q
	X = y
	Y = g
	aB = z
	Z = cj
	aa = s
	goto ak
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cd + 1
a0:
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ce {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ce + 1
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	U = aW
	J = aX
	ch = b + 64
	ci = 3
	goto aZ
au:
	cw = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	aj = 0
	cx = 830
	if cw != 0 {
		h = f
		i = d
		j = e
		k = aj
		l = c
		n = cx
		o = aj
		goto a
	}
	cH = f
	cI = aj
	cJ = p
	cK = d
	cL = e
	cM = aj
	cN = c
	cO = cx
	goto C
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ci, c, cj, af, ag, az, ah, ck, cl, y, X, cm, cn, co, Y int32
	var aA, H, aB, Z, aC, cp, aD, aE, I, cq, aa, cr, cs, ct, aF, aG int32
	var cu, aH, aI, aJ, aK, aL, aM, e, aN, cv, t, aO, aP, aQ, u, k int32
	var ab, cw, cx, cy, cz, cA, J, cB, cC, r, aR, aS, cD, cE, cF, cG int32
	var cH, aT, aU, v, aV, K, aW, cI, aX, ai, aY, cJ, aj, aZ, ak, a0 int32
	var cK, a1, al, a2, q, a3, cL, a4, a5, cM, G, am, a6, a7, n, a8 int32
	var a9, ba, bb, bc, l, bd, L, an, be, cN, ac, cO, cP, ad, bf, ao int32
	var cQ, d, bg, ap, aq, ar, cR, cS, cT, b, cU, bh, cV, cW, w, cX int32
	var as, bi, cY, cZ, bj, c0, c1, c2, c3, bk, c4, c5, bl, bm, bn, at int32
	var N, c6, c7, c8, c9, z, da, db, dc, bo, dd, de, bp, bq, br, bs int32
	var O, df, dg, dh, di, A, dj, dk, dl, bt, dm, dn, bu, bv, bw, bx int32
	var P, do, dp, dq, dr, B, ds, dt, du, by, dv, dw, bz, bA, bB, bC int32
	var Q, dx, dy, dz, dA, C, dB, dC, dD, bD, dE, dF, bE, bF, bG, bH int32
	var R, dG, dH, dI, dJ, D, dK, dL, dM, bI, dN, dO, bJ, bK, bL, bM int32
	var S, dP, dQ, dR, dS, E, dT, dU, dV, bN, dW, dX, bO, bP, bQ, dY int32
	var dZ, d0, bR, d1, d2, d3, d4, bS, bT, bU, d5, bV, au, d6, d7, d8 int32
	var bW, bX, d9, ea, j, T, bY, bZ, b0, b1, b2, b3, U, eb, ec, ed int32
	var b4, av, aw, ax, f, g, h, i, b5, b6, b7, b8, b9, ca, cb, cc int32
	var o, p, cd, x, s, F, ce, cf, ae, cg, ch, V, W int32
	var ee int64
	_, _, _, _ = co, cq, ct, cA
	ay = 0
	ci = m.G0
	c = ci - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ay
	cj = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ee
	if l3 == ay {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 3721
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 107899
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aa+107279, c)
	a = m.M
c:
	aM = m.G1
	Fn8953(m, aM+3711, 206, aM+1770)
	a = m.M
	V = 0
	W = c
h:
	m.G0 = W + 80
	return V
e:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if ae == 0 {
		V = x
		W = s
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		V = x
		W = s
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		V = x
		W = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = x
	W = s
	goto h
b:
	cd = m.G1
	Fn8953(m, cd+3711, o, cd+1770)
	a = m.M
	x = 0
	s = c
	F = p
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
L:
	cv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[94])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO < 1 {
		goto M
	}
	aP = t + 16
	aQ = 0
	u = aQ
	k = aQ
N:
	ab = *(*int32)(unsafe.Add(a, uint32(aP+u<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if -1 < cx {
		goto O
	}
	if k != 0 {
		goto P
	}
	n = 0
d:
	a8 = u + 1
	if a8 != aO {
		u = a8
		k = n
		goto N
	}
	if n != 0 {
		goto Q
	}
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		l = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	l = t
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= bd {
		goto R
	}
	ao = 0
S:
	cQ = m.G8
	if ao != 0 {
		goto T
	}
	d = cQ
U:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
V:
	ap = 208
	aq = 0
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
	cT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	b = Fn8946(m, d, l, cR, cS, cT, aq)
	a = m.M
	if b != 0 {
		goto W
	}
	f = d
	g = aq
	h = 0
	i = ap
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if f == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		o = i
		p = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		o = i
		p = e
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		o = i
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
	p = e
	goto b
u:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, Z, 0)
	a = m.M
	if aH != 0 {
		e = aH
		goto r
	}
	aI = 206
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		o = aI
		p = aJ
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	o = aI
	p = aL
	goto b
X:
	if y == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aB = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
	if aC < 1 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cp != 12 {
		goto u
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[99]))) = aE
	I = *(*int32)(unsafe.Add(a, uint32(aD+991316+aE<<2)+2580))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	cq = m.Env.PyObject_Init(m, I, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	e = I
	goto r
o:
	if l2 != 1 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	H = Y
	goto l
p:
	ah = 0
	ck = m.G1
	cl = Fn9114(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, ck+3721, ah)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cl < ah {
		goto X
	}
	if l2 != 0 {
		H = y
		goto l
	}
	if y != 0 {
		H = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 3721
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 107899
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, X+107279, c+32)
	a = m.M
	goto c
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto p
Q:
	ba = m.Env.PyList_AsTuple(m, n)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if ba != 0 {
		l = ba
		goto s
	}
	o = 208
	p = e
	goto b
i:
	am = 208
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		o = am
		p = e
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		o = am
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	o = am
	p = e
	goto b
P:
	cM = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cM {
		n = k
		goto d
	}
	G = k
	goto i
O:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[100])))
	cA = m.Env.PyObject_GetOptionalAttr(m, ab, cz, c+64)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != 0 {
		goto aa
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto f
	}
	if k != 0 {
		goto ab
	}
	n = 0
	goto d
ac:
	if k != 0 {
		q = k
		goto g
	}
	v = m.Env.PyList_New(m, u)
	a = m.M
	if v != 0 {
		goto ad
	}
	o = 208
	p = e
	goto b
f:
	if k != 0 {
		G = k
		goto i
	}
	o = 208
	p = e
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	r = Fn8941(m, J, c+68, -2147483647)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if r == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 != 0 {
		goto ac
	}
	cF = m.G1
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+70928)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
ab:
	cC = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cC {
		n = k
		goto d
	}
	G = k
	goto i
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = m.Env.PyList_SetSlice(m, q, a3, a3, r)
	a = m.M
	if cL < 0 {
		G = q
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		n = q
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = q
	goto d
ad:
	if u == 0 {
		q = v
		goto g
	}
	if u == 1 {
		a0 = 0
		goto ae
	}
	aV = 0
	K = aV
	aW = aV
af:
	cI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = t + K
	ai = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	*(*int32)(unsafe.Add(a, uint32(cI+K))) = ai
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	*(*int32)(unsafe.Add(a, uint32(cJ+K+4))) = aj
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
ah:
	ak = aW + 2
	if u&-2 != ak {
		K = K + 8
		aW = ak
		goto af
	}
	if u&1 == 0 {
		q = v
		goto g
	}
	a0 = ak
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a1 = a0 << 2
	al = *(*int32)(unsafe.Add(a, uint32(aP+a1)))
	*(*int32)(unsafe.Add(a, uint32(cK+a1))) = al
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		q = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
	q = v
	goto g
m:
	f = av
	g = 0
	h = aw
	i = ax
	goto a
ai:
	eb = m.G1
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+25552)
	a = m.M
	b4 = 0
	av = b4
	aw = b4
	ax = 208
	goto m
R:
	L = 0
	an = l + 16
	be = bd
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	ac = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if L != 0 {
		goto ak
	}
	ad = ac
x:
	bf = be + -1
	if bf != 0 {
		L = ad
		an = an + 4
		be = bf
		goto aj
	}
	ao = ad
	goto S
ak:
	cO = m.Env.PyType_IsSubtype(m, L, ac)
	a = m.M
	if cO != 0 {
		ad = L
		goto x
	}
	cP = m.Env.PyType_IsSubtype(m, ac, L)
	a = m.M
	if cP == 0 {
		goto ai
	}
	ad = ac
	goto x
T:
	d = ao
	goto U
W:
	cU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[94])))
	if l == bh {
		goto al
	}
	cV = m.G1
	cW = m.Env.PyDict_SetItemString(m, b, cV+89379, bh)
	a = m.M
	if cW < 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
al:
	w = m.Env.PyList_New(m, int32(1))
	a = m.M
	if w == 0 {
		f = d
		g = aq
		h = b
		i = 209
		goto a
	}
	cX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		bj = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101])))
	bj = cZ
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = m.G9
	c3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[102])))
	if c1 != c2 {
		goto an
	}
	c4 = m.Env.PyDict_SetItem(m, b, bk, w)
	a = m.M
	bl = c4
ao:
	if 0 <= bl {
		goto ap
	}
	f = d
	g = w
	h = b
	i = 209
	goto a
an:
	c5 = m.Env.PyObject_SetItem(m, b, bk, w)
	a = m.M
	bl = c5
	goto ao
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	at = 0
	N = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	z = Fn8937(m, N+859944, at, c6, at, c7, c8, c9)
	a = m.M
	if z == 0 {
		f = d
		g = at
		h = b
		i = 210
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = m.G9
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
	if da != db {
		goto aq
	}
	dd = m.Env.PyDict_SetItem(m, b, bo, z)
	a = m.M
	bp = dd
ar:
	if 0 <= bp {
		goto as
	}
	f = d
	g = z
	h = b
	i = 210
	goto a
aq:
	de = m.Env.PyObject_SetItem(m, b, bo, z)
	a = m.M
	bp = de
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bs = 0
	O = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	A = Fn8937(m, O+859960, bs, df, e, dg, dh, di)
	a = m.M
	if A == 0 {
		f = d
		g = bs
		h = b
		i = 212
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G9
	dl = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[109])))
	if dj != dk {
		goto at
	}
	dm = m.Env.PyDict_SetItem(m, b, bt, A)
	a = m.M
	bu = dm
au:
	if 0 <= bu {
		goto av
	}
	f = d
	g = A
	h = b
	i = 212
	goto a
at:
	dn = m.Env.PyObject_SetItem(m, b, bt, A)
	a = m.M
	bu = dn
	goto au
av:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bx = 0
	P = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[110])))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[104])))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[111])))
	B = Fn8937(m, P+859976, bx, do, e, dp, dq, dr)
	a = m.M
	if B == 0 {
		f = d
		g = bx
		h = b
		i = 214
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G9
	du = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[112])))
	if ds != dt {
		goto aw
	}
	dv = m.Env.PyDict_SetItem(m, b, by, B)
	a = m.M
	bz = dv
ax:
	if 0 <= bz {
		goto ay
	}
	f = d
	g = B
	h = b
	i = 214
	goto a
aw:
	dw = m.Env.PyObject_SetItem(m, b, by, B)
	a = m.M
	bz = dw
	goto ax
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bC = 0
	Q = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	C = Fn8937(m, Q+859992, bC, dx, e, dy, dz, dA)
	a = m.M
	if C == 0 {
		f = d
		g = bC
		h = b
		i = 216
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = m.G9
	dD = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[115])))
	if dB != dC {
		goto az
	}
	dE = m.Env.PyDict_SetItem(m, b, bD, C)
	a = m.M
	bE = dE
aA:
	if 0 <= bE {
		goto aB
	}
	f = d
	g = C
	h = b
	i = 216
	goto a
az:
	dF = m.Env.PyObject_SetItem(m, b, bD, C)
	a = m.M
	bE = dF
	goto aA
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	bH = 0
	R = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[116])))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[117])))
	D = Fn8937(m, R+860008, bH, dG, e, dH, dI, dJ)
	a = m.M
	if D == 0 {
		f = d
		g = bH
		h = b
		i = 218
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = m.G9
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[118])))
	if dK != dL {
		goto aC
	}
	dN = m.Env.PyDict_SetItem(m, b, bI, D)
	a = m.M
	bJ = dN
aD:
	if 0 <= bJ {
		goto aE
	}
	f = d
	g = D
	h = b
	i = 218
	goto a
aC:
	dO = m.Env.PyObject_SetItem(m, b, bI, D)
	a = m.M
	bJ = dO
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bM = 0
	S = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[119])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[97])))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120])))
	E = Fn8937(m, S+860024, bM, dP, e, dQ, dR, dS)
	a = m.M
	if E == 0 {
		f = d
		g = bM
		h = b
		i = 220
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = m.G9
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	if dT != dU {
		goto aF
	}
	dW = m.Env.PyDict_SetItem(m, b, bN, E)
	a = m.M
	bO = dW
aG:
	if 0 <= bO {
		goto aH
	}
	f = d
	g = E
	h = b
	i = 220
	goto a
aF:
	dX = m.Env.PyObject_SetItem(m, b, bN, E)
	a = m.M
	bO = dX
	goto aG
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = m.G9
	d0 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[122])))
	if dY != dZ {
		goto aI
	}
	d1 = m.G5
	d2 = m.Env.PyDict_SetItem(m, b, bR, d1)
	a = m.M
	bS = d2
aJ:
	bT = 0
	if bT <= bS {
		goto aK
	}
	f = d
	g = bT
	h = b
	i = 222
	goto a
aI:
	d3 = m.G5
	d4 = m.Env.PyObject_SetItem(m, b, bR, d3)
	a = m.M
	bS = d4
	goto aJ
aK:
	bU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	bV = c + 64 | 4
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[123])))
	if au != d6 {
		goto aL
	}
	bW = 24
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(d+bW)))
	if bX == 0 {
		goto F
	}
	d9 = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, bV, -2147483645, 0)
	a = m.M
	j = d9
aN:
	if j == 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= U {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		x = j
		s = c
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	s = c
	F = e
	goto e
F:
	ea = m.Env.PyObject_VectorcallDict(m, d, bV, int32(-2147483645), int32(0))
	a = m.M
	j = ea
	goto aN
aL:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if d7&8 == 0 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bW = d8
	goto aM
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, cV, b, d, aM, aN, f, aO, aP, cW, aj, ak, aQ, aR, aS, cX int32
	var cY, h, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, T, a3, U, cZ int32
	var c0, c1, c, al, a4, c2, am, c3, I, a5, a6, c4, c5, c6, a7, an int32
	var J, ao, a8, a9, ba, c7, c8, V, c9, da, bb, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, K, bc, bd, dm, ap, dn, L, be, bf, do int32
	var dp, dq, bg, i, dr, ds, W, aq, bh, bi, bj, bk, bl, N, bm, bn int32
	var dt, X, bo, bp, ar, bq, br, bs, q, bt, l, du, bu, dv, dw, bv int32
	var dx, dy, dz, dA, bw, as, Y, bx, by, bz, bA, D, dB, at, r, dC int32
	var bB, au, bC, av, bD, dD, Z, s, t, bE, dE, aw, dF, O, bF, bG int32
	var dG, dH, dI, bH, j, dJ, bI, dK, bJ, dL, dM, e, bK, bL, bM, u int32
	var bN, bO, k, bP, bQ, n, dN, bR, dO, dP, bS, dQ, dR, dS, dT, bT int32
	var P, bU, bV, bW, bX, bY, bZ, b0, aa, b1, b2, b3, b4, b5, b6, ax int32
	var v, w, x, Q, dU, dV, dW, ay, ab, dX, o, dY, dZ, az, aA, b7 int32
	var b8, b9, ca, R, aB, cb, cc, y, cd, ce, aC, E, cf, cg, ch, ci int32
	var cj, aD, ck, cl, aE, cm, cn, aF, co, cp, aG, aH, aI, aJ, aK, cq int32
	var S, d0, d1, F, cr, cs, ct, cu, d2, d3, cv, cw, cx, z, A, B int32
	var ac, cy, cz, ad, ae, G, H, aL, af, cA, cB, cC, cD, ag, cE, cF int32
	var cG, cH, cI, g, ah, cJ, cK, cL, cM, cN, cO, cP, ai, d4, d5, d6 int32
	var cQ, cR, cS, cT, cU, C int32
	var d7 int64
	_, _ = c1, d6
	p = 0
	cV = m.G0
	b = cV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		C = p
		goto c
	}
	aM = 1
	if aM < l2 {
		goto ac
	}
	aN = aM
ad:
	f = m.Env.PyTuple_FromArray(m, l1+4, aN+-1)
	a = m.M
	if f != 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		C = p
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		cP = p
		goto q
	}
	C = p
c:
	m.G0 = b + 80
	return C
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	cU = m.G1
	Fn9547(m, cU+5395, 170, cU+3069)
	a = m.M
	C = p
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 107899
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ai+107279, b+32)
	a = m.M
	goto b
q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = cP
	goto c
ae:
	cW = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	if l3 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto b
	}
	if aj == 0 {
		goto u
	}
	if l2 == 0 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
af:
	aR = 1
	if l2 < aR {
		goto ah
	}
	aS = aR
ai:
	cX = m.G1
	cY = Fn9599(m, l3, l1+l2<<2, b+56, d, b+52, aS, aj, cX+5403, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cY < 0 {
		goto aj
	}
	if 0 < l2 {
		c = h
		goto g
	}
	aT = (1 - l2) & 7
	if aT == 0 {
		aY = l2
		goto ak
	}
	aU = l2
	aV = aT
al:
	if h == 0 {
		goto t
	}
	aW = aU + 1
	aX = aV + -1
	if aX != 0 {
		aU = aW
		aV = aX
		goto al
	}
	aY = aW
ak:
	if uint32(l2+6) < 7 {
		c = h
		goto g
	}
	aZ = aY + -1
am:
	if h == 0 {
		goto t
	}
	a0 = aZ + 8
	if a0 != 0 {
		aZ = a0
		goto am
	}
	c = h
g:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	a4 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[126])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if I == al {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	J = I
ap:
	ao = 0
	a8 = m.Env.PySequence_Contains(m, J, c)
	a = m.M
	if ao <= a8 {
		goto aq
	}
	z = 0
	A = ao
	B = 174
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	G = z
	H = A
	aL = B
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	if G == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	cI = m.G1
	Fn9547(m, cI+5395, aL, cI+3069)
	a = m.M
	g = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto w
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		C = g
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		C = g
		goto c
	}
	cP = g
	goto q
ac:
	aN = l2
	goto ad
u:
	if l2 < 1 {
		goto ar
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	c = T
	goto g
ah:
	aS = l2
	goto ai
aj:
	if h == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 107899
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, U+107279, b)
	a = m.M
	goto b
f:
	G = ad
	H = 0
	aL = ae
	goto v
an:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto x
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a6, c5)
	a = m.M
	if c6 != 0 {
		goto at
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	ad = a7
	ae = 174
	goto f
x:
	an = Fn9556(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if an != 0 {
		J = an
		goto ap
	}
	ad = 0
	ae = 174
	goto f
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if a8 != 1 {
		goto au
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[127])))
	if c8 == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if c9&16 != 0 {
		goto z
	}
	da = m.G33
	if V != da {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	S = c
ax:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[128])))
	F = m.Env.PyUnicode_Concat(m, d1, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cr = 176
	if F != 0 {
		goto ay
	}
	z = 0
	A = ao
	B = cr
	goto d
A:
	cq = 0
	z = cq
	A = cq
	B = 178
	goto d
au:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = dB
az:
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	if r == 0 {
		goto aA
	}
	dC = m.G5
	if r != dC {
		goto aB
	}
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bB != 0 {
		at = bB
		goto az
	}
	au = 0
	Z = au
	s = au
	t = au
aC:
	bE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[125])))
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[129])))
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aw, dF)
	a = m.M
	if O == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		j = O
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	j = O
B:
	dJ = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[130])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bJ == 0 {
		goto aE
	}
	dL = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	e = dL
aF:
	if e != 0 {
		goto aG
	}
	bK = 0
	v = j
	w = bK
	x = bK
e:
	Fn9534(m, v)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	Fn9534(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn9534(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	dU = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = Fn9546(m, D, dV)
	a = m.M
	if dW != 0 {
		goto aH
	}
	aG = Q
	aH = 180
C:
	aI = 0
	aJ = aG
	aK = aH
D:
	Fn9549(m, D, s, Z, t)
	a = m.M
	z = aI
	A = aJ
	B = aK
	goto d
z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[131])))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ap, dn)
	a = m.M
	if L == bc {
		goto aI
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		i = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = be + 1
	i = L
E:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = m.G32
	if dr == ds {
		goto aJ
	}
	bl = 0
	N = i
	bm = -2147483647
	bn = b + 60
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	dt = Fn9545(m, N, bn, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bs = 178
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto aL
	}
	z = 0
	A = ar
	B = bs
	goto d
av:
	db = m.G27
	if V != db {
		goto aM
	}
	dc = m.G27
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = de
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K != 0 {
		S = K
		goto ax
	}
	ad = 0
	ae = 176
	goto f
aM:
	df = m.G25
	if V == df {
		dg = m.G25
		dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
		di = m.T0[dh].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = di
		goto G
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[132])))
	dl = m.Env.PyObject_Format(m, c, dk)
	a = m.M
	K = dl
	goto G
aI:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aN
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bf, dp)
	a = m.M
	if dq == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bg = Fn9556(m, ap)
	a = m.M
	if bg == 0 {
		goto A
	}
	i = bg
	goto E
aJ:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bh + 1
aO:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bl = W
	N = aq
	bm = 2
	bn = b + 56
	goto aK
aL:
	bt = 0
	l = m.Env.PyDict_Copy(m, d)
	a = m.M
	if l == bt {
		z = bt
		A = ar
		B = bs
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(du)+64))
	if bu == 0 {
		goto aQ
	}
	dv = m.G1
	dw = m.Env.Py_EnterRecursiveCall(m, dv+14230)
	a = m.M
	if dw != 0 {
		goto I
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, q, f, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		Y = bv
		goto J
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto I
	}
	dy = m.G1
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+53532)
	a = m.M
I:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	G = l
	H = bw
	aL = 178
	goto v
J:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		g = Y
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = Y
	goto a
aQ:
	as = m.Env.PyObject_Call(m, q, f, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if as != 0 {
		Y = as
		goto J
	}
	ad = l
	ae = 178
	goto f
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bD + 1
aS:
	dD = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	Z = r
	s = av
	t = dD
	goto aC
L:
	ax = 0
	v = ax
	w = ax
	x = ax
	goto e
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aT
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bG, dH)
	a = m.M
	if dI == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bH = Fn9556(m, aw)
	a = m.M
	if bH == 0 {
		goto L
	}
	j = bH
	goto B
aE:
	dM = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	e = dM
	goto aF
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	u = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if u == 0 {
		bN = 0
		v = bN
		w = e
		x = bN
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	k = m.Env.PyNumber_Add(m, u, f)
	a = m.M
	if k == 0 {
		v = u
		w = e
		x = 0
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	n = m.Env.PyDict_Copy(m, d)
	a = m.M
	if n == 0 {
		v = 0
		w = e
		x = k
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	if bR == 0 {
		goto aV
	}
	dO = m.G1
	dP = m.Env.Py_EnterRecursiveCall(m, dO+14230)
	a = m.M
	if dP != 0 {
		goto O
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, e, k, n)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		P = bS
		goto P
	}
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto O
	}
	dR = m.G1
	dS = m.G24
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+53532)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	v = n
	w = e
	x = k
	goto e
P:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = Z
	if aa == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t == 0 {
		g = P
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		g = P
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		g = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = P
	goto a
aV:
	bT = m.Env.PyObject_Call(m, e, k, n)
	a = m.M
	if bT == 0 {
		v = n
		w = e
		x = k
		goto e
	}
	P = bT
	goto P
aH:
	ay = m.G1
	Fn9547(m, ay+5395, 180, ay+3069)
	a = m.M
	Fn9548(m, D, b+68, b+76, b+72)
	a = m.M
	ab = 186
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	o = Fn9541(m, dX)
	a = m.M
	if o == 0 {
		aG = Q
		aH = ab
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dZ = m.G32
	if dY == dZ {
		goto aW
	}
	R = o
	aB = 0
	cb = -2147483647
	cc = b + 60
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	y = Fn9545(m, R, cc, cb)
	a = m.M
	Fn9534(m, aB)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aC = 0
	if y == aC {
		aG = aC
		aH = ab
		goto C
	}
	E = m.Env.PyDict_Copy(m, d)
	a = m.M
	if E == 0 {
		aI = y
		aJ = aC
		aK = ab
		goto D
	}
	cf = Fn9610(m, y, f, E)
	a = m.M
	if cf != 0 {
		goto aY
	}
	aI = y
	aJ = E
	aK = ab
	goto D
aW:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	R = az
	aB = aA
	cb = 2
	cc = b + 56
	goto aX
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	Fn9549(m, D, s, Z, t)
	a = m.M
	g = cf
	goto a
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	d2 = m.G12
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	Fn9600(m, d3, F)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	z = cx
	A = cu
	B = cr
	goto d
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c4, b, bf, aH, aI, bg, aJ, bh, aK, bi, c5, c6, bj, c7, ag int32
	var bk, ah, c8, aL, c9, ai, bl, aM, aN, bm, aO, bn, da, aj, bo, D int32
	var db, bp, bq, dc, dd, de, t, df, d, ak, dg, dh, di, br, dj, bs int32
	var dk, dl, c, dm, i, dn, p, bt, do, aP, dp, bu, bv, j, dq, dr int32
	var ds, dt, du, al, bw, bx, dv, E, aQ, by, aR, bz, bA, bB, bC, F int32
	var bD, aS, aT, aU, dw, dx, aV, bE, dy, dz, G, dA, dB, bF, e, bG int32
	var aW, dC, bH, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, am, bI int32
	var dO, dP, k, bJ, dQ, dR, dS, bK, u, bL, bM, dT, dU, dV, q, bN int32
	var dW, dX, an, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, H, b2, ao, b3, n, dY, dZ, d0, b4, f, b5, b6, b7, aX, d1 int32
	var b8, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ap, aY, h, aZ int32
	var ed, b9, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aq, ca, l int32
	var a0, ep, eq, er, cb, es, et, cc, cd, ce, cf, cg, v, a1, a2, a3 int32
	var a4, ch, ci, cj, ck, eu, ev, ew, r, cl, ex, ey, ar, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, ez, a5, a6, a7, a8 int32
	var a9, ba, as, at, w, cA, I, J, K, L, au, N, O, cB, cC, cD int32
	var cE, x, y, z, A, B, P, Q, R, S, T, U, cF, cG, V, av int32
	var s, W, X, cH, cI, cJ, cK, cL, bb, eA, aw, ax, ay, bc, bd, cM int32
	var Y, Z, aa, ab, ac, ad, cN, cO, be, cP, o, g, az, cQ, cR, aA int32
	var cS, cT, aB, cU, cV, cW, aC, eB, eC, eD, aD, cX, cY, aE, cZ, c0 int32
	var aF, c1, c2, c3, ae, af int32
	var eE, eF int64
	var C float64
	_, _, _ = db, de, eD
	aG = 0
	c4 = m.G0
	b = c4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eF
	if l3 == aG {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto l
	}
	if aH == 0 {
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 60038
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	db = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bp = D + 7868
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto aj
	}
	bq = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, D+107279, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	c3 = m.G1
	Fn9793(m, c3+60033, 52, c3+3039)
	a = m.M
	ae = 0
	af = b
f:
	m.G0 = af + 128
	return ae
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	if cY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 60038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aC+107279, b+32)
	a = m.M
	goto l
b:
	df = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[135])))
	dh = m.Env.PyObject_HasAttrWithError(m, ak, dg)
	a = m.M
	switch dh + 1 {
	case 0:
		be = 53
		goto B
	case 1:
		goto al
	default:
	}
	di = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[135])))
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bs == 0 {
		goto am
	}
	dk = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, ak, br)
	a = m.M
	c = dk
an:
	if c != 0 {
		goto ao
	}
	be = 54
B:
	cP = m.G1
	Fn9793(m, cP+60033, be, cP+3039)
	a = m.M
	o = 0
	g = b
g:
	az = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if az == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aA == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aB == 0 {
		ae = o
		af = g
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cU {
		ae = o
		af = g
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cV
	if cV != 0 {
		ae = o
		af = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ae = o
	af = g
	goto f
w:
	switch l2 + -2 {
	case 0:
		aM = aG
		goto C
	case 1:
		goto ap
	default:
		goto ag
	}
x:
	c5 = m.G1
	c6 = Fn9895(m, l3, l1+l2<<2, b+96, b+64, l2, aH, c5+60038)
	a = m.M
	if c6 < 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj != 0 {
		ah = bj
		goto aq
	}
	c7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[136])))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = ag
aq:
	if 1 < uint32(l2) {
		t = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c8 == 0 {
		cW = l2
		goto A
	}
	aL = l2 + 1
	if aL == 2 {
		t = ah
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if c9 == 0 {
		cW = aL
		goto A
	}
	t = ah
	goto b
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto x
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto y
af:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto z
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aM != 0 {
		t = aM
		goto b
	}
	da = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[136])))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	t = aj
	goto b
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aM = ai
	goto C
ah:
	bp = D + 8549
	goto ai
aj:
	bq = 2
	goto ak
q:
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		o = ac
		g = ad
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		o = ac
		g = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = ac
	g = ad
	goto g
h:
	if Y == 0 {
		o = Z
		g = aa
		goto g
	}
	ab = Y
	ac = Z
	ad = aa
	goto q
D:
	if 1073741823 < bc {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	cM = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM
	if cM != 0 {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	Y = aw
	Z = ax
	aa = ay
	goto h
E:
	eA = *(*int32)(unsafe.Add(a, uint32(bb)))
	aw = cK
	ax = 0
	ay = cL
	bc = eA
	bd = bb
	goto D
i:
	if s == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cJ = m.G1
	Fn9793(m, cJ+60033, av, cJ+3039)
	a = m.M
	if X != 0 {
		cK = V
		cL = W
		bb = X
		goto E
	}
	ab = V
	ac = 0
	ad = W
	goto q
s:
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = P
	av = Q
	s = R
	W = S
	X = T
	goto i
c:
	if B == 0 {
		V = x
		av = y
		s = z
		W = b
		X = A
		goto i
	}
	P = x
	Q = y
	R = z
	S = b
	T = A
	U = B
	goto s
F:
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	if O == 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cD {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	if cE != 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = I
	y = J
	z = K
	A = L
	B = N
	goto c
t:
	if at <= 1073741823 {
		goto az
	}
	Y = as
	Z = w
	aa = b
	goto h
H:
	if a9 == 0 {
		x = a5
		y = a6
		z = a7
		A = a8
		B = ba
		goto c
	}
	I = a5
	J = a6
	K = a7
	L = a8
	au = a9
	N = ba
	O = 0
	goto F
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G33
	if aX != d1 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		h = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	h = c
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G33
	if aZ != ed {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		l = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	l = d
J:
	a0 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	es = *(*int32)(unsafe.Add(a, uint32(h)+8))
	et = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = 25
	ce = 31
	cf = 2
	cg = 7
	v = Fn9905(m, b+96, 5, es+et+54, cc<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg|(cb<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cb)>>(uint(cf)%32))&cg))
	a = m.M
	if v != 0 {
		goto aE
	}
	a1 = 58
	a2 = 0
	a3 = l
	a4 = h
K:
	I = f
	J = a1
	K = a2
	L = c
	au = f
	N = a3
	O = a4
	goto F
L:
	b6 = m.G1
	Fn9793(m, b6+60033, b5, b6+3039)
	a = m.M
	cK = 0
	cL = b
	bb = c
	goto E
d:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[140])))
	b4 = 0
	f = Fn9790(m, d0, b4, b4)
	a = m.M
	if f != 0 {
		goto aA
	}
	b5 = 56
	goto L
M:
	b5 = 55
	goto L
a:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	as = n
	at = dY
	w = c
	goto t
N:
	if b3 != 0 {
		goto d
	}
	n = 0
	goto a
j:
	b3 = int32(uint32(ao) >> 31)
	goto N
u:
	if H == 0 {
		n = p
		goto a
	}
	if E&2 != 0 {
		goto aF
	}
	b2 = H
aG:
	ao = b2
	goto j
v:
	bJ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = Fn9905(m, b+80, 3, dS+58, bK<<25>>31+int32(uint32(bK)>>2)&7)
	a = m.M
	if u != 0 {
		goto aH
	}
	P = e
	Q = 65
	R = k
	S = b
	T = 0
	U = e
	goto s
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = dO - dP
	goto u
al:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[140])))
	bF = 0
	e = Fn9790(m, dB, bF, bF)
	a = m.M
	if e != 0 {
		goto aJ
	}
	be = 63
	goto B
am:
	dl = m.Env.PyObject_GetAttr(m, ak, br)
	a = m.M
	c = dl
	goto an
ao:
	dm = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[142])))
	dn = m.G5
	if i == dn {
		goto O
	}
	p = 0
	if c == i {
		n = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G25
	if bt != do {
		goto aK
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(aP) {
		goto aL
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.F64_lt(C, base.F64_convert_i32_s(dp*(1-aP&3))) == 0 {
		n = p
		goto a
	}
	goto d
k:
	if G < 0 {
		goto M
	}
	b3 = G
	goto N
O:
	dy = m.Env.PyObject_RichCompare(m, c, i, int32(0))
	a = m.M
	dz = Fn9904(m, dy)
	a = m.M
	G = dz
	goto k
aK:
	dv = m.G27
	if bt != dv {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E != aQ {
		goto aM
	}
	F = int32(uint32(E) >> 3)
aN:
	if F == 0 {
		n = p
		goto a
	}
	if F == 1 {
		goto aI
	}
	bD = F<<2 + 8
	aS = F
	aT = c + bD
	aU = i + bD
aO:
	dw = *(*int32)(unsafe.Add(a, uint32(aT)))
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dw - dx
	if uint32(aS) < 2 {
		H = aV
		goto u
	}
	bE = -4
	if aV == 0 {
		aS = aS + -1
		aT = aT + bE
		aU = aU + bE
		goto aO
	}
	H = aV
	goto u
aL:
	if uint64(base.I64_reinterpret_f64(C)<<1) < 18437736874454810624 {
		goto aP
	}
	if base.F64_lt(C, float64(0)) != 0 {
		goto d
	}
	n = p
	goto a
aP:
	bu = aP & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(bu) {
		n = p
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto d
	}
aR:
	bv = 0
	j = m.Env.PyObject_RichCompare(m, c, i, bv)
	a = m.M
	if j == bv {
		goto M
	}
	dq = m.G26
	if j == dq {
		goto P
	}
	dr = m.G14
	if j == dr {
		goto P
	}
	ds = m.G5
	if j != ds {
		goto aS
	}
P:
	dt = m.G26
	al = base.B2i32(j == dt)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		G = al
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		G = al
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	G = al
	goto k
aQ:
	if bu == 0 {
		goto d
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) != 0 {
		n = p
		goto a
	}
	goto aR
aS:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = du
	goto aT
aM:
	by = 3
	aR = E & by
	bz = aQ & by
	if !(uint32(aR) <= uint32(bz)) {
		ao = -1
		goto j
	}
	if !(uint32(bz) <= uint32(aR)) {
		ao = 1
		goto j
	}
	bA = 3
	bB = int32(uint32(E) >> (uint(bA) % 32))
	bC = (bB - int32(uint32(aQ)>>(uint(bA)%32))) * (1 - aR)
	if bC != 0 {
		ao = bC
		goto j
	}
	F = bB
	goto aN
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aU:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = m.G33
	if aW != dC {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		k = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	k = d
	goto v
aV:
	dD = m.G27
	if aW != dD {
		goto aW
	}
	dE = m.G27
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = dG
Q:
	if am != 0 {
		k = am
		goto v
	}
	bI = 0
	P = e
	Q = 66
	R = bI
	S = b
	T = bI
	U = e
	goto s
aW:
	dH = m.G25
	if aW == dH {
		dI = m.G25
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
		dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = dK
		goto Q
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[143])))
	dN = m.Env.PyObject_Format(m, d, dM)
	a = m.M
	am = dN
	goto Q
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	dT = m.G36
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[144])))
	if q != 0 {
		goto aX
	}
	bV = u
	bW = e
aY:
	bX = 0
	a5 = e
	a6 = 65
	a7 = bX
	a8 = bX
	a9 = bV
	ba = bW
	goto H
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		ab = e
		ac = d
		ad = b
		goto q
	}
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	as = e
	at = b1
	w = d
	goto t
aX:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bN + 1
a0:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[145])))
	an = m.Env.PyObject_VectorcallMethod(m, dX, b+96, int32(-2147483645), q)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if an != 0 {
		goto aZ
	}
	bU = 0
	bV = bU
	bW = bU
	goto aY
aF:
	b2 = 0 - H
	goto aG
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	eu = m.G36
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	ew = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[144])))
	if r != 0 {
		goto a1
	}
	ct = v
	cu = f
a2:
	a5 = f
	a6 = 58
	a7 = ct
	a8 = c
	a9 = cu
	ba = 0
	goto H
aC:
	d2 = m.G27
	if aX != d2 {
		goto a3
	}
	d3 = m.G27
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = d5
Y:
	if ap != 0 {
		h = ap
		goto I
	}
	aY = 0
	a1 = 58
	a2 = aY
	a3 = aY
	a4 = aY
	goto K
a3:
	d6 = m.G25
	if aX == d6 {
		d7 = m.G25
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ap = d9
		goto Y
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[143])))
	ec = m.Env.PyObject_Format(m, c, eb)
	a = m.M
	ap = ec
	goto Y
aD:
	ee = m.G27
	if aZ != ee {
		goto a4
	}
	ef = m.G27
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aq = eh
Z:
	if aq != 0 {
		l = aq
		goto J
	}
	ca = 0
	a1 = 59
	a2 = ca
	a3 = ca
	a4 = h
	goto K
a4:
	ei = m.G25
	if aZ == ei {
		ej = m.G25
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aq = el
		goto Z
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[143])))
	eo = m.Env.PyObject_Format(m, d, en)
	a = m.M
	aq = eo
	goto Z
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cx + 1
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	as = f
	at = ez
	w = d
	goto t
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cl + 1
a7:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[145])))
	ar = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), r)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if ar != 0 {
		goto a5
	}
	cs = 0
	ct = cs
	cu = cs
	goto a2
az:
	cA = at + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	aw = as
	ax = w
	ay = b
	bc = cA
	bd = w
	goto D
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aY, c7, ac, aZ, at, a0, au, a1, av, c8, c9, aw, a2, ax int32
	var a3, ad, da, db, dc, ay, dd, de, a4, az, aA, a5, df, a6, a7, aB int32
	var y, z, dg, dh, di, dj, a8, I, a9, k, ba, h, bb, dk, bc, dl int32
	var aC, dm, J, bd, be, dn, do, dp, dq, dr, bf, aD, ds, bg, dt, bh int32
	var du, d, l, bi, bj, dv, aE, dw, K, bk, bl, dx, dy, dz, bm, i int32
	var bn, dA, dB, A, aF, bo, bp, bq, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var br, bs, dK, B, C, bt, bu, dL, dM, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, D, bD, dN, aG, dO, L, bE, bF, dP, dQ, dR, bG, r, bH int32
	var bI, bJ, bK, bL, bM, aH, dS, dT, o, dU, dV, N, O, bN, bO, aI int32
	var aJ, bP, bQ, P, s, ae, af, dW, dX, Q, bR, bS, aK, bT, bU, bV int32
	var bW, aL, dY, dZ, bX, d0, d1, bY, d2, d3, bZ, b0, b1, b2, ag, b3 int32
	var b4, d4, d5, d6, aM, b5, E, b6, b7, b8, d7, d8, j, aN, d9, b9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, ah, ca, cb, cc, cd int32
	var ce, n, cf, el, em, en, cg, R, ch, ci, eo, ep, S, T, cj, ck int32
	var aO, aP, cl, cm, ai, t, U, aj, V, cn, co, cp, cq, cr, aQ, cs int32
	var ct, cu, cv, cw, cx, cy, W, X, Y, Z, cz, cA, ak, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, F, G, p, H, cK, cL, u, v, w, cM int32
	var cN, aR, aS, aT, cO, e, f, g, cP, eq, aU, aV, aW, aX, cQ, al int32
	var am, an, cR, cS, q, x, cT, cU, ao, cV, cW, ap, cX, cY, aa, aq int32
	var er, es, et, ar, cZ, c0, as, c1, c2, c3, ab int32
	var eu, ev, ew, c4, c5 int64
	var ex float64
	_, _ = dc, et
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aY = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	eu = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto f
	}
	if ac == 0 {
		goto u
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto v
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 19968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 29282
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+107279, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	c3 = m.G1
	Fn10121(m, c3+19956, 224, c3+1036)
	a = m.M
	ab = 0
h:
	m.G0 = b + 96
	return ab
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 19968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 29282
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aq+107279, b+32)
	a = m.M
	goto f
ab:
	aa = y + 2
	goto b
ac:
	aa = y + 3
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a9 + 1
ad:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ba = 0
	h = m.Env.PyList_New(m, ba)
	a = m.M
	if h != 0 {
		goto ae
	}
	bb = m.G1
	Fn10121(m, bb+19956, 230, bb+1036)
	a = m.M
	q = ba
	x = I
j:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		ab = q
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		ab = q
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		ab = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = q
	goto h
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aB = l2
		goto af
	}
	az = l2
	aA = b + 64 + l2<<2
	a5 = a4
ag:
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if df == 0 {
		aa = az
		goto b
	}
	a6 = az + 1
	a7 = a5 + -1
	if a7 != 0 {
		az = a6
		aA = aA + 4
		a5 = a7
		goto ag
	}
	aB = a6
af:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = aB
	z = b + 64 + aB<<2
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		aa = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto ai
	}
	aa = y + 1
	goto b
Y:
	ay = 0
	dd = m.G1
	de = Fn10222(m, l3, aZ, b+80, ay, b+64, l2, ac, dd+19968, ay)
	a = m.M
	if de < ay {
		goto f
	}
	goto x
u:
	if l2 != 2 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto i
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = 0
	c8 = m.G1
	c9 = Fn10222(m, l3, aZ, b+80, av, b+64, l2, ac, c8+19968, av)
	a = m.M
	if c9 < av {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto v
ai:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ac
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto ah
	}
	goto i
ae:
	dk = m.G5
	if I != dk {
		d = I
		goto an
	}
	bc = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[148])))
	aC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[149])))
	dm = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aC, dm)
	a = m.M
	if J == 0 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		aD = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
	aD = J
y:
	ds = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bg {
		goto z
	}
	dt = m.G5
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	if bh != 0 {
		goto z
	}
	du = m.G5
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
z:
	d = aD
an:
	l = 0
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aq:
	bj = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[148])))
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[150])))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aE, dw)
	a = m.M
	if K == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		i = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bk + 1
	i = K
A:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G27
	dB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[151])))
	if bn != dA {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aF&1 == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		C = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	C = A
B:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if c != 0 {
		goto au
	}
	e = l
	f = 234
	g = d
a:
	cP = m.G1
	Fn10121(m, cP+19956, f, cP+1036)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = 0
	aV = e
	aW = eq
	aX = g
av:
	if 1073741823 < aW {
		goto F
	}
	cQ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if aV == 0 {
		q = aU
		x = aX
		goto j
	}
	al = aU
	am = aV
	an = aX
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		q = al
		x = an
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		q = al
		x = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = al
	x = an
	goto j
G:
	e = 0
	f = 232
	g = cO
	goto a
ao:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ax
	}
	dn = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.G5
	dq = m.Env.PyErr_GivenExceptionMatches(m, be, do)
	a = m.M
	if dq == 0 {
		cO = dp
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	dr = m.G5
	bf = Fn10124(m, aC)
	a = m.M
	if bf == 0 {
		cO = dr
		goto G
	}
	aD = bf
	goto y
n:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	e = aS
	f = aT
	g = d
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		e = v
		f = w
		g = d
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		e = v
		f = w
		g = d
		goto a
	}
	aR = u
	aS = v
	aT = w
	goto n
d:
	if p == 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto o
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if F == 0 {
		e = G
		f = H
		g = d
		goto a
	}
	u = F
	v = G
	w = H
	goto c
H:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	F = cF
	G = cH
	p = cI
	H = cJ
	goto d
I:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB <= 1073741823 {
		goto ay
	}
	F = 0
	G = l
	p = ak
	H = 234
	goto d
J:
	ak = 0
	goto I
p:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cz {
		F = W
		G = c
		p = Y
		H = Z
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cA
	if cA == 0 {
		cF = W
		cG = X
		cH = c
		cI = Y
		cJ = Z
		goto H
	}
	F = W
	G = c
	p = Y
	H = Z
	goto d
K:
	W = cw
	X = D
	Y = cx
	Z = cy
	goto p
L:
	cv = 0
	cw = cv
	cx = cv
	cy = 235
	goto K
q:
	cf = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	em = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	en = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = Fn10225(m, b+80, 3, en+22, cg<<25>>31+int32(uint32(cg)>>2)&7)
	a = m.M
	if R != 0 {
		goto az
	}
	W = 0
	X = j
	Y = n
	Z = 241
	goto p
k:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto aA
	}
	al = h
	am = c
	an = d
	goto aw
M:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
aB:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[155])))
	j = Fn10102(m, d8)
	a = m.M
	if j != 0 {
		goto aC
	}
	e = c
	f = 241
	g = d
	goto a
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aD
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bl, dy)
	a = m.M
	if dz == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bm = Fn10124(m, aE)
	a = m.M
	if bm == 0 {
		goto J
	}
	i = bm
	goto A
e:
	if B == 0 {
		ak = i
		goto I
	}
	C = B
	goto B
aE:
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bp != 0 {
		goto aF
	}
	bs = br
aG:
	dK = m.Env.PyLong_FromLong(m, bs+1)
	a = m.M
	B = dK
	goto e
as:
	dH = m.G25
	if bn != dH {
		goto aH
	}
	ex = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dI = m.Env.PyFloat_FromDouble(m, base.F64_add(ex, float64(1)))
	a = m.M
	B = dI
	goto e
at:
	bp = aF & 2
	bq = int32(uint32(aF) >> 3)
	if bq == 1 {
		goto aE
	}
	if bq != 2 {
		goto aI
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	c4 = ev<<30 | ew
	if bp != 0 {
		goto aJ
	}
	c5 = c4
aK:
	dC = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	B = dC
	goto e
aI:
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, i, A)
	a = m.M
	B = dG
	goto e
aJ:
	c5 = 0 - c4
	goto aK
aH:
	dJ = m.Env.PyNumber_Add(m, i, A)
	a = m.M
	B = dJ
	goto e
aF:
	bs = 0 - br
	goto aG
au:
	if l == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bB = 235
	bC = m.Env.PyObject_Size(m, c)
	a = m.M
	if bC == -1 {
		e = c
		f = bB
		g = d
		goto a
	}
	D = m.Env.PyLong_FromSsize_t(m, bC)
	a = m.M
	if D == 0 {
		e = c
		f = bB
		g = d
		goto a
	}
	bD = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[148])))
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aG, dO)
	a = m.M
	if L == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		r = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bE + 1
	r = L
N:
	bH = 0
	bI = Fn10243(m, D, r)
	a = m.M
	if bH <= bI {
		goto aM
	}
	cw = r
	cx = bH
	cy = 235
	goto K
aL:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aN
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bF, dQ)
	a = m.M
	if dR == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bG = Fn10124(m, aG)
	a = m.M
	if bG == 0 {
		goto L
	}
	r = bG
	goto N
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bI == 0 {
		goto aO
	}
	aH = 236
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[156])))
	o = Fn10102(m, dT)
	a = m.M
	if o == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dV = m.G32
	if dU == dV {
		goto aP
	}
	P = 0
	s = o
	ae = -2147483647
	af = b + 84
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	Q = Fn10105(m, s, af, ae, 0)
	a = m.M
	Fn10088(m, P)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if Q == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	aK = 0
	Fn10158(m, Q, aK, aK, aK)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		e = c
		f = aH
		g = d
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	bV = 236
	if bU == 0 {
		aR = Q
		aS = c
		aT = bV
		goto n
	}
	e = c
	f = bV
	g = d
	goto a
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	aL = 237
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[158])))
	bX = Fn10244(m, c, dZ)
	a = m.M
	if 0 <= bX {
		goto aR
	}
	u = c
	v = c
	w = aL
	goto c
aP:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
aT:
	aI = 2
	aJ = b + 80
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	P = O
	s = N
	ae = aI
	af = aJ
	goto s
aR:
	if bX != 0 {
		goto M
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[159])))
	bY = Fn10244(m, c, d1)
	a = m.M
	if !(0 <= bY) {
		u = c
		v = c
		w = aL
		goto c
	}
	if bY != 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[160])))
	bZ = Fn10244(m, c, d3)
	a = m.M
	if !(0 <= bZ) {
		u = c
		v = c
		w = aL
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if bZ != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b2 <= ag {
		goto S
	}
	if ag <= b2>>1 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aU:
	b4 = ag + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b4
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d4+ag<<2))) = c
	aM = b4
aV:
	b5 = 240
	if aM == -1 {
		e = c
		f = b5
		g = d
		goto a
	}
	E = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if E == 0 {
		e = c
		f = b5
		g = d
		goto a
	}
	b6 = Fn10243(m, E, d)
	a = m.M
	if 0 <= b6 {
		goto aW
	}
	u = E
	v = c
	w = 240
	goto c
S:
	d5 = m.Env.PyList_Append(m, h, c)
	a = m.M
	if d5 == -1 {
		e = c
		f = 239
		g = d
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = d6
	goto aV
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if b6 == 0 {
		l = c
		goto ap
	}
	goto aB
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = m.G33
	if aN != d9 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		n = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	n = d
	goto q
aX:
	ea = m.G27
	if aN != ea {
		goto aY
	}
	eb = m.G27
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ah = ed
U:
	if ah != 0 {
		n = ah
		goto q
	}
	ca = 0
	W = ca
	X = j
	Y = ca
	Z = 241
	goto p
aY:
	ee = m.G25
	if aN == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ah = eh
		goto U
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[161])))
	ek = m.Env.PyObject_Format(m, d, ej)
	a = m.M
	ah = ek
	goto U
aA:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	aU = h
	aV = c
	aW = ce
	aX = d
	goto av
az:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G32
	if eo == ep {
		goto aZ
	}
	ai = -2147483647
	t = j
	U = 0
	aj = b + 76
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	V = Fn10105(m, t, aj, ai, 0)
	a = m.M
	Fn10088(m, U)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cr = 241
	if V == 0 {
		e = c
		f = cr
		g = d
		goto a
	}
	aQ = 0
	Fn10158(m, V, aQ, aQ, aQ)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		e = c
		f = cr
		g = d
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	cu = 241
	if ct == 0 {
		aR = V
		aS = c
		aT = cu
		goto n
	}
	e = c
	f = cu
	g = d
	goto a
aZ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cj + 1
a0:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
a1:
	aO = 2
	aP = b + 72
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ai = aO
	t = S
	U = T
	aj = aP
	goto t
ay:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	cD = 234
	cE = 0
	if cC != 0 {
		F = cE
		G = l
		p = ak
		H = cD
		goto d
	}
	cF = cE
	cG = k
	cH = l
	cI = ak
	cJ = cD
	goto H
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, c, c9, aD, aE, a3, aF, da, db, s, an, dc, dd, de, ao int32
	var a4, p, df, a5, dg, a6, dh, ap, di, dj, dk, a7, a8, dl, aq, aG int32
	var dm, a9, dn, aH, do, R, ba, bb, dp, dq, dr, ds, dt, bc, aI, du int32
	var bd, dv, be, dw, d, dx, aJ, bf, dy, dz, bg, e, q, dA, bh, dB int32
	var bi, dC, dD, k, bj, bk, bl, dE, aK, dF, S, bm, bn, dG, dH, dI int32
	var bo, j, bp, dJ, dK, B, aL, bq, br, bs, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bt, bu, dT, C, D, bv, bw, dU, dV, b, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, t, bH, dW, aM, dX, T, bI, bJ, dY, dZ int32
	var d0, bK, u, bL, bM, bN, bO, bP, bQ, aN, d1, d2, r, d3, d4, U int32
	var V, bR, bS, aO, aP, bT, bU, v, W, ar, as, d5, d6, X, bV, bW int32
	var aQ, bX, bY, bZ, d7, d8, d9, ea, b0, b1, b2, b3, aR, eb, ec, b4 int32
	var b5, ed, ee, b6, b7, ef, eg, b8, b9, ca, cb, eh, ei, E, aS, cc int32
	var cd, ce, ej, ek, el, em, en, eo, ep, eq, cf, cg, ch, ci, cj, ck int32
	var cl, er, F, l, cm, cn, co, es, et, n, aT, eu, cp, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, at, cq, o, cr, eG, eH, eI, cs int32
	var Y, ct, cu, eJ, eK, Z, aa, cv, cw, aU, aV, cx, cy, w, ab, au int32
	var av, ac, cz, cA, cB, cC, cD, aW, cE, cF, cG, cH, G, ad, ae, af int32
	var ag, cI, cJ, aX, cK, cL, aw, ax, ay, az, aA, aB, cM, cN, ah, ai int32
	var aj, ak, al, H, I, J, K, L, cO, cP, x, y, z, A, cQ, cR int32
	var aY, aZ, a0, a1, cS, cT, f, g, h, i, cU, N, O, P, Q, cV int32
	var cW, cX, cY, cZ, c0, aC, c1, c2, c3, am int32
	var eL, eM, eN, c4, c5, eO, eP, c6, c7 int64
	var eQ, eR float64
	_, _ = de, dk
	a2 = 0
	c8 = m.G0
	c = c8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	c9 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eL
	if l3 == a2 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 42220
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 107899
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ap+107279, c)
	a = m.M
b:
	c3 = m.G1
	Fn10121(m, c3+42195, 577, c3+1036)
	a = m.M
	am = 0
f:
	m.G0 = c + 80
	return am
v:
	if aq != 0 {
		goto aa
	}
	aG = 0
	f = aG
	g = aG
	h = aG
	i = 580
a:
	cU = m.G1
	Fn10121(m, cU+42195, i, cU+1036)
	a = m.M
	N = f
	O = g
	P = h
	Q = 0
w:
	if P == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aC == 0 {
		am = Q
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		am = Q
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c2
	if c2 != 0 {
		am = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = Q
	goto f
ab:
	dl = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	aq = dl
	goto v
ac:
	if s == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	df = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[163])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a6 == 0 {
		goto ab
	}
	dh = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	aq = dh
	goto v
t:
	if l2 != 1 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	p = ao
	goto n
u:
	aF = 0
	da = m.G1
	db = Fn10222(m, l3, l1+l2<<2, c+64, aF, c+52, l2, aD, da+42220, aF)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db < aF {
		goto ac
	}
	if l2 != 0 {
		p = s
		goto n
	}
	if s != 0 {
		p = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an + 42220
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an + 107899
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, an+107279, c+32)
	a = m.M
	goto b
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	goto u
aa:
	dm = m.G5
	if aq != dm {
		d = aq
		goto af
	}
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[148])))
	aH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[149])))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aH, do)
	a = m.M
	if R == 0 {
		goto ag
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		aI = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	aI = R
x:
	du = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bd {
		goto y
	}
	dv = m.G5
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = be
	if be != 0 {
		goto y
	}
	dw = m.G5
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
y:
	d = aI
af:
	dx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[164])))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		bg = aJ
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[164])))
	bg = dz
ah:
	e = bg
	q = 0
ai:
	dA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[165])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bi == 0 {
		goto aj
	}
	dC = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, p, bh)
	a = m.M
	k = dC
ak:
	bj = 585
	if k != 0 {
		goto al
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
z:
	cT = 0
	f = cT
	g = cT
	h = cS
	i = 582
	goto a
ag:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto am
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.G5
	ds = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if ds == 0 {
		cS = dr
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	dt = m.G5
	bc = Fn10124(m, aH)
	a = m.M
	if bc == 0 {
		cS = dt
		goto z
	}
	aI = bc
	goto x
o:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	f = aZ
	g = a0
	h = d
	i = a1
	goto a
g:
	if x == 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	aY = x
	aZ = y
	a0 = z
	a1 = A
	goto o
h:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = H
	y = J
	z = K
	A = L
	goto g
i:
	if ai == 0 {
		x = ah
		y = aj
		z = ak
		A = al
		goto g
	}
	H = ah
	I = ai
	J = aj
	K = ak
	L = al
	goto h
A:
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = aw
	ai = ax
	aj = ay
	ak = az
	al = aA
	goto i
B:
	aw = cK
	ax = k
	ay = q
	az = e
	aA = cL
	aB = k
	goto A
C:
	cK = 0
	cL = 585
	goto B
j:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aX = 0
	if ag == aX {
		ah = aX
		ai = ad
		aj = b
		ak = ae
		al = af
		goto i
	}
	aw = aX
	ax = ad
	ay = b
	az = ae
	aA = af
	aB = ag
	goto A
E:
	cH = 0
	G = t
	ad = cH
	ae = e
	af = 586
	ag = cH
	goto j
an:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[155])))
	n = Fn10102(m, et)
	a = m.M
	if n != 0 {
		goto ao
	}
	f = b
	g = l
	h = d
	i = 600
	goto a
aj:
	dD = m.Env.PyObject_GetAttr(m, p, bh)
	a = m.M
	k = dD
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bk + 1
ap:
	bl = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[148])))
	aK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[150])))
	dF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aK, dF)
	a = m.M
	if S == 0 {
		goto aq
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		j = S
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
	j = S
F:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = m.G27
	dK = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[151])))
	if bp != dJ {
		goto ar
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aL&1 == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		D = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	D = B
G:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	b = m.Env.PyObject_VectorcallMethod(m, dV, c+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if b != 0 {
		goto at
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
aq:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto au
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bn, dH)
	a = m.M
	if dI == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bo = Fn10124(m, aK)
	a = m.M
	if bo == 0 {
		goto C
	}
	j = bo
	goto F
c:
	if C != 0 {
		D = C
		goto G
	}
	cK = j
	cL = 585
	goto B
av:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if br != 0 {
		goto aw
	}
	bu = bt
ax:
	dT = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	C = dT
	goto c
ar:
	dQ = m.G25
	if bp != dQ {
		goto ay
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(eQ, float64(1)))
	a = m.M
	C = dR
	goto c
as:
	br = aL & 2
	bs = int32(uint32(aL) >> 3)
	if bs == 1 {
		goto av
	}
	if bs != 2 {
		goto az
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	c4 = eM<<30 | eN
	if br != 0 {
		goto aA
	}
	c5 = c4
aB:
	dL = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	C = dL
	goto c
az:
	dM = m.G27
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	C = dP
	goto c
aA:
	c5 = 0 - c4
	goto aB
ay:
	dS = m.Env.PyNumber_Add(m, j, B)
	a = m.M
	C = dS
	goto c
aw:
	bu = 0 - bt
	goto ax
at:
	if q == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bF = 586
	bG = m.Env.PyObject_Size(m, b)
	a = m.M
	if bG == -1 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, bG)
	a = m.M
	if t == 0 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	bH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[148])))
	aM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[150])))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aM, dX)
	a = m.M
	if T == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		u = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
	u = T
L:
	bL = 0
	bM = Fn10243(m, t, u)
	a = m.M
	if bL <= bM {
		goto aD
	}
	G = t
	ad = u
	ae = e
	af = 586
	ag = bL
	goto j
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aE
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bJ, dZ)
	a = m.M
	if d0 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bK = Fn10124(m, aM)
	a = m.M
	if bK == 0 {
		goto E
	}
	u = bK
	goto L
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	if bM == 0 {
		goto aF
	}
	aN = 587
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[156])))
	r = Fn10102(m, d2)
	a = m.M
	if r == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d4 = m.G32
	if d3 == d4 {
		goto aG
	}
	v = r
	W = 0
	ar = -2147483647
	as = c + 68
q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d6
	X = Fn10105(m, v, as, ar, 0)
	a = m.M
	Fn10088(m, W)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if X == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	aQ = 0
	Fn10158(m, X, aQ, aQ, aQ)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 587
	if bY != 0 {
		f = b
		g = e
		h = d
		i = bZ
		goto a
	}
	aY = X
	aZ = b
	a0 = e
	a1 = bZ
	goto o
aF:
	d7 = m.G26
	if b == d7 {
		goto P
	}
	d8 = m.G14
	if b == d8 {
		goto P
	}
	d9 = m.G5
	if b != d9 {
		goto aH
	}
P:
	ea = m.G26
	b1 = base.B2i32(b == ea)
aI:
	if b1 == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 1
aJ:
	b3 = 0
	aR = 592
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[158])))
	b4 = Fn10244(m, b, ec)
	a = m.M
	if b3 <= b4 {
		goto aK
	}
	H = b3
	I = b
	J = b
	K = e
	L = aR
	goto h
aG:
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bS + 1
aM:
	aO = 2
	aP = c + 64
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	v = U
	W = V
	ar = aO
	as = aP
	goto q
aH:
	b0 = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aI
	}
	f = b
	g = e
	h = d
	i = 588
	goto a
r:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	co = Fn10243(m, l, d)
	a = m.M
	if 0 <= co {
		goto aN
	}
	f = b
	g = l
	h = d
	i = 599
	goto a
e:
	if F != 0 {
		l = F
		goto r
	}
	f = b
	g = e
	h = d
	i = 598
	goto a
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cd != 0 {
		goto aP
	}
	cl = ck
aQ:
	er = m.Env.PyLong_FromLong(m, cl+1)
	a = m.M
	F = er
	goto e
d:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		N = b
		O = e
		P = d
		Q = ch
		goto w
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	N = b
	O = e
	P = d
	Q = cj
	goto w
aK:
	if b4 != 0 {
		goto R
	}
	b5 = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[159])))
	b6 = Fn10244(m, b, ee)
	a = m.M
	if b5 <= b6 {
		goto aR
	}
	H = b5
	I = b
	J = b
	K = e
	L = aR
	goto h
R:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
aR:
	if b6 != 0 {
		goto R
	}
	b7 = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[160])))
	b8 = Fn10244(m, b, eg)
	a = m.M
	if !(b7 <= b8) {
		H = b7
		I = b
		J = b
		K = e
		L = aR
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	if b8 != 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G27
	ei = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[151])))
	if cb != eh {
		goto aS
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS&1 == 0 {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		l = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	l = E
	goto r
aS:
	eo = m.G25
	if cb != eo {
		goto aU
	}
	eR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ep = m.Env.PyFloat_FromDouble(m, base.F64_add(eR, float64(1)))
	a = m.M
	F = ep
	goto e
aT:
	cd = aS & 2
	ce = int32(uint32(aS) >> 3)
	if ce == 1 {
		goto aO
	}
	if ce != 2 {
		goto aV
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eO<<30 | eP
	if cd != 0 {
		goto aW
	}
	c7 = c6
aX:
	ej = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = ej
	goto e
aV:
	ek = m.G27
	el = *(*int32)(unsafe.Add(a, uint32(ek)+48))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.T0[em].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	F = en
	goto e
aW:
	c7 = 0 - c6
	goto aX
aU:
	eq = m.Env.PyNumber_InPlaceAdd(m, e, E)
	a = m.M
	F = eq
	goto e
aP:
	cl = 0 - ck
	goto aQ
aN:
	if co == 0 {
		e = l
		q = b
		goto ai
	}
	goto an
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G33
	if aT != eu {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		o = d
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
	o = d
T:
	cr = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	eI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn10225(m, c+64, 3, eI+23, cs<<25>>31+int32(uint32(cs)>>2)&7)
	a = m.M
	if Y != 0 {
		goto aZ
	}
	G = n
	ad = 0
	ae = l
	af = 600
	ag = o
	goto j
aY:
	ev = m.G27
	if aT != ev {
		goto a0
	}
	ew = m.G27
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	at = ey
U:
	if at != 0 {
		o = at
		goto T
	}
	cq = 0
	G = n
	ad = cq
	ae = l
	af = 600
	ag = cq
	goto j
a0:
	ez = m.G25
	if aT == ez {
		eA = m.G25
		eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
		eC = m.T0[eB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		at = eC
		goto U
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[161])))
	eF = m.Env.PyObject_Format(m, d, eE)
	a = m.M
	at = eF
	goto U
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eK = m.G32
	if eJ == eK {
		goto a1
	}
	w = n
	ab = 0
	au = -2147483647
	av = c + 60
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	ac = Fn10105(m, w, av, au, 0)
	a = m.M
	Fn10088(m, ab)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cD = 600
	if ac != 0 {
		goto a2
	}
	f = b
	g = l
	h = d
	i = cD
	goto a
a1:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
a4:
	aU = 2
	aV = c + 56
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = Z
	ab = aa
	au = aU
	av = aV
	goto s
a2:
	aW = 0
	Fn10158(m, ac, aW, aW, aW)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(cE <= 1073741823) {
		f = b
		g = l
		h = d
		i = cD
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	cG = 600
	if cF == 0 {
		aY = ac
		aZ = b
		a0 = l
		a1 = cG
		goto o
	}
	f = b
	g = l
	h = d
	i = cG
	goto a
}
func Fn12257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aG, cv, P, aH, aa, aI, ab, aJ, cw, cx, ac, aK, ad, aL int32
	var Q, cy, cz, cA, cB, cC, aM, ae, af, aN, cD, aO, aP, ag, p, q int32
	var cE, cF, cG, cH, aQ, cI, c, cJ, cK, cL, aR, aS, aT, cM, cN, R int32
	var cO, cP, w, ah, aU, aV, aW, aX, cQ, cR, j, aY, aZ, a0, cS, cT int32
	var cU, cV, a1, a2, a3, a4, a5, a6, cW, cX, k, a7, a8, cY, cZ, c0 int32
	var c1, a9, ba, bb, bc, bd, c2, ai, be, c3, c4, l, c5, bf, c6, c7 int32
	var c8, c9, r, aj, da, db, x, bg, bh, ak, bi, bj, bk, bl, dc, al int32
	var bm, dd, de, n, df, bn, dg, dh, di, dj, s, am, dk, dl, y, bo int32
	var bp, an, bq, br, bs, dm, bt, dn, do, dp, dq, z, ao, bu, bv, dr int32
	var bw, ds, dt, du, dv, dw, bx, dx, by, dy, A, dz, bz, bA, d, dA int32
	var bB, ap, dB, dC, dD, dE, B, aq, bC, bD, dF, bE, dG, dH, dI, dJ int32
	var dK, bF, dL, bG, dM, C, dN, bH, D, bI, bJ, dO, ar, bK, dP, dQ int32
	var o, dR, bL, dS, dT, dU, dV, t, as, dW, dX, E, bM, bN, at, bO int32
	var bP, bQ, au, av, aw, bR, dY, bS, dZ, d0, ax, d1, d2, bT, d3, bU int32
	var d4, d5, d6, d7, e, d8, d9, u, ea, F, ay, bV, az, bW, bX, bY int32
	var bZ, G, b0, aA, aB, aC, eb, ec, aD, b1, ed, b2, ee, ef, H, b3 int32
	var S, b4, I, eg, eh, J, ei, ej, K, b5, b6, aE, b7, b8, v, b9 int32
	var ek, ca, cb, aF, T, cc, f, g, cd, L, ce, cf, U, cg, ch, ci int32
	var cj, i, ck, h, V, cl, cm, W, cn, co, N, X, el, em, en, Y int32
	var cp, cq, Z, cr, cs, ct, O int32
	var eo int64
	_, _ = cA, en
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	eo = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 12614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29282
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+107279, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	ct = m.G1
	Fn11890(m, ct+12596, 1205, ct+1278)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 12614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29282
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, X+107279, b+32)
	a = m.M
	goto f
V:
	N = p + 2
	goto d
W:
	N = p + 3
	goto d
i:
	cI = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == c {
		goto u
	}
	cJ = m.G14
	if c == cJ {
		goto u
	}
	cK = m.G5
	if c != cK {
		goto X
	}
u:
	cL = m.G26
	aS = base.B2i32(c == cL)
Y:
	if aS != 0 {
		goto Z
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	R = 1220
	cO = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	w = Fn11883(m, cP, b+68, -2147483647)
	a = m.M
	if w == aT {
		i = R
		goto b
	}
	ah = 0
	Fn11924(m, w, ah, ah, ah)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = R
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = R
b:
	ck = m.G1
	Fn11890(m, ck+12596, i, ck+1278)
	a = m.M
	h = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		O = h
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		O = h
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		O = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	O = h
	goto h
v:
	aM = (2 - l2) & 3
	if aM == 0 {
		ag = l2
		goto aa
	}
	ae = l2
	af = b + 56 + l2<<2
	aN = aM
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if cD == 0 {
		N = ae
		goto d
	}
	aO = ae + 1
	aP = aN + -1
	if aP != 0 {
		ae = aO
		af = af + 4
		aN = aP
		goto ab
	}
	ag = aO
aa:
	if uint32(l2+1) < 3 {
		goto i
	}
	p = ag
	q = b + 56 + ag<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if cE == 0 {
		N = p
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cF != 0 {
		goto ad
	}
	N = p + 1
	goto d
S:
	cB = m.G1
	cC = Fn12076(m, l3, aH, b+64, b+56, l2, P, cB+12614)
	a = m.M
	if cC < 0 {
		goto f
	}
	goto v
s:
	if l2 != 2 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cw = m.G1
	cx = Fn12076(m, l3, aH, b+64, b+56, l2, P, cw+12614)
	a = m.M
	if cx < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto t
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cG == 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cH == 0 {
		goto W
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto ac
	}
	goto i
X:
	aR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto Y
	}
	i = 1219
	goto b
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a0 = 1222
	if j == 0 {
		i = a0
		goto b
	}
	cS = m.G26
	if j == cS {
		goto x
	}
	cT = m.G14
	if j == cT {
		goto x
	}
	cU = m.G5
	if j != cU {
		goto aj
	}
x:
	cV = m.G26
	a2 = base.B2i32(j == cV)
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a2 == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
am:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		i = a0
		goto b
	}
	cY = m.G26
	if k == cY {
		goto A
	}
	cZ = m.G14
	if k == cZ {
		goto A
	}
	c0 = m.G5
	if k != c0 {
		goto an
	}
A:
	c1 = m.G26
	bb = base.B2i32(k == c1)
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bb != 0 {
		goto ap
	}
al:
	c2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[173])))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		l = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[173])))
	l = c4
aq:
	c5 = m.G5
	if l == c5 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	c7 = m.G33
	if bf == c7 {
		goto C
	}
	if c6&268435456 == 0 {
		goto C
	}
ar:
	c8 = m.Env.PyNumber_Remainder(m, l, c)
	a = m.M
	r = c8
as:
	aj = 1224
	if r == 0 {
		f = l
		g = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = m.G34
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = Fn11883(m, db, b+68, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if x == 0 {
		f = l
		g = aj
		goto a
	}
	ak = 0
	Fn11924(m, x, ak, ak, ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		f = l
		g = aj
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 1224
	if bj != 0 {
		f = l
		g = bk
		goto a
	}
	au = l
	av = bk
	aw = x
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = au
	g = av
a:
	cd = m.G1
	Fn11890(m, cd+12596, g, cd+1278)
	a = m.M
	L = 0
	if f == L {
		h = L
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		h = L
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		h = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = L
	goto c
F:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	cj = m.G1
	Fn11890(m, cj+12596, cg, cj+1278)
	a = m.M
	h = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	bS = b + 68
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[175])))
	d0 = m.G27
	ax = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if dZ != ax {
		goto at
	}
	bT = 24
au:
	d3 = m.G27
	bU = *(*int32)(unsafe.Add(a, uint32(d3+bT)))
	if bU == 0 {
		goto H
	}
	d4 = m.G27
	d5 = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, d4, bS, -2147483646, 0)
	a = m.M
	e = d5
av:
	if e != 0 {
		goto aw
	}
	i = 1236
	goto b
ap:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto ax
	}
	i = 1227
	goto b
I:
	U = ba
	cg = 1222
	goto F
aj:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a1 < 0 {
		ba = j
		goto I
	}
	a2 = a1
	goto ak
an:
	a9 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a9 {
		bb = a9
		goto ao
	}
	ba = k
	goto I
C:
	c9 = m.Env.PyUnicode_Format(m, l, c)
	a = m.M
	r = c9
	goto as
ax:
	if bl < 4 {
		goto ay
	}
	dc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[176])))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		n = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[176])))
	n = de
az:
	df = m.G5
	if n == df {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	dh = m.G33
	if bn == dh {
		goto J
	}
	if dg&268435456 == 0 {
		goto J
	}
aA:
	di = m.Env.PyNumber_Remainder(m, n, c)
	a = m.M
	s = di
aB:
	am = 1229
	if s == 0 {
		f = n
		g = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	dk = m.G34
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = Fn11883(m, dl, b+68, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if y == 0 {
		f = n
		g = am
		goto a
	}
	an = 0
	Fn11924(m, y, an, an, an)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		f = n
		g = am
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	bs = 1229
	if br == 0 {
		au = n
		av = bs
		aw = y
		goto E
	}
	f = n
	g = bs
	goto a
ay:
	dm = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[177])))
	if c == bt {
		goto j
	}
	dn = m.G5
	if c == dn {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G33
	if do != dp {
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = z & 32
	bu = int32(uint32(z)>>2) & 7
	if bu == 1 {
		goto aD
	}
	if bu != 2 {
		goto aE
	}
	if ao == 0 {
		goto aF
	}
	if z&64 != 0 {
		goto aG
	}
	bv = 28
aH:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv))))
	A = dr
l:
	if A != 48 {
		goto k
	}
	goto j
J:
	dj = m.Env.PyUnicode_Format(m, n, c)
	a = m.M
	s = dj
	goto aB
k:
	bA = 0
	d = Fn12172(m, c, bA, bA)
	a = m.M
	if d != 0 {
		goto aI
	}
	i = 1232
	goto b
aC:
	dz = m.Env.PyObject_RichCompare(m, c, bt, int32(3))
	a = m.M
	bz = Fn12105(m, dz)
	a = m.M
	if 0 <= bz {
		goto aJ
	}
	i = 1232
	goto b
aE:
	if ao == 0 {
		goto aK
	}
	if z&64 != 0 {
		goto aL
	}
	bx = 28
aM:
	by = c + bx
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(by)))
	A = dy
	goto l
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	A = dw
	goto l
aD:
	if ao == 0 {
		goto aO
	}
	if z&64 != 0 {
		goto aP
	}
	bw = 28
aQ:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+bw))))
	A = ds
	goto l
aG:
	bv = 20
	goto aH
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	A = du
	goto l
aP:
	bw = 20
	goto aQ
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = dx
	goto aN
aL:
	bx = 20
	goto aM
aJ:
	if bz == 0 {
		goto j
	}
	goto k
aI:
	dA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[177])))
	if d == bB {
		goto L
	}
	ap = 0
	dB = m.G5
	if d == dB {
		D = ap
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = m.G33
	if dC != dD {
		goto aR
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 1 {
		D = ap
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = B & 32
	bC = int32(uint32(B)>>2) & 7
	if bC == 1 {
		goto aS
	}
	if bC != 2 {
		goto aT
	}
	if aq == 0 {
		goto aU
	}
	if B&64 != 0 {
		goto aV
	}
	bD = 28
aW:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	C = dF
n:
	if C == 48 {
		goto L
	}
	D = ap
m:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if D == 0 {
		goto j
	}
	dO = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[178])))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bK {
		o = ar
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[178])))
	o = dQ
aX:
	dR = m.G5
	if o == dR {
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dT = m.G33
	if bL == dT {
		goto N
	}
	if dS&268435456 == 0 {
		goto N
	}
aY:
	dU = m.Env.PyNumber_Remainder(m, o, c)
	a = m.M
	t = dU
aZ:
	as = 1234
	if t == 0 {
		f = o
		g = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dW = m.G34
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	E = Fn11883(m, dX, b+68, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if E == 0 {
		f = o
		g = as
		goto a
	}
	at = 0
	Fn11924(m, E, at, at, at)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		f = o
		g = as
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	bQ = 1234
	if bP != 0 {
		f = o
		g = bQ
		goto a
	}
	au = o
	av = bQ
	aw = E
	goto E
L:
	D = 1
	goto m
aR:
	dN = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn12105(m, dN)
	a = m.M
	if 0 <= bH {
		D = bH
		goto m
	}
	U = d
	cg = 1232
	goto F
aT:
	if aq == 0 {
		goto a0
	}
	if B&64 != 0 {
		goto a1
	}
	bF = 28
a2:
	bG = d + bF
a3:
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	C = dM
	goto n
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	C = dK
	goto n
aS:
	if aq == 0 {
		goto a4
	}
	if B&64 != 0 {
		goto a5
	}
	bE = 28
a6:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	C = dG
	goto n
aV:
	bD = 20
	goto aW
a4:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	C = dI
	goto n
a5:
	bE = 20
	goto a6
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dL
	goto a3
a1:
	bF = 20
	goto a2
N:
	dV = m.Env.PyUnicode_Format(m, o, c)
	a = m.M
	t = dV
	goto aZ
H:
	d6 = m.G27
	d7 = m.Env.PyObject_VectorcallDict(m, d6, bS, int32(-2147483646), int32(0))
	a = m.M
	e = d7
	goto av
at:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d1&8 == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bT = d2
	goto au
aw:
	d8 = m.G5
	d9 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[179])))
	if e == d8 {
		goto P
	}
	ea = m.G5
	if u == ea {
		goto P
	}
	if e == u {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F != ay {
		goto a7
	}
	G = int32(uint32(F) >> 3)
a8:
	if G == 0 {
		goto o
	}
	if G == 1 {
		goto a9
	}
	b0 = G<<2 + 8
	aA = e + b0
	aB = G
	aC = u + b0
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = eb - ec
	if uint32(aB) < 2 {
		H = aD
		goto Q
	}
	b1 = -4
	if aD == 0 {
		aA = aA + b1
		aB = aB + -1
		aC = aC + b1
		goto ba
	}
	H = aD
Q:
	if H == 0 {
		goto o
	}
	if F&2 != 0 {
		goto bb
	}
	b3 = H
bc:
	S = b3
r:
	b4 = base.B2i32(0 < S)
bd:
	if b4 == 0 {
		goto o
	}
	I = 1238
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[180])))
	J = m.Env.PyUnicode_Format(m, eh, e)
	a = m.M
	if J == 0 {
		v = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	ei = m.G34
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	K = Fn11883(m, ej, b+68, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if K == 0 {
		v = I
		goto e
	}
	aE = 0
	Fn11924(m, K, aE, aE, aE)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		v = I
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
e:
	b9 = m.G1
	Fn11890(m, b9+12596, v, b9+1278)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = ek
	T = 0
be:
	if 1073741823 < aF {
		h = T
		goto c
	}
	cc = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		h = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
	goto c
o:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bf
	}
	h = e
	goto c
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = ee - ef
	goto Q
P:
	ed = m.Env.PyObject_RichCompare(m, e, u, int32(4))
	a = m.M
	b2 = Fn12105(m, ed)
	a = m.M
	if b2 < 0 {
		v = 1237
		goto e
	}
	b4 = b2
	goto bd
a7:
	bV = 3
	az = F & bV
	bW = ay & bV
	if !(uint32(az) <= uint32(bW)) {
		S = -1
		goto r
	}
	if !(uint32(bW) <= uint32(az)) {
		S = 1
		goto r
	}
	bX = 3
	bY = int32(uint32(F) >> (uint(bX) % 32))
	bZ = (bY - int32(uint32(ay)>>(uint(bX)%32))) * (1 - az)
	if bZ != 0 {
		S = bZ
		goto r
	}
	G = bY
	goto a8
bb:
	b3 = 0 - H
	goto bc
bf:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	aF = cb
	T = e
	goto be
}
