//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p78"
	"unsafe"
)

func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20458, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fi = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 9911
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	br = L + 4913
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
	bt = L + 21592
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, L+102398, b)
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
	Fn359(m, dQ+9884, 608, dQ+2146)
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
	Fn359(m, dn+9884, I, dn+2146)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[3])))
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
	dU = Fn490(m, l3, l1+l2<<2, b+80, j, b+72, l2, aG, dT+9911, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 9911
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 102944
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+102398, b+48)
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
	br = L + 5666
	goto ap
aq:
	bs = 1
	goto ar
as:
	bt = L + 102944
	goto at
aw:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	d9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 16104
	ee = m.G4
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, by+102649, b+32)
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
	en = Fn502(m, D, bJ, b+104, b+100, b+108, bK)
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
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[5])))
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
	es = m.G23
	if n == es {
		goto Q
	}
	et = m.G24
	if n == et {
		goto Q
	}
	eu = m.G5
	if n != eu {
		goto aP
	}
Q:
	ev = m.G23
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[6])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[6])))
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
	N = Fn504(m, j, F)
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
	eh = m.G9
	ei = m.G1
	if bz == eh {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[7])))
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
	ek = m.G29
	if bG == ek {
		goto V
	}
	el = m.G12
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
	ap = Fn517(m, eR+861068, f, j)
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
	O = Fn504(m, j, t)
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
	cg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[8])))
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
	eK = m.G23
	if o == eK {
		goto Y
	}
	eL = m.G24
	if o == eL {
		goto Y
	}
	eM = m.G5
	if o != eM {
		goto a5
	}
Y:
	eN = m.G23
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[9])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[11])))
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
	eY = m.G28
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	cH = 0
	as = Fn345(m, G, aq, ar, cH)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[10])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[11])))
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
	fc = m.G28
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	c0 = 0
	ab = Fn345(m, H, at, au, c0)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[14])))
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
	Fn359(m, dc+9884, 629, dc+2146)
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
	eU = m.G17
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cC, eV)
	a = m.M
	if eW != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto w
ah:
	aT = Fn362(m, aS)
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
	S = Fn515(m, j)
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
	e8 = m.G17
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cV, e9)
	a = m.M
	if fa != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto z
ak:
	aY = Fn362(m, aX)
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
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bn, e1, aJ, b2, bo, b3, bp, b4, bq, b5, br, b6, bs, e2 int32
	var e3, bt, b7, bu, b8, bv, b9, bw, ca, aK, e4, e5, e6, bx, e7, e8 int32
	var cb, cc, by, cd, bz, e9, ce, cf, bA, O, P, fa, fb, fc, fd, cg int32
	var ch, c, e, ci, bB, fe, ff, d, cj, ck, cl, fg, fh, cm, cn, aL int32
	var co, fi, bC, aM, cp, fj, bD, aN, cq, fk, cr, bE, cs, ct, ah, fl int32
	var fm, fn, fo, cu, cv, fp, fq, fr, aO, cw, aP, cx, aQ, cy, bF, cz int32
	var bG, cA, cB, cC, cD, ai, aj, ak, al, cE, cF, f, cG, cH, fs, ft int32
	var am, Q, bH, fu, cI, x, fv, R, fw, an, cJ, fx, fy, s, cK, cL int32
	var cM, cN, cO, cP, cQ, g, j, k, l, cR, fz, fA, fB, fC, cS, cT int32
	var S, cU, bI, cV, cW, cX, bJ, q, cY, fD, fE, cZ, fF, fG, fH, t int32
	var y, c0, fI, fJ, c1, fK, fL, fM, h, c2, fN, fO, c3, fP, fQ, fR int32
	var i, c4, c5, c6, fS, fT, c7, fU, fV, fW, n, c8, fX, fY, c9, fZ int32
	var f0, f1, r, da, f2, f3, db, f4, f5, f6, u, dc, f7, f8, dd, f9 int32
	var ga, gb, z, gc, gd, bK, bL, de, df, dg, dh, di, T, dj, A, ge int32
	var B, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, o, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, aR, aS, aT, aU, ea, eb, gf, gg, gh, gi int32
	var gj, p, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var ec, ed, U, V, v, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ee, ef, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, eg int32
	var eh, aD, C, D, E, a8, F, G, H, aE, aF, aG, I, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, b1, a9, ba, bb int32
	var bc, bd, ex, ey, J, K, L, N, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, w, be, eI, eJ, bf, eK, eL, bg, eM, eN, bh, eO, eP, aH, bi int32
	var gk, gl, gm, bj, eQ, eR, bk, eS, eT, bl, eU, eV, bm, eW, eX, eY int32
	var aI int32
	var eZ, gn, gp int64
	_, _, _, _, _ = e6, fo, fr, gj, gm
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	bn = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	gn = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	if l3 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto F
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 41915
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 21592
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+102398, b+48)
	a = m.M
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	eY = m.G1
	Fn632(m, eY+41887, 288, eY+1605)
	a = m.M
	aI = 0
d:
	m.G0 = b + 176
	return aI
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eR
	if eR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 41915
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 21592
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, bi+102398, b+80)
	a = m.M
	goto b
aj:
	aH = P + 2
	goto a
ak:
	aH = P + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ff, b+128, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if d == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G29
	if cl == fg {
		goto am
	}
	fh = m.G12
	if cl != fh {
		goto an
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 4 {
		ah = cm
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < co {
		bC = cn
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = fi
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cp {
		bD = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cp + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = fj
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		cr = bD
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = fk
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs <= 1073741823 {
		bG = bE
		cA = cs
		cB = aL
		cC = aM
		cD = aN
		goto L
	}
	ai = bE
	aj = aL
	ak = aM
	al = aN
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = ai
		j = aj
		k = ak
		l = al
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cM = ai
		cN = d
		cO = aj
		cP = ak
		cQ = al
		goto N
	}
	g = ai
	j = aj
	k = ak
	l = al
g:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
ar:
	fz = m.G23
	if g == fz {
		goto O
	}
	fA = m.G24
	if g == fA {
		goto O
	}
	fB = m.G5
	if g != fB {
		goto as
	}
O:
	fC = m.G23
	cU = base.B2i32(g == fC)
at:
	if cU == 0 {
		goto au
	}
	bI = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cV < 1073741824 {
		cX = cV
		bJ = bI
		goto P
	}
	q = bI
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G9
	fE = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[19])))
	if cY == fD {
		goto av
	}
	fF = m.G33
	if cY != fF {
		goto aw
	}
av:
	fG = Fn798(m, c, cZ)
	a = m.M
	t = fG
ax:
	if t != 0 {
		goto ay
	}
	y = 0
	U = k
	V = e
	v = q
	W = y
	X = y
	Y = y
	Z = 298
	aa = y
	ab = y
	ac = y
	ad = g
	ae = l
	af = j
	ag = y
h:
	if v == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if V == 0 {
		aD = U
		C = W
		D = X
		E = Y
		a8 = Z
		F = aa
		G = ab
		H = ac
		aE = ad
		aF = ae
		aG = af
		I = ag
		goto p
	}
	aV = U
	aW = V
	aX = W
	aY = X
	aZ = Y
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
	a6 = af
	a7 = ag
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aD = aV
	C = aX
	D = aY
	E = aZ
	a8 = a0
	F = a1
	G = a2
	H = a3
	aE = a4
	aF = a5
	aG = a6
	I = a7
p:
	if I == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ew = m.G1
	Fn632(m, ew+41887, a8, ew+1605)
	a = m.M
	b1 = 0
	if aG == b1 {
		J = aD
		K = b1
		L = aE
		N = aF
		goto x
	}
	a9 = aD
	ba = b1
	bb = aE
	bc = aF
	bd = aG
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	J = a9
	K = ba
	L = bb
	N = bc
x:
	if J == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eB {
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eC
	if eC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if L == 0 {
		w = K
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eD {
		w = K
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eE
	if eE != 0 {
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = K
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bh == 0 {
		aI = w
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eO {
		aI = w
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eP
	if eP != 0 {
		aI = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = w
	goto d
R:
	cb = 0
	cc = (cb - l2) & 3
	if cc == cb {
		bA = l2
		goto aB
	}
	by = b + 112 + l2<<2
	cd = cc
	bz = l2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if e9 == 0 {
		aH = bz
		goto a
	}
	ce = bz + 1
	cf = cd + -1
	if cf != 0 {
		by = by + 4
		cd = cf
		bz = ce
		goto aC
	}
	bA = ce
aB:
	if uint32(l2+-1) < 3 {
		goto e
	}
	O = b + 112 + bA<<2
	P = bA
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if fa == 0 {
		aH = P
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fb != 0 {
		goto aE
	}
	aH = P + 1
	goto a
ag:
	bx = 0
	e7 = m.G1
	e8 = Fn760(m, l3, b2, b+128, bx, b+112, l2, aJ, e7+41915, bx)
	a = m.M
	if e8 < bx {
		goto b
	}
	goto R
F:
	if l2 != 4 {
		goto ai
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ca + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = 0
	e2 = m.G1
	e3 = Fn760(m, l3, b2, b+128, bs, b+112, l2, aJ, e2+41915, bs)
	a = m.M
	if e3 < bs {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto R
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	goto G
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	goto H
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	goto I
aE:
	fc = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fc == 0 {
		goto aj
	}
	fd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fd == 0 {
		goto ak
	}
	cg = 4
	ch = P + cg
	if ch != cg {
		O = O + 16
		P = ch
		goto aD
	}
	goto e
f:
	eH = m.G1
	Fn632(m, eH+41887, 294, eH+1605)
	a = m.M
	w = 0
	goto i
j:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
D:
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	U = ao
	V = ap
	v = aq
	W = ar
	X = as
	Y = at
	Z = au
	aa = av
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	goto h
S:
	if b0 == 0 {
		U = bM
		V = bN
		v = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = bT
		ab = bU
		ac = bV
		ad = bW
		ae = bX
		af = bY
		ag = bZ
		goto h
	}
	ao = bM
	ap = bN
	aq = bO
	ar = bP
	as = bQ
	at = bR
	au = bS
	av = bT
	aw = bU
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	goto D
k:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gf = Fn778(m)
	a = m.M
	if gf != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	gg = m.G1
	gh = m.G35
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+44210, b+32)
	a = m.M
aN:
	p = 0
	bM = p
	bN = aS
	bO = aU
	bP = p
	bQ = p
	bR = p
	bS = 294
	bT = p
	bU = p
	bV = p
	bW = p
	bX = p
	bY = p
	bZ = 0
	b0 = Q
	goto S
N:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	g = cM
	j = cO
	k = cP
	l = cQ
	goto g
an:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	Q = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Q != 0 {
		goto aO
	}
	bH = 0
	aR = bH
	aS = bH
	aT = fs + 21592
	aU = bH
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cA + 1
	ai = bG
	aj = cB
	ak = cC
	al = cD
	goto M
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx + 1
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cy + 1
aS:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= cz {
		ai = bF
		aj = aO
		ak = aP
		al = aQ
		goto M
	}
	bG = bF
	cA = cz
	cB = aO
	cC = aP
	cD = aQ
	goto L
K:
	if ah < 5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	fl = m.G1
	fm = m.G35
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+102482, b)
	a = m.M
	goto j
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct == 4 {
		goto aP
	}
	ah = ct
	goto K
aT:
	if ah < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cu = m.G1
	if ah == 1 {
		goto aU
	}
	cv = 21592
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	fp = m.G35
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cu+44210, b+16)
	a = m.M
	goto j
aU:
	cv = 102944
	goto aV
aO:
	fu = m.G1
	cI = 0
	x = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aR = 1
		aS = cI
		aT = fu + 102944
		aU = 0
		goto k
	}
	fv = m.G1
	R = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aR = 2
		aS = cI
		aT = fv + 21592
		aU = x
		goto k
	}
	fw = m.G1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if an == 0 {
		aR = 3
		aS = R
		aT = fw + 21592
		aU = x
		goto k
	}
	cJ = 0
	fx = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fy = Fn781(m, fx, 4)
	a = m.M
	if !(cJ <= fy) {
		s = 0
		ao = s
		ap = R
		aq = x
		ar = f
		as = cJ
		at = s
		au = 294
		av = s
		aw = s
		ax = s
		ay = s
		az = s
		aA = s
		aB = an
		aC = Q
		goto D
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cM = an
	cN = f
	cO = Q
	cP = x
	cQ = R
	goto N
as:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cS <= cT {
		cU = cT
		goto at
	}
	S = 0
	aV = k
	aW = e
	aX = cS
	aY = S
	aZ = S
	a0 = 297
	a1 = S
	a2 = S
	a3 = S
	a4 = g
	a5 = l
	a6 = j
	a7 = S
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
	q = bJ
	goto Q
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cW {
		q = bB
		goto Q
	}
	cX = cW
	bJ = bB
	goto P
aw:
	fH = m.Env.PyObject_GetItem(m, c, cZ)
	a = m.M
	t = fH
	goto ax
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G9
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[20])))
	if c0 == fI {
		goto aW
	}
	fK = m.G33
	if c0 != fK {
		goto aX
	}
aW:
	fL = Fn798(m, c, c1)
	a = m.M
	h = fL
aY:
	if h != 0 {
		goto aZ
	}
	c4 = 0
	c5 = 299
a0:
	dS = c4
	dT = 0
	dU = c5
a1:
	dV = dS
	dW = dT
	dX = 0
	dY = dU
a2:
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = 0
a3:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = 0
a4:
	ao = k
	ap = e
	aq = q
	ar = d4
	as = d5
	at = d6
	au = d7
	av = d8
	aw = d9
	ax = 0
	ay = g
	az = l
	aA = j
	aB = 0
	aC = t
	goto D
aX:
	fM = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	h = fM
	goto aY
a5:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G9
	fT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[21])))
	if c6 == fS {
		goto a6
	}
	fU = m.G33
	if c6 != fU {
		goto a7
	}
a6:
	fV = Fn798(m, c, c7)
	a = m.M
	n = fV
a8:
	if n != 0 {
		goto a9
	}
	dS = h
	dT = i
	dU = 304
	goto a1
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = m.G9
	fO = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[22])))
	if c2 == fN {
		goto ba
	}
	fP = m.G33
	if c2 != fP {
		goto bb
	}
ba:
	fQ = Fn798(m, c, c3)
	a = m.M
	i = fQ
bc:
	if i != 0 {
		goto a5
	}
	c4 = h
	c5 = 300
	goto a0
bb:
	fR = m.Env.PyObject_GetItem(m, c, c3)
	a = m.M
	i = fR
	goto bc
a7:
	fW = m.Env.PyObject_GetItem(m, c, c7)
	a = m.M
	n = fW
	goto a8
a9:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G9
	fY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[23])))
	if c8 == fX {
		goto bd
	}
	fZ = m.G33
	if c8 != fZ {
		goto be
	}
bd:
	f0 = Fn798(m, c, c9)
	a = m.M
	r = f0
bf:
	if r != 0 {
		goto bg
	}
	dV = h
	dW = i
	dX = n
	dY = 305
	goto a2
be:
	f1 = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	r = f1
	goto bf
bg:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = m.G9
	f3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[24])))
	if da == f2 {
		goto bh
	}
	f4 = m.G33
	if da != f4 {
		goto bi
	}
bh:
	f5 = Fn798(m, c, db)
	a = m.M
	u = f5
bj:
	if u != 0 {
		goto bk
	}
	dZ = h
	d0 = i
	d1 = n
	d2 = 306
	d3 = r
	goto a3
bi:
	f6 = m.Env.PyObject_GetItem(m, c, db)
	a = m.M
	u = f6
	goto bj
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = m.G9
	f8 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[25])))
	if dc == f7 {
		goto bl
	}
	f9 = m.G33
	if dc != f9 {
		goto bm
	}
bl:
	ga = Fn798(m, c, dd)
	a = m.M
	z = ga
bn:
	if z != 0 {
		goto bo
	}
	d4 = h
	d5 = i
	d6 = n
	d7 = 307
	d8 = r
	d9 = u
	goto a4
bm:
	gb = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	z = gb
	goto bn
bo:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G28
	if gc == gd {
		goto bp
	}
	di = b + 128 | 4
	T = e
	dj = -2147483647
	A = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ge = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[26])))
	if B != 0 {
		goto br
	}
	dI = T
	dJ = q
	dK = h
	dL = i
	dM = n
	dN = r
	dO = u
	dP = z
	dQ = A
	dR = t
bs:
	bM = k
	bN = dI
	bO = dJ
	bP = dK
	bQ = dL
	bR = dM
	bS = 296
	bT = dN
	bU = dO
	bV = dP
	bW = g
	bX = l
	bY = j
	bZ = dQ
	b0 = dR
	goto S
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < de {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = de + 1
bt:
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto V
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	di = b + 128
	T = bK
	dj = 2
	A = bL
	goto bq
bv:
	a9 = k
	ba = dl
	bb = g
	bc = l
	bd = j
	goto aA
br:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dk + 1
bw:
	dl = m.Env.PyObject_Vectorcall(m, T, di, dj, B)
	a = m.M
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if dl != 0 {
		goto bv
	}
	o = 0
	dI = o
	dJ = o
	dK = o
	dL = o
	dM = o
	dN = o
	dO = o
	dP = o
	dQ = o
	dR = o
	goto bs
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	fy = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 68900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 102944
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ak+102398, b)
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
	Fn956(m, bk+68881, 655, bk+2608)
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
	Fn956(m, dJ+68881, n, dJ+2608)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[29])))
	g = Fn942(m, d7, aF, aF)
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
	dX = Fn1096(m, l3, l1+l2<<2, b+64, b+56, l2, aA, dW+68900)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 68900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 102944
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+102398, b+32)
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
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[31])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[32])))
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
	em = m.G23
	if e == em {
		goto M
	}
	en = m.G24
	if e == en {
		goto M
	}
	eo = m.G5
	if e != eo {
		goto aJ
	}
M:
	ep = m.G23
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
	aG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	bz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bz {
		q = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[33])))
	q = es
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[34])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[35])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[36])))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[36])))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39])))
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
	eA = m.G17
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
	bL = Fn959(m, aI)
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
	eF = m.G17
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bO, eG)
	a = m.M
	if eH == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bP = Fn959(m, aJ)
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
	eK = m.G17
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bS, eL)
	a = m.M
	if eM == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bT = Fn959(m, aK)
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
		eP = Fn960(m, j, r)
		a = m.M
		E = eP
		goto V
	}
aU:
	eQ = Fn961(m, j, r)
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
	eS = m.G28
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
	i = Fn966(m, W, b6, b7)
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
	eT = m.G12
	if ce == eT {
		goto aX
	}
	eU = m.G29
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
	eY = m.G12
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
	dd = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[40])))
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
	fc = m.G28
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
	as = Fn966(m, Z, cH, cG)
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
	e8 = m.G17
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cA, e9)
	a = m.M
	if fa == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cB = Fn959(m, aS)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[41])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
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
	e0 = m.G30
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = Fn981(m, cp, e1)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[43])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[36])))
	aW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[44])))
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
	fr = m.G28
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
	au = Fn966(m, ab, c2, c1)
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
	cQ = m.G23
	aV = base.B2i32(z == cQ)
	if z == cQ {
		at = aV
		goto E
	}
	fj = m.G24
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
	fn = m.G17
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
	cW = Fn959(m, aW)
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
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	e3 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 21592
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ak+102398, b)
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
	Fn1309(m, dp+93366, 278, dp+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21592
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+102398, b+32)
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
	dE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	aB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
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
	Fn1309(m, dg+93366, e, dg+1774)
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
	dy = Fn1520(m, l3, aS, b+64, b+56, l2, aj, dx+94235)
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
	dt = Fn1520(m, l3, aS, b+64, b+56, l2, aj, ds+94235)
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
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a4, dH)
	a = m.M
	if dI != 0 {
		goto aD
	}
	e = 280
	goto a
B:
	a5 = Fn1312(m, aB)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[50])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[51])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[52])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[53])))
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
	d4 = m.G28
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
	F = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[55])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[55])))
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
	ea = m.G17
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bM, eb)
	a = m.M
	if ec == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bN = Fn1312(m, aF)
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
	bV = Fn1540(m, w, Q)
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[56])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[57])))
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
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[47])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[55])))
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
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b7 = Fn1312(m, aH)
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
	cf = Fn1540(m, y, R)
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[59])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[47])))
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[55])))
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
	cy = Fn1540(m, D, I)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[60])))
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
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cq, eD)
	a = m.M
	if eE == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cr = Fn1312(m, aI)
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
	eM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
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
	eQ = m.G17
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
	cK = Fn1312(m, aJ)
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
	cS = Fn1540(m, B, J)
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[61])))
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
func Fn1869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, el, b, em, aT, aU, bx, en, eo, J, aA, ep, eq, er, aB, by int32
	var F, bz, es, aV, et, ae, bA, aC, eu, ev, ew, bB, bC, bD, ex, ey int32
	var ez, bE, w, eA, eB, aW, aX, bF, bG, bH, bI, U, af, bJ, bK, c int32
	var bL, bM, bN, bO, bP, eC, aY, eD, ag, bQ, bR, bS, eE, eF, eG, aZ int32
	var eH, a0, ah, bT, bU, eI, a1, eJ, ai, bV, bW, eK, eL, eM, bX, j int32
	var bY, eN, a2, eO, aj, bZ, b0, eP, eQ, eR, b1, x, eS, eT, a3, a4 int32
	var b2, b3, b4, b5, V, ak, b6, b7, W, b8, b9, ca, cb, a5, al, cc int32
	var cd, eU, eV, a6, a7, ce, cf, cg, ch, ci, X, cj, am, ck, cl, cm int32
	var cn, co, cp, cq, aD, cr, cs, ct, cu, cv, eW, a8, eX, an, cw, cx int32
	var eY, eZ, e0, cy, y, e1, e2, a9, ba, cz, cA, cB, cC, cD, ao, Y int32
	var cE, t, cF, cG, cH, cI, e3, e4, e5, e6, cJ, cK, cL, cM, cN, d int32
	var cO, e7, bb, e8, ap, cP, cQ, e9, fa, fb, cR, z, fc, fd, bc, bd int32
	var cS, cT, cU, cV, aq, Z, cW, cX, k, cY, cZ, c0, c1, K, be, c2 int32
	var c3, fe, ff, c4, c5, c6, aE, fg, c7, fh, bf, aF, aG, aH, c8, e int32
	var aI, ar, c9, l, h, A, fi, fj, da, fk, bg, db, bh, dc, dd, bi int32
	var bj, de, df, fl, fm, fn, dg, dh, di, dj, dk, dl, aJ, o, dm, dn int32
	var do, fo, bk, fp, as, dp, dq, fq, fr, fs, dr, B, ft, fu, bl, bm int32
	var ds, dt, du, dv, aa, at, dw, dx, n, dy, dz, dA, dB, dC, fv, fw int32
	var dD, dE, dF, aK, fx, dG, fy, aL, bn, aM, aN, dH, aO, i, au, G int32
	var u, fz, fA, dI, fB, bo, dJ, bp, dK, bq, dL, br, dM, dN, fC, fD int32
	var fE, dO, dP, bs, H, dQ, dR, fF, bt, dS, fG, fH, bu, dT, fI, dU int32
	var aP, aQ, aR, bv, L, N, O, P, dV, dW, Q, R, S, dX, dY, dZ int32
	var d0, d1, d2, p, v, q, r, s, d3, d4, d5, d6, d7, d8, d9, ea int32
	var C, D, E, eb, ec, ed, ee, f, g, ef, ab, ac, ad, av, aw, ax int32
	var eg, eh, T, I, aS, ei, ej, ek, ay, az int32
	var fJ int64
	_, _ = er, ew
	bw = 0
	el = m.G0
	b = el - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	em = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
	if l3 == bw {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 19573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 102944
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, aC+102398, b)
	a = m.M
c:
	ek = m.G1
	Fn1708(m, ek+19554, 616, ek+2326)
	a = m.M
	ay = 0
	az = b
g:
	m.G0 = az + 64
	return ay
h:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if aS == 0 {
		ay = T
		az = I
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		ay = T
		az = I
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		ay = T
		az = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ay = T
	az = I
	goto g
l:
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		T = av
		I = aw
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		T = av
		I = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	T = av
	I = aw
	goto h
e:
	if ad == 0 {
		T = ab
		I = ac
		goto h
	}
	av = ab
	aw = ac
	ax = ad
	goto l
a:
	ef = m.G1
	Fn1708(m, ef+19554, g, ef+2326)
	a = m.M
	ab = 0
	ac = b
	ad = f
	goto e
m:
	f = 0
	g = 621
	goto a
n:
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eB = m.G28
	if eA == eB {
		goto ay
	}
	U = 0
	af = w
	bJ = b + 60
	bK = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = Fn1714(m, af, bJ, bK)
	a = m.M
	if U == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	if c == 0 {
		goto m
	}
	bP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[63])))
	aY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aY, eD)
	a = m.M
	if ag == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bQ < 1073741824 {
		goto aB
	}
	if c == ag {
		goto p
	}
I:
	cv = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[63])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[65])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a8, eX)
	a = m.M
	if an == 0 {
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		y = an
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	y = an
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e2 = m.G28
	if e1 == e2 {
		goto aD
	}
	cD = b + 60
	ao = y
	Y = 0
	cE = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn1714(m, ao, cD, cE)
	a = m.M
	if Y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	if t != 0 {
		goto aF
	}
	f = c
	g = 624
	goto a
aG:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aH
	}
	ex = m.G17
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bD, ey)
	a = m.M
	if ez == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bE = Fn1720(m, aV)
	a = m.M
	if bE == 0 {
		goto m
	}
	w = bE
	goto n
aI:
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
r:
	bz = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[63])))
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[66])))
	et = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, es, aV, et)
	a = m.M
	if ae == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		w = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
	w = ae
	goto n
F:
	if l2 != 1 {
		goto ax
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	F = aB
	goto r
G:
	en = m.G1
	eo = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, aT, en+19573)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eo < 0 {
		goto aI
	}
	if l2 != 0 {
		F = J
		goto r
	}
	if J != 0 {
		F = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 19573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 102944
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, aA+102398, b+32)
	a = m.M
	goto c
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	goto G
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bG + 1
aM:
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
	U = aX
	af = aW
	bJ = b + 56
	bK = 2
	goto az
d:
	if D == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		f = c
		g = E
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		f = c
		g = E
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		f = c
		g = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = c
	g = E
	goto a
M:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	C = d7
	D = d8
	E = d9
	goto d
p:
	bU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[63])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[67])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eI, a1, eJ)
	a = m.M
	if ai == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		j = ai
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV + 1
	j = ai
N:
	bY = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[63])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[68])))
	eO = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a2, eO)
	a = m.M
	if aj == 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		x = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	x = aj
O:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eT = m.G28
	if eS == eT {
		goto aP
	}
	V = 0
	ak = x
	b6 = b + 60
	b7 = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = Fn1714(m, ak, b6, b7)
	a = m.M
	if V == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if W == 0 {
		goto u
	}
	a5 = 0
	al = Fn1816(m, W, a5, a5)
	a = m.M
	if al == a5 {
		aD = W
		goto Q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G28
	if eU == eV {
		goto aR
	}
	ci = b + 60
	X = 0
	cj = -2147483647
	am = j
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	ck = Fn1714(m, am, ci, cj)
	a = m.M
	if X == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	if ck != 0 {
		av = ck
		aw = b
		ax = c
		goto l
	}
	f = c
	g = 623
	goto a
U:
	if 1073741823 < a0 {
		goto V
	}
	bT = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto I
	}
	goto p
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	eE = m.G17
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bS, eF)
	a = m.M
	if eG != 0 {
		goto aT
	}
	f = c
	g = 622
	goto a
aB:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR
	a0 = bR
	ah = ag
	goto U
W:
	aZ = Fn1720(m, aY)
	a = m.M
	if aZ != 0 {
		goto aU
	}
	f = c
	g = 622
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = eH
	ah = aZ
	goto U
V:
	if c != ah {
		goto I
	}
	goto p
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto X
	}
	eK = m.G17
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bW, eL)
	a = m.M
	if eM != 0 {
		goto aV
	}
	f = c
	g = 623
	goto a
X:
	bX = Fn1720(m, a1)
	a = m.M
	if bX != 0 {
		j = bX
		goto N
	}
	f = c
	g = 623
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto aW
	}
	C = 0
	D = aD
	E = 623
	goto d
u:
	aD = 0
	goto Q
aO:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eP = m.G17
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, b0, eQ)
	a = m.M
	if eR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn1720(m, a2)
	a = m.M
	if b1 == 0 {
		goto u
	}
	x = b1
	goto O
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	V = a4
	ak = a3
	b6 = b + 56
	b7 = 2
	goto aQ
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ci = b + 56
	X = a7
	cj = 2
	am = a6
	goto aS
aW:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 623
	cu = 0
	if cs != 0 {
		C = cu
		D = aD
		E = ct
		goto d
	}
	d7 = cu
	d8 = aD
	d9 = ct
	ea = j
	goto M
aC:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aa
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto a2
	}
	f = c
	g = 624
	goto a
aa:
	cy = Fn1720(m, a8)
	a = m.M
	if cy != 0 {
		y = cy
		goto J
	}
	f = c
	g = 624
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
a3:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
a4:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cD = b + 56
	ao = a9
	Y = ba
	cE = 2
	goto aE
aF:
	e3 = m.G23
	if t == e3 {
		goto ac
	}
	e4 = m.G24
	if t == e4 {
		goto ac
	}
	e5 = m.G5
	if t != e5 {
		goto a5
	}
ac:
	e6 = m.G23
	cL = base.B2i32(t == e6)
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	if cL == 0 {
		goto a7
	}
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto a8
	}
	f = c
	g = 625
	goto a
b:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto ae
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if s == 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		C = p
		D = q
		E = r
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d7 = p
	d8 = q
	d9 = r
	ea = s
	goto M
af:
	d2 = 0
	p = d2
	v = dZ
	q = d2
	r = d0
	s = d1
	goto b
a5:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a6
	}
	dZ = t
	d0 = 624
	d1 = cJ
	goto af
ag:
	dZ = d
	d0 = 625
	d1 = 0
	goto af
i:
	if S == 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = Q
	v = d
	q = R
	r = K
	s = e
	goto b
f:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		Q = L
		R = O
		S = P
		goto i
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	if dW != 0 {
		Q = L
		R = O
		S = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = L
	R = O
	S = P
	goto i
w:
	bv = 0
	if aP == bv {
		Q = bv
		R = aQ
		S = aR
		goto i
	}
	L = bv
	N = aP
	O = aQ
	P = aR
	goto f
ah:
	dU = 0
	L = dU
	N = o
	O = dU
	P = h
	goto f
a7:
	bu = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bu != 0 {
		goto a9
	}
	f = c
	g = 627
	goto a
a8:
	cO = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[63])))
	bb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[68])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bb, e8)
	a = m.M
	if ap == 0 {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cP {
		z = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP + 1
	z = ap
ai:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fd = m.G28
	if fc == fd {
		goto bb
	}
	aq = z
	Z = 0
	cW = b + 60
	cX = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	k = Fn1714(m, aq, cW, cX)
	a = m.M
	if Z == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	K = 625
	be = 0
	if k != 0 {
		goto bd
	}
	c2 = 0
	p = c2
	v = d
	q = be
	r = K
	s = c2
	goto b
ba:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto be
	}
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cQ, fa)
	a = m.M
	if fb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cR = Fn1720(m, bb)
	a = m.M
	if cR == 0 {
		goto ag
	}
	z = cR
	goto ai
bb:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS + 1
bf:
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	aq = bc
	Z = bd
	cW = b + 56
	cX = 2
	goto bc
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fe = m.G12
	if c3 == fe {
		goto bh
	}
	ff = m.G29
	if c3 != ff {
		goto bi
	}
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c4 <= 1073741823 {
		goto bj
	}
	e = k
	aI = 0
	ar = 0
y:
	c9 = 0
	l = c9
	h = c9
	A = aI
z:
	if ar != 0 {
		goto bk
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != fj {
		goto bl
	}
	if da <= A {
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(fk+A<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if db < 1073741824 {
		dd = db
		bi = bg
		goto al
	}
	bj = bg
am:
	aJ = A + 1
	o = bj
bm:
	if l == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	do = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[63])))
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[67])))
	fp = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bk, fp)
	a = m.M
	if as == 0 {
		goto bn
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		B = as
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dp + 1
	B = as
an:
	ft = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fu = m.G28
	if ft == fu {
		goto bo
	}
	aa = 0
	at = B
	dw = -2147483647
	dx = b + 60
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	n = Fn1714(m, at, dx, dw)
	a = m.M
	if aa == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if n != 0 {
		goto bq
	}
	L = 0
	N = o
	O = 0
	P = h
	goto f
ap:
	if 1073741823 < bf {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	c8 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = aF
	aI = aG
	ar = aH
	goto y
bi:
	aE = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aE != 0 {
		goto br
	}
	p = k
	v = d
	q = be
	r = K
	s = 0
	goto b
bj:
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	c6 = 0
	bf = c5
	aF = k
	aG = c6
	aH = c6
	goto ap
br:
	fg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if c7 == 0 {
		p = k
		v = d
		q = be
		r = K
		s = aE
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = fh
	aF = aE
	aG = -1
	aH = c7
	goto ap
bs:
	aP = o
	aQ = i
	aR = H
	goto w
j:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if l == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if h == 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ab = d
	ac = b
	ad = c
	goto e
bk:
	de = m.T0[ar].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if de != 0 {
		aJ = A
		o = de
		goto bm
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto j
	}
	fl = m.G30
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn1741(m, df, fm)
	a = m.M
	if fn != 0 {
		goto bt
	}
	aP = l
	aQ = 0
	aR = h
	goto w
al:
	*(*int32)(unsafe.Add(a, uint32(bi))) = dd + 1
	bj = bi
	goto am
bl:
	if da <= A {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16+A<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dc {
		bj = bh
		goto am
	}
	dd = dc
	bi = bh
	goto al
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bn:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bu
	}
	fq = m.G17
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, dq, fr)
	a = m.M
	if fs == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dr = Fn1720(m, bk)
	a = m.M
	if dr == 0 {
		goto ah
	}
	B = dr
	goto an
bo:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ds {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ds + 1
bv:
	dt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dt + 1
bw:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	aa = bm
	at = bl
	dw = 2
	dx = b + 56
	goto bp
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fv = m.G12
	if dC == fv {
		goto bx
	}
	fw = m.G29
	if dC != fw {
		goto by
	}
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if dD <= 1073741823 {
		goto bz
	}
	aO = 0
	i = n
	au = 0
D:
	G = aO
	u = h
as:
	if au != 0 {
		goto bA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fz != fA {
		goto bB
	}
	if dI <= G {
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fB+G<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dJ < 1073741824 {
		bq = bo
		dL = dJ
		goto at
	}
	br = bo
au:
	bs = G + 1
	H = br
bC:
	if u == 0 {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fF <= bt {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fG+bt<<2))) = H
	G = bs
	u = H
	goto as
av:
	if 1073741823 < bn {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	dH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aL
	i = aM
	au = aN
	goto D
by:
	aK = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aK != 0 {
		goto bF
	}
	L = n
	N = o
	O = 0
	P = h
	goto f
bz:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	dF = 0
	aL = dF
	bn = dE
	aM = n
	aN = dF
	goto av
bF:
	fx = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if dG == 0 {
		L = n
		N = o
		O = aK
		P = h
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = -1
	bn = fy
	aM = aK
	aN = dG
	goto av
k:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		l = o
		h = u
		A = aJ
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		l = o
		h = u
		A = aJ
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = o
	h = u
	A = aJ
	goto z
bA:
	dM = m.T0[au].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dM != 0 {
		bs = G
		H = dM
		goto bC
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto k
	}
	fC = m.G30
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = Fn1741(m, dN, fD)
	a = m.M
	if fE != 0 {
		goto bG
	}
	aP = o
	aQ = i
	aR = u
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dL + 1
	br = bq
	goto au
bB:
	if dI <= G {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dK {
		br = bp
		goto au
	}
	bq = bp
	dL = dK
	goto at
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bD:
	fH = m.Env.PyList_Append(m, d, H)
	a = m.M
	if fH == 0 {
		G = bs
		u = H
		goto as
	}
	goto bs
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
bH:
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(fI))) = F
	av = bu
	aw = b
	ax = c
	goto l
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dU, b, dV, aG, aH, bn, dW, dX, D, ai, dY, dZ, d0, aj, bo int32
	var c, bp, bq, br, d1, aI, d2, R, bs, ak, d3, d4, d5, bt, bu, bv int32
	var d6, d7, d8, bw, aJ, bx, S, by, bz, bA, bB, bC, aK, d9, ea, eb int32
	var ec, bD, aL, ed, ee, aM, bE, bF, bG, bH, g, ef, eg, bI, aN, T int32
	var bJ, eh, I, aO, ei, ej, n, bK, bL, aP, bM, bN, al, bO, bP, ek int32
	var el, bQ, em, en, eo, ep, aQ, aR, bR, bS, aS, E, eq, aT, F, er int32
	var bT, aU, bU, aV, bV, es, J, o, p, bW, bX, et, aW, eu, U, bY int32
	var bZ, ev, ew, ex, aX, x, ey, ez, am, an, b0, b1, b2, b3, V, b4 int32
	var K, b5, d, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aY, eA, eB, l, ck, cl, cm, cn, eC, eD, eE, eF, ao, co, cp int32
	var ap, cq, cr, y, aZ, cs, L, ct, N, cu, q, e, cv, eG, a0, eH int32
	var W, cw, cx, eI, eJ, eK, cy, f, eL, eM, eN, eO, cz, eP, cA, a1 int32
	var cB, a2, a3, cC, cD, a4, cE, eQ, X, cF, a5, a6, cG, eR, cH, a7 int32
	var O, eS, eT, eU, aq, a8, cI, a9, cJ, eV, cK, ba, cL, eW, cM, Y int32
	var bb, eX, ar, cN, cO, eY, eZ, as, cP, cQ, cR, cS, cT, cU, P, at int32
	var e0, bc, e1, Z, cV, cW, e2, e3, e4, cX, cY, cZ, c0, c1, c2, bd int32
	var c3, e5, e6, z, c4, e7, c5, e8, c6, e9, fa, r, c7, c8, fb, fc int32
	var Q, aa, c9, da, be, bf, db, dc, au, G, av, aw, dd, fd, fe, de int32
	var df, dg, bg, ab, dh, di, dj, dk, s, ff, dl, fg, dm, fh, fi, t int32
	var ac, dn, do, fj, fk, ad, ae, dp, dq, bh, bi, dr, ds, A, H, ax int32
	var ay, dt, af, du, dv, dw, dx, ag, dy, dz, dA, u, v, dB, az, dC int32
	var dD, dE, dF, dG, dH, h, i, j, aA, dI, dJ, bj, aB, k, w, B int32
	var aC, dK, dL, aD, dM, dN, dO, dP, dQ, fl, bk, aE, bl, dR, C, aF int32
	var dS, dT, ah int32
	var fm int64
	_, _, _, _ = d0, d5, ep, eZ
	bm = 0
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	dV = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	if l3 == bm {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto d
	}
	if aG == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 28516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 102944
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ak+102398, b+16)
	a = m.M
d:
	bx = m.G1
	Fn2173(m, bx+28493, 340, bx+1168)
	a = m.M
	ah = 0
j:
	m.G0 = b + 96
	return ah
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		ah = C
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		ah = C
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		ah = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = C
	goto j
K:
	if 1073741823 < bk {
		C = aE
		goto f
	}
	dR = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dR
	if dR != 0 {
		C = aE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	C = aE
	goto f
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	dQ = m.G1
	Fn2173(m, dQ+28493, B, dQ+1168)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = fl
	aE = 0
	bl = w
	goto K
L:
	by = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if by != -1 {
		goto ap
	}
	h = 0
	i = c
	j = 341
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		k = h
		w = i
		B = j
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		k = h
		w = i
		B = j
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		k = h
		w = i
		B = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	k = h
	w = i
	B = j
	goto b
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bv, d7)
	a = m.M
	if d8 != 0 {
		goto ar
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	k = bw
	w = c
	B = 341
	goto b
as:
	if D == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
n:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
at:
	br = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[70])))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[71])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aI, d2)
	a = m.M
	if R == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	S = R
	goto L
I:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	c = aj
	goto n
J:
	dW = m.G1
	dX = Fn2300(m, l3, l1+l2<<2, b+72, b+68, l2, aG, dW+28516)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dX < 0 {
		goto as
	}
	if l2 != 0 {
		c = D
		goto n
	}
	if D != 0 {
		c = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 28516
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 102944
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+102398, b+48)
	a = m.M
	goto d
an:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto J
M:
	aJ = Fn2176(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		S = aJ
		goto L
	}
	k = 0
	w = c
	B = 341
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj
	bk = bj
	aE = aB
	bl = aB
	goto K
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	if by == bB {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC <= 1073741823 {
		goto ay
	}
	C = c
	goto f
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	ea = m.G26
	if aK == ea {
		goto o
	}
	if d9&134217728 != 0 {
		goto o
	}
	eb = m.G26
	ec = m.Env.PyType_IsSubtype(m, aK, eb)
	a = m.M
	if ec != 0 {
		goto o
	}
	g = c
az:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eg = m.G11
	if ef != eg {
		goto aA
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	T = g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		I = T
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ + 1
	eh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = eh
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[72])))
	n = m.Env.PyObject_VectorcallMethod(m, ej, b+72, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if I == aO {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	bO = 346
	if n == al {
		aQ = al
		aR = bO
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ek = m.G11
	if bP == ek {
		goto R
	}
	el = m.G5
	if n == el {
		goto R
	}
	bQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bQ+21363, b)
	a = m.M
	aQ = al
	aR = bO
Q:
	h = aQ
	i = g
	j = aR
	goto c
ay:
	bj = bC + 1
	aB = c
	goto N
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
aE:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, ee, b+72, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aM == 0 {
		h = aL
		i = c
		j = 344
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = aM
	goto az
R:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto U
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	aS = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aT = eq
aF:
	F = *(*int32)(unsafe.Add(a, uint32(aT)))
	if F == 0 {
		goto aG
	}
	er = m.G5
	if F != er {
		goto aH
	}
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bT != 0 {
		aT = bT
		goto aF
	}
	aU = 0
	J = aU
	o = aU
	p = aU
aI:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	aW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if U == bW {
		goto aJ
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	x = U
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ez = m.G28
	if ey == ez {
		goto aM
	}
	V = x
	b4 = -2147483647
	K = 0
	b5 = aS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	d = Fn2169(m, V, b5, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if K == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if d == 0 {
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	if o == cc {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, eB, b+72, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = 353
	if l == cm {
		h = aY
		i = d
		j = cn
		goto c
	}
	eC = m.G23
	if l == eC {
		goto Y
	}
	eD = m.G24
	if l == eD {
		goto Y
	}
	eE = m.G5
	if l != eE {
		goto aQ
	}
Y:
	eF = m.G23
	c0 = base.B2i32(l == eF)
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if c0 != 0 {
		goto aS
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[75])))
	z = Fn2166(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	c4 = 354
	if z == c3 {
		h = bd
		i = d
		j = c4
		goto c
	}
	e7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[76])))
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if c6 == 0 {
		goto aT
	}
	e9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, z, c5)
	a = m.M
	r = e9
aU:
	if r == 0 {
		h = bd
		i = d
		j = c4
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fc = m.G28
	if fb == fc {
		goto aV
	}
	au = 0
	G = r
	av = -2147483648
	aw = aS
u:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	fd = Fn2169(m, G, aw, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2149(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto ab
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dg = 354
	bg = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == bg {
		k = bg
		w = d
		B = dg
		goto b
	}
	dh = 0
	Fn2210(m, ab, dh, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = bg
	w = d
	B = dg
	goto b
aA:
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		T = aN
		goto aC
	}
	aQ = 0
	aR = 346
	goto Q
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bU + 1
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bV + 1
aX:
	es = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	J = F
	o = aV
	p = es
	goto aI
a:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = J
	if az == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	h = u
	i = n
	j = v
	goto c
ad:
	u = 0
	v = 350
	goto a
y:
	ff = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[77])))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if dm == 0 {
		goto aY
	}
	fh = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = fh
aZ:
	ac = 351
	if t != 0 {
		goto a0
	}
	u = s
	v = ac
	goto a
aQ:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cZ < cY {
		h = cY
		i = d
		j = cn
		goto c
	}
	c0 = cZ
	goto aR
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	y = *(*int32)(unsafe.Add(a, uint32(E)+88))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	if y != 0 {
		goto a1
	}
	cs = 0
	q = cs
	e = cs
A:
	cv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[70])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	eH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a0, eH)
	a = m.M
	if W == 0 {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		f = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cw + 1
	f = W
ae:
	if e == f {
		ar = 1
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto C
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eN&64 == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < cz {
		goto af
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eP&64 == 0 {
		goto af
	}
	cA = 1
	if e == f {
		X = cA
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a1 == 0 {
		goto a3
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if 1 <= cB {
		goto a4
	}
	cF = 0
a5:
	ar = cF
B:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if y == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if eY == q {
		goto ah
	}
	eZ = m.Env.PyException_SetTraceback(m, y, q)
	a = m.M
ah:
	as = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = y
	if as == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if q == 0 {
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if ar != 0 {
		goto a6
	}
	u = P
	v = 349
	goto a
aJ:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a7
	}
	ev = m.G17
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bZ, ew)
	a = m.M
	if ex == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	aX = Fn2176(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	if aX == 0 {
		goto e
	}
	x = aX
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b0 + 1
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b1 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto ai
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	V = an
	b4 = 2
	K = am
	b5 = b + 72
	goto aN
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
a1:
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ct + 1
ba:
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		q = 0
		e = L
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		q = N
		e = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	q = N
	e = L
	goto A
a2:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bb
	}
	eI = m.G17
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cx, eJ)
	a = m.M
	if eK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cy = Fn2176(m, a0)
	a = m.M
	if cy == 0 {
		goto ad
	}
	f = cy
	goto ae
C:
	eX = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ar = eX
	goto B
af:
	if cz&67108864 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a5 {
		goto bc
	}
	bb = 0
aj:
	ar = bb
	goto B
g:
	cF = X
	goto a5
a3:
	a4 = e
bd:
	if a4 == 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cE != f {
		a4 = cE
		goto bd
	}
	X = cA
	goto g
a4:
	a2 = a1 + 16
	a3 = cB + -1
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)))
	cD = base.B2i32(cC == f)
	if cC == f {
		X = cD
		goto g
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto bf
	}
	X = cD
	goto g
be:
	eQ = m.G20
	X = base.B2i32(f == eQ)
	goto g
bc:
	a6 = f + 16
	cG = a5
bg:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e == eR {
		goto bh
	}
	cH = cG + -1
	if cH != 0 {
		a6 = a6 + 4
		cG = cH
		goto bg
	}
	a7 = 0
bi:
	O = *(*int32)(unsafe.Add(a, uint32(f+16+a7<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < eT {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if eU&64 == 0 {
		goto h
	}
	aq = 1
	if e == O {
		Y = aq
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a8 == 0 {
		goto bj
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if cI < 1 {
		goto h
	}
	a9 = a8 + 16
	cJ = cI
bk:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if eV == O {
		Y = aq
		goto i
	}
	cK = cJ + -1
	if cK == 0 {
		goto h
	}
	a9 = a9 + 4
	cJ = cK
	goto bk
bh:
	bb = 1
	goto aj
i:
	bb = Y
	goto aj
bl:
	Y = 0
	goto i
h:
	cM = a7 + 1
	if cM != a5 {
		a7 = cM
		goto bi
	}
	goto bl
bj:
	ba = e
bm:
	if ba == 0 {
		goto bn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cL != O {
		ba = cL
		goto bm
	}
	Y = aq
	goto i
bn:
	eW = m.G20
	if O == eW {
		Y = aq
		goto i
	}
	goto h
a6:
	at = m.G1
	Fn2173(m, at+28493, 349, at+1168)
	a = m.M
	Fn2310(m, E, b+84, b+88, b+92)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	bc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[75])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e0, bc, e1)
	a = m.M
	if Z == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		s = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cV + 1
	s = Z
	goto y
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ak
	}
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cW, e3)
	a = m.M
	if e4 != 0 {
		goto bp
	}
	u = P
	v = 351
	goto a
ak:
	cX = Fn2176(m, bc)
	a = m.M
	if cX != 0 {
		s = cX
		goto y
	}
	u = P
	v = 351
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if dk <= 1073741823 {
		goto bq
	}
	C = d
	goto f
aT:
	fa = m.Env.PyObject_GetAttr(m, z, c5)
	a = m.M
	r = fa
	goto aU
aV:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
bs:
	be = 1
	bf = b + 72
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	au = Q
	G = aa
	av = be
	aw = bf
	goto u
bq:
	bj = dk + 1
	aB = d
	goto N
aY:
	fi = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = fi
	goto aZ
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fk = m.G28
	if fj == fk {
		goto bt
	}
	A = 0
	H = t
	ax = aS
	ay = -2147483648
G:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	af = Fn2169(m, H, ax, ay)
	a = m.M
	if A == dt {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	ag = 0
	if af == ag {
		u = ag
		v = ac
		goto a
	}
	dy = 0
	Fn2210(m, af, dy, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		u = ag
		v = ac
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		u = ag
		v = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = ag
	v = ac
	goto a
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq + 1
bv:
	bh = 1
	bi = b + 72
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	A = ae
	H = ad
	ax = bi
	ay = bh
	goto G
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aO, eb, bo, aP, aQ, bp, aR, bq, aS, br, aT, bs, ec, ed int32
	var bt, ai, bu, O, ee, aU, ef, aV, eg, aj, bv, aW, aX, bw, aY, bx int32
	var aZ, by, ak, bz, P, eh, bA, bB, ei, ej, ek, J, K, bC, el, em int32
	var bD, en, eo, f, bE, bF, bG, ep, eq, er, es, k, bH, et, bI, eu int32
	var bJ, ev, ew, h, al, bK, ex, ey, ez, Q, bL, eA, eB, a0, a1, bM int32
	var bN, bO, bP, R, a2, bQ, bR, i, bS, bT, bU, bV, bW, eC, bX, bY int32
	var bZ, eD, eE, b0, am, b1, a3, b2, b3, b4, eF, b5, b6, b7, an, eG int32
	var eH, eI, eJ, S, eK, T, b8, eL, b9, eM, eN, ao, ap, ca, eO, a4 int32
	var eP, U, cb, cc, eQ, eR, eS, cd, l, eT, eU, a5, a6, ce, cf, cg int32
	var ch, ci, V, L, cj, ck, c, cl, cm, cn, co, cp, cq, cr, eV, eW int32
	var cs, ct, aq, cu, eX, cv, a7, cw, cx, W, eY, eZ, e0, e1, cy, cz int32
	var e2, e3, e4, ar, cA, a8, cB, cC, a9, cD, X, Y, cE, cF, g, cG int32
	var cH, e5, ba, y, Z, cI, e6, e7, cJ, cK, cL, cM, cN, d, e, cO int32
	var cP, cQ, cR, e8, e9, r, cS, cT, cU, cV, fa, fb, z, cW, cX, cY int32
	var cZ, c0, fc, bb, fd, aa, c1, c2, fe, ff, fg, c3, c4, c5, bc, fh int32
	var n, fi, fj, bd, be, c6, c7, c8, c9, da, db, N, A, fk, B, dc int32
	var ab, dd, de, df, dg, dh, di, dj, dk, dl, dm, s, t, u, v, dn int32
	var do, dp, dq, fl, dr, ds, fm, fn, fo, dt, bf, bg, bh, bi, bj, bk int32
	var bl, as, at, au, av, aw, ax, ay, du, dv, ac, ad, ae, af, ag, C int32
	var dw, dx, az, aA, aB, aC, aD, dy, dz, dA, dB, dC, aE, dD, dE, dF int32
	var dG, dH, dI, o, w, p, q, dJ, bm, D, E, F, G, dK, dL, j int32
	var H, I, dM, dN, dO, dP, dQ, dR, x, aF, dS, dT, aG, dU, dV, aH int32
	var dW, dX, aI, dY, dZ, bn, aJ, fp, fq, fr, aK, d0, d1, aL, d2, d3 int32
	var aM, d4, d5, aN, d6, d7, d8, ah int32
	var d9, fs, ft int64
	_, _, _, _, _, _ = eh, ek, e1, e4, fo, fr
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	aO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eb
	fs = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ft
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto k
	}
	if aP == 0 {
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
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 31691
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21592
	eh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto an
	}
	bA = P + 4913
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	if l2 < 3 {
		goto ap
	}
	bB = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, P+102398, b)
	a = m.M
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d2 {
		goto l
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d3
	if d3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	d8 = m.G1
	Fn3161(m, d8+31664, 2146, d8+811)
	a = m.M
	ah = 0
e:
	m.G0 = b + 160
	return ah
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 31691
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 21592
	fp = m.G15
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aJ+102398, b+80)
	a = m.M
	goto k
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
ar:
	el = *(*int32)(unsafe.Add(a, uint32(b)+120))
	em = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bD = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	f = m.Env.PyObject_VectorcallMethod(m, eo, b+128, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if f != 0 {
		goto as
	}
	bG = m.G1
	Fn3161(m, bG+31664, 2164, bG+811)
	a = m.M
	x = 0
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aH == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI == 0 {
		ah = x
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		ah = x
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		ah = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ah = x
	goto e
B:
	switch l2 + -3 {
	case 0:
		aW = 0
		goto H
	case 1:
		goto at
	default:
		goto am
	}
C:
	ec = m.G1
	ed = Fn3268(m, l3, l1+l2<<2, b+128, b+112, l2, aP, ec+31691)
	a = m.M
	if ed < 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt != 0 {
		O = bt
		goto au
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	O = ai
au:
	if 2 < uint32(l2) {
		J = O
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ee != 0 {
		goto aw
	}
	bn = l2
	goto o
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto C
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto E
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto F
aw:
	aU = l2 + 1
	if aU == 3 {
		J = O
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b+112+aU<<2)))
	if ef == 0 {
		bn = aU
		goto o
	}
	aV = l2 + 2
	if aV == 3 {
		J = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if eg == 0 {
		bn = aV
		goto o
	}
	J = O
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bw + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = by + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	if aW != 0 {
		J = aW
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	J = ak
	goto c
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	aW = aj
	goto H
an:
	bA = P + 5666
	goto ao
ap:
	bB = 3
	goto aq
as:
	ep = m.G5
	if f != ep {
		goto aG
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[91])))
	es = m.G5
	k = Fn3143(m, er)
	a = m.M
	if k != 0 {
		goto aH
	}
	bH = 0
	s = es
	t = 2166
	u = bH
	v = bH
b:
	dn = m.G1
	Fn3161(m, dn+31664, t, dn+811)
	a = m.M
	D = s
	E = 0
	F = u
	G = v
g:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		j = E
		H = F
		I = G
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		j = E
		H = F
		I = G
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = E
	H = F
	I = G
s:
	if H == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto t
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if I == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if j != 0 {
		goto aI
	}
	x = 0
	goto f
a:
	dJ = m.G1
	Fn3161(m, dJ+31664, w, dJ+811)
	a = m.M
	bm = 0
	if o == bm {
		j = bm
		H = p
		I = q
		goto s
	}
	D = o
	E = bm
	F = p
	G = q
	goto g
I:
	dI = 0
	o = f
	w = 2171
	p = dI
	q = dI
	goto a
J:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	o = dE
	w = dF
	p = dH
	q = dG
	goto a
h:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA <= 1073741823 {
		goto aJ
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		o = aA
		w = aB
		p = aC
		q = aD
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz == 0 {
		dD = az
		dE = aA
		dF = aB
		dG = aD
		dH = aC
		goto J
	}
	o = aA
	w = aB
	p = aC
	q = aD
	goto a
i:
	if C == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if ac == 0 {
		o = ad
		w = ae
		p = af
		q = ag
		goto a
	}
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
	goto K
L:
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv
	if dv != 0 {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = as
	ad = at
	ae = au
	af = av
	ag = ax
	C = ay
	goto i
M:
	bl = 0
	if bi == bl {
		ac = bl
		ad = bf
		ae = bg
		af = bh
		ag = bj
		C = bk
		goto i
	}
	as = bl
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	goto L
N:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	fl = Fn3283(m)
	a = m.M
	if fl != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if y != 0 {
		goto aL
	}
	ds = 21592
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	fm = m.G35
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dr+44210, b+64)
	a = m.M
aK:
	dt = 0
	bf = f
	bg = 2171
	bh = 0
	bi = y
	bj = dt
	bk = dt
	goto M
w:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = m.G28
	if fi == fj {
		goto aN
	}
	da = -2147483645
	db = b + 128 | 4
	N = n
	A = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	fk = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[90])))
	if B == 0 {
		dk = N
		dl = A
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dc + 1
aQ:
	ab = m.Env.PyObject_Vectorcall(m, N, db, da, B)
	a = m.M
	if A == 0 {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dh {
		goto Q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if ab != 0 {
		goto aR
	}
	dj = 0
	dk = dj
	dl = dj
aP:
	bf = z
	bg = 2178
	bh = d
	bi = dk
	bj = r
	bk = dl
	goto M
aS:
	if 1073741823 < al {
		goto R
	}
	c4 = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	c5 = m.G1
	Fn3161(m, c5+31664, 2166, c5+811)
	a = m.M
	bc = 0
	fh = m.G5
	D = fh
	E = bc
	F = bc
	G = bc
	goto g
aG:
	ca = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[84])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[85])))
	eP = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eO, a4, eP)
	a = m.M
	if U == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		l = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	l = U
S:
	eT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eU = m.G28
	if eT == eU {
		goto aU
	}
	ci = b + 132
	V = l
	L = 0
	cj = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	ck = 0
	c = Fn3151(m, V, ci, cj, ck)
	a = m.M
	if L == ck {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	cp = 2171
	cq = 0
	if c != 0 {
		goto aW
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
aH:
	et = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[92])))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bJ == 0 {
		goto aX
	}
	ev = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, k, bI)
	a = m.M
	h = ev
aY:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto aS
	}
	if 1073741823 < al {
		goto U
	}
	bK = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[93])))
	ez = m.G5
	Q = Fn3143(m, ey)
	a = m.M
	if Q != 0 {
		goto aZ
	}
	bL = 0
	az = h
	aA = ez
	aB = 2166
	aC = bL
	aD = bL
	goto K
aX:
	ew = m.Env.PyObject_GetAttr(m, k, bI)
	a = m.M
	h = ew
	goto aY
aZ:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eB = m.G28
	if eA == eB {
		goto a0
	}
	R = h
	a2 = 0
	bQ = -2147483647
	bR = b + 132
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	i = Fn3151(m, R, bR, bQ, 0)
	a = m.M
	Fn3129(m, a2)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	bW = 2166
	eC = m.G5
	if i != 0 {
		goto a2
	}
	bX = 0
	s = eC
	t = bW
	u = bX
	v = bX
	goto b
a0:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bM + 1
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	R = a0
	a2 = a1
	bQ = 2
	bR = b + 128
	goto a1
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bY + 1
a5:
	bZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	b0 = 0
	am = m.Env.PyObject_VectorcallMethod(m, eE, b+128, int32(-2147483646), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto z
	}
	a3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		b3 = a3
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2
a6:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	eF = m.G5
	b5 = 0
	if am == b5 {
		s = eF
		t = bW
		u = b0
		v = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.G35
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	S = Fn3151(m, eJ, b+132, -2147483647, an)
	a = m.M
	eK = m.G5
	if S == an {
		ao = eK
		ap = an
		goto A
	}
	T = 0
	Fn3198(m, S, T, T)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	eL = m.G5
	if 1073741823 < b8 {
		ao = eL
		ap = T
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	eM = m.G5
	if b9 != 0 {
		ao = eM
		ap = T
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	eN = m.G5
	ao = eN
	ap = T
A:
	s = ao
	t = 2167
	u = ap
	v = 0
	goto b
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a7
	}
	eQ = m.G17
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cc, eR)
	a = m.M
	if eS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cd = Fn3164(m, a4)
	a = m.M
	if cd == 0 {
		goto I
	}
	l = cd
	goto S
aU:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ci = b + 128
	V = a5
	L = a6
	cj = 2
	goto aV
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G29
	if cr == eV {
		goto ba
	}
	eW = m.G12
	if cr != eW {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs != 2 {
		W = cs
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cu {
		cv = ct
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cu + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = eX
bc:
	a7 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cw <= 1073741823 {
		cC = cw
		a9 = a7
		cD = aq
		goto ab
	}
	X = a7
	Y = aq
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		d = X
		e = Y
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF == 0 {
		cL = c
		cM = X
		cN = Y
		goto ad
	}
	d = X
	e = Y
j:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bd:
	cR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	r = m.Env.PyObject_VectorcallMethod(m, e9, b+128, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if r != 0 {
		goto be
	}
	s = e
	t = 2172
	u = d
	v = 0
	goto b
ad:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	d = cM
	e = cN
	goto j
bb:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	y = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if y != 0 {
		goto bf
	}
	do = 0
	goto N
ab:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC + 1
	X = a9
	Y = cD
	goto ac
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bh:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= cB {
		X = a8
		Y = ar
		goto ac
	}
	cC = cB
	a9 = a8
	cD = ar
	goto ab
aa:
	if W < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eY = m.G1
	eZ = m.G35
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+102482, b+32)
	a = m.M
	goto h
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cx == 2 {
		goto bg
	}
	W = cx
	goto aa
bi:
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	cy = m.G1
	if W == 1 {
		goto bj
	}
	cz = 21592
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e2 = m.G35
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cy+44210, b+48)
	a = m.M
	goto h
bj:
	cz = 102944
	goto bk
bf:
	Z = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Z == 0 {
		do = 1
		goto N
	}
	cI = 0
	e6 = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e7 = Fn3281(m, e6, 2)
	a = m.M
	if !(cI <= e7) {
		as = g
		at = f
		au = 2171
		av = 0
		aw = y
		ax = cI
		ay = Z
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		d = Z
		e = y
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		d = Z
		e = y
		goto j
	}
	cL = g
	cM = Z
	cN = y
	goto ad
be:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bl:
	cV = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	z = m.Env.PyObject_VectorcallMethod(m, fb, b+128, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if z == 0 {
		s = e
		t = 2175
		u = d
		v = r
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	c0 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[84])))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[89])))
	fd = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bb, fd)
	a = m.M
	if aa == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		n = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1 + 1
	n = aa
	goto w
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aj
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, c2, ff)
	a = m.M
	if fg != 0 {
		goto bn
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
aj:
	c3 = Fn3164(m, bb)
	a = m.M
	if c3 != 0 {
		n = c3
		goto w
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c6 + 1
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	da = 4
	db = b + 128
	N = bd
	A = be
	goto aO
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		D = z
		E = ab
		F = d
		G = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm + 1
	D = z
	E = ab
	F = d
	G = r
	goto g
aL:
	ds = 102944
	goto aM
aJ:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	dC = 2171
	aE = 0
	if dB != 0 {
		o = f
		w = dC
		p = aE
		q = aE
		goto a
	}
	dD = c
	dE = f
	dF = dC
	dG = aE
	dH = aE
	goto J
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		x = j
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	goto f
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e7 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 42211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 102944
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+102398, b)
	a = m.M
e:
	c8 = m.G1
	Fn3449(m, c8+42199, 126, c8+2393)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[98])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[99])))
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
	dr = m.G28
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
	L = Fn3463(m, K, bb, bc)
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
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[100])))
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
	x = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[101])))
	dA = m.G5
	if x == dA {
		goto N
	}
	dB = m.G24
	if x == l {
		af = dB
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dC = m.G25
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
	dP = m.G23
	if bD < 0 {
		A = dP
		goto Q
	}
n:
	dQ = m.G24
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
	dR = m.G23
	if B == dR {
		goto R
	}
	dS = m.G24
	if B == dS {
		goto R
	}
	dT = m.G5
	if B != dT {
		goto aM
	}
R:
	bF = m.G23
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
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[102])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[103])))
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
	dc = Fn3504(m, l3, l1+l2<<2, b+56, b+52, l2, aq, db+42211)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 42211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 102944
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, Y+102398, b+32)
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
	Fn3449(m, c5+42199, 134, c5+2393)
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
	eX = m.G24
	r = eX
	goto i
aa:
	eW = m.G23
	if cF < 1 {
		r = eW
		goto i
	}
	goto Z
u:
	eV = m.G23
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
	eU = m.G24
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
	Fn3449(m, b8+42199, 135, b8+2393)
	a = m.M
	Fn3450(m, N, d+72, d+76, d+68)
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
	eO = m.G23
	if n == eO {
		goto ae
	}
	eP = m.G24
	if n == eP {
		goto ae
	}
	eQ = m.G5
	if n != eQ {
		goto aV
	}
ae:
	eR = m.G23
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
	Fn3502(m, eT, D, E, F)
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
	dG = m.G22
	if bs != dG {
		goto N
	}
	dH = Fn3517(m, x, l)
	a = m.M
	ae = dH
	goto ah
aE:
	dD = m.G23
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[104])))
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
	dY = m.G22
	if R != dY {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = m.G22
	if bM != dZ {
		goto a7
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.G23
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
	d7 = m.G25
	if R != d7 {
		goto a8
	}
	d8 = m.G23
	if e == c {
		f = d8
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G25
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
	eb = m.G23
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
	d1 = m.G25
	if bM != d1 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aD) {
		goto bd
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = m.G23
	if base.F64_le(I, base.F64_convert_i32_s(d2*(1-aD&3))) == 0 {
		goto d
	}
	f = d3
	goto a
bd:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto be
	}
	d4 = m.G23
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
	d5 = m.G23
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto c
	}
	f = d5
	goto a
bf:
	d6 = m.G23
	if bN == 0 {
		f = d6
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto c
a8:
	ek = m.G11
	if R != ek {
		goto bg
	}
	el = m.G23
	if e == c {
		f = el
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G11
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
	ee = m.G22
	if bO != ee {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eg = m.G23
	if base.F64_ge(J, base.F64_convert_i32_s(ef*(1-aK&3))) != 0 {
		f = eg
		goto a
	}
	goto d
ba:
	ea = m.G23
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
	eh = m.G23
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
	ei = m.G23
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
	ej = m.G23
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	f = ej
	goto a
bg:
	er = m.G10
	if R != er {
		goto bk
	}
	es = m.G23
	if e == c {
		f = es
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G10
	if bZ != et {
		goto bl
	}
	eu = Fn3518(m, e, c)
	a = m.M
	f = eu
	goto a
ak:
	ep = m.G24
	eq = m.G23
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
	ex = m.G26
	if R != ex {
		goto c
	}
	ey = m.G23
	if e == c {
		f = ey
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G26
	if b0 != ez {
		goto bo
	}
	eA = Fn3520(m, e, c)
	a = m.M
	f = eA
	goto a
bl:
	ev = m.G26
	if bZ != ev {
		goto c
	}
	ew = Fn3519(m, e, c)
	a = m.M
	f = ew
	goto a
bo:
	eB = m.G10
	if b0 != eB {
		goto c
	}
	eC = Fn3521(m, e, c)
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
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+10679)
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
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+42561)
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
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+10679)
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
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+42561)
	a = m.M
am:
	H = 0
	goto V
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fD = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 21592
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, al+102398, b+48)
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
	Fn5790(m, ej+7859, 655, ej+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 21592
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aN+102398, b+80)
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[107])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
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
	Fn5790(m, dW+7859, dS, dW+1713)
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
	et = Fn5908(m, l3, bz, b+112, aY, b+128, l2, ak, es+7899, aY)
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
	eo = Fn5908(m, l3, bz, b+112, aU, b+128, l2, ak, en+7899, aU)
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
	Fn5790(m, dR+7859, aG, dR+1713)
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
	fw = Fn5917(m)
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
	Fn5790(m, dr+7859, 660, dr+1713)
	a = m.M
	y = 0
	goto i
aw:
	eF = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[110])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		a5 = a4
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[110])))
	a5 = eH
aJ:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[111])))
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
	eR = m.G12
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
	e6 = m.G29
	if cD == e6 {
		goto aS
	}
	e7 = m.G12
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
	fj = m.G25
	fk = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[112])))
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
	dg = Fn5916(m, q, r)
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
	eM = m.G12
	if b2 == eM {
		goto a1
	}
	eN = m.G29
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
	fu = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[113])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[111])))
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
	eT = m.G30
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = Fn5825(m, ci, eU)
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
	e1 = m.G12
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[114])))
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
	fa = m.G35
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+102482, b)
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
	cL = 21592
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK + cL
	fd = m.G35
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cK+44210, b+16)
	a = m.M
	av = bm
	goto l
bj:
	cL = 102944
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
	fi = Fn5914(m, fh, 2)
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
	fq = m.G22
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
	fm = m.G25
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
	dy = 21592
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	fx = m.G35
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, dx+44210, b+32)
	a = m.M
	bt = t
	bu = bs
	bv = 0
	goto D
bs:
	dy = 102944
	goto bt
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	fF = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21592
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = K + 4913
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto an
	}
	bo = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+102398, b)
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
	Fn7323(m, dH+77085, 14, dH+768)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 21592
	fC = m.G15
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aq+102398, b+48)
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
	Fn7323(m, dl+77085, F, dl+768)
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
	dM = Fn7412(m, l3, l1+l2<<2, b+80, b+112, l2, aw, dL+78734)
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
	dP = m.G23
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bc {
		goto aw
	}
	dQ = m.G23
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bc + 1
aw:
	bd = m.G23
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
	dV = m.G23
	bl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bl {
		goto aF
	}
	dW = m.G23
	*(*int32)(unsafe.Add(a, uint32(dW))) = bl + 1
aF:
	bm = m.G23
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
	bn = K + 5666
	goto am
an:
	bo = 2
	goto ao
h:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G12
	if bv == ea {
		goto aI
	}
	eb = m.G29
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
	ee = m.G12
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[118])))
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
	eV = m.G15
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+60018, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119])))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		bs = aI
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[119])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[120])))
	J = Fn7413(m, fz)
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
	fA = m.G44
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	Fn7355(m, fB, W, ak)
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
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[121])))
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
	eg = m.G30
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = Fn7356(m, bF, eh)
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
	en = m.G12
	if bL == en {
		goto aV
	}
	eo = m.G29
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
	er = m.G12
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[122])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[119])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[123])))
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
	et = m.G30
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn7356(m, bX, eu)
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
	eC = m.G24
	eD = m.G23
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
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[124])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[125])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[126])))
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
	e8 = m.G23
	if s == e8 {
		goto ac
	}
	e9 = m.G24
	if s == e9 {
		goto ac
	}
	fa = m.G5
	if s != fa {
		goto bk
	}
ac:
	fb = m.G23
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
	cV = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[119])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[118])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[126])))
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
	fu = m.G23
	if t == fu {
		goto af
	}
	fv = m.G24
	if t == fv {
		goto af
	}
	fw = m.G5
	if t != fw {
		goto bo
	}
af:
	fx = m.G23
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[128])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[119])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[120])))
	I = Fn7413(m, e3)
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
	e4 = m.G44
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	Fn7355(m, e5, S, ai)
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
	ff = m.G11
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
	c2 = Fn7414(m, fp)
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
func Fn8026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7754(m, aw)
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
	Fn7981(m, 0)
	a = m.M
	em = m.G1
	Fn7741(m, em+58118, g, em+1683)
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
	eP = m.G23
	if Y == eP {
		goto G
	}
	eQ = m.G24
	if Y == eQ {
		goto G
	}
	eR = m.G5
	if Y != eR {
		goto as
	}
G:
	eS = m.G23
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
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+56199)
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
	ew = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	ex = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[131])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[132])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[133])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[134])))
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
	eO = m.G28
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
	X = Fn7732(m, W, bO, bN)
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
	bW = Fn7980(m, l0, X, b+12)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[129])))
	fa = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
	fb = m.Env.PyDict_SetItem(m, A, e9, fa)
	a = m.M
	if fb < a6 {
		goto E
	}
	fc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[136])))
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
	fh = m.G11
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
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[136])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[129])))
	eV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[137])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[138])))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[139])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[140])))
	e2 = m.G24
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
	e5 = m.G28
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
	aa = Fn7732(m, Z, ci, ch)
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
	cq = Fn7980(m, l0, aa, b+12)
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
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
aM:
	fo = m.G23
	cW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < cW {
		goto aY
	}
	fp = m.G23
	*(*int32)(unsafe.Add(a, uint32(fp))) = cW + 1
aY:
	cX = m.G23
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
	fn = m.G28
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
	ad = Fn7732(m, ac, cL, cK)
	a = m.M
	Fn7703(m, bb)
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
	cR = Fn7980(m, l0, ad, b+12)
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
	Fn7765(m, l0+16)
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
	fW = m.G24
	V = fW
	goto u
w:
	fV = m.G23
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
	Fn7703(m, fB)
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
	dh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[141])))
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
	fq = m.G23
	if T == fq {
		goto ab
	}
	fr = m.G24
	if T == fr {
		goto ab
	}
	fs = m.G5
	if T != fs {
		goto bc
	}
ab:
	ft = m.G23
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
	c2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[141])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[142])))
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
	da = Fn7980(m, l0, ae, b+12)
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
	fJ = m.G23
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
	fR = Fn8027(m, t, r)
	a = m.M
	bm = fR
	goto bm
bk:
	fK = m.G23
	if t == r {
		ag = fK
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fL = m.G25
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
	fM = m.G23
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
	fP = m.G22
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
	fY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[129])))
	fZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[137])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[138])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[140])))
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
	ga = m.G28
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
	al = Fn7732(m, O, aE, aD)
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
	dO = Fn7980(m, l0, al, b+12)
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
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, dt, c, e, du, dv, aU, dw, dx, dy, dz, aV, at, dA, aW, dB int32
	var dC, g, aX, dD, au, dE, J, aY, aZ, dF, dG, dH, a0, h, dI, a1 int32
	var dJ, a2, dK, dL, v, a3, a4, a5, a6, a7, a8, a9, ba, bb, i, bc int32
	var bd, dM, dN, K, be, bf, bg, bh, bi, bj, dO, al, bk, bl, bm, x int32
	var bn, dP, dQ, bo, dR, dS, dT, j, dU, L, dV, dW, av, dX, dY, dZ int32
	var d0, d1, bp, d2, bq, d3, d4, f, br, d5, aw, d6, N, bs, bt, d7 int32
	var d8, d9, bu, bv, k, ea, bw, eb, bx, ec, ed, w, by, bz, bA, bB int32
	var bC, bD, bE, bF, y, bG, bH, ee, ef, O, bI, bJ, bK, bL, bM, bN int32
	var eg, am, bO, bP, z, bQ, eh, ei, bR, ej, ek, el, A, bS, em, d int32
	var en, P, eo, ep, ax, eq, er, es, et, Q, eu, ev, s, ew, ex, ay int32
	var az, bT, bU, bV, bW, R, bX, aA, bY, ey, ez, S, bZ, b0, b1, b2 int32
	var b3, l, eA, eB, eC, eD, eE, aB, b4, b5, b6, eF, T, eG, eH, aC int32
	var eI, eJ, eK, eL, n, eM, eN, eO, eP, eQ, aD, b7, b8, U, b9, ca int32
	var eR, cb, eS, an, eT, eU, eV, cc, B, eW, eX, V, cd, ce, eY, eZ int32
	var W, cf, cg, ao, ch, ci, cj, ck, cl, cm, e0, X, e1, C, e2, aE int32
	var e3, e4, e5, e6, cn, o, e7, e8, e9, fa, fb, aF, co, cp, cq, cr int32
	var fc, aG, fd, Y, cs, ct, fe, ff, fg, cu, p, fh, cv, fi, cw, fj int32
	var fk, t, cx, cy, fl, cz, aH, fm, cA, fn, fo, cB, cC, cD, cE, ap int32
	var aI, cF, fp, cG, cH, cI, cJ, q, fq, fr, fs, ft, fu, aJ, cK, cL int32
	var cM, fv, cN, fw, aq, fx, fy, fz, cO, D, fA, fB, Z, cP, cQ, cR int32
	var fC, fD, aa, cS, cT, ar, cU, cV, cW, cX, fE, aK, fF, ab, cY, cZ int32
	var fG, fH, fI, c0, r, fJ, c1, fK, c2, fL, fM, u, c3, c4, fN, c5 int32
	var aL, fO, c6, fP, fQ, c7, c8, c9, aM, da, fR, db, aN, aO, dc, dd int32
	var de, df, dg, dh, di, as, aP, aQ, aR, aS, dj, dk, ac, ad, ae, af int32
	var dl, dm, ag, ah, ai, E, F, G, dn, do, aj, ak, H, I, dp, dq int32
	var b, fS, dr, fT, ds int32
	aT = 0
	dt = m.G0
	c = dt - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch du {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		ds = aT
	}
as:
	m.G0 = c + 16
	return ds
q:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = fT
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto q
a:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto b
	}
	Fn8926(m, 0)
	a = m.M
	dr = m.G1
	Fn8718(m, dr+48078, b, dr+1043)
	a = m.M
	goto b
c:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		b = H
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = H
	goto a
d:
	if ak == 0 {
		b = aj
		goto a
	}
	H = aj
	I = ak
	goto c
e:
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		aj = F
		ak = G
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		aj = F
		ak = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aj = F
	ak = G
	goto d
f:
	if ag == 0 {
		aj = ah
		ak = ai
		goto d
	}
	E = ag
	F = ah
	G = ai
	goto e
r:
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = ac
	ah = ad
	ai = af
	goto f
z:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto A
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if aR == 0 {
		ag = aP
		ah = aQ
		ai = aS
		goto f
	}
	ac = aP
	ad = aQ
	ae = aR
	af = aS
	goto r
B:
	as = df
	aP = dg
	aQ = dh
	aR = di
	aS = 0
	goto z
C:
	df = dc
	dg = 0
	dh = dd
	di = de
	goto B
s:
	dc = aN
	dd = aO
	de = 0
	goto C
D:
	aN = g
	aO = 45
	goto s
g:
	cX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[144])))
	aK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[145])))
	fF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fE, aK, fF)
	a = m.M
	if ab == 0 {
		goto at
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		r = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	r = ab
E:
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[147])))
	fK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c2 == 0 {
		goto au
	}
	fL = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, r, c1)
	a = m.M
	u = fL
av:
	if u != 0 {
		goto aw
	}
	E = r
	F = 50
	G = 0
	goto e
F:
	if cM == 0 {
		goto g
	}
	fv = m.G1
	cN = 49
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = m.Env.PyObject_Repr(m, fw)
	a = m.M
	if aq == 0 {
		b = cN
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[148])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fz = m.G11
	if fy == fz {
		D = aq
		goto ax
	}
	cO = Fn8925(m, aq, fx)
	a = m.M
	if cO == 0 {
		b = cN
		goto a
	}
	D = cO
ax:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[149])))
	Z = m.Env.PyUnicode_Concat(m, fB, D)
	a = m.M
	if Z != 0 {
		goto ay
	}
	cP = 0
	ac = cP
	ad = 49
	ae = D
	af = cP
	goto r
h:
	cJ = 48
	q = m.Env.PyObject_RichCompare(m, j, L, int32(3))
	a = m.M
	if q == 0 {
		b = cJ
		goto a
	}
	fq = m.G23
	if q == fq {
		goto G
	}
	fr = m.G24
	if q == fr {
		goto G
	}
	fs = m.G5
	if q != fs {
		goto az
	}
G:
	ft = m.G23
	aJ = base.B2i32(q == ft)
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if aJ < 0 {
		b = cJ
		goto a
	}
	cM = aJ
	goto F
i:
	e0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[150])))
	e1 = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != e1 {
		goto aB
	}
	e2 = m.G5
	if C != e2 {
		goto j
	}
t:
	cr = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[144])))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[145])))
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aG, fd)
	a = m.M
	if Y == 0 {
		goto aC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		p = Y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
	p = Y
I:
	fh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[151])))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cw == 0 {
		goto aD
	}
	fj = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, p, cv)
	a = m.M
	t = fj
aE:
	if t != 0 {
		goto aF
	}
	aN = p
	aO = 60
	goto s
k:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
l:
	ck = 55
	if d == 0 {
		b = ck
		goto a
	}
	aN = d
	aO = ck
	goto s
J:
	if b6 == 0 {
		goto k
	}
	eF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[150])))
	eG = m.G5
	if T != eG {
		goto aG
	}
	eH = m.G5
	if d != eH {
		goto m
	}
	U = 0
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if U == 0 {
		goto i
	}
	eR = m.G1
	cb = 57
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = m.Env.PyObject_Repr(m, eS)
	a = m.M
	if an == 0 {
		b = cb
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[148])))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eV = m.G11
	if eU == eV {
		B = an
		goto aH
	}
	cc = Fn8925(m, an, eT)
	a = m.M
	if cc == 0 {
		b = cb
		goto a
	}
	B = cc
aH:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[152])))
	V = m.Env.PyUnicode_Concat(m, eX, B)
	a = m.M
	if V != 0 {
		goto aI
	}
	E = B
	F = 57
	G = 0
	goto e
o:
	l = m.Env.PyObject_RichCompare(m, d, P, int32(3))
	a = m.M
	if l == 0 {
		goto l
	}
	eA = m.G23
	if l == eA {
		goto L
	}
	eB = m.G24
	if l == eB {
		goto L
	}
	eC = m.G5
	if l != eC {
		goto aJ
	}
L:
	eD = m.G23
	aB = base.B2i32(l == eD)
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if aB < 0 {
		goto l
	}
	b6 = aB
	goto J
aL:
	Q = 63
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[153])))
	s = Fn8710(m, ev)
	a = m.M
	if s == 0 {
		b = Q
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G28
	if ew == ex {
		goto aM
	}
	R = s
	bX = c + 8
	aA = 0
	bY = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	S = Fn8722(m, R, bX, bY)
	a = m.M
	Fn8686(m, aA)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if S == 0 {
		b = Q
		goto a
	}
	b1 = 0
	Fn8755(m, S, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		b = Q
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b = Q
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = m.G9
	ei = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[155])))
	if bQ == eh {
		goto aO
	}
	ej = m.G33
	if bQ != ej {
		goto aP
	}
aO:
	ek = Fn8918(m, z, bR)
	a = m.M
	A = ek
aQ:
	if A != 0 {
		goto aR
	}
	b = 54
	goto a
v:
	ea = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[147])))
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bx == 0 {
		goto aS
	}
	ec = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	w = ec
aT:
	if w != 0 {
		goto aU
	}
	E = k
	F = 52
	G = f
	goto e
ar:
	if l2 != 0 {
		goto aV
	}
	b = 53
	goto a
aW:
	d1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[143])))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bq == 0 {
		goto aX
	}
	d3 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	f = d3
aY:
	if f != 0 {
		goto aZ
	}
	b = 52
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = m.G9
	dQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[155])))
	if bn == dP {
		goto a0
	}
	dR = m.G33
	if bn != dR {
		goto a1
	}
a0:
	dS = Fn8918(m, x, bo)
	a = m.M
	j = dS
a2:
	if j != 0 {
		goto a3
	}
	b = 47
	goto a
aq:
	if l2 != 0 {
		goto a4
	}
	b = 46
	goto a
ap:
	dv = m.G5
	if l2 == dv {
		goto a5
	}
	aU = 41
	if l2 == 0 {
		b = aU
		goto a
	}
	dw = m.G1
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+56199)
	a = m.M
	b = aU
	goto a
a5:
	dz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[143])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if aW == 0 {
		goto a6
	}
	dB = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, at, aV)
	a = m.M
	g = dB
a7:
	if g != 0 {
		goto a8
	}
	b = 45
	goto a
a6:
	dC = m.Env.PyObject_GetAttr(m, at, aV)
	a = m.M
	g = dC
	goto a7
a8:
	aX = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	au = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dD, au, dE)
	a = m.M
	if J == 0 {
		goto a9
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		h = J
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aY + 1
	h = J
O:
	dI = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[146])))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if a2 == 0 {
		goto ba
	}
	dK = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	v = dK
bb:
	a3 = 45
	if v == 0 {
		dc = g
		dd = a3
		de = h
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	a6 = 0
	a7 = Fn8923(m, g, v)
	a = m.M
	if a7 < a6 {
		df = g
		dg = v
		dh = a3
		di = a6
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto R
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a7 == 0 {
		goto aW
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
bc:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	K = m.Env.PyObject_VectorcallMethod(m, dN, c+4, int32(-2147483647), bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto S
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bg = 46
	if K == 0 {
		b = bg
		goto a
	}
	bh = Fn8924(m, l0, K, c+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if bh == 1 {
		goto bd
	}
	if bh != 0 {
		b = bg
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = dO
	goto w
a9:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto be
	}
	dF = m.G17
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	a0 = Fn8721(m, au)
	a = m.M
	if a0 == 0 {
		goto D
	}
	h = a0
	goto O
ba:
	dL = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	v = dL
	goto bb
bd:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		x = l2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
	x = l2
	goto w
a1:
	dT = m.Env.PyObject_GetItem(m, x, bo)
	a = m.M
	j = dT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	dU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[157])))
	dV = m.G5
	if L != dV {
		goto bf
	}
	dW = m.G5
	if j != dW {
		goto h
	}
	goto g
bf:
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = m.G22
	if av == dX {
		goto h
	}
	dY = m.G25
	if av != dY {
		goto bg
	}
	if j == L {
		goto g
	}
	goto h
bg:
	dZ = m.G11
	if av != dZ {
		goto h
	}
	if j == L {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, j, L)
	a = m.M
	cM = base.B2i32(d0 == 0)
	goto F
aX:
	d4 = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	f = d4
	goto aY
aZ:
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[144])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[145])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aw, d6)
	a = m.M
	if N == 0 {
		goto bh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		k = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	k = N
	goto v
bh:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto U
	}
	d7 = m.G17
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 != 0 {
		goto bi
	}
	H = 52
	I = f
	goto c
U:
	bu = Fn8721(m, aw)
	a = m.M
	if bu != 0 {
		k = bu
		goto v
	}
	H = 52
	I = f
	goto c
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		z = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
	z = l2
	goto u
aS:
	ed = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	w = ed
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bA = 0
	bB = Fn8923(m, f, w)
	a = m.M
	if !(bA <= bB) {
		as = w
		aP = 0
		aQ = 52
		aR = bA
		aS = f
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if bB == 0 {
		goto aL
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
bj:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	O = m.Env.PyObject_VectorcallMethod(m, ef, c+4, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	bK = 53
	if O == 0 {
		b = bK
		goto a
	}
	bL = Fn8924(m, l0, O, c+12)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	if bL == 1 {
		goto bk
	}
	if bL != 0 {
		b = bK
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = eg
	goto u
bk:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto q
aP:
	el = m.Env.PyObject_GetItem(m, z, bR)
	a = m.M
	A = el
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		d = A
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS + 1
	em = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = em
bl:
	en = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[158])))
	eo = m.G5
	if P != eo {
		goto bm
	}
	ep = m.G5
	if d != ep {
		goto o
	}
	goto k
bm:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G22
	if ax == eq {
		goto o
	}
	er = m.G25
	if ax != er {
		goto bn
	}
	if d == P {
		goto k
	}
	goto o
bn:
	es = m.G11
	if ax != es {
		goto o
	}
	if d == P {
		goto k
	}
	et = m.Env.PyUnicode_Equal(m, d, P)
	a = m.M
	b6 = base.B2i32(et == 0)
	goto J
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bo:
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
bp:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aa
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	R = ay
	bX = c + 4
	aA = az
	bY = 2
	goto aN
aJ:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = eE
	goto aK
m:
	n = m.Env.PyObject_RichCompare(m, d, T, int32(3))
	a = m.M
	if n == 0 {
		goto l
	}
	eM = m.G23
	if n == eM {
		goto ab
	}
	eN = m.G24
	if n == eN {
		goto ab
	}
	eO = m.G5
	if n != eO {
		goto bq
	}
ab:
	eP = m.G23
	aD = base.B2i32(n == eP)
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if aD < 0 {
		goto l
	}
	U = aD
	goto n
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G22
	if aC == eI {
		goto m
	}
	eJ = m.G25
	if aC != eJ {
		goto bs
	}
	if d != T {
		goto m
	}
	U = 0
	goto n
bs:
	eK = m.G11
	if aC != eK {
		goto m
	}
	if d == T {
		U = 0
		goto n
	}
	eL = m.Env.PyUnicode_Equal(m, d, T)
	a = m.M
	U = base.B2i32(eL == 0)
	goto n
bq:
	eQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aD = eQ
	goto br
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	eY = m.G6
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	W = Fn8722(m, eZ, c+8, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	ao = 56
	if W == 0 {
		b = ao
		goto a
	}
	ch = 0
	Fn8755(m, W, ch, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		b = ao
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = ao
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cF {
		cG = aI
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cF + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = fp
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG
	if ap == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
af:
	if cq == 0 {
		goto p
	}
	goto t
j:
	cn = 59
	o = m.Env.PyObject_RichCompare(m, C, X, int32(2))
	a = m.M
	if o == 0 {
		b = cn
		goto a
	}
	e7 = m.G23
	if o == e7 {
		goto ag
	}
	e8 = m.G24
	if o == e8 {
		goto ag
	}
	e9 = m.G5
	if o != e9 {
		goto bu
	}
ag:
	fa = m.G23
	aF = base.B2i32(o == fa)
bv:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if aF < 0 {
		b = cn
		goto a
	}
	cq = aF
	goto af
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e3 = m.G22
	if aE == e3 {
		goto j
	}
	e4 = m.G25
	if aE != e4 {
		goto bw
	}
	if C == X {
		goto t
	}
	goto j
bw:
	e5 = m.G11
	if aE != e5 {
		goto j
	}
	if C == X {
		goto t
	}
	e6 = m.Env.PyUnicode_Equal(m, C, X)
	a = m.M
	cq = base.B2i32(e6 != 0)
	goto af
bu:
	fb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = fb
	goto bv
aC:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto ai
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, ct, ff)
	a = m.M
	if fg != 0 {
		goto bx
	}
	b = 60
	goto a
ai:
	cu = Fn8721(m, aG)
	a = m.M
	if cu != 0 {
		p = cu
		goto I
	}
	b = 60
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aD:
	fk = m.Env.PyObject_GetAttr(m, p, cv)
	a = m.M
	t = fk
	goto aE
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[143])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if cA == 0 {
		goto by
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, aH, cz, t)
	a = m.M
	cB = fn
bz:
	cC = 0
	if cC <= cB {
		goto bA
	}
	ac = 0
	ad = 60
	ae = t
	af = cC
	goto r
by:
	fo = m.Env.PyObject_SetAttr(m, aH, cz, t)
	a = m.M
	cB = fo
	goto bz
bA:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto p
az:
	fu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aJ = fu
	goto aA
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	fC = m.G6
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aa = Fn8722(m, fD, c+8, -2147483647)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto al
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	ar = 49
	if aa == 0 {
		b = ar
		goto a
	}
	cU = 0
	Fn8755(m, aa, cU, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		b = ar
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = ar
	goto a
at:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto am
	}
	fG = m.G17
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cZ, fH)
	a = m.M
	if fI != 0 {
		goto bB
	}
	b = 50
	goto a
am:
	c0 = Fn8721(m, aK)
	a = m.M
	if c0 != 0 {
		r = c0
		goto E
	}
	b = 50
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
au:
	fM = m.Env.PyObject_GetAttr(m, r, c1)
	a = m.M
	u = fM
	goto av
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[143])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bC
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, aL, c5, u)
	a = m.M
	c7 = fP
bD:
	if 0 <= c7 {
		goto bE
	}
	H = 50
	I = u
	goto c
bC:
	fQ = m.Env.PyObject_SetAttr(m, aL, c5, u)
	a = m.M
	c7 = fQ
	goto bD
bE:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		db = aM
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = da + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	db = fR
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = db
	goto b
}
