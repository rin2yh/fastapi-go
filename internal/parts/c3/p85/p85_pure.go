//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p84"
	"unsafe"
)

func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eG = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 28137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 102944
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, al+102398, b)
	a = m.M
b:
	bj = m.G1
	Fn2173(m, bj+28114, 580, bj+1168)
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
	Fn2173(m, ds+28114, ah, ds+1168)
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
	dJ = m.G17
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
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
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
	dA = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dz+28137)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 28137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 102944
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, aj+102398, b+32)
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
	aJ = Fn2176(m, aI)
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
	dW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	aS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[4])))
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
	J = Fn2169(m, U, bY, bX)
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
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	aK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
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
	e = Fn2169(m, S, bx, by)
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
	dO = m.G17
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
	aL = Fn2176(m, aK)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[6])))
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
	dY = m.G17
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bO, dZ)
	a = m.M
	if d0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bP = Fn2176(m, aS)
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
	d9 = m.G17
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, cq, ea)
	a = m.M
	if eb == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cr = Fn2176(m, aU)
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
	el = m.G20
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
	er = m.G20
	if N == er {
		X = au
		goto j
	}
	goto i
a1:
	ax = m.G1
	Fn2173(m, ax+28114, 587, ax+1168)
	a = m.M
	Fn2310(m, r, b+72, b+68, b+76)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[8])))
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
	ac = Fn2169(m, G, ay, az)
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
	Fn2210(m, ac, c8, c8)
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
	ex = m.G17
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cT, ey)
	a = m.M
	if ez == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cU = Fn2176(m, a6)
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
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fo = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 102944
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ab+102398, b)
	a = m.M
c:
	cX = m.G1
	Fn2639(m, cX+83973, 47, cX+1655)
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
	dc = m.G11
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
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[12])))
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
	Fn2623(m, t)
	a = m.M
	Fn2623(m, z)
	a = m.M
	Fn2623(m, x)
	a = m.M
	Fn2623(m, w)
	a = m.M
	Fn2623(m, v)
	a = m.M
	Fn2623(m, u)
	a = m.M
	cS = m.G1
	Fn2639(m, cS+83973, y, cS+1655)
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
	bc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[10])))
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
	c1 = Fn2680(m, l3, l1+l2<<2, b+80, b+60, l2, ax, c0+84154)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 102944
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+102398, b+32)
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
	dd = m.G25
	if az != dd {
		goto aq
	}
	de = m.G25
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
	dh = m.G22
	if az == dh {
		di = m.G22
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = dk
		goto y
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[11])))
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
	i = Fn2681(m, E, K)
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
	dt = m.G11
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
	br = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[12])))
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
	j = Fn2681(m, F, 1)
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
	du = m.G25
	if aB != du {
		goto ax
	}
	dv = m.G25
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
	dy = m.G22
	if aB == dy {
		dz = m.G22
		dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
		dB = m.T0[dA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = dB
		goto C
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[11])))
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
	dK = m.G11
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
	bA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[13])))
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
	dL = m.G25
	if aE != dL {
		goto aF
	}
	dM = m.G25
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
	dP = m.G22
	if aE == dP {
		dQ = m.G22
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
		dS = m.T0[dR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = dS
		goto F
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[11])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[13])))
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
	o = Fn2681(m, H, 1)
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
	l = Fn2681(m, G, bC)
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
	d1 = m.G11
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
	d2 = m.G25
	if aG != d2 {
		goto aN
	}
	d3 = m.G25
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
	d6 = m.G22
	if aG == d6 {
		d7 = m.G22
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aj = d9
		goto K
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[11])))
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
	ei = m.G11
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[16])))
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
	bW = Fn2689(m, b+80, 10, ex+ey+ez+eA+eB+48, bS<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bS)>>(uint(Q)%32))&R|(bR<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bR)>>(uint(Q)%32))&R)|(bT<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bT)>>(uint(Q)%32))&R)|(bU<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bU)>>(uint(Q)%32))&R)|(bV<<(uint(O)%32)>>(uint(P)%32)+int32(uint32(bV)>>(uint(Q)%32))&R))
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
	ej = m.G25
	if aI != ej {
		goto aR
	}
	ek = m.G25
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
	en = m.G22
	if aI == en {
		eo = m.G22
		ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
		eq = m.T0[ep].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		al = eq
		goto N
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[11])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[12])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[17])))
	s = m.Env.PyObject_RichCompare(m, B, eH, int32(2))
	a = m.M
	if s == 0 {
		T = B
		U = aN
		V = aM
		goto d
	}
	eI = m.G23
	if s == eI {
		goto T
	}
	eJ = m.G24
	if s == eJ {
		goto T
	}
	eK = m.G5
	if s != eK {
		goto aU
	}
T:
	eL = m.G23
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
	eN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	aP = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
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
	p = Fn2641(m, I, b+64|4, -2147483648)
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
	eS = m.G11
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
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = Fn2689(m, b+64, 3, e7+75, co<<25>>31+int32(uint32(co)>>2)&7)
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
	eP = m.G17
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cg, eQ)
	a = m.M
	if eR == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	ch = Fn2646(m, aP)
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
	eT = m.G25
	if aQ != eT {
		goto a2
	}
	eU = m.G25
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
	eX = m.G22
	if aQ == eX {
		eY = m.G22
		eZ = *(*int32)(unsafe.Add(a, uint32(eY)+44))
		e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		an = e0
		goto ab
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[11])))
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
		e9 = m.G32
		fa = *(*int32)(unsafe.Add(a, uint32(e9)))
		m.Env.PyErr_SetString(m, fa, e8+11322)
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
	fe = m.G11
	if fd != fe {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aS&3 != 0 {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G11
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
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, da, b, a4, aH, aI, a5, aJ, a6, aK, a7, db, a8, dc, a9, dd int32
	var ae, ba, aL, bb, de, af, bc, aM, df, ag, dg, dh, di, ah, bd, be int32
	var ai, bf, bg, aj, bh, aN, aO, aP, bi, dj, ak, bj, aQ, dk, al, bk int32
	var am, an, dl, bl, aR, dm, bm, dn, z, do, bn, bo, bp, dp, dq, dr int32
	var ao, bq, br, ap, bs, bt, bu, ds, c, aq, aS, ar, A, r, g, f int32
	var bv, dt, du, G, H, bw, bx, aT, aU, by, bz, s, w, as, at, bA int32
	var d, bB, bC, bD, bE, bF, bG, bH, dv, dw, I, J, bI, bJ, aV, aW int32
	var bK, bL, x, au, t, av, bM, n, bN, bO, bP, bQ, bR, dx, dy, dz int32
	var dA, aX, dB, dC, dD, dE, e, bS, bT, bU, bV, bW, bX, bY, dF, aY int32
	var dG, K, bZ, b0, dH, dI, dJ, b1, u, b2, dK, dL, dM, dN, aZ, dO int32
	var dP, dQ, dR, y, B, b3, b4, b5, b6, o, b7, b8, b9, ca, p, cb int32
	var dS, dT, dU, dV, a0, dW, dX, dY, dZ, v, cc, cd, ce, cf, cg, d0 int32
	var a1, d1, L, ch, ci, d2, d3, d4, cj, q, d5, d6, a2, a3, ck, cl int32
	var cm, cn, co, N, C, cp, D, cq, cr, cs, ct, E, cu, cv, cw, cx int32
	var cy, F, cz, cA, cB, cC, cD, cE, aw, ax, ay, az, cF, cG, aA, O int32
	var aB, aC, aD, cH, cI, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO int32
	var cP, h, i, j, k, l, cQ, U, V, W, X, Y, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, aE, c1, c2, aF, c3, c4, aG, c5, c6, Z int32
	var d7, d8 int64
	var d9, c7, aa, ea, c8, ab, eb, c9, ac float64
	_, _, _ = di, do, dr
	ad = 0
	da = m.G0
	b = da - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a4 = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == ad {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto h
	}
	if aH == 0 {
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
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 50526
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bn = z + 4913
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 1 {
		goto ak
	}
	bo = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	if l2 < 1 {
		goto am
	}
	bp = z + 21592
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, z+102398, b)
	a = m.M
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	bu = m.G1
	Fn3701(m, bu+50512, 536, bu+2189)
	a = m.M
	Z = 0
c:
	m.G0 = b + 96
	return Z
H:
	if c != 0 {
		goto ao
	}
	aq = 0
	h = aq
	i = aq
	j = 547
	k = aq
	l = aq
a:
	cQ = m.G1
	Fn3701(m, cQ+50512, j, cQ+2189)
	a = m.M
	U = h
	V = i
	W = 0
	X = k
	Y = l
ap:
	if c == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		Z = W
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		Z = W
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		Z = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Z = W
	goto c
aq:
	ds = m.Env.PyObject_GetAttr(m, aR, bl)
	a = m.M
	c = ds
	goto H
d:
	dl = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bm == 0 {
		goto aq
	}
	dn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aR, bl)
	a = m.M
	c = dn
	goto H
D:
	switch l2 + -1 {
	case 0:
		aN = ad
		aO = 0
		goto I
	case 1:
		bg = ad
		goto J
	case 2:
		goto ar
	default:
		goto ah
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
E:
	db = m.G1
	a8 = 0
	dc = Fn3786(m, l3, l1+l2<<2, b+64, b+80, l2, aH, db+50526, a8)
	a = m.M
	if dc < a8 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		aL = a9
		goto as
	}
	dd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[25])))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aL = ae
as:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bb != 0 {
		aM = bb
		goto au
	}
	de = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[26])))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bc + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	aM = af
au:
	if l2 != 0 {
		am = aM
		an = aL
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if df != 0 {
		am = aM
		an = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 50526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 102944
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ag+102398, b+32)
	a = m.M
	goto h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a7 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	goto E
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	goto G
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if aO != 0 {
		aQ = aO
		goto aA
	}
	dj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	aQ = ak
aA:
	if aN != 0 {
		am = aN
		an = aQ
		goto d
	}
	dk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = al
	an = aQ
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	aN = bg
	aO = aj
	goto I
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	bg = ai
	goto J
ai:
	bn = z + 5666
	goto aj
ak:
	bo = 1
	goto al
am:
	bp = z + 102944
	goto an
ao:
	aS = b + 68
	ar = 0
	A = ar
	r = ar
	g = ar
	f = ar
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G28
	if dt == du {
		goto aH
	}
	s = 0
	w = c
	as = -2147483648
	at = aS
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	d = Fn3687(m, w, at, as)
	a = m.M
	if s == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if d != 0 {
		goto aI
	}
	h = A
	i = r
	j = 549
	k = g
	l = f
	goto a
L:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	h = d
	i = cM
	j = cN
	k = cO
	l = cP
	goto a
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cL = P
	cM = Q
	cN = R
	cO = S
	cP = T
	goto L
u:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto M
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if aA == 0 {
		h = d
		i = aB
		j = aC
		k = aD
		l = f
		goto a
	}
	P = aA
	Q = aB
	R = aC
	S = aD
	T = f
	goto t
N:
	P = u
	Q = e
	R = 551
	S = g
	T = f
	goto t
O:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cL = aw
	cM = e
	cN = ax
	cO = ay
	cP = az
	goto L
P:
	aA = bS
	O = p
	aB = e
	aC = 552
	aD = o
	goto u
Q:
	h = d
	i = e
	j = cE
	k = o
	l = v
	goto a
v:
	cE = 553
	goto Q
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	U = d
	V = e
	W = cz
	X = o
	Y = v
	goto ap
S:
	P = cA
	Q = e
	R = cB
	S = o
	T = v
	goto t
aK:
	F = Fn3827(m, o, am, 0)
	a = m.M
	if F != 0 {
		goto aL
	}
	cE = 555
	goto Q
aH:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
aN:
	aT = 1
	aU = b + 64
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = H
	w = G
	as = aT
	at = aU
	goto r
aI:
	if A == 0 {
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G28
	if dv == dw {
		goto aP
	}
	x = c
	au = -2147483648
	t = 0
	av = aS
x:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn3687(m, x, av, au)
	a = m.M
	if t == bM {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	if n != 0 {
		goto aQ
	}
	h = d
	i = r
	j = 550
	k = g
	l = f
	goto a
aP:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bI + 1
aR:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
aS:
	aV = 1
	aW = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = I
	au = aV
	t = J
	av = aW
	goto x
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dx = m.G22
	dy = m.G1
	if bR != dx {
		goto aT
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	aa = d9
e:
	dE = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), aa))
	a = m.M
	e = dE
aU:
	bS = 0
	if e != 0 {
		goto aV
	}
	bT = bS
aW:
	aA = bT
	O = n
	aB = r
	aC = 550
	aD = g
	goto u
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if r == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bY = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	aY = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[28])))
	dG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aY, dG)
	a = m.M
	if K == 0 {
		goto aX
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		u = K
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	u = K
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G22
	dL = m.G1
	if b2 != dK {
		goto aY
	}
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ab = ea
f:
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(ab, float64(-0.5)))
	a = m.M
	y = dR
aZ:
	if y == 0 {
		goto N
	}
	B = Fn3827(m, u, y, 0)
	a = m.M
	if B != 0 {
		goto a0
	}
	aA = u
	O = y
	aB = e
	aC = 551
	aD = g
	goto u
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[26])))
	dA = m.G25
	if bR != dA {
		goto a1
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aX&1 == 0 {
		goto a2
	}
	aa = float64(0)
	goto e
a3:
	aa = float64(-1)
	goto e
a1:
	dD = m.Env.PyNumber_Subtract(m, dz, n)
	a = m.M
	e = dD
	goto aU
a2:
	if !(15 < uint32(aX)) {
		dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
		aa = base.F64_convert_i32_s(dB * (1 - aX&2))
		goto e
	}
	c7 = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(c7, float64(-1)) != 0 {
		aa = c7
		goto e
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a3
	}
	bT = 0
	goto aW
aX:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto W
	}
	dH = m.G17
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, b0, dI)
	a = m.M
	if dJ != 0 {
		goto a4
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
W:
	b1 = Fn3704(m, aY)
	a = m.M
	if b1 != 0 {
		u = b1
		goto V
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[29])))
	dN = m.G25
	if b2 != dN {
		goto a5
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ&1 == 0 {
		goto a6
	}
	ab = float64(0)
	goto f
a7:
	ab = float64(-1)
	goto f
a5:
	dQ = m.Env.PyNumber_Subtract(m, d, dM)
	a = m.M
	y = dQ
	goto aZ
a6:
	if !(15 < uint32(aZ)) {
		dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
		ab = base.F64_convert_i32_s(dO * (1 - aZ&2))
		goto f
	}
	c8 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(c8, float64(-1)) != 0 {
		ab = c8
		goto f
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto a7
	}
	goto N
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	o = m.Env.PyNumber_TrueDivide(m, B, e)
	a = m.M
	if o == 0 {
		aw = B
		ax = 551
		ay = g
		az = f
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if g == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	p = Fn3827(m, o, o, 0)
	a = m.M
	if p == 0 {
		h = d
		i = e
		j = 552
		k = o
		l = f
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G22
	dT = m.G1
	if cb != dS {
		goto a8
	}
	eb = *(*float64)(unsafe.Add(a, uint32(p)+8))
	ac = eb
g:
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(ac, float64(0.25)))
	a = m.M
	v = dZ
a9:
	if v == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if f == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cg = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[27])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a1, d1)
	a = m.M
	if L == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		q = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ch + 1
	q = L
ab:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d6 = m.G28
	if d5 == d6 {
		goto bb
	}
	co = -2147483647
	N = q
	C = 0
	cp = aS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = Fn3687(m, N, cp, co)
	a = m.M
	if C == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if D == 0 {
		goto v
	}
	E = m.Env.PyNumber_Negative(m, D)
	a = m.M
	if E != 0 {
		goto bd
	}
	aw = D
	ax = 553
	ay = o
	az = v
	goto O
a8:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[31])))
	dV = m.G25
	if cb != dV {
		goto be
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a0&1 == 0 {
		goto bf
	}
	ac = float64(0)
	goto g
bg:
	ac = float64(-1)
	goto g
be:
	dY = m.Env.PyNumber_TrueDivide(m, p, dU)
	a = m.M
	v = dY
	goto a9
bf:
	if !(15 < uint32(a0)) {
		dW = *(*int32)(unsafe.Add(a, uint32(p)+12))
		ac = base.F64_convert_i32_s(dW * (1 - a0&2))
		goto g
	}
	c9 = m.Env.PyLong_AsDouble(m, p)
	a = m.M
	if base.F64_ne(c9, float64(-1)) != 0 {
		ac = c9
		goto g
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bg
	}
	goto P
ba:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bh
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ci, d3)
	a = m.M
	if d4 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cj = Fn3704(m, a1)
	a = m.M
	if cj == 0 {
		goto v
	}
	q = cj
	goto ab
bb:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ck {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ck + 1
bi:
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl + 1
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	co = 2
	N = a2
	C = a3
	cp = b + 64
	goto bc
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cw = Fn3877(m, v, E)
	a = m.M
	if !(0 <= cw) {
		cA = E
		cB = 553
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if cw == 0 {
		A = d
		r = e
		g = o
		f = v
		goto aF
	}
	goto aK
aL:
	cz = Fn3798(m, an, F, 0)
	a = m.M
	if cz != 0 {
		goto aJ
	}
	cA = F
	cB = 555
	goto S
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	eo = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 33861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 21592
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, P+102398, b+16)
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
	Fn4131(m, da+33833, 219, da+1148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 33861
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an + 21592
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, an+102398, b+48)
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
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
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
	C = Fn4124(m, r, R, S, bq)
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
	dj = Fn4171(m, l3, a4, b+80, b+96, l2, O, di+33861)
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
	de = Fn4171(m, l3, a4, b+80, b+96, l2, O, dd+33861)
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
	dz = m.G35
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
	dB = Fn4172(m, s, p)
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
	Fn4131(m, aK+33833, 229, aK+1148)
	a = m.M
	Fn4174(m, z, b+120, b+112, b+116)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 18574
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bP+102649, b)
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
	Fn4131(m, cX+33833, F, cX+1148)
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
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bl, dv)
	a = m.M
	if dw == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aC = Fn4137(m, aB)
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
	dH = m.G20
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
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[37])))
	dT = m.G33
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
	m.Env.PyErr_SetString(m, d0, dY+38869)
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
	ce = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[38])))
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
	dU = m.G29
	if bX == dU {
		goto T
	}
	dV = m.G12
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
	Fn4207(m, eh, ei, ej, ek)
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
	ci = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[39])))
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
	d3 = m.G29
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
	d5 = m.G12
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
	d8 = Fn4206(m)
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
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aU, c7, T, aV, as, aW, at, aX, c8, c9, au, aY, av, aZ int32
	var U, da, db, dc, dd, de, a0, aw, ax, a1, df, a2, a3, ay, z, A int32
	var dg, dh, di, dj, a4, az, aA, aB, a5, V, a6, dk, a7, a8, B, dl int32
	var dm, a9, ba, bb, bc, bd, be, c, bf, bg, D, dn, aC, v, do, bh int32
	var aD, bi, aE, bj, dp, w, h, i, dq, bk, aF, dr, bl, ds, dt, o int32
	var bm, bn, du, dv, bo, dw, dx, dy, d, bp, bq, br, dz, dA, bs, bt int32
	var W, bu, dB, bv, X, bw, bx, E, dC, dD, dE, dF, aG, by, bz, dG int32
	var dH, dI, F, bA, G, bB, aH, aI, bC, bD, j, bE, bF, aJ, dJ, aK int32
	var p, H, bG, bH, bI, dK, bJ, bK, dL, dM, dN, aL, dO, dP, bL, bM int32
	var Y, Z, aM, bN, bO, bP, bQ, bR, bS, I, J, bT, bU, k, bV, aa int32
	var bW, bX, bY, ab, bZ, b0, b1, b2, b3, b4, dQ, C, ac, x, s, dR int32
	var b5, dS, dT, dU, dV, dW, aN, b6, aO, b7, dX, b8, aP, b9, dY, dZ int32
	var aQ, ca, cb, aR, cc, q, r, cd, ad, ce, cf, cg, ch, ci, cj, ae int32
	var ck, cl, af, cm, cn, ag, co, cp, cq, ah, cr, cs, ct, ai, cu, cv int32
	var cw, aj, cx, cy, cz, cA, cB, cC, cD, l, cE, K, cF, d0, d1, d2 int32
	var cG, cH, d3, d4, d5, cI, cJ, d6, d7, d8, aS, cK, d9, ea, eb, L int32
	var ec, ed, ee, ef, n, N, cL, O, e, f, g, ak, cM, cN, t, P int32
	var Q, al, cO, cP, am, cQ, cR, cS, cT, cU, u, y, cV, cW, an, cX int32
	var cY, ao, cZ, c0, R, ap, eg, eh, ei, aq, c1, c2, ar, c3, c4, c5 int32
	var S int32
	var ej, aT int64
	_, _, _, _, _, _ = dc, dl, dF, dI, dN, ei
	c6 = m.G0
	b = c6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aU = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	ej = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	if l3 == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
		goto I
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto J
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 15389
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, U+102398, b+48)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ar == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	c5 = m.G1
	Fn5097(m, c5+15360, 23, c5+1834)
	a = m.M
	S = 0
h:
	m.G0 = b + 144
	return S
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 15389
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 21592
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ap+102398, b+80)
	a = m.M
	goto f
Z:
	R = z + 2
	goto d
aa:
	R = z + 3
	goto d
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[43])))
	if a6 < 1 {
		goto K
	}
	dk = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dk != 24 {
		goto K
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[43]))) = a8
	B = *(*int32)(unsafe.Add(a, uint32(a7+908580+a8<<2)+488))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(B))) = aT
	dl = m.Env.PyObject_Init(m, B, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
ad:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aC = dn
ae:
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	if v == 0 {
		goto af
	}
	do = m.G5
	if v != do {
		goto ag
	}
af:
	bh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bh != 0 {
		aC = bh
		goto ae
	}
	aD = 0
	w = aD
	h = aD
	i = aD
ah:
	dq = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bl == 0 {
		goto ai
	}
	ds = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aF, bk)
	a = m.M
	o = ds
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bm = 0
	if o == bm {
		k = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = m.G9
	dv = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[45])))
	if bn == du {
		goto ak
	}
	dw = m.G33
	if bn != dw {
		goto al
	}
ak:
	dx = Fn5210(m, o, bo)
	a = m.M
	d = dx
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if d != 0 {
		goto an
	}
	I = o
	J = 0
L:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		k = J
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = J
b:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa == bV {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == bY {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	if k == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	dQ = m.G31
	C = 0
	ac = 27
	if b4 == C {
		q = C
		r = ac
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if x == s {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	if b5&67108864 == 0 {
		goto ao
	}
	dS = Fn5213(m, x, s)
	a = m.M
	aQ = dS
M:
	if aQ == 0 {
		q = C
		r = ac
		goto e
	}
q:
	ca = m.G1
	Fn5097(m, ca+15360, 27, ca+1834)
	a = m.M
	Fn5214(m, D, b+140, b+136, b+112)
	a = m.M
	cb = 29
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		q = C
		r = cb
		goto e
	}
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc != 0 {
		goto ap
	}
	q = aR
	r = cb
e:
	cd = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = w
	if ad == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		e = q
		f = c
		g = r
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		e = q
		f = c
		g = r
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		e = q
		f = c
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = q
	f = c
	g = r
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		t = e
		P = f
		Q = g
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		t = e
		P = f
		Q = g
		goto j
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		t = e
		P = f
		Q = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	t = e
	P = f
	Q = g
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	cU = m.G1
	Fn5097(m, cU+15360, Q, cU+1834)
	a = m.M
	u = 0
	y = P
k:
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		S = u
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		S = u
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		S = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = u
	goto h
O:
	a0 = (2 - l2) & 3
	if a0 == 0 {
		ay = l2
		goto aq
	}
	aw = l2
	ax = b + 128 + l2<<2
	a1 = a0
ar:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if df == 0 {
		R = aw
		goto d
	}
	a2 = aw + 1
	a3 = a1 + -1
	if a3 != 0 {
		aw = a2
		ax = ax + 4
		a1 = a3
		goto ar
	}
	ay = a2
aq:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ay
	A = b + 128 + ay<<2
as:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if dg == 0 {
		R = z
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dh != 0 {
		goto at
	}
	R = z + 1
	goto d
W:
	dd = m.G1
	de = Fn5204(m, l3, aV, b+112, b+128, l2, T, dd+15389)
	a = m.M
	if de < 0 {
		goto f
	}
	goto O
I:
	if l2 != 2 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	goto i
J:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	c8 = m.G1
	c9 = Fn5204(m, l3, aV, b+112, b+128, l2, T, c8+15389)
	a = m.M
	if c9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto O
X:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	goto J
at:
	di = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if di == 0 {
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dj == 0 {
		goto aa
	}
	a4 = z + 4
	if a4 != 2 {
		z = a4
		A = A + 16
		goto as
	}
	goto i
K:
	dm = *(*int32)(unsafe.Add(a, uint32(V)+152))
	a9 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if a9 != 0 {
		c = a9
		goto ab
	}
	ba = 0
	bb = 23
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		e = ba
		f = bc
		g = bb
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	e = ba
	f = be
	g = bb
	goto a
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
az:
	dp = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	h = aE
	i = dp
	goto ah
ai:
	dt = m.Env.PyObject_GetAttr(m, aF, bk)
	a = m.M
	o = dt
	goto aj
c:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	if l != 0 {
		goto aA
	}
	t = 0
	P = c
	Q = 31
	goto j
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
al:
	dy = m.Env.PyObject_GetItem(m, o, bo)
	a = m.M
	d = dy
	goto am
an:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = m.G29
	if br == dz {
		goto aB
	}
	dA = m.G12
	if br != dA {
		goto aC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs != 2 {
		E = bs
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		bv = bt
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = dB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aH = W
	aI = X
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Y = aH
	Z = aI
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	if h == aM {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS == 0 {
		goto P
	}
	goto c
aC:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aF
	}
	k = 0
	goto b
aG:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bA + 1
aH:
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		aH = F
		aI = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
	aH = F
	aI = G
	goto S
R:
	if E < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dC = m.G1
	dD = m.G35
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+102482, b)
	a = m.M
	k = 0
	goto b
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bx == 2 {
		goto aG
	}
	E = bx
	goto R
aI:
	aG = 0
	if E < aG {
		k = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	by = m.G1
	if E != 0 {
		goto aJ
	}
	bz = 21592
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by + bz
	dG = m.G35
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, by+44210, b+16)
	a = m.M
	k = aG
	goto b
aJ:
	bz = 102944
	goto aK
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	if p == aJ {
		bG = aJ
		goto aL
	}
	H = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H != 0 {
		goto aM
	}
	bG = 1
aL:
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
	dK = Fn5211(m)
	a = m.M
	if dK != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	bJ = m.G1
	if p != 0 {
		goto aO
	}
	bK = 21592
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + bK
	dL = m.G35
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, bJ+44210, b+32)
	a = m.M
aN:
	aL = 0
	if p == aL {
		k = aL
		goto b
	}
	I = p
	J = aL
	goto L
aM:
	dO = m.T0[aK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dP = Fn5212(m, dO)
	a = m.M
	if dP < 0 {
		I = p
		J = j
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		Y = p
		Z = H
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		Y = p
		Z = H
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Y = p
	Z = H
	goto x
aO:
	bK = 102944
	goto aP
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	if ae == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	if af == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ag == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	ah = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ah == cq {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == ct {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = w
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	if aj == cx {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto G
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto c
	}
	goto P
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	if -1 < dU {
		goto l
	}
	if -1 < b5 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dV&1073741824 == 0 {
		goto l
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if dW&64 == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aN == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if b6 < 1 {
		q = C
		r = ac
		goto e
	}
	aO = aN + 16
	b7 = b6
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dX == s {
		goto q
	}
	b8 = b7 + -1
	if b8 == 0 {
		q = C
		r = ac
		goto e
	}
	aO = aO + 4
	b7 = b8
	goto aR
l:
	dZ = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	aQ = dZ
	goto M
aQ:
	aP = x
aS:
	if aP == 0 {
		goto aT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if b9 != s {
		aP = b9
		goto aS
	}
	goto q
aT:
	dY = m.G20
	aQ = base.B2i32(s == dY)
	goto M
aA:
	cE = 0
	K = 31
	cF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	d1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[46])))
	d2 = m.Env.PyDict_SetItem(m, l, d0, d1)
	a = m.M
	if d2 < cE {
		e = cE
		f = c
		g = K
		goto a
	}
	cG = 0
	cH = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47])))
	d4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48])))
	d5 = m.Env.PyDict_SetItem(m, l, d3, d4)
	a = m.M
	if d5 < cG {
		e = cG
		f = c
		g = K
		goto a
	}
	cI = 0
	cJ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49])))
	d7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[50])))
	d8 = m.Env.PyDict_SetItem(m, l, d6, d7)
	a = m.M
	if d8 < cI {
		e = cI
		f = c
		g = K
		goto a
	}
	aS = 0
	cK = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[51])))
	ea = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[52])))
	eb = m.Env.PyDict_SetItem(m, l, d9, ea)
	a = m.M
	if eb < aS {
		e = aS
		f = c
		g = K
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	n = Fn5096(m, L+747764, 8, ec, c, ed, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	if n == 0 {
		e = aS
		f = c
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= O {
		u = n
		y = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	if O == 1073741823 {
		u = n
		y = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		u = n
		y = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = n
	y = c
	goto k
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, Y, aR, ap, aS, aq, aT, ar, c8, c9, as, aU, at int32
	var aV, Z, da, db, dc, au, dd, de, aW, av, aw, aX, df, aY, aZ, ax int32
	var y, z, dg, dh, di, dj, a0, h, a1, j, dk, dl, ay, a2, dm, a3 int32
	var a4, d, a5, dn, az, do, D, a6, a7, dp, dq, dr, a8, f, a9, ds int32
	var aA, dt, E, ba, bb, du, dv, dw, bc, k, dx, bd, dy, be, dz, dA int32
	var t, dB, dC, aB, aC, bf, bg, bh, bi, A, bj, u, bk, dD, dE, v int32
	var bl, F, bm, bn, bo, bp, bq, br, bs, bt, dF, dG, aD, aE, bu, bv int32
	var bw, bx, G, by, bz, B, bA, c, bB, bC, bD, bE, bF, bG, bH, dH int32
	var dI, bI, bJ, bK, aa, bL, dJ, bM, aF, g, ab, e, l, dK, dL, bN int32
	var dM, aG, bO, aH, bP, aI, bQ, aJ, bR, bS, dN, dO, dP, bT, bU, bV int32
	var dQ, aK, dR, H, bW, bX, dS, dT, dU, bY, i, bZ, b0, dV, dW, I int32
	var b1, b2, dX, dY, dZ, J, K, b3, b4, aL, aM, b5, b6, ac, o, w int32
	var ad, b7, L, b8, b9, ca, cb, cc, cd, aN, ce, cf, d0, x, cg, d1 int32
	var d2, ch, ci, cj, ck, cl, aO, ae, af, aP, cm, C, ag, cn, co, cp int32
	var d3, d4, d5, ah, cq, cr, cs, ct, N, O, P, cu, cv, cw, cx, cy int32
	var cz, cA, p, q, r, cB, Q, R, S, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, T, U, V, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ai, aj int32
	var cU, n, s, cV, cW, ak, cX, cY, al, cZ, c0, W, am, d6, d7, d8 int32
	var an, c1, c2, ao, c3, c4, c5, X int32
	var d9 int64
	_, _ = dc, d8
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	d9 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto x
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 16165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+102398, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	c5 = m.G1
	Fn5790(m, c5+16136, 173, c5+1713)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 16165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21592
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+102398, b+32)
	a = m.M
	goto d
af:
	W = y + 2
	goto b
ag:
	W = y + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
ah:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&16 == 0 {
		d = h
		goto z
	}
	ay = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto ai
	}
	ai = 175
	aj = h
j:
	cU = m.G1
	Fn5790(m, cU+16136, ai, cU+1713)
	a = m.M
	n = 0
	s = aj
c:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = n
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		X = n
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		X = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = n
	goto f
B:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto aj
	}
	av = l2
	aw = b + 56 + l2<<2
	aX = aW
ak:
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if df == 0 {
		W = av
		goto b
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto ak
	}
	ax = aY
aj:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = ax
	z = b + 56 + ax<<2
al:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		W = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto am
	}
	W = y + 1
	goto b
ac:
	au = 0
	dd = m.G1
	de = Fn5908(m, l3, aR, b+64, au, b+56, l2, Y, dd+16165, au)
	a = m.M
	if de < au {
		goto d
	}
	goto B
x:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	c8 = m.G1
	c9 = Fn5908(m, l3, aR, b+64, ar, b+56, l2, Y, c8+16165, ar)
	a = m.M
	if c9 < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto y
am:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ag
	}
	a0 = y + 4
	if a0 != 2 {
		y = a0
		z = z + 16
		goto al
	}
	goto g
z:
	a5 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[59])))
	az = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[60])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if D == 0 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		f = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	f = D
C:
	a9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[59])))
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[61])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if E == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
	k = E
D:
	dx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[62])))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if be == 0 {
		goto at
	}
	dz = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	t = dz
au:
	if t != 0 {
		goto av
	}
	cJ = 0
	cK = k
aw:
	T = cJ
	U = cK
	V = 0
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if V == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	cT = m.G1
	Fn5790(m, cT+16136, 176, cT+1713)
	a = m.M
	n = 0
	s = d
	goto c
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	d = ay
	goto z
ar:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto G
	}
	dp = m.G17
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a7, dq)
	a = m.M
	if dr != 0 {
		goto az
	}
	ai = 176
	aj = d
	goto j
G:
	a8 = Fn5793(m, az)
	a = m.M
	if a8 != 0 {
		f = a8
		goto C
	}
	ai = 176
	aj = d
	goto j
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
o:
	cI = 0
	cJ = cI
	cK = cI
	goto aw
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aA
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bb, dv)
	a = m.M
	if dw == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bc = Fn5793(m, aA)
	a = m.M
	if bc == 0 {
		goto o
	}
	k = bc
	goto D
at:
	dA = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	t = dA
	goto au
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = m.G28
	if dB == dC {
		goto aB
	}
	A = k
	bj = b + 68
	u = 0
	bk = -2147483647
aC:
	dD = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[63])))
	if v == 0 {
		T = t
		U = A
		V = u
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aD:
	F = m.Env.PyObject_Vectorcall(m, A, bj, bk, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if F == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G28
	if dF == dG {
		goto aE
	}
	G = f
	by = -2147483647
	bz = b + 68
	B = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bA = 0
	c = Fn5785(m, G, bz, by, bA)
	a = m.M
	if B == bA {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if c != 0 {
		goto aG
	}
	ai = 176
	aj = d
	goto j
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg + 1
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	A = aB
	bj = b + 64
	u = aC
	bk = 2
	goto aC
aE:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	G = aD
	by = 2
	bz = b + 64
	B = aE
	goto aF
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G12
	if bH == dH {
		goto aL
	}
	dI = m.G29
	if bH != dI {
		goto aM
	}
aL:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		aF = bI
		g = d
		ab = bI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	bK = 0
	aF = bK
	g = d
	ab = bK
O:
	e = 0
	l = aF
r:
	if ab != 0 {
		goto aN
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK != dL {
		goto aO
	}
	if bN <= l {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dM+l<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bO < 1073741824 {
		aI = aG
		bQ = bO
		goto P
	}
	aJ = aG
Q:
	C = aJ
	ag = l + 1
aP:
	if e == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
aQ:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if ah != 0 {
		goto aR
	}
	N = C
	O = 178
	P = g
S:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if cu <= 1073741823 {
		goto aS
	}
	p = N
	q = 0
	r = O
a:
	cB = m.G1
	Fn5790(m, cB+16136, r, cB+1713)
	a = m.M
	Q = 0
	R = p
	S = q
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if R == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if S == 0 {
		n = Q
		s = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		n = Q
		s = d
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		n = Q
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = Q
	s = d
	goto c
U:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	p = cx
	q = cy
	r = cz
	goto a
aM:
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		bL = 0
		p = bL
		q = bL
		r = 177
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	if bM != 0 {
		aF = -1
		g = aa
		ab = bM
		goto O
	}
	N = 0
	O = 177
	P = aa
	goto S
h:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[59])))
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aK, dR)
	a = m.M
	if H == 0 {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		i = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bW + 1
	i = H
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aV:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if I != 0 {
		goto aW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dX
	ae = 0
	af = 179
	aP = i
aX:
	if 1073741823 < aO {
		p = e
		q = ae
		r = af
		goto a
	}
	cm = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cm
	if cm == 0 {
		cx = e
		cy = ae
		cz = af
		cA = aP
		goto U
	}
	p = e
	q = ae
	r = af
	goto a
aN:
	bR = m.T0[ab].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bR != 0 {
		C = bR
		ag = l
		goto aP
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto h
	}
	dN = m.G30
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn5825(m, bS, dO)
	a = m.M
	if dP != 0 {
		goto aY
	}
	N = e
	O = 177
	P = g
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ + 1
	aJ = aI
	goto Q
aO:
	if bN <= l {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bP {
		aJ = aH
		goto Q
	}
	aI = aH
	bQ = bP
	goto P
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
u:
	p = e
	q = 0
	r = 179
	goto a
aU:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aZ
	}
	dS = m.G17
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bX, dT)
	a = m.M
	if dU == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bY = Fn5793(m, aK)
	a = m.M
	if bY == 0 {
		goto u
	}
	i = bY
	goto W
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = m.G28
	if dY == dZ {
		goto a0
	}
	ac = -2147483647
	o = 0
	w = i
	ad = b + 68
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b7 = 0
	L = Fn5785(m, w, ad, ac, b7)
	a = m.M
	if o == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	if L == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		cf = aN
		goto a1
	}
	ce = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	cf = ce
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d0 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[67])))
	if x == 0 {
		goto a2
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cg + 1
a3:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[68])))
	ch = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483647), x)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if ch != 0 {
		Q = ch
		R = e
		S = L
		goto aT
	}
	p = e
	q = L
	r = 180
	goto a
a0:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b3 + 1
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b4 + 1
a5:
	aL = 2
	aM = b + 64
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = aL
	o = K
	w = J
	ad = aM
	goto v
a2:
	aO = cf
	ae = L
	af = 180
	aP = j
	goto aX
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = C
		l = ag
		goto r
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		e = C
		l = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = C
	l = ag
	goto r
aS:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	cw = 0
	if cv != 0 {
		p = N
		q = cw
		r = O
		goto a
	}
	cx = N
	cy = cw
	cz = O
	cA = P
	goto U
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, b, ah, c1, ai, aj, aP, ak, aQ, al, aR, am, aS, c2, c3, aT int32
	var c4, aU, c5, aV, Q, aW, c6, aX, c7, aY, R, c8, an, c9, ao, S int32
	var aZ, a0, T, a1, ap, aq, ar, a2, as, a3, da, a4, db, a5, at, dc int32
	var a6, dd, a7, D, de, a8, a9, df, dg, dh, y, f, ba, c, au, di int32
	var bb, dj, bc, dk, dl, bd, be, dm, bf, dn, bg, do, dp, bh, av, v int32
	var dq, bi, dr, bj, ds, dt, bk, bl, bm, bn, e, bo, bp, du, aw, dv int32
	var E, bq, br, dw, dx, dy, bs, ax, F, dz, bt, dA, bu, dB, dC, w int32
	var ay, bv, dD, bw, bx, by, bz, bA, dE, az, dF, G, bB, bC, dG, dH int32
	var dI, bD, aA, H, dJ, bE, dK, bF, dL, dM, x, bG, dN, bH, bI, bJ int32
	var bK, bL, dO, bM, dP, bN, dQ, dR, bO, bP, bQ, bR, dS, bS, bT, dT int32
	var dU, dV, bU, dW, bV, bW, aB, q, bX, bY, dX, dY, aC, bZ, b0, dZ int32
	var z, b1, d, U, aD, g, h, d0, d1, d2, d3, d4, aE, b2, d5, b3 int32
	var aF, b4, d6, b5, b6, d7, aG, d8, aH, b7, d9, aI, ea, eb, aJ, b8 int32
	var b9, aK, ca, ec, V, cb, cc, i, ed, ee, cd, aL, ce, aM, cf, cg int32
	var ch, ci, ef, aN, cj, ck, aO, cl, cm, cn, eg, eh, I, co, cp, cq int32
	var cr, J, K, cs, ct, cu, cv, n, o, p, r, s, t, u, cw, cx int32
	var j, k, l, W, cy, cz, L, N, O, X, cA, cB, cC, A, B, C int32
	var cD, cE, cF, cG, Y, cH, cI, Z, cJ, cK, aa, cL, cM, ab, cN, cO int32
	var cP, ac, ei, ej, ek, ad, cQ, cR, ae, cS, cT, af, cU, cV, ag, cW int32
	var cX, cY, P int32
	var cZ, el, em int64
	_, _, _ = de, dh, ek
	c0 = m.G0
	b = c0 - 128
	m.G0 = b
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	ah = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	el = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto j
	}
	if ai == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21592
	de = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	a8 = D + 4913
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	if l2 < 2 {
		goto ab
	}
	a9 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+102398, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cY = m.G1
	Fn6862(m, cY+77394, 19, cY+1412)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 21592
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ac+102398, b+32)
	a = m.M
	goto j
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	di = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[72])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bc == au {
		goto ad
	}
	dk = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, ba)
	a = m.M
	bd = dk
ae:
	be = 0
	if be <= bd {
		goto af
	}
	j = be
	k = 0
	l = 25
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		L = j
		N = k
		O = l
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		L = j
		N = k
		O = l
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		L = j
		N = k
		O = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = j
	N = k
	O = l
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cC = m.G1
	Fn6862(m, cC+77394, O, cC+1412)
	a = m.M
	A = L
	B = 0
	C = N
F:
	if A == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		P = B
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		P = B
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		P = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	P = B
	goto f
z:
	ao = 0
	switch l2 + -2 {
	case 0:
		ap = ao
		aq = ao
		goto G
	case 1:
		a0 = ao
		goto H
	case 2:
		goto ag
	default:
		goto Y
	}
A:
	c2 = m.G1
	c3 = Fn6963(m, l3, l1+l2<<2, b+64, b+96, l2, ai, c2+78734)
	a = m.M
	if c3 < 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT != 0 {
		Q = aT
		goto ah
	}
	c4 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aU {
		goto ai
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU + 1
ai:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	Q = aV
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		R = aW
		goto aj
	}
	c6 = m.G24
	aX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aX {
		goto ak
	}
	c7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(c7))) = aX + 1
ak:
	aY = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	R = aY
aj:
	if 1 < uint32(l2) {
		y = R
		f = Q
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c8 == 0 {
		cP = l2
		goto E
	}
	an = l2 + 1
	if an == 2 {
		y = R
		f = Q
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+96+an<<2)))
	if c9 == 0 {
		cP = an
		goto E
	}
	y = R
	f = Q
	goto c
B:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto A
C:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	goto C
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto D
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if aq != 0 {
		at = aq
		goto ar
	}
	da = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a4 {
		goto as
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	at = a5
ar:
	if ap != 0 {
		y = ap
		f = at
		goto c
	}
	dc = m.G24
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a6 {
		goto at
	}
	dd = m.G24
	*(*int32)(unsafe.Add(a, uint32(dd))) = a6 + 1
at:
	a7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	y = a7
	f = at
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	ap = a0
	aq = T
	goto G
ag:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	a0 = S
	goto H
Z:
	a8 = D + 5666
	goto aa
ab:
	a9 = 2
	goto ac
ad:
	dl = m.Env.PyObject_SetAttr(m, c, bb, ba)
	a = m.M
	bd = dl
	goto ae
af:
	dm = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[73])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bg == 0 {
		goto aw
	}
	do = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, y)
	a = m.M
	bh = do
ax:
	av = 0
	if av <= bh {
		goto ay
	}
	j = av
	k = 0
	l = 26
	goto b
aw:
	dp = m.Env.PyObject_SetAttr(m, c, bf, y)
	a = m.M
	bh = dp
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		j = av
		k = 0
		l = 27
		goto b
	}
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[74])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bj == 0 {
		goto az
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, v)
	a = m.M
	bk = ds
aA:
	bl = 0
	if bl <= bk {
		goto aB
	}
	n = bl
	o = v
	p = 27
a:
	r = n
	s = o
	t = 0
	u = p
d:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		j = r
		k = t
		l = u
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		j = r
		k = t
		l = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	l = u
	goto b
az:
	dt = m.Env.PyObject_SetAttr(m, c, bi, v)
	a = m.M
	bk = dt
	goto aA
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		bo = 0
		j = bo
		k = bo
		l = 29
		goto b
	}
	bp = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[75])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[76])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if E == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	F = E
aE:
	dz = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[77])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bu == 0 {
		goto aF
	}
	dB = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	w = dB
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	ay = 29
	if w != 0 {
		goto aH
	}
	n = 0
	o = e
	p = ay
	goto a
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto J
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, br, dx)
	a = m.M
	if dy != 0 {
		goto aI
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	n = bs
	o = e
	p = 29
	goto a
J:
	ax = Fn6904(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax != 0 {
		F = ax
		goto aE
	}
	n = 0
	o = e
	p = 29
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aF:
	dC = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	w = dC
	goto aG
aH:
	bv = 0
	dD = m.Env.PyDict_SetItem(m, e, F, w)
	a = m.M
	if dD < bv {
		n = bv
		o = e
		p = ay
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[75])))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	dF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dE, az, dF)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = G
aL:
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[79])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bF == 0 {
		goto aM
	}
	dL = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	x = dL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x == 0 {
		goto M
	}
	bG = 0
	dN = m.Env.PyDict_SetItem(m, e, H, x)
	a = m.M
	if dN < bG {
		n = bG
		o = e
		p = ay
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	dO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[80])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bN == bL {
		goto aO
	}
	dQ = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, e)
	a = m.M
	bO = dQ
aP:
	bP = 0
	if bP <= bO {
		goto aQ
	}
	n = bP
	o = e
	p = 28
	goto a
M:
	n = 0
	o = e
	p = 30
	goto a
aJ:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto P
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bC, dH)
	a = m.M
	if dI != 0 {
		goto aR
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	n = bD
	o = e
	p = 30
	goto a
P:
	aA = Fn6904(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto M
	}
	H = aA
	goto aL
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	x = dM
	goto aN
aO:
	dR = m.Env.PyObject_SetAttr(m, c, bM, e)
	a = m.M
	bO = dR
	goto aP
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	dS = m.G5
	if f != dS {
		goto aS
	}
	bS = 0
	J = bS
	K = bS
t:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		A = J
		B = cs
		C = K
		goto F
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	A = J
	B = cu
	C = K
	goto F
R:
	L = 0
	N = cv
	O = 33
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = m.G33
	dU = m.G9
	dV = m.G1
	bU = base.B2i32(bT != dU) & base.B2i32(bT != dT)
	if bU != 0 {
		goto aT
	}
	dW = m.Env.PyDict_Size(m, f)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aU:
	d = f
	U = dW
u:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	g = aD
	h = aD
aV:
	if bU != 0 {
		goto aW
	}
	d0 = m.Env.PyDict_Size(m, d)
	a = m.M
	if U == d0 {
		goto aX
	}
	d1 = m.G1
	d2 = m.G6
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+38869)
	a = m.M
	V = -1
v:
	switch V + 1 {
	case 0:
		r = g
		s = d
		t = h
		u = 33
		goto d
	case 1:
		goto w
	default:
	}
S:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if I != 0 {
		goto aZ
	}
	r = aN
	s = d
	t = aO
	u = 34
	goto d
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[82])))
	if bW == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aB = 0
	q = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), aB)
	a = m.M
	if q != 0 {
		goto a1
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	cv = bX
	goto R
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	b1 = 0
	if z == b1 {
		cv = b1
		goto R
	}
	d = z
	U = 0
	goto u
a0:
	dZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	z = dZ
	goto h
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dX = m.G29
	if bY == dX {
		d = q
		U = aB
		goto u
	}
	dY = m.G12
	if bY == dY {
		d = q
		U = aB
		goto u
	}
	aC = m.Env.PyObject_GetIter(m, q)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		z = aC
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		z = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = aC
	goto h
i:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto a2
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd != 2 {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ce + 1
a4:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	goto S
w:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		J = g
		K = h
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		J = g
		K = h
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = g
	K = h
	goto t
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G29
	if b6 != d7 {
		goto a6
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d8 <= aG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(d+16+aG<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b7 < 1073741824 {
		b9 = b7
		aK = aH
		goto V
	}
	i = aH
	goto i
aX:
	d4 = m.Env.PyDict_Next(m, d, b+112, b+64, b+124)
	a = m.M
	if d4 == 0 {
		V = 0
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b2 {
		b3 = aE
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2 + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b3 = d5
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		b5 = aF
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = d6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	V = 1
	goto v
a9:
	ca = m.Env.PyIter_Next(m, d)
	a = m.M
	if ca != 0 {
		i = ca
		goto i
	}
	ec = Fn6964(m)
	a = m.M
	V = ec
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
	i = aK
	goto i
a6:
	d9 = m.G12
	if b6 != d9 {
		goto a9
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea <= aI {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 1
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(eb+aI<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= b8 {
		i = aJ
		goto i
	}
	b9 = b8
	aK = aJ
	goto V
a2:
	ef = Fn6966(m, i, b+120, b+116)
	a = m.M
	if ef == 0 {
		goto S
	}
	r = g
	s = d
	t = h
	u = 33
	goto d
a3:
	ci = 33
	if cd < 0 {
		r = g
		s = d
		t = h
		u = ci
		goto d
	}
	Fn6965(m, i)
	a = m.M
	r = g
	s = d
	t = h
	u = ci
	goto d
aZ:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aN
	h = aO
	goto aV
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, dY, b, dZ, aQ, aR, br, aS, d0, d1, A, am, d2, d3, d4, an int32
	var bs, v, q, bt, ao, d5, d6, d7, bu, bv, bw, bx, d8, d9, by, l int32
	var bz, bA, bB, bC, ea, eb, bD, bE, bF, bG, bH, ap, aT, ec, bI, bJ int32
	var ed, aU, aq, ar, as, bK, at, e, W, aV, d, o, f, p, ee, ef int32
	var bL, eg, aW, bM, aX, bN, bO, aY, aZ, bP, bQ, eh, ei, ej, a0, bR int32
	var bS, bT, bU, c, X, bV, bW, au, ek, el, bX, em, bY, en, bZ, eo int32
	var ep, r, eq, b0, er, b1, a1, a2, es, et, b2, eu, ev, ew, ex, b3 int32
	var b4, i, b5, b6, b7, ey, ez, b8, b9, av, ca, eA, cb, a3, cc, cd int32
	var Y, eB, eC, eD, eE, a4, ce, cf, eF, eG, eH, aw, cg, a5, ch, ci int32
	var a6, cj, Z, aa, ck, cl, n, cm, cn, eI, a7, w, ab, eJ, eK, co int32
	var cp, cq, cr, cs, x, y, ct, cu, cv, cw, eL, S, cx, cy, cz, cA int32
	var cB, cC, cD, cE, g, h, cF, cG, eM, eN, j, cH, cI, cJ, cK, cL int32
	var cM, eO, eP, k, cN, cO, cP, cQ, cR, cS, eQ, eR, eS, eT, cT, cU int32
	var cV, eU, eV, eW, eX, cW, cX, cY, cZ, eY, a8, eZ, ac, c0, c1, e0 int32
	var e1, e2, c2, s, e3, c3, e4, c4, e5, e6, t, c5, c6, e7, e8, a9 int32
	var ba, c7, c8, c9, da, db, T, ad, dc, dd, U, de, df, dg, dh, di int32
	var dj, e9, dk, dl, bb, bc, bd, be, bf, bg, dm, dn, do, dp, dq, ae int32
	var af, ag, ah, ai, dr, ds, dt, fa, du, dv, fb, fc, fd, aj, dw, ax int32
	var ay, az, aA, V, aB, aC, aD, aE, aF, aG, dx, dy, bh, bi, bj, bk int32
	var bl, bm, bn, bo, dz, dA, B, C, D, E, F, G, H, I, dB, dC int32
	var J, K, aH, aI, aJ, aK, L, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, fe, aL, aM, aN, bp, aO, dO, N, O, P, Q, R, dP, dQ int32
	var dR, dS, dT, dU, z, u, aP, dV, dW, dX, ak, al int32
	var ff int64
	_, _, _, _, _ = d4, d7, eE, eH, fd
	bq = 0
	dY = m.G0
	b = dY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	dZ = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	if l3 == bq {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 31729
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 102944
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ao+102398, b+48)
	a = m.M
b:
	dX = m.G1
	Fn7453(m, dX+31710, 47, dX+996)
	a = m.M
	ak = 0
	al = b
e:
	m.G0 = al + 112
	return ak
c:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if aP == 0 {
		ak = z
		al = u
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dV {
		ak = z
		al = u
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW
	if dW != 0 {
		ak = z
		al = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ak = z
	al = u
	goto e
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
aj:
	bx = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	by = 0
	l = m.Env.PyObject_VectorcallMethod(m, d9, b+104, int32(-2147483646), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if l != 0 {
		goto ak
	}
	bB = 0
	dJ = bB
	dK = bB
	dL = by
	dM = 60
al:
	dN = m.G1
	Fn7453(m, dN+31710, dM, dN+996)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = 0
	aM = dJ
	aN = dK
	bp = fe
	aO = dL
am:
	if 1073741823 < bp {
		N = aL
		O = aM
		P = aN
		Q = b
		R = aO
		goto m
	}
	dO = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		N = aL
		O = aM
		P = aN
		Q = b
		R = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	N = aL
	O = aM
	P = aN
	Q = b
	R = aO
m:
	if P == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if R == 0 {
		z = N
		u = Q
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		z = N
		u = Q
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		z = N
		u = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	z = N
	u = Q
	goto c
an:
	if A == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto ai
	}
	bt = m.G1
	Fn7453(m, bt+31710, 59, bt+996)
	a = m.M
	z = 0
	u = b
	goto c
A:
	if l2 != 1 {
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	v = an
	goto p
B:
	aS = 0
	d0 = m.G1
	d1 = Fn7638(m, l3, l1+l2<<2, b+104, aS, b+100, l2, aQ, d0+31729, aS)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d1 < aS {
		goto an
	}
	if l2 != 0 {
		v = A
		goto p
	}
	if A != 0 {
		v = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 31729
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am + 102944
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, am+102398, b+80)
	a = m.M
	goto b
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < br {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = br + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto B
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = m.G12
	if bC == ea {
		goto aq
	}
	eb = m.G29
	if bC != eb {
		goto ar
	}
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD <= 1073741823 {
		goto as
	}
	at = 0
	e = l
	W = 0
q:
	aV = 0
	d = aV
	o = aV
	f = aV
	p = at
f:
	if W != 0 {
		goto at
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ee != ef {
		goto au
	}
	if bL <= p {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eg+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bM < 1073741824 {
		bO = bM
		aY = aW
		goto D
	}
	aZ = aW
E:
	c = aZ
	X = p + 1
av:
	if o == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	au = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[86])))
	bX = m.Env.PySequence_Contains(m, c, el)
	a = m.M
	if au <= bX {
		goto aw
	}
	dz = 61
ax:
	dA = 0
	B = dA
	C = au
	D = f
	E = c
	F = dz
	G = d
	H = e
	I = dA
h:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		J = B
		K = C
		aH = D
		aI = E
		aJ = F
		aK = G
		L = I
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		J = B
		K = C
		aH = D
		aI = E
		aJ = F
		aK = G
		L = I
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = B
	K = C
	aH = D
	aI = E
	aJ = F
	aK = G
	L = I
s:
	if J == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if K == 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto v
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	dJ = aK
	dK = aI
	dL = aH
	dM = aJ
	goto al
F:
	if bn != 0 {
		B = bh
		C = bi
		D = bj
		E = bk
		F = bl
		G = bm
		H = bn
		I = bo
		goto h
	}
	J = bh
	K = bi
	aH = bj
	aI = bk
	aJ = bl
	aK = bm
	L = bo
	goto s
i:
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto G
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	bh = 0
	bi = aG
	bj = aC
	bk = aD
	bl = aE
	bm = aA
	bn = aF
	bo = aB
	goto F
j:
	aA = d
	V = r
	aB = 0
	aC = f
	aD = c
	aE = ay
	aF = e
	aG = az
	goto i
k:
	B = i
	C = ax
	D = f
	E = c
	F = 62
	G = d
	H = e
	I = 0
	goto h
H:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	fa = Fn7640(m)
	a = m.M
	if fa != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	du = m.G1
	if w != 0 {
		goto az
	}
	dv = 21592
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du + dv
	fb = m.G35
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, du+44210, b+32)
	a = m.M
ay:
	aj = 0
	dw = 62
	if w != 0 {
		aA = d
		V = w
		aB = aj
		aC = f
		aD = c
		aE = dw
		aF = e
		aG = aj
		goto i
	}
	B = aj
	C = aj
	D = f
	E = c
	F = dw
	G = d
	H = e
	I = aj
	goto h
d:
	bh = ae
	bi = 0
	bj = af
	bk = c
	bl = ag
	bm = ah
	bn = e
	bo = ai
	goto F
J:
	ae = dp
	af = k
	ag = dq
	ah = j
	ai = 0
	goto d
K:
	dp = do
	dq = 68
	goto J
L:
	dn = 0
	ae = dn
	af = k
	ag = 70
	ah = j
	ai = dn
	goto d
w:
	dm = 0
	aA = bb
	V = bc
	aB = dm
	aC = bd
	aD = be
	aE = bf
	aF = bg
	aG = dm
	goto i
M:
	if 1073741823 < aU {
		at = aq
		e = ar
		W = as
		goto q
	}
	bK = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		at = aq
		e = ar
		W = as
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	at = aq
	e = ar
	W = as
	goto q
ar:
	bG = 60
	bH = 0
	ap = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ap != 0 {
		goto aB
	}
	aT = 0
	bb = aT
	bc = l
	bd = aT
	be = bH
	bf = bG
	bg = aT
	goto w
as:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	bF = 0
	aU = bE
	aq = bF
	ar = l
	as = bF
	goto M
aB:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	if bI == 0 {
		bJ = 0
		bb = bJ
		bc = l
		bd = bJ
		be = bH
		bf = bG
		bg = ap
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = ed
	aq = -1
	ar = ap
	as = bI
	goto M
g:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if bT <= 1073741823 {
		goto aC
	}
	N = q
	O = d
	P = o
	Q = b
	R = f
	goto m
at:
	bP = m.T0[W].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bP != 0 {
		c = bP
		X = p
		goto av
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto g
	}
	eh = m.G30
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn7504(m, bQ, ei)
	a = m.M
	if ej != 0 {
		goto aD
	}
	a0 = 0
	B = a0
	C = a0
	D = f
	E = o
	F = 60
	G = d
	H = e
	I = a0
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
	aZ = aY
	goto E
au:
	if bL <= p {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		aZ = aX
		goto E
	}
	bO = bN
	aY = aX
	goto D
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aC:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	aL = q
	aM = d
	aN = o
	bp = bU
	aO = f
	goto am
aw:
	if bX != 1 {
		goto aE
	}
	em = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[85])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bZ == 0 {
		goto aF
	}
	eo = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	r = eo
aG:
	if r != 0 {
		goto aH
	}
	dz = 62
	goto ax
a:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cF + 1
aI:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	j = m.Env.PyObject_VectorcallMethod(m, eN, b+104, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	cJ = 67
	cK = 0
	if j != 0 {
		goto aJ
	}
	ae = cK
	af = h
	ag = cJ
	ah = g
	ai = 0
	goto d
P:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = cD
	h = cE
	goto a
aE:
	eL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[88])))
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cx + 1
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aL:
	if d == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f != 0 {
		goto aM
	}
	g = S
	h = c
	goto a
aF:
	ep = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	r = ep
	goto aG
aH:
	eq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[89])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(er)+64))
	if b1 == 0 {
		goto aN
	}
	a1 = 62
	a2 = 0
	es = m.G1
	et = m.Env.Py_EnterRecursiveCall(m, es+10679)
	a = m.M
	if et != 0 {
		ay = a1
		az = a2
		goto j
	}
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, r, b0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		i = b2
		goto Q
	}
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		ay = a1
		az = a2
		goto j
	}
	ev = m.G1
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+42561)
	a = m.M
	ay = a1
	az = a2
	goto j
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G29
	if b7 == ey {
		goto aO
	}
	ez = m.G12
	if b7 != ez {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8 != 2 {
		Y = b8
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ca {
		cb = b9
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ca + 1
	eA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = eA
aQ:
	a3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cc <= 1073741823 {
		ci = av
		a6 = a3
		cj = cc
		goto T
	}
	Z = av
	aa = a3
U:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		x = Z
		y = aa
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl == 0 {
		cq = i
		cr = Z
		cs = aa
		goto V
	}
	x = Z
	y = aa
l:
	if d == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if f == 0 {
		g = x
		h = y
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		g = x
		h = y
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw == 0 {
		cD = x
		cE = y
		goto P
	}
	g = x
	h = y
	goto a
aN:
	b3 = 0
	b4 = m.Env.PyObject_Call(m, r, b0, b3)
	a = m.M
	if b4 != 0 {
		i = b4
		goto Q
	}
	ay = 62
	az = b3
	goto j
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	x = cr
	y = cs
	goto l
aP:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		ax = au
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	w = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if w != 0 {
		goto aR
	}
	dr = 0
	goto H
T:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj + 1
	Z = ci
	aa = a6
	goto U
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg + 1
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= ch {
		Z = aw
		aa = a5
		goto U
	}
	ci = aw
	a6 = a5
	cj = ch
	goto T
S:
	if Y < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eB = m.G1
	eC = m.G35
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, eB+102482, b)
	a = m.M
	ax = au
	goto k
aO:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd == 2 {
		goto aS
	}
	Y = cd
	goto S
aU:
	a4 = 0
	if Y < a4 {
		ax = a4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ce = m.G1
	if Y != 0 {
		goto aV
	}
	cf = 21592
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	eF = m.G35
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ce+44210, b+16)
	a = m.M
	ax = a4
	goto k
aV:
	cf = 102944
	goto aW
aR:
	ab = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ab == 0 {
		dr = 1
		goto H
	}
	eJ = m.T0[a7].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eK = Fn7639(m, eJ)
	a = m.M
	if !(0 <= eK) {
		aA = d
		V = w
		aB = ab
		aC = f
		aD = c
		aE = 62
		aF = e
		aG = n
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		x = w
		y = ab
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		x = w
		y = ab
		goto l
	}
	cq = n
	cr = w
	cs = ab
	goto V
aM:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cB <= 1073741823) {
		g = S
		h = c
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		g = S
		h = c
		goto a
	}
	cD = S
	cE = c
	goto P
aJ:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
aX:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	k = m.Env.PyObject_VectorcallMethod(m, eP, b+104, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if k == 0 {
		ae = cK
		af = h
		ag = cJ
		ah = g
		ai = j
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto Y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eQ = m.G23
	if j == eQ {
		goto aa
	}
	eR = m.G24
	if j == eR {
		goto aa
	}
	eS = m.G5
	if j != eS {
		goto aY
	}
aa:
	eT = m.G23
	cV = base.B2i32(j == eT)
aZ:
	if cV != 0 {
		goto a0
	}
	eU = m.G23
	if k == eU {
		goto ab
	}
	eV = m.G24
	if k == eV {
		goto ab
	}
	eW = m.G5
	if k != eW {
		goto a1
	}
ab:
	eX = m.G23
	cY = base.B2i32(k == eX)
a2:
	if cY == 0 {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
a0:
	cZ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[90])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[91])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ac == 0 {
		goto a3
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c0 {
		s = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0 + 1
	s = ac
ac:
	e3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[92])))
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if c4 == 0 {
		goto a4
	}
	e5 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, s, c3)
	a = m.M
	t = e5
a5:
	if t != 0 {
		goto a6
	}
	bb = j
	bc = s
	bd = k
	be = c
	bf = 70
	bg = e
	goto w
aY:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cU < cT {
		do = cT
		goto K
	}
	cV = cU
	goto aZ
a1:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX < cW {
		do = cW
		goto K
	}
	cY = cX
	goto a2
a3:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto a7
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, c1, e1)
	a = m.M
	if e2 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	c2 = Fn7469(m, a8)
	a = m.M
	if c2 == 0 {
		goto L
	}
	s = c2
	goto ac
a4:
	e6 = m.Env.PyObject_GetAttr(m, s, c3)
	a = m.M
	t = e6
	goto a5
a6:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ad
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e8 = m.G28
	if e7 == e8 {
		goto a8
	}
	db = -2147483647
	T = 0
	ad = t
	dc = b + 108
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	dd = 0
	U = Fn7464(m, ad, dc, db, dd)
	a = m.M
	if T == dd {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	di = 70
	if U != 0 {
		goto ba
	}
	dp = 0
	dq = di
	goto J
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c7 + 1
bb:
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c8 + 1
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	db = 2
	T = ba
	ad = a9
	dc = b + 104
	goto a9
ba:
	dj = 0
	e9 = m.Env.PyDict_SetItem(m, q, j, U)
	a = m.M
	if !(dj <= e9) {
		ae = U
		af = k
		ag = di
		ah = j
		ai = dj
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dk {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dl
	if dl != 0 {
		d = j
		o = c
		f = k
		p = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = j
	o = c
	f = k
	p = X
	goto f
az:
	dv = 102944
	goto aA
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, cG, e, f, cH, cI, ad, aG, cJ, cK, cL, cM, R, cN, cO, cP int32
	var cQ, aH, ae, cR, aI, cS, cT, v, S, aJ, aK, cU, aL, aM, aN, aO int32
	var cV, cW, aP, af, aQ, aR, cX, ag, aS, cY, cZ, z, T, aT, aU, c0 int32
	var aV, aW, aX, aY, c1, c2, aZ, ah, a0, a1, a2, a3, a4, c3, c4, a5 int32
	var ai, c5, a6, c6, c7, o, a7, c8, c9, da, db, a8, a9, ba, bb, bc int32
	var U, dc, dd, V, de, df, A, B, bd, be, bf, bg, bh, bi, bj, bk int32
	var dg, bl, bm, aj, dh, bn, ak, di, bo, dj, dk, p, bp, dl, dm, dn int32
	var do, bq, br, bs, bt, bu, w, bv, W, dp, dq, C, bw, bx, by, bz int32
	var bA, bB, dr, X, bC, bD, ds, al, bE, dt, du, bF, dv, dw, dx, g int32
	var am, an, dy, D, dz, dA, ao, dB, dC, dD, r, dE, dF, dG, dH, dI int32
	var dJ, ap, bG, bH, E, bI, bJ, x, dK, bK, dL, bL, dM, dN, i, F int32
	var dO, bM, dP, bN, dQ, dR, aq, bO, dS, dT, dU, dV, ar, bP, bQ, bR int32
	var bS, Y, bT, bU, dW, bV, as, dX, bW, dY, dZ, j, y, d0, bX, d1 int32
	var bY, d2, d3, at, bZ, d4, d5, d6, d7, au, b0, q, b1, b2, d8, d9 int32
	var ea, eb, b3, b4, b5, b6, b7, ec, b8, av, ed, b9, ee, ef, eg, eh int32
	var ca, cb, G, ei, ej, ek, el, cc, cd, ce, aw, cf, em, cg, en, ch int32
	var eo, ep, ci, eq, er, es, h, ax, et, H, eu, ev, ay, ew, ex, ey int32
	var s, ez, eA, eB, eC, eD, eE, az, cj, ck, cl, I, cm, cn, eF, co int32
	var aA, eG, cp, eH, eI, eJ, eK, cq, aB, J, eL, eM, t, eN, eO, K int32
	var L, cr, cs, aC, aD, ct, cu, Z, u, aa, N, cv, O, cw, cx, P int32
	var cy, cz, eP, aE, cA, eQ, eR, cB, eS, Q, cC, ab, ac, cD, k, l int32
	var b, c, d, cE, eT, cF, eU, n int32
	aF = 0
	cG = m.G0
	e = cG - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cH {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	default:
		n = aF
	}
c:
	m.G0 = e + 16
	return n
o:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = eU
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7481(m, l0)
	a = m.M
	goto o
a:
	Fn7430(m, b)
	a = m.M
	Fn7430(m, c)
	a = m.M
	cE = 0
	Fn7430(m, cE)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eT == cE {
		goto d
	}
	Fn7673(m, 1)
	a = m.M
	cF = m.G1
	Fn7453(m, cF+41438, d, cF+996)
	a = m.M
	goto d
b:
	b = 0
	c = k
	d = l
	goto a
p:
	b = 0
	c = cD
	d = 237
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = v
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	n = ac
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	n = ab
	goto c
s:
	bm = l2
	aj = bl
t:
	switch aj {
	case 0:
		goto X
	default:
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bm
	Fn7430(m, ds)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dt = m.G9
	du = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[93])))
	if bE == dt {
		goto Y
	}
	dv = m.G33
	if bE != dv {
		goto Z
	}
Y:
	dw = Fn7650(m, al, bF)
	a = m.M
	g = dw
aa:
	am = 0
	an = 244
	if g == am {
		Q = an
		goto e
	}
	dy = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[94])))
	dz = m.G5
	if D != dz {
		goto ab
	}
	dA = m.G5
	if g != dA {
		goto f
	}
	E = 1
g:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == 0 {
		goto ac
	}
	dK = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[95])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bL == 0 {
		goto ad
	}
	dM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, x, bK)
	a = m.M
	i = dM
ae:
	F = 245
	if i == 0 {
		Q = F
		goto e
	}
	dO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[96])))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dP)+64))
	if bN == 0 {
		goto af
	}
	dQ = m.G1
	dR = m.Env.Py_EnterRecursiveCall(m, dQ+10679)
	a = m.M
	if dR == 0 {
		goto ag
	}
	b = i
	c = 0
	d = F
	goto a
v:
	bl = 0
	goto s
W:
	if l2 != 0 {
		goto ah
	}
	bi = 0
	b = bi
	c = bi
	d = 253
	goto a
V:
	if l2 != 0 {
		goto v
	}
	bh = 0
	b = bh
	c = bh
	d = 249
	goto a
U:
	if l2 != 0 {
		goto ai
	}
	bf = 0
	b = bf
	c = bf
	d = 243
	goto a
aj:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[97])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a6 == 0 {
		goto ak
	}
	c6 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, ai, a5)
	a = m.M
	o = c6
al:
	a7 = 240
	if o == 0 {
		k = R
		l = a7
		goto b
	}
	c8 = m.G23
	if o == c8 {
		goto w
	}
	c9 = m.G24
	if o == c9 {
		goto w
	}
	da = m.G5
	if o != da {
		goto am
	}
w:
	db = m.G23
	ba = base.B2i32(o == db)
an:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ba == 0 {
		goto v
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dd
	V = 241
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	A = Fn7464(m, df, e+8, -2147483647, U)
	a = m.M
	if A == U {
		k = U
		l = V
		goto b
	}
	B = 0
	Fn7503(m, A, B, B)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		k = B
		l = V
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		k = B
		l = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = 0
	c = B
	d = V
	goto a
T:
	if l2 != 0 {
		goto ao
	}
	a2 = 0
	b = a2
	c = a2
	d = 238
	goto a
S:
	if l2 != 0 {
		goto ap
	}
	cD = 0
	goto p
R:
	cI = m.G5
	if l2 == cI {
		goto aq
	}
	ad = 0
	aG = 235
	if l2 == ad {
		k = ad
		l = aG
		goto b
	}
	cJ = m.G1
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetString(m, cL, cJ+26777)
	a = m.M
	k = ad
	l = aG
	goto b
aq:
	cM = m.G1
	R = 0
	cN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[99])))
	cP = m.Env.PyObject_HasAttrWithError(m, cN, cO)
	a = m.M
	switch cP + 1 {
	case 0:
		b = R
		c = R
		d = 236
		goto a
	case 1:
		goto aj
	default:
	}
	cQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[99])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aI == 0 {
		goto ar
	}
	cS = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	v = cS
as:
	if v == 0 {
		cD = R
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cU = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[100])))
	if aL == 0 {
		goto at
	}
	aM = m.G1
	aN = aL + -1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[100]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aM+924372+aN<<2+2028)))
	m.Env.X_Py_NewReference(m, aO)
	a = m.M
	ac = aO
	goto q
ar:
	cT = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	v = cT
	goto as
at:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[101])))
	aP = m.Env.X_PyObject_GC_New(m, cW)
	a = m.M
	if aP != 0 {
		ac = aP
		goto q
	}
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		n = af
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		n = af
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = af
	goto c
ap:
	cX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		z = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[102])))
	z = cZ
au:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	c0 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[100])))
	if aV != 0 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[100]))) = aX
		aY = *(*int32)(unsafe.Add(a, uint32(aW+924372+aX<<2+2028)))
		m.Env.X_Py_NewReference(m, aY)
		a = m.M
		ab = aY
		goto r
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[101])))
	aZ = m.Env.X_PyObject_GC_New(m, c2)
	a = m.M
	if aZ != 0 {
		ab = aZ
		goto r
	}
	ah = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		n = ah
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		n = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = ah
	goto c
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		goto d
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = a4 + 1
	goto d
ak:
	c7 = m.Env.PyObject_GetAttr(m, ai, a5)
	a = m.M
	o = c7
	goto al
am:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a9 < a8 {
		b = o
		c = a8
		d = a7
		goto a
	}
	ba = a9
	goto an
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg + 1
av:
	bl = 1
	goto s
ah:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		goto d
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk + 1
	goto d
e:
	cC = 0
	b = cC
	c = cC
	d = Q
	goto a
aw:
	bm = dr
	aj = 1
	goto t
y:
	aj = 0
	goto t
ax:
	eP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[102])))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		cB = aE
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA + 1
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[102])))
	cB = eR
ay:
	Fn7492(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	eS = Fn7682(m, cB)
	a = m.M
	n = eS
	goto c
X:
	dh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[97])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bo == 0 {
		goto az
	}
	dj = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, ak, bn)
	a = m.M
	p = dj
aA:
	bp = 242
	if p == 0 {
		Q = bp
		goto e
	}
	dl = m.G23
	if p == dl {
		goto z
	}
	dm = m.G24
	if p == dm {
		goto z
	}
	dn = m.G5
	if p != dn {
		goto aB
	}
z:
	do = m.G23
	bs = base.B2i32(p == do)
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if bs != 0 {
		goto ax
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aD:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	C = m.Env.PyObject_VectorcallMethod(m, dq, e+4, int32(-2147483647), W)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	by = 243
	if C == 0 {
		k = W
		l = by
		goto b
	}
	bz = Fn7681(m, l0, C, e+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if bz == 1 {
		goto aE
	}
	if bz != 0 {
		b = 0
		c = W
		d = by
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aw
az:
	dk = m.Env.PyObject_GetAttr(m, ak, bn)
	a = m.M
	p = dk
	goto aA
aB:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if br < bq {
		b = p
		c = bq
		d = bp
		goto a
	}
	bs = br
	goto aC
aE:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto o
Z:
	dx = m.Env.PyObject_GetItem(m, al, bF)
	a = m.M
	g = dx
	goto aa
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eo = m.G9
	ep = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[93])))
	if ch == eo {
		goto aF
	}
	eq = m.G33
	if ch != eq {
		goto aG
	}
aF:
	er = Fn7650(m, x, ci)
	a = m.M
	h = er
aH:
	ax = 250
	if h == 0 {
		k = am
		l = ax
		goto b
	}
	et = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[104])))
	eu = m.G5
	if H != eu {
		goto aI
	}
	ev = m.G5
	if h != ev {
		goto h
	}
	I = 1
i:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if I == 0 {
		goto y
	}
	eF = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[105])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if cp == 0 {
		goto aJ
	}
	eH = m.G23
	eI = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, aA, co, eH)
	a = m.M
	cq = eI
aK:
	aB = 0
	if aB <= cq {
		goto aL
	}
	b = 0
	c = aB
	d = 251
	goto a
ad:
	dN = m.Env.PyObject_GetAttr(m, x, bK)
	a = m.M
	i = dN
	goto ae
aM:
	b = g
	c = 0
	d = an
	goto a
aN:
	dF = m.G23
	if r == dF {
		goto E
	}
	dG = m.G24
	if r == dG {
		goto E
	}
	dH = m.G5
	if r != dH {
		goto aO
	}
E:
	dI = m.G23
	ap = base.B2i32(r == dI)
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if ap < 0 {
		goto aM
	}
	E = ap
	goto g
aQ:
	if g == D {
		E = 1
		goto g
	}
	dE = m.Env.PyUnicode_Equal(m, g, D)
	a = m.M
	E = base.B2i32(dE != 0)
	goto g
f:
	r = m.Env.PyObject_RichCompare(m, g, D, int32(2))
	a = m.M
	if r != 0 {
		goto aN
	}
	b = g
	c = 0
	d = an
	goto a
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = m.G22
	if ao == dB {
		goto f
	}
	dC = m.G25
	if ao != dC {
		goto aR
	}
	if g == D {
		E = 1
		goto g
	}
	goto f
aR:
	dD = m.G11
	if ao == dD {
		goto aQ
	}
	goto f
aO:
	dJ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ap = dJ
	goto aP
G:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto H
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	if Y == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	dW = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[95])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bW == 0 {
		goto aS
	}
	dY = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, as, bV)
	a = m.M
	j = dY
aT:
	y = 246
	if j == 0 {
		Q = y
		goto e
	}
	d0 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d1)+64))
	if bY == 0 {
		goto aU
	}
	d2 = m.G1
	d3 = m.Env.Py_EnterRecursiveCall(m, d2+10679)
	a = m.M
	if d3 != 0 {
		k = j
		l = y
		goto b
	}
	at = 0
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, j, bX, at)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		q = bZ
		goto I
	}
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		b = at
		c = j
		d = y
		goto a
	}
	d5 = m.G1
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetString(m, d7, d5+42561)
	a = m.M
	b = at
	c = j
	d = y
	goto a
af:
	ar = 0
	bP = m.Env.PyObject_Call(m, i, bM, ar)
	a = m.M
	if bP == ar {
		b = i
		c = ar
		d = F
		goto a
	}
	bQ = bP
	goto G
ag:
	aq = 0
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, i, bM, aq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bO != 0 {
		bQ = bO
		goto G
	}
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS != 0 {
		b = i
		c = aq
		d = F
		goto a
	}
	dT = m.G1
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+42561)
	a = m.M
	b = i
	c = aq
	d = F
	goto a
aS:
	dZ = m.Env.PyObject_GetAttr(m, as, bV)
	a = m.M
	j = dZ
	goto aT
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	d8 = m.G23
	if q == d8 {
		goto K
	}
	d9 = m.G24
	if q == d9 {
		goto K
	}
	ea = m.G5
	if q != ea {
		goto aV
	}
K:
	eb = m.G23
	b5 = base.B2i32(q == eb)
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if b5 == 0 {
		goto aX
	}
aY:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = m.G23
	if G == ei {
		goto M
	}
	ej = m.G24
	if G == ej {
		goto M
	}
	ek = m.G5
	if G != ek {
		goto aZ
	}
M:
	el = m.G23
	ce = base.B2i32(G == el)
a0:
	if ce == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cf {
		cg = aw
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf + 1
	em = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = em
a1:
	Fn7492(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	en = Fn7682(m, cg)
	a = m.M
	n = en
	goto c
aU:
	au = 0
	b0 = m.Env.PyObject_Call(m, j, bX, au)
	a = m.M
	if b0 == au {
		b = au
		c = j
		d = y
		goto a
	}
	q = b0
	goto I
a2:
	b = 0
	c = cc
	d = 248
	goto a
aZ:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if cd < cc {
		goto a2
	}
	ce = cd
	goto a0
a3:
	b = 0
	c = cb
	d = 247
	goto a
aX:
	ec = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[97])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if b9 == 0 {
		goto a4
	}
	ee = m.G23
	ef = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, av, b8, ee)
	a = m.M
	ca = ef
a5:
	cb = 0
	if ca < cb {
		goto a3
	}
	goto aY
a6:
	b = q
	c = b3
	d = y
	goto a
aV:
	b3 = 0
	b4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b4 < b3 {
		goto a6
	}
	b5 = b4
	goto aW
a4:
	eg = m.G23
	eh = m.Env.PyObject_SetAttr(m, av, b8, eg)
	a = m.M
	ca = eh
	goto a5
aG:
	es = m.Env.PyObject_GetItem(m, x, ci)
	a = m.M
	h = es
	goto aH
N:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	cl = 0
	if az < cl {
		b = h
		c = cl
		d = ax
		goto a
	}
	I = az
	goto i
a7:
	eE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	az = eE
	goto N
a8:
	if h == H {
		I = 1
		goto i
	}
	eD = m.Env.PyUnicode_Equal(m, h, H)
	a = m.M
	I = base.B2i32(eD != 0)
	goto i
h:
	s = m.Env.PyObject_RichCompare(m, h, H, int32(2))
	a = m.M
	if s == 0 {
		b = h
		c = am
		d = ax
		goto a
	}
	ez = m.G23
	if s == ez {
		goto P
	}
	eA = m.G24
	if s == eA {
		goto P
	}
	eB = m.G5
	if s != eB {
		goto a7
	}
P:
	eC = m.G23
	az = base.B2i32(s == eC)
	goto N
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ew = m.G22
	if ay == ew {
		goto h
	}
	ex = m.G25
	if ay != ex {
		goto a9
	}
	if h == H {
		I = 1
		goto i
	}
	goto h
a9:
	ey = m.G11
	if ay == ey {
		goto a8
	}
	goto h
aJ:
	eJ = m.G23
	eK = m.Env.PyObject_SetAttr(m, aA, co, eJ)
	a = m.M
	cq = eK
	goto aK
aL:
	J = 252
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[107])))
	t = Fn7450(m, eM)
	a = m.M
	if t == 0 {
		k = aB
		l = J
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eO = m.G28
	if eN == eO {
		goto ba
	}
	Z = -2147483648
	u = t
	aa = e + 8
	N = 0
n:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	O = Fn7464(m, u, aa, Z, cv)
	a = m.M
	Fn7430(m, N)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if O == 0 {
		Q = J
		goto e
	}
	P = 0
	Fn7503(m, O, P, P)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cy {
		k = P
		l = J
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cz
	if cz != 0 {
		k = P
		l = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b = 0
	c = P
	d = J
	goto a
ba:
	K = *(*int32)(unsafe.Add(a, uint32(t)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
bc:
	aC = 1
	aD = e + 4
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		Z = aC
		u = K
		aa = aD
		N = L
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		Z = aC
		u = K
		aa = aD
		N = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Z = aC
	u = K
	aa = aD
	N = L
	goto n
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eU = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 102944
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, au+102398, b)
	a = m.M
b:
	dd = m.G1
	Fn9710(m, dd+85683, 155, dd+2355)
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
	Fn9710(m, a6+85683, 156, a6+2355)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[109])))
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
	dh = Fn9802(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, dg+86199, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 102944
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, as+102398, b+32)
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
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[110])))
	aO = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[111])))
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
	Fn9694(m, bx)
	a = m.M
	Fn9694(m, by)
	a = m.M
	dI = m.G31
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = Fn9709(m, Q, dJ)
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
	Fn9712(m, Q, D, C, E)
	a = m.M
	s = p
aq:
	dL = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[112])))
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
	Fn9710(m, c8+85683, Y, c8+2355)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[112])))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bO {
		G = aQ
		goto D
	}
	bR = bO
	bS = aQ
	bT = bN + 947824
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[113])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[114])))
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
	Fn9712(m, Q, D, C, E)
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
	dx = m.G17
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bc, dy)
	a = m.M
	if dz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bd = Fn9729(m, aO)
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
		dC = Fn9816(m, q, p)
		a = m.M
		r = dC
		goto z
	}
aE:
	dD = Fn9817(m, q, p)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[115])))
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
	t = Fn9722(m, F, b+64|4, -2147483648)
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
	dP = m.G23
	if t == dP {
		goto L
	}
	dQ = m.G24
	if t == dQ {
		goto L
	}
	dR = m.G5
	if t != dR {
		goto aH
	}
L:
	dS = m.G23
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
	aR = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[116])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bQ {
		G = aR
		goto D
	}
	bR = bQ
	bS = aR
	bT = bP + 948152
	goto ax
aA:
	d0 = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	x = d0
	goto aB
aC:
	d1 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[117])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d8 = m.G11
	if d7 == d8 {
		c = aw
		goto aL
	}
	b5 = Fn9818(m, aw, d6)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[114])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[119])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[118])))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ek = m.G11
	if ej == ek {
		e = ax
		goto aR
	}
	ce = Fn9818(m, ax, ei)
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eo = m.G11
	if en == eo {
		f = ay
		goto aS
	}
	ci = Fn9818(m, ay, em)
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
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[120])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[121])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = 167
	R = Fn9722(m, eD, b+68, -2147483647)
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
	ev = m.G25
	if eu == ev {
		I = az
		goto s
	}
	cp = Fn9819(m, az)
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
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+65754)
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[113])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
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
	aA = Fn9820(m, b+64, 13, eO+eP+eQ+eR+eS+eT+29, cB<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cB)>>(uint(V)%32))&W|(cC<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cC)>>(uint(V)%32))&W)|(cD<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cD)>>(uint(V)%32))&W)|(cE<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cE)>>(uint(V)%32))&W)|(cF<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cF)>>(uint(V)%32))&W)|(cG<<(uint(T)%32)>>(uint(U)%32)+int32(uint32(cG)>>(uint(V)%32))&W))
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
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	dX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 54191
	cY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aJ = y + 4913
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
	aL = y + 21592
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, y+102398, b)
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
	Fn9710(m, aO+54171, 524, aO+2355)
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
	Fn9710(m, cH+54171, L, cH+2355)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	c4 = m.G35
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	H = Fn9722(m, c5, b+76, -2147483647)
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[133])))
	aI = Fn9874(m, x, cX)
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
	cP = Fn9802(m, l3, l1+l2<<2, b+72, am, b+64, l2, aj, cO+54191, am)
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
	O = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 54191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 102944
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, P+102398, b+32)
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
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[133])))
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
	aJ = y + 5666
	goto ad
ae:
	aK = 1
	goto af
ag:
	aL = y + 102944
	goto ah
aj:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[134])))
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
	Fn9836(m, H, 0)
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
	aW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[135])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[136])))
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
	J = Fn9722(m, I, ba, bb)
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
	bp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[137])))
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
	q = Fn9867(m, p, x, 1)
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
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[137])))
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
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[134])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[138])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[139])))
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
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+10679)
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
	m.Env.PyErr_SetString(m, dU, dS+42561)
	a = m.M
S:
	E = 0
	goto P
d:
	bX = m.G1
	Fn9710(m, bX+54171, A, bX+2355)
	a = m.M
	Fn9711(m, W, b+88, b+84, b+92)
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
	dJ = m.G23
	if j == dJ {
		goto W
	}
	dK = m.G24
	if j == dK {
		goto W
	}
	dL = m.G5
	if j != dL {
		goto aZ
	}
W:
	dM = m.G23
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
	Fn9800(m, dO, B, l, C)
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
	dE = m.Env.Py_EnterRecursiveCall(m, dD+10679)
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
	m.Env.PyErr_SetString(m, dI, dG+42561)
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
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d8 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 102944
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, U+102398, b+64)
	a = m.M
b:
	cL = m.G1
	Fn9710(m, cL+72438, 976, cL+2355)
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
	Fn9710(m, cE+72438, cz, cE+2355)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[140])))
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
	cP = Fn9802(m, l3, l1+l2<<2, b+120, ao, b+116, l2, am, cO+72502, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 102944
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+102398, b+96)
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
	B = Fn9822(m, c, 1, aQ)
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
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[141])))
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
	dN = m.G29
	if b4 == dN {
		goto aj
	}
	dO = m.G12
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
	ck = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[140])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[135])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[136])))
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
	K = Fn9722(m, J, ba, bb)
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
	D = Fn9822(m, c, 1, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto aC
	}
	G = bp
	H = 980
d:
	Fn9694(m, G)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9694(m, dG)
	a = m.M
	bX = m.G1
	Fn9710(m, bX+72438, H, bX+2355)
	a = m.M
	Fn9711(m, X, b+136, b+140, b+132)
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
	i = Fn9723(m, d, N, 0)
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
	dH = m.G23
	if i == dH {
		goto H
	}
	dI = m.G24
	if i == dI {
		goto H
	}
	dJ = m.G5
	if i != dJ {
		goto aD
	}
H:
	dK = m.G23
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
	Fn9800(m, dM, ax, ay, I)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	Z = Y
q:
	Fn9712(m, X, v, u, w)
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
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+26520, b+48)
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
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[142])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[139])))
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
		Fn9913(m)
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
	dk = Fn9923(m, c, L, E)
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
	dp = Fn9923(m, c, 1, x)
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
	du = m.Env.Py_EnterRecursiveCall(m, dt+10679)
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
	m.Env.PyErr_SetString(m, dy, dw+42561)
	a = m.M
S:
	F = 0
	goto N
aF:
	Fn9694(m, ax)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn9694(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	Fn9694(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	Fn9712(m, X, v, u, w)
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
	d4 = Fn9845(m)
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
	dR = m.G35
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+102482, b)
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
	cd = 21592
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	dU = m.G35
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, cc+44210, b+16)
	a = m.M
	l = aC
	n = 0
	o = cb
	goto a
aW:
	cd = 102944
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
	dZ = Fn9844(m, dY)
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
	cv = 21592
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	d5 = m.G35
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cu+44210, b+32)
	a = m.M
	l = y
	n = ad
	o = ac
	goto a
aZ:
	cv = 102944
	goto a0
}
func Fn11763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aI, cW, L, aJ, ai, aK, aj, aL, ak, cX, cY, al, aM, am int32
	var aN, N, cZ, c0, c1, an, c2, c3, aO, ao, ap, aP, c4, aQ, aR, aq int32
	var z, A, c5, c6, c7, c8, aS, h, t, B, c9, ar, u, da, aT, as int32
	var aU, at, aV, db, O, c, d, v, dc, dd, de, aW, aX, aY, P, au int32
	var df, dg, dh, aZ, a0, di, dj, e, a1, a2, a3, dk, dl, F, a4, av int32
	var a5, a6, a7, a8, Q, a9, ba, bb, bc, bd, be, k, bf, dm, R, w int32
	var l, dn, bg, do, dp, dq, dr, ds, aw, bh, ax, bi, dt, bj, ay, bk int32
	var du, dv, az, S, bl, bm, bn, dw, dx, bo, g, bp, bq, T, dy, dz int32
	var dA, dB, br, bs, bt, bu, bv, bw, bx, aA, dC, dD, C, by, bz, bA int32
	var bB, bC, bD, bE, bF, D, U, V, dE, dF, W, bG, bH, bI, bJ, bK int32
	var bL, X, bM, dG, aB, dH, G, bN, bO, dI, dJ, dK, bP, i, dL, bQ int32
	var dM, bR, dN, dO, j, bS, bT, bU, dP, dQ, aC, aD, bV, bW, bX, bY int32
	var x, bZ, E, b0, dR, y, b1, H, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aE, cc, cd, aF, ce, cf, aG, cg, ch, ci, Y, cj, ck, cl int32
	var cm, cn, co, cp, n, o, aH, p, q, r, s, I, cq, Z, cr, cs int32
	var ct, cu, cv, cw, aa, cx, cy, ab, cz, cA, ac, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, f, ad, cM, cN, ae, cO, cP, J, af, dS int32
	var dT, dU, ag, cQ, cR, ah, cS, cT, cU, K int32
	var dV int64
	_, _, _ = c1, dF, dU
	cV = m.G0
	b = cV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	dV = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	if l3 == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto F
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto G
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 35827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 21592
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, N+102398, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cU = m.G1
	Fn11657(m, cU+35776, 135, cU+2701)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 35827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21592
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, af+102398, b+32)
	a = m.M
	goto d
ag:
	J = z + 2
	goto c
ah:
	J = z + 3
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ar = c9
ai:
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if u == 0 {
		goto aj
	}
	da = m.G5
	if u != da {
		goto ak
	}
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aT != 0 {
		ar = aT
		goto ai
	}
	as = 0
	O = as
	c = as
	d = as
al:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto am
	}
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+42410)
	a = m.M
H:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bf = *(*int32)(unsafe.Add(a, uint32(B)+88))
	dm = m.G31
	R = 140
	if bf == k {
		n = k
		o = R
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	l = *(*int32)(unsafe.Add(a, uint32(dm)))
	if w == l {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if bg&67108864 == 0 {
		goto an
	}
	do = Fn11764(m, w, l)
	a = m.M
	az = do
I:
	S = 0
	if az == S {
		p = k
		q = S
		r = S
		s = S
		I = R
		goto h
	}
k:
	bl = m.G1
	Fn11657(m, bl+35776, 140, bl+2701)
	a = m.M
	Fn11752(m, B, b+92, b+84, b+88)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bm + 1
ao:
	bn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bo = 0
	g = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483646), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	T = 142
	if g == 0 {
		n = bo
		o = T
		goto a
	}
	dy = m.G23
	if g == dy {
		goto K
	}
	dz = m.G24
	if g == dz {
		goto K
	}
	dA = m.G5
	if g != dA {
		goto ap
	}
K:
	dB = m.G23
	bu = base.B2i32(g == dB)
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = m.Env.PyObject_VectorcallMethod(m, dD, b+72, int32(-2147483647), aA)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if C == 0 {
		n = aA
		o = T
		goto a
	}
	bA = 0
	bB = m.Env.PySequence_Contains(m, C, h)
	a = m.M
	if bA <= bB {
		goto as
	}
	bC = 0
	p = bC
	q = bC
	r = C
	s = bA
	I = T
h:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	if Z == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cL = m.G1
	Fn11657(m, cL+35776, I, cL+2701)
	a = m.M
	f = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		K = f
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		K = f
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		K = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	K = f
	goto f
O:
	aO = (2 - l2) & 3
	if aO == 0 {
		aq = l2
		goto at
	}
	ao = l2
	ap = b + 64 + l2<<2
	aP = aO
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c4 == 0 {
		J = ao
		goto c
	}
	aQ = ao + 1
	aR = aP + -1
	if aR != 0 {
		ao = aQ
		ap = ap + 4
		aP = aR
		goto au
	}
	aq = aQ
at:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = aq
	A = b + 64 + aq<<2
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		J = z
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto aw
	}
	J = z + 1
	goto c
ad:
	an = 0
	c2 = m.G1
	c3 = Fn11740(m, l3, aJ, b+72, an, b+64, l2, L, c2+35827, an)
	a = m.M
	if c3 < an {
		goto d
	}
	goto O
F:
	if l2 != 2 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto g
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = 0
	cX = m.G1
	cY = Fn11740(m, l3, aJ, b+72, ak, b+64, l2, L, cX+35827, ak)
	a = m.M
	if cY < ak {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
aw:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto ah
	}
	aS = z + 4
	if aS != 2 {
		z = aS
		A = A + 16
		goto av
	}
	goto g
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aB:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
aC:
	db = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	O = u
	c = at
	d = db
	goto al
a:
	aH = 0
	p = n
	q = aH
	r = aH
	s = aH
	I = o
	goto h
P:
	n = 0
	o = 144
	goto a
Q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = cp
	goto b
am:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = b + 76
	aY = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	if au != df {
		goto aE
	}
	aZ = 24
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(P+aZ)))
	if a0 == 0 {
		goto R
	}
	di = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, aX, -2147483646, 0)
	a = m.M
	e = di
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto S
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if e == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	F = m.Env.PyObject_VectorcallMethod(m, dl, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
w:
	if F == 0 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = O
	if Q == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = F
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		f = F
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be == 0 {
		cp = F
		goto Q
	}
	f = F
	goto b
R:
	dj = m.Env.PyObject_VectorcallDict(m, P, aX, int32(-2147483646), int32(0))
	a = m.M
	e = dj
	goto aG
aE:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dg&8 == 0 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)+28))
	aZ = dh
	goto aF
aI:
	av = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = av
aK:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto w
aJ:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5
	goto aK
an:
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	if -1 < dq {
		goto i
	}
	if -1 < bg {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if dr&1073741824 == 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ds&64 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aw == 0 {
		goto aL
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bh < 1 {
		n = k
		o = R
		goto a
	}
	ax = aw + 16
	bi = bh
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dt == l {
		goto k
	}
	bj = bi + -1
	if bj == 0 {
		n = k
		o = R
		goto a
	}
	ax = ax + 4
	bi = bj
	goto aM
i:
	dv = m.Env.PyErr_GivenExceptionMatches(m, w, l)
	a = m.M
	az = dv
	goto I
aL:
	ay = w
aN:
	if ay == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bk != l {
		ay = bk
		goto aN
	}
	goto k
aO:
	du = m.G20
	az = base.B2i32(l == du)
	goto I
ap:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if br <= bs {
		bu = bs
		goto aq
	}
	bt = 0
	p = br
	q = bt
	r = g
	s = bt
	I = T
	goto h
aP:
	bM = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[151])))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[152])))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aB, dH)
	a = m.M
	if G == 0 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		i = G
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	i = G
T:
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[153])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bR == 0 {
		goto aR
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, bQ)
	a = m.M
	j = dN
aS:
	bS = 144
	if j == 0 {
		n = i
		o = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = m.G28
	if dP == dQ {
		goto aT
	}
	x = 0
	bZ = -2147483648
	E = j
	b0 = b + 76
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	dR = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[154])))
	if y == 0 {
		b9 = x
		ca = E
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aW:
	H = m.Env.PyObject_Vectorcall(m, E, b0, bZ, y)
	a = m.M
	if x == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if H != 0 {
		goto aX
	}
	b8 = 0
	b9 = b8
	ca = b8
aV:
	cb = 0
	p = cb
	q = b9
	r = cb
	s = ca
	I = bS
	goto h
M:
	bF = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dE == D {
		goto X
	}
	dF = m.Env.PyException_SetTraceback(m, V, D)
	a = m.M
X:
	W = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	*(*int32)(unsafe.Add(a, uint32(bF)+88)) = V
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	n = X
	o = 143
	goto a
as:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto Y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	if bB != 0 {
		goto aP
	}
	goto M
aQ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aY
	}
	dI = m.G17
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bO, dJ)
	a = m.M
	if dK == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bP = Fn11664(m, aB)
	a = m.M
	if bP == 0 {
		goto P
	}
	i = bP
	goto T
aR:
	dO = m.Env.PyObject_GetAttr(m, i, bQ)
	a = m.M
	j = dO
	goto aS
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
a0:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	x = aD
	bZ = 1
	E = aC
	b0 = b + 72
	goto aU
aX:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	if Y == 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = H
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = H
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		f = H
		goto b
	}
	cp = H
	goto Q
}
func Fn12210(m *base.Module) int32 {
	a := m.M
	var K, b, r, d, k, L, N, O, P, Q, s, l, R, S, T, U int32
	var V, t, j, W, X, Y, Z, aa, ab, u, e, ac, ad, ae, af, ag int32
	var ah, v, ai, aj, ak, al, w, n, am, an, ao, ap, aq, x, f, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, y, g, aB, aC, aD, aE, z int32
	var aF, aG, aH, aI, A, i, aJ, aK, aL, aM, aN, aO, aP, B, h, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, C, c, aY, aZ, a0, a1, a2, D, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, E, F, G, p, H, q int32
	var I, J, o int32
	K = m.G0
	b = K - 112
	m.G0 = b
	r = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = r
		goto b
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	s = Fn12225(m, b+44, b+48, O, P, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160]))) = s
	if s == 0 {
		goto a
	}
	l = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	t = Fn12225(m, b+40, b+48, T, U, V, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	u = Fn12225(m, b+36, b+48, Z, aa, ab, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	w = Fn12225(m, b+32, b+48, ai, aj, ak, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	x = Fn12225(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	y = Fn12225(m, b+24, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	A = Fn12225(m, b+20, b+48, aG, aH, aI, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	B = Fn12225(m, b+16, b+48, aN, aO, aP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	C = Fn12225(m, b+12, b+48, aV, aW, aX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212]))) = C
	if C == 0 {
		goto a
	}
	c = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	E = Fn12225(m, b+8, b+48, bb, bc, bd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = E
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		o = 0
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	p = 0
	if G == p {
		J = p
		goto c
	}
	o = p
b:
	m.G0 = b + 112
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = J
	goto b
a:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		o = r
		goto b
	}
	q = -1
	I = H + q
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		o = q
		goto b
	}
	J = q
	goto c
}
func Fn12342(m *base.Module, l0 int32) int32 {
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
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3
	aC = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[227])))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[228])))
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
	d0 = m.G17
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
	ea = m.G24
	cD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < cD {
		goto as
	}
	eb = m.G24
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
	ec = m.G24
	if e == 0 {
		J = ec
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = m.G24
	if 1073741823 < cJ {
		J = ed
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	ee = m.G24
	if cK != 0 {
		J = ee
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ef = m.G24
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
	aI = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[229])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[230])))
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
	c = Fn12232(m, K, aW, aX)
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
	dj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[232])))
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
	A = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[233])))
	dm = m.G5
	if A != dm {
		goto aI
	}
	dn = m.G5
	do = m.G23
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
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[234])))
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
	dV = m.Env.Py_EnterRecursiveCall(m, dU+10679)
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
	m.Env.PyErr_SetString(m, dZ, dX+42561)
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
	dO = m.G23
	if j == dO {
		goto aa
	}
	dP = m.G24
	if j == dP {
		goto aa
	}
	dQ = m.G5
	if j != dQ {
		goto aM
	}
aa:
	dR = m.G23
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
	Fn12248(m, dT, E, n, F)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	B = T
	goto j
aO:
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+10679)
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
	m.Env.PyErr_SetString(m, dN, dL+42561)
	a = m.M
ac:
	j = 0
	goto H
h:
	bj = m.G1
	Fn12224(m, bj+3166, 146, bj+2271)
	a = m.M
	Fn12323(m, L, b+28, b+20, b+24)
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
	dp = m.G22
	if ao == dp {
		goto i
	}
	dq = m.G25
	if ao != dq {
		goto aT
	}
	dr = m.G23
	if g == A {
		l = dr
		goto b
	}
	goto i
aT:
	ds = m.G10
	if ao != ds {
		goto i
	}
	dt = m.G23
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
	dx = m.G23
	if ap == 1 {
		l = dx
		goto b
	}
	dy = m.G23
	bd = 16
	dz = m.Env.Memcmp(m, g+bd, A+bd, ap)
	a = m.M
	if dz == 0 {
		l = dy
		goto b
	}
ae:
	dA = m.G24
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
	Fn12224(m, cW+3166, 145, cW+2271)
	a = m.M
	J = 0
	goto g
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if cu&67108864 == 0 {
		goto aU
	}
	d2 = Fn12344(m, C, u)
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
	d8 = m.G20
	ax = base.B2i32(u == d8)
	goto ag
}
