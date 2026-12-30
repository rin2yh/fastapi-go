//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p79"
	"unsafe"
)

func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dR, b, j, a9, dS, aG, aH, ba, aI, bb, dT, dU, bc, dV, bd int32
	var dW, be, aJ, dX, ai, dY, dZ, d0, aj, bf, bg, ak, bh, aK, aL, bi int32
	var d1, bj, d2, bk, e, l, bl, bm, bn, d3, d4, d, bo, bp, bq, L int32
	var d5, br, bs, bt, d6, d7, d8, f, bu, d9, bv, ea, bw, eb, ec, g int32
	var bx, ed, by, ee, ef, eg, bz, eh, ei, bA, ej, bB, bC, bD, bE, C int32
	var bF, bG, ek, el, aM, aN, bH, bI, em, al, am, X, aO, aP, D, bJ int32
	var bK, bL, bM, bN, an, h, i, en, t, bO, bP, bQ, c, bR, bS, eo int32
	var bT, ep, bU, eq, er, n, ao, es, et, eu, ev, bV, bW, bX, bY, bZ int32
	var ew, b0, ex, b1, ey, ez, E, b2, b3, b4, eA, b5, eB, b6, eC, eD int32
	var F, aQ, N, b7, b8, b9, eE, ca, cb, cc, O, cd, eF, ce, cf, eG int32
	var cg, eH, ch, eI, eJ, o, ci, eK, eL, eM, eN, cj, ck, cl, cm, cn int32
	var co, eO, eP, P, cp, cq, cr, cs, eQ, ct, cu, aR, cv, cw, eR, ap int32
	var cx, cy, cz, cA, eS, aS, eT, Y, cB, cC, eU, eV, eW, aT, u, eX int32
	var eY, Q, R, cD, cE, aU, aV, cF, cG, v, G, aq, ar, eZ, e0, cH int32
	var as, cI, cJ, cK, cL, cM, cN, cO, e1, e2, S, aW, cP, cQ, e3, cR int32
	var e4, cS, e5, T, cT, e6, aX, e7, Z, cU, cV, e8, e9, fa, aY, w int32
	var fb, fc, U, aa, cW, cX, aZ, a0, cY, cZ, x, H, at, au, fd, fe int32
	var c0, ab, c1, c2, c3, c4, c5, c6, c7, c8, c9, ff, fg, ac, da, db int32
	var dc, dd, de, df, dg, k, ad, ae, af, ag, dh, di, a1, a2, p, q int32
	var r, s, av, dj, dk, y, z, A, B, I, aw, dl, dm, dn, do, dp int32
	var dq, dr, fh, ds, dt, a3, du, dv, dw, dx, a4, a5, a6, a7, a8, ax int32
	var ay, az, aA, aB, dy, dz, J, V, W, K, dA, dB, dC, dD, dE, dF int32
	var aC, dG, dH, aD, dI, dJ, dK, dL, aE, dM, dN, dO, dP, dQ, ah int32
	var fi int64
	_, _, _, _ = d0, d5, d8, eg
	aF = 0
	dR = m.G0
	b = dR - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == aF {
		ah = aF
		goto e
	}
	a9 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fi = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fi
	if l3 == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto j
	}
	if aG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 10142
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	br = L + 5130
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 1 {
		goto aq
	}
	bs = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if l2 < 1 {
		goto as
	}
	bt = L + 21920
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, L+104287, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= dO {
		goto D
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	dQ = m.G1
	Fn269(m, dQ+10115, 608, dQ+2151)
	a = m.M
	ah = aF
e:
	m.G0 = b + 112
	return ah
g:
	if K == 0 {
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto l
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	dE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= dK {
		ah = W
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		ah = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ah = W
	goto e
F:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		J = ax
		V = ay
		W = az
		K = aA
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		J = ax
		V = ay
		W = az
		K = aA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	J = ax
	V = ay
	W = az
	K = aA
	goto g
G:
	if a8 == 0 {
		J = a4
		V = a5
		W = a6
		K = a7
		goto g
	}
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	goto F
au:
	a4 = y
	a5 = z
	a6 = 0
	a7 = A
	a8 = B
	goto G
H:
	if 1073741823 < a3 {
		goto I
	}
	dx = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = ds
	a5 = dt
	a6 = du
	a7 = dv
	a8 = dw
	goto G
J:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = do
	dt = dp
	a3 = fh
	du = 0
	dv = dq
	dw = dr
	goto H
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	dn = m.G1
	Fn269(m, dn+10115, I, dn+2151)
	a = m.M
	if d == 0 {
		goto au
	}
	do = y
	dp = z
	dq = A
	dr = B
	goto J
av:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aw
	}
	a1 = 0
	a2 = 616
K:
	p = 0
	q = e
	r = a1
	s = a2
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		y = p
		z = q
		A = r
		B = f
		I = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	y = p
	z = q
	A = r
	B = f
	I = s
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bn = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2])))
	d = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483646), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto av
	}
	bq = 0
	y = bn
	z = e
	A = bq
	B = bq
	I = 615
	goto b
A:
	switch l2 + -1 {
	case 0:
		aK = 0
		goto M
	case 1:
		goto az
	default:
		goto an
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
B:
	dT = m.G1
	dU = Fn401(m, l3, l1+l2<<2, b+80, j, b+72, l2, aG, dT+10142, 1)
	a = m.M
	if dU < 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bc != 0 {
		aJ = bc
		goto aA
	}
	dV = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bd {
		goto aB
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bd + 1
aB:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	aJ = be
aA:
	if l2 != 0 {
		e = aJ
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		e = aJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 104833
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+104287, b+48)
	a = m.M
	goto j
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto B
am:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ba + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto C
M:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aK != 0 {
		e = aK
		goto h
	}
	d1 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aF
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aF:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	e = bk
	goto h
az:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aK = ak
	goto M
ao:
	br = L + 5883
	goto ap
aq:
	bs = 1
	goto ar
as:
	bt = L + 104833
	goto at
aw:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	d9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[3])))
	ea = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bw == bu {
		goto aH
	}
	eb = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l, bv)
	a = m.M
	g = eb
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto aJ
	}
	bx = 0
	y = bx
	z = e
	A = bx
	B = f
	I = 617
	goto b
aH:
	ec = m.Env.PyObject_GetAttr(m, l, bv)
	a = m.M
	g = ec
	goto aI
aJ:
	ed = m.G5
	if g != ed {
		goto aK
	}
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 16426
	ee = m.G4
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, by+104538, b+32)
	a = m.M
aL:
	a1 = 0
	a2 = 617
	goto K
N:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bN = b + 80 | 4
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	h = an
	i = an
P:
	en = Fn413(m, D, bJ, b+104, b+100, b+108, bK)
	a = m.M
	switch en + 1 {
	case 0:
		ad = h
		ae = D
		af = i
		ag = 617
		goto q
	case 1:
		goto aM
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h == bQ {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	eo = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[4])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bU == 0 {
		goto aN
	}
	eq = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	n = eq
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	ao = 618
	if n == 0 {
		k = ao
		goto a
	}
	es = m.G9
	if n == es {
		goto Q
	}
	et = m.G10
	if n == et {
		goto Q
	}
	eu = m.G5
	if n != eu {
		goto aP
	}
Q:
	ev = m.G9
	bW = base.B2i32(n == ev)
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if bW == bZ {
		goto S
	}
	ew = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[5])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b1 == 0 {
		goto aR
	}
	ey = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	E = ey
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	if E == 0 {
		k = ao
		goto a
	}
	b2 = m.Env.PyDict_Contains(m, j, E)
	a = m.M
	if b2 < 0 {
		k = ao
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if b2 != 1 {
		goto S
	}
	eA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[5])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b6 == 0 {
		goto aT
	}
	eC = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	F = eC
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aQ = 619
	if F == 0 {
		k = aQ
		goto a
	}
	N = Fn415(m, j, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if N == 0 {
		k = aQ
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	eE = m.Env.PyDict_SetItem(m, f, t, N)
	a = m.M
	if eE < b9 {
		k = aQ
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb == 0 {
		aR = N
		goto t
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = t
	goto P
V:
	D = C
	bJ = 0
	bK = bE
	goto N
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = m.G11
	ei = m.G1
	if bz == eh {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[6])))
	ej = m.G33
	if bz != ej {
		goto aW
	}
aV:
	bB = m.Env.PyDict_Size(m, g)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC <= 1073741823 {
		goto aX
	}
	X = g
	aO = bB
	aP = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	if X != 0 {
		D = X
		bJ = aO
		bK = aP
		goto N
	}
	goto aL
aW:
	if bA == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bE = 0
	C = m.Env.PyObject_VectorcallMethod(m, bA, b+80, int32(-2147483647), bE)
	a = m.M
	if C != 0 {
		goto aZ
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	a1 = bF
	a2 = 617
	goto K
aX:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + bD
	X = g
	aO = bB
	aP = bD
	goto W
i:
	X = al
	aO = am
	aP = 0
	goto W
aY:
	em = m.Env.PyObject_GetIter(m, g)
	a = m.M
	al = em
	am = 0
	goto i
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ek = m.G31
	if bG == ek {
		goto V
	}
	el = m.G32
	if bG == el {
		goto V
	}
	aM = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aN = 0
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		al = aM
		am = aN
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		al = aM
		am = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	al = aM
	am = aN
	goto i
q:
	dh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dh {
		p = ad
		q = e
		r = af
		s = ag
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = di
	if di != 0 {
		p = ad
		q = e
		r = af
		s = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	p = ad
	q = e
	r = af
	s = ag
	goto c
a:
	ad = c
	ae = D
	af = t
	ag = k
	goto q
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	eR = m.G1
	ap = Fn428(m, eR+872524, f, j)
	a = m.M
	if ap != 0 {
		goto a0
	}
	p = h
	q = e
	r = i
	s = 624
	goto c
aN:
	er = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	n = er
	goto aO
aP:
	bV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bV < 0 {
		k = ao
		goto a
	}
	bW = bV
	goto aQ
t:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto d
S:
	cc = m.Env.PyDict_Contains(m, j, t)
	a = m.M
	if 0 <= cc {
		goto a1
	}
	k = 620
	goto a
aR:
	ez = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	E = ez
	goto aS
aT:
	eD = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	F = eD
	goto aU
a1:
	if cc != 1 {
		goto a2
	}
	O = Fn415(m, j, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	cd = 621
	if O == 0 {
		k = cd
		goto a
	}
	eF = m.Env.PyDict_SetItem(m, f, t, O)
	a = m.M
	if eF < 0 {
		k = cd
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf == 0 {
		aR = O
		goto t
	}
	goto d
a2:
	eG = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ch == 0 {
		goto a3
	}
	eI = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	o = eI
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	ci = 622
	if o == 0 {
		k = ci
		goto a
	}
	eK = m.G9
	if o == eK {
		goto Y
	}
	eL = m.G10
	if o == eL {
		goto Y
	}
	eM = m.G5
	if o != eM {
		goto a5
	}
Y:
	eN = m.G9
	ck = base.B2i32(o == eN)
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ck != 0 {
		h = c
		i = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a7:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, eP, b+80, int32(-2147483647), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	cs = 623
	if P == cr {
		k = cs
		goto a
	}
	eQ = m.Env.PyDict_SetItem(m, f, t, P)
	a = m.M
	if eQ < 0 {
		k = cs
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto d
	}
	aR = P
	goto t
a3:
	eJ = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	o = eJ
	goto a4
a5:
	cj = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cj < 0 {
		k = ci
		goto a
	}
	ck = cj
	goto a6
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	cA = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[10])))
	eT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aS, eT)
	a = m.M
	if Y == cz {
		goto a8
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	u = Y
ba:
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eY = m.G21
	if eX == eY {
		goto bb
	}
	v = 0
	G = u
	aq = bN
	ar = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	cH = 0
	as = Fn255(m, G, aq, ar, cH)
	a = m.M
	if v == cH {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	if as == cM {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	e1 = m.G5
	if e == e1 {
		goto bc
	}
	T = e
bd:
	cT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[9])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[10])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aX, e7)
	a = m.M
	if Z == 0 {
		goto be
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	w = Z
bg:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = m.G21
	if fb == fc {
		goto bh
	}
	x = 0
	H = w
	at = bN
	au = -2147483645
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	c0 = 0
	ab = Fn255(m, H, at, au, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if x == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if ab == c5 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c8 + 1
bi:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, fg, b+80, int32(-2147483647), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ac != 0 {
		goto bj
	}
	dc = m.G1
	Fn269(m, dc+10115, 629, dc+2151)
	a = m.M
	do = h
	dp = T
	dq = i
	dr = f
	goto J
w:
	y = h
	z = e
	A = i
	B = f
	I = 625
	goto b
a8:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ah
	}
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cC, eV)
	a = m.M
	if eW != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto w
ah:
	aT = Fn272(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	if aT == 0 {
		goto w
	}
	u = aT
	goto ba
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bb:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD + 1
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	aU = 4
	aV = b + 80
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		v = Q
		G = R
		aq = aV
		ar = aU
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		v = Q
		G = R
		aq = aV
		ar = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = Q
	G = R
	aq = aV
	ar = aU
	goto u
bc:
	e2 = m.G5
	S = Fn426(m, j)
	a = m.M
	if S == 0 {
		p = h
		q = e2
		r = i
		s = 627
		goto c
	}
	aW = m.Env.PySet_New(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	if aW == 0 {
		ad = h
		ae = S
		af = i
		ag = 627
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	e3 = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < cR {
		goto aj
	}
	e4 = m.G5
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = cS
	if cS != 0 {
		goto aj
	}
	e5 = m.G5
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	T = aW
	goto bd
z:
	p = h
	q = T
	r = i
	s = 628
	goto c
be:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto ak
	}
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cV, e9)
	a = m.M
	if fa != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto z
ak:
	aY = Fn272(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if aY == 0 {
		goto z
	}
	w = aY
	goto bg
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW + 1
bo:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	aZ = 4
	a0 = b + 80
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		x = aa
		H = U
		at = a0
		au = aZ
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		x = aa
		H = U
		at = a0
		au = aZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = aa
	H = U
	at = a0
	au = aZ
	goto x
bj:
	dd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(df <= 1073741823) {
		ax = h
		ay = T
		az = d
		aA = i
		aB = f
		goto F
	}
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	ds = h
	dt = T
	a3 = dg
	du = d
	dv = i
	dw = f
	goto H
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, a7, dV, aA, aB, a8, dW, dX, a9, dY, ba, dZ, bb, aC, d0 int32
	var ai, d1, d2, d3, aj, bc, bd, aD, be, d4, bf, d5, bg, aE, d6, p int32
	var aF, d7, g, bh, ak, d8, d9, ea, al, bi, bj, bk, c, bl, eb, bm int32
	var ec, bn, ed, ee, B, bo, bp, ef, eg, eh, bq, br, bs, ei, bt, ej int32
	var bu, ek, el, e, em, en, eo, ep, bv, bw, bx, C, by, eq, aG, bz int32
	var er, es, q, et, eu, H, bA, bB, bC, bD, bE, bF, ev, ew, ex, bG int32
	var bH, D, d, aH, bI, ey, aI, ez, T, bJ, bK, eA, eB, eC, bL, h int32
	var bM, eD, aJ, eE, U, bN, bO, eF, eG, eH, bP, j, bQ, eI, aK, eJ int32
	var V, bR, bS, eK, eL, eM, bT, r, bU, bV, bW, bX, eN, eO, eP, eQ int32
	var E, bY, bZ, b0, b1, eR, eS, aL, aM, b2, b3, b4, b5, I, W, b6 int32
	var b7, i, b8, b9, ca, cb, cc, cd, am, ce, eT, eU, cf, cg, ch, an int32
	var eV, ci, eW, aN, ao, ap, aq, cj, f, ar, X, k, F, eX, eY, ck int32
	var eZ, aO, cl, aP, cm, aQ, cn, aR, co, cp, e0, e1, e2, cq, cr, cs int32
	var ct, cu, e3, e4, e5, cv, cw, cx, e6, aS, e7, Y, cy, cz, cA, e8 int32
	var e9, fa, cB, s, fb, fc, aT, aU, cC, cD, cE, cF, cG, J, Z, cH int32
	var as, cI, cJ, cK, cL, cM, cN, cO, fd, fe, ff, fg, cP, fh, fi, z int32
	var cQ, aV, fj, fk, cR, at, cS, K, cT, fl, aW, fm, aa, cU, cV, fn int32
	var fo, fp, cW, t, fq, fr, aX, aY, cX, cY, cZ, c0, L, ab, c1, c2 int32
	var au, c3, c4, c5, c6, c7, c8, c9, G, da, db, dc, fs, dd, ft, de int32
	var fu, fv, A, fw, aZ, fx, a0, df, dg, av, ac, ad, a1, dh, di, a2 int32
	var a3, a4, dj, a5, dk, dl, dm, dn, do, dp, dq, dr, aw, ax, ds, u int32
	var v, w, x, y, dt, N, O, P, Q, R, S, a6, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, l, n, o, dJ, ae int32
	var af, ag, dK, dL, dM, dN, dO, dP, ay, dQ, dR, az, dS, dT, ah int32
	var fy int64
	_, _ = d3, ea
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fy = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fy
	if l3 == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto h
	}
	if aA == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 70383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 104833
	d8 = m.G12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ak+104287, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	bk = m.G1
	Fn868(m, bk+70364, 655, bk+2649)
	a = m.M
	ah = 0
e:
	m.G0 = b + 80
	return ah
I:
	if g == 0 {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if ag == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if ae == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		ah = af
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		ah = af
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		ah = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ah = af
	goto e
a:
	dJ = m.G1
	Fn868(m, dJ+70364, n, dJ+2649)
	a = m.M
	ae = l
	af = aF
	ag = o
	goto I
at:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto au
	}
	bl = 0
	l = bl
	n = 664
	o = bl
	goto a
n:
	d6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[16])))
	g = Fn854(m, d7, aF, aF)
	a = m.M
	if g != 0 {
		goto at
	}
	bh = 0
	l = bh
	n = 661
	o = bh
	goto a
G:
	if l2 != 1 {
		goto as
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	d4 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bf {
		goto aw
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bf + 1
aw:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	aE = bg
	goto n
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto d
H:
	dW = m.G1
	dX = Fn1009(m, l3, l1+l2<<2, b+64, b+56, l2, aA, dW+70383)
	a = m.M
	if dX < 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 != 0 {
		aC = a9
		goto ax
	}
	dY = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ba {
		goto ay
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ba + 1
ay:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	aC = bb
ax:
	if l2 != 0 {
		aE = aC
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d0 != 0 {
		aE = aC
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 70383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 104833
	d1 = m.G12
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+104287, b+32)
	a = m.M
	goto h
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	goto H
au:
	eb = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[17])))
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bn == 0 {
		goto aA
	}
	ed = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, p, bm)
	a = m.M
	B = ed
aB:
	if B != 0 {
		goto aC
	}
	bo = 0
	aw = bo
	ax = bo
o:
	ds = 0
	u = ds
	v = aw
	w = ax
	x = ds
	y = 664
b:
	dt = 0
	N = dt
	O = u
	P = v
	Q = w
	R = x
	S = dt
	a6 = y
J:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if P == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if N == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	dG = 0
	if S == dG {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	l = 0
	n = a6
	o = dG
	goto a
aA:
	ee = m.Env.PyObject_GetAttr(m, p, bm)
	a = m.M
	B = ee
	goto aB
aC:
	bp = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[18])))
	eh = m.Env.PyDict_SetItem(m, c, eg, B)
	a = m.M
	if eh < bp {
		aw = B
		ax = bp
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aD:
	ei = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[19])))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bu == 0 {
		goto aE
	}
	ek = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, p, bt)
	a = m.M
	e = ek
aF:
	if e != 0 {
		goto aG
	}
	dl = 0
	dm = g
aH:
	dn = 0
	do = dn
	dp = dl
	dq = dm
	dr = dn
aI:
	u = do
	v = dp
	w = dq
	x = dr
	y = 667
	goto b
aE:
	el = m.Env.PyObject_GetAttr(m, p, bt)
	a = m.M
	e = el
	goto aF
aG:
	em = m.G9
	if e == em {
		goto M
	}
	en = m.G10
	if e == en {
		goto M
	}
	eo = m.G5
	if e != eo {
		goto aJ
	}
M:
	ep = m.G9
	bx = base.B2i32(e == ep)
aK:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if bx != 0 {
		goto aL
	}
	if 1073741823 < C {
		goto N
	}
	by = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	eq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[20])))
	bz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bz {
		q = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[20])))
	q = es
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	H = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if H != 0 {
		goto aM
	}
	bE = 0
	dl = bE
	dm = bE
	goto aH
aJ:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aK
	}
	do = e
	dp = 0
	dq = g
	dr = bv
	goto aI
aL:
	if 1073741823 < C {
		q = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	if C == 1073741823 {
		q = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = e
	goto c
aM:
	bF = 0
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[22])))
	ex = m.Env.PyDict_SetItem(m, c, ew, H)
	a = m.M
	if ex < bF {
		aw = H
		ax = bF
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	D = 0
	d = m.Env.PyList_New(m, D)
	a = m.M
	if d == 0 {
		aH = 0
		u = aH
		v = aH
		w = D
		x = aH
		y = 669
		goto b
	}
	bI = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[23])))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[24])))
	ez = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aI, ez)
	a = m.M
	if T == 0 {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		h = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ + 1
	h = T
R:
	bM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[23])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[25])))
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aJ, eE)
	a = m.M
	if U == 0 {
		goto aO
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		j = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	j = U
S:
	bQ = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[23])))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[26])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aK, eJ)
	a = m.M
	if V == 0 {
		goto aP
	}
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		r = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
	r = V
T:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+56))
	if bW == 0 {
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto U
	}
	eN = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, j, r)
	a = m.M
	E = eN
V:
	if E != 0 {
		goto aQ
	}
	N = j
	O = h
	P = d
	Q = D
	R = 0
	S = r
	a6 = 669
	goto J
v:
	dk = 0
	u = dk
	v = d
	w = a5
	x = dk
	y = 669
	goto b
aN:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aR
	}
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bK, eB)
	a = m.M
	if eC == 0 {
		a5 = D
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bL = Fn871(m, aI)
	a = m.M
	if bL == 0 {
		a5 = D
		goto v
	}
	h = bL
	goto R
W:
	u = h
	v = d
	w = D
	x = 0
	y = 669
	goto b
aO:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aS
	}
	eF = m.G16
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bO, eG)
	a = m.M
	if eH == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bP = Fn871(m, aJ)
	a = m.M
	if bP == 0 {
		goto W
	}
	j = bP
	goto S
X:
	dj = 0
	N = j
	O = h
	P = d
	Q = D
	R = dj
	S = dj
	a6 = 669
	goto J
aP:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aT
	}
	eK = m.G16
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bS, eL)
	a = m.M
	if eM == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bT = Fn871(m, aK)
	a = m.M
	if bT == 0 {
		goto X
	}
	r = bT
	goto T
U:
	if bV == 0 {
		goto aU
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if eO != 0 {
		eP = Fn872(m, j, r)
		a = m.M
		E = eP
		goto V
	}
aU:
	eQ = Fn873(m, j, r)
	a = m.M
	E = eQ
	goto V
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto Z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eS = m.G21
	if eR == eS {
		goto aV
	}
	I = 0
	W = h
	b6 = b + 68
	b7 = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	i = Fn878(m, W, b6, b7)
	a = m.M
	if I == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	am = 0
	if i == am {
		a5 = am
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eT = m.G32
	if ce == eT {
		goto aX
	}
	eU = m.G31
	if ce != eU {
		goto aY
	}
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if cf <= 1073741823 {
		goto aZ
	}
	f = i
	ar = 0
	X = 0
x:
	k = 0
	F = ar
a0:
	if X != 0 {
		goto a1
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eY = m.G32
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eX != eY {
		goto a2
	}
	if ck <= F {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eZ+F<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cl < 1073741824 {
		aQ = aO
		cn = cl
		goto ac
	}
	aR = aO
ad:
	G = aR
	da = F + 1
a3:
	if k == 0 {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	fs = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[27])))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if de == 0 {
		goto a4
	}
	fu = m.T0[de].(func(*base.Module, int32, int32) int32)(m, G, dd)
	a = m.M
	A = fu
a5:
	if A != 0 {
		goto a6
	}
	ac = G
	ad = 0
ae:
	a1 = 0
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		a2 = f
		a3 = a1
		a4 = ad
		goto z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		a2 = f
		a3 = a1
		a4 = ad
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	u = f
	v = d
	w = a1
	x = ad
	y = 669
	goto b
aV:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
a7:
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b3 + 1
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	I = aM
	W = aL
	b6 = b + 64
	b7 = 3
	goto aW
z:
	u = a2
	v = d
	w = a3
	x = a4
	y = 669
	goto b
ag:
	if 1073741823 < aN {
		f = ao
		ar = ap
		X = aq
		goto x
	}
	cj = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		f = ao
		ar = ap
		X = aq
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ao
	ar = ap
	X = aq
	goto x
aY:
	an = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if an != 0 {
		goto a9
	}
	u = 0
	v = d
	w = am
	x = i
	y = 669
	goto b
aZ:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	ch = 0
	aN = cg
	ao = i
	ap = ch
	aq = ch
	goto ag
a9:
	eV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eV)+112))
	if ci == 0 {
		a2 = an
		a3 = am
		a4 = i
		goto z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = eW
	ao = an
	ap = -1
	aq = ci
	goto ag
ba:
	ac = G
	ad = A
	goto ae
ah:
	l = 0
	n = 672
	o = c
	goto a
A:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fc = m.G21
	if fb == fc {
		goto bb
	}
	cG = -2147483646
	J = 0
	Z = s
	cH = b + 68
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	as = Fn878(m, Z, cH, cG)
	a = m.M
	if J == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	cM = 0
	if as != 0 {
		goto bd
	}
	l = cM
	n = 672
	o = c
	goto a
be:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bf
	}
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cA, e9)
	a = m.M
	if fa == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cB = Fn871(m, aS)
	a = m.M
	if cB == 0 {
		goto ah
	}
	s = cB
	goto A
bg:
	cz = 0
	if k != 0 {
		ac = k
		ad = cz
		goto ae
	}
	u = f
	v = d
	w = 0
	x = cz
	y = 669
	goto b
f:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if k == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cu = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[28])))
	e5 = m.Env.PyDict_SetItem(m, c, e4, d)
	a = m.M
	if e5 < cu {
		aw = d
		ax = cu
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	cx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[23])))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[29])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aS, e7)
	a = m.M
	if Y == 0 {
		goto be
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cy {
		s = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy + 1
	s = Y
	goto A
a1:
	co = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if co != 0 {
		G = co
		da = F
		goto a3
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto f
	}
	e0 = m.G23
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = Fn893(m, cp, e1)
	a = m.M
	if e2 == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cn + 1
	aR = aQ
	goto ad
a2:
	if ck <= F {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cm {
		aR = aP
		goto ad
	}
	aQ = aP
	cn = cm
	goto ac
bb:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cC {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cC + 1
bh:
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cD + 1
bi:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	cG = 3
	J = aU
	Z = aT
	cH = b + 64
	goto bc
bd:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
am:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[30])))
	ff = m.Env.PyObject_GetOptionalAttr(m, p, fe, b+64)
	a = m.M
	if ff != 0 {
		goto bj
	}
	fg = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < cP {
		goto bk
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = cP + 1
bk:
	fi = m.G5
	cS = 0
	K = fi
bl:
	if cS == 0 {
		goto g
	}
	cT = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[23])))
	aW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	fm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aW, fm)
	a = m.M
	if aa == 0 {
		goto bm
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		t = aa
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	t = aa
an:
	fq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fr = m.G21
	if fq == fr {
		goto bn
	}
	L = 0
	ab = t
	c1 = -2147483645
	c2 = b + 64 | 4
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	au = Fn878(m, ab, c2, c1)
	a = m.M
	if L == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		goto ao
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6
	if c6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	if au != 0 {
		goto bp
	}
	l = K
	n = 676
	o = c
	goto a
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bq:
	ae = K
	af = c
	ag = c
	goto I
br:
	l = z
	n = 675
	o = c
	goto a
bj:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		l = cM
		n = 674
		o = c
		goto a
	}
	cQ = m.G9
	aV = base.B2i32(z == cQ)
	if z == cQ {
		at = aV
		goto E
	}
	fj = m.G10
	if z == fj {
		at = aV
		goto E
	}
	fk = m.G5
	if z == fk {
		at = aV
		goto E
	}
	cR = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if cR < 0 {
		goto br
	}
	at = cR
E:
	cS = at
	K = z
	goto bl
bm:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto ap
	}
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cV, fo)
	a = m.M
	if fp != 0 {
		goto bs
	}
	l = K
	n = 676
	o = c
	goto a
ap:
	cW = Fn871(m, aW)
	a = m.M
	if cW != 0 {
		t = cW
		goto an
	}
	l = K
	n = 676
	o = c
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bn:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cX + 1
bt:
	cY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cY + 1
bu:
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto aq
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	L = aY
	ab = aX
	c1 = 4
	c2 = b + 64
	goto bo
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
a4:
	fv = m.Env.PyObject_GetAttr(m, G, dd)
	a = m.M
	A = fv
	goto a5
a6:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fw <= aZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	fx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fx+aZ<<2))) = A
	av = 0
F:
	if av == 0 {
		k = G
		F = da
		goto a0
	}
	goto ba
bv:
	a0 = m.Env.PyList_Append(m, d, A)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		av = a0
		goto F
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		av = a0
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	av = a0
	goto F
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, b, aR, dr, aj, aS, au, aT, av, aU, ds, dt, aw, aV, ax, aW int32
	var ak, du, dv, dw, dx, dy, aX, ay, az, aY, dz, aZ, a0, aA, O, P int32
	var dA, dB, dC, dD, a1, a2, c, d, dE, aB, dF, V, a3, a4, dG, dH int32
	var dI, a5, f, dJ, a6, dK, a7, dL, dM, g, W, dN, a8, dO, a9, dP int32
	var dQ, h, al, dR, ba, dS, bb, dT, dU, i, aC, dV, bc, dW, bd, dX int32
	var dY, r, be, dZ, bf, d0, bg, d1, d2, t, d3, d4, aD, aE, bh, bi int32
	var bj, bk, bl, v, bm, u, d5, F, bn, am, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, d6, d7 int32
	var w, bI, bJ, bK, d8, aF, d9, X, bL, bM, ea, eb, ec, bN, x, ed int32
	var bO, ee, bP, ef, eg, G, aG, bQ, bR, Q, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, eh, ei, ej, b0, b1, ek, el, y, b2, b3, b4, em, aH, en int32
	var Y, b5, b6, eo, ep, eq, b7, z, er, b8, es, b9, et, eu, H, ca int32
	var cb, R, cc, cd, ce, cf, cg, ch, ci, cj, ev, ew, ex, ck, cl, ey int32
	var ez, D, cm, cn, co, eA, aI, eB, Z, cp, cq, eC, eD, eE, cr, A int32
	var eF, cs, eG, ct, eH, eI, I, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var eJ, eK, eL, cD, cE, eM, eN, B, cF, cG, cH, eO, aJ, eP, aa, cI int32
	var cJ, eQ, eR, eS, cK, ab, an, cL, cM, C, eT, cN, eU, cO, eV, eW int32
	var J, cP, cQ, cR, cS, cT, cU, cV, cW, eX, eY, eZ, cX, cY, cZ, ac int32
	var ad, ae, K, L, E, N, c0, c1, aK, aL, aM, aN, aO, aP, aQ, ao int32
	var j, s, k, l, n, o, p, q, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, S, T, af, ag, de, df, e, dg, U, ap, dh, di int32
	var aq, dj, dk, ah, ar, e0, e1, e2, as, dl, dm, at, dn, do, dp, ai int32
	var e3 int64
	_, _ = dw, e2
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	e3 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	if l3 == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto f
	}
	if aj == 0 {
		goto s
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto t
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 21920
	du = m.G12
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ak+104287, b)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dp = m.G1
	Fn1222(m, dp+95203, 278, dp+1806)
	a = m.M
	ai = 0
h:
	m.G0 = b + 96
	return ai
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dl {
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dm
	if dm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21920
	e0 = m.G12
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+104287, b+32)
	a = m.M
	goto f
ap:
	ah = O + 2
	goto d
aq:
	ah = O + 3
	goto d
i:
	a2 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	aB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aB, dF)
	a = m.M
	if V == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a3 + 1
	f = V
u:
	dJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[36])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if a7 == 0 {
		goto as
	}
	dL = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	g = dL
at:
	W = 0
	if g != 0 {
		goto au
	}
	aK = W
	aL = f
	aM = 282
v:
	aN = aK
	aO = aL
	aP = 0
	aQ = aM
w:
	ao = 0
	j = aN
	s = aO
	k = aP
	l = ao
	n = ao
	o = aQ
	p = ao
	q = ao
b:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if l == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto o
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		S = j
		T = o
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		S = j
		T = o
		goto j
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		S = j
		T = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	S = j
	T = o
j:
	if S == 0 {
		e = T
		goto a
	}
	af = S
	ag = T
y:
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		e = ag
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	e = ag
a:
	dg = m.G1
	Fn1222(m, dg+95203, e, dg+1806)
	a = m.M
	U = 0
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		ai = U
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dj {
		ai = U
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dk
	if dk != 0 {
		ai = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ai = U
	goto h
A:
	aX = (2 - l2) & 3
	if aX == 0 {
		aA = l2
		goto av
	}
	ay = l2
	az = b + 56 + l2<<2
	aY = aX
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if dz == 0 {
		ah = ay
		goto d
	}
	aZ = ay + 1
	a0 = aY + -1
	if a0 != 0 {
		ay = aZ
		az = az + 4
		aY = a0
		goto aw
	}
	aA = aZ
av:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = aA
	P = b + 56 + aA<<2
ax:
	dA = *(*int32)(unsafe.Add(a, uint32(P)))
	if dA == 0 {
		ah = O
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if dB != 0 {
		goto ay
	}
	ah = O + 1
	goto d
am:
	dx = m.G1
	dy = Fn1434(m, l3, aS, b+64, b+56, l2, aj, dx+96072)
	a = m.M
	if dy < 0 {
		goto f
	}
	goto A
s:
	if l2 != 2 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	goto i
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	ds = m.G1
	dt = Fn1434(m, l3, aS, b+64, b+56, l2, aj, ds+96072)
	a = m.M
	if dt < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto t
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if dC == 0 {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if dD == 0 {
		goto aq
	}
	a1 = O + 4
	if a1 != 2 {
		O = a1
		P = P + 16
		goto ax
	}
	goto i
ar:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto B
	}
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a4, dH)
	a = m.M
	if dI != 0 {
		goto aD
	}
	e = 280
	goto a
B:
	a5 = Fn1225(m, aB)
	a = m.M
	if a5 != 0 {
		f = a5
		goto u
	}
	e = 280
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
as:
	dM = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	g = dM
	goto at
au:
	dN = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[37])))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if a9 == 0 {
		goto aE
	}
	dP = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, d, a8)
	a = m.M
	h = dP
aF:
	if h != 0 {
		goto aG
	}
	al = 0
	j = W
	s = f
	k = al
	l = g
	n = al
	o = 283
	p = al
	q = al
	goto b
aE:
	dQ = m.Env.PyObject_GetAttr(m, d, a8)
	a = m.M
	h = dQ
	goto aF
aG:
	dR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[38])))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bb == 0 {
		goto aH
	}
	dT = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	i = dT
aI:
	if i != 0 {
		goto aJ
	}
	aC = 0
	j = W
	s = f
	k = aC
	l = g
	n = h
	o = 284
	p = aC
	q = aC
	goto b
aH:
	dU = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	i = dU
	goto aI
aJ:
	dV = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[39])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bd == 0 {
		goto aK
	}
	dX = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	r = dX
aL:
	if r != 0 {
		goto aM
	}
	be = 0
	j = W
	s = f
	k = be
	l = g
	n = h
	o = 285
	p = be
	q = i
	goto b
aK:
	dY = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	r = dY
	goto aL
aM:
	dZ = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bg == 0 {
		goto aN
	}
	d1 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	t = d1
aO:
	if t != 0 {
		goto aP
	}
	j = W
	s = f
	k = 0
	l = g
	n = h
	o = 286
	p = r
	q = i
	goto b
aN:
	d2 = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	t = d2
	goto aO
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G21
	if d3 == d4 {
		goto aQ
	}
	bl = b + 64 | 4
	v = f
	bm = -2147483647
	u = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[41])))
	if F == 0 {
		goto aS
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
aT:
	am = m.Env.PyObject_Vectorcall(m, v, bl, bm, F)
	a = m.M
	if u == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if am != 0 {
		goto aU
	}
	e = 280
	goto a
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
aV:
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bi {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bi + 1
aW:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bl = b + 64
	v = aD
	bm = 2
	u = aE
	goto aR
c:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c0 {
		goto K
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if L == 0 {
		S = K
		T = N
		goto j
	}
	aK = K
	aL = L
	aM = N
	goto v
e:
	K = 0
	L = ac
	E = ad
	N = ae
	goto c
L:
	ac = 0
	ad = w
	ae = 289
	goto e
M:
	aK = 0
	aL = y
	aM = 291
	goto v
N:
	ac = 0
	ad = D
	ae = 293
	goto e
r:
	eT = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[42])))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cO == 0 {
		goto aX
	}
	eV = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, C, cN)
	a = m.M
	J = eV
aY:
	if J != 0 {
		goto aZ
	}
	K = B
	L = 0
	E = C
	N = 295
	goto c
aS:
	ab = 0
	an = 280
	if u == ab {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		j = ab
		s = v
		k = t
		l = g
		n = h
		o = an
		p = r
		q = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = ab
	s = v
	k = t
	l = g
	n = h
	o = an
	p = r
	q = i
	goto b
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
a0:
	bH = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if w == 0 {
		e = 289
		goto a
	}
	bK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[45])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aF, d9)
	a = m.M
	if X == 0 {
		goto a1
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		x = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	x = X
Q:
	ed = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[42])))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bP == 0 {
		goto a2
	}
	ef = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, x, bO)
	a = m.M
	G = ef
a3:
	aG = 289
	if G == 0 {
		ac = x
		ad = w
		ae = aG
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	Q = m.Env.PyNumber_Negative(m, G)
	a = m.M
	if Q != 0 {
		goto a4
	}
	K = G
	L = 0
	E = w
	N = aG
	goto c
a1:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto a5
	}
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bM, eb)
	a = m.M
	if ec == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bN = Fn1225(m, aF)
	a = m.M
	if bN == 0 {
		goto L
	}
	x = bN
	goto Q
a2:
	eg = m.Env.PyObject_GetAttr(m, x, bO)
	a = m.M
	G = eg
	goto a3
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bU = 0
	bV = Fn1454(m, w, Q)
	a = m.M
	if bV < bU {
		K = bU
		L = Q
		E = w
		N = aG
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if bV == 0 {
		goto a6
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[43])))
	ej = m.Env.PyObject_DelItem(m, c, ei)
	a = m.M
	if !(0 <= ej) {
		e = 290
		goto a
	}
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a7:
	b1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if y == 0 {
		e = 291
		goto a
	}
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[45])))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, em, aH, en)
	a = m.M
	if Y == 0 {
		goto a8
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		z = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
	z = Y
W:
	er = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[42])))
	es = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b9 == 0 {
		goto a9
	}
	et = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, z, b8)
	a = m.M
	H = et
ba:
	if H != 0 {
		goto bb
	}
	ac = y
	ad = z
	ae = 291
	goto e
a8:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bc
	}
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b7 = Fn1225(m, aH)
	a = m.M
	if b7 == 0 {
		goto M
	}
	z = b7
	goto W
a9:
	eu = m.Env.PyObject_GetAttr(m, z, b8)
	a = m.M
	H = eu
	goto ba
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	R = m.Env.PyNumber_Negative(m, H)
	a = m.M
	if R == 0 {
		aN = H
		aO = y
		aP = 0
		aQ = 291
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	ce = 0
	cf = Fn1454(m, y, R)
	a = m.M
	if !(ce <= cf) {
		K = ce
		L = y
		E = R
		N = 291
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if cf == 0 {
		goto bd
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[46])))
	ex = m.Env.PyObject_DelItem(m, c, ew)
	a = m.M
	if !(0 <= ex) {
		e = 292
		goto a
	}
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck + 1
be:
	cl = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if D == 0 {
		e = 293
		goto a
	}
	co = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34])))
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[45])))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aI, eB)
	a = m.M
	if Z == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		A = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp + 1
	A = Z
ac:
	eF = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[42])))
	eG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if ct == 0 {
		goto bg
	}
	eH = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, A, cs)
	a = m.M
	I = eH
bh:
	cu = 293
	if I == 0 {
		ac = A
		ad = D
		ae = cu
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	cx = 0
	cy = Fn1454(m, D, I)
	a = m.M
	if cy < cx {
		K = I
		L = cx
		E = D
		N = cu
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if cy == 0 {
		goto ag
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[47])))
	eL = m.Env.PyObject_DelItem(m, c, eK)
	a = m.M
	if 0 <= eL {
		goto ag
	}
	e = 294
	goto a
bf:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bi
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cq, eD)
	a = m.M
	if eE == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cr = Fn1225(m, aI)
	a = m.M
	if cr == 0 {
		goto N
	}
	A = cr
	goto ac
bg:
	eI = m.Env.PyObject_GetAttr(m, A, cs)
	a = m.M
	I = eI
	goto bh
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bj:
	cE = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto ah
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if B == 0 {
		e = 295
		goto a
	}
	cH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[34])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[45])))
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aJ, eP)
	a = m.M
	if aa == 0 {
		goto bk
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		C = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI + 1
	C = aa
	goto r
bk:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ai
	}
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cJ, eR)
	a = m.M
	if eS != 0 {
		goto bl
	}
	af = B
	ag = 295
	goto y
ai:
	cK = Fn1225(m, aJ)
	a = m.M
	if cK != 0 {
		C = cK
		goto r
	}
	af = B
	ag = 295
	goto y
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aX:
	eW = m.Env.PyObject_GetAttr(m, C, cN)
	a = m.M
	J = eW
	goto aY
aZ:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cR = 0
	cS = Fn1454(m, B, J)
	a = m.M
	if !(cR <= cS) {
		aN = B
		aO = J
		aP = cR
		aQ = 295
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if cS == 0 {
		goto bm
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[48])))
	eZ = m.Env.PyObject_DelItem(m, c, eY)
	a = m.M
	if !(0 <= eZ) {
		e = 296
		goto a
	}
bm:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		U = cX
		goto z
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	U = cZ
	goto z
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c9, b, da, aq, ar, aQ, db, dc, s, Y, dd, de, df, Z, aR int32
	var h, as, dg, aS, dh, aT, di, aa, dj, dk, dl, aU, aV, dm, o, dn int32
	var aW, aX, t, do, aY, aZ, a0, g, dp, a1, a2, u, a3, a4, a5, ab int32
	var dq, v, a6, dr, ac, at, a7, a8, a9, ba, K, z, bb, bc, bd, L int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, N, ds, au, w, dt, bn, av int32
	var bo, aw, bp, du, ad, j, k, dv, bq, dw, br, dx, dy, l, dz, x int32
	var dA, dB, bs, dC, O, ax, dD, bt, ay, bu, bv, bw, bx, P, by, az int32
	var aA, aB, dE, dF, aC, bz, dG, dH, dI, ae, dJ, dK, bA, bB, dL, dM int32
	var dN, dO, Q, bC, bD, dP, dQ, A, bE, af, B, dR, dS, dT, bF, dU int32
	var dV, ag, bG, bH, bI, bJ, dW, dX, c, bK, bL, e, R, dY, bM, dZ int32
	var d0, d1, aD, d2, d3, d4, bN, d5, d6, d7, d8, bO, d9, S, aE, ea int32
	var bP, aF, bQ, bR, bS, bT, T, eb, bU, aG, aH, aI, ec, ed, aJ, bV int32
	var ee, aK, ef, eg, eh, bW, ei, ej, ek, el, em, en, bX, eo, ep, eq int32
	var bY, er, es, bZ, et, eu, ev, ew, ex, ey, b0, ez, eA, eB, eC, eD int32
	var eE, eF, b1, C, b2, b3, d, ah, b4, b5, ai, b6, b7, b8, D, E int32
	var F, G, eG, b9, eH, eI, eJ, ca, eK, eL, eM, eN, n, cb, cc, cd int32
	var ce, eO, eP, eQ, eR, eS, aL, cf, cg, eT, aM, ch, aj, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, ak, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, eU, U, eV, cE, cF, eW, eX, r, cG, f, cH, cI int32
	var V, cJ, cK, cL, al, aN, aO, cM, cN, cO, cP, cQ, cR, eY, cS, eZ int32
	var cT, e0, e1, e2, cU, e3, e4, e5, e6, H, cV, cW, cX, cY, i, am int32
	var cZ, c0, y, an, c1, c2, ao, c3, c4, c5, q, p, ap, c6, c7, c8 int32
	var W, X int32
	var e7 int64
	var e8, e9, I, J float64
	_, _ = df, dl
	aP = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	da = m.G1
	e7 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	if l3 == aP {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 43279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 104833
	dj = m.G12
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+104287, b)
	a = m.M
e:
	c8 = m.G1
	Fn3370(m, c8+43267, 126, c8+2398)
	a = m.M
	W = 0
	X = b
j:
	m.G0 = X + 80
	return W
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		y = b
		goto f
	}
	dn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	t = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if t == 0 {
		goto ap
	}
	do = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(do)+136))
	if aY != 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		g = t
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
	g = t
J:
	dp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[51])))
	u = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if u == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = u
	a6 = a3
au:
	dr = m.G21
	if a6 == dr {
		goto av
	}
	K = v
	z = 0
	bb = b + 60
	bc = -2147483648
aw:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	L = Fn3384(m, K, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if z == bd {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if L == bi {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(N)+92))
	au = ds
ax:
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	if w == 0 {
		goto ay
	}
	dt = m.G5
	if w != dt {
		goto az
	}
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bn != 0 {
		au = bn
		goto ax
	}
	av = 0
	ad = av
	j = av
	k = av
aA:
	dv = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[52])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if br == 0 {
		goto aB
	}
	dx = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	l = dx
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l == 0 {
		d = b
		goto g
	}
	dz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[53])))
	dA = m.G5
	if x == dA {
		goto N
	}
	dB = m.G10
	if x == l {
		af = dB
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dC = m.G28
	if bs != dC {
		goto aD
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if O != ax {
		goto aE
	}
	P = int32(uint32(O) >> 3)
aF:
	if P == 0 {
		goto n
	}
	if P == 1 {
		goto aG
	}
	by = P<<2 + 8
	az = P
	aA = x + by
	aB = l + by
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dE - dF
	if uint32(az) < 2 {
		Q = aC
		goto P
	}
	bz = -4
	if aC == 0 {
		az = az + -1
		aA = aA + bz
		aB = aB + bz
		goto aH
	}
	Q = aC
P:
	if Q == 0 {
		goto n
	}
	if O&2 != 0 {
		goto aI
	}
	bC = Q
aJ:
	bD = bC
aK:
	dP = m.G9
	if bD < 0 {
		A = dP
		goto Q
	}
n:
	dQ = m.G10
	A = dQ
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		af = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bE + 1
	af = A
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	B = af
aL:
	dR = m.G9
	if B == dR {
		goto R
	}
	dS = m.G10
	if B == dS {
		goto R
	}
	dT = m.G5
	if B != dT {
		goto aM
	}
R:
	bF = m.G9
	if B == bF {
		ag = bF
		goto S
	}
	V = l
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	cL = *(*int32)(unsafe.Add(a, uint32(N)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ad
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	if al == aN {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	eY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[54])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(eZ)+64))
	if cT != 0 {
		goto aN
	}
	e0 = m.Env.PyObject_Call(m, g, cS, int32(0))
	a = m.M
	H = e0
V:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	if H == 0 {
		i = b
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cX {
		q = aO
		p = b
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cY
	if cY != 0 {
		q = aO
		p = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = aO
	p = b
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if ap == 0 {
		W = q
		X = p
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		W = q
		X = p
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		W = q
		X = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = q
	X = p
	goto j
aO:
	dm = m.Env.PyObject_GetAttr(m, h, aS)
	a = m.M
	o = dm
	goto I
aP:
	if s == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
r:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	dg = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[55])))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if aT == as {
		goto aO
	}
	di = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, h, aS)
	a = m.M
	o = di
	goto I
G:
	if l2 != 1 {
		goto ao
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	h = Z
	goto r
H:
	db = m.G1
	dc = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, aq, db+43279)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dc < 0 {
		goto aP
	}
	if l2 != 0 {
		h = s
		goto r
	}
	if s != 0 {
		h = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 43279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 104833
	dd = m.G12
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, Y+104287, b+32)
	a = m.M
	goto e
an:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto H
f:
	an = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if an == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if ao == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	c5 = m.G1
	Fn3370(m, c5+43267, 134, c5+2398)
	a = m.M
	q = 0
	p = y
	goto h
b:
	am = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if am == 0 {
		y = i
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		y = i
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = i
	goto f
X:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	V = e
	goto T
a:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	goto X
i:
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + 1
	f = r
	goto a
Z:
	eX = m.G10
	r = eX
	goto i
aa:
	eW = m.G9
	if cF < 1 {
		r = eW
		goto i
	}
	goto Z
u:
	eV = m.G9
	if U == 0 {
		r = eV
		goto i
	}
	if S&2 != 0 {
		goto aS
	}
	cE = U
aT:
	cF = cE
	goto aa
d:
	eU = m.G10
	f = eU
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ah == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ai == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	b8 = m.G1
	Fn3370(m, b8+43267, 135, b8+2398)
	a = m.M
	Fn3371(m, N, d+72, d+76, d+68)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = F
	G = m.Env.PyTuple_FromArray(m, d+56, int32(3))
	a = m.M
	if G == 0 {
		goto x
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+64))
	if b9 != 0 {
		goto aU
	}
	eH = m.Env.PyObject_Call(m, g, G, int32(0))
	a = m.M
	n = eH
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto ac
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if n == 0 {
		goto x
	}
	eO = m.G9
	if n == eO {
		goto ae
	}
	eP = m.G10
	if n == eP {
		goto ae
	}
	eQ = m.G5
	if n != eQ {
		goto aV
	}
ae:
	eR = m.G9
	aL = base.B2i32(n == eR)
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto af
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	if aL < 0 {
		goto x
	}
	if aL != 0 {
		goto aX
	}
	eT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, eT, D, E, F)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aM
x:
	ch = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ad
	if aj == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		i = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		i = d
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = d
	goto b
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		d = b
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		d = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = b
	goto g
aG:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = dN - dO
	goto P
ap:
	dL = m.G4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetObject(m, dM, aX)
	a = m.M
	i = b
	goto b
aq:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, t, o, aW)
	a = m.M
	if a0 == 0 {
		i = b
		goto b
	}
	g = a0
	goto J
m:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		i = b
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		i = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = b
	goto b
ar:
	dJ = m.G4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetObject(m, dK, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
as:
	ab = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, u, o, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	if ab == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = ab
	a6 = dq
	goto au
av:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto ag
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	K = ac
	z = at
	bb = b + 56
	bc = 1
	goto aw
az:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bo + 1
a0:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
a1:
	du = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ad = w
	j = aw
	k = du
	goto aA
aB:
	dy = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	l = dy
	goto aC
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		C = l
		goto k
	}
	B = ae
	goto aL
N:
	dI = m.Env.PyObject_RichCompare(m, x, l, int32(0))
	a = m.M
	ae = dI
	goto ah
aD:
	dG = m.G29
	if bs != dG {
		goto N
	}
	dH = Fn3438(m, x, l)
	a = m.M
	ae = dH
	goto ah
aE:
	dD = m.G9
	bt = 3
	ay = O & bt
	bu = ax & bt
	if uint32(bu) < uint32(ay) {
		A = dD
		goto Q
	}
	if uint32(ay) < uint32(bu) {
		goto n
	}
	bv = 3
	bw = int32(uint32(O) >> (uint(bv) % 32))
	bx = (bw - int32(uint32(ax)>>(uint(bv)%32))) * (1 - ay)
	if bx != 0 {
		bD = bx
		goto aK
	}
	P = bw
	goto aF
aI:
	bC = 0 - Q
	goto aJ
c:
	b1 = m.Env.PyObject_RichCompare(m, e, c, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	if b1 != 0 {
		goto X
	}
	C = e
	goto k
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = eE - eF
	goto u
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = eD
	goto T
S:
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
a4:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto aj
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto a5
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G29
	if R != dY {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = m.G29
	if bM != dZ {
		goto a7
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.G9
	if base.F64_le(e9, e8) == 0 {
		goto d
	}
	f = d0
	goto a
aM:
	dU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dU == 0 {
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = dV
	goto S
a5:
	if e == 0 {
		d = b
		goto g
	}
	C = e
	goto k
a6:
	d7 = m.G28
	if R != d7 {
		goto a8
	}
	d8 = m.G9
	if e == c {
		f = d8
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G28
	if bO != d9 {
		goto a9
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != aE {
		goto ba
	}
	T = int32(uint32(S) >> 3)
bb:
	eb = m.G9
	if T == 0 {
		r = eb
		goto i
	}
	if T == 1 {
		goto a2
	}
	bU = T<<2 + 8
	aG = e + bU
	aH = T
	aI = c + bU
bc:
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ec - ed
	if uint32(aH) < 2 {
		U = aJ
		goto u
	}
	bV = -4
	if aJ == 0 {
		aG = aG + bV
		aH = aH + -1
		aI = aI + bV
		goto bc
	}
	U = aJ
	goto u
a7:
	d1 = m.G28
	if bM != d1 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aD) {
		goto bd
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = m.G9
	if base.F64_le(I, base.F64_convert_i32_s(d2*(1-aD&3))) == 0 {
		goto d
	}
	f = d3
	goto a
bd:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto be
	}
	d4 = m.G9
	if base.F64_le(I, float64(0)) == 0 {
		goto d
	}
	f = d4
	goto a
be:
	bN = aD & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto bf
	}
	if 1 < uint32(bN) {
		goto d
	}
	d5 = m.G9
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto c
	}
	f = d5
	goto a
bf:
	d6 = m.G9
	if bN == 0 {
		f = d6
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto c
a8:
	ek = m.G27
	if R != ek {
		goto bg
	}
	el = m.G9
	if e == c {
		f = el
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G27
	if em != en {
		goto c
	}
	bX = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if bX != -1 {
		goto ak
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	C = e
	goto k
a9:
	ee = m.G29
	if bO != ee {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eg = m.G9
	if base.F64_ge(J, base.F64_convert_i32_s(ef*(1-aK&3))) != 0 {
		f = eg
		goto a
	}
	goto d
ba:
	ea = m.G9
	bP = 3
	aF = S & bP
	bQ = aE & bP
	if uint32(bQ) < uint32(aF) {
		r = ea
		goto i
	}
	if uint32(aF) < uint32(bQ) {
		goto Z
	}
	bR = 3
	bS = int32(uint32(S) >> (uint(bR) % 32))
	bT = (bS - int32(uint32(aE)>>(uint(bR)%32))) * (1 - aF)
	if bT != 0 {
		cF = bT
		goto aa
	}
	T = bS
	goto bb
bh:
	if uint64(base.I64_reinterpret_f64(J)<<1) < 18437736874454810624 {
		goto bi
	}
	eh = m.G9
	if base.F64_ge(J, float64(0)) == 0 {
		goto d
	}
	f = eh
	goto a
bi:
	bW = aK & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto bj
	}
	ei = m.G9
	if 1 < uint32(bW) {
		f = ei
		goto a
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto c
bj:
	if bW == 0 {
		goto d
	}
	ej = m.G9
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	f = ej
	goto a
bg:
	er = m.G35
	if R != er {
		goto bk
	}
	es = m.G9
	if e == c {
		f = es
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G35
	if bZ != et {
		goto bl
	}
	eu = Fn3439(m, e, c)
	a = m.M
	f = eu
	goto a
ak:
	ep = m.G10
	eq = m.G9
	if bX < 1 {
		goto bm
	}
	bY = ep
bn:
	f = bY
	goto a
bm:
	bY = eq
	goto bn
bk:
	ex = m.G36
	if R != ex {
		goto c
	}
	ey = m.G9
	if e == c {
		f = ey
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G36
	if b0 != ez {
		goto bo
	}
	eA = Fn3441(m, e, c)
	a = m.M
	f = eA
	goto a
bl:
	ev = m.G36
	if bZ != ev {
		goto c
	}
	ew = Fn3440(m, e, c)
	a = m.M
	f = ew
	goto a
bo:
	eB = m.G35
	if b0 != eB {
		goto c
	}
	eC = Fn3442(m, e, c)
	a = m.M
	f = eC
	goto a
aX:
	if D == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad
	if ak == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	cB = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < cC {
		q = cB
		p = d
		goto h
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC + 1
	q = cD
	p = d
	goto h
aU:
	eI = m.G1
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+11065)
	a = m.M
	if eJ != 0 {
		goto al
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, g, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		n = ca
		goto ab
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK != 0 {
		goto al
	}
	eL = m.G1
	eM = m.G19
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+43629)
	a = m.M
al:
	n = 0
	goto ab
aV:
	eS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aL = eS
	goto aW
aS:
	cE = 0 - U
	goto aT
aN:
	e1 = m.G1
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+11065)
	a = m.M
	if e2 != 0 {
		goto am
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, g, cS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		H = cU
		goto V
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		goto am
	}
	e4 = m.G1
	e5 = m.G19
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+43629)
	a = m.M
am:
	H = 0
	goto V
}
func Fn3973(m *base.Module, l0 int32) int32 {
	a := m.M
	var cY, d, cZ, aH, c0, c1, c2, aI, aJ, P, ae, aK, aL, aM, aN, aO int32
	var aP, af, c3, c4, c5, c6, ag, aQ, ah, aR, c7, aS, ai, c8, aT, c9 int32
	var aU, aV, aW, aX, aY, aZ, a0, aj, h, E, a1, a2, ak, da, db, w int32
	var Q, q, dc, dd, a3, a4, de, a5, a6, al, F, df, dg, am, R, an int32
	var ao, S, T, ap, U, aq, ar, dh, di, a7, a8, V, dj, W, a9, ba int32
	var dk, bb, bc, X, dl, G, bd, dm, be, dn, bf, do, bg, dp, bh, bi int32
	var bj, as, at, dq, dr, ds, bk, Y, dt, bl, du, bm, dv, bn, H, bo int32
	var bp, bq, br, dw, dx, bs, dy, dz, dA, dB, au, dC, dD, dE, dF, av int32
	var dG, dH, bt, dI, dJ, j, aw, dK, bu, bv, dL, dM, x, dN, dO, dP int32
	var dQ, y, z, bw, bx, dR, dS, dT, by, bz, Z, dU, dV, A, bA, dW int32
	var dX, dY, bB, bC, bD, dZ, d0, r, bE, d1, bF, B, d2, d3, d4, bG int32
	var bH, bI, bJ, bK, d5, d6, s, bL, d7, bM, C, d8, d9, ea, bN, bO int32
	var bP, bQ, bR, eb, ec, I, D, bS, bT, ax, bU, ed, ee, ef, bV, bW int32
	var eg, eh, k, ei, bX, ej, bY, ek, el, t, bZ, b0, b1, em, en, eo int32
	var b2, b3, ep, eq, l, er, b4, es, b5, et, eu, u, b6, b7, b8, b9 int32
	var ev, ew, ex, ca, cb, J, ey, ez, eA, eB, v, eC, cc, cd, eD, eE int32
	var eF, ce, cf, ay, eG, eH, eI, eJ, K, eK, eL, eM, eN, n, eO, eP int32
	var az, cg, ch, ci, eQ, eR, eS, cj, ck, L, eT, eU, eV, eW, o, eX int32
	var eY, aA, cl, cm, cn, eZ, e0, e1, co, cp, N, e2, e3, e4, e5, p int32
	var e6, e7, aB, cq, cr, cs, e8, e9, fa, ct, cu, i, cv, aa, cw, fb int32
	var fc, fd, cx, cy, fe, ff, fg, cz, cA, fh, fi, fj, cB, cC, fk, fl int32
	var fm, cD, cE, ab, ac, cF, cG, O, e, g, f, cH, cI, cJ, cK, cL int32
	var aC, cM, cN, fn, fo, fp, aD, aE, cO, cP, cQ, cR, cS, b, c, fq int32
	var cT, fr, fs, aF, cU, ad, ft, cV, cW, fu, fv, fw, fx, fy, fz, cX int32
	var aG int32
	var fA, fB int64
	_, _, _, _, _ = c7, eC, eO, eX, e6
	cY = m.G0
	d = cY - 256
	m.G0 = d
	cZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[57])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
g:
	m.G0 = d + 256
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[58]))) = P
	ae = 0
	if P != 0 {
		goto H
	}
	b = ae
	c = 1
a:
	fq = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[57])))
	if cT == 0 {
		goto I
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[58])))
	if b^1|base.B2i32(fs == 0) != 0 {
		ad = cT
		goto J
	}
	aF = m.G1
	Fn3983(m, aF+14100, c, aF+1057)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57])))
	if cU == 0 {
		goto c
	}
	ad = cU
J:
	ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[57]))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[57])))
	if fz != 0 {
		goto K
	}
	cX = -1
L:
	aG = cX
	goto g
F:
	c0 = m.G1
	c1 = m.G6
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetString(m, c2, c0+99432)
	a = m.M
	aG = -1
	goto g
H:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aK + 1
M:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59]))) = aM
	if aM == 0 {
		b = ae
		c = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60]))) = aO
	if aO == 0 {
		b = ae
		c = 1
		goto a
	}
	aP = 0
	af = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57])))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	c5 = m.Env.PyObject_SetAttrString(m, c3, af+84169, c4)
	a = m.M
	if !(aP <= c5) {
		b = aP
		c = 1
		goto a
	}
	c6 = m.G7
	ag = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ag&-65536 == 51314688 {
		goto N
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ag) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ag)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah + 14105
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah + 46433
	aR = d + 48
	c7 = m.Env.PyOS_snprintf(m, aR, int32(200), ah+68343, d+aQ)
	a = m.M
	aS = 1
	ai = 0
	c8 = m.Env.PyErr_WarnEx(m, ai, aR, aS)
	a = m.M
	if c8 < ai {
		b = ai
		c = aS
		goto a
	}
N:
	aT = 0
	c9 = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61]))) = aU
	if aU == 0 {
		b = aT
		c = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+104833, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62]))) = aX
	if aX == 0 {
		b = aV
		c = 1
		goto a
	}
	aY = 0
	aZ = m.G1
	a0 = m.Env.PyUnicode_FromStringAndSize(m, aZ+104833, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[63]))) = a0
	if a0 == 0 {
		b = aY
		c = 1
		goto a
	}
	aj = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aj, int32(1402))
	a = m.M
	if h == aj {
		b = aj
		c = 1
		goto a
	}
	E = h + 16
	a1 = 0
	a2 = a1
	ak = a1
O:
	da = m.G1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+353744+ak))))
	w = a2
	Q = db | 65280
	q = ak + 1
P:
	if Q&1 == 0 {
		goto Q
	}
	dc = m.G1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+353744+q))))
	*(*uint8)(unsafe.Add(a, uint32(E+w))) = uint8(dd)
	a3 = 1
	S = w + a3
	T = q + a3
R:
	if 1402 <= uint32(S) {
		goto S
	}
	if Q&512 == 0 {
		a2 = S
		ak = T
		goto O
	}
	w = S
	Q = int32(uint32(Q) >> 1)
	q = T
	goto P
S:
	if T != 938 {
		goto T
	}
	ap = 0
	U = ap
	aq = ap
	ar = ap
U:
	dh = m.G1
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh+353536+U))))
	a7 = di & 511
	a8 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, E+aq, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	if V == a8 {
		W = V
		goto h
	}
	if uint32(ar) < 10 {
		W = V
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	W = dj
h:
	if W != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cS = 1
W:
	b = 0
	c = cS
	goto a
Q:
	a4 = q + 2
	de = m.G1
	a5 = de + 353744 + q
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	al = a6 & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	if a6 <= -1 {
		goto X
	}
	am = a4
	R = F
	an = al
j:
	ao = R + 3
	if ao == 0 {
		goto Y
	}
	base.MemoryCopy(m, E+w, E+(w-(an+R))+-3, ao)
Y:
	S = ao + w
	T = am
	goto R
X:
	if !(base.I32_extend8_s(F) < 0) {
		am = a4
		R = F & 31
		an = F<<2&384 + al
		goto j
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+353744+q+2))))
	am = q + 3
	R = dg
	an = F<<7&16256 + al
	goto j
k:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = cQ
	c = cR
	goto a
T:
	fn = m.G1
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+67512)
	a = m.M
	aD = 1
	aE = 0
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		b = aE
		c = aD
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		b = aE
		c = aD
		goto a
	}
	cQ = aE
	cR = aD
	goto k
Z:
	X = 1
	dl = m.G1
	G = E + bb
	bd = m.Env.PyBytes_FromStringAndSize(m, G, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[64]))) = bd
	if bd == 0 {
		goto e
	}
	dm = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, G+1, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[65]))) = be
	if be == 0 {
		goto e
	}
	dn = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, G+33, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[66]))) = bf
	if bf == 0 {
		goto e
	}
	do = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, G+52, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[67]))) = bg
	if bg == 0 {
		goto e
	}
	dp = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, G+84, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[68]))) = bh
	if bh == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = 104
aa:
	at = 1
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+910068+as)))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		cS = at
		goto W
	}
	bk = as + 4
	if bk != 328 {
		as = bk
		goto aa
	}
	Y = 0
	dt = m.G1
	bl = m.Env.PyLong_FromLong(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[69]))) = bl
	if bl == Y {
		b = Y
		c = at
		goto a
	}
	du = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[70]))) = bm
	if bm == 0 {
		b = Y
		c = at
		goto a
	}
	dv = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	bn = 1
	H = m.Env.PyTuple_Pack(m, bn, d)
	a = m.M
	if H == 0 {
		goto ab
	}
	bo = m.G1
	bp = Fn3974(m, 0, bo+735056, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[71]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		bs = bp
		goto ac
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[71])))
	bs = dx
ac:
	if bs != 0 {
		goto m
	}
ab:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto m
	}
	b = bn
	c = 1
	goto a
V:
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(dk+910068+U+104))) = W
	bb = aq + a7
	bc = ar + 1
	if bc != 51 {
		U = U + 4
		aq = bb
		ar = bc
		goto U
	}
	goto Z
e:
	aC = 0
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		b = aC
		c = X
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN == 0 {
		cQ = aC
		cR = X
		goto k
	}
	b = aC
	c = X
	goto a
m:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		goto d
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[72])))
	if dB == 0 {
		goto ae
	}
	au = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	dD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	dF = m.Env.PyObject_SetAttr(m, dC, dD, dE)
	a = m.M
	if dF < 0 {
		goto d
	}
ae:
	av = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if av == 0 {
		goto d
	}
	dG = m.G1
	dH = m.Env.PyDict_GetItemString(m, av, dG+14105)
	a = m.M
	if dH != 0 {
		goto af
	}
	bt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[57])))
	dJ = m.Env.PyDict_SetItemString(m, av, bt+14105, dI)
	a = m.M
	if dJ < 0 {
		goto d
	}
af:
	j = m.G1
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = j + 910372
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = j + 910320
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = j + 910312
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, d+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = bv
	if bv != 0 {
		goto ag
	}
	b = bu
	c = 1
	goto a
d:
	cL = 1
	b = cL
	c = cL
	goto a
ag:
	dL = Fn3975(m)
	a = m.M
	if dL < 0 {
		goto d
	}
	dM = Fn3976(m)
	a = m.M
	if dM < 0 {
		goto d
	}
	x = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dN
	fA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = fA
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dP
	fB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = fB
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dQ
	y = 1
	z = Fn3977(m, d+48, 8)
	a = m.M
	if z == 0 {
		b = y
		c = 9
		goto a
	}
	bw = 0
	bx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[58])))
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, z)
	a = m.M
	if bw <= dT {
		goto ah
	}
	e = 9
	g = z
	f = bw
b:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		b = y
		c = e
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		b = y
		c = e
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		b = y
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	c = e
	goto a
ah:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	Z = 0
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89])))
	A = Fn3978(m, dV, Z, Z)
	a = m.M
	if A == 0 {
		b = y
		c = 15
		goto a
	}
	bA = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[89])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, A)
	a = m.M
	if !(0 <= dY) {
		e = 15
		g = A
		f = Z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	bD = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	r = Fn3978(m, d0, d+48, 1)
	a = m.M
	if r == 0 {
		b = 1
		c = 17
		goto a
	}
	bE = 17
	d1 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[87])))
	B = Fn3979(m, r, bF)
	a = m.M
	if B == 0 {
		e = bE
		g = r
		f = Z
		goto b
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
	d4 = m.Env.PyDict_SetItem(m, d3, bF, B)
	a = m.M
	if !(0 <= d4) {
		e = bE
		g = r
		f = B
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bK = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	s = Fn3978(m, d6, d+48, 1)
	a = m.M
	if s == 0 {
		b = 1
		c = 18
		goto a
	}
	bL = 18
	d7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[84])))
	C = Fn3979(m, s, bM)
	a = m.M
	if C == 0 {
		e = bL
		g = s
		f = 0
		goto b
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[58])))
	ea = m.Env.PyDict_SetItem(m, d9, bM, C)
	a = m.M
	if ea < 0 {
		e = bL
		g = s
		f = C
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bR = 20
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[84])))
	I = Fn3980(m, ec)
	a = m.M
	if I == 0 {
		O = bR
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	D = Fn3981(m, I, d+52, -2147483648)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if D == 0 {
		O = bR
		goto f
	}
	ax = 0
	bU = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[58])))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[92])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, D)
	a = m.M
	if ax <= ef {
		goto ai
	}
	e = 20
	g = D
	f = ax
	goto b
f:
	b = 1
	c = O
	goto a
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[92])))
	k = Fn3980(m, eh)
	a = m.M
	if k == 0 {
		b = 1
		c = 22
		goto a
	}
	ei = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[93])))
	ej = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bY == 0 {
		goto aj
	}
	ek = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, k, bX)
	a = m.M
	t = ek
ak:
	if t != 0 {
		goto al
	}
	e = 22
	g = k
	f = ax
	goto b
aj:
	el = m.Env.PyObject_GetAttr(m, k, bX)
	a = m.M
	t = el
	goto ak
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	b1 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[58])))
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[94])))
	eo = m.Env.PyDict_SetItem(m, em, en, t)
	a = m.M
	if 0 <= eo {
		goto am
	}
	ab = 22
	ac = t
an:
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		O = ab
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		O = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = ab
	goto f
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[92])))
	l = Fn3980(m, eq)
	a = m.M
	if l == 0 {
		b = 1
		c = 23
		goto a
	}
	er = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[82])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b5 == 0 {
		goto ao
	}
	et = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, l, b4)
	a = m.M
	u = et
ap:
	if u != 0 {
		goto aq
	}
	ab = 23
	ac = l
	goto an
ao:
	eu = m.Env.PyObject_GetAttr(m, l, b4)
	a = m.M
	u = eu
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	b8 = 0
	b9 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[58])))
	ew = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[82])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if !(b8 <= ex) {
		e = 23
		g = u
		f = b8
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	J = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	eA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	v = Fn3982(m, J+734992, ey, ez, eA, eB)
	a = m.M
	if v == 0 {
		b = 1
		c = 25
		goto a
	}
	eC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cc = 0
	cd = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	eF = m.Env.PyDict_SetItem(m, eD, eE, v)
	a = m.M
	if !(cc <= eF) {
		e = 25
		g = v
		f = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	ay = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	eH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[70])))
	eJ = m.Env.PyDict_SetItem(m, eG, eH, eI)
	a = m.M
	if !(0 <= eJ) {
		b = 1
		c = 31
		goto a
	}
	K = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	n = Fn3982(m, K+735008, eK, eL, eM, eN)
	a = m.M
	if n == 0 {
		b = 1
		c = 33
		goto a
	}
	eO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	eP = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cg + 1
ar:
	ch = 0
	ci = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[58])))
	eR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, n)
	a = m.M
	if !(ch <= eS) {
		e = 33
		g = n
		f = ch
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	L = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	o = Fn3982(m, L+735024, eT, eU, eV, eW)
	a = m.M
	if o == 0 {
		b = 1
		c = 47
		goto a
	}
	eX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	eY = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = aA
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cl {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl + 1
as:
	cm = 0
	cn = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[58])))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[86])))
	e1 = m.Env.PyDict_SetItem(m, eZ, e0, o)
	a = m.M
	if !(cm <= e1) {
		e = 47
		g = o
		f = cm
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	N = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	p = Fn3982(m, N+735040, e2, e3, e4, e5)
	a = m.M
	if p == 0 {
		b = 1
		c = 60
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	e7 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aB
	cq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cq + 1
at:
	cr = 0
	cs = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[100])))
	fa = m.Env.PyDict_SetItem(m, e8, e9, p)
	a = m.M
	if !(cr <= fa) {
		e = 60
		g = p
		f = cr
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto d
	}
	cv = 0
	aa = 1
	cw = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[102])))
	fc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[103])))
	fd = m.Env.PyDict_SetItem(m, i, fb, fc)
	a = m.M
	if fd < cv {
		e = aa
		g = i
		f = cv
		goto b
	}
	cx = 0
	cy = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[104])))
	ff = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[105])))
	fg = m.Env.PyDict_SetItem(m, i, fe, ff)
	a = m.M
	if fg < cx {
		e = aa
		g = i
		f = cx
		goto b
	}
	cz = 0
	cA = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[106])))
	fi = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cz {
		e = aa
		g = i
		f = cz
		goto b
	}
	cB = 0
	cC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[58])))
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, i)
	a = m.M
	if fm < cB {
		e = aa
		g = i
		f = cB
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
I:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto c
	}
	fv = m.G1
	fw = m.G3
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+14100)
	a = m.M
	goto c
K:
	cX = 0
	goto L
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dZ, b, bg, aL, aM, bh, aN, bi, d0, bj, d1, bk, d2, bl, d3 int32
	var bm, ac, d4, aO, d5, aP, bn, aQ, bo, d6, bp, d7, bq, ad, d8, d9 int32
	var ea, ae, eb, af, p, ec, ed, f, v, ee, aR, q, ef, br, I, bs int32
	var ag, bt, eg, J, A, K, bu, eh, ei, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ej, r, bH, ek, el, L, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, aS, em, en, N, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var s, aT, bY, B, bZ, C, b0, k, d, eo, b1, ep, b2, eq, er, e int32
	var es, et, eu, ev, b3, ew, b4, aU, b5, aV, aW, b6, b7, aX, b8, ex int32
	var O, b9, aY, aZ, ca, ey, cb, a0, D, ez, eA, eB, ah, a1, cc, a2 int32
	var cd, eC, ce, a3, cf, eD, cg, P, a4, eE, ai, ch, ci, eF, eG, aj int32
	var cj, ck, cl, cm, cn, co, E, ak, eH, a5, eI, Q, cp, cq, eJ, eK int32
	var eL, cr, R, F, al, cs, ct, cu, l, a6, eM, cv, cw, cx, a7, cy int32
	var S, cz, a8, cA, n, o, a9, cB, cC, eN, eO, T, cD, cE, cF, cG int32
	var cH, cI, am, cJ, cK, cL, cM, cN, cO, cP, G, an, ao, eP, eQ, ap int32
	var cQ, cR, cS, cT, cU, cV, aq, cW, ar, cX, cY, cZ, c0, c1, c2, as int32
	var c3, c4, c5, at, c6, c7, c8, au, c9, da, db, dc, i, eR, ba, eS int32
	var dd, eT, eU, eV, eW, H, eX, eY, U, V, de, df, bb, bc, dg, dh int32
	var t, w, av, aw, di, W, dj, dk, dl, dm, dn, do, ax, X, bd, dp int32
	var dq, g, h, dr, ay, eZ, az, aA, ds, dt, du, dv, Y, dw, dx, u int32
	var j, x, aB, dy, dz, aC, dA, dB, aD, dC, dD, dE, dF, dG, be, Z int32
	var aa, dH, dI, y, z, dJ, dK, aE, dL, dM, aF, dN, dO, aG, dP, dQ int32
	var dR, aH, e0, e1, e2, aI, dS, dT, aJ, dU, dV, aK, dW, dX, dY, ab int32
	var e3, e4 int64
	_, _, _, _ = ea, eG, eQ, e2
	bf = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bg = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == bf {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto i
	}
	if aL == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 59708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 21920
	d8 = m.G12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ad+104287, b)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aJ == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
k:
	dY = m.G1
	Fn4346(m, dY+59701, 1335, dY+2225)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == 0 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dS {
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dT
	if dT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 59708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21920
	e0 = m.G12
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aH+104287, b+32)
	a = m.M
	goto i
h:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[111])))
	f = Fn4343(m, ed, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto aw
	}
	u = 0
	j = p
	x = 1338
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	dG = m.G1
	Fn4346(m, dG+59701, x, dG+2225)
	a = m.M
	be = 0
	if f == be {
		y = u
		z = be
		goto p
	}
	Z = u
	aa = be
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		y = Z
		z = aa
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		y = Z
		z = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = Z
	z = aa
p:
	if y == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		ab = z
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		ab = z
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		ab = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = z
	goto g
V:
	if l2 != 2 {
		goto av
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	d6 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bp {
		goto az
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bp + 1
az:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	ae = bq
	goto h
W:
	d0 = m.G1
	bj = 0
	d1 = Fn4490(m, l3, l1+l2<<2, b+64, b+88, l2, aL, d0+59708, bj)
	a = m.M
	if d1 < bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		ac = bk
		goto aA
	}
	d2 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bl {
		goto aB
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bl + 1
aB:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	ac = bm
aA:
	if 1 < uint32(l2) {
		ae = ac
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if d4 == 0 {
		dR = l2
		goto Y
	}
	aO = l2 + 1
	if aO == 2 {
		ae = ac
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+88+aO<<2)))
	if d5 == 0 {
		dR = aO
		goto Y
	}
	ae = ac
	goto h
X:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	goto W
au:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	goto X
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aR = ee
aE:
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	if q == 0 {
		goto aF
	}
	ef = m.G5
	if q != ef {
		goto aG
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if br != 0 {
		aR = br
		goto aE
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	J = I
	A = I
	K = I
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto aa
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if c == 0 {
		goto aJ
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if K == bx {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if J == bA {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if A == bD {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ej = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		R = c
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bH + 1
aL:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[114])))
	L = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if L == 0 {
		R = bK
		goto ab
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto ae
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aM:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, en, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto af
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	if N == bS {
		dc = aS
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto ah
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Z = c
		aa = bV
		goto Z
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Z = c
	aa = bX
	goto Z
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bs + 1
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aO:
	eg = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	J = q
	A = eg
	K = ag
	goto aH
a:
	dr = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dr)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(dr))) = eZ
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	Y = 0
	if az == Y {
		u = Y
		j = g
		x = h
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		u = Y
		j = g
		x = h
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		u = Y
		j = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	u = Y
	j = g
	x = h
	goto b
y:
	eR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[116])))
	eS = m.G5
	if ba == eS {
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	eU = m.G27
	if dd == eU {
		goto ai
	}
	if eT&268435456 == 0 {
		goto ai
	}
aP:
	eV = m.Env.PyNumber_Remainder(m, ba, af)
	a = m.M
	H = eV
aQ:
	if H != 0 {
		goto aR
	}
	g = i
	h = 1343
	goto a
ag:
	u = c
	j = dc
	x = 1347
	goto b
ab:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	if R == al {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	if l == a6 {
		goto aS
	}
	eM = m.G5
	if l != eM {
		goto aT
	}
aS:
	cv = 0
	if l == cv {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cA = 0
	n = cA
	o = cA
	a9 = cv
aU:
	Fn4347(m, F, b+112, b+116, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, eO, b+64, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aj
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	if T == cF {
		goto aW
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a9
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if am == cJ {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto al
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if eP == G {
		goto al
	}
	eQ = m.Env.PyException_SetTraceback(m, ao, G)
	a = m.M
al:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ao
	if ap == 0 {
		goto E
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	u = c
	j = aq
	x = 1345
	goto b
aJ:
	s = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aX
	}
	bY = 0
	k = bY
	d = bY
H:
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[117])))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b2 == 0 {
		goto aY
	}
	eq = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, f, b1)
	a = m.M
	e = eq
aZ:
	if e != 0 {
		goto a0
	}
	g = 0
	h = 1341
	goto a
aX:
	B = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
a1:
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		k = 0
		d = B
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		k = C
		d = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
	k = C
	d = B
	goto H
aY:
	er = m.Env.PyObject_GetAttr(m, f, b1)
	a = m.M
	e = er
	goto aZ
a0:
	if d == e {
		ai = 1
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if -1 < et {
		goto J
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eu&64 == 0 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+84))
	if -1 < b3 {
		goto am
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ew&64 == 0 {
		goto am
	}
	b4 = 1
	if d == e {
		O = b4
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aU == 0 {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= b5 {
		goto a3
	}
	b9 = 0
a4:
	ai = b9
I:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto an
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if s == 0 {
		goto ao
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if eF == k {
		goto ao
	}
	eG = m.Env.PyException_SetTraceback(m, s, k)
	a = m.M
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = s
	if aj == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto L
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto M
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if ai != 0 {
		goto a5
	}
	g = E
	h = 1340
	goto a
J:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ai = eE
	goto I
am:
	if b3&67108864 == 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aY {
		goto a6
	}
	a4 = 0
ap:
	ai = a4
	goto I
c:
	b9 = O
	goto a4
a2:
	aX = d
a7:
	if aX == 0 {
		goto a8
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b8 != e {
		aX = b8
		goto a7
	}
	O = b4
	goto c
a3:
	aV = aU + 16
	aW = b5 + -1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b7 = base.B2i32(b6 == e)
	if b6 == e {
		O = b7
		goto c
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto a9
	}
	O = b7
	goto c
a8:
	ex = m.G18
	O = base.B2i32(e == ex)
	goto c
a6:
	aZ = e + 16
	ca = aY
ba:
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if d == ey {
		goto bb
	}
	cb = ca + -1
	if cb != 0 {
		aZ = aZ + 4
		ca = cb
		goto ba
	}
	a0 = 0
bc:
	D = *(*int32)(unsafe.Add(a, uint32(e+16+a0<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if eB&64 == 0 {
		goto d
	}
	ah = 1
	if d == D {
		P = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a1 == 0 {
		goto bd
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if cc < 1 {
		goto d
	}
	a2 = a1 + 16
	cd = cc
be:
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eC == D {
		P = ah
		goto e
	}
	ce = cd + -1
	if ce == 0 {
		goto d
	}
	a2 = a2 + 4
	cd = ce
	goto be
bb:
	a4 = 1
	goto ap
e:
	a4 = P
	goto ap
bf:
	P = 0
	goto e
d:
	cg = a0 + 1
	if cg != aY {
		a0 = cg
		goto bc
	}
	goto bf
bd:
	a3 = d
bg:
	if a3 == 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cf != D {
		a3 = cf
		goto bg
	}
	P = ah
	goto e
bh:
	eD = m.G18
	if D == eD {
		P = ah
		goto e
	}
	goto d
a5:
	ak = m.G1
	Fn4346(m, ak+59701, 1340, ak+2225)
	a = m.M
	Fn4347(m, v, b+104, b+108, b+124)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[118])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if Q == 0 {
		goto bi
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		i = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	i = Q
	goto y
bi:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aq
	}
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cq, eK)
	a = m.M
	if eL != 0 {
		goto bj
	}
	g = E
	h = 1342
	goto a
aq:
	cr = Fn4370(m, a5)
	a = m.M
	if cr != 0 {
		i = cr
		goto y
	}
	g = E
	h = 1342
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aT:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
bk:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S != 0 {
		goto bl
	}
	a8 = 0
ar:
	n = a8
	o = a7
	a9 = l
	goto aU
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		a8 = S
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
	a8 = S
	goto ar
aW:
	cW = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a9
	if ar == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == c5 {
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == c8 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
	dc = db
	goto ag
ai:
	eW = m.Env.PyUnicode_Format(m, ba, af)
	a = m.M
	H = eW
	goto aQ
aR:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G21
	if eX == eY {
		goto bm
	}
	t = 0
	w = i
	av = -2147483647
	aw = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	di = 0
	W = Fn4371(m, w, aw, av, di)
	a = m.M
	if t == di {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ax = 1342
	X = 0
	if W == X {
		g = X
		h = ax
		goto a
	}
	bd = 0
	Fn4400(m, W, bd, bd, bd)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		g = X
		h = ax
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		g = X
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = X
	h = ax
	goto a
bm:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bn:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bo:
	bb = 2
	bc = b + 64
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = V
	w = U
	av = bb
	aw = bc
	goto T
}
func Fn6113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, eG, b, bR, ac, bS, aM, bT, aN, bU, aO, bV, aP, eH, eI, aQ int32
	var bW, aR, bX, aS, bY, ad, eJ, eK, eL, aT, eM, eN, bZ, b0, aU, aV int32
	var eO, aW, aX, D, E, eP, eQ, eR, eS, b1, eT, F, e, j, eU, eV int32
	var eW, b2, b3, b4, b5, eX, eY, eZ, b6, ae, b7, b8, b9, ca, aY, cb int32
	var c, e0, cc, e1, cd, e2, e3, f, aZ, a0, ce, e4, e5, cf, cg, ch int32
	var af, e6, ci, e7, a1, ag, ah, ai, cj, aj, k, I, ck, r, g, h int32
	var e8, e9, cl, fa, a2, cm, a3, cn, a4, co, a5, cp, cq, fb, fc, fd int32
	var cr, cs, ct, cu, cv, cw, cx, G, l, cy, fe, ff, cz, cA, cB, ak int32
	var al, a6, fg, cC, a7, n, am, q, v, fh, fi, cD, fj, a8, cE, a9 int32
	var cF, cG, ba, bb, cH, cI, fk, fl, fm, cJ, cK, cL, cM, w, cN, cO int32
	var fn, cP, fo, cQ, fp, fq, cR, cS, cT, cU, x, fr, cV, fs, cW, ft int32
	var fu, y, cX, fv, cY, cZ, c0, c1, c2, c3, c4, H, c5, c6, c7, s int32
	var c8, c9, fw, bc, fx, bd, da, db, an, dc, J, K, L, dd, d, ao int32
	var de, fy, fz, df, dg, ap, dh, fA, di, be, dj, dk, N, fB, fC, fD int32
	var fE, bf, dl, dm, fF, fG, fH, aq, dn, bg, do, bh, dp, dq, O, P int32
	var dr, ds, o, dt, du, fI, bi, z, Q, dv, fJ, fK, dw, dx, dy, dz int32
	var dA, p, i, dB, dC, dD, dE, bj, dF, t, dG, dH, fL, bk, fM, fN int32
	var dI, dJ, bl, dK, dL, R, dM, dN, dO, dP, bm, dQ, dR, dS, fO, dT int32
	var dU, fP, fQ, fR, dV, dW, dX, ar, dY, as, at, au, av, bn, bo, S int32
	var bp, bq, br, dZ, d0, d1, T, d2, d3, d4, d5, d6, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, d7, aw int32
	var d8, d9, ea, eb, ec, ed, ee, ef, U, bK, bL, bM, bN, bO, bP, eg int32
	var eh, ax, ay, az, aA, aB, aC, ei, ej, aD, aE, A, B, C, ek, el int32
	var em, en, eo, ep, V, W, eq, X, Y, u, er, es, aF, et, eu, aG int32
	var ev, ew, aH, ex, ey, Z, aI, fS, fT, fU, aJ, ez, eA, aK, eB, eC int32
	var aL, eD, eE, eF, aa, ab int32
	var fV, fW int64
	_, _, _, _, _ = eL, fE, fH, fR, fU
	bQ = 0
	eG = m.G0
	b = eG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bR = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	if l3 == bQ {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto K
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + 21920
	eJ = m.G12
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ad+104287, b+48)
	a = m.M
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aK == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto n
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aL == 0 {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	eF = m.G1
	Fn5898(m, eF+5368, 379, eF+1745)
	a = m.M
	aa = 0
	ab = b
e:
	m.G0 = ab + 144
	return aa
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aJ == 0 {
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI + 5403
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI + 21920
	fS = m.G12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aI+104287, b+80)
	a = m.M
	goto c
aw:
	Z = E + 2
	goto a
ax:
	Z = E + 3
	goto a
ay:
	Z = l2 + aV
	goto a
f:
	eT = m.G9
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eT == j {
		goto N
	}
	eU = m.G10
	if j == eU {
		goto N
	}
	eV = m.G5
	if j != eV {
		goto az
	}
N:
	eW = m.G9
	b4 = base.B2i32(j == eW)
aA:
	if b4 != 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aC:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	b6 = 0
	ae = m.Env.PyObject_VectorcallMethod(m, eZ, b+112, int32(-2147483645), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if ae != 0 {
		goto aD
	}
	V = b6
	W = 381
g:
	eq = m.G1
	Fn5898(m, eq+5368, W, eq+1745)
	a = m.M
	X = V
	Y = 0
	u = b
aE:
	if X == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if aF == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if aG == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if aH == 0 {
		aa = Y
		ab = u
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ex {
		aa = Y
		ab = u
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ey
	if ey != 0 {
		aa = Y
		ab = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aa = Y
	ab = u
	goto e
P:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		aX = l2
		goto aF
	}
	aU = b + 128 + l2<<2
	aV = 0
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eO == 0 {
		goto ay
	}
	aW = aV + 1
	if b0^aW != 3 {
		aU = aU + 4
		aV = aW
		goto aG
	}
	aX = l2 + aW
aF:
	if uint32(l2) < 3 {
		goto f
	}
	D = b + 128 + aX<<2
	E = aX
aH:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if eP == 0 {
		Z = E
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eQ != 0 {
		goto aI
	}
	Z = E + 1
	goto a
at:
	aT = 0
	eM = m.G1
	eN = Fn6017(m, l3, bS, b+112, aT, b+128, l2, ac, eM+5403, aT)
	a = m.M
	if eN < aT {
		goto c
	}
	goto P
K:
	if l2 != 3 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto f
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = 0
	eH = m.G1
	eI = Fn6017(m, l3, bS, b+112, aP, b+128, l2, ac, eH+5403, aP)
	a = m.M
	if eI < aP {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto P
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto L
au:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto M
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eR == 0 {
		goto aw
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if eS == 0 {
		goto ax
	}
	b1 = E + 4
	if b1 != 3 {
		D = D + 16
		E = b1
		goto aH
	}
	goto f
az:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aA
	}
	V = b2
	W = 380
	goto g
h:
	if A == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	V = aE
	W = aD
	goto g
Q:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		aD = ax
		aE = az
		A = aA
		B = aB
		C = aC
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		aD = ax
		aE = az
		A = aA
		B = aB
		C = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aD = ax
	aE = az
	A = aA
	B = aB
	C = aC
	goto h
R:
	if U == 0 {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if bL == 0 {
		aD = bK
		aE = bM
		A = bN
		B = bO
		C = bP
		goto h
	}
	ax = bK
	ay = bL
	az = bM
	aA = bN
	aB = bO
	aC = bP
	goto Q
S:
	ee = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	U = d7
	bK = d8
	bL = ea
	bM = d9
	bN = eb
	bO = ec
	bP = ed
	goto R
w:
	bJ = 0
	d7 = bE
	aw = bF
	d8 = bG
	d9 = bH
	ea = bI
	eb = bJ
	ec = bJ
	ed = bJ
	goto S
x:
	bE = bA
	bF = bB
	bG = bC
	bH = bD
	bI = 0
	goto w
U:
	if bt == 0 {
		U = bs
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		goto R
	}
	d7 = bs
	aw = bt
	d8 = bu
	d9 = bw
	ea = bv
	eb = bx
	ec = by
	ed = bz
	goto S
V:
	if T == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	bs = d1
	bt = c
	bu = 383
	bv = k
	bw = 0
	bx = d2
	by = d3
	bz = d4
	goto U
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto W
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	d1 = bn
	T = bo
	d2 = bp
	d3 = bq
	d4 = br
	goto V
A:
	if h == 0 {
		d1 = as
		T = g
		d2 = at
		d3 = au
		d4 = av
		goto V
	}
	bn = as
	bo = g
	S = h
	bp = at
	bq = au
	br = av
	goto z
i:
	dY = 0
	as = d
	at = ar
	au = dY
	av = dY
	goto A
X:
	dX = 0
	as = dX
	at = dV
	au = dW
	av = dX
	goto A
Y:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto Z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	fO = Fn6026(m)
	a = m.M
	if fO != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if z != 0 {
		goto aQ
	}
	dU = 21920
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	fP = m.G22
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, dT+45284, b+32)
	a = m.M
aP:
	dV = z
	dW = 0
	goto X
aa:
	bm = 0
	bn = bm
	bo = p
	S = i
	bp = bm
	bq = bm
	br = bj
	goto z
b:
	dM = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < dN {
		dP = dM
		goto aS
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN + 1
	dP = dO
aS:
	X = R
	Y = dP
	u = b
	goto aE
ab:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	R = dL
	goto b
aB:
	cb = 0
	c = m.Env.PyList_New(m, cb)
	a = m.M
	if c != 0 {
		goto aT
	}
	V = cb
	W = 383
	goto g
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		R = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	aY = 0
	if ca == aY {
		dK = ae
		dL = aY
		goto ab
	}
	R = aY
	goto b
aT:
	e0 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[123])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cd == 0 {
		goto aU
	}
	e2 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	f = e2
aV:
	aZ = 383
	a0 = 0
	if f != 0 {
		goto aW
	}
	bA = 0
	bB = c
	bC = aZ
	bD = a0
	goto x
aU:
	e3 = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	f = e3
	goto aV
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G32
	if ce == e4 {
		goto aX
	}
	e5 = m.G31
	if ce != e5 {
		goto aY
	}
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if cf <= 1073741823 {
		goto aZ
	}
	aj = 0
	k = f
	I = 0
B:
	ck = 0
	r = aj
	g = ck
	h = ck
C:
	if I != 0 {
		goto a0
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e9 = m.G32
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e8 != e9 {
		goto a1
	}
	if cl <= r {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(fa+r<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cm < 1073741824 {
		a4 = a2
		co = cm
		goto ac
	}
	a5 = a2
ad:
	d = a5
	ao = r + 1
a2:
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = m.G31
	if de == fy {
		goto a3
	}
	fz = m.G32
	if de != fz {
		goto a4
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if df != 2 {
		N = df
		goto ae
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		di = dg
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh + 1
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = fA
a5:
	be = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(be)))
	if dj <= 1073741823 {
		bh = be
		dp = ap
		dq = dj
		goto af
	}
	O = be
	P = ap
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		p = O
		i = P
		goto k
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		dy = d
		dz = O
		dA = P
		goto ah
	}
	p = O
	i = P
k:
	if h == 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bj = 0
	dF = Fn6103(m, i, F)
	a = m.M
	if dF < bj {
		goto aa
	}
	if dF == 0 {
		r = ao
		g = p
		h = i
		goto C
	}
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t == 0 {
		goto aa
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fL <= bk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fM+bk<<2))) = t
	r = ao
	g = p
	h = i
	goto C
ai:
	if 1073741823 < a1 {
		aj = ag
		k = ah
		I = ai
		goto B
	}
	cj = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		aj = ag
		k = ah
		I = ai
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aj = ag
	k = ah
	I = ai
	goto B
aY:
	af = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if af != 0 {
		goto a9
	}
	bA = f
	bB = c
	bC = aZ
	bD = a0
	goto x
aZ:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	ch = 0
	a1 = cg
	ag = ch
	ah = f
	ai = ch
	goto ai
a9:
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	if ci == 0 {
		bE = f
		bF = c
		bG = aZ
		bH = a0
		bI = af
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = e7
	ag = -1
	ah = af
	ai = ci
	goto ai
j:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	if h == 0 {
		goto F
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	G = 0
	l = m.Env.PyList_New(m, G)
	a = m.M
	if l == G {
		J = G
		K = G
		L = G
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fe = m.G32
	if cy == fe {
		goto ba
	}
	ff = m.G31
	if cy != ff {
		goto bb
	}
ba:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		a7 = cz
		n = j
		am = cz
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	cB = 0
	a7 = cB
	n = j
	am = cB
ak:
	q = 0
	v = a7
bc:
	if am != 0 {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fi = m.G32
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fh != fi {
		goto be
	}
	if cD <= v {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fj+v<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cE < 1073741824 {
		cG = cE
		ba = a8
		goto al
	}
	bb = a8
am:
	H = bb
	c5 = v + 1
bf:
	if q == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto bg
	}
	dc = 0
bh:
	J = dc
	K = H
	L = n
l:
	Fn5873(m, K)
	a = m.M
	dd = 0
	bs = J
	bt = l
	bu = 384
	bv = L
	bw = c
	bx = G
	by = dd
	bz = dd
	goto U
a0:
	cp = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cp != 0 {
		d = cp
		ao = r
		goto a2
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto j
	}
	fb = m.G23
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn5933(m, cq, fc)
	a = m.M
	if fd != 0 {
		goto bi
	}
	cr = 0
	dV = cr
	dW = cr
	goto X
ac:
	*(*int32)(unsafe.Add(a, uint32(a4))) = co + 1
	a5 = a4
	goto ad
a1:
	if cl <= r {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+16+r<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cn {
		a5 = a3
		goto ad
	}
	a4 = a3
	co = cn
	goto ac
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bb:
	ak = 0
	al = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if al == ak {
		J = ak
		K = ak
		L = ak
		goto l
	}
	a6 = 0
	fg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if cC == a6 {
		J = a6
		K = a6
		L = al
		goto l
	}
	a7 = -1
	n = al
	am = cC
	goto ak
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto an
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if q == 0 {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	w = m.Env.PyNumber_Add(m, c, l)
	a = m.M
	if w != 0 {
		goto bj
	}
	bA = 0
	bB = l
	bC = 384
	bD = c
	goto x
bd:
	cH = m.T0[am].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cH != 0 {
		H = cH
		c5 = v
		goto bf
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto m
	}
	fk = m.G23
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn5933(m, cI, fl)
	a = m.M
	if fm != 0 {
		goto bk
	}
	J = 0
	K = q
	L = n
	goto l
al:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cG + 1
	bb = ba
	goto am
be:
	if cD <= v {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+16+v<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cF {
		bb = a9
		goto am
	}
	cG = cF
	ba = a9
	goto al
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	fn = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[123])))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fo)+76))
	if cQ == 0 {
		goto bl
	}
	fp = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, w)
	a = m.M
	cR = fp
bm:
	cS = 0
	if cS <= cR {
		goto bn
	}
	c2 = 384
	c3 = w
bo:
	c4 = 0
	ax = c2
	ay = c3
	az = c
	aA = c4
	aB = c4
	aC = cS
	goto Q
bl:
	fq = m.Env.PyObject_SetAttr(m, e, cP, w)
	a = m.M
	cR = fq
	goto bm
bn:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	x = Fn6048(m, j, -1, 1)
	a = m.M
	if x == 0 {
		V = c
		W = 385
		goto g
	}
	fr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[124])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cW == 0 {
		goto bp
	}
	ft = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, e, cV)
	a = m.M
	y = ft
bq:
	if y != 0 {
		goto br
	}
	c2 = 385
	c3 = x
	goto bo
bp:
	fu = m.Env.PyObject_GetAttr(m, e, cV)
	a = m.M
	y = fu
	goto bq
br:
	cX = 0
	fv = m.Env.PyObject_SetItem(m, y, F, x)
	a = m.M
	if !(cX <= fv) {
		bE = cX
		bF = y
		bG = 385
		bH = c
		bI = x
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		R = c
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		R = c
		goto b
	}
	dK = x
	dL = c
	goto ab
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c8 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = F
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c9 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	fw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fw <= bc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bc + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fx+bc<<2))) = s
	an = 0
J:
	if an == 0 {
		q = H
		v = c5
		goto bc
	}
	dc = s
	goto bh
bu:
	bd = m.Env.PyList_Append(m, l, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		an = bd
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		an = bd
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	an = bd
	goto J
ah:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	p = dz
	i = dA
	goto k
a4:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto bv
	}
	ar = 0
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dq + 1
	O = bh
	P = dp
	goto ag
bw:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn + 1
bx:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= do {
		O = bg
		P = aq
		goto ag
	}
	bh = bg
	dp = aq
	dq = do
	goto af
ae:
	if N < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fB = m.G1
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+104371, b)
	a = m.M
	ar = 0
	goto i
a3:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk == 2 {
		goto bw
	}
	N = dk
	goto ae
by:
	bf = 0
	if N < bf {
		ar = bf
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	dl = m.G1
	if N == 1 {
		goto bz
	}
	dm = 21920
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl + dm
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, dl+45284, b+16)
	a = m.M
	ar = bf
	goto i
bz:
	dm = 104833
	goto bA
bv:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	z = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z == 0 {
		dQ = 0
		goto Y
	}
	Q = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		dQ = 1
		goto Y
	}
	dv = 0
	fJ = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fK = Fn6023(m, fJ, 2)
	a = m.M
	if !(dv <= fK) {
		as = dv
		at = z
		au = Q
		av = o
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		p = Q
		i = z
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		p = Q
		i = z
		goto k
	}
	dy = o
	dz = Q
	dA = z
	goto ah
a8:
	fN = m.Env.PyList_Append(m, c, t)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	bl = 0
	if fN == bl {
		r = ao
		g = p
		h = i
		goto C
	}
	bn = t
	bo = p
	S = i
	bp = bl
	bq = bl
	br = bj
	goto z
aQ:
	dU = 104833
	goto aR
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, em, b, by, ak, bz, aR, bA, aS, bB, aT, bC, aU, en, eo, aV int32
	var bD, aW, bE, aX, bF, al, ep, eq, er, aY, es, et, bG, bH, aZ, a0 int32
	var eu, a1, a2, G, H, ev, ew, ex, ey, bI, I, bJ, o, J, bK, ez int32
	var eA, p, bL, bM, bN, bO, eB, eC, r, bP, a3, bQ, bR, bS, bT, bU int32
	var eD, eE, bV, s, bW, bX, bY, eF, a4, bZ, eG, eH, a5, eI, b0, eJ int32
	var b1, eK, eL, k, a6, b2, eM, eN, b3, b4, b5, am, b6, b7, b8, b9 int32
	var eO, ca, cb, eP, a7, an, ao, ap, cc, aq, d, N, a8, c, a9, z int32
	var ba, g, bb, h, bc, i, bd, eQ, eR, cd, eS, be, ce, bf, cf, bg int32
	var cg, bh, ch, ci, eT, eU, eV, bi, cj, ck, cl, cm, eW, cn, eX, co int32
	var eY, eZ, f, bj, l, cp, cq, cr, e0, e1, cs, ar, ct, e2, cu, e3 int32
	var e4, e5, bk, as, cv, cw, cx, cy, cz, cA, cB, e, cC, cD, e6, e7 int32
	var cE, cF, at, cG, e8, cH, bl, cI, cJ, O, e9, fa, fb, fc, bm, cK int32
	var cL, fd, fe, ff, au, cM, bn, cN, cO, cP, bo, P, Q, cQ, cR, n int32
	var cS, cT, fg, bp, t, R, cU, fh, fi, cV, cW, cX, cY, cZ, q, j int32
	var c0, c1, c2, c3, c4, c5, c6, c7, fj, fk, K, bq, c8, c9, da, fl int32
	var fm, fn, fo, fp, fq, fr, fs, db, dc, ft, L, A, dd, de, df, dg int32
	var dh, di, fu, fv, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, S int32
	var T, U, V, W, X, Y, br, du, dv, dw, bs, fw, dx, dy, fx, fy int32
	var fz, av, dz, bt, bu, bv, dA, dB, dC, dD, bw, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, dE, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, dF int32
	var dG, B, aG, C, D, aH, aI, aJ, E, F, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, u, v, w, x, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, y, aK, d7, d8, aL, d9, ea, aM int32
	var eb, ec, ai, aN, fA, fB, fC, aO, ed, ee, aP, ef, eg, aQ, eh, ei int32
	var ej, aj int32
	var fD, fE, fF, fG, ek, el int64
	var fH float64
	_, _, _, _, _ = er, fc, ff, fz, fC
	bx = 0
	em = m.G0
	b = em - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	by = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fE
	if l3 == bx {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto I
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 8130
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 21920
	ep = m.G12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, al+104287, b+48)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	ej = m.G1
	Fn5898(m, ej+8090, 655, ej+1745)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 8130
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 21920
	fA = m.G12
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aN+104287, b+80)
	a = m.M
	goto d
ap:
	ai = H + 2
	goto a
aq:
	ai = H + 3
	goto a
ar:
	ai = l2 + a0
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
as:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	J = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	p = m.Env.PyObject_VectorcallMethod(m, eA, b+112, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if p == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bN + 1
at:
	bO = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	r = m.Env.PyObject_VectorcallMethod(m, eC, b+112, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto s
	}
	a3 = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		bR = a3
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ
au:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if r == 0 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bT + 1
av:
	bU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bV = 0
	s = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483646), bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if s != 0 {
		goto aw
	}
	bY = 0
	dS = 661
	dT = bV
	dU = bY
	dV = bY
ax:
	dW = m.G1
	Fn5898(m, dW+8090, dS, dW+1745)
	a = m.M
	u = dT
	v = 0
	w = dU
	x = dV
h:
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if s == 0 {
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto t
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto u
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if u == 0 {
		y = v
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d5 {
		y = v
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d6
	if d6 != 0 {
		y = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = v
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL == 0 {
		goto x
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d9 {
		goto x
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ea
	if ea != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == 0 {
		aj = y
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		aj = y
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		aj = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aj = y
	goto f
P:
	bG = 3
	bH = l2 & bG
	if bH == bG {
		a2 = l2
		goto ay
	}
	aZ = b + 128 + l2<<2
	a0 = 0
az:
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eu == 0 {
		goto ar
	}
	a1 = a0 + 1
	if bH^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto az
	}
	a2 = l2 + a1
ay:
	if uint32(l2) < 3 {
		goto g
	}
	G = b + 128 + a2<<2
	H = a2
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	if ev == 0 {
		ai = H
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ew != 0 {
		goto aB
	}
	ai = H + 1
	goto a
am:
	aY = 0
	es = m.G1
	et = Fn6017(m, l3, bz, b+112, aY, b+128, l2, ak, es+8130, aY)
	a = m.M
	if et < aY {
		goto d
	}
	goto P
I:
	if l2 != 3 {
		goto ao
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	goto g
J:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = 0
	en = m.G1
	eo = Fn6017(m, l3, bz, b+112, aU, b+128, l2, ak, en+8130, aU)
	a = m.M
	if eo < aU {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto P
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bB + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	goto J
an:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto K
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ex == 0 {
		goto ap
	}
	ey = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if ey == 0 {
		goto aq
	}
	bI = H + 4
	if bI != 3 {
		G = G + 16
		H = bI
		goto aA
	}
	goto g
j:
	if D == 0 {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	dR = m.G1
	Fn5898(m, dR+8090, aG, dR+1745)
	a = m.M
	u = aH
	v = 0
	w = aI
	x = aJ
	goto h
Q:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		B = aw
		aG = ay
		C = az
		D = aA
		aH = aB
		aI = aC
		aJ = aD
		E = aE
		F = aF
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		B = aw
		aG = ay
		C = az
		D = aA
		aH = aB
		aI = aC
		aJ = aD
		E = aE
		F = aF
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	B = aw
	aG = ay
	C = az
	D = aA
	aH = aB
	aI = aC
	aJ = aD
	E = aE
	F = aF
	goto j
k:
	dE = 663
	if aa == 0 {
		B = Z
		aG = dE
		C = ab
		D = ac
		aH = ad
		aI = ae
		aJ = af
		E = ag
		F = ah
		goto j
	}
	aw = Z
	ax = aa
	ay = dE
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	goto Q
R:
	bw = 0
	Z = dA
	aa = a5
	ab = dB
	ac = dC
	ad = bw
	ae = bw
	af = bw
	ag = 0
	ah = dD
	goto k
D:
	Z = 0
	aa = c
	ab = bt
	ac = d
	ad = g
	ae = h
	af = i
	ag = bu
	ah = bv
	goto k
l:
	dz = 0
	Z = e
	aa = c
	ab = dz
	ac = d
	ad = g
	ae = h
	af = i
	ag = av
	ah = dz
	goto k
S:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto T
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bs = 0
	fw = Fn6026(m)
	a = m.M
	if fw == bs {
		goto aI
	}
	bt = t
	bu = bs
	bv = 0
	goto D
b:
	br = 0
	aw = S
	ax = T
	ay = U
	az = br
	aA = V
	aB = W
	aC = X
	aD = Y
	aE = br
	aF = br
	goto Q
U:
	S = ds
	T = A
	U = dt
	V = d
	W = j
	X = q
	Y = c
	goto b
E:
	u = j
	v = dk
	w = q
	x = c
	goto h
M:
	dr = m.G1
	Fn5898(m, dr+8090, 660, dr+1745)
	a = m.M
	y = 0
	goto i
aw:
	eF = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		a5 = a4
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[130])))
	a5 = eH
aJ:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[123])))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b1 == 0 {
		goto aK
	}
	eK = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, J, b0)
	a = m.M
	k = eK
aL:
	if k != 0 {
		goto aM
	}
	a6 = 0
	b7 = a6
	b8 = a6
	b9 = a6
aN:
	dA = b7
	dB = b8
	dC = 0
	dD = b9
	goto R
aK:
	eL = m.Env.PyObject_GetAttr(m, J, b0)
	a = m.M
	k = eL
	goto aL
m:
	a8 = 0
	a9 = a5
	ba = aq
	bb = a8
	bc = a8
	bd = a8
	c = a9
	z = ba
	g = bb
	h = bc
	i = bd
aO:
	if N != 0 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G32
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eQ != eR {
		goto aQ
	}
	if cd <= z {
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eS+z<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(be)))
	if ce < 1073741824 {
		bg = be
		cg = ce
		goto V
	}
	bh = be
W:
	e = bh
	cC = z + 1
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = m.G31
	if cD == e6 {
		goto aS
	}
	e7 = m.G32
	if cD != e7 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cE != 2 {
		O = cE
		goto X
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		cH = cF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cG + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = e8
aU:
	bl = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cI <= 1073741823 {
		cO = cI
		cP = at
		bo = bl
		goto Y
	}
	P = at
	Q = bl
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		q = P
		j = Q
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR == 0 {
		cX = e
		cY = P
		cZ = Q
		goto aa
	}
	q = P
	j = Q
o:
	if h == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
aV:
	if i == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G28
	fk = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[131])))
	if c7 != fj {
		goto aW
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq&1 == 0 {
		goto aX
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		A = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c8 + 1
	A = K
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ac
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	df = 0
	dg = Fn6025(m, q, r)
	a = m.M
	if df <= dg {
		goto aY
	}
	ds = df
	dt = 664
	goto U
ad:
	if 1073741823 < a7 {
		aq = an
		d = ao
		N = ap
		goto m
	}
	cc = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		aq = an
		d = ao
		N = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = an
	d = ao
	N = ap
	goto m
aZ:
	eO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	if ca != 0 {
		goto a0
	}
	cb = 0
	dA = k
	dB = cb
	dC = am
	dD = cb
	goto R
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eM = m.G32
	if b2 == eM {
		goto a1
	}
	eN = m.G31
	if b2 != eN {
		goto a2
	}
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 <= 1073741823 {
		goto a3
	}
	aq = 0
	d = k
	N = 0
	goto m
a2:
	am = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if am != 0 {
		goto aZ
	}
	b6 = 0
	b7 = k
	b8 = b6
	b9 = b6
	goto aN
a3:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	b5 = 0
	a7 = b4
	an = b5
	ao = k
	ap = b5
	goto ad
a0:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = eP
	an = -1
	ao = am
	ap = ca
	goto ad
a4:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
a5:
	di = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	dj = 0
	dk = m.Env.PyObject_VectorcallMethod(m, fv, b+112, int32(-2147483646), dj)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if dk != 0 {
		goto a6
	}
	ds = dj
	dt = 665
	goto U
n:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ag
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	eW = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[123])))
	eX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if co == 0 {
		goto a7
	}
	eY = m.T0[co].(func(*base.Module, int32, int32) int32)(m, J, cn)
	a = m.M
	f = eY
a8:
	if f != 0 {
		goto a9
	}
	dS = 666
	dT = g
	dU = h
	dV = i
	goto ax
aP:
	ch = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ch != 0 {
		e = ch
		cC = z
		goto aR
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto n
	}
	eT = m.G23
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn5933(m, ci, eU)
	a = m.M
	if eV != 0 {
		goto ba
	}
	bi = 0
	bt = bi
	bu = bi
	bv = bi
	goto D
V:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
	bh = bg
	goto W
aQ:
	if cd <= z {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+16+z<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		bh = bf
		goto W
	}
	bg = bf
	cg = cf
	goto V
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
a7:
	eZ = m.Env.PyObject_GetAttr(m, J, cn)
	a = m.M
	f = eZ
	goto a8
a9:
	bj = 666
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		cp = 0
		S = cp
		T = f
		U = bj
		V = cp
		W = g
		X = h
		Y = i
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cr + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e1 = m.G32
	if e0 != e1 {
		goto bd
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cs <= ar {
		goto ah
	}
	if ar <= cs>>1 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ct + 1
be:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e2+ar<<2))) = l
p:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		u = g
		v = o
		w = h
		x = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + 1
	u = g
	v = o
	w = h
	x = i
	goto h
bd:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bk = 0
	as = m.Env.PyObject_VectorcallMethod(m, e5, b+112, int32(-2147483646), bk)
	a = m.M
	if as == bk {
		S = bk
		T = f
		U = bj
		V = l
		W = g
		X = h
		Y = i
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto p
ah:
	cu = 0
	e3 = m.Env.PyList_Append(m, f, l)
	a = m.M
	if e3 < cu {
		S = cu
		T = f
		U = bj
		V = l
		W = g
		X = h
		Y = i
		goto b
	}
	goto p
aa:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	q = cY
	j = cZ
	goto o
aT:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bf
	}
	av = 0
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cO + 1
	P = cP
	Q = bo
	goto Z
bg:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cM + 1
bh:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cN {
		P = au
		Q = bn
		goto Z
	}
	cO = cN
	cP = au
	bo = bn
	goto Y
X:
	if O < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e9 = m.G1
	fa = m.G22
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+104371, b)
	a = m.M
	av = 0
	goto l
aS:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 2 {
		goto bg
	}
	O = cJ
	goto X
bi:
	bm = 0
	if O < bm {
		av = bm
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cK = m.G1
	if O == 1 {
		goto bj
	}
	cL = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK + cL
	fd = m.G22
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cK+45284, b+16)
	a = m.M
	av = bm
	goto l
bj:
	cL = 104833
	goto bk
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	fg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	t = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if t == 0 {
		du = 0
		goto S
	}
	R = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if R == 0 {
		du = 1
		goto S
	}
	cU = 0
	fh = m.T0[bp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fi = Fn6023(m, fh, 2)
	a = m.M
	if fi < cU {
		Z = cU
		aa = c
		ab = t
		ac = d
		ad = g
		ae = h
		af = i
		ag = R
		ah = n
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		q = t
		j = R
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		q = t
		j = R
		goto o
	}
	cX = n
	cY = t
	cZ = R
	goto aa
c:
	if L != 0 {
		A = L
		goto ab
	}
	S = 0
	T = c
	U = 663
	V = d
	W = j
	X = q
	Y = c
	goto b
bl:
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c9 != 0 {
		goto bm
	}
	dc = db
bn:
	ft = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	L = ft
	goto c
aW:
	fq = m.G29
	if c7 != fq {
		goto bo
	}
	fH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fr = m.Env.PyFloat_FromDouble(m, base.F64_add(fH, float64(1)))
	a = m.M
	L = fr
	goto c
aX:
	c9 = bq & 2
	da = int32(uint32(bq) >> 3)
	if da == 1 {
		goto bl
	}
	if da != 2 {
		goto bp
	}
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ek = fF<<30 | fG
	if c9 != 0 {
		goto bq
	}
	el = ek
br:
	fl = m.Env.PyLong_FromLongLong(m, el+1)
	a = m.M
	L = fl
	goto c
bp:
	fm = m.G28
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	L = fp
	goto c
bq:
	el = 0 - ek
	goto br
bo:
	fs = m.Env.PyNumber_Add(m, c, K)
	a = m.M
	L = fs
	goto c
bm:
	dc = 0 - db
	goto bn
aY:
	if dg == 0 {
		a9 = A
		ba = cC
		bb = j
		bc = q
		bd = c
		c = a9
		z = ba
		g = bb
		h = bc
		i = bd
		goto aO
	}
	goto a4
a6:
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto E
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du
	dx = m.G1
	if t != 0 {
		goto bs
	}
	dy = 21920
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	fx = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, dx+45284, b+32)
	a = m.M
	bt = t
	bu = bs
	bv = 0
	goto D
bs:
	dy = 104833
	goto bt
}
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, b, ax, dr, W, a3, ay, a4, az, a5, aA, a6, aB, a7, ds, dt int32
	var aC, a8, aD, a9, aE, ba, aF, bb, X, du, dv, dw, dx, dy, bc, bd int32
	var aG, be, aH, dz, bf, bg, aI, D, E, dA, dB, dC, dD, bh, bi, bj int32
	var bk, aJ, dE, c, dF, dG, dH, I, dI, p, bl, bm, dJ, bn, dK, bo int32
	var dL, dM, q, dN, bp, dO, bq, dP, dQ, F, br, bs, bt, bu, dR, dS int32
	var Y, dT, bv, dU, dV, r, dW, bw, dX, bx, dY, dZ, v, by, bz, bA int32
	var bB, bC, bD, bE, bF, f, d0, bG, d1, bH, d2, d3, g, bI, d4, aK int32
	var bJ, d5, J, aL, bK, aM, bL, bM, bN, bO, K, bP, aN, aO, aP, d6 int32
	var d7, aQ, bQ, d8, d9, ea, eb, aR, ec, bR, ed, ee, d, ef, bS, eg int32
	var bT, eh, ei, Z, h, bU, ej, ek, bV, aa, bW, el, em, en, eo, ab int32
	var bX, bY, bZ, b0, b1, b2, ep, eq, er, es, et, b3, eu, ev, L, b4 int32
	var ac, N, b5, b6, b7, b8, ew, ex, i, ey, b9, ez, ca, eA, eB, w int32
	var aS, O, eC, eD, k, cb, cc, eE, eF, cd, ce, cf, eG, ad, aT, cg int32
	var e, aU, eH, ch, ci, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ae, eT, af, aV, cj, o, ck, eU, eV, eW, cl, P, cm, cn, eX, eY int32
	var aW, aX, co, cp, cq, cr, cs, aY, Q, ct, R, cu, cv, cw, cx, ag int32
	var aZ, cy, cz, eZ, cA, e0, cB, e1, e2, s, e3, cC, e4, cD, e5, e6 int32
	var l, cE, cF, cG, e7, e8, ah, cH, a0, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, j, cR, x, G, H, cS, cT, cU, a1, a2, S, ai, aj, cV int32
	var cW, cX, y, z, t, A, cY, cZ, ak, al, am, c0, c1, B, an, c2 int32
	var c3, c4, c5, u, c6, c7, C, n, ao, c8, c9, ap, da, db, aq, dc int32
	var dd, ar, de, df, T, as, e9, fa, fb, at, dg, dh, au, di, dj, av int32
	var dk, dl, aw, dm, dn, do, U, V int32
	var dp, fc, fd int64
	_, _, _ = dw, et, fb
	dq = m.G0
	b = dq - 144
	m.G0 = b
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	ax = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	fc = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	if l3 == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto D
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 69204
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 21920
	du = m.G12
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, X+104287, b+16)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	do = m.G1
	Fn6260(m, do+69106, 167, do+1307)
	a = m.M
	U = 0
	V = b
j:
	m.G0 = V + 144
	return U
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 69204
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 21920
	e9 = m.G12
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, as+104287, b+48)
	a = m.M
	goto h
al:
	T = E + 2
	goto c
am:
	T = E + 3
	goto c
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if aJ == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if dE == 0 {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = m.G5
	I = m.Env.PySlice_New(m, dF, dG, dH)
	a = m.M
	if I == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	p = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bj, I)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if p == 0 {
		goto r
	}
	dJ = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[137])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bo == 0 {
		goto an
	}
	dL = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	q = dL
ao:
	if q != 0 {
		goto ap
	}
	j = 169
a:
	cR = m.G1
	Fn6260(m, cR+69106, j, cR+1307)
	a = m.M
	u = 0
d:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		C = u
		n = b
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		C = u
		n = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = u
	n = b
s:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if ao == 0 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+116))
	if ap == 0 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+120))
	if aq == 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+124))
	if ar == 0 {
		U = C
		V = n
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		U = C
		V = n
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		U = C
		V = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = C
	V = n
	goto j
J:
	bc = 0
	bd = (bc - l2) & 3
	if bd == bc {
		aI = l2
		goto aq
	}
	aG = b + 112 + l2<<2
	be = bd
	aH = l2
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dz == 0 {
		T = aH
		goto c
	}
	bf = aH + 1
	bg = be + -1
	if bg != 0 {
		aG = aG + 4
		be = bg
		aH = bf
		goto ar
	}
	aI = bf
aq:
	if uint32(l2+-1) < 3 {
		goto k
	}
	D = b + 112 + aI<<2
	E = aI
as:
	dA = *(*int32)(unsafe.Add(a, uint32(D)))
	if dA == 0 {
		T = E
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dB != 0 {
		goto at
	}
	T = E + 1
	goto c
ai:
	dx = m.G1
	dy = Fn6365(m, l3, a3, b+80, b+112, l2, W, dx+69204)
	a = m.M
	if dy < 0 {
		goto h
	}
	goto J
D:
	if l2 != 4 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a8 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	goto k
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	ds = m.G1
	dt = Fn6365(m, l3, a3, b+80, b+112, l2, W, ds+69204)
	a = m.M
	if dt < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto J
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	goto E
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	goto F
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	goto G
at:
	dC = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dC == 0 {
		goto al
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dD == 0 {
		goto am
	}
	bh = 4
	bi = E + bh
	if bi != bh {
		D = D + 16
		E = bi
		goto as
	}
	goto k
aC:
	c5 = m.G1
	Fn6260(m, c5+69106, aj, c5+1307)
	a = m.M
	u = 0
	goto d
l:
	if B == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	c4 = m.G1
	Fn6260(m, c4+69106, an, c4+1307)
	a = m.M
	u = 0
	goto d
K:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		B = ak
		an = am
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		B = ak
		an = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	B = ak
	an = am
	goto l
b:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if z == 0 {
		B = y
		an = A
		goto l
	}
	ak = y
	al = z
	am = A
	goto K
x:
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	cX = 0
	if ai == cX {
		goto aC
	}
	y = cX
	z = 0
	t = ai
	A = aj
	goto b
y:
	S = a1
	ai = 0
	aj = a2
	goto x
e:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if G != 0 {
		a1 = G
		a2 = H
		goto y
	}
	cU = m.G1
	Fn6260(m, cU+69106, H, cU+1307)
	a = m.M
	u = 0
	goto d
f:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		u = cO
		goto d
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	u = cQ
	goto d
O:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto f
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if N == 0 {
		goto aD
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[138])))
	i = Fn6256(m, ex)
	a = m.M
	if i != 0 {
		goto aE
	}
	j = 171
	goto a
m:
	N = base.B2i32(0 < ac)
	goto g
z:
	if L == 0 {
		N = aK
		goto g
	}
	if J&2 != 0 {
		goto aF
	}
	b4 = L
aG:
	ac = b4
	goto m
aH:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = eu - ev
	goto z
r:
	b3 = m.G1
	Fn6260(m, b3+69106, 168, b3+1307)
	a = m.M
	C = 0
	n = b
	goto s
H:
	ep = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	eq = m.G1
	er = m.G12
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, eq+61493, b)
	a = m.M
	goto r
an:
	dM = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	q = dM
	goto ao
ap:
	dN = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[139])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bq == 0 {
		goto aI
	}
	dP = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, q, bp)
	a = m.M
	F = dP
aJ:
	if F != 0 {
		goto aK
	}
	x = q
	G = 0
	H = 169
	goto e
aI:
	dQ = m.Env.PyObject_GetAttr(m, q, bp)
	a = m.M
	F = dQ
	goto aJ
aK:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if F != dR {
		goto aL
	}
	dT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[137])))
	if Y == 0 {
		goto aM
	}
	dU = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	r = dU
aN:
	if r != 0 {
		goto aO
	}
	j = 170
	goto a
aL:
	ec = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[140])))
	if Y == 0 {
		goto aP
	}
	ed = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	d = ed
aQ:
	if d != 0 {
		goto aR
	}
	j = 174
	goto a
aM:
	dV = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	r = dV
	goto aN
aO:
	dW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[141])))
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bx == 0 {
		goto aS
	}
	dY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, r, bw)
	a = m.M
	v = dY
aT:
	if v != 0 {
		goto aU
	}
	a1 = r
	a2 = 170
	goto y
aS:
	dZ = m.Env.PyObject_GetAttr(m, r, bw)
	a = m.M
	v = dZ
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bA = 0
	bB = m.Env.PyObject_Size(m, v)
	a = m.M
	if bB == -1 {
		x = v
		G = bA
		H = 170
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bE = 170
	bF = m.Env.PyObject_Size(m, p)
	a = m.M
	if bF == -1 {
		j = bE
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, bF+bB)
	a = m.M
	if f == 0 {
		j = bE
		goto a
	}
	d0 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[142])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bH == 0 {
		goto aV
	}
	d2 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	g = d2
aW:
	bI = 170
	if g == 0 {
		x = f
		G = bA
		H = bI
		goto e
	}
	d4 = m.G5
	if f == d4 {
		goto V
	}
	aK = 0
	if f == g {
		N = aK
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = m.G28
	if bJ != d5 {
		goto aX
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J != aL {
		goto aY
	}
	K = int32(uint32(J) >> 3)
aZ:
	if K == 0 {
		N = aK
		goto g
	}
	if K == 1 {
		goto aH
	}
	bP = K<<2 + 8
	aN = K
	aO = f + bP
	aP = g + bP
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = d6 - d7
	if uint32(aN) < 2 {
		L = aQ
		goto z
	}
	bQ = -4
	if aQ == 0 {
		aN = aN + -1
		aO = aO + bQ
		aP = aP + bQ
		goto a0
	}
	L = aQ
	goto z
aV:
	d3 = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	g = d3
	goto aW
W:
	if 0 <= aR {
		N = aR
		goto g
	}
	x = f
	G = g
	H = bI
	goto e
V:
	ea = m.Env.PyObject_RichCompare(m, f, g, int32(4))
	a = m.M
	eb = Fn6257(m, ea)
	a = m.M
	aR = eb
	goto W
aX:
	d8 = m.G29
	if bJ != d8 {
		goto V
	}
	d9 = Fn6379(m, f, g)
	a = m.M
	aR = d9
	goto W
aY:
	bK = 3
	aM = J & bK
	bL = aL & bK
	if !(uint32(aM) <= uint32(bL)) {
		ac = -1
		goto m
	}
	if !(uint32(bL) <= uint32(aM)) {
		ac = 1
		goto m
	}
	bM = 3
	bN = int32(uint32(J) >> (uint(bM) % 32))
	bO = (bN - int32(uint32(aL)>>(uint(bM)%32))) * (1 - aM)
	if bO != 0 {
		ac = bO
		goto m
	}
	K = bN
	goto aZ
aP:
	ee = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	d = ee
	goto aQ
aR:
	ef = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[137])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bT == 0 {
		goto a1
	}
	eh = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	Z = eh
a2:
	if Z != 0 {
		goto a3
	}
	a1 = d
	a2 = 174
	goto y
a1:
	ei = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	Z = ei
	goto a2
a3:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		x = Z
		G = d
		H = 174
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G32
	if ej != ek {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV <= aa {
		goto X
	}
	if aa <= bV>>1 {
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa + 1
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(el+aa<<2))) = h
n:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto f
	}
	cN = h
	goto O
a5:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), int32(0))
	a = m.M
	if ab != 0 {
		goto a7
	}
	S = d
	ai = h
	aj = 174
	goto x
X:
	em = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= em {
		goto n
	}
	S = d
	ai = h
	aj = 174
	goto x
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto n
aF:
	b4 = 0 - L
	goto aG
aD:
	eZ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[137])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cB == 0 {
		goto a8
	}
	e1 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	s = e1
a9:
	if s != 0 {
		goto ba
	}
	j = 172
	goto a
aE:
	ey = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[142])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if ca == 0 {
		goto bb
	}
	eA = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	w = eA
bc:
	aS = 0
	O = 171
	if w != 0 {
		goto bd
	}
	y = 0
	z = aS
	t = i
	A = O
	goto b
bb:
	eB = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	w = eB
	goto bc
bd:
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[144])))
	k = Fn6377(m, w, eD)
	a = m.M
	if k == 0 {
		y = 0
		z = w
		t = i
		A = O
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G28
	if eE != eF {
		goto be
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if cd <= 1073741823 {
		goto bf
	}
	e = k
A:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G27
	if aU != eH {
		goto bg
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch <= 1073741823 {
		goto bh
	}
	o = e
B:
	ck = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	eW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	P = Fn6378(m, b+80, eW+33, cl<<25>>31+int32(uint32(cl)>>2)&7)
	a = m.M
	if P == 0 {
		y = o
		z = aS
		t = i
		A = O
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G21
	if eX == eY {
		goto bi
	}
	cs = b + 140
	aY = 0
	Q = i
	ct = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	R = Fn6267(m, Q, cs, ct)
	a = m.M
	Fn6246(m, aY)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	ag = 171
	if R == 0 {
		j = ag
		goto a
	}
	aZ = 0
	Fn6301(m, R, aZ, aZ, aZ)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		j = ag
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	if cz != 0 {
		j = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	j = ag
	goto a
ad:
	if 1073741823 < aT {
		e = ad
		goto A
	}
	cg = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		e = ad
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = ad
	goto A
be:
	cf = m.Env.PyNumber_Long(m, k)
	a = m.M
	if cf == 0 {
		y = k
		z = aS
		t = i
		A = O
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = cf
	aT = eG
	goto ad
bf:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	ad = k
	aT = ce
	goto ad
ae:
	if 1073741823 < aV {
		o = af
		goto B
	}
	cj = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		o = af
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = af
	goto B
bg:
	eI = m.G28
	if aU != eI {
		goto bk
	}
	eJ = m.G28
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ae = eL
af:
	if ae != 0 {
		goto bl
	}
	y = 0
	z = e
	t = i
	A = O
	goto b
bh:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	af = e
	aV = ci
	goto ae
bk:
	eM = m.G29
	if aU == eM {
		eN = m.G29
		eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
		eP = m.T0[eO].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eP
		goto af
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[147])))
	eS = m.Env.PyObject_Format(m, e, eR)
	a = m.M
	ae = eS
	goto af
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	af = ae
	aV = eT
	goto ae
bi:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = co + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cp {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cp + 1
bn:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cs = b + 136
	aY = aX
	Q = aW
	ct = 2
	goto bj
a8:
	e2 = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	s = e2
	goto a9
ba:
	e3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[141])))
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cD == 0 {
		goto bo
	}
	e5 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, cC)
	a = m.M
	l = e5
bp:
	if l != 0 {
		goto bq
	}
	ak = 0
	al = s
	am = 172
	goto K
bo:
	e6 = m.Env.PyObject_GetAttr(m, s, cC)
	a = m.M
	l = e6
	goto bp
bq:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cG + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	ah = m.Env.PyObject_VectorcallMethod(m, e8, b+80, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto C
	}
	a0 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		cJ = a0
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI
bs:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ah == 0 {
		j = 172
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto f
	}
	cN = ah
	goto O
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, av, dK, aw, ax, a4, ay, a5, az, a6, aA, a7, dL, dM, a8 int32
	var dN, a9, dO, ba, aa, bb, dP, bc, dQ, bd, ab, dR, aB, dS, aC, ac int32
	var be, bf, ad, bg, aD, aE, aF, bh, aG, bi, dT, bj, dU, bk, aH, dV int32
	var bl, dW, bm, K, dX, bn, bo, dY, dZ, d0, v, G, bp, o, bq, d1 int32
	var d2, L, d3, aI, br, d4, d5, bs, d6, d7, bt, d8, bu, d9, d, bv int32
	var ea, eb, bw, bx, by, ae, ec, bz, aJ, e, aK, af, f, p, ed, ee int32
	var bA, ef, aL, bB, aM, bC, bD, aN, aO, bE, bF, eg, eh, ei, bG, bH int32
	var ej, bI, ek, bJ, el, em, bK, l, bL, en, eo, bM, bN, bO, bP, bQ int32
	var ag, ep, bR, aP, n, ah, q, w, eq, er, bS, es, aQ, bT, aR, bU int32
	var bV, aS, aT, bW, bX, et, eu, ev, bY, bZ, b0, b1, ew, b2, ex, b3 int32
	var ey, ez, b4, b5, aU, b6, b7, eA, eB, b8, eC, eD, u, b9, eE, ca int32
	var eF, cb, eG, eH, cc, cd, ce, cf, eI, cg, eJ, ch, eK, eL, ci, cj int32
	var ck, cl, cm, r, aV, cn, co, cp, cq, eM, eN, z, cr, cs, eO, aW int32
	var eP, eQ, ct, cu, N, O, aX, cv, cw, P, Q, R, aY, aZ, a0, c int32
	var A, cx, cy, eR, eS, cz, cA, cB, eT, eU, eV, eW, eX, cC, B, eY int32
	var eZ, H, cD, cE, e0, e1, cF, cG, cH, cI, e2, e3, I, S, cJ, cK int32
	var ai, e4, e5, cL, cM, cN, cO, e6, e7, s, cP, cQ, a1, T, e8, e9 int32
	var fa, fb, cR, cS, cT, cU, fc, cV, fd, fe, ff, a2, fg, U, a3, cW int32
	var cX, fh, cY, fi, fj, fk, fl, fm, cZ, fn, c0, fo, V, c1, fp, c2 int32
	var aj, fq, fr, c3, c4, fs, ft, t, c5, c6, C, fu, fv, fw, fx, c7 int32
	var c8, c9, da, fy, fz, J, W, db, dc, ak, fA, fB, dd, de, x, y int32
	var g, j, i, h, k, df, dg, dh, di, dj, dk, D, E, F, dl, al int32
	var X, Y, dm, dn, do, dp, am, dq, dr, an, ds, dt, ao, du, dv, ap int32
	var dw, dx, dy, aq, fC, fD, fE, ar, dz, dA, as, dB, dC, at, dD, dE int32
	var au, dF, dG, dH, Z int32
	var dI, fF, fG int64
	_, _, _, _ = dX, d0, eX, fE
	dJ = m.G0
	b = dJ - 128
	m.G0 = b
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	av = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	fF = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fG
	if l3 == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto m
	}
	if aw == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21920
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = K + 5130
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto an
	}
	bo = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+104287, b)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	dH = m.G1
	Fn7685(m, dH+78648, 14, dH+800)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 21920
	fC = m.G12
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aq+104287, b+48)
	a = m.M
	goto m
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bq + 1
ap:
	d1 = m.G5
	if v != d1 {
		d = v
		goto h
	}
	d2 = m.G5
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L != 0 {
		goto aq
	}
	D = d2
	E = 0
	F = 21
c:
	dl = m.G1
	Fn7685(m, dl+78648, F, dl+800)
	a = m.M
	al = D
	X = 0
	Y = E
ar:
	if Y == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		Z = X
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		Z = X
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		Z = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = X
	goto g
B:
	aC = 0
	switch l2 + -2 {
	case 0:
		aD = aC
		aE = aC
		goto I
	case 1:
		bf = aC
		goto J
	case 2:
		goto as
	default:
		goto ak
	}
C:
	dL = m.G1
	dM = Fn7775(m, l3, l1+l2<<2, b+80, b+112, l2, aw, dL+80351)
	a = m.M
	if dM < 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 != 0 {
		aa = a8
		goto at
	}
	dN = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a9 {
		goto au
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a9 + 1
au:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	aa = ba
at:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb != 0 {
		ab = bb
		goto av
	}
	dP = m.G9
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bc {
		goto aw
	}
	dQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bc + 1
aw:
	bd = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	ab = bd
av:
	if 1 < uint32(l2) {
		v = aa
		G = ab
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dR == 0 {
		dy = l2
		goto G
	}
	aB = l2 + 1
	if aB == 2 {
		v = aa
		G = ab
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+112+aB<<2)))
	if dS == 0 {
		dy = aB
		goto G
	}
	v = aa
	G = ab
	goto e
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	goto C
E:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	goto D
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	goto E
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto F
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if aD != 0 {
		aH = aD
		goto aD
	}
	dT = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bj {
		goto aE
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bj + 1
aE:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	aH = bk
aD:
	if aE != 0 {
		v = aH
		G = aE
		goto e
	}
	dV = m.G9
	bl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bl {
		goto aF
	}
	dW = m.G9
	*(*int32)(unsafe.Add(a, uint32(dW))) = bl + 1
aF:
	bm = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	v = aH
	G = bm
	goto e
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bg {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bg + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	aD = ad
	aE = bf
	goto I
as:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bf = ac
	goto J
al:
	bn = K + 5883
	goto am
an:
	bo = 2
	goto ao
h:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G32
	if bv == ea {
		goto aI
	}
	eb = m.G31
	if bv != eb {
		goto aJ
	}
aI:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		e = d
		aK = bw
		af = bw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
	by = 0
	e = d
	aK = by
	af = by
K:
	f = 0
	p = aK
d:
	if af != 0 {
		goto aK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G32
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != ee {
		goto aL
	}
	if bA <= p {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ef+p<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bB < 1073741824 {
		bD = bB
		aN = aL
		goto L
	}
	aO = aL
M:
	c = aO
	A = p + 1
aM:
	if f == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[152])))
	if eS == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+56))
	if cA == 0 {
		goto aN
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB != 0 {
		goto aO
	}
aN:
	eT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eT
	eU = m.G1
	eV = m.G12
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+61493, b+32)
	a = m.M
	cC = 0
	g = cC
	j = c
	i = e
	h = cC
	k = 24
a:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if h == 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto w
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	D = d
	E = j
	F = k
	goto c
aq:
	d3 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[153])))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		bs = aI
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[153])))
	bs = d5
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	d7 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bt {
		d = L
		goto h
	}
	d8 = m.G5
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = bu
	if bu != 0 {
		d = L
		goto h
	}
	d9 = m.G5
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	d = L
	goto h
aJ:
	ae = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ae == 0 {
		D = d
		E = 0
		F = 23
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	if bz != 0 {
		e = ae
		aK = -1
		af = bz
		goto K
	}
	aJ = 0
	g = aJ
	j = aJ
	i = ae
	h = aJ
	k = 23
	goto a
b:
	g = 0
	j = c
	i = e
	h = x
	k = y
	goto a
aQ:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[154])))
	J = Fn7776(m, fz)
	a = m.M
	if J == 0 {
		x = T
		y = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	W = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if W == 0 {
		g = J
		j = c
		i = e
		h = T
		k = C
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	ak = 0
	fA = m.G40
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	Fn7717(m, fB, W, ak)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		x = ak
		y = C
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		x = ak
		y = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = 0
	j = c
	i = e
	h = ak
	k = C
	goto a
x:
	g = 0
	j = f
	i = aY
	h = aZ
	k = a0
	goto a
i:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[155])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+76))
	if bJ == 0 {
		goto aR
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, o, bI, bp)
	a = m.M
	bK = el
aS:
	if 0 <= bK {
		goto aT
	}
	D = d
	E = f
	F = 27
	goto c
aK:
	bE = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE != 0 {
		c = bE
		A = p
		goto aM
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto i
	}
	eg = m.G23
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = Fn7718(m, bF, eh)
	a = m.M
	if ei != 0 {
		goto aU
	}
	aY = e
	aZ = 0
	a0 = 23
	goto x
L:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
	aO = aN
	goto M
aL:
	if bA <= p {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		aO = aM
		goto M
	}
	bD = bC
	aN = aM
	goto L
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aR:
	em = m.Env.PyObject_SetAttr(m, o, bI, bp)
	a = m.M
	bK = em
	goto aS
aT:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		D = d
		E = f
		F = 28
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = m.G32
	if bL == en {
		goto aV
	}
	eo = m.G31
	if bL != eo {
		goto aW
	}
aV:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		aP = bM
		n = d
		ah = bM
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
	bO = 0
	aP = bO
	n = d
	ah = bO
R:
	q = 0
	w = aP
S:
	if ah != 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	er = m.G32
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eq != er {
		goto aY
	}
	if bS <= w {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(es+w<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bT < 1073741824 {
		bV = bT
		aS = aQ
		goto T
	}
	aT = aQ
U:
	r = aT
	aV = w + 1
aZ:
	if q == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cp + 1
a0:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	z = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if z != 0 {
		goto a1
	}
	N = 0
	O = r
W:
	aX = 28
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		P = N
		Q = n
		R = aX
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		P = N
		Q = n
		R = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = N
	Q = n
	R = aX
k:
	g = P
	j = f
	i = l
	h = Q
	k = R
	goto a
aW:
	bP = 28
	bQ = 0
	ag = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ag == 0 {
		g = bQ
		j = f
		i = l
		h = 0
		k = bP
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	if bR == 0 {
		P = bQ
		Q = ag
		R = bP
		goto k
	}
	aP = -1
	n = ag
	ah = bR
	goto R
a2:
	N = z
	O = r
	goto W
a3:
	P = aU
	Q = n
	R = 28
	goto k
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[153])))
	b8 = m.Env.PySequence_Contains(m, d, eB)
	a = m.M
	if 0 <= b8 {
		goto a5
	}
	D = d
	E = f
	F = 29
	goto c
a6:
	aU = 0
	if q == aU {
		goto a3
	}
	N = aU
	O = q
	goto W
j:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if q == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	ew = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[157])))
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if b3 == 0 {
		goto a7
	}
	ey = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, o, b2, l)
	a = m.M
	b4 = ey
a8:
	b5 = 0
	if b5 <= b4 {
		goto a4
	}
	aY = l
	aZ = b5
	a0 = 28
	goto x
aX:
	bW = m.T0[ah].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bW != 0 {
		r = bW
		aV = w
		goto aZ
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto j
	}
	et = m.G23
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn7718(m, bX, eu)
	a = m.M
	if ev == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bV + 1
	aT = aS
	goto U
aY:
	if bS <= w {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n+16+w<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		aT = aR
		goto U
	}
	bV = bU
	aS = aR
	goto T
a7:
	ez = m.Env.PyObject_SetAttr(m, o, b2, l)
	a = m.M
	b4 = ez
	goto a8
a5:
	eC = m.G10
	eD = m.G9
	if b8 == 1 {
		goto a9
	}
	u = eC
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
bb:
	eE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[158])))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eF)+76))
	if cb == 0 {
		goto bc
	}
	eG = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, o, ca, u)
	a = m.M
	cc = eG
bd:
	cd = 0
	if cd <= cc {
		goto be
	}
	aY = u
	aZ = cd
	a0 = 29
	goto x
a9:
	u = eD
	goto ba
bc:
	eH = m.Env.PyObject_SetAttr(m, o, ca, u)
	a = m.M
	cc = eH
	goto bd
be:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	eI = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[159])))
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	if ch == 0 {
		goto bf
	}
	eK = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, o, cg, G)
	a = m.M
	ci = eK
bg:
	if 0 <= ci {
		goto bh
	}
	D = d
	E = f
	F = 30
	goto c
bf:
	eL = m.Env.PyObject_SetAttr(m, o, cg, G)
	a = m.M
	ci = eL
	goto bg
bh:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		cm = cj
		goto bi
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	cm = cl
bi:
	al = d
	X = cm
	Y = f
	goto ar
a1:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if !(eO <= aW) {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW + 1
		eP = *(*int32)(unsafe.Add(a, uint32(l)+12))
		*(*int32)(unsafe.Add(a, uint32(eP+aW<<2))) = z
		q = r
		w = aV
		goto S
	}
	eQ = m.Env.PyList_Append(m, l, z)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	if eQ == 0 {
		q = r
		w = aV
		goto S
	}
	goto a2
N:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bj:
	cO = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, e7, b+80, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	a1 = 25
	T = 0
	if s == T {
		x = T
		y = a1
		goto b
	}
	e8 = m.G9
	if s == e8 {
		goto ac
	}
	e9 = m.G10
	if s == e9 {
		goto ac
	}
	fa = m.G5
	if s != fa {
		goto bk
	}
ac:
	fb = m.G9
	cS = base.B2i32(s == fb)
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if cS == 0 {
		f = c
		p = A
		goto d
	}
	fc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[153])))
	if c == cV {
		f = c
		p = A
		goto d
	}
	fd = m.G5
	if c != fd {
		goto bm
	}
	aj = 1
A:
	fq = m.G1
	if aj == 0 {
		f = c
		p = A
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[152])))
	if fr == 0 {
		f = c
		p = A
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bn:
	c4 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	t = m.Env.PyObject_VectorcallMethod(m, ft, b+80, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	C = 26
	if t == 0 {
		x = T
		y = C
		goto b
	}
	fu = m.G9
	if t == fu {
		goto af
	}
	fv = m.G10
	if t == fv {
		goto af
	}
	fw = m.G5
	if t != fw {
		goto bo
	}
af:
	fx = m.G9
	c8 = base.B2i32(t == fx)
bp:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	if c8 != 0 {
		f = c
		p = A
		goto d
	}
	goto aQ
aO:
	B = 24
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[162])))
	H = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	if H == 0 {
		cD = 0
		g = cD
		j = c
		i = e
		h = cD
		k = B
		goto a
	}
	cE = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[153])))
	cF = m.Env.PySequence_Contains(m, H, e1)
	a = m.M
	if cF < cE {
		g = cE
		j = c
		i = e
		h = H
		k = B
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if cF == 0 {
		goto N
	}
	cI = 0
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[154])))
	I = Fn7776(m, e3)
	a = m.M
	if I == 0 {
		g = cI
		j = c
		i = e
		h = 0
		k = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	S = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if S == 0 {
		g = cI
		j = c
		i = e
		h = I
		k = B
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ai = 0
	e4 = m.G40
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	Fn7717(m, e5, S, ai)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		x = ai
		y = B
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		x = ai
		y = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = ai
	y = B
	goto b
bk:
	cR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cR {
		cS = cR
		goto bl
	}
	g = s
	j = c
	i = e
	h = 0
	k = a1
	goto a
bm:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = m.G27
	if fe != ff {
		goto bq
	}
	a2 = 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg != a2 {
		aj = a2
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = U & 32
	cW = int32(uint32(U)>>2) & 7
	if cW == 1 {
		goto br
	}
	if cW != 2 {
		goto bs
	}
	if a3 == 0 {
		goto bt
	}
	if U&64 != 0 {
		goto bu
	}
	cX = 28
bv:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+cX))))
	V = fh
l:
	if V == 42 {
		f = c
		p = A
		goto d
	}
	aj = a2
	goto A
bq:
	c1 = 0
	fp = m.Env.PyObject_RichCompare(m, c, cV, int32(3))
	a = m.M
	c2 = Fn7777(m, fp)
	a = m.M
	if c1 <= c2 {
		aj = c2
		goto A
	}
	g = c1
	j = c
	i = e
	h = 0
	k = a1
	goto a
bs:
	if a3 == 0 {
		goto bw
	}
	if U&64 != 0 {
		goto bx
	}
	cZ = 28
by:
	c0 = c + cZ
bz:
	fo = *(*int32)(unsafe.Add(a, uint32(c0)))
	V = fo
	goto l
bt:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	V = fm
	goto l
br:
	if a3 == 0 {
		goto bA
	}
	if U&64 != 0 {
		goto bB
	}
	cY = 28
bC:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c+cY))))
	V = fi
	goto l
bu:
	cX = 20
	goto bv
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	V = fk
	goto l
bB:
	cY = 20
	goto bC
bw:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = fn
	goto bz
bx:
	cZ = 20
	goto by
bo:
	c7 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bp
	}
	g = t
	j = c
	i = e
	h = 0
	k = C
	goto a
}
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, ep, b, e, eq, er, bw, es, et, eu, aS, bx, ev, q, Q, s int32
	var aT, aU, by, ew, ex, ey, ez, bz, aV, eA, bA, eB, eC, K, bB, eD int32
	var eE, eF, bC, bD, eG, bE, aW, eH, bF, eI, eJ, L, bG, eK, eL, eM int32
	var bH, bI, eN, eO, aX, aY, bJ, bK, bL, bM, R, bN, W, bO, X, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, aZ, bZ, b0, ay, b1, b2, b3 int32
	var Y, eP, eQ, eR, eS, b4, b5, a0, b6, eT, v, x, b7, b8, a1, b9 int32
	var eU, eV, eW, ca, cb, eX, eY, eZ, cc, e0, e1, e2, e3, e4, e5, a2 int32
	var a3, cd, ce, cf, cg, ch, S, ci, Z, aa, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, a4, ct, cu, e6, e7, a5, cv, e8, z, ab, A, a6 int32
	var cw, e9, fa, fb, fc, cx, a7, fd, cy, fe, ff, w, fg, fh, cz, cA int32
	var cB, fi, a8, az, cC, B, cD, fj, fk, fl, cE, cF, fm, fn, a9, ba int32
	var cG, cH, cI, cJ, cK, cL, ac, bb, ad, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, bc, cU, cV, fo, cW, fp, cX, bd, be, cY, aA, T, fq, fr, fs int32
	var ft, cZ, c0, N, c1, fu, c2, bf, fv, c3, fw, fx, U, c4, fy, fz int32
	var ae, c5, c6, c7, c8, c9, da, db, dc, fA, aB, dd, de, fB, df, fC int32
	var dg, t, fD, dh, bg, fE, di, fF, fG, r, dj, fH, fI, fJ, fK, dk int32
	var fL, aC, bh, dl, dm, dn, do, af, fM, dp, bi, bj, bk, fN, fO, bl int32
	var dq, fP, fQ, fR, bm, fS, fT, fU, bn, fV, fW, V, dr, ag, ds, dt int32
	var du, dv, bo, dw, dx, bp, dy, fX, u, ah, y, ai, dz, dA, fY, fZ int32
	var f0, dB, f1, f2, f3, f4, dC, f5, f6, f7, f8, f9, ga, aj, ak, dD int32
	var dE, bq, br, dF, dG, aD, C, O, aE, al, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, bs, dR, dS, aF, dT, dU, am, an, ao, ap, aq, ar int32
	var as, at, dV, dW, aG, au, av, dX, dY, dZ, d0, gb, aH, aI, aJ, aK int32
	var d1, aL, aM, aN, aO, aP, aQ, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, bt, bu, bv, ed, h, i, j, k, l, n, o, p, ee, ef int32
	var D, E, F, G, H, I, J, eg, eh, ei, ej, ek, el, c, f, d int32
	var g, gc, em, aw, aR, P, gd, en, eo int32
	ax = 0
	ep = m.G0
	b = ep - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eq {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	default:
		en = b
		eo = ax
	}
ap:
	m.G0 = en + 16
	return eo
d:
	gd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	en = P
	eo = gd
	goto ap
g:
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = -1
	Fn8118(m, aw)
	a = m.M
	P = aR
	goto d
a:
	gc = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gc == 0 {
		aw = c
		aR = d
		goto g
	}
	Fn8346(m, 0)
	a = m.M
	em = m.G1
	Fn8105(m, em+59593, g, em+1715)
	a = m.M
	aw = c
	aR = d
	goto g
e:
	if H == 0 {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eg {
		goto k
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eh
	if eh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if J == 0 {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ei {
		goto l
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if I == 0 {
		c = D
		f = E
		d = F
		g = G
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		c = D
		f = E
		d = F
		g = G
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		c = D
		f = E
		d = F
		g = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = D
	f = E
	d = F
	g = G
	goto a
b:
	if l == 0 {
		D = h
		E = i
		F = j
		G = k
		H = n
		I = o
		J = p
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		D = h
		E = i
		F = j
		G = k
		H = n
		I = o
		J = p
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		D = h
		E = i
		F = j
		G = k
		H = n
		I = o
		J = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = h
	E = i
	F = j
	G = k
	H = n
	I = o
	J = p
	goto e
m:
	ed = 0
	h = l0
	i = l1
	j = b
	k = bt
	l = bu
	n = bv
	o = ed
	p = ed
	goto b
B:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	h = d4
	i = d5
	j = d7
	k = d9
	l = ea
	n = eb
	o = ec
	p = d6
	goto b
C:
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d2 {
		h = l0
		i = l1
		j = b
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		goto b
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d3
	if d3 != 0 {
		h = l0
		i = l1
		j = b
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		goto b
	}
	d4 = l0
	d5 = l1
	d6 = aQ
	d7 = b
	d8 = aL
	d9 = aM
	ea = aN
	eb = aO
	ec = aP
	goto B
h:
	d1 = 0
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
	aP = d1
	aQ = d1
	goto C
c:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		aw = l0
		aR = b
		goto g
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = d0 + 1
	aw = l0
	aR = b
	goto g
D:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto c
i:
	dX = 468
	if z == 0 {
		h = l0
		i = l1
		j = b
		k = dX
		l = A
		n = ab
		o = au
		p = av
		goto b
	}
	aL = z
	aM = dX
	aN = A
	aO = ab
	aP = au
	aQ = av
	goto C
E:
	au = a6
	av = 0
	goto i
n:
	cY = l2
	aA = bd
	T = be
o:
	switch aA {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = 0
	T = fS
	goto o
F:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eP = m.G9
	if Y == eP {
		goto G
	}
	eQ = m.G10
	if Y == eQ {
		goto G
	}
	eR = m.G5
	if Y != eR {
		goto as
	}
G:
	eS = m.G9
	b5 = base.B2i32(Y == eS)
at:
	if b5 == 0 {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b6 {
		v = a0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b6 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = eT
av:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto aw
	}
	b7 = 0
	D = l0
	E = l1
	F = b
	G = 466
	H = v
	I = b7
	J = b7
	goto e
ao:
	if l2 != 0 {
		goto ax
	}
	c = l0
	f = l1
	d = b
	g = 474
	goto a
an:
	if l2 != 0 {
		goto ay
	}
	c = l0
	f = l1
	d = b
	g = 472
	goto a
am:
	if l2 != 0 {
		goto c
	}
	c = l0
	f = l1
	d = b
	g = 468
	goto a
al:
	if l2 != 0 {
		goto c
	}
	c = l0
	f = l1
	d = b
	g = 466
	goto a
ak:
	if l2 != 0 {
		goto F
	}
	c = l0
	f = l1
	d = b
	g = 464
	goto a
aj:
	er = m.G5
	if l2 == er {
		goto az
	}
	bw = 458
	if l2 == 0 {
		c = l0
		f = l1
		d = b
		g = bw
		goto a
	}
	es = m.G1
	et = m.G12
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+57674)
	a = m.M
	c = l0
	f = l1
	d = b
	g = bw
	goto a
az:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bx {
		q = aS
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx + 1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+24))
	q = ev
aA:
	Q = 464
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		aT = 0
		h = l0
		i = l1
		j = b
		k = Q
		l = q
		n = aT
		o = aT
		p = aT
		goto b
	}
	aU = 0
	by = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	ex = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[164])))
	ey = m.Env.PyDict_SetItem(m, s, ew, ex)
	a = m.M
	if !(aU <= ey) {
		h = l0
		i = l1
		j = b
		k = Q
		l = q
		n = s
		o = aU
		p = 0
		goto b
	}
	ez = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[165])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bA == 0 {
		goto aB
	}
	eB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aV, bz)
	a = m.M
	K = eB
aC:
	if K != 0 {
		goto aD
	}
	h = l0
	i = l1
	j = b
	k = Q
	l = q
	n = s
	o = aU
	p = 0
	goto b
aB:
	eC = m.Env.PyObject_GetAttr(m, aV, bz)
	a = m.M
	K = eC
	goto aC
aD:
	bB = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[166])))
	eF = m.Env.PyDict_SetItem(m, s, eE, K)
	a = m.M
	if eF < bB {
		h = l0
		i = l1
		j = b
		k = Q
		l = q
		n = s
		o = bB
		p = K
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	eG = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[167])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bF == 0 {
		goto aE
	}
	eI = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aW, bE)
	a = m.M
	L = eI
aF:
	if L == 0 {
		bt = Q
		bu = q
		bv = s
		goto m
	}
	bG = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[168])))
	eM = m.Env.PyDict_SetItem(m, s, eL, L)
	a = m.M
	if eM < bG {
		h = l0
		i = l1
		j = b
		k = Q
		l = q
		n = s
		o = bG
		p = L
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eO = m.G21
	if eN == eO {
		goto aG
	}
	R = 0
	bN = -2147483647
	W = q
	bO = b + 8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	X = Fn8096(m, W, bO, bN)
	a = m.M
	if R == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	bV = 464
	if X == 0 {
		c = l0
		f = l1
		d = b
		g = bV
		goto a
	}
	bW = Fn8345(m, l0, X, b+12)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if bW == 1 {
		goto aI
	}
	if bW != 0 {
		c = l0
		f = l1
		d = b
		g = bV
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto F
aE:
	eJ = m.Env.PyObject_GetAttr(m, aW, bE)
	a = m.M
	L = eJ
	goto aF
aG:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	R = aY
	bN = 2
	W = aX
	bO = b + 4
	goto aH
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
ay:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + 1
aL:
	bd = 1
	be = ax
	goto n
ax:
	bd = 2
	be = ax
	goto n
as:
	b4 = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= b4 {
		b5 = b4
		goto at
	}
	c = l0
	f = l1
	d = b
	g = 465
	goto a
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e7 = m.G5
	if e6 != e7 {
		goto aM
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cv {
		z = a5
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cv + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z = e8
aN:
	ab = 0
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == ab {
		au = ab
		av = ab
		goto i
	}
	a6 = 0
	cw = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[163])))
	fa = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[169])))
	fb = m.Env.PyDict_SetItem(m, A, e9, fa)
	a = m.M
	if fb < a6 {
		goto E
	}
	fc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[170])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cy == 0 {
		goto aO
	}
	fe = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a7, cx)
	a = m.M
	w = fe
aP:
	if w == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fh = m.G27
	if fg != fh {
		goto aQ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if cz <= 1073741823 {
		goto aR
	}
	B = w
r:
	cD = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[170])))
	fl = m.Env.PyDict_SetItem(m, A, fk, B)
	a = m.M
	if cD <= fl {
		goto aS
	}
	au = B
	av = cD
	goto i
aw:
	b8 = 0
	a1 = 466
	b9 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163])))
	eV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[171])))
	eW = m.Env.PyDict_SetItem(m, x, eU, eV)
	a = m.M
	if eW < b8 {
		aH = x
		aI = a1
		aJ = b8
		aK = v
		goto h
	}
	ca = 0
	cb = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[172])))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[173])))
	eZ = m.Env.PyDict_SetItem(m, x, eX, eY)
	a = m.M
	if eZ < ca {
		aH = x
		aI = a1
		aJ = ca
		aK = v
		goto h
	}
	cc = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[174])))
	e2 = m.G10
	e3 = m.Env.PyDict_SetItem(m, x, e1, e2)
	a = m.M
	if e3 < cc {
		aH = x
		aI = a1
		aJ = cc
		aK = v
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e5 = m.G21
	if e4 == e5 {
		goto aT
	}
	ch = -2147483647
	S = 0
	ci = b + 8
	Z = v
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aa = Fn8096(m, Z, ci, ch)
	a = m.M
	if S == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	cp = 466
	if aa == 0 {
		c = l0
		f = l1
		d = b
		g = cp
		goto a
	}
	cq = Fn8345(m, l0, aa, b+12)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	if cq == 1 {
		goto aV
	}
	if cq != 0 {
		c = l0
		f = l1
		d = b
		g = cp
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cu
	if cu != 0 {
		goto c
	}
	dY = a4
	goto D
aT:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ce {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ce + 1
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ch = 2
	S = a3
	ci = b + 4
	Z = a2
	goto aU
aV:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
aM:
	fo = m.G9
	cW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < cW {
		goto aY
	}
	fp = m.G9
	*(*int32)(unsafe.Add(a, uint32(fp))) = cW + 1
aY:
	cX = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cX
	bd = 0
	be = cX
	goto n
aO:
	ff = m.Env.PyObject_GetAttr(m, a7, cx)
	a = m.M
	w = ff
	goto aP
S:
	if 1073741823 < a8 {
		B = az
		goto r
	}
	cC = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		B = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = az
	goto r
aQ:
	cB = m.Env.PyObject_Str(m, w)
	a = m.M
	if cB == 0 {
		au = a6
		av = w
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = fi
	az = cB
	goto S
aR:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	a8 = cA
	az = w
	goto S
aS:
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	fm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fn = m.G21
	if fm == fn {
		goto aZ
	}
	cK = -2147483647
	cL = b + 8
	ac = z
	bb = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	ad = Fn8096(m, ac, cL, cK)
	a = m.M
	Fn8067(m, bb)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	cQ = 468
	if ad == 0 {
		c = l0
		f = l1
		d = b
		g = cQ
		goto a
	}
	cR = Fn8345(m, l0, ad, b+12)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	if cR == 1 {
		goto a1
	}
	if cR != 0 {
		c = l0
		f = l1
		d = b
		g = cQ
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cV
	if cV == 0 {
		dY = bc
		goto D
	}
	goto c
aZ:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cG + 1
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH + 1
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	cK = 2
	cL = b + 4
	ac = a9
	bb = ba
	goto a0
a1:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
t:
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dV <= 1073741823 {
		goto a4
	}
	h = l0
	i = l1
	j = b
	k = ar
	l = as
	n = at
	o = 0
	p = 0
	goto b
j:
	if am == 0 {
		bt = an
		bu = ao
		bv = ap
		goto m
	}
	aq = am
	ar = an
	as = ao
	at = ap
	goto t
a5:
	cY = fA
	aA = 1
	goto o
f:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	dw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dy {
		u = bp
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dy + 1
	fX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	u = fX
a6:
	ah = 474
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto a7
	}
	ai = 0
	if u == ai {
		bt = ah
		bu = ai
		bv = ai
		goto m
	}
	aq = u
	ar = ah
	as = ai
	at = ai
	goto t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		ag = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dr + 1
	ag = V
	goto f
v:
	fW = m.G10
	V = fW
	goto u
w:
	fV = m.G9
	if bn == 0 {
		V = fV
		goto u
	}
	goto v
a8:
	fT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bn = fT - fU
	goto w
ar:
	fB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cY
	Fn8067(m, fB)
	a = m.M
	df = 473
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dg = m.Env.PyObject_Size(m, fC)
	a = m.M
	if dg == -1 {
		c = l0
		f = l1
		d = b
		g = df
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, dg)
	a = m.M
	if t == 0 {
		c = l0
		f = l1
		d = b
		g = df
		goto a
	}
	fD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[175])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if di == 0 {
		goto a9
	}
	fF = m.T0[di].(func(*base.Module, int32, int32) int32)(m, bg, dh)
	a = m.M
	r = fF
ba:
	if r != 0 {
		goto bb
	}
	dj = 0
	aq = t
	ar = 473
	as = dj
	at = dj
	goto t
aq:
	fq = m.G9
	if T == fq {
		goto ab
	}
	fr = m.G10
	if T == fr {
		goto ab
	}
	fs = m.G5
	if T != fs {
		goto bc
	}
ab:
	ft = m.G9
	c0 = base.B2i32(T == ft)
bd:
	if c0 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = c1 + 1
be:
	fu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if c3 == 0 {
		goto bf
	}
	fw = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, bf, c2)
	a = m.M
	U = fw
bg:
	if U != 0 {
		goto bh
	}
	c4 = 0
	aH = N
	aI = 472
	aJ = c4
	aK = c4
	goto h
bf:
	fx = m.Env.PyObject_GetAttr(m, bf, c2)
	a = m.M
	U = fx
	goto bg
bi:
	c = l0
	f = l1
	d = b
	g = 471
	goto a
bc:
	cZ = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if cZ < 0 {
		goto bi
	}
	c0 = cZ
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	ae = m.Env.PyObject_VectorcallMethod(m, fz, b+4, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	c9 = 472
	if ae == 0 {
		c = l0
		f = l1
		d = b
		g = c9
		goto a
	}
	da = Fn8345(m, l0, ae, b+12)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if da == 1 {
		goto bj
	}
	if da != 0 {
		c = l0
		f = l1
		d = b
		g = c9
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto a5
bj:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
a9:
	fG = m.Env.PyObject_GetAttr(m, bg, dh)
	a = m.M
	r = fG
	goto ba
bb:
	fH = m.G5
	if t != fH {
		goto bk
	}
	fI = m.G5
	fJ = m.G9
	if r == fI {
		ag = fJ
		goto f
	}
bl:
	fQ = m.Env.PyObject_RichCompare(m, t, r, int32(2))
	a = m.M
	bm = fQ
bm:
	if bm != 0 {
		ag = bm
		goto f
	}
	am = t
	an = 473
	ao = r
	ap = 0
	goto j
bn:
	fR = Fn8392(m, t, r)
	a = m.M
	bm = fR
	goto bm
bk:
	fK = m.G9
	if t == r {
		ag = fK
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fL = m.G28
	if dk != fL {
		goto bo
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aC != bh {
		goto bp
	}
	af = int32(uint32(aC) >> 3)
bq:
	fM = m.G9
	if af == 0 {
		V = fM
		goto u
	}
	if af == 1 {
		goto a8
	}
	dp = af<<2 + 8
	bi = r + dp
	bj = af
	bk = t + dp
br:
	fN = *(*int32)(unsafe.Add(a, uint32(bk)))
	fO = *(*int32)(unsafe.Add(a, uint32(bi)))
	bl = fN - fO
	if uint32(bj) < 2 {
		bn = bl
		goto w
	}
	dq = -4
	if bl == 0 {
		bi = bi + dq
		bj = bj + -1
		bk = bk + dq
		goto br
	}
	bn = bl
	goto w
bo:
	fP = m.G29
	if dk == fP {
		goto bn
	}
	goto bl
bp:
	dl = 3
	dm = aC & dl
	if dm != bh&dl {
		goto v
	}
	dn = 3
	do = int32(uint32(aC) >> (uint(dn) % 32))
	if base.B2i32(do-int32(uint32(bh)>>(uint(dn)%32)) != 0)&base.B2i32(dm != 1) != 0 {
		goto v
	}
	af = do
	goto bq
a7:
	dz = 0
	dA = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[163])))
	fZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[171])))
	f0 = m.Env.PyDict_SetItem(m, y, fY, fZ)
	a = m.M
	if f0 < dz {
		am = u
		an = ah
		ao = dz
		ap = y
		goto j
	}
	dB = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[172])))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f4 = m.Env.PyDict_SetItem(m, y, f2, f3)
	a = m.M
	if f4 < dB {
		am = u
		an = ah
		ao = dB
		ap = y
		goto j
	}
	dC = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[174])))
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f8 = m.Env.PyDict_SetItem(m, y, f6, f7)
	a = m.M
	if f8 < dC {
		am = u
		an = ah
		ao = dC
		ap = y
		goto j
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ga = m.G21
	if f9 == ga {
		goto bs
	}
	aD = -2147483647
	C = 0
	O = u
	aE = b + 8
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	al = Fn8096(m, O, aE, aD)
	a = m.M
	if C == 0 {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	dN = 474
	if al == 0 {
		c = l0
		f = l1
		d = b
		g = dN
		goto a
	}
	dO = Fn8345(m, l0, al, b+12)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	if dO == 1 {
		goto bt
	}
	if dO != 0 {
		c = l0
		f = l1
		d = b
		g = dN
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = 2
	goto o
bs:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dD + 1
bu:
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE + 1
bv:
	bq = 2
	br = b + 4
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		aD = bq
		C = ak
		O = aj
		aE = br
		goto y
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		aD = bq
		C = ak
		O = aj
		aE = br
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aD = bq
	C = ak
	O = aj
	aE = br
	goto y
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dT {
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
a4:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dW
	aG = 0
	if dW != 0 {
		h = l0
		i = l1
		j = b
		k = ar
		l = as
		n = at
		o = aG
		p = aG
		goto b
	}
	d4 = l0
	d5 = l1
	d6 = aG
	d7 = b
	d8 = aq
	d9 = ar
	ea = as
	eb = at
	ec = aG
	goto B
}
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ab, b, ac, q, r, u, ad, ae, f, j, af, ag, ah, k, v int32
	var d, ai, w, aj, x, ak, l, al, am, an, y, z, ao, c, A, ap int32
	var B, aq, C, ar, as, e, D, at, g, E, au, av, h, F, G, H int32
	var I, J, K, L, N, aw, ax, n, o, O, P, Q, s, R, S, T int32
	var U, V, W, X, i, Y, Z, aa, p int32
	var ay int64
	_, _ = ah, an
	t = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 73961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104287, b)
	a = m.M
b:
	aa = m.G1
	Fn9652(m, aa+73932, 155, aa+2501)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
i:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	ap = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if C == 0 {
		goto s
	}
	ar = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	e = ar
t:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	g = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	if g == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
u:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[182])))
	h = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483646), g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[183])))
	n = m.Env.PyUnicode_Join(m, ax, h)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto v
	}
	if 1073741823 < o {
		i = n
		goto e
	}
	O = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		i = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = n
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		p = i
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		p = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = i
	goto d
w:
	ao = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ao
	goto i
x:
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
c:
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if x == 0 {
		goto w
	}
	ak = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = ak
	goto i
g:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	d = k
	goto c
h:
	ad = m.G1
	ae = Fn9778(m, l3, l1+l2<<2, b+64, b+60, l2, q, ad+73961)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+104287, b+32)
	a = m.M
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
a:
	X = m.G1
	Fn9652(m, X+73932, 156, X+2501)
	a = m.M
	i = 0
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	e = as
	goto t
o:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	s = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		S = s
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R
z:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto a
	}
	W = e
	goto o
v:
	if 1073741823 < o {
		goto a
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P == 0 {
		W = h
		goto o
	}
	goto a
	goto a
}
func Fn12440(m *base.Module, l0 int32) int32 {
	a := m.M
	var df, d, dg, aV, dh, di, dj, aW, aX, Z, am, aY, aZ, a0, a1, a2 int32
	var a3, an, dk, dl, dm, dn, ao, a4, ap, a5, do, a6, aq, dp, a7, dq int32
	var a8, a9, ba, bb, bc, bd, be, ar, g, L, bf, bg, as, dr, ds, I int32
	var aa, t, dt, du, bh, bi, dv, bj, bk, at, N, dw, dx, au, ab, av int32
	var aw, ac, ad, ax, ay, ae, az, dy, dz, bl, bm, af, dA, ag, bn, bo int32
	var dB, bp, bq, aA, ah, br, dC, bs, bt, aB, aC, bu, bv, bw, bx, by int32
	var aD, o, bz, dD, dE, dF, bA, dG, bB, p, dH, bC, dI, bD, dJ, bE int32
	var dK, bF, dL, bG, dM, bH, dN, bI, dO, bJ, dP, bK, dQ, dR, bL, O int32
	var bM, bN, bO, bP, dS, dT, bQ, dU, dV, bR, dW, P, Q, bS, bT, bU int32
	var bV, bW, dX, bX, dY, dZ, aE, d0, bY, d1, d2, d3, aF, d4, d5, d6 int32
	var d7, aG, d8, d9, bZ, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var aH, J, b0, b1, el, em, en, b2, b3, aI, aJ, R, eo, ep, eq, er int32
	var u, es, b4, et, eu, ev, b5, b6, aK, S, ew, ex, ey, ez, v, eA int32
	var b7, eB, eC, eD, b8, b9, aL, aM, eE, ca, eF, e, w, eG, eH, eI int32
	var eJ, eK, eL, eM, cb, x, eN, eO, eP, cc, eQ, eR, cd, ce, cf, cg int32
	var ch, ai, T, eS, eT, eU, eV, s, eW, eX, eY, eZ, ci, e0, e1, cj int32
	var ck, cl, cm, aN, aO, U, e2, e3, e4, e5, y, cn, e6, z, co, cp int32
	var e7, e8, e9, cq, fa, fb, cr, cs, ct, cu, cv, fc, fd, cw, fe, A int32
	var ff, aP, cx, fg, fh, fi, cy, cz, cA, cB, fj, fk, cC, f, cD, aj int32
	var h, cE, cF, q, aQ, cG, fl, fm, r, fn, fo, cH, cI, fp, fq, B int32
	var fr, cJ, fs, ft, fu, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT int32
	var fv, fw, fx, cU, cV, C, D, E, cW, i, j, k, l, n, cX, cY int32
	var V, W, X, Y, cZ, c0, F, G, H, c1, c2, ak, c3, c4, c5, fy int32
	var fz, fA, aR, aS, c6, c7, c8, c9, b, c, fB, da, fC, fD, aT, db int32
	var al, fE, dc, dd, fF, fG, fH, fI, fJ, fK, de, aU int32
	_, _, _, _, _, _, _ = do, es, eA, eW, e6, ff, fr
	df = m.G0
	d = df - 256
	m.G0 = d
	dg = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[184])))
	if aV == 0 {
		goto I
	}
	if aV != l0 {
		goto J
	}
	aU = 0
i:
	m.G0 = d + 256
	return aU
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
K:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[184]))) = l0
	Z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[185]))) = Z
	am = 0
	if Z != 0 {
		goto L
	}
	b = am
	c = 1
a:
	fB = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[184])))
	if da == 0 {
		goto M
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[185])))
	if b^1|base.B2i32(fD == 0) != 0 {
		al = da
		goto N
	}
	aT = m.G1
	Fn12457(m, aT+37523, c, aT+1960)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[184])))
	if db == 0 {
		goto d
	}
	al = db
N:
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[184]))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[184])))
	if fK != 0 {
		goto O
	}
	de = -1
P:
	aU = de
	goto i
J:
	dh = m.G1
	di = m.G6
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+101560)
	a = m.M
	aU = -1
	goto i
L:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + 1
Q:
	aZ = m.G1
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[186]))) = a0
	if a0 == 0 {
		b = am
		c = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[187]))) = a2
	if a2 == 0 {
		b = am
		c = 1
		goto a
	}
	a3 = 0
	an = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[184])))
	dl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[186])))
	dm = m.Env.PyObject_SetAttrString(m, dk, an+84169, dl)
	a = m.M
	if !(a3 <= dm) {
		b = a3
		c = 1
		goto a
	}
	dn = m.G7
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	if ao&-65536 == 51314688 {
		goto R
	}
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ao) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ao)>>(uint(a4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap + 37528
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap + 46433
	a5 = d + 48
	do = m.Env.PyOS_snprintf(m, a5, int32(200), ap+68343, d+a4)
	a = m.M
	a6 = 1
	aq = 0
	dp = m.Env.PyErr_WarnEx(m, aq, a5, a6)
	a = m.M
	if dp < aq {
		b = aq
		c = a6
		goto a
	}
R:
	a7 = 0
	dq = m.G1
	a8 = m.Env.PyTuple_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[188]))) = a8
	if a8 == 0 {
		b = a7
		c = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+104833, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[189]))) = bb
	if bb == 0 {
		b = a9
		c = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+104833, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[190]))) = be
	if be == 0 {
		b = bc
		c = 1
		goto a
	}
	ar = 0
	g = m.Env.PyBytes_FromStringAndSize(m, ar, int32(1861))
	a = m.M
	if g == ar {
		b = ar
		c = 1
		goto a
	}
	L = g + 16
	bf = 0
	bg = bf
	as = bf
S:
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+671408+as))))
	I = bg
	aa = ds | 65280
	t = as + 1
T:
	if aa&1 == 0 {
		goto U
	}
	dt = m.G1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+671408+t))))
	*(*uint8)(unsafe.Add(a, uint32(L+I))) = uint8(du)
	bh = 1
	ac = I + bh
	ad = t + bh
V:
	if 1861 <= uint32(ac) {
		goto W
	}
	if aa&512 == 0 {
		bg = ac
		as = ad
		goto S
	}
	I = ac
	aa = int32(uint32(aa) >> 1)
	t = ad
	goto T
W:
	if ad != 1536 {
		goto X
	}
	ax = 0
	ay = ax
	ae = ax
	az = ax
Y:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+670896+ae))))
	bl = dz & 63
	bm = 0
	af = m.Env.PyUnicode_DecodeUTF8(m, L+ay, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = af
	if af == bm {
		ag = af
		goto j
	}
	if uint32(az) < 17 {
		ag = af
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ag = dA
j:
	if ag != 0 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	b = 0
	c = 1
	goto a
U:
	bi = t + 2
	dv = m.G1
	bj = dv + 671408 + t
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	at = bk & 255
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if bk <= -1 {
		goto aa
	}
	au = bi
	ab = N
	av = at
l:
	aw = ab + 3
	if aw == 0 {
		goto ab
	}
	base.MemoryCopy(m, L+I, L+(I-(av+ab))+-3, aw)
ab:
	ac = aw + I
	ad = au
	goto V
aa:
	if !(base.I32_extend8_s(N) < 0) {
		au = bi
		ab = N & 31
		av = N<<2&384 + at
		goto l
	}
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+671408+t+2))))
	au = t + 3
	ab = dx
	av = N<<7&16256 + at
	goto l
m:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = c8
	c = c9
	goto a
X:
	fy = m.G1
	fz = m.G6
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+67512)
	a = m.M
	aR = 0
	aS = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		b = aR
		c = aS
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		b = aR
		c = aS
		goto a
	}
	c8 = aR
	c9 = aS
	goto m
ac:
	aA = bp
	ah = -40
ad:
	br = m.G1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(br+671360+ah+40))))
	bs = dC & 511
	bt = m.Env.PyBytes_FromStringAndSize(m, L+aA, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br+984260+ah+648))) = bt
	if bt != 0 {
		goto ae
	}
	aB = 0
	aC = 1
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		b = aB
		c = aC
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv == 0 {
		c8 = aB
		c9 = aC
		goto m
	}
	b = aB
	c = aC
	goto a
Z:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB+984260+ae+144))) = ag
	bp = ay + bl
	bq = az + 1
	if bq != 116 {
		ay = bp
		ae = ae + 4
		az = bq
		goto Y
	}
	goto ac
af:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aD = 144
ag:
	o = 0
	bz = 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD+984260+aD)))
	dF = m.Env.PyObject_Hash(m, dE)
	a = m.M
	if dF == -1 {
		b = o
		c = bz
		goto a
	}
	bA = aD + 4
	if bA != 648 {
		aD = bA
		goto ag
	}
	dG = m.G1
	bB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[191]))) = bB
	if bB == 0 {
		b = o
		c = bz
		goto a
	}
	p = 1
	dH = m.G1
	bC = m.Env.PyLong_FromLong(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[192]))) = bC
	if bC == 0 {
		b = o
		c = p
		goto a
	}
	dI = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[193]))) = bD
	if bD == 0 {
		b = o
		c = p
		goto a
	}
	dJ = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[194]))) = bE
	if bE == 0 {
		b = o
		c = p
		goto a
	}
	dK = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[195]))) = bF
	if bF == 0 {
		b = o
		c = p
		goto a
	}
	dL = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[196]))) = bG
	if bG == 0 {
		b = o
		c = p
		goto a
	}
	dM = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[197]))) = bH
	if bH == 0 {
		b = o
		c = p
		goto a
	}
	dN = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[198]))) = bI
	if bI == 0 {
		b = o
		c = p
		goto a
	}
	dO = m.G1
	bJ = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[199]))) = bJ
	if bJ == 0 {
		b = o
		c = p
		goto a
	}
	dP = m.G1
	bK = m.Env.PyLong_FromLong(m, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[200]))) = bK
	if bK == 0 {
		b = o
		c = p
		goto a
	}
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto b
	}
	dR = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	bL = 1
	O = m.Env.PyTuple_Pack(m, bL, d)
	a = m.M
	if O == 0 {
		goto ah
	}
	bM = m.G1
	bN = Fn12441(m, 0, bM+868416, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[201]))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		bQ = bN
		goto ai
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[201])))
	bQ = dT
ai:
	if bQ != 0 {
		goto o
	}
ah:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto o
	}
	b = 1
	c = bL
	goto a
ae:
	bw = ah + 4
	if bw != 0 {
		aA = aA + bs
		ah = bw
		goto ad
	}
	goto af
b:
	c5 = 1
	b = c5
	c = c5
	goto a
o:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV != 0 {
		goto b
	}
	bR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bR == 0 {
		goto f
	}
	dW = m.G1
	P = m.Env.PyUnicode_FromStringAndSize(m, dW+94257, int32(9))
	a = m.M
	if P == 0 {
		goto f
	}
	Q = m.Env.PyObject_GetItem(m, bR, P)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto f
	}
	bU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if bU == -1 {
		goto f
	}
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[202]))) = bU
ak:
	aE = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[201])))
	bY = Fn12441(m, d0, aE+868504, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[203]))) = bY
	if bY != 0 {
		goto al
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto b
	}
al:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[204])))
	if d3 == 0 {
		goto am
	}
	aF = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[184])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[205])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[206])))
	d7 = m.Env.PyObject_SetAttr(m, d4, d5, d6)
	a = m.M
	if d7 < 0 {
		goto b
	}
am:
	aG = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aG == 0 {
		goto b
	}
	d8 = m.G1
	d9 = m.Env.PyDict_GetItemString(m, aG, d8+37528)
	a = m.M
	if d9 != 0 {
		goto an
	}
	bZ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[184])))
	eb = m.Env.PyDict_SetItemString(m, aG, bZ+37528, ea)
	a = m.M
	if eb < 0 {
		goto b
	}
an:
	ec = Fn12442(m)
	a = m.M
	if ec < 0 {
		goto b
	}
	ed = Fn12443(m)
	a = m.M
	if ed < 0 {
		goto b
	}
	ee = Fn12444(m)
	a = m.M
	if ee < 0 {
		goto b
	}
	ef = Fn12445(m)
	a = m.M
	if ef < 0 {
		goto b
	}
	eg = Fn12446(m)
	a = m.M
	if eg < 0 {
		goto b
	}
	eh = Fn12447(m)
	a = m.M
	if eh < 0 {
		goto b
	}
	ei = Fn12448(m)
	a = m.M
	if ei < 0 {
		goto b
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[207])))
	aH = 0
	J = Fn12449(m, ek, aH, aH)
	a = m.M
	if J == aH {
		goto b
	}
	b0 = 0
	b1 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[185])))
	em = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[207])))
	en = m.Env.PyDict_SetItem(m, el, em, J)
	a = m.M
	if b0 <= en {
		goto ao
	}
	C = J
	D = 1
	E = b0
e:
	cW = 0
	i = C
	j = cW
	k = D
	l = E
	n = cW
c:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto r
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if l == 0 {
		F = j
		G = k
		H = n
		goto g
	}
	V = j
	W = k
	X = l
	Y = n
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		F = V
		G = W
		H = Y
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		F = V
		G = W
		H = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = V
	G = W
	H = Y
g:
	if F == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ak = 1
	if H == 0 {
		b = ak
		c = G
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		b = ak
		c = G
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		b = ak
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	b = ak
	c = G
	goto a
f:
	bX = 1
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[202]))) = bX
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto ak
	}
	b = 1
	c = bX
	goto a
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	aI = 1
	aJ = 0
	R = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[208])))
	ep = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[209])))
	eq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	er = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	u = Fn12450(m, R+868352, aJ, eo, aJ, ep, eq, er)
	a = m.M
	if u == 0 {
		b = aI
		c = 4
		goto a
	}
	es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	b4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[185])))
	eu = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[208])))
	ev = m.Env.PyDict_SetItem(m, et, eu, u)
	a = m.M
	if !(0 <= ev) {
		C = u
		D = 4
		E = aJ
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aK = 0
	S = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[211])))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	ey = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
	v = Fn12450(m, S+868368, aK, ew, aK, ex, ey, ez)
	a = m.M
	if v == 0 {
		b = aI
		c = 32
		goto a
	}
	eA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	b7 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[185])))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[211])))
	eD = m.Env.PyDict_SetItem(m, eB, eC, v)
	a = m.M
	if !(0 <= eD) {
		C = v
		D = 32
		E = aK
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	aL = 0
	aM = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[213])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[209])))
	e = Fn12451(m, aL, eE, ca, ca, eF, aL)
	a = m.M
	if e == 0 {
		b = aI
		c = 135
		goto a
	}
	w = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eM
	cb = 136
	x = Fn12452(m, d+48, 7)
	a = m.M
	if x == 0 {
		C = e
		D = cb
		E = aL
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eO = m.G11
	eP = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[221])))
	if eN != eO {
		goto ap
	}
	eQ = m.Env.PyDict_SetItem(m, e, cc, x)
	a = m.M
	cd = eQ
aq:
	ce = 0
	if ce <= cd {
		goto ar
	}
	i = e
	j = ce
	k = cb
	l = x
	n = 0
	goto c
ap:
	eR = m.Env.PyObject_SetItem(m, e, cc, x)
	a = m.M
	cd = eR
	goto aq
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto w
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	ch = 146
	ai = 0
	T = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[209])))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[185])))
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	s = Fn12450(m, T+868384, ai, eS, ai, eT, eU, eV)
	a = m.M
	if s == ai {
		C = e
		D = ch
		E = ai
		goto e
	}
	eW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eY = m.G11
	eZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[224])))
	if eX != eY {
		goto as
	}
	e0 = m.Env.PyDict_SetItem(m, e, ci, s)
	a = m.M
	cj = e0
at:
	ck = 0
	if ck <= cj {
		goto au
	}
	i = e
	j = ck
	k = ch
	l = s
	n = 0
	goto c
as:
	e1 = m.Env.PyObject_SetItem(m, e, ci, s)
	a = m.M
	cj = e1
	goto at
au:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aN = 150
	aO = 0
	U = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[225])))
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[209])))
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	e5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[226])))
	y = Fn12450(m, U+868400, 2, e2, aO, e3, e4, e5)
	a = m.M
	if y == 0 {
		cn = 0
		i = e
		j = aO
		k = aN
		l = cn
		n = cn
		goto c
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	z = Fn12453(m, y)
	a = m.M
	if z == 0 {
		i = e
		j = aO
		k = aN
		l = y
		n = 0
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G11
	e9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[227])))
	if e7 != e8 {
		goto av
	}
	fa = m.Env.PyDict_SetItem(m, e, cq, z)
	a = m.M
	cr = fa
aw:
	cs = 0
	if cs <= cr {
		goto ax
	}
	i = e
	j = z
	k = aN
	l = cs
	n = 0
	goto c
av:
	fb = m.Env.PyObject_SetItem(m, e, cq, z)
	a = m.M
	cr = fb
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	cv = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[188])))
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[213])))
	cw = 135
	fe = m.G8
	A = Fn12454(m, fe, fd, fc, e)
	a = m.M
	if A == 0 {
		C = e
		D = cw
		E = 0
		goto e
	}
	ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	aP = 0
	cx = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[185])))
	fh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[213])))
	fi = m.Env.PyDict_SetItem(m, fg, fh, A)
	a = m.M
	if !(aP <= fi) {
		i = e
		j = A
		k = cw
		l = 0
		n = aP
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	fj = m.G34
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fk
	cC = 1
	f = m.Env.PyTuple_FromArray(m, d+48, cC)
	a = m.M
	if f == 0 {
		b = cC
		c = 171
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cD + 1
ay:
	aj = 171
	h = Fn12455(m, f)
	a = m.M
	if h == 0 {
		i = f
		j = f
		k = aj
		l = 0
		n = aP
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	q = Fn12456(m, h)
	a = m.M
	if q == 0 {
		C = f
		D = aj
		E = h
		goto e
	}
	aQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[228])))
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[209])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[229])))
	r = Fn12451(m, q, h, cG, cG, fl, fm)
	a = m.M
	if r == 0 {
		i = f
		j = q
		k = aj
		l = h
		n = 0
		goto c
	}
	if h == f {
		goto az
	}
	fn = m.G1
	fo = m.Env.PyDict_SetItemString(m, r, fn+84701, f)
	a = m.M
	if fo < 0 {
		i = f
		j = q
		k = aj
		l = h
		n = r
		goto c
	}
az:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[228])))
	B = Fn12454(m, q, fq, h, r)
	a = m.M
	if B == 0 {
		V = q
		W = 171
		X = h
		Y = r
		goto s
	}
	fr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cJ = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[185])))
	ft = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[228])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, B)
	a = m.M
	if !(0 <= fu) {
		i = B
		j = q
		k = 171
		l = h
		n = r
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto E
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		goto b
	}
	cS = 0
	cT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[185])))
	fw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[230])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, K)
	a = m.M
	if !(cS <= fx) {
		V = cS
		W = 1
		X = K
		Y = 0
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto d
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
M:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = m.G3
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetString(m, fI, fG+37523)
	a = m.M
	goto d
O:
	de = 0
	goto P
}
