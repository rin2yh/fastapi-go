//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p69"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G13
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+56932)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G13
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+48590)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G17
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn296(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dx, b, dy, aF, aG, ba, dz, dA, E, aj, dB, dC, dD, ak, bb int32
	var p, aH, bc, dE, aI, dF, P, bd, al, dG, dH, dI, be, bf, bg, dJ int32
	var dK, dL, bh, aJ, bi, bj, Q, bk, bl, bm, bn, bo, bp, dM, aK, dN int32
	var R, bq, br, dO, dP, dQ, bs, aL, q, dR, dS, am, aM, bt, bu, bv int32
	var bw, bx, S, H, by, e, bz, bA, bB, bC, bD, aN, bE, bF, bG, bH int32
	var r, dT, aO, F, dU, bI, aP, bJ, aQ, bK, dV, aR, h, i, bL, bM int32
	var dW, aS, dX, T, bN, bO, dY, dZ, d0, bP, f, d1, bQ, d2, bR, d3 int32
	var d4, g, an, bS, d5, d6, ao, ap, bT, bU, bV, bW, bX, U, I, bY int32
	var J, bZ, b0, b1, b2, b3, b4, aq, b5, b6, b7, b8, b9, ca, cb, ar int32
	var cc, cd, ce, as, cf, cg, ch, ci, at, cj, ck, s, aT, cl, K, cm int32
	var L, cn, j, c, co, d7, aU, d8, V, cp, cq, d9, ea, eb, cr, k int32
	var ec, cs, ed, ct, ee, ef, d, cu, cv, eg, eh, ei, ej, cw, ek, cx int32
	var aV, cy, aW, aX, cz, cA, aY, cB, el, W, cC, aZ, a0, cD, em, cE int32
	var a1, N, en, eo, ep, au, a2, cF, a3, cG, eq, cH, a4, cI, er, cJ int32
	var X, a5, es, av, cK, cL, et, eu, aw, cM, cN, cO, cP, cQ, cR, O int32
	var ax, ev, a6, ew, Y, cS, cT, ex, ey, ez, cU, l, eA, cV, eB, cW int32
	var eC, eD, n, Z, cX, cY, eE, eF, aa, ab, cZ, c0, a7, a8, c1, c2 int32
	var t, G, ay, az, c3, ac, c4, c5, c6, c7, ad, c8, c9, da, ae, af int32
	var u, v, w, db, aA, dc, dd, de, df, dg, dh, x, y, z, A, aB int32
	var di, dj, dk, dl, ag, B, ah, aC, dm, dn, aD, do, dp, dq, dr, ds int32
	var C, D, dt, du, o, aE, dv, dw, ai int32
	var eG int64
	_, _, _ = dD, dI, eu
	a9 = 0
	dx = m.G0
	b = dx - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dy = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	if l3 == a9 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 23927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 89434
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, al+88888, b)
	a = m.M
b:
	bj = m.G1
	Fn1227(m, bj+23904, 580, bj+1069)
	a = m.M
	ai = 0
k:
	m.G0 = b + 80
	return ai
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		ai = o
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		ai = o
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		ai = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = o
	goto k
d:
	if C == 0 {
		o = D
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		o = D
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		o = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = D
	goto c
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto o
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto p
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	ds = m.G1
	Fn1227(m, ds+23904, ah, ds+1069)
	a = m.M
	C = ag
	D = 0
	goto d
J:
	bk = m.Env.PyObject_IsInstance(m, p, Q)
	a = m.M
	if bk != -1 {
		goto ai
	}
	bE = 0
	bF = 581
aj:
	bG = 0
	x = bG
	y = bG
	z = bE
	A = bF
l:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dj
	if dj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if y == 0 {
		ag = x
		B = z
		ah = A
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		ag = x
		B = z
		ah = A
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		ag = x
		B = z
		ah = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ag = x
	B = z
	ah = A
	goto e
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto K
	}
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bg, dK)
	a = m.M
	if dL != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = bh
am:
	ag = 0
	B = bi
	ah = 581
	goto e
an:
	if E == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	bc = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[3])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aI, dF)
	a = m.M
	if P == aH {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bd + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = P
	goto J
H:
	if l2 != 1 {
		goto ah
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	p = ak
	goto r
I:
	dz = m.G1
	dA = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dz+23927)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dA < 0 {
		goto an
	}
	if l2 != 0 {
		p = E
		goto r
	}
	if E != 0 {
		p = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 23927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 89434
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, aj+88888, b+32)
	a = m.M
	goto b
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ba + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto I
K:
	aJ = Fn1230(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aJ != 0 {
		Q = aJ
		goto J
	}
	bi = 0
	goto am
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ar:
	bH = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aO = dT
as:
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	if F == 0 {
		goto at
	}
	dU = m.G5
	if F != dU {
		goto au
	}
at:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bI != 0 {
		aO = bI
		goto as
	}
	aP = 0
	aR = aP
	h = aP
	i = aP
av:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	dX = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aS, dX)
	a = m.M
	if T == bL {
		goto aw
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		f = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	f = T
L:
	d1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[5])))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bR == 0 {
		goto ax
	}
	d3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	g = d3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto az
	}
	if 1073741823 < an {
		goto M
	}
	bS = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G28
	if d5 == d6 {
		goto aA
	}
	bX = -2147483647
	U = g
	I = 0
	bY = bH
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = Fn1223(m, U, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if I == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	if J == b3 {
		goto aC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	if aq == b5 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if i == 0 {
		C = e
		D = J
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		C = e
		D = J
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		C = e
		D = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = e
	D = J
	goto d
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if bk == bn {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		o = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
	o = p
	goto c
aD:
	bp = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	aK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if R == 0 {
		goto aE
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bq + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	q = R
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = m.G28
	if dR == dS {
		goto aH
	}
	bx = b + 60
	S = q
	H = 0
	by = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	e = Fn1223(m, S, bx, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if H == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	if e != 0 {
		goto ar
	}
	aN = bD
Q:
	bE = aN
	bF = 584
	goto aj
aE:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto R
	}
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, br, dP)
	a = m.M
	if dQ != 0 {
		goto aJ
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	aN = bs
	goto Q
R:
	aL = Fn1230(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aL != 0 {
		q = aL
		goto aG
	}
	aN = 0
	goto Q
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aH:
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
aK:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	bx = b + 56
	S = am
	H = aM
	by = 2
	goto aI
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ + 1
aM:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
aN:
	dV = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aR = F
	h = aQ
	i = dV
	goto av
f:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s != 0 {
		goto aO
	}
	cl = 0
	j = cl
	c = cl
w:
	co = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aU, d8)
	a = m.M
	if V == 0 {
		goto aP
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		k = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cp + 1
	k = V
T:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[7])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aQ
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, k, cs)
	a = m.M
	d = ee
aR:
	if d != 0 {
		goto aS
	}
	u = k
	v = 0
	w = 588
m:
	db = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aR
	if aA == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if h == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if i == 0 {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		x = e
		y = u
		z = v
		A = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = e
	y = u
	z = v
	A = w
	goto l
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ck
	if ck != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
aw:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aT
	}
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bO, dZ)
	a = m.M
	if d0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bP = Fn1230(m, aS)
	a = m.M
	if bP == 0 {
		goto a
	}
	f = bP
	goto L
ax:
	d4 = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	g = d4
	goto ay
U:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto a
az:
	if 1073741823 < an {
		goto f
	}
	ch = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto a
	}
	ci = f
	goto U
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bT + 1
aU:
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bX = 2
	U = ap
	I = ao
	bY = b + 56
	goto aB
aC:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == ce {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cg
	if cg == 0 {
		ci = as
		goto U
	}
	goto a
aO:
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cm {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cm + 1
aW:
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		j = 0
		c = K
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		j = L
		c = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cn + 1
	j = L
	c = K
	goto w
g:
	u = 0
	v = ae
	w = af
	goto m
W:
	ae = 0
	af = 588
	goto g
aP:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aX
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, cq, ea)
	a = m.M
	if eb == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cr = Fn1230(m, aU)
	a = m.M
	if cr == 0 {
		goto W
	}
	k = cr
	goto T
aQ:
	ef = m.Env.PyObject_GetAttr(m, k, cs)
	a = m.M
	d = ef
	goto aR
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if c == d {
		av = 1
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	if -1 < eh {
		goto B
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ei&64 == 0 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if -1 < cw {
		goto Y
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if ek&64 == 0 {
		goto Y
	}
	cx = 1
	if c == d {
		W = cx
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aV == 0 {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 1 <= cy {
		goto aZ
	}
	cC = 0
a0:
	av = cC
A:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto Z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if s == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if et == j {
		goto aa
	}
	eu = m.Env.PyException_SetTraceback(m, s, j)
	a = m.M
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if aw == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	if c == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if av != 0 {
		goto a1
	}
	u = O
	v = 0
	w = 587
	goto m
B:
	es = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	av = es
	goto A
Y:
	if cw&67108864 == 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aZ {
		goto a2
	}
	a5 = 0
ab:
	av = a5
	goto A
h:
	cC = W
	goto a0
aY:
	aY = c
a3:
	if aY == 0 {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cB != d {
		aY = cB
		goto a3
	}
	W = cx
	goto h
aZ:
	aW = aV + 16
	aX = cy + -1
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(aW)))
	cA = base.B2i32(cz == d)
	if cz == d {
		W = cA
		goto h
	}
	if aX != 0 {
		aW = aW + 4
		aX = aX + -1
		goto a5
	}
	W = cA
	goto h
a4:
	el = m.G18
	W = base.B2i32(d == el)
	goto h
a2:
	a0 = d + 16
	cD = aZ
a6:
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if c == em {
		goto a7
	}
	cE = cD + -1
	if cE != 0 {
		a0 = a0 + 4
		cD = cE
		goto a6
	}
	a1 = 0
a8:
	N = *(*int32)(unsafe.Add(a, uint32(d+16+a1<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto i
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if ep&64 == 0 {
		goto i
	}
	au = 1
	if c == N {
		X = au
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a2 == 0 {
		goto a9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cF < 1 {
		goto i
	}
	a3 = a2 + 16
	cG = cF
ba:
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eq == N {
		X = au
		goto j
	}
	cH = cG + -1
	if cH == 0 {
		goto i
	}
	a3 = a3 + 4
	cG = cH
	goto ba
a7:
	a5 = 1
	goto ab
j:
	a5 = X
	goto ab
bb:
	X = 0
	goto j
i:
	cJ = a1 + 1
	if cJ != aZ {
		a1 = cJ
		goto a8
	}
	goto bb
a9:
	a4 = c
bc:
	if a4 == 0 {
		goto bd
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cI != N {
		a4 = cI
		goto bc
	}
	X = au
	goto j
bd:
	er = m.G18
	if N == er {
		X = au
		goto j
	}
	goto i
a1:
	ax = m.G1
	Fn1227(m, ax+23904, 587, ax+1069)
	a = m.M
	Fn1364(m, r, b+72, b+68, b+76)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	ew = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a6, ew)
	a = m.M
	if Y == 0 {
		goto be
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		l = Y
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS + 1
	l = Y
ac:
	eA = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[9])))
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cW == 0 {
		goto bf
	}
	eC = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eC
bg:
	Z = 589
	if n == 0 {
		u = O
		v = l
		w = Z
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto ad
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = m.G28
	if eE == eF {
		goto bh
	}
	t = 0
	G = n
	ay = bH
	az = -2147483648
F:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ac = Fn1223(m, G, ay, az)
	a = m.M
	if t == c3 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	ad = 0
	if ac == ad {
		ae = ad
		af = Z
		goto g
	}
	c8 = 0
	Fn1264(m, ac, c8, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		ae = ad
		af = Z
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = da
	if da != 0 {
		ae = ad
		af = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = ad
	af = Z
	goto g
af:
	u = O
	v = 0
	w = 589
	goto m
be:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bi
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cT, ey)
	a = m.M
	if ez == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cU = Fn1230(m, a6)
	a = m.M
	if cU == 0 {
		goto af
	}
	l = cU
	goto ac
bf:
	eD = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eD
	goto bg
bh:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ + 1
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0 + 1
bk:
	a7 = 1
	a8 = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		t = ab
		G = aa
		ay = a8
		az = a7
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		t = ab
		G = aa
		ay = a8
		az = a7
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = ab
	G = aa
	ay = a8
	az = a7
	goto F
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, cY, b, cZ, ax, ay, a9, c0, c1, D, Z, c2, c3, c4, aa, ba int32
	var c, bb, c5, bc, c6, bd, c7, ab, c8, c9, da, be, bf, db, g, A int32
	var bg, az, dc, bh, bi, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var ac, N, do, aA, ad, bj, d, dp, bk, dq, bl, dr, ds, E, ae, K int32
	var i, bm, bn, aB, dt, bo, bp, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, af, aC, dF, ag, aD, bq, f, dG, br, dH, bs, dI, dJ, F int32
	var j, bt, bu, bv, aE, dK, bw, bx, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, ah, by, dW, aF, ai, bz, k, dX, bA, dY, bB, dZ, d0 int32
	var G, bC, l, bD, bE, aG, d1, bF, bG, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, aj, bH, bI, ed, aH, ak, bJ, n, ee, bK, ef, bL int32
	var eg, eh, H, o, bM, bN, aI, ei, bO, bP, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, al, eu, am, aJ, bQ, q, aK, aL, ev, ew, bR int32
	var ex, ey, ez, eA, eB, bS, O, P, Q, R, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, eC, b7, eD, b8, eE, eF, B, aM int32
	var aN, eG, eH, s, eI, eJ, eK, eL, eM, aO, b9, ca, cb, cc, cd, ce int32
	var eN, aP, eO, S, cf, cg, eP, eQ, eR, ch, I, J, p, ci, cj, aQ int32
	var eS, ck, cl, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, an, e4 int32
	var aR, ao, cm, r, cn, e5, e6, e7, co, e, cp, cq, h, ap, cr, cs int32
	var aq, ct, e8, e9, fa, fb, fc, fd, fe, aS, ff, fg, cu, cv, cw, fh int32
	var aT, fi, fj, aU, cx, cy, fk, aV, cz, ar, cA, cB, fl, as, aW, aX int32
	var cC, fm, at, L, cD, cE, aY, cF, cG, au, av, aZ, a0, cH, cI, cJ int32
	var cK, a1, cL, cM, T, U, V, cN, cO, cP, cQ, cR, a2, a3, a4, a5 int32
	var a6, a7, t, u, v, w, x, y, z, cS, fn, W, X, cT, cU, C int32
	var aw, cV, cW, cX, Y int32
	var fo int64
	_, _ = c4, da
	a8 = 0
	cY = m.G0
	b = cY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	cZ = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	if l3 == a8 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 89434
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ab+88888, b)
	a = m.M
c:
	cX = m.G1
	Fn1693(m, cX+72531, 47, cX+1498)
	a = m.M
	Y = 0
e:
	m.G0 = b + 128
	return Y
t:
	A = 49
	bg = 0
	if g == bg {
		cL = A
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dc = m.G10
	if az != dc {
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh <= 1073741823 {
		goto ah
	}
	d = g
i:
	dp = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[13])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bl == 0 {
		goto ai
	}
	dr = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	E = dr
aj:
	if E != 0 {
		goto ak
	}
	ae = 0
	a2 = ae
	a3 = ae
	a4 = ae
	a5 = ae
	a6 = A
	a7 = d
v:
	t = 0
	u = a2
	v = a3
	w = a4
	x = a5
	y = a6
	z = a7
a:
	Fn1677(m, t)
	a = m.M
	Fn1677(m, z)
	a = m.M
	Fn1677(m, x)
	a = m.M
	Fn1677(m, w)
	a = m.M
	Fn1677(m, v)
	a = m.M
	Fn1677(m, u)
	a = m.M
	cS = m.G1
	Fn1693(m, cS+72531, y, cS+1498)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = fn
	X = bg
al:
	if W == 0 {
		C = X
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		C = X
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cU
	if cU != 0 {
		C = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	C = X
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		Y = C
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cV {
		Y = C
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cW
	if cW != 0 {
		Y = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Y = C
	goto e
am:
	db = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	g = db
	goto t
an:
	if D == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
j:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	c5 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[11])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bd == bb {
		goto am
	}
	c7 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	g = c7
	goto t
r:
	if l2 != 1 {
		goto af
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	c = aa
	goto j
s:
	c0 = m.G1
	c1 = Fn1734(m, l3, l1+l2<<2, b+80, b+60, l2, ax, c0+72712)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c1 < 0 {
		goto an
	}
	if l2 != 0 {
		c = D
		goto j
	}
	if D != 0 {
		c = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 89434
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+88888, b+32)
	a = m.M
	goto c
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto s
w:
	cR = 0
	a2 = cN
	a3 = cO
	a4 = cP
	a5 = cR
	a6 = cQ
	a7 = cR
	goto v
d:
	cN = T
	cO = U
	cP = 0
	cQ = V
	goto w
u:
	cM = 0
	T = cM
	U = cM
	V = cL
	goto d
x:
	if 1073741823 < aA {
		d = ad
		goto i
	}
	bj = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		d = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = ad
	goto i
ag:
	dd = m.G26
	if az != dd {
		goto aq
	}
	de = m.G26
	df = *(*int32)(unsafe.Add(a, uint32(de)+44))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ac = dg
y:
	if ac != 0 {
		goto ar
	}
	N = 0
	t = g
	u = N
	v = N
	w = N
	x = N
	y = A
	z = N
	goto a
ah:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	aA = bi
	ad = g
	goto x
aq:
	dh = m.G27
	if az == dh {
		di = m.G27
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = dk
		goto y
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	dn = m.Env.PyObject_Format(m, g, dm)
	a = m.M
	ac = dn
	goto y
ar:
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = do
	ad = ac
	goto x
ai:
	ds = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	E = ds
	goto aj
ak:
	K = 0
	i = Fn1735(m, E, K)
	a = m.M
	if i == K {
		cK = E
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = m.G10
	if aB != dt {
		goto as
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo <= 1073741823 {
		goto at
	}
	f = i
k:
	dG = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[13])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bs == 0 {
		goto au
	}
	dI = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	F = dI
av:
	if F == 0 {
		cK = f
		goto z
	}
	j = Fn1735(m, F, 1)
	a = m.M
	if j != 0 {
		goto aw
	}
	bt = 0
	t = f
	u = K
	v = bt
	w = bt
	x = F
	y = A
	z = d
	goto a
z:
	a1 = 0
	t = cK
	u = K
	v = a1
	w = a1
	x = a1
	y = A
	z = d
	goto a
B:
	if 1073741823 < aD {
		f = ag
		goto k
	}
	bq = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		f = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ag
	goto k
as:
	du = m.G26
	if aB != du {
		goto ax
	}
	dv = m.G26
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+44))
	dx = m.T0[dw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	af = dx
C:
	if af != 0 {
		goto ay
	}
	aC = 0
	a2 = aC
	a3 = aC
	a4 = aC
	a5 = i
	a6 = A
	a7 = d
	goto v
at:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	ag = i
	aD = bp
	goto B
ax:
	dy = m.G27
	if aB == dy {
		dz = m.G27
		dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
		dB = m.T0[dA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = dB
		goto C
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[12])))
	dE = m.Env.PyObject_Format(m, i, dD)
	a = m.M
	af = dE
	goto C
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = af
	aD = dF
	goto B
au:
	dJ = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	F = dJ
	goto av
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G10
	if aE != dK {
		goto az
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw <= 1073741823 {
		goto aA
	}
	k = j
l:
	dX = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[14])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bB == 0 {
		goto aB
	}
	dZ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	G = dZ
aC:
	if G != 0 {
		goto aD
	}
	bH = K
	bI = 0
aE:
	t = f
	u = bH
	v = bI
	w = 0
	x = k
	y = 50
	z = d
	goto a
E:
	if 1073741823 < aF {
		k = ai
		goto l
	}
	bz = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		k = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ai
	goto l
az:
	dL = m.G26
	if aE != dL {
		goto aF
	}
	dM = m.G26
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
	dO = m.T0[dN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = dO
F:
	if ah != 0 {
		goto aG
	}
	by = 0
	t = f
	u = K
	v = by
	w = j
	x = by
	y = A
	z = d
	goto a
aA:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	aF = bx
	ai = j
	goto E
aF:
	dP = m.G27
	if aE == dP {
		dQ = m.G27
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
		dS = m.T0[dR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = dS
		goto F
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[12])))
	dV = m.Env.PyObject_Format(m, j, dU)
	a = m.M
	ah = dV
	goto F
aG:
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = dW
	ai = ah
	goto E
aB:
	d0 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	G = d0
	goto aC
G:
	t = f
	u = cI
	v = 0
	w = cJ
	x = k
	y = 50
	z = d
	goto a
H:
	cI = 0
	cJ = cH
	goto G
g:
	ee = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[14])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bL == 0 {
		goto aH
	}
	eg = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	H = eg
aI:
	if H == 0 {
		cH = n
		goto H
	}
	o = Fn1735(m, H, 1)
	a = m.M
	if o != 0 {
		goto aJ
	}
	t = f
	u = 0
	v = H
	w = n
	x = k
	y = 50
	z = d
	goto a
I:
	if 1073741823 < aH {
		n = ak
		goto g
	}
	bJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		n = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = ak
	goto g
aK:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = ed
	ak = aj
	goto I
aD:
	bC = 0
	l = Fn1735(m, G, bC)
	a = m.M
	if l == bC {
		cH = G
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G10
	if aG != d1 {
		goto aL
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if bF <= 1073741823 {
		goto aM
	}
	n = l
	goto g
aL:
	d2 = m.G26
	if aG != d2 {
		goto aN
	}
	d3 = m.G26
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aj = d5
K:
	if aj != 0 {
		goto aK
	}
	bH = 0
	bI = l
	goto aE
aM:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	aH = bG
	ak = l
	goto I
aN:
	d6 = m.G27
	if aG == d6 {
		d7 = m.G27
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aj = d9
		goto K
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[12])))
	ec = m.Env.PyObject_Format(m, l, eb)
	a = m.M
	aj = ec
	goto K
aH:
	eh = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	H = eh
	goto aI
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = m.G10
	if aI != ei {
		goto aO
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if bO <= 1073741823 {
		goto aP
	}
	q = o
m:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = 25
	P = 31
	Q = 2
	R = 7
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = Fn1743(m, b+80, 10, ex+ey+ez+eA+eB+48, bS<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bS)>>(uint(Q)%32))&R|(bR<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bR)>>(uint(Q)%32))&R)|(bT<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bT)>>(uint(Q)%32))&R)|(bU<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bU)>>(uint(Q)%32))&R)|(bV<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bV)>>(uint(Q)%32))&R))
	a = m.M
	if bW != 0 {
		goto aQ
	}
	t = f
	u = 0
	v = q
	w = n
	x = k
	y = A
	z = d
	goto a
M:
	if 1073741823 < aJ {
		q = am
		goto m
	}
	bQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		q = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = am
	goto m
aO:
	ej = m.G26
	if aI != ej {
		goto aR
	}
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	em = m.T0[el].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	al = em
N:
	if al == 0 {
		cI = o
		cJ = n
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	am = al
	aJ = eu
	goto M
aP:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	am = o
	aJ = bP
	goto M
aR:
	en = m.G27
	if aI == en {
		eo = m.G27
		ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
		eq = m.T0[ep].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		al = eq
		goto N
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[12])))
	et = m.Env.PyObject_Format(m, o, es)
	a = m.M
	al = et
	goto N
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	eC = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[13])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b8 == 0 {
		goto aS
	}
	eE = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	B = eE
aT:
	aM = 52
	aN = 0
	if B == aN {
		au = aN
		av = aM
		goto h
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[18])))
	s = m.Env.PyObject_RichCompare(m, B, eH, int32(2))
	a = m.M
	if s == 0 {
		T = B
		U = aN
		V = aM
		goto d
	}
	eI = m.G11
	if s == eI {
		goto T
	}
	eJ = m.G12
	if s == eJ {
		goto T
	}
	eK = m.G5
	if s != eK {
		goto aU
	}
T:
	eL = m.G11
	aO = base.B2i32(s == eL)
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cb = 0
	if aO < cb {
		aZ = B
		a0 = aM
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if aO == 0 {
		goto o
	}
	ce = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
	aP = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[20])))
	eO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aP, eO)
	a = m.M
	if S == 0 {
		goto aW
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		I = S
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cf + 1
	I = S
W:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = 53
	p = Fn1695(m, I, b+64|4, -2147483648)
	a = m.M
	if p == 0 {
		aZ = I
		a0 = J
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = m.G10
	if aQ != eS {
		goto aX
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if ck <= 1073741823 {
		goto aY
	}
	r = p
p:
	cn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = Fn1743(m, b+64, 3, e7+75, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	if e == 0 {
		aZ = r
		a0 = J
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto aZ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr <= 1073741823 {
		goto a0
	}
	at = e
	L = h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		C = aY
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = cG
	X = cG
	goto al
aS:
	eF = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	B = eF
	goto aT
n:
	cN = aZ
	cO = 0
	cP = cb
	cQ = a0
	goto w
Z:
	cL = 53
	goto u
h:
	T = 0
	U = au
	V = av
	goto d
aU:
	eM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aO = eM
	goto aV
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a1
	}
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cg, eQ)
	a = m.M
	if eR == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	ch = Fn1700(m, aP)
	a = m.M
	if ch == 0 {
		goto Z
	}
	I = ch
	goto W
aa:
	if 1073741823 < aR {
		r = ao
		goto p
	}
	cm = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		r = ao
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = ao
	goto p
aX:
	eT = m.G26
	if aQ != eT {
		goto a2
	}
	eU = m.G26
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	an = eW
ab:
	if an == 0 {
		au = p
		av = J
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = e4
	ao = an
	goto aa
aY:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	aR = cl
	ao = p
	goto aa
a2:
	eX = m.G27
	if aQ == eX {
		eY = m.G27
		eZ = *(*int32)(unsafe.Add(a, uint32(eY)+44))
		e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		an = e0
		goto ab
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[12])))
	e3 = m.Env.PyObject_Format(m, p, e2)
	a = m.M
	an = e3
	goto ab
ac:
	if 1073741823 < aX {
		at = as
		L = aW
		goto q
	}
	cC = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		at = as
		L = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = as
	L = fm
	goto q
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq != 0 {
		goto a3
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		ar = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + 1
	ar = h
ad:
	cA = ar
	cB = ar
a4:
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cA
	aW = cB
	aX = fl
	goto ac
a0:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	as = e
	aW = h
	aX = cs
	goto ac
a3:
	if !(ap <= aq^2147483647) {
		e8 = m.G1
		e9 = m.G23
		fa = *(*int32)(unsafe.Add(a, uint32(e9)))
		m.Env.PyErr_SetString(m, fa, e8+10099)
		a = m.M
		T = 0
		U = e
		V = J
		goto d
	}
	if h == e {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if fb != 1 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fc != -1 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fe = m.G10
	if fd != fe {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aS&3 != 0 {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G10
	if ff != fg {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = 2
	cw = 7
	if uint32(int32(uint32(aS)>>(uint(cv)%32))&cw) < uint32(int32(uint32(cu)>>(uint(cv)%32))&cw) {
		goto b
	}
	if aS&64 == 0 {
		goto a5
	}
	if cu&64 == 0 {
		goto b
	}
a5:
	fh = m.Env.PyUnicode_Resize(m, b+124, aq+ap)
	a = m.M
	if fh != 0 {
		au = e
		av = J
		goto h
	}
	aT = 0
	fi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fj = m.Env.PyUnicode_CopyCharacters(m, fi, ap, e, aT, aq)
	a = m.M
	if fj < aT {
		T = aT
		U = e
		V = J
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		ar = aU
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = cy
	cz = cy
a6:
	if aV == 0 {
		au = e
		av = J
		goto h
	}
	cA = aV
	cB = cz
	goto a4
b:
	fk = m.Env.PyUnicode_Concat(m, h, e)
	a = m.M
	aV = fk
	cz = h
	goto a6
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a3, dc, O, a4, aq, a5, ar, a6, dd, de, as, a7, at, a8 int32
	var P, df, dg, dh, di, dj, a9, au, av, ba, dk, bb, bc, aw, x, y int32
	var dl, dm, dn, do, bd, be, ax, z, dp, ay, q, dq, bf, az, bg, aA int32
	var bh, dr, Q, e, f, bi, bj, ds, aB, dt, G, bk, bl, du, dv, dw int32
	var aC, n, dx, dy, A, B, bm, bn, aD, aE, bo, bp, r, o, R, S int32
	var bq, C, br, bs, bt, bu, bv, T, bw, bx, by, bz, bA, bB, U, bC int32
	var bD, D, V, bE, bF, aF, bG, dz, W, s, p, dA, bH, dB, dC, dD int32
	var dE, dF, aG, bI, aH, bJ, dG, bK, aI, bL, dH, dI, aJ, X, aK, bM int32
	var bN, dJ, bO, dK, dL, d, H, Y, dM, bP, dN, dO, dP, dQ, bQ, dR int32
	var dS, bR, dT, bS, bT, bU, bV, t, bW, bX, dU, dV, aL, aM, bY, bZ int32
	var dW, Z, aa, ab, aN, aO, c, b0, b1, b2, b3, u, dX, dY, dZ, d0 int32
	var d1, b4, aP, b5, b6, d2, b7, d3, aQ, d4, d5, aR, d6, d7, aS, b8 int32
	var b9, d8, v, I, aT, ca, cb, aU, g, cc, cd, d9, ce, ea, cf, eb int32
	var ec, E, cg, ch, ed, ci, ee, cj, ef, eg, aV, aW, ck, cl, aX, cm int32
	var cn, aY, co, cp, cq, cr, cs, ac, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, eh, ei, ej, ek, J, ad, ae, aZ, a0, a1, cD, j, k, w int32
	var l, F, cE, af, cF, cG, cH, cI, cJ, cK, ag, cL, cM, ah, cN, cO int32
	var ai, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a2, aj, ak, cY, cZ, c0 int32
	var c1, i, h, al, c2, c3, am, c4, c5, K, an, el, em, en, ao, c6 int32
	var c7, ap, c8, c9, da, L, N int32
	var eo int64
	_, _, _ = dh, dP, en
	db = m.G0
	b = db - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	a3 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	eo = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	if l3 == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto I
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto J
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 28975
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 18628
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, P+88888, b+16)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	da = m.G1
	Fn3185(m, da+28947, 219, da+1049)
	a = m.M
	L = 0
	N = b
g:
	m.G0 = N + 128
	return L
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 28975
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 18628
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, an+88888, b+48)
	a = m.M
	goto e
af:
	K = x + 2
	goto c
ag:
	K = x + 3
	goto c
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ay = dp
ah:
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	if q == 0 {
		goto ai
	}
	dq = m.G5
	if q != dq {
		goto aj
	}
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bf != 0 {
		ay = bf
		goto ah
	}
	az = 0
	Q = az
	e = az
	f = az
ak:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	bj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[26])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aB, dt)
	a = m.M
	if G == bi {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	n = G
an:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G28
	if dx == dy {
		goto ao
	}
	r = n
	o = 0
	R = b + 84
	S = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	bq = 0
	C = Fn3178(m, r, R, S, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	if o == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if C == 0 {
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q
	if T == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f == 0 {
		i = C
		h = b
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		i = C
		h = b
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB == 0 {
		c0 = C
		c1 = f
		goto L
	}
	i = C
	h = b
a:
	al = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if al == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if am == 0 {
		L = i
		N = h
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		L = i
		N = h
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		L = i
		N = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	L = i
	N = h
	goto g
M:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aw = l2
		goto aq
	}
	au = l2
	av = b + 96 + l2<<2
	ba = a9
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if dk == 0 {
		K = au
		goto c
	}
	bb = au + 1
	bc = ba + -1
	if bc != 0 {
		au = bb
		av = av + 4
		ba = bc
		goto ar
	}
	aw = bb
aq:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = aw
	y = b + 96 + aw<<2
as:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if dl == 0 {
		K = x
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dm != 0 {
		goto at
	}
	K = x + 1
	goto c
ac:
	di = m.G1
	dj = Fn3225(m, l3, a4, b+80, b+96, l2, O, di+28975)
	a = m.M
	if dj < 0 {
		goto e
	}
	goto M
I:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto h
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	dd = m.G1
	de = Fn3225(m, l3, a4, b+80, b+96, l2, O, dd+28975)
	a = m.M
	if de < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto J
at:
	dn = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dn == 0 {
		goto af
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if do == 0 {
		goto ag
	}
	bd = x + 4
	if bd != 2 {
		x = bd
		y = y + 16
		goto as
	}
	goto h
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bh + 1
az:
	dr = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	Q = q
	e = aA
	f = dr
	goto ak
L:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	i = c0
	h = b
	goto a
b:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == D {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	bG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dz = m.G38
	W = 229
	if bG == aF {
		ad = D
		ae = W
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	if s == p {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	if bH&67108864 == 0 {
		goto aA
	}
	dB = Fn3226(m, s, p)
	a = m.M
	aJ = dB
N:
	X = 0
	if aJ == X {
		j = X
		k = X
		w = X
		l = D
		F = W
		goto d
	}
u:
	aK = m.G1
	Fn3185(m, aK+28947, 229, aK+1049)
	a = m.M
	Fn3228(m, z, b+120, b+112, b+116)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bO == bM {
		goto aB
	}
	dK = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ax, bN)
	a = m.M
	d = dK
aC:
	H = 232
	Y = 0
	if d == Y {
		ad = Y
		ae = H
		goto i
	}
	dM = m.G5
	if d != dM {
		goto aD
	}
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 15995
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bP+89139, b)
	a = m.M
	dQ = m.G5
	aZ = dQ
	a0 = Y
	a1 = H
O:
	cD = 0
	j = cD
	k = aZ
	w = cD
	l = a0
	F = a1
d:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Q
	if af == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cX = m.G1
	Fn3185(m, cX+28947, F, cX+1049)
	a = m.M
	a2 = 0
	if w == a2 {
		i = a2
		h = b
		goto a
	}
	aj = a2
	ak = w
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		i = aj
		h = b
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		i = aj
		h = b
		goto a
	}
	c0 = aj
	c1 = ak
	goto L
al:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bl, dv)
	a = m.M
	if dw == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aC = Fn3191(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	if aC == 0 {
		goto b
	}
	n = aC
	goto an
ao:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aD = 2
	aE = b + 80
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		r = B
		o = A
		R = aE
		S = aD
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = B
	o = A
	R = aE
	S = aD
	goto o
ap:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
i:
	aZ = 0
	a0 = ad
	a1 = ae
	goto O
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if -1 < dD {
		goto j
	}
	if -1 < bH {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dE&1073741824 == 0 {
		goto j
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dF&64 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if aG == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bI < 1 {
		ad = D
		ae = W
		goto i
	}
	aH = aG + 16
	bJ = bI
aJ:
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dG == p {
		goto u
	}
	bK = bJ + -1
	if bK == 0 {
		ad = D
		ae = W
		goto i
	}
	aH = aH + 4
	bJ = bK
	goto aJ
j:
	dI = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	aJ = dI
	goto N
aI:
	aI = s
aK:
	if aI == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if bL != p {
		aI = bL
		goto aK
	}
	goto u
aL:
	dH = m.G18
	aJ = base.B2i32(p == dH)
	goto N
aB:
	dL = m.Env.PyObject_GetAttr(m, ax, bN)
	a = m.M
	d = dL
	goto aC
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G9
	dS = m.G1
	if bQ == dR {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[28])))
	dT = m.G22
	if bQ != dT {
		goto aN
	}
aM:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aO
	}
	ab = d
	aN = bS
	aO = 1
P:
	if ab != 0 {
		c = ab
		b0 = aN
		b1 = aO
		goto Q
	}
	aZ = d
	a0 = Y
	a1 = H
	goto O
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	u = 0
aP:
	if b1 == 0 {
		goto aQ
	}
	dX = m.Env.PyDict_Size(m, c)
	a = m.M
	if b0 == dX {
		goto aR
	}
	dY = m.G1
	dZ = m.G6
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+33398)
	a = m.M
	v = 0
	I = -1
k:
	switch I + 1 {
	case 0:
		j = c
		k = 0
		w = u
		l = v
		F = H
		goto d
	case 1:
		cA = v
		goto S
	default:
		g = v
	}
l:
	if u == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	d9 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[29])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cf == 0 {
		goto aS
	}
	eb = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	E = eb
aT:
	if E != 0 {
		goto aU
	}
	cz = 233
aV:
	j = c
	k = 0
	w = g
	l = 0
	F = cz
	goto d
T:
	c = t
	b0 = 0
	b1 = 0
	goto Q
aN:
	if bR == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	t = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if t != 0 {
		goto aX
	}
	bW = 0
	j = bV
	k = d
	w = bW
	l = bW
	F = H
	goto d
aO:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	ab = d
	aN = bS
	aO = bU
	goto P
m:
	ab = Z
	aN = 0
	aO = aa
	goto P
aW:
	dW = m.Env.PyObject_GetIter(m, d)
	a = m.M
	Z = dW
	aa = 0
	goto m
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dU = m.G21
	if bX == dU {
		goto T
	}
	dV = m.G20
	if bX == dV {
		goto T
	}
	aL = m.Env.PyObject_GetIter(m, t)
	a = m.M
	aM = 0
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		Z = aL
		aa = aM
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		Z = aL
		aa = aM
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = aL
	aa = aM
	goto m
S:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	eh = m.Env.PyThreadState_Get(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3261(m, eh, ei, ej, ek)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	j = J
	k = J
	w = u
	l = cA
	F = 236
	goto d
V:
	cA = 0
	goto S
aY:
	ed = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[30])))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cj == 0 {
		goto aZ
	}
	ef = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, g, ci)
	a = m.M
	aV = ef
a0:
	if aV != 0 {
		goto a1
	}
	cz = 234
	goto aV
W:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cb + 1
	g = aU
	goto l
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c+16+aQ<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ca {
		g = aT
		goto l
	}
	cb = ca
	aU = aT
	goto W
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G21
	if b7 != d3 {
		goto a3
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ < d4 {
		goto a2
	}
	goto V
aR:
	d1 = m.Env.PyDict_Next(m, c, b+108, b+80, b+124)
	a = m.M
	if d1 == 0 {
		b4 = 0
		v = b4
		I = b4
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		v = aP
		I = 1
		goto k
	}
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + b6
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = d2
	I = b6
	goto k
a3:
	d5 = m.G20
	if b7 != d5 {
		goto a4
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d6 <= aR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d7+aR<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= b8 {
		g = aS
		goto l
	}
	cb = b8
	aU = aS
	goto W
a4:
	b9 = m.Env.PyIter_Next(m, c)
	a = m.M
	if b9 != 0 {
		g = b9
		goto l
	}
	d8 = Fn3260(m)
	a = m.M
	v = 0
	I = d8
	goto k
aS:
	ec = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	E = ec
	goto aT
aU:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if E != be {
		u = g
		goto aP
	}
	goto aY
aZ:
	eg = m.Env.PyObject_GetAttr(m, g, ci)
	a = m.M
	aV = eg
	goto a0
a1:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Q
	if ac == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	aj = aV
	ak = g
	goto aE
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ez = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68419
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bt = o + 4318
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
	bv = o + 18628
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, o+88888, b)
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
	Fn4298(m, bI+66549, 23, bI+1355)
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
	Fn4298(m, cY+66549, d, cY+1355)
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
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[35])))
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
	df = Fn4385(m, l3, l1+l2<<2, b+64, ad, b+96, l2, W, de+68419, ad)
	a = m.M
	if df < ad {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		ae = aJ
		goto aj
	}
	dg = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aK {
		goto ak
	}
	dh = m.G12
	*(*int32)(unsafe.Add(a, uint32(dh))) = aK + 1
ak:
	aL = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 89434
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, C+88888, b+32)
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
	dx = m.G12
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ba {
		goto aD
	}
	dy = m.G12
	*(*int32)(unsafe.Add(a, uint32(dy))) = ba + 1
aD:
	bb = m.G12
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
	bt = o + 5029
	goto ab
ac:
	bu = 1
	goto ad
ae:
	bv = o + 89434
	goto af
ag:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36])))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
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
	i = Fn4294(m, y, bT, bU, ay)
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
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aW
	}
	d = 56
	goto a
K:
	bO = Fn4300(m, av)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[38])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[36])))
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[39])))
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
	j = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[40])))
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
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, b6, d5)
	a = m.M
	if d6 != 0 {
		goto a9
	}
	d = 57
	goto a
Q:
	b7 = Fn4300(m, az)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[41])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[42])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[43])))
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
	cv = Fn4294(m, ej, b+68, -2147483647, cu)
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
	cD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[44])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[45])))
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
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	fo = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 18628
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+88888, b+48)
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
	Fn4649(m, d7+77748, 624, d7+1526)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 18628
	fl = m.G13
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, a1+88888, b+80)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[48])))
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
	Fn4649(m, dO+77748, aV, dO+1526)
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
	ei = Fn4767(m, l3, bH, b+104, a9, b+120, l2, ak, eh+77831, a9)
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
	ed = Fn4767(m, l3, bH, b+104, a6, b+120, l2, ak, ec+77831, a6)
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
	eq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[51])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		bh = bg
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[51])))
	bh = eu
au:
	ev = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[52])))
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
	eE = m.G20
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
	eR = m.G21
	if cK == eR {
		goto aE
	}
	eS = m.G20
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
	e4 = m.G26
	e5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[53])))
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
	dn = Fn4775(m, n, L)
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
	ez = m.G20
	if b6 == ez {
		goto aO
	}
	eA = m.G21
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
	fh = Fn4776(m)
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
	eG = m.G37
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn4684(m, cm, eH)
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
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[52])))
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
	eV = m.G38
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+88972, b)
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
	cS = 18628
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR + cS
	eY = m.G38
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, cR+37992, b+16)
	a = m.M
	aE = bv
	goto j
a9:
	cS = 89434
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
	e3 = Fn4773(m, e2, 2)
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
	fb = m.G27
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
	e7 = m.G26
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
	dv = 18628
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fi = m.G38
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, du+37992, b+32)
	a = m.M
	bC = q
	bD = bB
	bE = 0
	goto F
bj:
	dv = 89434
	goto bk
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	eQ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 56606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 18628
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, S+88888, b+48)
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
	Fn7211(m, c1+56590, 116, c1+2436)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 56606
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 18628
	eN = m.G13
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ao+88888, b+80)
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
	dh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[57])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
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
	Fn7211(m, cM+56590, g, cM+2436)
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
	db = Fn7273(m, l3, aW, b+128, aw, b+112, l2, R, da+56606, aw)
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
	c6 = Fn7273(m, l3, aW, b+128, at, b+112, l2, R, c5+56606, at)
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
	aE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[59])))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		V = 1
		i = aE
		goto H
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + bw
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[59])))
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
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+418016+X<<1))))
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
	Fn7211(m, bt+56590, 117, bt+2436)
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
	dp = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	dq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[60])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[61])))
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
	dz = m.G13
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+52105, b)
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
	dt = m.G11
	if c == dt {
		goto O
	}
	du = m.G12
	if c == du {
		goto O
	}
	dv = m.G5
	if c != dv {
		goto aH
	}
O:
	dw = m.G11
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
	dH = m.G13
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+52105, b+16)
	a = m.M
	g = 123
	e = c
	f = D
	goto a
aJ:
	T = 123
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[62])))
	r = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	if r == 0 {
		g = T
		e = c
		f = D
		goto a
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[63])))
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
	dO = m.G27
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
	d1 = m.G26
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
	dV = m.G43
	dW = m.G5
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	if dV != bK {
		s = bK
		goto b
	}
	dX = m.G43
	bL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bL {
		goto l
	}
	dY = m.G43
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = bM
	if bM != 0 {
		goto l
	}
	dZ = m.G43
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
l:
	d0 = m.G1
	bN = m.G5
	Fn7271(m, d, bN, d0+88800)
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
	ea = m.G43
	bX = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	if ea != bX {
		s = bX
		goto b
	}
	eb = m.G43
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bY {
		goto m
	}
	ec = m.G43
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bZ
	if bZ != 0 {
		goto m
	}
	ed = m.G43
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
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+89279, b+32)
	a = m.M
	aG = h
	goto s
T:
	d7 = m.G26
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[64])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = Fn7282(m, b+128, 4, eJ+eK+42, cw<<25>>31+int32(uint32(cw)>>2)&7)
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
	eL = m.G38
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	O = Fn7206(m, eM, b+124, -2147483647)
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
	Fn7286(m, O)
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
	eA = m.G26
	if ez == eA {
		u = af
		goto w
	}
	cq = Fn7285(m, af)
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
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+57143)
	a = m.M
	v = cr
	w = cs
	x = k
	y = c
	z = i
	goto e
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 29768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	d1 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aj
	}
	bz = z + 4318
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 0 {
		goto al
	}
	bA = 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, z+88888, b)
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
	Fn7499(m, bJ+29759, 372, bJ+2191)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[70])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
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
	c = Fn7493(m, B, bW, bX)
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
	ec = m.G21
	if b2 == ec {
		goto at
	}
	ed = m.G20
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
	ev = m.G11
	if l == ev {
		goto L
	}
	ew = m.G12
	if l == ew {
		goto L
	}
	ex = m.G5
	if l != ex {
		goto ay
	}
L:
	ey = m.G11
	cF = base.B2i32(l == ey)
az:
	ez = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[70])))
	if cF == 0 {
		goto aA
	}
	eA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[72])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[73])))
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
	cY = Fn7493(m, K, cW, cX)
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
	Fn7499(m, c3+29759, av, c3+2191)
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
	bK = m.G12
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
	dK = Fn7624(m, l3, l1+l2<<2, b+96, b+80, l2, aE, dJ+29768)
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
	dR = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bg {
		aj = X
		ak = Z
		al = Y
		goto f
	}
	dS = m.G12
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
	dZ = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < by {
		aj = ad
		ak = af
		al = ae
		goto f
	}
	d0 = m.G12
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
	bz = z + 5029
	goto ak
al:
	bA = 0
	goto am
a:
	dr = m.G1
	Fn7499(m, dr+29759, 401, dr+2191)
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
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d8)
	a = m.M
	if d9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn7512(m, aO)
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
	Fn7499(m, do+29759, 401, do+2191)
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
	eR = Fn7666(m)
	a = m.M
	if eR != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	eS = m.G1
	eT = m.G38
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, eS+37992, b+64)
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
	aw = eo + 18628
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
	ei = m.G38
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+88972, b+32)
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
	cc = 18628
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb + cc
	el = m.G38
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cb+37992, b+48)
	a = m.M
	goto g
bc:
	cc = 89434
	goto bd
a6:
	eq = m.G1
	cp = 0
	n = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		aw = eq + 89434
		ax = 1
		N = 0
		O = cp
		goto h
	}
	er = m.G1
	s = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		aw = er + 18628
		ax = 2
		N = n
		O = cp
		goto h
	}
	es = m.G1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if I == 0 {
		aw = es + 18628
		ax = 3
		N = n
		O = s
		goto h
	}
	et = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	eu = Fn7665(m, et, 4)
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
	aY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[74])))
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
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cI, eD)
	a = m.M
	if eE == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cJ = Fn7512(m, aX)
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
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cL, eI)
	a = m.M
	if eJ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn7512(m, aY)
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
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cQ, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cR = Fn7512(m, a0)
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
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, de, b, df, aI, aJ, a0, aK, dg, dh, A, as, di, dj, dk, at int32
	var a1, d, dl, a2, dm, a3, dn, au, do, dp, dq, a4, a5, dr, p, a6 int32
	var Q, ds, aL, B, dt, a7, aM, a8, aN, a9, du, C, D, E, ba, dv int32
	var aO, dw, ab, bb, bc, dx, dy, dz, bd, q, be, bf, bg, bh, dA, dB int32
	var dC, dD, r, bi, bj, dE, bk, dF, bl, dG, dH, aP, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, dI, dJ, dK, av, bz, bA, bB int32
	var s, dL, bC, dM, bD, dN, dO, F, t, bE, bF, bG, dP, dQ, dR, dS int32
	var bH, bI, bJ, bK, bL, bM, bN, aQ, bO, bP, aR, bQ, bR, bS, bT, dT int32
	var G, dU, dV, dW, h, bU, bV, bW, dX, bX, dY, bY, dZ, d0, x, aS int32
	var d1, bZ, d2, b0, d3, d4, z, b1, b2, b3, d5, b4, aT, aw, d6, d7 int32
	var d8, b5, c, b6, b7, d9, b8, ea, b9, eb, ec, y, aU, u, ed, ca int32
	var ee, cb, ef, eg, H, cc, cd, eh, ax, ei, ej, ek, ce, e, cf, cg int32
	var el, ch, ay, em, en, eo, ci, f, ep, cj, eq, ck, er, es, g, ac int32
	var cl, et, cm, cn, co, az, eu, ev, cp, ew, ex, ey, ez, I, eA, eB int32
	var v, cq, cr, cs, ct, eC, eD, cu, cv, R, S, cw, cx, eE, eF, eG int32
	var w, cy, cz, cA, J, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, cB, T, U, V, W, cC, cD, cE, cF, cG, aA, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ad, ae, af, ag, cU, j int32
	var k, l, i, n, o, cV, cW, aV, aW, aX, aY, cX, aB, aC, aD, aE int32
	var aF, aG, cY, cZ, ah, ai, aj, ak, al, am, an, ao, ap, aq, c0, c1 int32
	var K, L, N, O, c2, c3, c4, c5, c6, c7, X, Y, c8, Z, aa, c9 int32
	var da, P, aH, db, dc, dd, ar int32
	var eU int64
	_, _ = dk, dq
	aZ = 0
	de = m.G0
	b = de - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	df = m.G1
	eU = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == aZ {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 89434
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, au+88888, b)
	a = m.M
b:
	dd = m.G1
	Fn7925(m, dd+74153, 155, dd+2114)
	a = m.M
	ar = 0
d:
	m.G0 = b + 128
	return ar
w:
	if p != 0 {
		goto ad
	}
	a6 = m.G1
	Fn7925(m, a6+74153, 156, a6+2114)
	a = m.M
	P = 0
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ar = P
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < db {
		ar = P
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dc
	if dc != 0 {
		ar = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ar = P
	goto d
ae:
	dr = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	p = dr
	goto w
af:
	if A == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
i:
	dl = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[76])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a3 == 0 {
		goto ae
	}
	dn = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	p = dn
	goto w
u:
	if l2 != 1 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	d = at
	goto i
v:
	aK = 0
	dg = m.G1
	dh = Fn8017(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, dg+74669, aK)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dh < aK {
		goto af
	}
	if l2 != 0 {
		d = A
		goto i
	}
	if A != 0 {
		d = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 89434
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, as+88888, b+32)
	a = m.M
	goto b
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a0 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto v
ad:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aL = ds
ai:
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	if B == 0 {
		goto aj
	}
	dt = m.G5
	if B != dt {
		goto ak
	}
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if a7 != 0 {
		aL = a7
		goto ai
	}
	aM = 0
	C = aM
	D = aM
	E = aM
al:
	ba = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aO, dw)
	a = m.M
	if ab == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		q = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	q = ab
x:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+52))
	bg = *(*int32)(unsafe.Add(a, uint32(be)+56))
	if bg == 0 {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if bh == 0 {
		goto y
	}
	dA = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, q, p)
	a = m.M
	r = dA
z:
	if r != 0 {
		goto an
	}
	bx = q
	by = 0
ao:
	Fn7909(m, bx)
	a = m.M
	Fn7909(m, by)
	a = m.M
	dI = m.G46
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = Fn7924(m, Q, dJ)
	a = m.M
	if dK == 0 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = bz
	if av == bz {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	Fn7927(m, Q, D, C, E)
	a = m.M
	s = p
aq:
	dL = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[79])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bD == 0 {
		goto ar
	}
	dN = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	F = dN
as:
	if F != 0 {
		goto at
	}
	X = s
	Y = 162
c:
	c8 = m.G1
	Fn7925(m, c8+74153, Y, c8+2114)
	a = m.M
	Z = 0
	aa = X
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		P = Z
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		P = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	P = Z
	goto h
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a9 + 1
av:
	du = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = aN
	E = du
	goto al
e:
	if L == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if O == 0 {
		X = s
		Y = N
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		X = s
		Y = N
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		X = s
		Y = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = s
	Y = N
	goto c
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		K = am
		L = ao
		N = ap
		O = aq
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		K = am
		L = ao
		N = ap
		O = aq
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	K = am
	L = ao
	N = ap
	O = aq
	goto e
f:
	if ai == 0 {
		K = ah
		L = aj
		N = ak
		O = al
		goto e
	}
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
	goto n
A:
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		ah = aB
		ai = aD
		aj = aE
		ak = aF
		al = aG
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	if cZ != 0 {
		ah = aB
		ai = aD
		aj = aE
		ak = aF
		al = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ah = aB
	ai = aD
	aj = aE
	ak = aF
	al = aG
	goto f
o:
	cX = 0
	aB = cX
	aC = aV
	aD = aW
	aE = aX
	aF = aY
	aG = cX
	goto A
B:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if bK == 0 {
		goto aw
	}
	bN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bO {
		G = aQ
		goto D
	}
	bR = bO
	bS = aQ
	bT = bN + 823232
ax:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	dT = *(*int32)(unsafe.Add(a, uint32(bT)))
	G = dT
D:
	dU = m.G5
	if G != dU {
		h = G
		goto ay
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[80])))
	h = dW
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
az:
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	dX = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[81])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bY == 0 {
		goto aA
	}
	dZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	x = dZ
aB:
	if x != 0 {
		goto aC
	}
	aS = 0
	am = aS
	an = h
	ao = aS
	ap = 163
	aq = aS
	goto n
ap:
	Fn7927(m, Q, D, C, E)
	a = m.M
	X = p
	Y = 158
	goto c
F:
	bx = 0
	by = bw
	goto ao
G:
	bw = 0
	goto F
am:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aD
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bc, dy)
	a = m.M
	if dz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bd = Fn7944(m, aO)
	a = m.M
	if bd == 0 {
		goto G
	}
	q = bd
	goto x
y:
	if bf == 0 {
		goto aE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dB != 0 {
		dC = Fn8031(m, q, p)
		a = m.M
		r = dC
		goto z
	}
aE:
	dD = Fn8032(m, q, p)
	a = m.M
	r = dD
	goto z
an:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	dE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[82])))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bl == 0 {
		goto aF
	}
	dG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, r, bk)
	a = m.M
	aP = dG
aG:
	if aP == 0 {
		bw = r
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if D == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if C == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if E == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	s = aP
	goto aq
aF:
	dH = m.Env.PyObject_GetAttr(m, r, bk)
	a = m.M
	aP = dH
	goto aG
ar:
	dO = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	F = dO
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn7937(m, F, b+64|4, -2147483648)
	a = m.M
	if t == 0 {
		bE = 0
		aV = F
		aW = bE
		aX = bE
		aY = 162
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	dP = m.G11
	if t == dP {
		goto L
	}
	dQ = m.G12
	if t == dQ {
		goto L
	}
	dR = m.G5
	if t != dR {
		goto aH
	}
L:
	dS = m.G11
	bK = base.B2i32(t == dS)
	goto B
aH:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bH <= bI {
		bK = bI
		goto B
	}
	bJ = 0
	ah = bJ
	ai = t
	aj = bH
	ak = 162
	al = bJ
	goto f
aw:
	bP = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[83])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bQ {
		G = aR
		goto D
	}
	bR = bQ
	bS = aR
	bT = bP + 823560
	goto ax
aA:
	d0 = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	x = d0
	goto aB
aC:
	d1 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[84])))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if b0 == 0 {
		goto aI
	}
	d3 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, x, bZ)
	a = m.M
	z = d3
aJ:
	if z != 0 {
		goto aK
	}
	b1 = 0
	ad = b1
	ae = x
	af = 163
	ag = b1
g:
	cU = 0
	j = cU
	k = ad
	l = cU
	i = ae
	n = af
	o = ag
a:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if k == 0 {
		am = j
		an = h
		ao = l
		ap = n
		aq = o
		goto n
	}
	aB = j
	aC = k
	aD = h
	aE = l
	aF = n
	aG = o
	goto A
aI:
	d4 = m.Env.PyObject_GetAttr(m, x, bZ)
	a = m.M
	z = d4
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	d5 = m.G1
	b4 = 163
	aT = 0
	aw = m.Env.PyObject_Str(m, z)
	a = m.M
	if aw == aT {
		aV = z
		aW = h
		aX = aT
		aY = b4
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[85])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d8 = m.G10
	if d7 == d8 {
		c = aw
		goto aL
	}
	b5 = Fn8033(m, aw, d6)
	a = m.M
	if b5 == 0 {
		aV = z
		aW = h
		aX = aT
		aY = b4
		goto o
	}
	c = b5
aL:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	d9 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[81])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b9 == 0 {
		goto aM
	}
	eb = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	y = eb
aN:
	aU = 164
	u = 0
	if y != 0 {
		goto aO
	}
	ad = 0
	ae = c
	af = aU
	ag = u
	goto g
aM:
	ec = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	y = ec
	goto aN
aO:
	ed = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[86])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cb == 0 {
		goto aP
	}
	ef = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, y, ca)
	a = m.M
	H = ef
aQ:
	if H == 0 {
		ad = y
		ae = c
		af = aU
		ag = u
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	eh = m.G1
	ax = m.Env.PyObject_Str(m, H)
	a = m.M
	if ax == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[85])))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ek = m.G10
	if ej == ek {
		e = ax
		goto aR
	}
	ce = Fn8033(m, ax, ei)
	a = m.M
	if ce == 0 {
		goto Q
	}
	e = ce
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	el = m.G1
	ch = 165
	ay = m.Env.PyObject_Repr(m, s)
	a = m.M
	if ay == 0 {
		ad = e
		ae = c
		af = ch
		ag = u
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[85])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eo = m.G10
	if en == eo {
		f = ay
		goto aS
	}
	ci = Fn8033(m, ay, em)
	a = m.M
	if ci == 0 {
		ad = e
		ae = c
		af = ch
		ag = u
		goto g
	}
	f = ci
aS:
	ep = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[87])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if ck == 0 {
		goto aT
	}
	er = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, d, cj)
	a = m.M
	g = er
aU:
	ac = 166
	if g != 0 {
		goto aV
	}
	j = 0
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
aP:
	eg = m.Env.PyObject_GetAttr(m, y, ca)
	a = m.M
	H = eg
	goto aQ
Q:
	cT = 0
	j = cT
	k = cT
	l = H
	i = c
	n = aU
	o = u
	goto a
aT:
	es = m.Env.PyObject_GetAttr(m, d, cj)
	a = m.M
	g = es
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if et&1 == 0 {
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		I = g
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	I = g
s:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[88])))
	v = m.Env.PyObject_Format(m, I, eB)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	if v == 0 {
		j = g
		k = e
		l = f
		i = c
		n = ac
		o = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = 167
	R = Fn7937(m, eD, b+68, -2147483647)
	a = m.M
	if R != 0 {
		goto aX
	}
	j = cu
	k = e
	l = f
	i = c
	n = cv
	o = v
	goto a
aW:
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+48))
	if cn == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if co == 0 {
		goto t
	}
	az = m.T0[co].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if az == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ev = m.G26
	if eu == ev {
		I = az
		goto s
	}
	cp = Fn8034(m, az)
	a = m.M
	if cp != 0 {
		I = cp
		goto s
	}
	j = g
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
t:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew != 0 {
		j = g
		k = e
		l = f
		i = c
		n = ac
		o = u
		goto a
	}
	ex = m.G1
	ey = m.G13
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+57143)
	a = m.M
	j = g
	k = e
	l = f
	i = c
	n = ac
	o = u
	goto a
aX:
	S = m.Env.PyNumber_ToBase(m, R, int32(16))
	a = m.M
	if S == 0 {
		j = R
		k = e
		l = f
		i = c
		n = cv
		o = v
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	eE = m.G5
	if S != eE {
		w = S
		goto aY
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[80])))
	w = eG
aY:
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cy + 1
aZ:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	J = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aA = Fn8035(m, b+64, 13, eO+eP+eQ+eR+eS+eT+29, cB<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cB)>>(uint(V)%32))&W|(cC<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cC)>>(uint(V)%32))&W)|(cD<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cD)>>(uint(V)%32))&W)|(cE<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cE)>>(uint(V)%32))&W)|(cF<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cF)>>(uint(V)%32))&W)|(cG<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cG)>>(uint(V)%32))&W))
	a = m.M
	if aA == 0 {
		j = w
		k = e
		l = f
		i = c
		n = 161
		o = v
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		Z = aA
		aa = s
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		Z = aA
		aa = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Z = aA
	aa = s
	goto k
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, ay, cN, aj, ak, az, al, aA, am, cO, cP, aB, cQ, O, aC int32
	var an, cR, P, cS, cT, cU, Q, aD, aE, R, aF, ao, ap, aG, cV, S int32
	var aH, x, f, G, cW, cX, aI, y, cY, aJ, aK, aL, cZ, c0, c1, T int32
	var aM, aN, aO, aP, c2, c3, c4, c5, H, aQ, aR, aS, c6, aT, c7, aU int32
	var c8, c9, k, da, aV, aW, r, db, aX, aY, dc, dd, aZ, c, de, a0 int32
	var a1, s, a2, a3, a4, U, df, t, a5, dg, V, aq, a6, a7, a8, a9 int32
	var I, z, ba, bb, bc, J, bd, be, bf, bg, bh, bi, bj, bk, bl, W int32
	var dh, ar, u, di, bm, as, bn, at, bo, dj, v, d, e, dk, bp, dl int32
	var bq, dm, dn, p, q, X, br, bs, do, bt, dp, bu, dq, dr, bv, Y int32
	var bw, bx, ds, by, dt, bz, du, dv, i, bA, bB, dw, dx, K, bC, au int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, dy, bQ, dz int32
	var bR, dA, bS, bT, bU, Z, aa, bV, bW, A, bX, B, l, C, D, dB int32
	var bY, dC, dD, dE, bZ, dF, dG, dH, dI, j, b0, b1, b2, b3, dJ, dK int32
	var dL, dM, dN, av, b4, b5, dO, ab, w, b6, ac, b7, b8, b9, ca, ad int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ae, ck, cl, cm, cn, co, cp int32
	var dP, dQ, cq, dR, dS, dT, dU, E, cr, cs, ct, cu, cv, dV, dW, aw int32
	var ax, cw, cx, cy, cz, cA, g, h, af, cB, cC, n, o, ag, cD, cE int32
	var cF, cG, L, cH, F, ah, cI, cJ, ai, cK, cL, N int32
	var dX int64
	_, _, _ = cU, cY, c1
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	dX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto j
	}
	if aj == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 46852
	cY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aJ = y + 4318
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ae
	}
	aK = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto ag
	}
	aL = y + 18628
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, y+88888, b)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	aO = m.G1
	Fn7925(m, aO+46832, 524, aO+2114)
	a = m.M
	N = 0
h:
	m.G0 = b + 96
	return N
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		N = F
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		N = F
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cL
	if cL != 0 {
		N = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = F
	goto h
e:
	cH = m.G1
	Fn7925(m, cH+46832, L, cH+2114)
	a = m.M
	F = 0
	goto l
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if o == 0 {
		L = n
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		L = n
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	L = n
	goto e
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		n = g
		o = h
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		n = g
		o = h
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		n = g
		o = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = g
	o = h
	goto b
ai:
	if aI == 0 {
		goto aj
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	c4 = m.G38
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	H = Fn7937(m, c5, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if H != 0 {
		goto ak
	}
	L = 532
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[100])))
	aI = Fn8089(m, x, cX)
	a = m.M
	if G <= aI {
		goto ai
	}
	g = 531
	h = G
	goto a
D:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto G
	case 1:
		goto al
	default:
		goto ab
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto g
E:
	am = 0
	cO = m.G1
	cP = Fn8017(m, l3, l1+l2<<2, b+72, am, b+64, l2, aj, cO+46852, am)
	a = m.M
	if cP < am {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB != 0 {
		an = aB
		goto am
	}
	cQ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[100])))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	an = O
am:
	if l2 != 0 {
		x = an
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR != 0 {
		x = an
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 46852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 89434
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, P+88888, b+32)
	a = m.M
	goto j
F:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	goto E
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ao != 0 {
		x = ao
		goto i
	}
	cV = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[100])))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	x = S
	goto i
al:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	ao = R
	goto G
ac:
	aJ = y + 5029
	goto ad
ae:
	aK = 1
	goto af
ag:
	aL = y + 89434
	goto ah
aj:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[101])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aU == 0 {
		goto at
	}
	c8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	k = c8
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto av
	}
	n = 533
	o = 0
	goto b
ak:
	Fn8051(m, H, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	n = 532
	o = aS
	goto b
at:
	c9 = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	k = c9
	goto au
av:
	da = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[102])))
	r = m.Env.X_PyType_Lookup(m, aV, aW)
	a = m.M
	if r == 0 {
		goto aw
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(db)+136))
	if aX != 0 {
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		c = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	c = r
I:
	de = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[103])))
	s = m.Env.X_PyType_Lookup(m, a0, a1)
	a = m.M
	if s == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+136))
	if a3 != 0 {
		goto az
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	t = s
	a5 = a2
aB:
	dg = m.G28
	if a5 == dg {
		goto aC
	}
	I = t
	z = 0
	ba = b + 76
	bb = -2147483648
aD:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	J = Fn7937(m, I, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	if z == bc {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	if J == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ar = dh
aE:
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if u == 0 {
		goto aF
	}
	di = m.G5
	if u != di {
		goto aG
	}
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bm != 0 {
		ar = bm
		goto aE
	}
	as = 0
	v = as
	d = as
	e = as
aH:
	dk = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bq == 0 {
		goto aI
	}
	dm = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, f, bp)
	a = m.M
	p = dm
aJ:
	if p == 0 {
		goto c
	}
	q = Fn8082(m, p, x, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto aK
	}
	if 1073741823 < X {
		goto M
	}
	br = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[104])))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bu == bs {
		goto aL
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, q)
	a = m.M
	bv = dq
aM:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv < 0 {
		goto aN
	}
	if 1073741823 < Y {
		goto N
	}
	bw = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[101])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == bx {
		goto aO
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	i = du
aP:
	bA = 535
	if i == 0 {
		A = bA
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	K = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC < 1073741824 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	if K == bG {
		A = bA
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	if e == bJ {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	dy = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[106])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	if bR != 0 {
		goto aS
	}
	dA = m.Env.PyObject_Call(m, c, bQ, int32(0))
	a = m.M
	E = dA
P:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if E == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto f
	}
	cv = E
aT:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
f:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		F = cy
		goto l
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	F = cA
	goto l
u:
	g = 533
	h = 0
	goto a
ax:
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, r, k, aV)
	a = m.M
	if aZ == 0 {
		goto u
	}
	c = aZ
	goto I
aw:
	dc = m.G4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetObject(m, dd, aW)
	a = m.M
	goto u
p:
	aw = 533
	ax = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		g = aw
		h = ax
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		g = aw
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aw
	h = ax
	goto a
ay:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto p
az:
	U = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, s, k, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U == 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = U
	a5 = df
	goto aB
aC:
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aU:
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto R
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	I = V
	z = aq
	ba = b + 72
	bb = 1
	goto aD
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bn + 1
aW:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aX:
	dj = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = dj
	e = at
	goto aH
aI:
	dn = m.Env.PyObject_GetAttr(m, f, bp)
	a = m.M
	p = dn
	goto aJ
aS:
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+9520)
	a = m.M
	if dQ != 0 {
		goto S
	}
	cq = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		E = cq
		goto P
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		goto S
	}
	dS = m.G1
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+36487)
	a = m.M
S:
	E = 0
	goto P
d:
	bX = m.G1
	Fn7925(m, bX+46832, A, bX+2114)
	a = m.M
	Fn7926(m, W, b+88, b+84, b+92)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if D == 0 {
		w = l
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dB)+64))
	if bY != 0 {
		goto aY
	}
	dC = m.Env.PyObject_Call(m, c, D, int32(0))
	a = m.M
	j = dC
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if j == 0 {
		w = l
		goto v
	}
	dJ = m.G11
	if j == dJ {
		goto W
	}
	dK = m.G12
	if j == dK {
		goto W
	}
	dL = m.G5
	if j != dL {
		goto aZ
	}
W:
	dM = m.G11
	av = base.B2i32(j == dM)
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if av < 0 {
		w = l
		goto v
	}
	if av != 0 {
		goto a1
	}
	dO = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, dO, B, l, C)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	w = ab
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = v
	if ac == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ad = 533
	if d == 0 {
		g = ad
		h = w
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		g = ad
		h = w
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		g = ad
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ad
	h = w
	goto a
c:
	Z = 534
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		A = Z
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		A = Z
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		A = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	A = Z
	goto d
Y:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto c
aN:
	if 1073741823 < Y {
		goto c
	}
	bT = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto c
	}
	bU = q
	goto Y
aK:
	if 1073741823 < X {
		goto c
	}
	bS = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS == 0 {
		bU = p
		goto Y
	}
	goto c
aL:
	dr = m.Env.PyObject_SetAttr(m, f, bt, q)
	a = m.M
	bv = dr
	goto aM
aO:
	dv = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	i = dv
	goto aP
aR:
	au = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bE = au
a3:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto q
a2:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
	goto a3
a1:
	if B == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = v
	if ae == 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto B
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp == 0 {
		cv = d
		goto aT
	}
	goto f
aY:
	dD = m.G1
	dE = m.Env.Py_EnterRecursiveCall(m, dD+9520)
	a = m.M
	if dE != 0 {
		goto Z
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		j = bZ
		goto T
	}
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		goto Z
	}
	dG = m.G1
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+36487)
	a = m.M
Z:
	j = 0
	goto T
aZ:
	dN = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	av = dN
	goto a0
}
func Fn8119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ec = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 8518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+88888, b)
	a = m.M
c:
	cI = m.G1
	Fn7925(m, cI+8500, 787, cI+2114)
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
	Fn7925(m, cC+8500, 794, cC+2114)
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
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[101])))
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
	cM = Fn8017(m, l3, l1+l2<<2, b+56, af, b+52, l2, ad, cL+8518, af)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 8518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, L+88888, b+32)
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
	aw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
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
	F = Fn7937(m, E, aK, aL)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[87])))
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
	Fn7925(m, b2+8500, j, b2+2114)
	a = m.M
	Fn7926(m, R, b+76, b+68, b+72)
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
	d6 = m.G11
	if k == d6 {
		goto P
	}
	d7 = m.G12
	if k == d7 {
		goto P
	}
	d8 = m.G5
	if k != d8 {
		goto ay
	}
P:
	d9 = m.G11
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
	Fn8015(m, eb, A, o, B)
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
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[101])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[107])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[106])))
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
	a1 = Fn8084(m, p, da)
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
	dg = m.G26
	if a7 == dg {
		dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
		T = dh & 1
		goto h
	}
	di = m.G27
	if a7 == di {
		ed = *(*float64)(unsafe.Add(a, uint32(h)+8))
		T = base.F64_eq(ed, float64(0))
		goto h
	}
	dj = m.Env.PyObject_RichCompare(m, h, a6, int32(2))
	a = m.M
	a8 = Fn8048(m, dj)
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
	dB = m.G26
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
	dD = m.G27
	if bm == dD {
		ee = *(*float64)(unsafe.Add(a, uint32(g)+8))
		G = base.F64_eq(ee, float64(-2))
		goto i
	}
	dE = m.Env.PyObject_RichCompare(m, g, bl, int32(2))
	a = m.M
	bn = Fn8048(m, dE)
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
	dT = m.Env.Py_EnterRecursiveCall(m, dS+9520)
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
	m.Env.PyErr_SetString(m, dX, dV+36487)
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
	d1 = m.Env.Py_EnterRecursiveCall(m, d0+9520)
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
	m.Env.PyErr_SetString(m, d5, d3+36487)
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
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cM, b, cN, am, an, aK, ao, cO, cP, p, S, cQ, cR, cS, T int32
	var aL, e, ap, cT, aM, cU, aN, cV, U, cW, cX, cY, aO, aP, cZ, c int32
	var aQ, B, aR, aS, c0, c1, aT, c2, aU, c3, c4, g, c5, aV, aW, q int32
	var c6, aX, aY, c7, c8, aZ, d, c9, a0, a1, r, a2, a3, a4, V, da int32
	var s, a5, db, W, aq, a6, a7, a8, a9, J, C, ba, bb, bc, K, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, X, dc, ar, t, dd, bm, as, bn int32
	var at, bo, de, u, v, w, bp, D, bq, br, df, dg, bs, dh, bt, di int32
	var dj, h, au, bu, bv, E, bw, bx, L, dk, by, bz, x, bA, dl, bB int32
	var dm, bC, bD, bE, dn, do, bF, dp, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var dq, bO, dr, bP, ds, dt, du, bQ, dv, dw, dx, dy, F, bR, bS, bT int32
	var bU, dz, dA, av, aw, bV, bW, dB, dC, dD, dE, dF, G, H, dG, bX int32
	var ax, ay, I, N, i, bY, bZ, b0, b1, dH, dI, dJ, dK, dL, az, b2 int32
	var b3, dM, Y, Z, aA, b4, dN, dO, b5, b6, aB, b7, dP, b8, aa, b9 int32
	var ca, O, dQ, dR, dS, dT, aC, cb, cc, cd, dU, dV, dW, ab, ce, P int32
	var cf, f, ac, dX, aD, y, aE, cg, dY, dZ, ch, ci, j, k, cj, d0 int32
	var ck, d1, cl, d2, d3, cm, cn, co, cp, cq, cr, cs, ct, ad, d4, cu int32
	var cv, d5, d6, d7, ae, af, ag, cw, l, n, o, ah, cx, cy, aF, aG int32
	var aH, Q, cz, ai, cA, cB, cC, cD, cE, aI, aj, ak, cF, cG, z, A int32
	var cH, cI, al, cJ, cK, cL, R int32
	var d8 int64
	_, _, _, _, _, _ = cS, cY, dF, dT, dW, d7
	aJ = 0
	cM = m.G0
	b = cM - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	cN = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	if l3 == aJ {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 62941
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 89434
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, U+88888, b+64)
	a = m.M
b:
	cL = m.G1
	Fn7925(m, cL+62877, 976, cL+2114)
	a = m.M
	R = 0
e:
	m.G0 = b + 144
	return R
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if c != 0 {
		goto Z
	}
	aF = 0
	aG = 977
x:
	aH = 0
	Q = aF
	cz = aG
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	cE = m.G1
	Fn7925(m, cE+62877, cz, cE+2114)
	a = m.M
	aI = 0
	if c == aI {
		z = aI
		A = aH
		goto j
	}
	aj = aI
	ak = aH
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		z = aj
		A = ak
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		z = aj
		A = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = aj
	A = ak
j:
	if A == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if al == 0 {
		R = z
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		R = z
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		R = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	R = z
	goto e
ac:
	cZ = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	c = cZ
	goto w
ad:
	if p == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	cT = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[112])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aN == ap {
		goto ac
	}
	cV = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	c = cV
	goto w
u:
	if l2 != 1 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	e = T
	goto l
v:
	ao = 0
	cO = m.G1
	cP = Fn8017(m, l3, l1+l2<<2, b+120, ao, b+116, l2, am, cO+62941, ao)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cP < ao {
		goto ad
	}
	if l2 != 0 {
		e = p
		goto l
	}
	if p != 0 {
		e = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S + 62941
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 89434
	cQ = m.G13
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+88888, b+96)
	a = m.M
	goto b
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	goto v
Z:
	aQ = 0
	B = Fn8037(m, c, 1, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	if B == 0 {
		aF = aQ
		aG = 978
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c0 = m.G5
	if B != c0 {
		goto c
	}
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[113])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aU == 0 {
		goto ag
	}
	c3 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, e, aT)
	a = m.M
	g = c3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	if g != 0 {
		goto ai
	}
	aF = 0
	aG = 979
	goto x
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	aH = n
	Q = l
	cz = o
	goto aa
f:
	cw = 0
	l = cw
	n = cw
	o = ag
	goto a
z:
	ag = 979
	goto f
g:
	l = ae
	n = 0
	o = af
	goto a
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = m.G21
	if b4 == dN {
		goto aj
	}
	dO = m.G20
	if b4 != dO {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 2 {
		O = b5
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b7 {
		b8 = b6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b7 + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = dP
al:
	aa = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	j = aB
	k = aa
n:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	d0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[112])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if cl == cj {
		goto an
	}
	d2 = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, k)
	a = m.M
	cm = d2
ao:
	cn = 0
	if cn <= cm {
		goto ap
	}
	l = cn
	n = j
	o = 983
	goto a
ag:
	c4 = m.Env.PyObject_GetAttr(m, e, aT)
	a = m.M
	g = c4
	goto ah
ai:
	c5 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[102])))
	q = m.Env.X_PyType_Lookup(m, aV, aW)
	a = m.M
	if q == 0 {
		goto aq
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	if aX != 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		d = q
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
	d = q
B:
	c9 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[103])))
	r = m.Env.X_PyType_Lookup(m, a0, a1)
	a = m.M
	if r == 0 {
		goto as
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+136))
	if a3 != 0 {
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	s = r
	a5 = a2
av:
	db = m.G28
	if a5 == db {
		goto aw
	}
	J = s
	C = 0
	ba = b + 124
	bb = -2147483648
ax:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	K = Fn7937(m, J, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	if C == bc {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	if K == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ar = dc
ay:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto az
	}
	dd = m.G5
	if t != dd {
		goto aA
	}
az:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bm != 0 {
		ar = bm
		goto ay
	}
	as = 0
	u = as
	v = as
	w = as
aB:
	bp = 0
	D = Fn8037(m, c, 1, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto aC
	}
	G = bp
	H = 980
d:
	Fn7909(m, G)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn7909(m, dG)
	a = m.M
	bX = m.G1
	Fn7925(m, bX+62877, H, bX+2114)
	a = m.M
	Fn7926(m, X, b+136, b+140, b+132)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	N = m.Env.PyTuple_FromArray(m, b+120, int32(3))
	a = m.M
	if N == 0 {
		Z = I
		goto q
	}
	i = Fn7938(m, d, N, 0)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if i == 0 {
		Z = I
		goto q
	}
	dH = m.G11
	if i == dH {
		goto H
	}
	dI = m.G12
	if i == dI {
		goto H
	}
	dJ = m.G5
	if i != dJ {
		goto aD
	}
H:
	dK = m.G11
	az = base.B2i32(i == dK)
aE:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if az < 0 {
		Z = I
		goto q
	}
	if az != 0 {
		goto aF
	}
	dM = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, dM, ax, ay, I)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	Z = Y
q:
	Fn7927(m, X, v, u, w)
	a = m.M
	l = Z
	n = 0
	o = 979
	goto a
ar:
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, q, g, aV)
	a = m.M
	if aZ == 0 {
		goto z
	}
	d = aZ
	goto B
aq:
	c7 = m.G4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetObject(m, c8, aW)
	a = m.M
	ag = 979
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	G = h
	H = au
	goto d
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = m.G1
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+22310, b+48)
	a = m.M
	goto J
p:
	av = 979
	aw = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		ae = aw
		af = av
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		ae = aw
		af = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = aw
	af = av
	goto g
as:
	dz = m.G4
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetObject(m, dA, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto p
at:
	V = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, r, g, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = V
	a5 = da
	goto av
aw:
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aH:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	J = W
	C = aq
	ba = b + 120
	bb = 1
	goto ax
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 1
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aK:
	de = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = at
	w = de
	goto aB
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	df = m.G5
	if D != df {
		goto M
	}
	dg = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[114])))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bt == 0 {
		goto aL
	}
	di = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, e, bs)
	a = m.M
	h = di
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	au = 981
	if h != 0 {
		goto aN
	}
	G = 0
	H = au
	goto d
M:
	if v == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	dq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[106])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+64))
	if bP != 0 {
		goto aO
	}
	ds = m.Env.PyObject_Call(m, d, bO, int32(0))
	a = m.M
	F = ds
N:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if F == 0 {
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
aL:
	dj = m.Env.PyObject_GetAttr(m, e, bs)
	a = m.M
	h = dj
	goto aM
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if bv == 0 {
		goto aG
	}
	E = m.T0[bv].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		Fn8128(m)
		a = m.M
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	dk = Fn8138(m, c, L, E)
	a = m.M
	if dk < L {
		G = L
		H = au
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	x = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	bA = 982
	if x == 0 {
		G = L
		H = bA
		goto d
	}
	dl = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bB {
		goto aP
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bB + 1
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		goto aQ
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bE + 1
aQ:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = do
	bF = 0
	dp = Fn8138(m, c, 1, x)
	a = m.M
	if dp < bF {
		G = bF
		H = bA
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto M
aO:
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+9520)
	a = m.M
	if du != 0 {
		goto S
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, d, bO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		F = bQ
		goto N
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto S
	}
	dw = m.G1
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+36487)
	a = m.M
S:
	F = 0
	goto N
aF:
	Fn7909(m, ax)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn7909(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	Fn7909(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	Fn7927(m, X, v, u, w)
	a = m.M
	goto c
aD:
	dL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	az = dL
	goto aE
T:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	d4 = Fn8060(m)
	a = m.M
	if d4 == ad {
		goto aR
	}
	l = y
	n = ad
	o = ac
	goto a
ak:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	ac = 983
	if f == 0 {
		ag = ac
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	y = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	if y != 0 {
		goto aS
	}
	cr = 0
	goto T
aT:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
aU:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		j = ab
		k = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
	j = ab
	k = P
	goto n
A:
	if O < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dQ = m.G1
	dR = m.G38
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+88972, b)
	a = m.M
	ag = 983
	goto f
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 2 {
		goto aT
	}
	O = ca
	goto A
aV:
	aC = 0
	cb = 983
	if O < aC {
		ae = aC
		af = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cc = m.G1
	if O != 0 {
		goto aW
	}
	cd = 18628
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	dU = m.G38
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, cc+37992, b+16)
	a = m.M
	l = aC
	n = 0
	o = cb
	goto a
aW:
	cd = 89434
	goto aX
aS:
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == 0 {
		cr = 1
		goto T
	}
	cg = 0
	dY = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dZ = Fn8059(m, dY)
	a = m.M
	if !(cg <= dZ) {
		l = y
		n = cg
		o = ac
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j = y
	k = aE
	goto n
an:
	d3 = m.Env.PyObject_SetAttr(m, e, ck, k)
	a = m.M
	cm = d3
	goto ao
ap:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
aY:
	aj = j
	ak = j
	goto ab
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	cu = m.G1
	if y != 0 {
		goto aZ
	}
	cv = 18628
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	d5 = m.G38
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cu+37992, b+32)
	a = m.M
	l = y
	n = ad
	o = ac
	goto a
aZ:
	cv = 89434
	goto a0
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dU = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 80064
	c2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	aU = w + 4318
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
	aW = w + 18628
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, w+88888, b)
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
	Fn7925(m, a1+79968, 1562, a1+2114)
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
	Fn7925(m, cJ+79968, 1563, cJ+2114)
	a = m.M
	D = 0
	goto j
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[103])))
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
	G = Fn7937(m, F, be, bf)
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
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[117])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[118])))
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
	Fn7925(m, b9+79968, u, b9+2114)
	a = m.M
	Fn7926(m, Z, b+104, b+100, b+108)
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
	dO = m.G11
	if h == dO {
		goto P
	}
	dP = m.G12
	if h == dP {
		goto P
	}
	dQ = m.G5
	if h != dQ {
		goto aE
	}
P:
	dR = m.G11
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
	Fn8015(m, dT, A, j, B)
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
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[102])))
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
	cV = Fn8017(m, l3, l1+l2<<2, b+64, ao, b+88, l2, ak, cU+80064, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 80064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 89434
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+88888, b+32)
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
	aU = w + 5029
	goto aj
ak:
	aV = 1
	goto al
am:
	aW = w + 89434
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
	dz = m.Env.Py_EnterRecursiveCall(m, dy+9520)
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
	m.Env.PyErr_SetString(m, dD, dB+36487)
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
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[119])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[117])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[120])))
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
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+9520)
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
	m.Env.PyErr_SetString(m, dN, dL+36487)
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
func Fn8188(m *base.Module, l0 int32, l1 int32) int32 {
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
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[77])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[121])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[122])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[123])))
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
	dK = m.G11
	if l == dK {
		goto v
	}
	dL = m.G12
	if l == dL {
		goto v
	}
	dM = m.G5
	if l != dM {
		goto an
	}
v:
	dN = m.G11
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
	dO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[124])))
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
	n = Fn7937(m, J, bu, bv)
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
	dV = m.G11
	if n == dV {
		goto A
	}
	dW = m.G12
	if n == dW {
		goto A
	}
	dX = m.G5
	if n != dX {
		goto as
	}
A:
	dY = m.G11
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[77])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[125])))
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
	bR = Fn7937(m, L, bO, bP)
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
	Fn7925(m, dv+30892, d, dv+2114)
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
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, a6, dC)
	a = m.M
	if dD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn7944(m, aw)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[77])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[126])))
	d8 = m.G11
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
	dQ = m.G15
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
	bp = Fn7944(m, aA)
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
	d1 = m.G15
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
	bJ = Fn7944(m, aD)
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
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77])))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[127])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	h = Fn7937(m, eg, b+12, -2147483647)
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
	ec = m.G15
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
	b2 = Fn7944(m, aG)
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
	eh = m.G20
	if b6 == eh {
		goto aI
	}
	ei = m.G21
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
	em = m.G20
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
	av = Fn7937(m, A, au, at)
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
	er = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[124])))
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
	o = Fn7937(m, y, an, am)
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
	eo = m.G37
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = Fn8014(m, ci, ep)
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
	et = m.G15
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
	co = Fn7944(m, aO)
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
	ey = m.G11
	if o == ey {
		goto Y
	}
	ez = m.G12
	if o == ez {
		goto Y
	}
	eA = m.G5
	if o != eA {
		goto aY
	}
Y:
	eB = m.G11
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
	eC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[77])))
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[121])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[122])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[125])))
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
	ar = Fn7937(m, z, aq, ap)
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
	eE = m.G15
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
	cF = Fn7944(m, aR)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[129])))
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
	eP = m.G15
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
	cV = Fn7944(m, aT)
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
func Fn10557(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, cZ, b, s, c0, af, v, c1, az, ag, aA, ah, aB, c2, t, d int32
	var e, ai, c3, aC, O, aj, c4, c5, c6, aD, aE, c7, c8, k, aF, aG int32
	var c9, aH, aI, w, da, aJ, aK, db, dc, aL, f, dd, aM, aN, x, aO int32
	var aP, aQ, P, de, y, aR, df, Q, ak, aS, aT, aU, aV, aW, K, D int32
	var aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, L, dg, al, z, dh, a6 int32
	var am, a7, an, a8, di, R, h, i, a9, ba, dj, dk, g, bb, bc, dl int32
	var A, dm, dn, do, ao, dp, dq, dr, ds, dt, ap, du, dv, dw, dx, dy int32
	var bd, dz, dA, dB, dC, aq, be, bf, N, bg, bh, bi, bj, E, n, F int32
	var G, dD, bk, dE, l, bl, bm, bn, S, ar, bo, bp, bq, br, bs, bt int32
	var dF, bu, dG, bv, dH, dI, dJ, bw, dK, dL, dM, dN, j, bx, by, bz int32
	var bA, dO, dP, dQ, dR, dS, as, bB, bC, dT, T, B, bD, U, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, V, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dU, dV int32
	var b9, dW, dX, dY, dZ, H, ca, cb, cc, cd, ce, W, cf, cg, ch, ci int32
	var cj, ck, o, p, X, cl, cm, cn, Y, co, cp, cq, cr, cs, I, ct int32
	var at, d0, C, u, d1, cu, d2, d3, d4, d5, d6, au, cv, cw, av, d7 int32
	var cx, aw, cy, d8, d9, ax, cz, cA, Z, cB, cC, ea, cD, eb, cE, aa int32
	var cF, cG, cH, cI, ec, cJ, ed, cK, ee, ef, cL, ab, cM, cN, cO, cP int32
	var cQ, cR, ac, cS, cT, ad, cU, cV, cW, J, q, r, cX, cY, ae int32
	ay = 0
	cZ = m.G0
	b = cZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	af = c0
ai:
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	if v == 0 {
		goto aj
	}
	c1 = m.G5
	if v != c1 {
		goto ak
	}
aj:
	az = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if az != 0 {
		af = az
		goto ai
	}
	ag = 0
	t = ag
	d = ag
	e = ag
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3
	aC = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	if aj != c4 {
		goto am
	}
	aD = 24
an:
	aE = *(*int32)(unsafe.Add(a, uint32(O+aD)))
	if aE == 0 {
		goto P
	}
	c7 = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, aC, -2147483646, 0)
	a = m.M
	k = c7
ao:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto ap
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	I = aF
e:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	at = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d0 = m.G15
	if at == ct {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d0)))
	if C != u {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	Z = at
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	ea = m.G12
	cD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < cD {
		goto as
	}
	eb = m.G12
	*(*int32)(unsafe.Add(a, uint32(eb))) = cD + 1
as:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = t
	if aa == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ec = m.G12
	if e == 0 {
		J = ec
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = m.G12
	if 1073741823 < cJ {
		J = ed
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	ee = m.G12
	if cK != 0 {
		J = ee
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ef = m.G12
	J = ef
g:
	if I == 0 {
		ae = J
		goto o
	}
	q = J
	r = I
a:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		ae = q
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		ae = q
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ae = q
o:
	m.G0 = b + 32
	return ae
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
at:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
au:
	c2 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	t = v
	d = ah
	e = c2
	goto al
P:
	c8 = m.Env.PyObject_VectorcallDict(m, O, aC, int32(-2147483646), int32(0))
	a = m.M
	k = c8
	goto ao
am:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if c5&8 == 0 {
		goto P
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aD = c6
	goto an
ap:
	c9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[133])))
	w = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if w == 0 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(da)+136))
	if aJ != 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		f = w
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
	f = w
Q:
	dd = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[134])))
	x = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if x == 0 {
		goto ax
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto ay
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = x
	aR = aO
aA:
	df = m.G28
	if aR == df {
		goto aB
	}
	aW = b + 12
	K = y
	D = 0
	aX = -2147483648
aC:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	c = Fn10447(m, K, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if D == aY {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	if c == a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto S
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(L)+92))
	al = dg
aD:
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if z == 0 {
		goto aE
	}
	dh = m.G5
	if z != dh {
		goto aF
	}
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a6 != 0 {
		al = a6
		goto aD
	}
	am = 0
	R = am
	h = am
	i = am
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aH:
	ba = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	g = m.Env.PyObject_VectorcallMethod(m, dk, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto T
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if g == 0 {
		goto h
	}
	dl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[137])))
	dm = m.G5
	if A != dm {
		goto aI
	}
	dn = m.G5
	do = m.G11
	if g != dn {
		goto i
	}
	l = do
b:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto U
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	if S == ar {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dF = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[138])))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if bv != 0 {
		goto aJ
	}
	dH = m.Env.PyObject_Call(m, f, bu, int32(0))
	a = m.M
	H = dH
V:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if H != 0 {
		goto aK
	}
	o = 0
	p = c
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cn {
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto v
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	if o == cq {
		I = p
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		I = p
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		I = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	I = p
	goto e
aJ:
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+9520)
	a = m.M
	if dV != 0 {
		goto X
	}
	b9 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, f, bu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 != 0 {
		H = b9
		goto V
	}
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW != 0 {
		goto X
	}
	dX = m.G1
	dY = m.G16
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetString(m, dZ, dX+36487)
	a = m.M
X:
	H = 0
	goto V
aL:
	if E == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM
	if n == bM {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	if F == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = R
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	if V == bT {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if d == 0 {
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto D
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		q = b6
		r = c
		goto a
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	q = b8
	r = c
	goto a
j:
	bD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	if U == 0 {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		o = B
		p = c
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		o = B
		p = c
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		o = B
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = B
	p = c
	goto c
H:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto Y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto Z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if j == 0 {
		B = n
		goto j
	}
	dO = m.G11
	if j == dO {
		goto aa
	}
	dP = m.G12
	if j == dP {
		goto aa
	}
	dQ = m.G5
	if j != dQ {
		goto aM
	}
aa:
	dR = m.G11
	as = base.B2i32(j == dR)
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if as < 0 {
		B = n
		goto j
	}
	if as != 0 {
		goto aL
	}
	dT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10463(m, dT, E, n, F)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	B = T
	goto j
aO:
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+9520)
	a = m.M
	if dJ != 0 {
		goto ac
	}
	bw = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, f, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		j = bw
		goto H
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		goto ac
	}
	dL = m.G1
	dM = m.G16
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+36487)
	a = m.M
ac:
	j = 0
	goto H
h:
	bj = m.G1
	Fn10439(m, bj+2868, 146, bj+2030)
	a = m.M
	Fn10538(m, L, b+28, b+20, b+24)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if G == 0 {
		B = n
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+64))
	if bk != 0 {
		goto aO
	}
	dE = m.Env.PyObject_Call(m, f, G, int32(0))
	a = m.M
	j = dE
	goto H
i:
	bg = m.Env.PyObject_RichCompare(m, g, A, int32(2))
	a = m.M
	if bg != 0 {
		l = bg
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
d:
	o = N
	p = 0
	goto c
aw:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, w, k, aH)
	a = m.M
	if aL != 0 {
		f = aL
		goto Q
	}
	N = 0
	goto d
av:
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, aI)
	a = m.M
	N = 0
	goto d
q:
	aq = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		N = aq
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		N = aq
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = aq
	goto d
ax:
	dB = m.G4
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetObject(m, dC, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
ay:
	P = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, x, k, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = P
	aR = de
	goto aA
aB:
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
aP:
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto ad
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	aW = b + 8
	K = Q
	D = ak
	aX = 1
	goto aC
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
aR:
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
aS:
	di = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	R = z
	h = an
	i = di
	goto aG
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G27
	if ao == dp {
		goto i
	}
	dq = m.G26
	if ao != dq {
		goto aT
	}
	dr = m.G11
	if g == A {
		l = dr
		goto b
	}
	goto i
aT:
	ds = m.G32
	if ao != ds {
		goto i
	}
	dt = m.G11
	if g == A {
		l = dt
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	du = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ap != du {
		goto ae
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if dv != dw {
		goto ae
	}
	dx = m.G11
	if ap == 1 {
		l = dx
		goto b
	}
	dy = m.G11
	bd = 16
	dz = m.Env.Memcmp(m, g+bd, A+bd, ap)
	a = m.M
	if dz == 0 {
		l = dy
		goto b
	}
ae:
	dA = m.G12
	l = dA
	goto b
aM:
	dS = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	as = dS
	goto aN
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto af
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ce = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	if W == 0 {
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	if d == 0 {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if e == 0 {
		q = l
		r = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		q = l
		r = c
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		q = l
		r = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = l
	r = c
	goto a
f:
	cL = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = t
	if ab == 0 {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cU {
		goto O
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV
	if cV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
O:
	cW = m.G1
	Fn10439(m, cW+2868, 145, cW+2030)
	a = m.M
	J = 0
	goto g
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if cu&67108864 == 0 {
		goto aU
	}
	d2 = Fn10559(m, C, u)
	a = m.M
	ax = d2
ag:
	if ax == 0 {
		goto f
	}
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+88))
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = cA
	if cz == cA {
		goto l
	}
	Z = cz
	goto ar
aU:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+84))
	if -1 < d4 {
		goto k
	}
	if -1 < cu {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if d5&1073741824 == 0 {
		goto k
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if d6&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if au == 0 {
		goto aV
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if cv < 1 {
		goto f
	}
	cw = cv
	av = au + 16
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if d7 == u {
		goto ah
	}
	cx = cw + -1
	if cx == 0 {
		goto f
	}
	cw = cx
	av = av + 4
	goto aW
k:
	d9 = m.Env.PyErr_GivenExceptionMatches(m, C, u)
	a = m.M
	ax = d9
	goto ag
aV:
	aw = C
aX:
	if aw == 0 {
		goto aY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if cy != u {
		aw = cy
		goto aX
	}
	goto ah
aY:
	d8 = m.G18
	ax = base.B2i32(u == d8)
	goto ag
}
