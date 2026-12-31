//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p90"
	"unsafe"
)

func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dt, b, h, a3, a4, k, a5, a6, a7, du, aI, aJ, a8, aK, a9 int32
	var ba, bb, dv, dw, bc, aL, aM, bd, dx, be, bf, aN, T, U, dy, dz int32
	var dA, dB, bg, aO, bh, aP, bi, an, dC, dD, dE, d, bj, e, bk, dF int32
	var dG, s, bl, bm, dH, bn, dI, bo, dJ, dK, D, bp, bq, br, bs, dL int32
	var bt, dM, bu, dN, dO, l, bv, bw, bx, by, dP, dQ, dR, dS, g, bz int32
	var bA, E, bB, n, bC, bD, t, bE, bF, bG, dT, bH, dU, dV, bI, bJ int32
	var Y, dW, bK, ao, bL, bM, bN, bO, aQ, bP, bQ, bR, aR, dX, dY, c int32
	var bS, bT, dZ, bU, d0, bV, d1, d2, F, bW, bX, bY, d3, ap, d4, aq int32
	var d5, d6, o, bZ, b0, b1, b2, d7, d8, d9, ea, f, b3, b4, Z, aa int32
	var G, b5, b6, j, b7, b8, p, eb, b9, ec, ed, ca, cb, cc, ee, cd int32
	var ce, cf, cg, ch, ci, ef, eg, eh, cj, ar, ck, cl, cm, cn, co, cp int32
	var ei, ej, H, aS, ek, el, cq, cr, cs, em, ct, en, cu, eo, ep, u int32
	var cv, eq, er, ab, es, et, eu, ev, ac, ew, ex, cw, cx, ey, ez, eA int32
	var eB, eC, i, cy, cz, I, cA, w, cB, cC, J, eD, cD, aT, eE, eF int32
	var cE, eG, eH, eI, eJ, cF, as, cG, cH, cI, cJ, cK, cL, cM, at, eK int32
	var eL, ad, cN, cO, x, au, av, cP, cQ, aw, cR, cS, ae, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, cT, cU, cV, cW, cX, v, y, z, A, B int32
	var C, cY, cZ, K, L, N, O, P, c0, c1, af, ag, ah, ai, ax, ay int32
	var az, aA, c2, c3, aj, ak, al, V, W, X, c4, c5, aB, aC, c6, q int32
	var r, c7, c8, c9, da, Q, aD, db, dc, aE, dd, de, df, dg, dh, di int32
	var dj, am, aF, eM, eN, eO, aG, dk, dl, aH, dm, dn, do, dp, dq, dr int32
	var ds, R int32
	var eP int64
	_, _ = dE, eO
	S = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == S {
		R = S
		goto c
	}
	a3 = 2
	if a3 < l2 {
		goto ai
	}
	a4 = a3
aj:
	k = m.Env.PyTuple_FromArray(m, l1+8, a4+-2)
	a = m.M
	if k != 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		R = S
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 == 0 {
		dj = S
		goto x
	}
	R = S
c:
	m.G0 = b + 96
	return R
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ds = m.G1
	Fn1659(m, ds+10087, 17, ds+2352)
	a = m.M
	R = S
	goto c
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 10123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 29282
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aF+106922, b+48)
	a = m.M
	goto r
al:
	am = U + 2
	goto f
am:
	am = U + 3
	goto f
x:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	R = dj
	goto c
ak:
	a7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	eP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	if l3 == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto r
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
an:
	ba = 2
	if l2 < ba {
		goto ar
	}
	bb = ba
as:
	dv = m.G1
	dw = Fn1705(m, l3, l1+l2<<2, b+72, h, b+88, bb, aI, dv+10123, 1)
	a = m.M
	if dw < 0 {
		goto r
	}
	if 1 < l2 {
		goto j
	}
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto at
	}
	aL = b + 88 + l2<<2
	aM = l2
	bd = bc
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dx == 0 {
		am = aM
		goto f
	}
	be = aM + 1
	bf = bd + -1
	if bf != 0 {
		aL = aL + 4
		aM = be
		bd = bf
		goto au
	}
	aN = be
at:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = b + 88 + aN<<2
	U = aN
av:
	dy = *(*int32)(unsafe.Add(a, uint32(T)))
	if dy == 0 {
		am = U
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if dz != 0 {
		goto aw
	}
	am = U + 1
	goto f
ai:
	a4 = l2
	goto aj
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ax:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	s = m.Env.PyObject_VectorcallMethod(m, dG, b+72, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if s == 0 {
		goto ay
	}
	dH = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[3])))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bo == 0 {
		goto az
	}
	dJ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	D = dJ
aA:
	if D != 0 {
		goto aB
	}
	au = 19
	av = 0
s:
	cP = m.G1
	Fn1659(m, cP+10087, au, cP+2352)
	a = m.M
	q = 0
	r = av
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if r == 0 {
		Q = q
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		Q = q
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		Q = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Q = q
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == 0 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto t
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		R = Q
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		R = Q
		goto c
	}
	dj = Q
	goto x
A:
	if l2 < 2 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	goto j
ar:
	bb = l2
	goto as
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if dA == 0 {
		goto al
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if dB == 0 {
		goto am
	}
	bg = U + 4
	if bg != 2 {
		T = T + 16
		U = bg
		goto av
	}
	goto j
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 10123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 29282
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, an+106922, b)
	a = m.M
	goto e
l:
	c6 = m.G1
	Fn1659(m, c6+10087, aB, c6+2352)
	a = m.M
	q = 0
	r = aC
	goto d
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c4 {
		aB = V
		aC = X
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c5
	if c5 != 0 {
		aB = V
		aC = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = V
	aC = X
	goto l
n:
	if ak == 0 {
		aB = aj
		aC = al
		goto l
	}
	V = aj
	W = ak
	X = al
	goto m
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3
	if c3 != 0 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = ax
	ak = ay
	al = az
	goto n
o:
	if ai == 0 {
		aj = af
		ak = ag
		al = ah
		goto n
	}
	ax = af
	ay = ag
	az = ah
	aA = ai
	goto E
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	af = K
	ag = N
	ah = O
	ai = P
	goto o
b:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if z == 0 {
		af = y
		ag = A
		ah = B
		ai = C
		goto o
	}
	K = y
	L = z
	N = A
	O = B
	P = C
	goto g
G:
	cX = 0
	v = cT
	y = cU
	z = cV
	A = cX
	B = cX
	C = cW
	goto b
v:
	cT = a0
	cU = a1
	cV = a2
	cW = 0
	goto G
H:
	cT = t
	cU = 20
	cV = g
	cW = n
	goto G
w:
	v = aU
	y = aV
	z = aW
	A = aX
	B = aZ
	C = aY
	goto b
h:
	q = ae
	r = c
	goto d
I:
	K = cR
	L = cS
	N = 0
	O = c
	P = aS
	goto g
p:
	K = aw
	L = J
	N = i
	O = c
	P = w
	goto g
ay:
	cQ = m.G1
	Fn1659(m, cQ+10087, 18, cQ+2352)
	a = m.M
	Q = 0
	goto k
az:
	dK = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	D = dK
	goto aA
aB:
	bp = 0
	bq = m.Env.PySequence_Contains(m, D, s)
	a = m.M
	if !(bp <= bq) {
		a0 = D
		a1 = 19
		a2 = bp
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bq != 1 {
		goto aF
	}
	dL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[3])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bu == 0 {
		goto aG
	}
	dN = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	l = dN
aH:
	if l != 0 {
		goto aI
	}
	au = 20
	av = 0
	goto s
a:
	au = x
	av = c
	goto s
aJ:
	if aq == 0 {
		goto aK
	}
	ei = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	H = ei
aL:
	if H != 0 {
		goto aM
	}
	x = 24
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto M
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		ae = ar
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		ae = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ae = ar
	goto h
aN:
	cj = m.Env.PyObject_Call(m, f, j, p)
	a = m.M
	if cj == 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ar = cj
	goto K
N:
	ef = m.G1
	eg = m.G24
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+53211)
	a = m.M
	aU = cd
	aV = ce
	aW = cf
	aX = cg
	aY = ch
	aZ = ci
	goto w
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aO:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dY, b+72, int32(-2147483647), aR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if c != 0 {
		goto aP
	}
	au = 21
	av = aR
	goto s
aG:
	dO = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	l = dO
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto P
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l, s)
	a = m.M
	g = dP
Q:
	if g != 0 {
		goto aQ
	}
	a0 = l
	a1 = 20
	a2 = 0
	goto v
P:
	if bw == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dQ != 0 {
		dR = Fn1713(m, l, s)
		a = m.M
		g = dR
		goto Q
	}
aR:
	dS = Fn1714(m, l, s)
	a = m.M
	g = dS
	goto Q
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	E = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aS
	}
	bE = 20
	bF = 0
aT:
	bG = 0
	K = bE
	L = g
	N = bG
	O = bG
	P = bF
	goto g
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if bH == 0 {
		goto aV
	}
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+14230)
	a = m.M
	if dV != 0 {
		goto H
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, g, n, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		ao = bI
		goto S
	}
	bJ = 20
	Y = 0
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == Y {
		cd = t
		ce = bJ
		cf = g
		cg = Y
		ch = n
		ci = Y
		goto N
	}
	v = t
	y = bJ
	z = g
	A = Y
	B = Y
	C = n
	goto b
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	n = m.Env.PyNumber_Add(m, E, k)
	a = m.M
	if n == 0 {
		a0 = E
		a1 = 20
		a2 = g
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	t = m.Env.PyDict_Copy(m, h)
	a = m.M
	if t != 0 {
		goto aU
	}
	bE = 20
	bF = n
	goto aT
S:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	aQ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bP {
		q = ao
		r = aQ
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		q = ao
		r = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = ao
	r = aQ
	goto d
aV:
	bK = m.Env.PyObject_Call(m, g, n, t)
	a = m.M
	if bK == 0 {
		goto H
	}
	ao = bK
	goto S
aP:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[3])))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aX
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, e, bU)
	a = m.M
	F = d1
aY:
	if F != 0 {
		goto aZ
	}
	x = 22
	goto a
aX:
	d2 = m.Env.PyObject_GetAttr(m, e, bU)
	a = m.M
	F = d2
	goto aY
aZ:
	bW = m.Env.PySequence_Contains(m, F, c)
	a = m.M
	if !(0 <= bW) {
		V = 22
		W = F
		X = c
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[3])))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bW != 1 {
		goto aJ
	}
	if aq == 0 {
		goto a0
	}
	d5 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	o = d5
a1:
	if o != 0 {
		goto a2
	}
	x = 23
	goto a
a0:
	d6 = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	o = d6
	goto a1
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto X
	}
	d7 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	f = d7
Y:
	if f != 0 {
		goto a3
	}
	V = 23
	W = o
	X = c
	goto m
X:
	if b0 == 0 {
		goto a4
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if d8 != 0 {
		d9 = Fn1713(m, o, c)
		a = m.M
		f = d9
		goto Y
	}
a4:
	ea = Fn1714(m, o, c)
	a = m.M
	f = ea
	goto Y
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Z = 23
	aa = 0
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if G == 0 {
		b5 = 0
		v = f
		y = Z
		z = aa
		A = b5
		B = c
		C = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	j = m.Env.PyNumber_Add(m, G, k)
	a = m.M
	if j == 0 {
		v = f
		y = Z
		z = aa
		A = G
		B = c
		C = 0
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	p = m.Env.PyDict_Copy(m, h)
	a = m.M
	if p == 0 {
		v = f
		y = Z
		z = aa
		A = 0
		B = c
		C = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+64))
	if b9 == 0 {
		goto aN
	}
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+14230)
	a = m.M
	if ed != 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, j, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		ar = ca
		goto K
	}
	cb = 23
	cc = 0
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		v = f
		y = cb
		z = cc
		A = p
		B = c
		C = j
		goto b
	}
	cd = f
	ce = cb
	cf = cc
	cg = p
	ch = j
	ci = c
	goto N
aK:
	ej = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	H = ej
	goto aL
aM:
	aS = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[5])))
	cq = m.Env.PySequence_Contains(m, H, el)
	a = m.M
	if !(aS <= cq) {
		cR = 24
		cS = H
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cq != 1 {
		goto a6
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[3])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a7
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	u = eo
a8:
	if u != 0 {
		goto a9
	}
	x = 25
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	at = 26
	eK = m.G21
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ad = Fn1658(m, eL, b+76, -2147483647)
	a = m.M
	if ad == cM {
		x = at
		goto a
	}
	Fn1715(m, ad, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		x = at
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		x = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = at
	goto a
a7:
	ep = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	u = ep
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eq = m.G9
	er = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[5])))
	if cv == eq {
		goto ba
	}
	es = m.G10
	if cv != es {
		goto bb
	}
ba:
	et = m.Env.PyDict_GetItemRef(m, u, ab, b+72)
	a = m.M
	if et != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&4 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ac == 0 {
		goto i
	}
	ew = m.G21
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetObject(m, ex, ac)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = ey
ac:
	if i != 0 {
		goto bd
	}
	cR = 25
	cS = u
	goto I
bb:
	eC = m.Env.PyObject_GetItem(m, u, ab)
	a = m.M
	i = eC
	goto ac
i:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = eB
	goto ac
bc:
	ez = m.G21
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, ab)
	a = m.M
	goto i
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		V = 25
		W = i
		X = c
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d
	w = m.Env.PyNumber_Add(m, I, k)
	a = m.M
	if w == 0 {
		K = 25
		L = I
		N = i
		O = c
		P = aS
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	J = m.Env.PyDict_Copy(m, h)
	a = m.M
	if J == 0 {
		ax = 25
		ay = i
		az = c
		aA = w
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if cD == 0 {
		goto bf
	}
	aT = 25
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+14230)
	a = m.M
	if eF != 0 {
		aw = aT
		goto p
	}
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, w, J)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		as = cE
		goto af
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		aw = aT
		goto p
	}
	eH = m.G1
	eI = m.G24
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+53211)
	a = m.M
	aw = aT
	goto p
af:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cK {
		ae = as
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		ae = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = as
	r = c
	goto d
bf:
	cF = m.Env.PyObject_Call(m, i, w, J)
	a = m.M
	if cF != 0 {
		as = cF
		goto af
	}
	aw = 25
	goto p
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aK, cJ, ah, ai, aL, cK, cL, aM, cM, aN, cN, aO, aj, cO int32
	var U, cP, cQ, cR, V, aP, aQ, ak, aR, cS, aS, cT, aT, u, c, aU int32
	var cU, cV, cW, cX, W, cY, cZ, c0, X, aV, aW, aX, aY, aZ, a0, a1 int32
	var c1, al, c2, F, a2, a3, c3, c4, c5, a4, n, c6, c7, am, an, a5 int32
	var a6, a7, a8, x, G, a9, ba, q, bb, bc, bd, be, c8, bf, c9, bg int32
	var da, db, h, bh, bi, dc, dd, de, df, bj, dg, dh, ao, bk, bl, bm int32
	var d, di, dj, dk, ap, bn, dl, dm, bo, dn, aq, do, H, bp, bq, dp int32
	var dq, dr, br, j, y, bs, ds, dt, du, I, J, bt, bu, ar, as, bv int32
	var bw, r, v, Y, Z, w, bx, by, bz, bA, bB, bC, bD, K, l, aa int32
	var bE, bF, bG, bH, dv, at, dw, L, bI, bJ, dx, dy, dz, bK, k, bL int32
	var dA, au, dB, N, bM, bN, dC, dD, dE, bO, o, dF, dG, av, aw, bP int32
	var bQ, bR, bS, z, O, bT, bU, s, bV, bW, bX, bY, dH, bZ, dI, b0 int32
	var dJ, dK, A, b1, b2, dL, dM, ax, ay, b3, b4, b5, b6, P, b7, B int32
	var b8, i, b9, ca, cb, cc, cd, ce, dN, dO, dP, dQ, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, dR, az, co, dS, dT, aA, cp, cq, dU, aB, cr int32
	var dV, dW, cs, ct, aC, aD, ab, aE, cu, cv, ac, ad, ae, cw, cx, cy int32
	var aF, aG, aH, aI, aJ, e, f, g, cz, C, D, E, Q, R, S, cA int32
	var cB, p, t, cC, cD, af, cE, cF, ag, cG, cH, T int32
	var dX int64
	_, _ = cR, c0
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	dX = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 44667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 107542
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, W+106922, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	aX = m.G1
	Fn3061(m, aX+44655, 329, aX+1860)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
b:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		T = p
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		T = p
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		T = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = p
	goto e
i:
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		p = Q
		t = S
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		p = Q
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = Q
	t = S
	goto b
c:
	if D == 0 {
		p = C
		t = E
		goto b
	}
	Q = C
	R = D
	S = E
	goto i
a:
	cz = m.G1
	Fn3061(m, cz+44655, g, cz+1860)
	a = m.M
	C = 0
	D = e
	E = f
	goto c
v:
	if a0 != 0 {
		goto ab
	}
	a1 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[10])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if F == 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	n = F
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ad
	}
	x = 0
	G = n
	a9 = b + 60
	ba = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	q = Fn3059(m, G, a9, ba)
	a = m.M
	if x == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	c8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[11])))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bg == 0 {
		goto af
	}
	da = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	h = da
ag:
	if h != 0 {
		goto ah
	}
	aC = 0
	aD = c
	ab = q
	aE = 339
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if aC == 0 {
		aI = aD
		aJ = aE
		goto z
	}
	ac = aC
	ad = aD
	ae = aE
aj:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		e = cw
		f = ad
		g = ae
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		e = cw
		f = ad
		g = ae
		goto a
	}
	aF = ac
	aG = ad
	aH = ae
A:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = aG
	aJ = aH
z:
	e = 0
	f = aI
	g = aJ
	goto a
ak:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto v
	}
	e = aY
	f = c
	g = 338
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
al:
	cU = m.G26
	if u == cU {
		goto B
	}
	cV = m.G14
	if u == cV {
		goto B
	}
	cW = m.G5
	if u != cW {
		goto ak
	}
B:
	cX = m.G26
	a0 = base.B2i32(u == cX)
	goto v
s:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cS = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aS {
		goto an
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS + 1
an:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	u = aT
	goto l
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	cK = m.G1
	cL = Fn3150(m, l3, l1+l2<<2, b+56, b+72, l2, ah, cK+44667)
	a = m.M
	if cL < 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		aj = aM
		goto ao
	}
	cM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto ap
	}
	cN = m.G26
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
ap:
	aO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aj = aO
ao:
	if l2 != 0 {
		u = aj
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO != 0 {
		u = aj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 44667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107542
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, U+106922, b+32)
	a = m.M
	goto f
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
k:
	e = 0
	f = c
	g = 339
	goto a
C:
	if cq != 0 {
		goto ar
	}
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[12])))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		C = aB
		D = h
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[12])))
	C = dW
	D = h
	E = c
	goto c
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+87)))
	if dh&2 == 0 {
		d = c
		goto D
	}
	ao = 0
	bk = Fn3182(m, c, ao, ao)
	a = m.M
	if bk != 0 {
		goto as
	}
	e = ao
	f = c
	g = 345
	goto a
ac:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a3, c4)
	a = m.M
	if c5 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn3064(m, al)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = a4
	goto w
ad:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	x = an
	G = am
	a9 = b + 56
	ba = 2
	goto ae
af:
	db = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	h = db
	goto ag
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	dc = m.G26
	if h == dc {
		goto G
	}
	dd = m.G14
	if h == dd {
		goto G
	}
	de = m.G5
	if h != de {
		goto aw
	}
G:
	df = m.G26
	cq = base.B2i32(h == df)
	goto C
aw:
	bj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bj {
		cq = bj
		goto C
	}
	e = h
	f = c
	g = 340
	goto a
D:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+87)))
	if dj&16 != 0 {
		goto ax
	}
	dk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[12])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		p = ap
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	p = dm
	t = d
	goto b
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	d = bk
	goto D
ax:
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[9])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aq, do)
	a = m.M
	if H == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	j = H
I:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = d
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G32
	if dt == du {
		goto aB
	}
	r = 0
	v = j
	Y = b + 60
	Z = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	w = Fn3059(m, v, Y, Z)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bD = 350
	if w == 0 {
		aI = d
		aJ = bD
		goto z
	}
	K = 0
	l = Fn3182(m, w, K, K)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == K {
		goto aC
	}
	if 1073741823 < aa {
		goto L
	}
	bE = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bH = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[13])))
	dw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, at, dw)
	a = m.M
	if L == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		k = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	k = L
N:
	bL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, au, dB)
	a = m.M
	if N == 0 {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		o = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	o = N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dG = m.G32
	if dF == dG {
		goto aF
	}
	z = 0
	O = o
	bT = b + 60
	bU = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	s = Fn3059(m, O, bT, bU)
	a = m.M
	if z == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if s == 0 {
		goto p
	}
	dH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[11])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if b0 == 0 {
		goto aH
	}
	dJ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, s, bZ)
	a = m.M
	A = dJ
aI:
	if A != 0 {
		goto aJ
	}
	aC = k
	aD = l
	ab = s
	aE = 351
	goto ai
Q:
	e = 0
	f = d
	g = 350
	goto a
ay:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bq, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn3064(m, aq)
	a = m.M
	if br == 0 {
		goto Q
	}
	j = br
	goto I
q:
	e = 0
	f = l
	g = 351
	goto a
p:
	ac = k
	ad = l
	ae = 351
	goto aj
aL:
	aA = 0
	cp = Fn3182(m, i, aA, aA)
	a = m.M
	if cp == aA {
		goto aM
	}
	Q = cp
	R = i
	S = l
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(az))) = co + 1
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[12])))
	C = dT
	D = i
	E = l
	goto c
R:
	e = i
	f = l
	g = 353
	goto a
S:
	if cm == 0 {
		goto aO
	}
	cn = m.Env.PyObject_Size(m, i)
	a = m.M
	if cn == -1 {
		goto R
	}
	if cn < 2 {
		goto aL
	}
aO:
	dR = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[12])))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	if co <= 1073741823 {
		goto aN
	}
	C = az
	D = i
	E = l
	goto c
aC:
	if 1073741823 < aa {
		e = K
		f = d
		g = bD
		goto a
	}
	ck = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 350
	if ck != 0 {
		e = K
		f = d
		g = cl
		goto a
	}
	aF = w
	aG = d
	aH = cl
	goto A
az:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch <= 1073741823 {
		goto aP
	}
	e = cg
	f = d
	g = 350
	goto a
aB:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
aR:
	ar = 2
	as = b + 56
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = J
	v = I
	Y = as
	Z = ar
	goto m
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aS
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bJ, dy)
	a = m.M
	if dz == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bK = Fn3064(m, at)
	a = m.M
	if bK == 0 {
		goto q
	}
	k = bK
	goto N
aE:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bN, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn3064(m, au)
	a = m.M
	if bO == 0 {
		goto p
	}
	o = bO
	goto O
aF:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ + 1
aV:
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
	z = aw
	O = av
	bT = b + 56
	bU = 2
	goto aG
aH:
	dK = m.Env.PyObject_GetAttr(m, s, bZ)
	a = m.M
	A = dK
	goto aI
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = m.G32
	if dL == dM {
		goto aW
	}
	P = k
	b7 = b + 60
	B = 0
	b8 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	i = Fn3059(m, P, b7, b8)
	a = m.M
	if B == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if i == 0 {
		goto q
	}
	dN = m.G26
	if i == dN {
		goto X
	}
	dO = m.G14
	if i == dO {
		goto X
	}
	dP = m.G5
	if i != dP {
		goto aY
	}
X:
	dQ = m.G26
	cm = base.B2i32(i == dQ)
	goto S
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	P = ax
	b7 = b + 56
	B = ay
	b8 = 2
	goto aX
aY:
	cf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cf {
		cm = cf
		goto S
	}
	goto R
aP:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	cj = 350
	if ci == 0 {
		aF = j
		aG = d
		aH = cj
		goto A
	}
	e = cg
	f = d
	g = cj
	goto a
aM:
	e = i
	f = l
	g = 356
	goto a
ar:
	cs = 0
	ct = Fn3182(m, h, cs, cs)
	a = m.M
	if ct != 0 {
		Q = ct
		R = h
		S = c
		goto i
	}
	e = h
	f = c
	g = 342
	goto a
}
func Fn3534(m *base.Module) int32 {
	a := m.M
	var aI, b, S, c, F, aJ, aK, aL, aM, aN, T, G, aO, aP, aQ, aR int32
	var aS, U, n, aT, aU, aV, aW, aX, aY, aZ, a0, V, o, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, W, p, a9, ba, bb, bc, bd, be, bf, bg, X int32
	var z, bh, bi, bj, bk, bl, bm, Y, A, bn, bo, bp, bq, br, bs, Z int32
	var B, bt, bu, bv, bw, bx, by, aa, H, bz, bA, bB, bC, bD, ab, q int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, ac, I, bM, bN, bO, bP, bQ, ad int32
	var l, bR, bS, bT, bU, bV, bW, bX, bY, ae, e, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, af, g, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, ag, J, co, cp, cq, cr, cs, ah, v, ct int32
	var cu, O, cv, cw, cx, cy, ai, C, cz, cA, cB, cC, cD, cE, aj, h int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ak, d, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, P, al, am, c4, c5 int32
	var c6, c7, an, D, c8, c9, da, db, dc, dd, ao, i, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, ap, r, dp, dq, dr, ds, dt, du, dv int32
	var aq, E, dw, dx, dy, dz, dA, dB, ar, s, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, as, f, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, at, j, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au, K, d7 int32
	var d8, d9, ea, eb, av, L, ec, ed, ee, ef, eg, aw, k, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, ax, w, er, es, et, eu, ev, ew, ex int32
	var ay, t, ey, ez, eA, eB, eC, eD, eE, eF, az, x, eG, eH, eI, eJ int32
	var eK, eL, eM, aA, y, eN, eO, eP, eQ, eR, eS, eT, aB, u, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, aC, aD, aE, Q, aF, R, aG, aH, N int32
	var e2, e3, e4, e5 int64
	aI = m.G0
	b = aI - 256
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = S
		goto b
	}
	F = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	T = Fn3553(m, b+140, b+144, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19]))) = T
	if T == 0 {
		goto a
	}
	G = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	U = Fn3553(m, b+136, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	V = Fn3553(m, b+132, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	W = Fn3553(m, b+128, b+144, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	X = Fn3553(m, b+124, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	Y = Fn3553(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50]))) = Y
	if Y == 0 {
		goto a
	}
	A = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	Z = Fn3553(m, b+116, b+144, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	aa = Fn3553(m, b+112, b+144, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	ab = Fn3553(m, b+108, b+144, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	ac = Fn3553(m, b+104, b+144, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71]))) = ac
	if ac == 0 {
		goto a
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	ad = Fn3553(m, b+100, b+144, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75]))) = ad
	if ad == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e2
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	ae = Fn3553(m, b+96, b+144, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))) = ae
	if ae == 0 {
		goto a
	}
	e = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	af = Fn3553(m, b+92, b+144, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	ag = Fn3553(m, b+88, b+144, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	ah = Fn3553(m, b+84, b+144, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	O = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	ai = Fn3553(m, b+80, b+144, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	aj = Fn3553(m, b+76, b+144, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	ak = Fn3553(m, b+72, b+144, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cW
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = e3
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = P
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	an = Fn3553(m, b+68, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	ao = Fn3553(m, b+64, b+144, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	ap = Fn3553(m, b+60, b+144, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	e5 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = base.I64_rotl(e5, int64(32))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	aq = Fn3553(m, b+56, b+144, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	ar = Fn3553(m, b+52, b+144, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	as = Fn3553(m, b+48, b+144, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	at = Fn3553(m, b+44, b+144, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	au = Fn3553(m, b+40, b+144, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))) = au
	if au == 0 {
		goto a
	}
	K = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	av = Fn3553(m, b+36, b+144, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[191]))) = av
	if av == 0 {
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[193])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	aw = Fn3553(m, b+32, b+144, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	ax = Fn3553(m, b+28, b+144, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	ay = Fn3553(m, b+24, b+144, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	az = Fn3553(m, b+20, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	aA = Fn3553(m, b+16, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217]))) = aA
	if aA == 0 {
		goto a
	}
	y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	aB = Fn3553(m, b+12, b+144, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221]))) = aB
	if aB == 0 {
		goto a
	}
	u = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	aC = Fn3553(m, b+8, b+144, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		N = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Q = 0
	if aE == Q {
		aH = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 256
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		N = S
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		N = R
		goto b
	}
	aH = R
	goto c
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, by, b, bz, e, t, u, V, v, W, w, X, x, bA, bB, bC int32
	var y, Y, bD, bE, Z, bF, bG, bH, bI, aa, bJ, bK, bL, bM, ab, bN int32
	var bO, bP, bQ, ac, bR, bS, bT, bU, ad, bV, bW, bX, bY, z, ae, bZ int32
	var b0, af, b1, b2, b3, b4, ag, b5, b6, b7, b8, ah, b9, ca, cb, cc int32
	var ai, cd, ce, cf, cg, aj, ch, ci, cj, ck, ak, cl, cm, cn, co, al int32
	var cp, cq, cr, cs, am, ct, cu, cv, cw, an, cx, cy, cz, cA, ao, cB int32
	var cC, cD, cE, ap, cF, cG, cH, A, aq, cI, cJ, ar, cK, cL, cM, cN int32
	var as, cO, cP, at, l, au, i, av, cQ, aw, cR, ax, j, ay, cS, az int32
	var cT, aA, k, cU, B, cV, C, cW, D, aB, E, aC, F, aD, cX, G int32
	var aE, cY, cZ, aF, c0, c1, c2, c3, aG, c4, c5, c6, c7, aH, c8, c9 int32
	var da, db, aI, dc, dd, de, df, aJ, dg, dh, di, dj, H, aK, dk, dl int32
	var aL, dm, dn, do, dp, aM, dq, dr, ds, dt, aN, du, dv, dw, dx, aO int32
	var dy, dz, dA, dB, aP, dC, dD, dE, dF, aQ, dG, dH, dI, dJ, aR, dK int32
	var dL, dM, dN, aS, dO, dP, dQ, dR, aT, dS, dT, dU, dV, aU, dW, dX int32
	var dY, dZ, aV, d0, d1, d2, I, aW, d3, d4, aX, d5, d6, d7, d8, aY int32
	var d9, ea, aZ, n, a0, J, a1, eb, a2, ec, a3, K, a4, ed, a5, ee int32
	var a6, o, ef, eg, eh, f, g, h, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var a7, L, eG, a8, eH, eI, c, N, a9, O, eJ, d, ba, eK, eL, p int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, P, bm, bn, bo, bp int32
	var Q, R, q, bq, br, bs, S, r, eM, eN, eO, T, s, bt, bu, bv int32
	var bw, bx int32
	_, _ = eh, eO
	U = 0
	by = m.G0
	b = by - 288
	m.G0 = b
	base.MemoryFill(m, b+176, U, int32(108))
	bz = m.G1
	base.MemoryCopy(m, b+64, bz+764368, int32(112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == U {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, o+106922, b)
	a = m.M
c:
	T = 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(b+176+T)))
	if s == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bv = T + 4
	if bv != 108 {
		T = bv
		goto r
	}
	bw = m.G1
	Fn3811(m, bw+62374, 1239, bw+1634)
	a = m.M
	bx = 0
s:
	m.G0 = b + 288
	return bx
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 62403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, r+106922, b+32)
	a = m.M
	goto c
a:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+264))
	el = *(*int32)(unsafe.Add(a, uint32(b)+260))
	em = *(*int32)(unsafe.Add(a, uint32(b)+256))
	en = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	er = *(*int32)(unsafe.Add(a, uint32(b)+236))
	es = *(*int32)(unsafe.Add(a, uint32(b)+232))
	et = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[231])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if a8 == 0 {
		goto t
	}
	eH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, L, a7)
	a = m.M
	c = eH
u:
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto v
	}
	a9 = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	O = a9
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eJ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[232])))
	if d == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
x:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[233])))
	p = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), d)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if p == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		Q = bj
		goto o
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	Q = bl
o:
	R = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+176+R)))
	if q == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bs = R + 4
	if bs != 108 {
		R = bs
		goto y
	}
	bx = Q
	goto s
g:
	if l2 != 3 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aC + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = F
	cX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cX != 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
C:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cY != 0 {
		goto E
	}
	cZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aF {
		goto F
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aF + 1
F:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c2 != 0 {
		goto G
	}
	c3 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aG {
		goto H
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aG + 1
H:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c6 != 0 {
		goto I
	}
	c7 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aH {
		goto J
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aH + 1
J:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c9
I:
	da = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if da != 0 {
		goto K
	}
	db = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aI {
		goto L
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aI + 1
L:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
K:
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if de != 0 {
		goto M
	}
	df = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aJ {
		goto N
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ + 1
N:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
M:
	di = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if di != 0 {
		goto O
	}
	dj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[230])))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = H
O:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dk != 0 {
		goto Q
	}
	dl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto R
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
R:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dn
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto S
	}
	dp = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto T
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
T:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
S:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto U
	}
	dt = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aN {
		goto V
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = aN + 1
V:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dv
U:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dw != 0 {
		goto W
	}
	dx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aO {
		goto X
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aO + 1
X:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
W:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dA != 0 {
		goto Y
	}
	dB = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aP {
		goto Z
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aP + 1
Z:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dD
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dE != 0 {
		goto aa
	}
	dF = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aQ {
		goto ab
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aQ + 1
ab:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dH
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dI != 0 {
		goto ac
	}
	dJ = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aR {
		goto ad
	}
	dK = m.G26
	*(*int32)(unsafe.Add(a, uint32(dK))) = aR + 1
ad:
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM != 0 {
		goto ae
	}
	dN = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < aS {
		goto af
	}
	dO = m.G14
	*(*int32)(unsafe.Add(a, uint32(dO))) = aS + 1
af:
	dP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dP
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto ag
	}
	dR = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aT {
		goto ah
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = aT + 1
ah:
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
ag:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto ai
	}
	dV = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aU {
		goto aj
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = aU + 1
aj:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto ak
	}
	dZ = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aV {
		goto al
	}
	d0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d0))) = aV + 1
al:
	d1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto am
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d3 != 0 {
		goto ao
	}
	d4 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aX {
		goto ap
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aX + 1
ap:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d6
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d7 != 0 {
		goto aq
	}
	d8 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aY {
		goto ar
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = aY + 1
ar:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ea
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aZ != 0 {
		J = aZ
		goto as
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	J = n
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if a1 != 0 {
		K = a1
		goto au
	}
	eb = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < a2 {
		goto av
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = a2 + 1
av:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	K = a3
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a4 != 0 {
		f = K
		g = J
		h = a4
		goto a
	}
	ed = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a5 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	f = K
	g = J
	h = a6
	goto a
h:
	x = 0
	bA = m.G1
	bB = Fn3972(m, l3, l1+l2<<2, b+64, x, b+176, l2, t, bA+62403, x)
	a = m.M
	if bB < x {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bC != 0 {
		goto ax
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bD != 0 {
		goto az
	}
	bE = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Z {
		goto aA
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = Z + 1
aA:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bG
az:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bH != 0 {
		goto aB
	}
	bI = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aa {
		goto aC
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aa + 1
aC:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bL != 0 {
		goto aD
	}
	bM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ab {
		goto aE
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ab + 1
aE:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bO
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bP != 0 {
		goto aF
	}
	bQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ac {
		goto aG
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ac + 1
aG:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bT != 0 {
		goto aH
	}
	bU = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ad {
		goto aI
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ad + 1
aI:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bW
aH:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bX != 0 {
		goto aJ
	}
	bY = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[230])))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bZ != 0 {
		goto aL
	}
	b0 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < af {
		goto aM
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = af + 1
aM:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b2
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if b3 != 0 {
		goto aN
	}
	b4 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ag {
		goto aO
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ag + 1
aO:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b6
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b7 != 0 {
		goto aP
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto aQ
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
aQ:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cb != 0 {
		goto aR
	}
	cc = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ai {
		goto aS
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai + 1
aS:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cf != 0 {
		goto aT
	}
	cg = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aj {
		goto aU
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aj + 1
aU:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ci
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cj != 0 {
		goto aV
	}
	ck = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ak {
		goto aW
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ak + 1
aW:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cn != 0 {
		goto aX
	}
	co = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < al {
		goto aY
	}
	cp = m.G26
	*(*int32)(unsafe.Add(a, uint32(cp))) = al + 1
aY:
	cq = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
aX:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aZ
	}
	cs = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < am {
		goto a0
	}
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(ct))) = am + 1
a0:
	cu = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cv != 0 {
		goto a1
	}
	cw = m.G14
	an = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < an {
		goto a2
	}
	cx = m.G14
	*(*int32)(unsafe.Add(a, uint32(cx))) = an + 1
a2:
	cy = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cz != 0 {
		goto a3
	}
	cA = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ao {
		goto a4
	}
	cB = m.G14
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao + 1
a4:
	cC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
a3:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto a5
	}
	cE = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ap {
		goto a6
	}
	cF = m.G26
	*(*int32)(unsafe.Add(a, uint32(cF))) = ap + 1
a6:
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cH != 0 {
		goto a7
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto a9
	}
	cJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ar {
		goto ba
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = ar + 1
ba:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
a9:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bb
	}
	cN = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < as {
		goto bc
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = as + 1
bc:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
bb:
	at = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if at != 0 {
		i = at
		goto bd
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l
	i = l
bd:
	av = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if av != 0 {
		j = av
		goto bf
	}
	cQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aw {
		goto bg
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aw + 1
bg:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ax
	j = ax
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ay != 0 {
		k = ay
		goto bh
	}
	cS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < az {
		goto bi
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = az + 1
bi:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aA
	k = aA
bh:
	if 2 < uint32(l2) {
		f = j
		g = i
		h = k
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cU != 0 {
		goto bj
	}
	S = l2
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	goto i
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	goto j
bj:
	B = l2 + 1
	if B == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+176+B<<2)))
	if cV == 0 {
		S = B
		goto e
	}
	C = l2 + 2
	if C == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+176+C<<2)))
	if cW == 0 {
		S = C
		goto e
	}
	f = j
	g = i
	h = k
	goto a
t:
	eI = m.Env.PyObject_GetAttr(m, L, a7)
	a = m.M
	c = eI
	goto u
b:
	bp = m.G1
	Fn3811(m, bp+62374, 1293, bp+1634)
	a = m.M
	Q = 0
	goto o
w:
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		bn = P
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm
bn:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, b, aE, cP, aj, aF, cQ, cR, c, o, aG, aH, cS, cT, cU, cV int32
	var cW, aI, aJ, ak, cX, cY, cZ, c0, c1, aK, c2, aL, c3, c4, A, aM int32
	var al, c5, c6, c7, c8, aN, c9, da, aO, am, R, db, dc, dd, d, aP int32
	var de, an, df, I, aQ, aR, dg, dh, di, aS, p, dj, aT, dk, aU, dl int32
	var dm, q, ao, aV, aW, dn, aX, do, aY, dp, dq, B, aZ, a0, a1, a2 int32
	var a3, dr, a4, ds, a5, dt, du, i, ap, dv, dw, a6, S, a7, dx, a8 int32
	var dy, dz, dA, aq, T, a9, ba, bb, bc, bd, dB, ar, dC, J, be, bf int32
	var dD, dE, dF, bg, r, dG, bh, dH, bi, dI, dJ, s, as, bj, bk, dK int32
	var bl, dL, bm, dM, dN, C, bn, bo, bp, bq, br, dO, bs, dP, bt, dQ int32
	var dR, j, at, dS, dT, bu, U, bv, dU, bw, dV, dW, dX, au, V, bx int32
	var by, bz, bA, bB, dY, av, dZ, K, bC, bD, d0, d1, d2, bE, t, d3 int32
	var bF, d4, bG, d5, d6, u, aw, bH, bI, d7, bJ, d8, bK, d9, ea, D int32
	var bL, bM, bN, bO, bP, bQ, eb, bR, ec, bS, ed, ee, k, ax, ef, eg int32
	var bT, W, bU, eh, bV, ei, ej, ek, ay, X, bW, bX, bY, bZ, el, em int32
	var E, az, en, eo, w, ep, b0, eq, b1, er, es, v, b2, b3, et, b4 int32
	var eu, b5, ev, ew, F, b6, b7, b8, b9, ca, cb, ex, cc, ey, cd, ez int32
	var eA, l, ce, aA, eB, cf, cg, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, Y, eN, Z, aB, ch, x, eO, eP, L, ci, cj, N, eQ, eR int32
	var ck, cl, y, z, eS, cm, eT, cn, eU, eV, n, aC, eW, eX, co, aa int32
	var cp, eY, cq, eZ, e0, e1, aD, ab, cr, cs, ct, cu, ac, cv, cw, cx int32
	var cy, ad, ae, cz, af, cA, cB, f, g, h, e, cC, O, P, cD, cE int32
	var G, H, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM, cN, Q int32
	var e2 int64
	_, _, _ = cW, c0, dd
	cO = m.G0
	b = cO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	e2 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	if l3 == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aF = 0
	cQ = m.G1
	cR = Fn4926(m, l3, l1+l2<<2, b+56, b+72, aF, aj, cQ+28092)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cR < aF {
		goto V
	}
	if c != 0 {
		goto W
	}
	aG = b + 56
X:
	aH = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 28092
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, aH+97034, b+48)
	a = m.M
V:
	if c == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cN = m.G1
	Fn4659(m, cN+28065, 677, cN+1823)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
g:
	if H == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		Q = G
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		Q = G
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		Q = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = G
	goto f
q:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		G = O
		H = P
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		G = O
		H = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	G = O
	H = P
	goto g
a:
	Fn4616(m, f)
	a = m.M
	Fn4616(m, g)
	a = m.M
	cC = m.G1
	Fn4659(m, cC+28065, h, cC+1823)
	a = m.M
	if A == 0 {
		G = aM
		H = e
		goto g
	}
	O = aM
	P = e
	goto q
u:
	aP = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[237])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[238])))
	df = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, de, an, df)
	a = m.M
	if I == 0 {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		p = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	p = I
v:
	dj = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[239])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if aU == 0 {
		goto Z
	}
	dl = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, aT)
	a = m.M
	q = dl
aa:
	ao = 680
	if q == 0 {
		y = p
		z = ao
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[240])))
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if aY == 0 {
		goto ab
	}
	dp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, q, aX)
	a = m.M
	B = dp
ac:
	if B == 0 {
		ad = q
		ae = ao
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a1 = Fn4941(m, d, B)
	a = m.M
	if a1 < 0 {
		y = B
		z = ao
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if a1 == 0 {
		goto ad
	}
	dr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[241])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if a5 == 0 {
		goto ae
	}
	dt = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, a4)
	a = m.M
	i = dt
af:
	ap = 681
	if i == 0 {
		af = ap
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G11
	if dv != dw {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a6 <= S {
		goto z
	}
	if S <= a6>>1 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S + 1
	dx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(dx+S<<2))) = c
j:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc == 0 {
		ac = i
		goto k
	}
c:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		O = cv
		P = d
		goto q
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	O = cx
	P = d
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 28092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 29282
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, R+106922, b+16)
	a = m.M
	goto d
ai:
	c1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[242])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aL == 0 {
		goto aj
	}
	c3 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	A = c3
ak:
	aM = 0
	if A != 0 {
		goto al
	}
	al = 0
	f = al
	g = al
	h = 678
	e = al
	goto a
s:
	if l2 != 0 {
		goto t
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 28092
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, ak+97034, b)
	a = m.M
	goto d
W:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != 0 {
		goto ai
	}
	aG = b + 56 | 4
	goto X
aj:
	c4 = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	A = c4
	goto ak
al:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[243])))
	c7 = m.Env.PyObject_GetOptionalAttr(m, A, c6, b+56)
	a = m.M
	if c7 != 0 {
		goto am
	}
	c8 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto an
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
an:
	da = m.G5
	d = da
	goto u
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO != 0 {
		d = aO
		goto u
	}
	am = 0
	f = am
	g = am
	h = 679
	e = am
	goto a
A:
	cB = 0
	f = cB
	g = cB
	h = 680
	e = d
	goto a
Y:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ao
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, aR, dh)
	a = m.M
	if di == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aS = Fn4666(m, an)
	a = m.M
	if aS == 0 {
		goto A
	}
	p = aS
	goto v
Z:
	dm = m.Env.PyObject_GetAttr(m, p, aT)
	a = m.M
	q = dm
	goto aa
i:
	cA = 0
	f = cA
	g = cA
	h = af
	e = d
	goto a
B:
	cz = 0
	f = cz
	g = cz
	h = 682
	e = d
	goto a
h:
	f = 0
	g = ad
	h = ae
	e = d
	goto a
C:
	cy = 0
	f = cy
	g = cy
	h = 684
	e = d
	goto a
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
D:
	eS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[244])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cn == 0 {
		goto ap
	}
	eU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, o, cm)
	a = m.M
	n = eU
aq:
	aC = 690
	if n == 0 {
		af = aC
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = m.G11
	if eW != eX {
		goto ar
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if co <= aa {
		goto E
	}
	if aa <= co>>1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
as:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa + 1
	eY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eY+aa<<2))) = c
e:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto c
	}
	ac = n
	goto k
b:
	f = y
	g = 0
	h = z
	e = d
	goto a
ab:
	dq = m.Env.PyObject_GetAttr(m, q, aX)
	a = m.M
	B = dq
	goto ac
ad:
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[237])))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[238])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if J == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		r = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	r = J
F:
	dG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[239])))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bi == 0 {
		goto au
	}
	dI = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, r, bh)
	a = m.M
	s = dI
av:
	as = 682
	if s == 0 {
		y = r
		z = as
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	dK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[245])))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bm == 0 {
		goto aw
	}
	dM = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, s, bl)
	a = m.M
	C = dM
ax:
	if C == 0 {
		ad = s
		ae = as
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bp = Fn4941(m, d, C)
	a = m.M
	if bp < 0 {
		y = C
		z = as
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if bp == 0 {
		goto ay
	}
	dO = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[246])))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bt == 0 {
		goto az
	}
	dQ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, o, bs)
	a = m.M
	j = dQ
aA:
	at = 683
	if j == 0 {
		af = at
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dT = m.G11
	if dS != dT {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bu <= U {
		goto J
	}
	if U <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U + 1
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(dU+U<<2))) = c
l:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA == 0 {
		ac = j
		goto k
	}
	goto c
ae:
	du = m.Env.PyObject_GetAttr(m, o, a4)
	a = m.M
	i = du
	goto af
ag:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aq = 0
	T = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483646), aq)
	a = m.M
	if T == aq {
		f = i
		g = aq
		h = ap
		e = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto j
z:
	a8 = 0
	dy = m.Env.PyList_Append(m, i, c)
	a = m.M
	if a8 <= dy {
		goto j
	}
	f = i
	g = a8
	h = ap
	e = d
	goto a
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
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
aD:
	bg = Fn4666(m, ar)
	a = m.M
	if bg == 0 {
		goto B
	}
	r = bg
	goto F
au:
	dJ = m.Env.PyObject_GetAttr(m, r, bh)
	a = m.M
	s = dJ
	goto av
aw:
	dN = m.Env.PyObject_GetAttr(m, s, bl)
	a = m.M
	C = dN
	goto ax
ay:
	bB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[237])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[238])))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dY, av, dZ)
	a = m.M
	if K == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		t = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
	t = K
K:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[239])))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto aF
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, t, bF)
	a = m.M
	u = d5
aG:
	aw = 684
	if u == 0 {
		y = t
		z = aw
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[248])))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aH
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	D = d9
aI:
	if D == 0 {
		ad = u
		ae = aw
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bN = 0
	bO = Fn4941(m, d, D)
	a = m.M
	if bO < bN {
		f = D
		g = bN
		h = aw
		e = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if bO == 0 {
		goto aJ
	}
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[249])))
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bS == 0 {
		goto aK
	}
	ed = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, o, bR)
	a = m.M
	k = ed
aL:
	ax = 685
	if k == 0 {
		af = ax
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G11
	if ef != eg {
		goto aM
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bT <= W {
		goto O
	}
	if W <= bT>>1 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W + 1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(eh+W<<2))) = c
m:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ == 0 {
		ac = k
		goto k
	}
	goto c
az:
	dR = m.Env.PyObject_GetAttr(m, o, bs)
	a = m.M
	j = dR
	goto aA
aB:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	au = 0
	V = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483646), au)
	a = m.M
	if V == au {
		f = j
		g = au
		h = at
		e = d
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto l
J:
	bw = 0
	dV = m.Env.PyList_Append(m, j, c)
	a = m.M
	if dV < bw {
		f = j
		g = bw
		h = at
		e = d
		goto a
	}
	goto l
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aO
	}
	d0 = m.G20
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bD, d1)
	a = m.M
	if d2 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bE = Fn4666(m, av)
	a = m.M
	if bE == 0 {
		goto C
	}
	t = bE
	goto K
aF:
	d6 = m.Env.PyObject_GetAttr(m, t, bF)
	a = m.M
	u = d6
	goto aG
aH:
	ea = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	D = ea
	goto aI
aJ:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[250])))
	if em == 0 {
		goto D
	}
	E = 687
	az = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[238])))
	w = Fn4654(m, eo)
	a = m.M
	if w == az {
		ad = az
		ae = E
		goto h
	}
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[239])))
	eq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto aP
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, w, b0)
	a = m.M
	v = er
aQ:
	if v == 0 {
		f = w
		g = az
		h = E
		e = d
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	et = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[251])))
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b5 == 0 {
		goto aR
	}
	ev = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, v, b4)
	a = m.M
	F = ev
aS:
	if F != 0 {
		goto aT
	}
	f = 0
	g = v
	h = E
	e = d
	goto a
aK:
	ee = m.Env.PyObject_GetAttr(m, o, bR)
	a = m.M
	k = ee
	goto aL
aM:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = 0
	X = m.Env.PyObject_VectorcallMethod(m, ek, b+56, int32(-2147483646), ay)
	a = m.M
	if X == ay {
		f = k
		g = ay
		h = ax
		e = d
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto m
O:
	bV = 0
	ei = m.Env.PyList_Append(m, k, c)
	a = m.M
	if ei < bV {
		f = k
		g = bV
		h = ax
		e = d
		goto a
	}
	goto m
aP:
	es = m.Env.PyObject_GetAttr(m, w, b0)
	a = m.M
	v = es
	goto aQ
aR:
	ew = m.Env.PyObject_GetAttr(m, v, b4)
	a = m.M
	F = ew
	goto aS
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	b8 = 0
	b9 = Fn4941(m, d, F)
	a = m.M
	if b9 < b8 {
		f = F
		g = b8
		h = E
		e = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if b9 != 0 {
		goto D
	}
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[252])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aU
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	l = ez
aV:
	ce = 0
	if l != 0 {
		goto aW
	}
	f = 0
	g = ce
	h = 688
	e = d
	goto a
aU:
	eA = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	l = eA
	goto aV
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eB = m.G33
	if aA != eB {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if cf <= 1073741823 {
		goto aY
	}
	x = l
r:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[253])))
	L = m.Env.PyUnicode_Concat(m, eP, x)
	a = m.M
	if L != 0 {
		goto aZ
	}
	f = 0
	g = x
	h = 688
	e = d
	goto a
S:
	if 1073741823 < aB {
		x = Z
		goto r
	}
	ch = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		x = Z
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = Z
	goto r
aX:
	eC = m.G27
	if aA != eC {
		goto a0
	}
	eD = m.G27
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = eF
T:
	if Y != 0 {
		goto a1
	}
	f = l
	g = ce
	h = 688
	e = d
	goto a
aY:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	Z = l
	aB = cg
	goto S
a0:
	eG = m.G25
	if aA == eG {
		eH = m.G25
		eI = *(*int32)(unsafe.Add(a, uint32(eH)+44))
		eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = eJ
		goto T
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[254])))
	eM = m.Env.PyObject_Format(m, l, eL)
	a = m.M
	Y = eM
	goto T
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Y
	aB = eN
	goto S
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	N = 0
	eQ = m.G12
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Fn4693(m, eR, L, N, N)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		y = N
		z = E
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		y = N
		z = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = N
	z = E
	goto b
ap:
	eV = m.Env.PyObject_GetAttr(m, o, cm)
	a = m.M
	n = eV
	goto aq
ar:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), aD)
	a = m.M
	if ab == aD {
		f = n
		g = aD
		h = aC
		e = d
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
E:
	cq = 0
	eZ = m.Env.PyList_Append(m, n, c)
	a = m.M
	if eZ < cq {
		f = n
		g = cq
		h = aC
		e = d
		goto a
	}
	goto e
	goto e
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, db, b, e, dc, dd, aV, de, df, dg, aW, dh, au, di, N, aX int32
	var aY, dj, dk, dl, aZ, a0, k, dm, a1, av, dn, a2, do, dp, E, dq int32
	var dr, aw, ax, a3, a4, a5, a6, O, a7, F, a8, ds, a9, P, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, dt, af, bk, bl, d, bm, du, dv int32
	var bn, bo, ag, bp, dw, bq, ay, br, bs, Q, dx, dy, dz, dA, bt, bu int32
	var bv, dB, dC, dD, ah, bw, az, bx, by, bz, aA, R, S, bA, bB, j int32
	var bC, bD, dE, aB, r, T, dF, dG, bE, bF, bG, bH, bI, U, G, dH int32
	var bJ, dI, aC, dJ, V, bK, bL, dK, dL, dM, bM, q, dN, bN, dO, bO int32
	var dP, dQ, l, bP, bQ, dR, bR, aD, dS, bS, dT, dU, H, bT, dV, dW int32
	var aE, aF, bU, bV, bW, bX, bY, bZ, W, I, b0, n, b1, b2, b3, b4 int32
	var b5, b6, dX, dY, dZ, d0, b7, b8, b9, ca, y, cb, d1, d2, d3, d4 int32
	var d5, z, cc, d6, d7, cd, ce, cf, cg, ch, ci, A, aG, d8, cj, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, X, g, el, ck, aH int32
	var em, cl, en, eo, f, cm, aI, cn, aJ, ep, co, cp, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, ai, eB, aj, aK, cq, h, eC, cr, aL int32
	var eD, cs, eE, eF, B, aM, i, ct, cu, aN, eG, cv, cw, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, ak, eS, aO, al, cx, o, am, eT int32
	var eU, eV, eW, cy, an, eX, eY, eZ, cz, aP, aQ, aR, cA, Y, cB, cC int32
	var cD, cE, cF, cG, cH, e0, e1, Z, cI, cJ, ao, aS, cK, cL, ap, cM int32
	var cN, aq, ar, as, at, cO, cP, cQ, cR, cS, cT, cU, e2, cV, cW, e3 int32
	var e4, e5, J, K, L, aa, C, D, cX, cY, cZ, c0, aT, s, p, t int32
	var u, v, c1, c2, ab, ac, ad, ae, c3, c4, c5, c6, w, x, c7, c8 int32
	var c, e6, c9, e7, da int32
	_, _, _ = dA, dD, e5
	aU = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dc {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		da = aU
	}
ae:
	m.G0 = b + 80
	return da
q:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	da = e7
	goto ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto q
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e6 == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	c9 = m.G1
	Fn6255(m, c9+65807, c, c9+2714)
	a = m.M
	goto c
d:
	if x == 0 {
		c = w
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		c = w
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = w
	goto a
r:
	if ae == 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	if ab == 0 {
		w = ac
		x = ad
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		w = ac
		x = ad
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6
	if c6 != 0 {
		w = ac
		x = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	w = ac
	x = ad
	goto d
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ab = s
	ac = t
	ad = v
	ae = u
	goto r
t:
	aT = 0
	s = aT
	p = cZ
	t = c0
	u = aT
	v = aT
	goto b
i:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G13
	if bm == du {
		goto af
	}
	dv = m.G11
	if bm != dv {
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 2 {
		Q = bn
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		bq = bo
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = dw
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if br <= 1073741823 {
		by = ag
		bz = br
		aA = ay
		goto v
	}
	R = ag
	S = ay
w:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		U = R
		G = S
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = R
		bI = S
		goto x
	}
	U = R
	G = S
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	dH = m.G5
	if G == dH {
		goto y
	}
	bJ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[255])))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[258])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if V == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		q = V
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	q = V
z:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[259])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aj
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, q, bN)
	a = m.M
	l = dP
ak:
	if l != 0 {
		goto al
	}
	cZ = q
	c0 = 2385
	goto t
j:
	dm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[257])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a2 == 0 {
		goto am
	}
	do = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	E = do
an:
	if E != 0 {
		goto ao
	}
	cZ = k
	c0 = 2384
	goto t
ad:
	if l2 != 0 {
		goto ap
	}
	c = 2384
	goto a
ac:
	dd = m.G5
	if l2 == dd {
		goto aq
	}
	aV = 2381
	if l2 == 0 {
		c = aV
		goto a
	}
	de = m.G1
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	m.Env.PyErr_SetString(m, dg, de+68508)
	a = m.M
	c = aV
	goto a
aq:
	aW = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[255])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[256])))
	di = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dh, au, di)
	a = m.M
	if N == 0 {
		goto ar
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		k = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
	k = N
	goto j
ar:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto A
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, aY, dk)
	a = m.M
	if dl != 0 {
		goto as
	}
	c = 2384
	goto a
A:
	aZ = Fn6258(m, au)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto j
	}
	c = 2384
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a0 {
		d = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 1
	d = l2
	goto i
am:
	dp = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	E = dp
	goto an
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = m.G32
	if dq == dr {
		goto at
	}
	O = k
	a7 = -2147483646
	F = 0
	a8 = b + 52
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	a9 = 0
	P = Fn6235(m, O, a8, a7, a9)
	a = m.M
	if F == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	bg = 2384
	if P == 0 {
		c = bg
		goto a
	}
	bh = Fn6701(m, l0, P, b+76)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	if bh == 1 {
		goto av
	}
	if bh != 0 {
		c = bg
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = dt
	goto i
at:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	O = aw
	a7 = 3
	F = ax
	a8 = b + 48
	goto au
av:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
e:
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		c = D
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
f:
	aa = 0
	if J == aa {
		ab = aa
		ac = K
		ad = aa
		ae = L
		goto r
	}
	s = aa
	p = J
	t = K
	u = L
	v = aa
	goto b
F:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cT = 0
	cU = 2384
	e2 = Fn6738(m)
	a = m.M
	if e2 != 0 {
		J = r
		K = cU
		L = cT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cV = m.G1
	if r != 0 {
		goto ay
	}
	cW = 29282
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	e3 = m.G34
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, cV+55781, b+32)
	a = m.M
	J = r
	K = cU
	L = cT
	goto f
H:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		J = aq
		K = ar
		L = at
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		J = aq
		K = ar
		L = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	J = aq
	K = ar
	L = at
	goto f
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	U = bH
	G = bI
	goto g
ag:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aA
	}
	C = d
	D = 2384
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
	R = by
	S = aA
	goto w
aB:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
aC:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bx {
		R = ah
		S = az
		goto w
	}
	by = ah
	bz = bx
	aA = az
	goto v
u:
	if Q < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dx = m.G1
	dy = m.G34
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+107006, b)
	a = m.M
	C = d
	D = 2384
	goto e
af:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs == 2 {
		goto aB
	}
	Q = bs
	goto u
aD:
	bt = 2384
	if Q < 0 {
		C = d
		D = bt
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	bu = m.G1
	if Q == 1 {
		goto aE
	}
	bv = 29282
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + bv
	dB = m.G34
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bu+55781, b+16)
	a = m.M
	C = d
	D = bt
	goto e
aE:
	bv = 107542
	goto aF
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	r = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if r == 0 {
		cQ = 0
		goto F
	}
	T = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T == 0 {
		cQ = 1
		goto F
	}
	dF = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dG = Fn6741(m, dF, 2)
	a = m.M
	if !(0 <= dG) {
		aq = r
		ar = 2384
		as = j
		at = T
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		U = r
		G = T
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		U = r
		G = T
		goto g
	}
	bG = j
	bH = r
	bI = T
	goto x
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	if ap == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
y:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d8 = m.G33
	if aG != d8 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		g = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cj + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = d9
m:
	if X != 0 {
		g = X
		goto J
	}
	c = 2387
	goto a
ai:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto K
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bL, dL)
	a = m.M
	if dM != 0 {
		goto aI
	}
	c = 2385
	goto a
K:
	bM = Fn6258(m, aC)
	a = m.M
	if bM != 0 {
		q = bM
		goto z
	}
	c = 2385
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aj:
	dQ = m.Env.PyObject_GetAttr(m, q, bN)
	a = m.M
	l = dQ
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[260])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto aJ
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aD, bR)
	a = m.M
	H = dT
aK:
	if H != 0 {
		goto aL
	}
	bT = 0
	aq = bT
	ar = 2385
	as = l
	at = bT
	goto H
aJ:
	dU = m.Env.PyObject_GetAttr(m, aD, bR)
	a = m.M
	H = dU
	goto aK
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto aM
	}
	bY = b + 52
	bZ = -2147483647
	W = l
	I = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	b0 = 0
	n = Fn6235(m, W, bY, bZ, b0)
	a = m.M
	if I == b0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	if n != 0 {
		goto aO
	}
	c = 2385
	goto a
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bY = b + 48
	bZ = 2
	W = aE
	I = aF
	goto aN
aO:
	dX = m.G26
	if n == dX {
		goto P
	}
	dY = m.G14
	if n == dY {
		goto P
	}
	dZ = m.G5
	if n != dZ {
		goto aR
	}
P:
	d0 = m.G26
	b8 = base.B2i32(n == d0)
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if b8 == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[261])))
	if z == 0 {
		ci = y
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
aV:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[262])))
	cd = m.Env.PyObject_VectorcallMethod(m, d7, b+48, int32(-2147483644), z)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if cd != 0 {
		goto aG
	}
	ci = 0
aU:
	w = 2391
	x = ci
	goto d
aR:
	b7 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aS
	}
	C = n
	D = 2385
	goto e
J:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[263])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto aW
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, aH, ck)
	a = m.M
	f = en
aX:
	cm = 2388
	aI = 0
	if f != 0 {
		goto aY
	}
	cn = 0
	s = cn
	p = g
	t = cm
	u = cn
	v = aI
	goto b
aH:
	ea = m.G27
	if aG == ea {
		eb = m.G27
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = ed
		goto m
	}
	ee = m.G25
	if aG == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = eh
		goto m
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[264])))
	ek = m.Env.PyObject_Format(m, A, ej)
	a = m.M
	X = ek
	goto m
aW:
	eo = m.Env.PyObject_GetAttr(m, aH, ck)
	a = m.M
	f = eo
	goto aX
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ep = m.G33
	if aJ != ep {
		goto aZ
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co <= 1073741823 {
		goto a0
	}
	h = f
o:
	eC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[265])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cs == 0 {
		goto a1
	}
	eE = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, aL, cr)
	a = m.M
	B = eE
a2:
	aM = 2389
	if B != 0 {
		goto a3
	}
	s = h
	p = g
	t = aM
	u = 0
	v = aI
	goto b
T:
	if 1073741823 < aK {
		h = aj
		goto o
	}
	cq = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		h = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = aj
	goto o
aZ:
	eq = m.G27
	if aJ != eq {
		goto a4
	}
	er = m.G27
	es = *(*int32)(unsafe.Add(a, uint32(er)+44))
	et = m.T0[es].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ai = et
U:
	if ai != 0 {
		goto a5
	}
	s = 0
	p = g
	t = cm
	u = f
	v = aI
	goto b
a0:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aj = f
	aK = cp
	goto T
a4:
	eu = m.G25
	if aJ == eu {
		ev = m.G25
		ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
		ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ai = ex
		goto U
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[264])))
	eA = m.Env.PyObject_Format(m, f, ez)
	a = m.M
	ai = eA
	goto U
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai
	aK = eB
	goto T
a1:
	eF = m.Env.PyObject_GetAttr(m, aL, cr)
	a = m.M
	B = eF
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	i = Fn6235(m, B, b+48|4, -2147483648, 0)
	a = m.M
	if i == 0 {
		s = h
		p = g
		t = aM
		u = B
		v = 0
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eG = m.G33
	if aN != eG {
		goto a6
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a7
	}
	o = i
p:
	am = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	an = 7
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = 25
	aQ = 31
	aR = 2
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn6750(m, b+48, an, eX+eY+eZ+89, cz<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cz)>>(uint(aR)%32))&an|(cy<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cy)>>(uint(aR)%32))&an)|(cA<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cA)>>(uint(aR)%32))&an))
	a = m.M
	if Y != 0 {
		goto a8
	}
	s = h
	p = g
	t = 2387
	u = o
	v = 0
	goto b
W:
	if 1073741823 < aO {
		o = al
		goto p
	}
	cx = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		o = al
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = al
	goto p
a6:
	eH = m.G27
	if aN != eH {
		goto a9
	}
	eI = m.G27
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+44))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = eK
X:
	if ak != 0 {
		goto ba
	}
	s = h
	p = g
	t = aM
	u = 0
	v = i
	goto b
a7:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	aO = cw
	al = i
	goto W
a9:
	eL = m.G25
	if aN == eL {
		eM = m.G25
		eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
		eO = m.T0[eN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ak = eO
		goto X
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[264])))
	eR = m.Env.PyObject_Format(m, i, eQ)
	a = m.M
	ak = eR
	goto X
ba:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = eS
	al = ak
	goto W
a8:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	e0 = m.G6
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	Z = Fn6235(m, e1, b+44, -2147483647, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	ao = 2386
	if Z == 0 {
		c = ao
		goto a
	}
	aS = 0
	Fn6291(m, Z, aS, aS, aS)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		c = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		c = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = ao
	goto a
ay:
	cW = 107542
	goto az
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, Z, cO, F, aK, aa, aL, ab, aM, ac, aN, ad, aO, ae, cP int32
	var cQ, af, aP, ag, aQ, ah, aR, ai, aS, G, cR, cS, cT, aj, cU, cV int32
	var aT, aU, ak, aV, al, cW, aW, aX, am, p, q, cX, cY, cZ, c0, aY int32
	var aZ, a0, H, an, ao, ap, aq, a1, c1, a2, a3, I, c2, c3, a4, a5 int32
	var a6, a7, a8, c, a9, ba, bb, bc, r, t, c4, c5, c6, c7, bd, c8 int32
	var c9, J, da, db, u, ar, be, bf, dc, dd, bg, bh, de, as, df, v int32
	var bi, bj, dg, dh, di, bk, at, bl, dj, au, bm, dk, dl, bn, dm, av int32
	var bo, dn, do, bp, dp, bq, dq, dr, ds, br, aw, dt, bs, du, dv, ax int32
	var dw, bt, ay, dx, bu, dy, dz, az, bv, dA, aA, dB, w, bw, bx, dC int32
	var dD, dE, by, h, dF, dG, aB, aC, bz, bA, bB, bC, bD, s, x, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, g, aD, bM, dH, bN, bO, aE, bP, dI int32
	var dJ, bQ, y, dK, K, dL, bR, dM, dN, bS, bT, bU, bV, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, bX, dW, z, bY, bZ, dX, dY, dZ, d0, b0 int32
	var aF, A, d1, d2, d3, d4, b1, d5, d6, aG, b2, b3, b4, b5, d7, b6 int32
	var b7, d8, b8, f, b9, B, d9, ea, eb, ec, k, ca, C, ed, ee, ef int32
	var eg, l, eh, cb, ei, cc, ej, ek, cd, el, ce, em, cf, en, eo, cg int32
	var ch, ci, L, N, cj, ep, aH, aI, aJ, ck, O, P, cl, cm, n, o int32
	var cn, co, cp, cq, cr, d, e, cs, j, i, ct, cu, Q, cv, cw, R int32
	var cx, cy, S, cz, cA, T, cB, cC, D, U, eq, er, es, V, cD, cE int32
	var W, cF, cG, X, cH, cI, Y, cJ, cK, cL, E int32
	var cM, et, eu int64
	var ev float64
	_, _, _, _ = cT, c2, dS, es
	cN = m.G0
	b = cN - 128
	m.G0 = b
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	Z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	et = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 41659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 29282
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+106922, b+16)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cL = m.G1
	Fn8894(m, cL+41649, 604, cL+1770)
	a = m.M
	E = 0
f:
	m.G0 = b + 128
	return E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 41659
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29282
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, U+106922, b+48)
	a = m.M
	goto d
O:
	D = q + 2
	goto b
P:
	D = q + 3
	goto b
g:
	a0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[273])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[274])))
	if a1 < 1 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c1 != 80 {
		goto v
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[274]))) = a3
	I = *(*int32)(unsafe.Add(a, uint32(a2+986484+a3<<2)+2724))
	base.MemoryFill(m, I, int32(0), int32(80))
	c2 = m.Env.PyObject_Init(m, I, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	c = I
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 1073741824 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if c5 == 0 {
		goto w
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[275])))
	bg = Fn8882(m, dd, b+84, -2147483648)
	a = m.M
	if bg != 0 {
		goto X
	}
	d = c
	e = 609
a:
	cs = m.G1
	Fn8894(m, cs+41649, e, cs+1770)
	a = m.M
	j = d
	i = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		E = i
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		E = i
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		E = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = i
	goto f
y:
	aT = 0
	aU = (aT - l2) & 3
	if aU == aT {
		am = l2
		goto Y
	}
	ak = b + 112 + l2<<2
	aV = aU
	al = l2
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		D = al
		goto b
	}
	aW = al + 1
	aX = aV + -1
	if aX != 0 {
		ak = ak + 4
		aV = aX
		al = aW
		goto Z
	}
	am = aW
Y:
	if uint32(l2+-1) < 3 {
		goto g
	}
	p = b + 112 + am<<2
	q = am
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX == 0 {
		D = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cY != 0 {
		goto ab
	}
	D = q + 1
	goto b
L:
	aj = 0
	cU = m.G1
	cV = Fn9055(m, l3, aK, b+80, aj, b+112, l2, F, cU+41659, aj)
	a = m.M
	if cV < aj {
		goto d
	}
	goto y
r:
	if l2 != 4 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = 0
	cP = m.G1
	cQ = Fn9055(m, l3, aK, b+80, ae, b+112, l2, F, cP+41659, ae)
	a = m.M
	if cQ < ae {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto y
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto t
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto u
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cZ == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c0 == 0 {
		goto P
	}
	aY = 4
	aZ = q + aY
	if aZ != aY {
		p = p + 16
		q = aZ
		goto aa
	}
	goto g
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+152))
	a4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto Q
	}
	a5 = 604
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		d = a6
		e = a5
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	d = a8
	e = a5
	goto a
w:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	J = 606
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	u = Fn8882(m, db, b+84, -2147483647)
	a = m.M
	if u == bd {
		d = c
		e = J
		goto a
	}
	ar = 0
	Fn8927(m, u, ar, ar, ar)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		d = c
		e = J
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = J
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if t == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	if t != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c7 != 0 {
		goto W
	}
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	bh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[277])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[278])))
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, de, as, df)
	a = m.M
	if v == 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		at = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
	at = v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967298
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto al
	}
	d = c
	e = 613
	goto a
ak:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto B
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bj, dh)
	a = m.M
	if di != 0 {
		goto am
	}
	d = c
	e = 610
	goto a
B:
	bk = Fn8892(m, as)
	a = m.M
	if bk != 0 {
		at = bk
		goto A
	}
	d = c
	e = 610
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	dj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[279])))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		bn = au
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[279])))
	bn = dl
an:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	dm = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[279])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		bp = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[279])))
	bp = do
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	dp = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bq {
		goto ap
	}
	dq = m.G14
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq + 1
ap:
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[280])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bs == 0 {
		goto aq
	}
	du = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aw, br)
	a = m.M
	ax = du
ar:
	if ax != 0 {
		goto as
	}
	d = c
	e = 616
	goto a
aq:
	dv = m.Env.PyObject_GetAttr(m, aw, br)
	a = m.M
	ax = dv
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	dw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[281])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bu == 0 {
		goto at
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ay, bt)
	a = m.M
	az = dy
au:
	if az != 0 {
		goto av
	}
	d = c
	e = 617
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ay, bt)
	a = m.M
	az = dz
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	bv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[277])))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[282])))
	dB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aA, dB)
	a = m.M
	if w == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	h = w
C:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G32
	if dF == dG {
		goto ax
	}
	bD = b + 84
	s = 0
	x = h
	bE = -2147483648
ay:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bG = Fn8882(m, x, bD, bE)
	a = m.M
	if s == bF {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bG != 0 {
		goto az
	}
	d = c
	e = 618
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto E
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bx, dD)
	a = m.M
	if dE != 0 {
		goto aA
	}
	d = c
	e = 618
	goto a
E:
	by = Fn8892(m, aA)
	a = m.M
	if by != 0 {
		h = by
		goto C
	}
	d = c
	e = 618
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bD = b + 80
	s = aC
	x = aB
	bE = 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bL == 0 {
		d = c
		e = 619
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL
	g = m.Env.PyList_New(m, int32(4))
	a = m.M
	if g == 0 {
		d = c
		e = 620
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bM {
		bN = aD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bN = dH
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		bQ = aE
		y = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = dJ
	y = dI
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	dK = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K < 1073741824 {
		goto aF
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
G:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dN
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bU == 0 {
		goto aG
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV != 0 {
		goto aH
	}
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+10760, b)
	a = m.M
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cr = m.G1
	Fn8894(m, cr+41649, 620, cr+1770)
	a = m.M
	j = c
	i = 0
	goto c
aF:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = K + 1
	if K == 1073741823 {
		goto G
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = K + 2
	goto G
aH:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[283])))
	dV = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bS, dU, g)
	a = m.M
	if dV < 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[279])))
	if z == bY {
		goto aJ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = m.G27
	if bZ != dX {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = dY & 1
J:
	if aF == 0 {
		goto aL
	}
aJ:
	A = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[277])))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	b1 = Fn8878(m, A+856436, 0, d1, c, d2, d3, d4)
	a = m.M
	if b1 != 0 {
		f = b1
		goto o
	}
	d = c
	e = 624
	goto a
o:
	b9 = 0
	B = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[287])))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[285])))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[277])))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[288])))
	k = Fn8878(m, B+856484, b9, d9, c, ea, eb, ec)
	a = m.M
	if k != 0 {
		goto aM
	}
	L = 0
	N = 718
p:
	cj = m.G1
	Fn8894(m, cj+41649, N, cj+1770)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = L
	aI = b9
	aJ = ep
aN:
	if 1073741823 < aJ {
		goto K
	}
	ck = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if k == 0 {
		n = aH
		o = aI
		goto q
	}
	O = aH
	P = aI
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		n = O
		o = P
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		n = O
		o = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = O
	o = P
q:
	if n == 0 {
		j = c
		i = o
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		j = c
		i = o
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		j = c
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = c
	i = o
	goto c
aL:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = m.G5
	aG = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[277])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[285])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[284])))
	if d5 != d6 {
		goto aP
	}
	b5 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[289])))
	b6 = Fn8878(m, b5+856452, 0, b4, c, b3, b2, d7)
	a = m.M
	if b6 != 0 {
		f = b6
		goto o
	}
	d = c
	e = 634
	goto a
aK:
	dZ = m.G25
	if bZ == dZ {
		ev = *(*float64)(unsafe.Add(a, uint32(z)+8))
		aF = base.F64_eq(ev, float64(0))
		goto J
	}
	d0 = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	b0 = Fn9119(m, d0)
	a = m.M
	if 0 <= b0 {
		aF = b0
		goto J
	}
	d = c
	e = 622
	goto a
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[290])))
	b8 = Fn8878(m, b7+856468, 0, b4, c, b3, b2, d8)
	a = m.M
	if b8 != 0 {
		f = b8
		goto o
	}
	d = c
	e = 650
	goto a
aM:
	ca = 0
	C = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[291])))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285])))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277])))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	l = Fn8878(m, C+856500, ca, ed, c, ee, ef, eg)
	a = m.M
	if l == 0 {
		L = ca
		N = 723
		goto p
	}
	eh = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[293])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if cc == 0 {
		goto aQ
	}
	ej = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, k)
	a = m.M
	cd = ej
aR:
	if 0 <= cd {
		goto aS
	}
	L = l
	N = 733
	goto p
aQ:
	ek = m.Env.PyObject_SetAttr(m, f, cb, k)
	a = m.M
	cd = ek
	goto aR
aS:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[294])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cf == 0 {
		goto aT
	}
	en = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, f, ce, l)
	a = m.M
	cg = en
aU:
	if 0 <= cg {
		goto aV
	}
	L = l
	N = 734
	goto p
aT:
	eo = m.Env.PyObject_SetAttr(m, f, ce, l)
	a = m.M
	cg = eo
	goto aU
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ch <= 1073741823) {
		O = l
		P = f
		goto aO
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	aH = l
	aI = f
	aJ = ci
	goto aN
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, b, ak, c6, O, aO, al, aP, am, aQ, an, aR, ao, aS, ap, c7 int32
	var c8, aq, aT, ar, aU, as, aV, at, aW, P, c9, da, db, au, dc, dd int32
	var aX, aY, av, aZ, aw, de, a0, a1, ax, E, F, df, dg, dh, di, a2 int32
	var a3, dj, a4, a5, ay, k, c, dk, a6, dl, dm, a7, a8, dn, a9, do int32
	var ba, dp, dq, g, dr, bb, ds, bc, dt, du, l, bd, be, dv, bf, dw int32
	var bg, dx, dy, bh, bi, bj, bk, dz, bl, dA, bm, dB, dC, bn, dD, bo int32
	var dE, bp, dF, dG, bq, dH, br, dI, bs, dJ, dK, d, dL, bt, dM, az int32
	var dN, H, bu, bv, dO, dP, dQ, bw, r, bx, by, bz, bA, aA, bB, bC int32
	var aB, bD, bE, bF, bG, dR, h, dS, bH, dT, bI, dU, dV, bJ, bK, bL int32
	var s, dW, aC, t, dX, bM, aD, bN, aE, bO, dY, u, f, i, dZ, bP int32
	var d0, bQ, d1, d2, j, d3, bR, d4, bS, d5, d6, bT, Q, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, I, d7, v, n, d8, b2, d9, ea, eb, ec, ed int32
	var aF, b3, b4, aG, ee, b5, aH, b6, ef, eg, aI, eh, R, b7, S, b8 int32
	var b9, ca, T, cb, cc, cd, ce, cf, cg, G, ei, aJ, w, ej, ch, aK int32
	var ci, aL, cj, ek, x, y, z, el, ck, em, cl, en, eo, o, ep, cm int32
	var eq, cn, er, es, co, cp, cq, cr, cs, ct, cu, cv, cw, et, eu, ev int32
	var U, cx, cy, cz, cA, cB, cC, V, W, X, cD, cE, aM, cF, cG, Y int32
	var Z, aa, cH, cI, A, p, cJ, aN, B, C, D, cK, cL, J, cM, e int32
	var q, ab, cN, cO, ac, cP, cQ, ad, cR, cS, ae, cT, cU, K, af, ew int32
	var ex, ey, ag, cV, cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, L int32
	var N int32
	var c4, ez, eA int64
	_, _ = db, ey
	c5 = m.G0
	b = c5 - 112
	m.G0 = b
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	ak = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	ez = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto E
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29282
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+106922, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c3 = m.G1
	Fn8894(m, c3+83686, 1055, c3+1770)
	a = m.M
	L = b
	N = 0
f:
	m.G0 = L + 112
	return N
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, af+106922, b+32)
	a = m.M
	goto d
aa:
	K = F + 2
	goto c
ab:
	K = F + 3
	goto c
g:
	dj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[298])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if a6 == 0 {
		goto ac
	}
	dl = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a7 = dl
ad:
	a8 = 0
	if a8 <= a7 {
		goto ae
	}
	J = 1056
h:
	cM = m.G1
	Fn8894(m, cM+83686, J, cM+1770)
	a = m.M
	e = b
	q = a8
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ab == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ac == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ae == 0 {
		L = e
		N = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		L = e
		N = q
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		L = e
		N = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = e
	N = q
	goto f
I:
	aX = 0
	aY = (aX - l2) & 3
	if aY == aX {
		ax = l2
		goto af
	}
	av = b + 96 + l2<<2
	aZ = aY
	aw = l2
ag:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de == 0 {
		K = aw
		goto c
	}
	a0 = aw + 1
	a1 = aZ + -1
	if a1 != 0 {
		av = av + 4
		aZ = a1
		aw = a0
		goto ag
	}
	ax = a0
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	E = b + 96 + ax<<2
	F = ax
ah:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if df == 0 {
		K = F
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dg != 0 {
		goto ai
	}
	K = F + 1
	goto c
X:
	au = 0
	dc = m.G1
	dd = Fn9055(m, l3, aO, b+64, au, b+96, l2, O, dc+87399, au)
	a = m.M
	if dd < au {
		goto d
	}
	goto I
E:
	if l2 != 4 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto g
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 0
	c7 = m.G1
	c8 = Fn9055(m, l3, aO, b+64, ap, b+96, l2, O, c7+87399, ap)
	a = m.M
	if c8 < ap {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	goto G
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto H
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dh == 0 {
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if di == 0 {
		goto ab
	}
	a2 = 4
	a3 = F + a2
	if a3 != a2 {
		E = E + 16
		F = a3
		goto ah
	}
	goto g
ac:
	dm = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a7 = dm
	goto ad
ae:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[299])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto ar
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	g = dp
as:
	if g != 0 {
		goto at
	}
	J = 1057
	goto h
ar:
	dq = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	g = dq
	goto as
at:
	dr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[300])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bc == 0 {
		goto au
	}
	dt = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	l = dt
av:
	if l != 0 {
		goto aw
	}
	Y = 1057
	Z = g
	aa = 0
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		A = Y
		p = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		A = Y
		p = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = Y
	p = aa
a:
	cJ = m.G1
	Fn8894(m, cJ+83686, A, cJ+1770)
	a = m.M
	aN = 0
	if p == aN {
		e = b
		q = aN
		goto i
	}
	B = b
	C = aN
	D = p
j:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		e = B
		q = C
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		e = B
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = B
	q = C
	goto i
au:
	du = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	l = du
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dv = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[301])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bg == 0 {
		goto ay
	}
	dx = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, l)
	a = m.M
	bh = dx
az:
	bi = 0
	if bi <= bh {
		goto aA
	}
	V = 1057
	W = l
	X = bi
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		A = V
		p = X
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		A = V
		p = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	p = X
	goto a
ay:
	dy = m.Env.PyObject_SetAttr(m, c, bf, l)
	a = m.M
	bh = dy
	goto az
aC:
	cG = m.G1
	Fn8894(m, cG+83686, 1066, cG+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
k:
	Fn8885(m, s, f, u, i)
	a = m.M
	A = 1069
	p = d
	goto a
u:
	cF = m.G1
	Fn8894(m, cF+83686, aM, cF+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
aD:
	Fn8885(m, G, x, y, z)
	a = m.M
	aM = 1073
	goto u
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dz = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[302])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bm == 0 {
		goto aE
	}
	dB = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, ay)
	a = m.M
	bn = dB
aF:
	if 0 <= bn {
		goto aG
	}
	J = 1058
	goto h
aE:
	dC = m.Env.PyObject_SetAttr(m, c, bl, ay)
	a = m.M
	bn = dC
	goto aF
aG:
	dD = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[303])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bp == 0 {
		goto aH
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, a5)
	a = m.M
	bq = dF
aI:
	if 0 <= bq {
		goto aJ
	}
	J = 1059
	goto h
aH:
	dG = m.Env.PyObject_SetAttr(m, c, bo, a5)
	a = m.M
	bq = dG
	goto aI
aJ:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[304])))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bs == 0 {
		goto aK
	}
	dJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	d = dJ
aL:
	if d != 0 {
		goto aM
	}
	J = 1062
	goto h
aK:
	dK = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	d = dK
	goto aL
aM:
	dL = m.G5
	if ay != dL {
		goto L
	}
	bt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[277])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[305])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if H == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		r = H
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	r = H
M:
	bx = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if bx != -1 {
		goto aO
	}
	Y = 1066
	Z = r
	aa = d
	goto ax
v:
	dS = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[306])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bI == 0 {
		goto aP
	}
	dU = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, h)
	a = m.M
	bJ = dU
aQ:
	if bJ < 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aC = dW
aS:
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t == 0 {
		goto aT
	}
	dX = m.G5
	if t != dX {
		goto aU
	}
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM != 0 {
		aC = bM
		goto aS
	}
	aD = 0
	u = aD
	f = aD
	i = aD
aV:
	dZ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[307])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bQ == 0 {
		goto aW
	}
	d1 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	j = d1
aX:
	if j == 0 {
		goto l
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[307])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bS == 0 {
		goto aY
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, j)
	a = m.M
	bT = d5
aZ:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT < 0 {
		goto a0
	}
	if 1073741823 < Q {
		goto O
	}
	bU = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if i == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 == 0 {
		goto P
	}
b:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aJ = ei
a1:
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == 0 {
		goto a2
	}
	ej = m.G5
	if w != ej {
		goto a3
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ch != 0 {
		aJ = ch
		goto a1
	}
	aK = 0
	x = aK
	y = aK
	z = aK
a4:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[308])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto a5
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	o = en
a6:
	if o == 0 {
		goto Q
	}
	ep = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[308])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cn == 0 {
		goto a7
	}
	er = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, o)
	a = m.M
	co = er
a8:
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if x == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		B = b
		C = cA
		D = d
		goto j
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	B = b
	C = cC
	D = d
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = dR
	goto v
L:
	bC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[279])))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bD {
		h = aB
		goto v
	}
	bE = bC + 989044
	bF = aB
	bG = bD
	goto S
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto T
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bv, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	aM = 1066
	goto u
T:
	bw = Fn8892(m, az)
	a = m.M
	if bw != 0 {
		r = bw
		goto M
	}
	aM = 1066
	goto u
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aO:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bx == 0 {
		goto L
	}
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[309])))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bB {
		h = aA
		goto v
	}
	bE = bA + 989048
	bF = aA
	bG = bB
	goto S
aP:
	dV = m.Env.PyObject_SetAttr(m, c, bH, h)
	a = m.M
	bJ = dV
	goto aQ
aR:
	if h == 0 {
		goto aC
	}
	V = 1066
	W = h
	X = d
	goto aB
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
bb:
	dY = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aE
	i = dY
	goto aV
aW:
	d2 = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	j = d2
	goto aX
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d7 = m.G4
	if I == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if v != n {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	S = I
bd:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	if T == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto b
	}
	goto P
aY:
	d6 = m.Env.PyObject_SetAttr(m, c, bR, j)
	a = m.M
	bT = d6
	goto aZ
a0:
	if 1073741823 < Q {
		goto l
	}
	b1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if b2&67108864 == 0 {
		goto be
	}
	d9 = Fn8901(m, v, n)
	a = m.M
	aI = d9
V:
	if aI == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	R = eh
W:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = b7
	if R == b7 {
		goto A
	}
	S = R
	goto bd
be:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if ec&1073741824 == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aF == 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if b3 < 1 {
		goto k
	}
	b4 = b3
	aG = aF + 16
bg:
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ee == n {
		R = I
		goto W
	}
	b5 = b4 + -1
	if b5 == 0 {
		goto k
	}
	b4 = b5
	aG = aG + 4
	goto bg
n:
	eg = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aI = eg
	goto V
bf:
	aH = v
bh:
	if aH == 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if b6 != n {
		aH = b6
		goto bh
	}
	R = I
	goto W
bi:
	ef = m.G23
	aI = base.B2i32(n == ef)
	goto V
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bk:
	ek = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = aL
	y = w
	z = ek
	goto a4
a5:
	eo = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	o = eo
	goto a6
Q:
	Fn8853(m, o)
	a = m.M
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn8884(m, G, eu)
	a = m.M
	if ev == 0 {
		goto aD
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cx
	if U == cx {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	Fn8885(m, G, x, y, z)
	a = m.M
	goto m
a7:
	es = m.Env.PyObject_SetAttr(m, c, cm, o)
	a = m.M
	co = es
	goto a8
}
func Fn10256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aw, cJ, ae, af, ax, ag, ay, ah, cK, cL, az, cM, L, aA int32
	var ai, cN, N, cO, cP, cQ, O, aB, aC, P, aD, aj, ak, aE, cR, Q int32
	var aF, d, c, aG, cS, aH, cT, aI, cU, C, cV, aJ, aK, aL, cW, cX int32
	var cY, R, aM, aN, aO, cZ, D, aP, aQ, aR, c0, c1, aS, c2, aT, c3 int32
	var c4, i, c5, I, c6, c7, al, c8, c9, da, aU, t, db, dc, dd, de int32
	var df, am, aV, aW, aX, dg, J, aY, aZ, dh, an, a0, di, dj, dk, a1 int32
	var dl, a2, dm, dn, o, do, dp, dq, dr, a3, a4, a5, a6, a7, v, ds int32
	var dt, du, a8, a9, ba, S, ao, dv, dw, dx, bb, bc, dy, dz, p, bd int32
	var be, bf, bg, dA, dB, bh, bi, ap, bj, bk, bl, dC, bm, dD, bn, dE int32
	var dF, E, aq, bo, bp, dG, dH, dI, bq, dJ, br, dK, bs, dL, dM, w int32
	var bt, bu, bv, bw, dN, bx, dO, by, dP, dQ, ar, bz, bA, e, dR, bB int32
	var dS, bC, dT, dU, q, bD, bE, dV, dW, f, bF, as, bG, bH, bI, dX int32
	var dY, dZ, d0, bJ, bK, d1, d2, d3, d4, bL, bM, bN, bO, d5, d6, T int32
	var bP, bQ, bR, bS, d7, bT, d8, bU, d9, ea, F, bV, bW, eb, ec, bX int32
	var ed, bY, ee, ef, u, bZ, at, b0, G, x, b1, b2, b3, b4, eg, b5 int32
	var eh, b6, ei, ej, b7, b8, b9, ek, ca, el, cb, em, en, r, eo, ep int32
	var eq, er, cc, cd, ce, cf, cg, ch, es, et, U, ci, cj, ck, cl, cm int32
	var cn, co, V, W, cp, cq, k, l, cr, X, Y, Z, y, H, z, A int32
	var B, cs, ct, cu, cv, cw, cx, cy, cz, h, g, j, cA, eu, au, aa int32
	var ab, av, cB, n, s, cC, cD, ac, cE, cF, ad, cG, cH, K int32
	var ev int64
	_, _, _ = cQ, cV, cY
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto l
	}
	if ae == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 68816
	cV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aJ = C + 7868
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ad
	}
	aK = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto af
	}
	aL = C + 29282
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, C+106922, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	aO = m.G1
	Fn10062(m, aO+68749, 733, aO+1036)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
u:
	aP = 734
	if D == 0 {
		k = d
		l = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	c0 = m.G5
	if D == c0 {
		goto ah
	}
	c1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[315])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aT == 0 {
		goto ai
	}
	c3 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	i = c3
aj:
	if i == 0 {
		k = d
		l = aP
		goto b
	}
	c5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[316])))
	c6 = m.G5
	if I != c6 {
		goto ak
	}
	c7 = m.G5
	if i != c7 {
		goto g
	}
	J = 1
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if J == 0 {
		goto al
	}
ah:
	dh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[314])))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		n = an
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[314])))
	n = dj
	s = d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		K = n
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		K = n
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	K = n
	goto f
am:
	cZ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	D = cZ
	goto u
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
an:
	cS = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[313])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aI == 0 {
		goto am
	}
	cU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	D = cU
	goto u
r:
	switch l2 + -1 {
	case 0:
		aj = 0
		goto y
	case 1:
		goto ao
	default:
		goto aa
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
s:
	ah = 0
	cK = m.G1
	cL = Fn10163(m, l3, l1+l2<<2, b+64, ah, b+56, l2, ae, cK+68816, ah)
	a = m.M
	if cL < ah {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		ai = az
		goto ap
	}
	cM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[312])))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ai = L
ap:
	if l2 != 0 {
		d = ai
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cN != 0 {
		d = ai
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 68816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 107542
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+106922, b+32)
	a = m.M
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto s
Z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if aj != 0 {
		d = aj
		goto i
	}
	cR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[312])))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto i
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aj = P
	goto y
ab:
	aJ = C + 8549
	goto ac
ad:
	aK = 1
	goto ae
af:
	aL = C + 107542
	goto ag
z:
	if 1073741823 < au {
		n = aa
		s = ab
		goto c
	}
	cB = au + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cB
	if cB != 0 {
		n = aa
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	n = aa
	s = ab
	goto c
a:
	cA = m.G1
	Fn10062(m, cA+68749, j, cA+1036)
	a = m.M
	if g != 0 {
		goto aw
	}
	n = 0
	s = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	h = cx
	g = cy
	j = cz
	goto a
j:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if y == 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		h = z
		g = A
		j = B
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cw = y
	cx = z
	cy = A
	cz = B
	goto A
k:
	y = 0
	H = X
	z = d
	A = Y
	B = Z
	goto j
b:
	cr = m.G1
	Fn10062(m, cr+68749, l, cr+1036)
	a = m.M
	n = 0
	s = k
	goto c
al:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[317])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a2 == 0 {
		goto ax
	}
	dm = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	o = dm
ay:
	if o != 0 {
		goto az
	}
	k = d
	l = 736
	goto b
ai:
	c4 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	i = c4
	goto aj
aA:
	dg = m.Env.PyUnicode_Equal(m, i, I)
	a = m.M
	J = base.B2i32(dg != 0)
	goto h
g:
	aU = 734
	t = m.Env.PyObject_RichCompare(m, i, I, int32(2))
	a = m.M
	if t != 0 {
		goto aB
	}
	X = i
	Y = 0
	Z = aU
	goto k
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = m.G25
	if al == c8 {
		goto g
	}
	c9 = m.G27
	if al != c9 {
		goto aC
	}
	if i != I {
		goto g
	}
	J = 1
	goto h
aC:
	da = m.G33
	if al != da {
		goto g
	}
	if i != I {
		goto aA
	}
	J = 1
	goto h
aB:
	db = m.G26
	if t == db {
		goto C
	}
	dc = m.G14
	if t == dc {
		goto C
	}
	dd = m.G5
	if t != dd {
		goto aD
	}
C:
	de = m.G26
	am = base.B2i32(t == de)
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if am < aX {
		X = i
		Y = aX
		Z = aU
		goto k
	}
	J = am
	goto h
aD:
	df = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	am = df
	goto aE
ax:
	dn = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	o = dn
	goto ay
az:
	do = m.G26
	if o == do {
		goto E
	}
	dp = m.G14
	if o == dp {
		goto E
	}
	dq = m.G5
	if o != dq {
		goto aF
	}
E:
	dr = m.G26
	a5 = base.B2i32(o == dr)
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if a5 == 0 {
		goto aH
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto aI
	}
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+53058)
	a = m.M
	k = d
	l = 738
	goto b
aF:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto aG
	}
	X = o
	Y = a3
	Z = 736
	goto k
aH:
	dC = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[318])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bn == 0 {
		goto aJ
	}
	dE = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	E = dE
aK:
	aq = 739
	if E == 0 {
		k = d
		l = aq
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	dG = m.G5
	if E == dG {
		e = d
		goto o
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[319])))
	bq = Fn10194(m, d, dI)
	a = m.M
	if bq < 0 {
		k = d
		l = aq
		goto b
	}
	if bq != 0 {
		goto H
	}
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[318])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bs == 0 {
		goto aL
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = dL
aM:
	if w == 0 {
		k = d
		l = aq
		goto b
	}
	bt = 0
	bu = Fn10216(m, d, w)
	a = m.M
	if bt <= bu {
		goto aN
	}
	X = w
	Y = bt
	Z = 739
	goto k
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9 = b + 68
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[320])))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[321])))
	if ao != dv {
		goto aP
	}
	bb = 24
aQ:
	bc = *(*int32)(unsafe.Add(a, uint32(S+bb)))
	if bc == 0 {
		goto I
	}
	dy = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, a9, -2147483646, 0)
	a = m.M
	p = dy
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bf = 738
	if p == 0 {
		k = d
		l = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bh = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto p
	}
	ap = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		bk = ap
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj
aT:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if bh != 0 {
		n = bh
		s = d
		goto c
	}
	k = d
	l = bf
	goto b
I:
	dz = m.Env.PyObject_VectorcallDict(m, S, a9, int32(-2147483646), int32(0))
	a = m.M
	p = dz
	goto aR
aP:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+85)))
	if dw&8 == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	bb = dx
	goto aQ
aJ:
	dF = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	E = dF
	goto aK
o:
	dR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[313])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bC == 0 {
		goto aU
	}
	dT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	q = dT
aV:
	bD = 741
	if q == 0 {
		k = e
		l = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bE + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto q
	}
	as = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		bH = as
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG
aX:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f == 0 {
		k = e
		l = bD
		goto b
	}
	dX = m.G26
	if f == dX {
		goto K
	}
	dY = m.G14
	if f == dY {
		goto K
	}
	dZ = m.G5
	if f != dZ {
		goto aY
	}
K:
	d0 = m.G26
	bK = base.B2i32(f == d0)
aZ:
	if bK != 0 {
		goto L
	}
	d1 = m.G26
	if e == d1 {
		goto M
	}
	d2 = m.G14
	if e == d2 {
		goto M
	}
	d3 = m.G5
	if e != d3 {
		goto a0
	}
M:
	d4 = m.G26
	bM = base.B2i32(e == d4)
a1:
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a2:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if T != 0 {
		goto a3
	}
	h = e
	g = f
	j = 743
	goto a
H:
	dN = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[318])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if by == 0 {
		goto a4
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	ar = dP
a5:
	if ar != 0 {
		goto a6
	}
	k = d
	l = 740
	goto b
aL:
	dM = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = dM
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if bu == 0 {
		e = d
		goto o
	}
	goto H
a4:
	dQ = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	ar = dQ
	goto a5
a6:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	e = ar
	goto o
aU:
	dU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	q = dU
	goto aV
aY:
	bJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aZ
	}
	h = e
	g = f
	j = 742
	goto a
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		h = e
		g = f
		j = W
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		h = e
		g = f
		j = W
		goto a
	}
	cw = V
	cx = e
	cy = f
	cz = W
	goto A
d:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn <= 1073741823 {
		goto a7
	}
	n = f
	s = e
	goto c
R:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto d
L:
	d7 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[318])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bU == 0 {
		goto a8
	}
	d9 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	F = d9
a9:
	if F != 0 {
		goto ba
	}
	h = e
	g = f
	j = 744
	goto a
a0:
	bL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bL {
		bM = bL
		goto a1
	}
	h = e
	g = f
	j = 742
	goto a
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS == 0 {
		cm = T
		goto R
	}
	goto d
a8:
	ea = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	F = ea
	goto a9
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	eb = m.G5
	if F == eb {
		goto d
	}
	ec = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[318])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bY == 0 {
		goto bb
	}
	ee = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	u = ee
bc:
	if u != 0 {
		goto bd
	}
	h = e
	g = f
	j = 745
	goto a
bb:
	ef = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	u = ef
	goto bc
bd:
	bZ = 0
	at = 745
	b0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if b0 == -1 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	G = m.Env.PyLong_FromSsize_t(m, b0)
	a = m.M
	if G == 0 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	x = Fn10217(m, u, G, 1)
	a = m.M
	if x == 0 {
		y = G
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	eg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[318])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b6 == 0 {
		goto be
	}
	ei = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, c, b5, x)
	a = m.M
	b7 = ei
bf:
	if 0 <= b7 {
		goto bg
	}
	V = x
	W = 745
	goto Q
be:
	ej = m.Env.PyObject_SetAttr(m, c, b5, x)
	a = m.M
	b7 = ej
	goto bf
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ek = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[318])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cb == 0 {
		goto bh
	}
	em = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = em
bi:
	if r != 0 {
		goto bj
	}
	h = e
	g = f
	j = 746
	goto a
bh:
	en = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = en
	goto bi
bj:
	eo = m.G26
	if r == eo {
		goto W
	}
	ep = m.G14
	if r == ep {
		goto W
	}
	eq = m.G5
	if r != eq {
		goto bk
	}
W:
	er = m.G26
	cd = base.B2i32(r == er)
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if cd != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bm:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if U != 0 {
		goto bn
	}
	h = e
	g = f
	j = 747
	goto a
bk:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto bl
	}
	V = r
	W = 746
	goto Q
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto d
	}
	cm = U
	goto R
a7:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	au = co
	aa = f
	ab = e
	av = f
	goto z
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	au = eu
	aa = 0
	ab = h
	av = g
	goto z
}
func Fn11102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, aw, cN, G, ax, aa, ay, ab, az, ac, cO, cP, ad, aA, ae int32
	var aB, H, cQ, cR, cS, af, cT, cU, aC, ag, ah, aD, cV, aE, aF, ai int32
	var r, s, cW, cX, cY, cZ, aG, c0, aj, I, aH, c1, ak, c2, A, aI int32
	var aJ, c3, c4, c5, aK, i, c6, c7, al, am, aL, aM, aN, aO, t, aP int32
	var B, aQ, c8, c9, da, db, dc, dd, de, df, dg, dh, aR, di, aS, aT int32
	var aU, aV, k, dj, aW, aX, l, dk, aY, aZ, a0, c, dl, a1, a2, n int32
	var a3, a4, a5, J, dm, a6, o, dn, K, an, a7, a8, a9, ba, u, C int32
	var bb, bc, ao, L, bd, be, bf, bg, bh, bi, bj, bk, bl, D, do, ap int32
	var p, dp, bm, aq, bn, ar, bo, dq, N, e, f, dr, bp, ds, bq, dt int32
	var du, g, br, dv, dw, d, bs, as, bt, bu, bv, bw, bx, dx, q, by int32
	var dy, dz, O, bz, bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK int32
	var bL, bM, dA, bN, dB, bO, dC, bP, at, bQ, bR, bS, bT, v, w, x int32
	var y, dD, bU, dE, dF, dG, bV, dH, dI, dJ, dK, h, bW, bX, bY, bZ int32
	var dL, dM, dN, dO, dP, au, b0, b1, dQ, av, b2, Q, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, dR, dS, cp, dT, dU, dV, dW, z, cq, cr, cs, ct, dX int32
	var dY, cu, cv, dZ, d0, S, cw, cx, T, cy, cz, U, cA, cB, cC, j int32
	var V, cD, cE, W, cF, cG, E, X, d1, d2, d3, Y, cH, cI, Z, cJ int32
	var cK, cL, F int32
	var d4 int64
	_, _ = cS, d3
	cM = m.G0
	b = cM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	d4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	if l3 == 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto F
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29282
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, H+106922, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cL = m.G1
	Fn10774(m, cL+7026, 1020, cL+3421)
	a = m.M
	F = 0
g:
	m.G0 = b + 112
	return F
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29282
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, X+106922, b+32)
	a = m.M
	goto e
ad:
	E = r + 2
	goto c
ae:
	E = r + 3
	goto c
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[326])))
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[327])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if A == I {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		i = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
	i = A
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ag
	}
	t = 0
	aP = -2147483643
	B = i
	aQ = b + 64 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c8 = m.G79
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = m.G80
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	dc = m.G21
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	de = m.G81
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	dg = m.G70
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	aR = 0
	di = Fn10766(m, B, aQ, aP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	if t == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto i
	}
	dj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[328])))
	l = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if l == 0 {
		goto ai
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dk)+136))
	if aY != 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		c = l
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	c = l
I:
	dl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[329])))
	n = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if n == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	a6 = a3
	o = n
an:
	dn = m.G32
	if a6 == dn {
		goto ao
	}
	u = 0
	C = o
	bb = b + 68
	bc = -2147483648
ap:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	L = Fn10766(m, C, bb, bc, ao)
	a = m.M
	if u == ao {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if L == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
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
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = do
aq:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ar
	}
	dp = m.G5
	if p != dp {
		goto as
	}
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bm != 0 {
		ap = bm
		goto aq
	}
	aq = 0
	N = aq
	e = aq
	f = aq
at:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[330])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto au
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, aj, bp)
	a = m.M
	g = dt
av:
	if g == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, dw, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto n
	}
	as = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		bu = as
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt
ax:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[333])))
	if q == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
aA:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[334])))
	O = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483647), q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if O != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
b:
	bT = m.G1
	Fn10774(m, bT+7026, 1028, bT+3421)
	a = m.M
	Fn10976(m, D, b+108, b+104, b+100)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+64))
	if bU != 0 {
		goto aC
	}
	dE = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if h == 0 {
		goto o
	}
	dL = m.G26
	if h == dL {
		goto S
	}
	dM = m.G14
	if h == dM {
		goto S
	}
	dN = m.G5
	if h != dN {
		goto aD
	}
S:
	dO = m.G26
	au = base.B2i32(h == dO)
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if au < 0 {
		goto o
	}
	if au != 0 {
		goto aF
	}
	dQ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10798(m, dQ, v, w, x)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = N
	if Q == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	cC = m.G1
	Fn10774(m, cC+7026, 1021, cC+3421)
	a = m.M
	j = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		F = j
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		F = j
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		F = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = j
	goto g
U:
	aC = (2 - l2) & 3
	if aC == 0 {
		ai = l2
		goto aG
	}
	ag = l2
	ah = b + 56 + l2<<2
	aD = aC
aH:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cV == 0 {
		E = ag
		goto c
	}
	aE = ag + 1
	aF = aD + -1
	if aF != 0 {
		ag = aE
		ah = ah + 4
		aD = aF
		goto aH
	}
	ai = aE
aG:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = ai
	s = b + 56 + ai<<2
aI:
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if cW == 0 {
		E = r
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cX != 0 {
		goto aJ
	}
	E = r + 1
	goto c
aa:
	af = 0
	cT = m.G1
	cU = Fn10963(m, l3, ax, b+64, af, b+56, l2, G, cT+7191, af)
	a = m.M
	if cU < af {
		goto e
	}
	goto U
E:
	if l2 != 2 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto h
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	cO = m.G1
	cP = Fn10963(m, l3, ax, b+64, ac, b+56, l2, G, cO+7191, ac)
	a = m.M
	if cP < ac {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto U
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto F
aJ:
	cY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cY == 0 {
		goto ad
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cZ == 0 {
		goto ae
	}
	aG = r + 4
	if aG != 2 {
		r = aG
		s = s + 16
		goto aI
	}
	goto h
af:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aO
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, aJ, c4)
	a = m.M
	if c5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	aK = Fn10781(m, ak)
	a = m.M
	if aK == 0 {
		goto a
	}
	i = aK
	goto G
ag:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto V
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	t = am
	aP = 6
	B = al
	aQ = b + 64
	goto ah
ai:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetObject(m, d0, aX)
	a = m.M
	goto a
aj:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l, k, aW)
	a = m.M
	if a0 == 0 {
		goto a
	}
	c = a0
	goto I
m:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
al:
	J = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, n, k, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = dm
	o = J
	goto an
ao:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aR:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto W
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	u = an
	C = K
	bb = b + 64
	bc = 1
	goto ap
as:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bo {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo + 1
aU:
	dq = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	N = p
	e = ar
	f = dq
	goto at
au:
	du = m.Env.PyObject_GetAttr(m, aj, bp)
	a = m.M
	g = du
	goto av
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if z == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cs {
		j = O
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	if ct != 0 {
		j = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = O
	goto d
aV:
	dR = m.G1
	dS = m.Env.Py_EnterRecursiveCall(m, dR+14230)
	a = m.M
	if dS != 0 {
		goto Y
	}
	cp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		z = cp
		goto u
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT != 0 {
		goto Y
	}
	dU = m.G1
	dV = m.G24
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+53211)
	a = m.M
Y:
	z = 0
	goto u
az:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto b
	}
	at = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		bR = at
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ
aW:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = N
	if P == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dA = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[335])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dB)+64))
	if bO != 0 {
		goto aV
	}
	dC = m.Env.PyObject_Call(m, c, bN, int32(0))
	a = m.M
	z = dC
	goto u
aF:
	if v == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	if R == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		j = cm
		goto d
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	j = co
	goto d
aC:
	dF = m.G1
	dG = m.Env.Py_EnterRecursiveCall(m, dF+14230)
	a = m.M
	if dG != 0 {
		goto Z
	}
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		h = bV
		goto P
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH != 0 {
		goto Z
	}
	dI = m.G1
	dJ = m.G24
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+53211)
	a = m.M
Z:
	h = 0
	goto P
aD:
	dP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	au = dP
	goto aE
}
func Fn11386(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, d, cE, aB, cF, cG, cH, aC, aD, O, Z, aE, aF, aG, aH, aI int32
	var aJ, aa, cI, cJ, cK, cL, ab, aK, ac, aL, cM, aM, ad, cN, aN, cO int32
	var aO, aP, aQ, aR, aS, aT, aU, ae, i, D, aV, aW, af, cP, cQ, x int32
	var P, s, cR, cS, aX, aY, cT, aZ, a0, ag, E, cU, cV, ah, Q, ai int32
	var aj, R, S, ak, T, al, am, cW, cX, a1, a2, U, cY, V, a3, a4 int32
	var cZ, a5, a6, c0, n, a7, c1, a8, c2, a9, c3, ba, c4, bb, c5, bc int32
	var c6, bd, c7, be, bf, bg, an, c8, c9, da, bh, db, bi, F, bj, bk int32
	var bl, bm, dc, dd, bn, de, df, dg, dh, ao, di, dj, dk, dl, ap, dm int32
	var dn, bo, do, dp, l, aq, dq, bp, bq, dr, ds, dt, du, dv, dw, dx int32
	var ar, y, br, bs, dy, dz, dA, bt, bu, W, dB, dC, z, bv, dD, dE int32
	var dF, bw, bx, by, dG, bz, dH, t, bA, dI, bB, A, dJ, dK, dL, bC int32
	var bD, bE, bF, bG, dM, j, dN, u, bH, dO, bI, B, dP, dQ, dR, bJ int32
	var bK, bL, bM, G, dS, dT, dU, dV, o, dW, dX, as, bN, bO, bP, dY int32
	var dZ, d0, bQ, bR, bS, H, d1, d2, d3, d4, v, d5, bT, d6, d7, d8 int32
	var bU, bV, bW, I, d9, ea, eb, ec, w, ed, bX, ee, ef, eg, bY, bZ int32
	var b0, eh, ei, J, ej, ek, C, b1, b2, b3, b4, el, em, en, b5, b6 int32
	var k, b7, at, b8, eo, ep, eq, b9, ca, er, es, et, au, K, eu, ev int32
	var ew, ex, p, ey, L, cb, ez, eA, eB, cc, cd, h, N, ce, eC, eD int32
	var eE, cf, eF, eG, eH, cg, eI, eJ, eK, ch, eL, eM, eN, ci, eO, eP int32
	var eQ, cj, ck, q, r, cl, cm, g, e, f, cn, co, X, cp, cq, cr int32
	var av, aw, cs, ct, eR, eS, eT, ax, ay, cu, cv, cw, cx, b, c, eU int32
	var cy, eV, eW, az, cz, Y, eX, cA, cB, eY, eZ, e0, e1, e2, e3, cC int32
	var aA int32
	_, _, _, _, _ = cM, dW, d5, ed, ey
	cD = m.G0
	d = cD - 256
	m.G0 = d
	cE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[336])))
	if aB == 0 {
		goto B
	}
	if aB != l0 {
		goto C
	}
	aA = 0
i:
	m.G0 = d + 256
	return aA
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
D:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[336]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[337]))) = O
	Z = 0
	if O != 0 {
		goto E
	}
	b = Z
	c = 1
a:
	eU = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[336])))
	if cy == 0 {
		goto F
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[337])))
	if b^1|base.B2i32(eW == 0) != 0 {
		Y = cy
		goto G
	}
	az = m.G1
	Fn11398(m, az+21863, c, az+1730)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[336])))
	if cz == 0 {
		goto d
	}
	Y = cz
G:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[336]))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[336])))
	if e3 != 0 {
		goto H
	}
	cC = -1
I:
	aA = cC
	goto i
C:
	cF = m.G1
	cG = m.G6
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+102496)
	a = m.M
	aA = -1
	goto i
E:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
J:
	aF = m.G1
	aG = m.Env.PyImport_AddModuleRef(m, aF+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[338]))) = aG
	if aG == 0 {
		b = Z
		c = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[339]))) = aI
	if aI == 0 {
		b = Z
		c = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[338])))
	cK = m.Env.PyObject_SetAttrString(m, cI, aa+88690, cJ)
	a = m.M
	if !(aJ <= cK) {
		b = aJ
		c = 1
		goto a
	}
	cL = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ab&-65536 == 51314688 {
		goto K
	}
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ab)>>(uint(aK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 21868
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac + 58180
	aL = d + 48
	cM = m.Env.PyOS_snprintf(m, aL, int32(200), ac+79676, d+aK)
	a = m.M
	aM = 1
	ad = 0
	cN = m.Env.PyErr_WarnEx(m, ad, aL, aM)
	a = m.M
	if cN < ad {
		b = ad
		c = aM
		goto a
	}
K:
	aN = 0
	cO = m.G1
	aO = m.Env.PyTuple_New(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[340]))) = aO
	if aO == 0 {
		b = aN
		c = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+107542, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[341]))) = aR
	if aR == 0 {
		b = aP
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+107542, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[342]))) = aU
	if aU == 0 {
		b = aS
		c = 1
		goto a
	}
	ae = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ae, int32(3131))
	a = m.M
	if i == ae {
		b = ae
		c = 1
		goto a
	}
	D = i + 16
	aV = 0
	aW = aV
	af = aV
L:
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+632928+af))))
	x = aW
	P = cQ | 65280
	s = af + 1
M:
	if P&1 == 0 {
		goto N
	}
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+632928+s))))
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(cS)
	aX = 1
	R = x + aX
	S = s + aX
O:
	if 3131 <= uint32(R) {
		goto P
	}
	if P&512 == 0 {
		aW = R
		af = S
		goto L
	}
	x = R
	P = int32(uint32(P) >> 1)
	s = S
	goto M
P:
	if S != 1969 {
		goto Q
	}
	ak = 0
	T = ak
	al = ak
	am = ak
R:
	cW = m.G1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+632656+T))))
	a1 = cX & 2047
	a2 = 0
	U = m.Env.PyUnicode_DecodeUTF8(m, D+al, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = U
	if U == a2 {
		V = U
		goto j
	}
	if uint32(am) < 17 {
		V = U
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	V = cY
j:
	if V != 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	b = 0
	c = 1
	goto a
N:
	aY = s + 2
	cT = m.G1
	aZ = cT + 632928 + s
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ag = a0 & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if a0 <= -1 {
		goto T
	}
	ah = aY
	Q = E
	ai = ag
k:
	aj = Q + 3
	if aj == 0 {
		goto U
	}
	base.MemoryCopy(m, D+x, D+(x-(ai+Q))+-3, aj)
U:
	R = aj + x
	S = ah
	goto O
T:
	if !(base.I32_extend8_s(E) < 0) {
		ah = aY
		Q = E & 31
		ai = E<<2&384 + ag
		goto k
	}
	cU = m.G1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+632928+s+2))))
	ah = s + 3
	Q = cV
	ai = E<<7&16256 + ag
	goto k
l:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = cw
	c = cx
	goto a
Q:
	eR = m.G1
	eS = m.G6
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+78180)
	a = m.M
	ax = 1
	ay = 0
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		b = ay
		c = ax
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		b = ay
		c = ax
		goto a
	}
	cw = ay
	cx = ax
	goto l
V:
	c0 = m.G1
	n = D + a5
	a7 = m.Env.PyBytes_FromStringAndSize(m, n, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[343]))) = a7
	if a7 == 0 {
		goto e
	}
	c1 = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, n+2, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[344]))) = a8
	if a8 == 0 {
		goto e
	}
	c2 = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, n+24, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[345]))) = a9
	if a9 == 0 {
		goto e
	}
	c3 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, n+47, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[346]))) = ba
	if ba == 0 {
		goto e
	}
	c4 = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, n+71, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[347]))) = bb
	if bb == 0 {
		goto e
	}
	c5 = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, n+119, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[348]))) = bc
	if bc == 0 {
		goto e
	}
	c6 = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, n+123, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[349]))) = bd
	if bd == 0 {
		goto e
	}
	c7 = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, n+159, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[350]))) = be
	if be == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	an = 144
W:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+1025812+an)))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		goto g
	}
	bh = an + 4
	if bh != 436 {
		an = bh
		goto W
	}
	db = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	bi = 1
	F = m.Env.PyTuple_Pack(m, bi, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bj = m.G1
	bk = Fn11387(m, 0, bj+890224, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[351]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		bn = bk
		goto Y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[351])))
	bn = dd
Y:
	if bn != 0 {
		goto n
	}
X:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto n
	}
	b = bi
	c = 1
	goto a
S:
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cZ+1025812+T+144))) = V
	a5 = al + a1
	a6 = am + 1
	if a6 != 65 {
		T = T + 4
		al = a5
		am = a6
		goto R
	}
	goto V
e:
	av = 1
	aw = 0
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		b = aw
		c = av
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct == 0 {
		cw = aw
		cx = av
		goto l
	}
	b = aw
	c = av
	goto a
n:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto c
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[352])))
	if dh == 0 {
		goto aa
	}
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[336])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[353])))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[354])))
	dl = m.Env.PyObject_SetAttr(m, di, dj, dk)
	a = m.M
	if dl < 0 {
		goto c
	}
aa:
	ap = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	dm = m.G1
	dn = m.Env.PyDict_GetItemString(m, ap, dm+21868)
	a = m.M
	if dn != 0 {
		goto ab
	}
	bo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[336])))
	dp = m.Env.PyDict_SetItemString(m, ap, bo+21868, do)
	a = m.M
	if dp < 0 {
		goto c
	}
ab:
	l = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358]))) = l + 1026204
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[359]))) = l + 1026180
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[360]))) = l + 1026128
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dq
	bp = 1
	bq = m.Env.PyTuple_FromArray(m, d+48, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[361]))) = bq
	if bq != 0 {
		goto ac
	}
	b = bp
	c = 1
	goto a
c:
	cr = 1
	b = cr
	c = cr
	goto a
ac:
	dr = Fn11388(m)
	a = m.M
	if dr < 0 {
		goto c
	}
	ds = Fn11389(m)
	a = m.M
	if ds < 0 {
		goto c
	}
	dt = Fn11390(m)
	a = m.M
	if dt < 0 {
		goto c
	}
	du = Fn11391(m)
	a = m.M
	if du < 0 {
		goto c
	}
	dv = Fn11392(m)
	a = m.M
	if dv < 0 {
		goto c
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[362])))
	ar = 0
	y = Fn11393(m, dx, ar, ar)
	a = m.M
	if y == ar {
		goto c
	}
	br = 0
	bs = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[337])))
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[362])))
	dA = m.Env.PyDict_SetItem(m, dy, dz, y)
	a = m.M
	if br <= dA {
		goto ad
	}
	g = y
	e = 1
	f = br
b:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = 1
	if f == 0 {
		b = X
		c = e
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		b = X
		c = e
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		b = X
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = X
	c = e
	goto a
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	W = 0
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[363])))
	z = Fn11393(m, dC, W, W)
	a = m.M
	if z == 0 {
		b = 1
		c = 2
		goto a
	}
	bv = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[337])))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[363])))
	dF = m.Env.PyDict_SetItem(m, dD, dE, z)
	a = m.M
	if !(0 <= dF) {
		g = z
		e = 2
		f = W
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	by = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	bz = 1
	dH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[365])))
	t = Fn11393(m, dH, d+48, bz)
	a = m.M
	if t == 0 {
		b = bz
		c = 3
		goto a
	}
	bA = 3
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[364])))
	A = Fn11394(m, t, bB)
	a = m.M
	if A == 0 {
		g = t
		e = bA
		f = W
		goto b
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[337])))
	dL = m.Env.PyDict_SetItem(m, dK, bB, A)
	a = m.M
	if !(0 <= dL) {
		g = t
		e = bA
		f = A
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bG = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	j = 1
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[367])))
	u = Fn11393(m, dN, d+48, j)
	a = m.M
	if u == 0 {
		b = j
		c = 4
		goto a
	}
	bH = 4
	dO = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[366])))
	B = Fn11394(m, u, bI)
	a = m.M
	if B == 0 {
		g = u
		e = bH
		f = 0
		goto b
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[337])))
	dR = m.Env.PyDict_SetItem(m, dQ, bI, B)
	a = m.M
	if dR < 0 {
		g = u
		e = bH
		f = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[368])))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[369])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[337])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[370])))
	o = Fn11395(m, G+890160, dS, 0, dT, dU, dV)
	a = m.M
	if o == 0 {
		b = j
		c = 8
		goto a
	}
	dW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
ae:
	bO = 0
	bP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[337])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[368])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, o)
	a = m.M
	if !(bO <= d0) {
		g = o
		e = 8
		f = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bS = 0
	H = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[371])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[369])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[337])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[372])))
	v = Fn11395(m, H+890176, d1, bS, d2, d3, d4)
	a = m.M
	if v == 0 {
		b = j
		c = 91
		goto a
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[337])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[371])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, v)
	a = m.M
	if !(0 <= d8) {
		g = v
		e = 91
		f = bS
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bW = 0
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[373])))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[369])))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337])))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[374])))
	w = Fn11395(m, I+890192, d9, bW, ea, eb, ec)
	a = m.M
	if w == 0 {
		b = j
		c = 110
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[337])))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[373])))
	eg = m.Env.PyDict_SetItem(m, ee, ef, w)
	a = m.M
	if !(0 <= eg) {
		g = w
		e = 110
		f = bW
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	b0 = 118
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[366])))
	J = Fn11396(m, ei)
	a = m.M
	if J == 0 {
		b = j
		c = b0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ek
	C = Fn11397(m, J, d+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if C == 0 {
		b = j
		c = b0
		goto a
	}
	b3 = 0
	b4 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[337])))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[375])))
	en = m.Env.PyDict_SetItem(m, el, em, C)
	a = m.M
	if !(b3 <= en) {
		g = C
		e = 118
		f = b3
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = j
		c = 122
		goto a
	}
	b7 = 0
	at = 122
	b8 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[376])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[377])))
	eq = m.Env.PyDict_SetItem(m, k, eo, ep)
	a = m.M
	if eq < b7 {
		g = k
		e = at
		f = b7
		goto b
	}
	b9 = 0
	ca = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[378])))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[379])))
	et = m.Env.PyDict_SetItem(m, k, er, es)
	a = m.M
	if et < b9 {
		g = k
		e = at
		f = b9
		goto b
	}
	au = 0
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[380])))
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[337])))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[381])))
	p = Fn11395(m, K+890208, eu, au, ev, ew, ex)
	a = m.M
	if p == au {
		g = k
		e = at
		f = au
		goto b
	}
	ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = k
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	if L == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[337])))
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[380])))
	eB = m.Env.PyDict_SetItem(m, ez, eA, p)
	a = m.M
	if 0 <= eB {
		goto af
	}
	q = 122
	r = p
f:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		b = j
		c = q
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		b = j
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = j
	c = q
	goto a
af:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto c
	}
	N = 1
	ce = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[382])))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[383])))
	eE = m.Env.PyDict_SetItem(m, h, eC, eD)
	a = m.M
	if eE < 0 {
		q = N
		r = h
		goto f
	}
	cf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[384])))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[385])))
	eH = m.Env.PyDict_SetItem(m, h, eF, eG)
	a = m.M
	if eH < 0 {
		q = N
		r = h
		goto f
	}
	cg = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[386])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[387])))
	eK = m.Env.PyDict_SetItem(m, h, eI, eJ)
	a = m.M
	if eK < 0 {
		q = N
		r = h
		goto f
	}
	ch = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[388])))
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[389])))
	eN = m.Env.PyDict_SetItem(m, h, eL, eM)
	a = m.M
	if eN < 0 {
		q = N
		r = h
		goto f
	}
	ci = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[337])))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[390])))
	eQ = m.Env.PyDict_SetItem(m, eO, eP, h)
	a = m.M
	if eQ < 0 {
		q = N
		r = h
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
F:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G3
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+21863)
	a = m.M
	goto d
H:
	cC = 0
	goto I
}
func Fn11782(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, e, cL, aM, cM, cN, cO, aN, aO, T, ai, aP, aQ, aR, aS, aT int32
	var aU, aj, cP, cQ, cR, cS, ak, aV, al, aW, cT, aX, am, cU, aY, cV int32
	var aZ, a0, a1, a2, an, a3, a4, ao, U, ap, aq, a5, cW, a6, a7, V int32
	var cX, W, cY, a8, f, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ar, dQ, dR, dS, dT int32
	var as, dU, dV, a9, dW, dX, C, dY, dZ, D, ba, d0, d1, d2, bb, bc int32
	var E, d3, d4, F, bd, d5, d6, d7, be, bf, at, d8, j, d9, ea, t int32
	var bg, eb, bh, G, ec, ed, ee, bi, bj, bk, bl, u, ef, eg, n, eh int32
	var bm, ei, bn, ej, ek, k, bo, bp, el, em, o, en, bq, eo, br, ep int32
	var eq, v, bs, bt, er, es, L, H, bu, bv, bw, bx, by, bz, bA, bB int32
	var et, eu, ev, bC, bD, I, bE, bF, ew, ex, ey, bG, bH, X, bI, bJ int32
	var N, bK, bL, bM, bN, bO, bP, p, w, q, bQ, bR, Y, bS, bT, bU int32
	var c, b, ez, eA, eB, eC, eD, O, P, eE, Z, bV, eF, aa, au, Q int32
	var av, aw, ax, eG, eH, eI, eJ, eK, bW, bX, ay, bY, eL, ab, bZ, l int32
	var az, x, b0, i, b1, b2, aA, b3, b4, b5, b6, b7, b8, eM, eN, b9 int32
	var ca, cb, J, d, K, ac, cc, cd, ce, cf, cg, ch, eO, y, ad, ci int32
	var cj, eP, r, ck, eQ, ae, aB, R, aC, aD, aE, eR, cl, cm, S, aF int32
	var eS, aG, cn, co, cp, z, eT, eU, cq, aH, aI, eV, s, af, aJ, ag int32
	var cr, cs, aK, A, ct, cu, cv, cw, cx, eW, eX, cy, eY, cz, cA, h int32
	var eZ, e0, cB, B, e1, cC, cD, cE, cF, cG, e2, ah, e3, cH, cI, e4 int32
	var e5, cJ, aL int32
	var e6, e7, e8, e9, fa int64
	_, _, _ = cT, eN, e1
	cK = m.G0
	e = cK - 240
	m.G0 = e
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[391])))
	if aM == 0 {
		goto L
	}
	if aM != l0 {
		goto M
	}
	aL = 0
m:
	m.G0 = e + 240
	return aL
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
N:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[391]))) = l0
	T = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[392]))) = T
	ai = 0
	if T != 0 {
		goto O
	}
	c = ai
	b = 1
a:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[391])))
	if eA == 0 {
		goto P
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[392])))
	if c^1|base.B2i32(eC == 0) != 0 {
		goto c
	}
	eD = m.G1
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[393])))
	if P == 0 {
		goto g
	}
	eE = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[394])))
	if Z < 1 {
		goto n
	}
	bV = Z + -1
	eF = *(*int32)(unsafe.Add(a, uint32(P+bV<<3)+4))
	if eF < b {
		goto g
	}
	if Z == 1 {
		goto n
	}
	aa = 0
	au = bV
Q:
	Q = int32(uint32(au-aa)>>1) + aa
	av = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+4))
	if b < av {
		aw = aa
		ax = Q
		goto R
	}
	if b <= av {
		ay = Q
		goto S
	}
	aw = Q + 1
	ax = au
R:
	if aw < ax {
		aa = aw
		au = ax
		goto Q
	}
	bW = Q
	bX = av
T:
	ay = bW + base.B2i32(bX < b)
S:
	if Z <= ay {
		goto g
	}
	bY = P + ay<<3
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eL != b {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		h = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ + 1
	h = ab
b:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[392])))
	cB = 0
	B = m.Env.PyFrame_New(m, O, h, e0, cB)
	a = m.M
	if B == cB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b
	e1 = m.Env.PyTraceBack_Here(m, B)
	a = m.M
U:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if B == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto c
	}
	cG = B
V:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[391])))
	if ah == 0 {
		goto d
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[391]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
d:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[391])))
	if e5 != 0 {
		goto W
	}
	cJ = -1
X:
	aL = cJ
	goto m
M:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+105247)
	a = m.M
	aL = -1
	goto m
O:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
Y:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[395]))) = aR
	if aR == 0 {
		c = ai
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[396]))) = aT
	if aT == 0 {
		c = ai
		b = 1
		goto a
	}
	aU = 0
	aj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[391])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[395])))
	cR = m.Env.PyObject_SetAttrString(m, cP, aj+88690, cQ)
	a = m.M
	if !(aU <= cR) {
		c = aU
		b = 1
		goto a
	}
	cS = m.G7
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak&-65536 == 51314688 {
		goto Z
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ak) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ak)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 59203
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 58180
	aW = e + 32
	cT = m.Env.PyOS_snprintf(m, aW, int32(200), al+79676, e)
	a = m.M
	aX = 1
	am = 0
	cU = m.Env.PyErr_WarnEx(m, am, aW, aX)
	a = m.M
	if cU < am {
		c = am
		b = aX
		goto a
	}
Z:
	aY = 0
	cV = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[397]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+107542, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[398]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	an = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+107542, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[399]))) = a4
	if a4 == an {
		c = an
		b = 1
		goto a
	}
	ao = 0
	U = ao
	ap = ao
	aq = ao
aa:
	a5 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5+643840+U))))
	a6 = cW & 31
	a7 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, a5+643920+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	if V == a7 {
		W = V
		goto p
	}
	if uint32(aq) < 3 {
		W = V
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = cX
p:
	if W == 0 {
		goto ab
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+1028100+U+24))) = W
	a8 = aq + 1
	if a8 != 17 {
		U = U + 4
		ap = ap + a6
		aq = a8
		goto aa
	}
	f = 1
	g = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[400])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = f
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[401])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = f
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[402])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = f
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[403])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = f
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[404])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = f
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[405])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = g
		b = f
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[406])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = g
		b = f
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[407])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = g
		b = f
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[408])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = g
		b = f
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[409])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = g
		b = f
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[410])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = g
		b = f
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[411])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = g
		b = f
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[412])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = g
		b = f
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[413])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = g
		b = f
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[414])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = g
		b = f
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[415])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = g
		b = f
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[416])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = g
		b = f
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[417])))
	if dP == 0 {
		goto ac
	}
	ar = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[391])))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[406])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[404])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto e
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto e
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, as, dU+59203)
	a = m.M
	if dV != 0 {
		goto ad
	}
	a9 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[391])))
	dX = m.Env.PyDict_SetItemString(m, as, a9+59203, dW)
	a = m.M
	if dX < 0 {
		goto e
	}
ad:
	C = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[412])))
	D = Fn11783(m, dZ, C, C, C, C)
	a = m.M
	if D == C {
		goto e
	}
	ba = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[392])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[412])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, D)
	a = m.M
	if d2 < 0 {
		bO = D
		bP = C
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[416])))
	F = Fn11783(m, d4, E, E, E, E)
	a = m.M
	if F != 0 {
		goto ae
	}
	c = 1
	b = 2
	goto a
e:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	Y = 1
	if q == 0 {
		c = Y
		b = p
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		c = Y
		b = p
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		c = Y
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = Y
	b = p
	goto a
q:
	p = 1
	w = bO
	q = bP
	goto f
ab:
	c = 0
	b = 1
	goto a
ae:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[392])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[416])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, F)
	a = m.M
	if !(0 <= d7) {
		p = 2
		w = F
		q = E
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	at = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d8
	j = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[409])))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[402])))
	t = Fn11783(m, d9, e+32, j, ea, j)
	a = m.M
	if t == 0 {
		c = j
		b = 4
		goto a
	}
	bg = 4
	eb = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[403])))
	G = Fn11784(m, t, bh)
	a = m.M
	if G == 0 {
		p = bg
		w = t
		q = E
		goto f
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[392])))
	ee = m.Env.PyDict_SetItem(m, ed, bh, G)
	a = m.M
	if !(0 <= ee) {
		p = bg
		w = t
		q = G
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	u = 6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[412])))
	n = Fn11785(m, eg)
	a = m.M
	if n == 0 {
		c = j
		b = u
		goto a
	}
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[414])))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto af
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	k = ej
ag:
	if k == 0 {
		X = n
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[416])))
	o = Fn11785(m, em)
	a = m.M
	if o == 0 {
		goto y
	}
	en = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[410])))
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if br == 0 {
		goto ah
	}
	ep = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	v = ep
ai:
	if v == 0 {
		X = o
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[403])))
	L = Fn11785(m, es)
	a = m.M
	if L == 0 {
		N = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	H = Fn11786(m, k, e+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if H == 0 {
		c = j
		b = u
		goto a
	}
	bA = 0
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[392])))
	eu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[413])))
	ev = m.Env.PyDict_SetItem(m, et, eu, H)
	a = m.M
	if bA <= ev {
		goto aj
	}
	p = 6
	w = H
	q = bA
	goto f
af:
	ek = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	k = ek
	goto ag
A:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if N == 0 {
		c = j
		b = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		c = j
		b = u
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		c = j
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = j
	b = u
	goto a
y:
	N = 0
	goto A
w:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if k == 0 {
		c = j
		b = u
		goto a
	}
	goto y
ah:
	eq = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	v = eq
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto e
	}
	bE = 0
	bF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[392])))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[408])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, I)
	a = m.M
	if ey < bE {
		bO = I
		bP = bE
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
g:
	l = *(*int32)(unsafe.Add(a, uint32(O)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = az
	if l == az {
		goto ak
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
al:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
H:
	b2 = m.G1
	aA = m.Env.PyCode_NewEmpty(m, b2+2740, b2+59198, b)
	a = m.M
	if aA != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if i == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 == 0 {
		cG = i
		goto V
	}
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = 0
	bX = eK
	goto T
P:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		goto d
	}
	eH = m.G1
	eI = m.G3
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+59198)
	a = m.M
	goto d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = l
	if ac == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	eO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[393])))
	if y != 0 {
		goto an
	}
	ad = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ad == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[393]))) = ad
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[394]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	h = d
	goto b
ak:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2740, ca+59198, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	J = b9
	d = cb
	K = az
	goto h
am:
	eM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eM == i {
		J = i
		d = aA
		K = x
		goto h
	}
	eN = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	J = i
	d = aA
	K = x
	goto h
an:
	eP = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[394])))
	if r < 1 {
		goto K
	}
	ck = r + -1
	eQ = *(*int32)(unsafe.Add(a, uint32(y+ck<<3)+4))
	if eQ < b {
		z = r
		goto l
	}
	if r == 1 {
		goto K
	}
	ae = 0
	aB = ck
ao:
	R = int32(uint32(aB-ae)>>1) + ae
	aC = *(*int32)(unsafe.Add(a, uint32(y+R<<3)+4))
	if b < aC {
		aD = ae
		aE = R
		goto ap
	}
	if b <= aC {
		S = R
		goto aq
	}
	aD = R + 1
	aE = aB
ap:
	if aD < aE {
		ae = aD
		aB = aE
		goto ao
	}
	cl = R
	cm = aC
ar:
	S = cl + base.B2i32(cm < b)
aq:
	if r <= S {
		z = S
		goto l
	}
	aF = y + S<<3
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eS != b {
		z = S
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
as:
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < co {
		h = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cp
	if cp != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = d
	goto b
l:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[418])))
	if r != eU {
		s = r
		af = y
		goto at
	}
	cq = r + 64
	aH = m.Env.PyMem_Realloc(m, y, cq<<3)
	a = m.M
	if aH == 0 {
		h = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[418]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[393]))) = aH
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[394])))
	s = eV
	af = aH
at:
	if s <= z {
		cy = s
		goto au
	}
	aJ = (s - z) & 3
	if aJ == 0 {
		aK = s
		goto av
	}
	ag = s<<3 + af + -8
	cr = aJ
aw:
	e6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = e6
	cs = cr + -1
	if cs != 0 {
		ag = ag + -8
		cr = cs
		goto aw
	}
	aK = s - aJ
av:
	if 4294967292 < uint32(z-s) {
		goto ax
	}
	A = aK<<3 + af + -32
	ct = aK
ay:
	cu = A + 24
	e7 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = e7
	cv = A + 16
	e8 = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = A + 8
	e9 = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = e9
	*(*int64)(unsafe.Add(a, uint32(cu))) = e8
	fa = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fa
	cx = ct + -4
	if z < cx {
		A = A + -32
		ct = cx
		goto ay
	}
ax:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[394])))
	cy = eX
au:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[394]))) = cy + 1
	cz = af + z<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = d
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
	h = d
	goto b
K:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = 0
	cm = eR
	goto ar
W:
	cJ = 0
	goto X
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aB, cV, O, aC, ai, aD, aj, aE, cW, cX, ak, aF, al, aG int32
	var P, cY, cZ, c0, c1, c2, aH, am, an, aI, c3, aJ, aK, ao, B, C int32
	var c4, c5, c6, c7, aL, c, g, aM, aN, aO, c8, c9, Q, aP, aQ, aR int32
	var aS, da, aT, db, aU, dc, dd, aV, de, aW, df, aX, dg, dh, di, dj int32
	var aY, aZ, a0, a1, a2, a3, dk, dl, R, a4, a5, a6, a7, dm, a8, dn int32
	var a9, do, dp, ba, u, bb, dq, bc, dr, ds, bd, dt, be, du, dv, bf int32
	var bg, bh, bi, dw, bj, dx, bk, dy, dz, dA, dB, bl, bm, bn, bo, dC int32
	var bp, bq, d, br, dD, dE, bs, dF, dG, i, dH, ap, aq, S, dI, dJ int32
	var dK, bt, D, dL, dM, F, bu, bv, dN, dO, ar, as, bw, bx, by, bz int32
	var bA, at, bB, G, H, bC, bD, bE, bF, T, au, bG, bH, bI, dP, dQ int32
	var e, bJ, bK, bL, dR, dS, bM, bN, U, bO, dT, bP, av, bQ, bR, I int32
	var dU, dV, dW, dX, bS, bT, bU, dY, dZ, d0, V, bV, aw, bW, ax, bX int32
	var bY, J, K, bZ, b0, f, b1, b2, d1, ay, j, v, W, d2, d3, X int32
	var b3, b4, b5, b6, k, l, b7, b8, d4, b9, d5, ca, d6, d7, cb, cc int32
	var cd, ce, d8, d9, w, cf, cg, ea, ch, eb, ci, ec, ed, cj, ck, cl int32
	var cm, cn, co, az, cp, cq, cr, cs, ee, ct, cu, ef, eg, eh, aA, cv int32
	var n, r, s, o, cw, cx, cy, cz, Y, Z, aa, cA, cB, ab, ac, cC int32
	var t, x, E, cD, cE, cF, cG, p, q, cH, y, z, cI, cJ, A, cK int32
	var h, ad, cL, cM, ae, cN, cO, L, af, ei, ej, ek, ag, cP, cQ, ah int32
	var cR, cS, cT, N int32
	var el int64
	_, _, _, _, _ = c0, dX, d0, eh, ek
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aB = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	el = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 29282
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, P+106922, b+48)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cT = m.G1
	Fn11831(m, cT+83968, 1921, cT+1278)
	a = m.M
	N = 0
j:
	m.G0 = b + 128
	return N
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 29282
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, af+106922, b+80)
	a = m.M
	goto h
X:
	L = B + 2
	goto f
Y:
	L = B + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if aN&16777216 == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if Q != 0 {
		goto ab
	}
	A = 1940
d:
	cK = m.G1
	Fn11831(m, cK+83968, A, cK+1278)
	a = m.M
	h = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = h
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		N = h
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto j
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto ac
	}
	am = l2
	an = b + 104 + l2<<2
	aI = aH
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c3 == 0 {
		L = am
		goto f
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto ad
	}
	ao = aJ
ac:
	if uint32(l2+1) < 3 {
		goto k
	}
	B = ao
	C = b + 104 + ao<<2
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c4 == 0 {
		L = B
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c5 != 0 {
		goto af
	}
	L = B + 1
	goto f
U:
	c1 = m.G1
	c2 = Fn12017(m, l3, aC, b+112, b+104, l2, O, c1+87399)
	a = m.M
	if c2 < 0 {
		goto h
	}
	goto t
q:
	if l2 != 2 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = m.G1
	cX = Fn12017(m, l3, aC, b+112, b+104, l2, O, cW+87399)
	a = m.M
	if cX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto t
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto r
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c6 == 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c7 == 0 {
		goto Y
	}
	aL = B + 4
	if aL != 2 {
		B = aL
		C = C + 16
		goto ae
	}
	goto k
Z:
	if aN&134217728 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a3 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = m.Env.PyObject_VectorcallMethod(m, dl, b+112, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if R != 0 {
		goto am
	}
	A = 1947
	goto d
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	da = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[424])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if aU == 0 {
		goto an
	}
	dc = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, g)
	a = m.M
	aV = dc
ao:
	if 0 <= aV {
		goto ap
	}
	A = 1941
	goto d
an:
	dd = m.Env.PyObject_SetAttr(m, c, aT, g)
	a = m.M
	aV = dd
	goto ao
ap:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[425])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if aX == 0 {
		goto aq
	}
	dg = m.G5
	dh = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, dg)
	a = m.M
	aY = dh
ar:
	if 0 <= aY {
		goto as
	}
	A = 1942
	goto d
aq:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, aW, di)
	a = m.M
	aY = dj
	goto ar
as:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto b
g:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		h = z
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		h = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	goto b
a:
	cH = m.G1
	Fn11831(m, cH+83968, q, cH+1278)
	a = m.M
	y = p
	z = br
	goto g
e:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	cF = m.G1
	Fn11831(m, cF+83968, E, cF+1278)
	a = m.M
	cG = 0
	if x != 0 {
		y = x
		z = cG
		goto g
	}
	h = cG
	goto b
ak:
	dC = m.G33
	if aM != dC {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		d = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
	d = g
x:
	br = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[426])))
	bs = m.Env.PySequence_Contains(m, d, dE)
	a = m.M
	if br <= bs {
		goto au
	}
	p = d
	q = 1955
	goto a
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	dm = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a8 {
		goto av
	}
	dn = m.G27
	*(*int32)(unsafe.Add(a, uint32(dn))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[428])))
	ba = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	u = m.Env.PyObject_VectorcallMethod(m, dp, b+112, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		goto z
	}
	dq = m.G27
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = bc
	if bc != 0 {
		goto z
	}
	dr = m.G27
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
z:
	if u == 0 {
		A = 1948
		goto d
	}
	ds = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[424])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if be == 0 {
		goto aw
	}
	du = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, u)
	a = m.M
	bf = du
ax:
	bg = 0
	if bg <= bf {
		goto ay
	}
	t = u
	x = bg
	E = 1948
	goto e
aw:
	dv = m.Env.PyObject_SetAttr(m, c, bd, u)
	a = m.M
	bf = dv
	goto ax
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[425])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bk == 0 {
		goto az
	}
	dy = m.G5
	dz = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dy)
	a = m.M
	bl = dz
aA:
	if 0 <= bl {
		goto aB
	}
	A = 1949
	goto d
az:
	dA = m.G5
	dB = m.Env.PyObject_SetAttr(m, c, bj, dA)
	a = m.M
	bl = dB
	goto aA
aB:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		h = bm
		goto b
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	h = bo
	goto b
at:
	bq = m.Env.PyObject_Str(m, g)
	a = m.M
	if bq != 0 {
		d = bq
		goto x
	}
	A = 1954
	goto d
au:
	if bs != 1 {
		goto aC
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[429])))
	i = Fn11826(m, dG)
	a = m.M
	if i != 0 {
		goto aD
	}
	p = d
	q = 1956
	goto a
l:
	cC = m.G1
	Fn11831(m, cC+83968, ac, cC+1278)
	a = m.M
	y = ab
	z = 0
	goto g
B:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		ab = Y
		ac = Z
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		ab = Y
		ac = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = Y
	ac = Z
	goto l
c:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s == 0 {
		ab = d
		ac = r
		goto l
	}
	Y = d
	Z = r
	aa = s
	goto B
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e != 0 {
		goto aF
	}
	p = d
	q = 1957
	goto a
aD:
	dH = m.G1
	ap = 0
	aq = 1956
	S = m.Env.PyObject_Repr(m, g)
	a = m.M
	if S == 0 {
		n = 0
		r = aq
		s = ap
		o = i
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[431])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dK = m.G33
	if dJ == dK {
		D = S
		goto E
	}
	bt = Fn12018(m, S, dI)
	a = m.M
	if bt != 0 {
		D = bt
		goto E
	}
	n = 0
	r = aq
	s = ap
	o = i
	goto c
E:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[432])))
	F = m.Env.PyUnicode_Concat(m, dM, D)
	a = m.M
	if F == 0 {
		n = D
		r = aq
		s = ap
		o = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aG
	}
	bA = b + 116
	at = 0
	bB = -2147483647
	G = i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	H = Fn11824(m, G, bA, bB)
	a = m.M
	Fn11790(m, at)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	T = 1956
	if H == 0 {
		p = d
		q = T
		goto a
	}
	au = 0
	Fn11865(m, H, au, au, au)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		p = d
		q = T
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		p = d
		q = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = d
	q = T
	goto a
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bA = b + 112
	at = as
	bB = 2
	G = ar
	goto aH
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G13
	if bL == dR {
		goto aK
	}
	dS = m.G11
	if bL != dS {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM != 2 {
		I = bM
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		bP = bN
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bO + 1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = dT
aM:
	av = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ <= 1073741823 {
		ax = av
		bX = U
		bY = bQ
		goto K
	}
	J = av
	K = U
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		k = J
		l = K
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		b4 = e
		b5 = J
		b6 = K
		goto M
	}
	k = J
	l = K
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[425])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ca == 0 {
		goto aN
	}
	d6 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, k)
	a = m.M
	cb = d6
aO:
	if 0 <= cb {
		goto aP
	}
	Y = l
	Z = 1957
	aa = k
	goto B
O:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	ee = Fn12092(m)
	a = m.M
	if ee != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	ct = m.G1
	if j != 0 {
		goto aR
	}
	cu = 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ct+55781, b+32)
	a = m.M
aQ:
	aA = 0
	cv = 1957
	if j == aA {
		p = d
		q = cv
		goto a
	}
	n = aA
	r = cv
	s = aA
	o = j
	goto c
aT:
	az = 1957
	if 1073741823 < X {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	cp = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = W
	r = az
	s = v
	o = j
	goto c
M:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	k = b5
	l = b6
	goto m
aL:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aU
	}
	t = e
	x = d
	E = 1957
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bY + 1
	J = ax
	K = bX
	goto L
aV:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bW {
		J = aw
		K = V
		goto L
	}
	ax = aw
	bX = V
	bY = bW
	goto K
J:
	if I < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dU = m.G1
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+107006, b)
	a = m.M
	t = e
	x = d
	E = 1957
	goto e
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR == 2 {
		goto aV
	}
	I = bR
	goto J
aX:
	bS = 1957
	if I < 0 {
		t = e
		x = d
		E = bS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bT = m.G1
	if I == 1 {
		goto aY
	}
	bU = 29282
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	dY = m.G34
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, bT+55781, b+16)
	a = m.M
	t = e
	x = d
	E = bS
	goto e
aY:
	bU = 107542
	goto aZ
aU:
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
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		cq = 0
		goto O
	}
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		cq = 1
		goto O
	}
	W = 0
	d2 = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn12093(m, d2, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 < W {
		goto aT
	}
	if 1073741823 < X {
		k = v
		l = j
		goto m
	}
	b3 = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		k = v
		l = j
		goto m
	}
	b4 = f
	b5 = v
	b6 = j
	goto M
aN:
	d7 = m.Env.PyObject_SetAttr(m, c, b9, k)
	a = m.M
	cb = d7
	goto aO
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if w == 0 {
		p = l
		q = 1959
		goto a
	}
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[424])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if ci == 0 {
		goto a1
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, w)
	a = m.M
	cj = ec
a2:
	if 0 <= cj {
		goto a3
	}
	t = w
	x = l
	E = 1959
	goto e
a1:
	ed = m.Env.PyObject_SetAttr(m, c, ch, w)
	a = m.M
	cj = ed
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(cn <= 1073741823) {
		y = l
		z = cm
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	y = l
	z = co
	goto g
aR:
	cu = 107542
	goto aS
}
func Fn12585(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, b, cO, aQ, cP, cQ, cR, aR, aS, O, P, aT, aU, aV, aW, aX int32
	var aY, ah, cS, cT, cU, cV, ai, aZ, aj, a0, cW, a1, ak, cX, al, cY int32
	var a2, am, a3, a4, an, a5, a6, H, a7, cZ, a8, c0, Q, ao, a9, c1 int32
	var ba, bb, bc, bd, c2, be, ap, c3, c4, c5, bf, c6, c7, aq, c8, c9 int32
	var da, db, h, ar, dc, dd, bg, de, df, R, as, at, au, av, u, S int32
	var bh, bi, bj, bk, bl, dg, dh, di, bm, bn, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, C, bo, du, dv, dw, bp, bq, T, dx, dy int32
	var dz, D, br, dA, dB, dC, bs, bt, dD, dE, i, dF, dG, bu, bv, bw int32
	var dH, aw, U, bx, n, dI, by, dJ, bz, dK, dL, v, bA, bB, bC, dM int32
	var dN, dO, bD, bE, dP, dQ, j, dR, dS, bF, bG, bH, dT, ax, V, bI int32
	var o, dU, bJ, dV, bK, dW, dX, w, bL, bM, bN, dY, dZ, d0, bO, bP int32
	var E, bQ, d1, d2, d3, bR, bS, W, X, bT, bU, p, q, bV, bW, bX int32
	var k, f, c, d4, d5, d6, d7, d8, I, J, d9, Y, bY, ea, Z, ay int32
	var K, az, aA, aB, eb, ec, ed, ee, ef, bZ, b0, aC, b1, eg, aa, b2 int32
	var r, aD, x, b3, l, b4, b5, aE, b6, b7, b8, b9, ca, cb, eh, ei int32
	var cc, cd, ce, F, e, G, ab, cf, cg, ch, ci, cj, ck, ej, y, ac int32
	var cl, cm, ek, s, cn, el, ad, aF, L, aG, aH, aI, em, co, cp, N int32
	var aJ, en, aK, cq, cr, cs, z, eo, ep, ct, aL, aM, eq, t, ae, aN int32
	var af, cu, cv, aO, A, cw, cx, cy, cz, cA, er, es, cB, et, cC, cD int32
	var g, eu, ev, cE, B, ew, cF, cG, cH, cI, cJ, ex, ag, ey, cK, cL int32
	var ez, eA, cM, aP int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS int64
	_, _, _ = cW, ei, ew
	cN = m.G0
	b = cN - 240
	m.G0 = b
	cO = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[434])))
	if aQ == 0 {
		goto F
	}
	if aQ != l0 {
		goto G
	}
	aP = 0
p:
	m.G0 = b + 240
	return aP
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR + 1
H:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[434]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[435]))) = O
	P = 0
	if O == P {
		k = P
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
I:
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[436]))) = aV
	if aV == 0 {
		k = P
		goto b
	}
	aW = m.G1
	aX = m.Env.PyImport_AddModuleRef(m, aW+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[437]))) = aX
	if aX == 0 {
		k = P
		goto b
	}
	aY = 0
	ah = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[434])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[436])))
	cU = m.Env.PyObject_SetAttrString(m, cS, ah+88690, cT)
	a = m.M
	if cU < aY {
		k = aY
		goto b
	}
	cV = m.G7
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ai&-65536 == 51314688 {
		goto J
	}
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = int32(uint32(ai) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ai)>>(uint(aZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 74768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 58180
	a0 = b + 32
	cW = m.Env.PyOS_snprintf(m, a0, int32(200), aj+79676, b)
	a = m.M
	a1 = 1
	ak = 0
	cX = m.Env.PyErr_WarnEx(m, ak, a0, a1)
	a = m.M
	if cX < ak {
		f = ak
		c = a1
		goto a
	}
J:
	al = 0
	cY = m.G1
	a2 = m.Env.PyTuple_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[438]))) = a2
	if a2 == al {
		k = al
		goto b
	}
	am = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+107542, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[439]))) = a4
	if a4 == am {
		k = am
		goto b
	}
	an = 0
	a5 = m.G1
	a6 = m.Env.PyUnicode_FromStringAndSize(m, a5+107542, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[440]))) = a6
	if a6 == an {
		f = an
		c = 1
		goto a
	}
	H = 0
	a7 = 1
	cZ = m.G1
	a8 = m.Env.PyUnicode_DecodeUTF8(m, cZ+706464, a7, H)
	a = m.M
	if a8 == H {
		k = H
		goto b
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[441]))) = a8
	Q = 28
	ao = a7
K:
	a9 = m.G1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+706240+Q+-24))))
	ba = c1 & 31
	bb = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, a9+706464+ao, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if bc == bb {
		k = H
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 0 {
		k = H
		goto b
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+1034948+Q))) = bd
	be = Q + 4
	if be != 240 {
		Q = be
		ao = ao + ba
		goto K
	}
	ap = 24
L:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+1034948+ap)))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		goto M
	}
	bf = ap + 4
	if bf == 240 {
		goto N
	}
	ap = bf
	goto L
G:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+105810)
	a = m.M
	aP = -1
	goto p
d:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[434])))
	if eA != 0 {
		goto O
	}
	cM = -1
P:
	aP = cM
	goto p
a:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[434])))
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[435])))
	if f^1|base.B2i32(d7 == 0) != 0 {
		goto e
	}
	d8 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[442])))
	if J == 0 {
		goto g
	}
	d9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[443])))
	if Y < 1 {
		goto q
	}
	bY = Y + -1
	ea = *(*int32)(unsafe.Add(a, uint32(J+bY<<3)+4))
	if ea < c {
		goto g
	}
	if Y == 1 {
		goto q
	}
	Z = 0
	ay = bY
R:
	K = int32(uint32(ay-Z)>>1) + Z
	az = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if c < az {
		aA = Z
		aB = K
		goto S
	}
	if c <= az {
		aC = K
		goto T
	}
	aA = K + 1
	aB = ay
S:
	if aA < aB {
		Z = aA
		ay = aB
		goto R
	}
	bZ = K
	b0 = az
U:
	aC = bZ + base.B2i32(b0 < c)
T:
	if Y <= aC {
		goto g
	}
	b1 = J + aC<<3
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eg != c {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		g = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2 + 1
	g = aa
c:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[435])))
	cE = 0
	B = m.Env.PyFrame_New(m, I, g, ev, cE)
	a = m.M
	if B == cE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c
	ew = m.Env.PyTraceBack_Here(m, B)
	a = m.M
V:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto e
	}
	cJ = B
W:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e:
	ex = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[434])))
	if ag == 0 {
		goto d
	}
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[434]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	f = k
	c = 1
	goto a
N:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[444])))
	if c7 == 0 {
		goto X
	}
	aq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[434])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[445])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[446])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if db < 0 {
		goto h
	}
X:
	h = 1
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		k = h
		goto b
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, ar, dc+74768)
	a = m.M
	if dd != 0 {
		goto Y
	}
	bg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[434])))
	df = m.Env.PyDict_SetItemString(m, ar, bg+74768, de)
	a = m.M
	if df < 0 {
		goto h
	}
Y:
	R = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[447])))
	at = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[448])))
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[449])))
	av = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[450])))
	u = m.Env.PyList_New(m, int32(4))
	a = m.M
	if u != 0 {
		goto Z
	}
	f = h
	c = 16
	goto a
M:
	k = 0
	goto b
h:
	bX = 1
	f = bX
	c = bX
	goto a
Z:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bk + 1
ad:
	bl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[435])))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[451])))
	di = m.Env.PyDict_SetItem(m, dg, dh, u)
	a = m.M
	if 0 <= di {
		goto ae
	}
	p = 16
	q = u
f:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		f = h
		c = p
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		f = h
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = h
	c = p
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eM
	C = Fn12586(m, b+32, 35)
	a = m.M
	if C == 0 {
		f = h
		c = 18
		goto a
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[435])))
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[448])))
	dw = m.Env.PyDict_SetItem(m, du, dv, C)
	a = m.M
	if !(0 <= dw) {
		p = 18
		q = C
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	T = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	D = Fn12586(m, b+32, 5)
	a = m.M
	if D == 0 {
		f = h
		c = 56
		goto a
	}
	br = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[435])))
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[447])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, D)
	a = m.M
	if !(0 <= dC) {
		p = 56
		q = D
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[448])))
	i = Fn12587(m, dE)
	a = m.M
	if i == 0 {
		f = h
		c = 64
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G45
	if dF != dG {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu <= 1073741823 {
		goto ag
	}
	n = i
i:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[479])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto ah
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	v = dK
ai:
	if v != 0 {
		goto aj
	}
	W = 64
	X = n
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		f = h
		c = W
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		f = h
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = h
	c = W
	goto a
v:
	if 1073741823 < aw {
		n = U
		goto i
	}
	bx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		n = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = U
	goto i
af:
	bw = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if bw != 0 {
		goto al
	}
	p = 64
	q = i
	goto f
ag:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	aw = bv
	U = i
	goto v
al:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = dH
	U = bw
	goto v
ah:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	v = dL
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[435])))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[450])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, v)
	a = m.M
	if !(0 <= dO) {
		p = 64
		q = v
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[447])))
	j = Fn12587(m, dQ)
	a = m.M
	if j == 0 {
		f = h
		c = 65
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dS = m.G45
	if dR != dS {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto an
	}
	o = j
j:
	dU = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[479])))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bK == 0 {
		goto ao
	}
	dW = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, o, bJ)
	a = m.M
	w = dW
ap:
	if w != 0 {
		goto aq
	}
	W = 65
	X = o
	goto ak
y:
	if 1073741823 < ax {
		o = V
		goto j
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		o = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = V
	goto j
am:
	bH = m.Env.PyFrozenSet_New(m, j)
	a = m.M
	if bH != 0 {
		goto ar
	}
	p = 65
	q = j
	goto f
an:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ax = bG
	V = j
	goto y
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = dT
	V = bH
	goto y
ao:
	dX = m.Env.PyObject_GetAttr(m, o, bJ)
	a = m.M
	w = dX
	goto ap
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bN = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[435])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[449])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, w)
	a = m.M
	if !(0 <= d0) {
		p = 65
		q = w
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto h
	}
	bQ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[435])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[480])))
	d3 = m.Env.PyDict_SetItem(m, d1, d2, E)
	a = m.M
	if !(0 <= d3) {
		p = 1
		q = E
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aD
	if r == aD {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 + 1
at:
	l = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if l == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
B:
	b5 = m.G1
	aE = m.Env.PyCode_NewEmpty(m, b5+2910, b5+74763, c)
	a = m.M
	if aE != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if l == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb == 0 {
		cJ = l
		goto W
	}
	goto e
q:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = 0
	b0 = ef
	goto U
Q:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto d
	}
	ec = m.G1
	ed = m.G3
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+74763)
	a = m.M
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = r
	if ab == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ej = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[442])))
	if y != 0 {
		goto av
	}
	ac = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ac == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[442]))) = ac
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[443]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	g = e
	goto c
as:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+2910, cd+74763, c)
	a = m.M
	if ce == cc {
		goto e
	}
	F = cc
	e = ce
	G = aD
	goto k
au:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eh == l {
		F = l
		e = aE
		G = x
		goto k
	}
	ei = m.Env.PyException_SetTraceback(m, r, l)
	a = m.M
	F = l
	e = aE
	G = x
	goto k
av:
	ek = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[443])))
	if s < 1 {
		goto E
	}
	cn = s + -1
	el = *(*int32)(unsafe.Add(a, uint32(y+cn<<3)+4))
	if el < c {
		z = s
		goto o
	}
	if s == 1 {
		goto E
	}
	ad = 0
	aF = cn
aw:
	L = int32(uint32(aF-ad)>>1) + ad
	aG = *(*int32)(unsafe.Add(a, uint32(y+L<<3)+4))
	if c < aG {
		aH = ad
		aI = L
		goto ax
	}
	if c <= aG {
		N = L
		goto ay
	}
	aH = L + 1
	aI = aF
ax:
	if aH < aI {
		ad = aH
		aF = aI
		goto aw
	}
	co = L
	cp = aG
az:
	N = co + base.B2i32(cp < c)
ay:
	if s <= N {
		z = N
		goto o
	}
	aJ = y + N<<3
	en = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if en != c {
		z = N
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cr {
		g = e
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs
	if cs != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = e
	goto c
o:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[481])))
	if s != ep {
		t = s
		ae = y
		goto aB
	}
	ct = s + 64
	aL = m.Env.PyMem_Realloc(m, y, ct<<3)
	a = m.M
	if aL == 0 {
		g = e
		goto c
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[481]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[442]))) = aL
	eq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[443])))
	t = eq
	ae = aL
aB:
	if t <= z {
		cB = t
		goto aC
	}
	aN = (t - z) & 3
	if aN == 0 {
		aO = t
		goto aD
	}
	af = t<<3 + ae + -8
	cu = aN
aE:
	eO = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = eO
	cv = cu + -1
	if cv != 0 {
		af = af + -8
		cu = cv
		goto aE
	}
	aO = t - aN
aD:
	if 4294967292 < uint32(z-t) {
		goto aF
	}
	A = aO<<3 + ae + -32
	cw = aO
aG:
	cx = A + 24
	eP = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = eP
	cy = A + 16
	eQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = A + 8
	eR = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = eR
	*(*int64)(unsafe.Add(a, uint32(cx))) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = eS
	cA = cw + -4
	if z < cA {
		A = A + -32
		cw = cA
		goto aG
	}
aF:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[443])))
	cB = es
aC:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[443]))) = cB + 1
	cC = ae + z<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	g = e
	goto c
E:
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	co = 0
	cp = em
	goto az
O:
	cM = 0
	goto P
}
