//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p45"
	"unsafe"
)

func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aB, cu, aa, aC, ah, aD, ai, aE, aj, cv, cw, ak, aF, al int32
	var aG, ab, cx, cy, cz, am, cA, cB, aH, an, ao, aI, cC, aJ, aK, ap int32
	var K, L, cD, cE, cF, cG, aL, cH, aM, c, i, cI, aN, cJ, cK, e int32
	var cL, cM, cN, cO, aO, aP, aQ, aR, aS, cP, cQ, aT, aU, cR, cS, j int32
	var aV, aW, aX, cT, aq, cU, N, aY, aZ, cV, cW, cX, a0, t, ac, l int32
	var cY, a1, a2, n, cZ, c0, c1, c2, c3, ar, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, c4, as, c5, O, bb, bc, c6, c7, c8, bd, D, be, bf, bg int32
	var c9, bh, da, bi, db, dc, f, bj, bk, bl, dd, de, g, bm, at, bn int32
	var bo, bp, bq, df, au, dg, P, br, bs, dh, di, dj, bt, u, o, av int32
	var dk, bu, bv, p, dl, dm, dn, do, dp, aw, bw, bx, by, bz, bA, bB int32
	var bC, dq, bD, dr, bE, ds, dt, h, bF, du, ax, dv, Q, bG, bH, dw int32
	var dx, dy, bI, q, bJ, bK, bL, bM, dz, dA, dB, dC, k, bN, bO, bP int32
	var bQ, dD, bR, dE, bS, dF, dG, r, bT, bU, bV, bW, dH, ay, dI, R int32
	var bX, bY, dJ, dK, dL, bZ, E, b0, b1, b2, b3, b4, F, b5, dM, az int32
	var dN, S, b6, b7, dO, dP, dQ, b8, G, dR, b9, ca, cb, T, U, V int32
	var v, s, w, x, cc, cd, y, z, A, ce, cf, W, X, B, C, cg int32
	var ch, d, ci, aA, cj, H, I, ck, cl, J, ad, cm, cn, Y, ae, dS int32
	var dT, dU, af, co, cp, ag, cq, cr, cs, Z int32
	var dV int64
	_, _ = cz, dU
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	dV = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dV
	if l3 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto r
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 6812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21592
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, ab+102398, b)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cs = m.G1
	Fn359(m, cs+6785, 529, cs+2146)
	a = m.M
	Z = 0
i:
	m.G0 = b + 80
	return Z
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 6812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21592
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+102398, b+32)
	a = m.M
	goto g
ah:
	Y = K + 2
	goto e
ai:
	Y = K + 3
	goto e
j:
	cH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aN == 0 {
		goto aj
	}
	cJ = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	e = cJ
ak:
	if e != 0 {
		goto al
	}
	d = 531
a:
	ci = m.G1
	Fn359(m, ci+6785, d, ci+2146)
	a = m.M
	aA = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cj == aA {
		J = aA
		goto n
	}
	H = aA
	I = cj
k:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		J = H
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		J = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		Z = J
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		Z = J
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn
	if cn != 0 {
		Z = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Z = J
	goto i
s:
	aH = (2 - l2) & 3
	if aH == 0 {
		ap = l2
		goto am
	}
	an = l2
	ao = b + 72 + l2<<2
	aI = aH
an:
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cC == 0 {
		Y = an
		goto e
	}
	aJ = an + 1
	aK = aI + -1
	if aK != 0 {
		an = aJ
		ao = ao + 4
		aI = aK
		goto an
	}
	ap = aJ
am:
	if uint32(l2+1) < 3 {
		goto j
	}
	K = ap
	L = b + 72 + ap<<2
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if cD == 0 {
		Y = K
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cE != 0 {
		goto ap
	}
	Y = K + 1
	goto e
ae:
	am = 0
	cA = m.G1
	cB = Fn490(m, l3, aC, b+56, am, b+72, l2, aa, cA+6812, am)
	a = m.M
	if cB < am {
		goto g
	}
	goto s
q:
	if l2 != 2 {
		goto ag
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	goto j
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = 0
	cv = m.G1
	cw = Fn490(m, l3, aC, b+56, aj, b+72, l2, aa, cv+6812, aj)
	a = m.M
	if cw < aj {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
af:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto r
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if cF == 0 {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if cG == 0 {
		goto ai
	}
	aL = K + 4
	if aL != 2 {
		K = aL
		L = L + 16
		goto ao
	}
	goto j
aj:
	cK = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	e = cK
	goto ak
al:
	cL = m.G23
	if e == cL {
		goto t
	}
	cM = m.G24
	if e == cM {
		goto t
	}
	cN = m.G5
	if e != cN {
		goto au
	}
t:
	cO = m.G23
	aQ = base.B2i32(e == cO)
av:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if cQ&32 == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
aw:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cS, b+56, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto ax
	}
	d = 532
	goto a
c:
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		d = C
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	goto a
l:
	if W == 0 {
		d = X
		goto a
	}
	B = W
	C = X
	goto c
d:
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		W = y
		X = A
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		W = y
		X = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	W = y
	X = A
	goto l
b:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if w == 0 {
		W = v
		X = x
		goto l
	}
	y = v
	z = w
	A = x
	goto d
f:
	v = T
	s = U
	w = 0
	x = V
	goto b
au:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto av
	}
	T = aO
	U = e
	V = 531
	goto f
z:
	T = 0
	U = j
	V = 532
	goto f
A:
	T = 0
	U = h
	V = 534
	goto f
B:
	y = 0
	z = F
	A = 536
	goto d
v:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
ay:
	H = c
	I = i
	goto k
o:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto az
	}
	d = 536
	goto a
C:
	dq = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bE == 0 {
		goto aA
	}
	ds = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, i, bD)
	a = m.M
	h = ds
aB:
	if h != 0 {
		goto aC
	}
	d = 534
	goto a
w:
	ba = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c4, as, c5)
	a = m.M
	if O == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		D = O
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bb + 1
	D = O
D:
	be = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if be != -1 {
		goto aE
	}
	B = D
	C = 533
	goto c
ax:
	aX = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7])))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aq, cU)
	a = m.M
	if N == 0 {
		goto aF
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		t = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	t = N
E:
	ac = 532
	l = m.Env.PySet_New(m, int32(0))
	a = m.M
	if l != 0 {
		goto aG
	}
	v = 0
	s = j
	w = t
	x = ac
	goto b
aF:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aH
	}
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aZ, cW)
	a = m.M
	if cX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a0 = Fn362(m, aq)
	a = m.M
	if a0 == 0 {
		goto z
	}
	t = a0
	goto E
aG:
	cY = m.Env.PySet_Add(m, l, t)
	a = m.M
	if cY < 0 {
		v = l
		s = j
		w = t
		x = ac
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	n = m.Env.PyObject_RichCompare(m, j, l, int32(2))
	a = m.M
	if n == 0 {
		T = l
		U = j
		V = ac
		goto f
	}
	cZ = m.G23
	if n == cZ {
		goto G
	}
	c0 = m.G24
	if n == c0 {
		goto G
	}
	c1 = m.G5
	if n != c1 {
		goto aI
	}
G:
	c2 = m.G23
	ar = base.B2i32(n == c2)
aJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a5 = 0
	if ar < a5 {
		v = l
		s = j
		w = a5
		x = ac
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if ar != 0 {
		goto C
	}
	goto w
aI:
	c3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ar = c3
	goto aJ
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto K
	}
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bc, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	d = 533
	goto a
K:
	bd = Fn362(m, as)
	a = m.M
	if bd != 0 {
		D = bd
		goto D
	}
	d = 533
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if be == 0 {
		goto o
	}
	c9 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[4])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bi == 0 {
		goto aL
	}
	db = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	f = db
aM:
	bj = 533
	if f == 0 {
		d = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
aN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto p
	}
	at = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bo = at
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn
aO:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		d = bj
		goto a
	}
	bq = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if P == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		u = P
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
	u = P
M:
	o = m.Env.PySet_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto aQ
	}
	y = g
	z = u
	A = 533
	goto d
aL:
	dc = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	f = dc
	goto aM
aP:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto N
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bs, di)
	a = m.M
	if dj != 0 {
		goto aR
	}
	B = g
	C = 533
	goto c
N:
	bt = Fn362(m, au)
	a = m.M
	if bt != 0 {
		u = bt
		goto M
	}
	B = g
	C = 533
	goto c
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	av = 533
	dk = m.Env.PySet_Add(m, o, u)
	a = m.M
	if dk < 0 {
		v = g
		s = o
		w = u
		x = av
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	p = m.Env.PyObject_RichCompare(m, g, o, int32(2))
	a = m.M
	if p == 0 {
		T = g
		U = o
		V = av
		goto f
	}
	dl = m.G23
	if p == dl {
		goto P
	}
	dm = m.G24
	if p == dm {
		goto P
	}
	dn = m.G5
	if p != dn {
		goto aS
	}
P:
	do = m.G23
	aw = base.B2i32(p == do)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	by = 0
	if aw < by {
		v = g
		s = o
		w = by
		x = av
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if aw == 0 {
		goto o
	}
	goto C
aS:
	dp = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aw = dp
	goto aT
aA:
	dt = m.Env.PyObject_GetAttr(m, i, bD)
	a = m.M
	h = dt
	goto aB
aC:
	bF = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, du, ax, dv)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		q = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	q = Q
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	if bL == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto U
	}
	dz = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, h, q)
	a = m.M
	k = dz
V:
	if k != 0 {
		goto aV
	}
	v = q
	s = h
	w = 0
	x = 534
	goto b
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aW
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bH, dx)
	a = m.M
	if dy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bI = Fn362(m, ax)
	a = m.M
	if bI == 0 {
		goto A
	}
	q = bI
	goto T
U:
	if bK == 0 {
		goto aX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if dA != 0 {
		dB = Fn548(m, h, q)
		a = m.M
		k = dB
		goto V
	}
aX:
	dC = Fn549(m, h, q)
	a = m.M
	k = dC
	goto V
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[8])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bS == 0 {
		goto aY
	}
	dF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, k, bR)
	a = m.M
	r = dF
aZ:
	bT = 534
	if r != 0 {
		goto a0
	}
	y = 0
	z = k
	A = bT
	goto d
aY:
	dG = m.Env.PyObject_GetAttr(m, k, bR)
	a = m.M
	r = dG
	goto aZ
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	bW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, ay, dI)
	a = m.M
	if R == 0 {
		goto a1
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		E = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
	E = R
Z:
	b0 = m.Env.PySequence_Contains(m, E, r)
	a = m.M
	if b0 < 0 {
		y = r
		z = E
		A = bT
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	if b0 != 1 {
		goto v
	}
	goto o
a1:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto ac
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bY, dK)
	a = m.M
	if dL != 0 {
		goto a2
	}
	B = r
	C = 534
	goto c
ac:
	bZ = Fn362(m, ay)
	a = m.M
	if bZ != 0 {
		E = bZ
		goto Z
	}
	B = r
	C = 534
	goto c
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
az:
	b5 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[7])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if S == 0 {
		goto a3
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		G = S
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
	G = S
ad:
	dR = m.Env.PyDict_SetItem(m, F, G, c)
	a = m.M
	if 0 <= dR {
		goto a4
	}
	y = G
	z = F
	A = 536
	goto d
a3:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a5
	}
	dO = m.G17
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b7, dP)
	a = m.M
	if dQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b8 = Fn362(m, az)
	a = m.M
	if b8 == 0 {
		goto B
	}
	G = b8
	goto ad
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		H = F
		I = i
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		H = F
		I = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = F
	I = i
	goto k
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, jA, b, au, bo, dj, b5, dk, b6, dl, b7, dm, b8, dn, b9, do int32
	var ca, dp, cb, dq, cc, dr, cd, ds, ce, jB, jC, cf, dt, cg, du, ch int32
	var dv, ci, dw, cj, dx, ck, dy, cl, dz, cm, dA, cn, dB, bp, jD, jE int32
	var jF, co, jG, jH, dC, cp, dD, cq, jI, dE, dF, cr, ah, ai, jJ, jK int32
	var jL, jM, dG, cs, ct, cu, z, A, cv, cw, d, cx, dH, dI, bq, dJ int32
	var jN, dK, dL, B, jO, jP, dM, dN, dO, dP, dQ, dR, c, dS, dT, dU int32
	var dV, dW, dX, dY, jQ, cy, jR, av, dZ, d0, jS, jT, jU, d1, cz, aw int32
	var d2, d3, d4, d5, ax, jV, jW, jX, jY, d6, d7, jZ, j0, j1, j2, d8 int32
	var d9, ea, eb, ec, j3, cA, j4, ay, ed, ee, j5, j6, j7, ef, cB, eg int32
	var eh, ei, C, j8, j9, br, bs, ej, ek, el, em, en, az, aj, eo, ep int32
	var eq, er, es, et, eu, ev, ew, cC, ka, kb, kc, kd, ex, ey, ez, eA int32
	var eB, ke, cD, kf, aA, eC, eD, kg, kh, ki, eE, cE, eF, eG, eH, D int32
	var kj, kk, bt, bu, eI, eJ, eK, eL, eM, aB, ak, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, cF, kl, km, aC, eW, kn, eX, ko, kp, kq, eY, kr int32
	var ks, eZ, kt, e0, e1, e2, e3, P, e4, e5, ku, kv, cG, cH, e6, e7 int32
	var kw, bv, bw, aD, cI, cJ, cK, cL, e8, kx, cM, ky, aE, e9, fa, kz int32
	var kA, kB, fb, cN, E, kC, kD, bx, cO, fc, fd, fe, ff, al, aF, fg int32
	var fh, fi, n, fj, fk, fl, fm, F, fn, kE, kF, kG, kH, fo, fp, fq int32
	var fr, fs, ft, by, fu, kI, fv, fw, G, kJ, kK, fx, fy, fz, fA, bz int32
	var kL, kM, am, fB, fC, fD, kN, fE, cP, kO, fF, kP, kQ, Q, kR, kS int32
	var kT, o, fG, fH, kU, kV, kW, kX, fI, fJ, fK, fL, fM, fN, kY, fO int32
	var kZ, fP, k0, k1, cQ, fQ, fR, fS, fT, fU, fV, H, fW, fX, k2, aG int32
	var k3, k4, k5, k6, k7, h, fY, fZ, f0, k8, cR, k9, aH, f1, aI, bA int32
	var f2, f3, f4, f5, la, lb, lc, f6, p, ld, f7, le, f8, lf, lg, an int32
	var aJ, lh, li, cS, cT, f9, ga, gb, gc, ao, aK, gd, ge, gf, lj, gg int32
	var gh, gi, gj, gk, gl, t, gm, lk, ll, lm, ln, gn, gp, gq, gr, gs int32
	var gt, lo, gu, lp, gv, lq, lr, R, cU, ls, lt, gw, gx, S, gy, bB int32
	var gz, gA, gB, gC, gD, lu, lv, gE, gF, gG, gH, aL, cV, aM, aN, aO int32
	var bC, aP, ap, gI, gJ, aq, u, v, lw, w, gK, gL, gM, aQ, gN, gO int32
	var aR, lx, ly, lz, lA, gP, gQ, gR, gS, gT, T, gU, lB, lC, q, gV int32
	var gW, cW, gX, lD, lE, lF, lG, gY, gZ, g0, g1, g2, aS, lH, lI, lJ int32
	var lK, g3, g4, g5, U, g6, lL, lM, r, g7, g8, cX, g9, lN, lO, lP int32
	var lQ, ha, hb, hc, hd, he, hf, V, hg, W, lR, lS, lT, cY, hh, hi int32
	var hj, hk, cZ, c0, hl, c1, hm, hn, lU, ar, ho, hp, lV, lW, x, hq int32
	var hr, aT, k, X, lX, lY, lZ, c2, hs, ht, hu, c3, c4, hv, c5, hw int32
	var hx, l4, as, hy, hz, l5, l6, y, hA, hB, aU, s, l7, l8, l9, ma int32
	var mb, mc, Y, hC, md, me, at, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var mf, hM, hN, hO, hP, aV, aW, I, J, K, aX, aY, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, mg, mh, mi, mj, mk, Z, h2, ml int32
	var mm, i, h3, h4, h5, h6, h7, bD, h8, mn, c6, mo, aZ, h9, ia, mp int32
	var mq, mr, ib, c7, ic, ms, aa, id, mt, mu, ie, ig, ih, ii, ij, a0 int32
	var ik, il, im, in, io, mv, c8, mw, a1, ip, c9, iq, mx, my, mz, ir int32
	var da, is, it, ab, iu, iv, iw, ix, mA, mB, mC, mD, bE, iy, iz, iA int32
	var db, dc, a2, e, f, g, a3, a4, a5, a6, dd, a7, a8, a9, ba, bb int32
	var bc, bd, iB, be, bf, ac, ad, bg, ae, af, ag, bF, bG, iC, iD, iE int32
	var iF, iG, iH, bH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, de, iR, iS int32
	var df, iT, mE, bh, bi, dg, dh, bj, iU, bI, bJ, bK, L, N, O, iV int32
	var iW, l, j, iX, iY, bL, iZ, i0, bM, i1, i2, bN, i3, i4, bO, i5 int32
	var i6, bP, i7, i8, bQ, i9, ja, bR, jb, jc, bS, jd, je, bT, jf, jg int32
	var bk, bU, mF, mG, mH, bV, jh, ji, bW, jj, jk, bX, jl, jm, bY, jn int32
	var jo, bZ, jp, jq, b0, jr, js, b1, jt, ju, b2, jv, jw, b3, jx, jy int32
	var jz, bl int32
	var b4, mI, mJ, mK, mL, mM, bm, bn int64
	_, _, _, _, _ = jF, jO, kq, kJ, mH
	di = 0
	jA = m.G0
	b = jA - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	au = m.G1
	mI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mM
	if l3 == di {
		goto ad
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto ad
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bD
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 9:
		goto bE
	default:
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp + 48486
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 21592
	jD = m.G15
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_Format(m, jE, bp+102398, b+16)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ == 0 {
		goto u
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jp {
		goto u
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	if jq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b0 == 0 {
		goto v
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jr {
		goto v
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = js
	if js != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b3 == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	jz = m.G1
	Fn359(m, jz+48459, 750, jz+2146)
	a = m.M
	bl = 0
m:
	m.G0 = b + 176
	return bl
k:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV == 0 {
		goto l
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jh {
		goto l
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ji
	if ji != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + 48486
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU + 21592
	mF = m.G15
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, bU+102398, b+48)
	a = m.M
	goto k
bG:
	bk = ai + 2
	goto f
bH:
	bk = ai + 3
	goto f
n:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[15])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[16])))
	if dJ < 1 {
		goto am
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if jN != 40 {
		goto am
	}
	dK = m.G1
	dL = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[16]))) = dL
	B = *(*int32)(unsafe.Add(a, uint32(dK+860884+dL<<2)+2988))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(B))) = bm
	jO = m.Env.PyObject_Init(m, B, bq)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	dS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dS + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cw
	dT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	dU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dU {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dU + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu
	dV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dV {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dV + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dW + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cs
	dX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dX + 1
bO:
	dY = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[6])))
	jR = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cy, jR)
	a = m.M
	if av == 0 {
		goto bP
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dZ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = av
bR:
	d2 = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if d2 == -1 {
		goto an
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	if d2 == d5 {
		goto bS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = m.G23
	if ax == jV {
		goto ap
	}
	jW = m.G24
	if ax == jW {
		goto ap
	}
	jX = m.G5
	if ax != jX {
		goto bT
	}
ap:
	jY = m.G23
	h0 = base.B2i32(ax == jY)
bU:
	if h0 == 0 {
		goto bV
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
bW:
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	mi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mg
	mj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mj
	mk = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[17])))
	if Z == 0 {
		h7 = d
		goto bX
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h2 + 1
bY:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[18])))
	i = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h3 {
		goto aq
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h4
	if h4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h5 {
		goto ar
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h6
	if h6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if i != 0 {
		goto bZ
	}
	h7 = 0
bX:
	bD = 0
	a7 = c
	a8 = h7
	a9 = bD
	ba = bD
	bb = bD
	bc = bD
	bd = 765
o:
	iB = 0
	be = a7
	bf = iB
	ac = a8
	ad = a9
	bg = iB
	ae = ba
	af = bb
	ag = bc
	bF = bd
z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bG == 0 {
		goto A
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iC {
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iD
	if iD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto B
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if ae == 0 {
		goto C
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iG {
		goto C
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iH
	if iH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bH == 0 {
		goto D
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iI {
		goto D
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iJ
	if iJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if ag == 0 {
		goto E
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iK {
		goto E
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iL
	if iL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if af == 0 {
		goto F
	}
	iM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iM {
		goto F
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iN
	if iN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	if ad == 0 {
		goto G
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iO {
		goto G
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iP
	if iP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	iQ = m.G1
	Fn359(m, iQ+48459, bF, iQ+2146)
	a = m.M
	de = 0
	if bf == de {
		bI = be
		bJ = de
		bK = bg
		goto H
	}
	iR = be
	iS = de
	df = bf
	iT = bg
b0:
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	bh = iR
	bi = iS
	dg = df
	dh = mE
	bj = iT
b1:
	if 1073741823 < dh {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	iU = dh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iU
	if iU != 0 {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	if bj == 0 {
		l = bh
		j = bi
		goto b
	}
	L = bh
	N = bi
	O = bj
g:
	iV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iV {
		l = L
		j = N
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iW
	if iW != 0 {
		l = L
		j = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = L
	j = N
b:
	iX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iX {
		goto as
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iY
	if iY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == 0 {
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		goto I
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i0
	if i0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM == 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bN == 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i3 {
		goto K
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i4
	if i4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO == 0 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < i5 {
		goto L
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = i6
	if i6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP == 0 {
		goto M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i7 {
		goto M
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i8
	if i8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bQ == 0 {
		goto N
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < i9 {
		goto N
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ja
	if ja != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR == 0 {
		goto O
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jb {
		goto O
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jc
	if jc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto P
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jd {
		goto P
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = je
	if je != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		bl = j
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jf {
		bl = j
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jg
	if jg != 0 {
		bl = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bl = j
	goto m
at:
	dC = (1 - l2) & 3
	if dC == 0 {
		cr = l2
		goto b2
	}
	cp = b + 128 + l2<<2
	dD = dC
	cq = l2
b3:
	jI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if jI == 0 {
		bk = cq
		goto f
	}
	dE = cq + 1
	dF = dD + -1
	if dF != 0 {
		cp = cp + 4
		dD = dF
		cq = dE
		goto b3
	}
	cr = dE
b2:
	if uint32(l2+-6) < 3 {
		goto n
	}
	ah = b + 128 + cr<<2
	ai = cr
b4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if jJ == 0 {
		bk = ai
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if jK != 0 {
		goto b5
	}
	bk = ai + 1
	goto f
bD:
	co = 0
	jG = m.G1
	jH = Fn490(m, l3, dj, b+80, co, b+128, l2, bo, jG+48486, co)
	a = m.M
	if jH < co {
		goto k
	}
	goto at
ad:
	if l2 != 9 {
		goto bF
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dt {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dt + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < du {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = du + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dv {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dv + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dw {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dw + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dx {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dx + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dy {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dy + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dz {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dz + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dA {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dB + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	goto n
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ds + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = 0
	jB = m.G1
	jC = Fn490(m, l3, dj, b+80, ce, b+128, l2, bo, jB+48486, ce)
	a = m.M
	if jC < ce {
		goto k
	}
	if 8 < uint32(l2) {
		goto n
	}
	goto at
af:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dr + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	goto ae
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
	goto af
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dp {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dp + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	goto ag
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	do = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < do {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = do + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	goto ah
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dn + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ai
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	goto aj
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dl + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	goto ak
bE:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	goto al
b5:
	jL = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if jL == 0 {
		goto bG
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if jM == 0 {
		goto bH
	}
	dG = ai + 4
	if dG != 9 {
		ah = ah + 16
		ai = dG
		goto b4
	}
	goto n
H:
	if bK == 0 {
		l = bI
		j = bJ
		goto b
	}
	L = bI
	N = bJ
	O = bK
	goto g
h:
	dd = 0
	a7 = a3
	a8 = dd
	a9 = a4
	ba = dd
	bb = a5
	bc = dd
	bd = a6
	goto o
a:
	a3 = e
	a4 = f
	a5 = 0
	a6 = g
	goto h
am:
	jP = *(*int32)(unsafe.Add(a, uint32(bq)+152))
	dM = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, bq, 0)
	a = m.M
	if dM != 0 {
		c = dM
		goto bI
	}
	dN = 0
	dO = 750
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		e = dP
		f = dN
		g = dO
		goto a
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	e = dR
	f = dN
	g = dO
	goto a
bS:
	jZ = m.G23
	if z == jZ {
		goto au
	}
	j0 = m.G24
	if z == j0 {
		goto au
	}
	j1 = m.G5
	if z != j1 {
		goto co
	}
au:
	j2 = m.G23
	ea = base.B2i32(z == j2)
cp:
	if ea == 0 {
		goto cq
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[19])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cA, j4)
	a = m.M
	if ay == eb {
		goto cr
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	C = ay
ct:
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j9 = m.G28
	if j8 == j9 {
		goto cu
	}
	en = b + 84
	az = C
	aj = 0
	eo = -2147483646
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ep = 0
	eq = Fn345(m, az, en, eo, ep)
	a = m.M
	if aj == ep {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if eq == ew {
		hZ = et
		goto aw
	}
	cC = eq
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cC
	ka = m.G23
	if A == ka {
		goto ay
	}
	kb = m.G24
	if A == kb {
		goto ay
	}
	kc = m.G5
	if A != kc {
		goto cw
	}
ay:
	kd = m.G23
	ez = base.B2i32(A == kd)
cx:
	if ez == 0 {
		goto cy
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[5])))
	cD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[19])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ke, cD, kf)
	a = m.M
	if aA == eA {
		goto cz
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	D = aA
cB:
	kj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kk = m.G28
	if kj == kk {
		goto cC
	}
	eM = b + 84
	aB = D
	ak = 0
	eN = -2147483646
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	eO = 0
	eP = Fn345(m, aB, eM, eN, eO)
	a = m.M
	if ak == eO {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eV
	if eP == eV {
		hY = eS
		goto aA
	}
	cF = eP
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&32 == 0 {
		goto cE
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		goto cF
	}
	e = c
	f = 0
	g = 783
	goto a
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if d6 <= d7 {
		h0 = d7
		goto bU
	}
	e = c
	f = d6
	g = 764
	goto a
an:
	e = c
	f = 0
	g = 763
	goto a
bP:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto aC
	}
	jS = m.G17
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, d0, jT)
	a = m.M
	if jU != 0 {
		goto cG
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	e = c
	f = d1
	g = 763
	goto a
aC:
	cz = Fn362(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	if cz == 0 {
		goto an
	}
	aw = cz
	goto bR
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
aw:
	e = c
	f = hZ
	g = 779
	goto a
co:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d9 < d8 {
		hZ = d8
		goto aw
	}
	ea = d9
	goto cp
cq:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		cC = eg
		goto ax
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	cC = ei
	goto ax
cr:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aD
	}
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, ee, j6)
	a = m.M
	if j7 != 0 {
		goto cH
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ef
	e = c
	f = ef
	g = 779
	goto a
aD:
	cB = Fn362(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if cB != 0 {
		C = cB
		goto ct
	}
	e = c
	f = 0
	g = 779
	goto a
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cu:
	br = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ej {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ej + 1
cI:
	ek = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ek {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ek + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	en = b + 80
	az = bs
	aj = br
	eo = 3
	goto cv
aA:
	e = c
	f = hY
	g = 780
	goto a
cw:
	ex = 0
	ey = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ey < ex {
		hY = ex
		goto aA
	}
	ez = ey
	goto cx
cy:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		cF = eF
		goto aB
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = eG + 1
	cF = eH
	goto aB
cz:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aF
	}
	kg = m.G17
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, eD, kh)
	a = m.M
	if ki != 0 {
		goto cK
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	e = c
	f = eE
	g = 780
	goto a
aF:
	cE = Fn362(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if cE != 0 {
		D = cE
		goto cB
	}
	e = c
	f = 0
	g = 780
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eI + 1
cL:
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eM = b + 80
	aB = bu
	ak = bt
	eN = 3
	goto cD
aH:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	u = aq
	v = aq
S:
	lw = Fn502(m, ap, gJ, b+164, b+172, b+168, gI)
	a = m.M
	switch lw + 1 {
	case 0:
		aX = u
		aY = v
		hQ = aq
		hR = 0
		hS = 794
		goto cN
	case 1:
		goto cO
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gM
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == gM {
		goto U
	}
	gN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gN {
		goto U
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gO
	if gO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lx = m.G23
	if aR == lx {
		goto aI
	}
	ly = m.G24
	if aR == ly {
		goto aI
	}
	lz = m.G5
	if aR != lz {
		goto cP
	}
aI:
	lA = m.G23
	gT = base.B2i32(aR == lA)
cQ:
	if gT == 0 {
		goto cR
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	gU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gU {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gU + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	q = m.Env.PyObject_VectorcallMethod(m, lC, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto aJ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	gX = 795
	if q == cW {
		aV = cW
		aW = gX
		goto i
	}
	lD = m.G23
	if q == lD {
		goto aK
	}
	lE = m.G24
	if q == lE {
		goto aK
	}
	lF = m.G5
	if q != lF {
		goto cT
	}
aK:
	lG = m.G23
	g0 = base.B2i32(q == lG)
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if g0 != 0 {
		u = aQ
		v = w
		goto S
	}
cR:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lH = m.G23
	if aS == lH {
		goto aM
	}
	lI = m.G24
	if aS == lI {
		goto aM
	}
	lJ = m.G5
	if aS != lJ {
		goto cV
	}
aM:
	lK = m.G23
	g5 = base.B2i32(aS == lK)
cW:
	if g5 == 0 {
		goto cX
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	g6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g6 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = g6 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	r = m.Env.PyObject_VectorcallMethod(m, lM, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	g7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g7 {
		goto aN
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g8
	if g8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	g9 = 796
	if r == cX {
		aV = cX
		aW = g9
		goto i
	}
	lN = m.G23
	if r == lN {
		goto aO
	}
	lO = m.G24
	if r == lO {
		goto aO
	}
	lP = m.G5
	if r != lP {
		goto cZ
	}
aO:
	lQ = m.G23
	hc = base.B2i32(r == lQ)
c0:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		goto aP
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hf
	if hc == hf {
		u = aQ
		v = w
		goto S
	}
cX:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	hg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hg + 1
c1:
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lR = m.G23
	if W == lR {
		goto aQ
	}
	lS = m.G24
	if W == lS {
		goto aQ
	}
	lT = m.G5
	if W != lT {
		goto c2
	}
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	hh = base.B2i32(cY < 1073741824)
	hi = m.G23
	if W != hi {
		c1 = W
		hm = hh
		hn = cY
		goto aR
	}
	ar = hi
	ho = hh
	hp = cY
c3:
	if ho == 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	x = m.Env.PyObject_VectorcallMethod(m, lW, b+80, int32(-2147483646), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hq {
		goto aS
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hr
	if hr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	if x != 0 {
		goto c5
	}
	hO = aq
	hP = 790
c6:
	I = hO
	J = 0
	K = hP
c:
	aX = aQ
	aY = w
	hQ = I
	hR = J
	hS = K
cN:
	if aY == 0 {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hT {
		goto V
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hU
	if hU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	hV = 0
	if aX == hV {
		goto W
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hW {
		goto W
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hX
	if hX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	a7 = c
	a8 = ap
	a9 = hV
	ba = aC
	bb = hQ
	bc = hR
	bd = hS
	goto o
aT:
	ap = P
	gI = e3
	gJ = 0
	goto aH
cE:
	e8 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[5])))
	cM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[23])))
	ky = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kx, cM, ky)
	a = m.M
	if aE == 0 {
		goto c7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	E = aE
c9:
	kC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kD = m.G28
	if kC == kD {
		goto da
	}
	al = 0
	aF = E
	fg = b + 84
	fh = -2147483647
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fi = 0
	n = Fn345(m, aF, fg, fh, fi)
	a = m.M
	if al == fi {
		goto X
	}
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aU:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	fn = 799
	if n == F {
		aP = fn
		goto j
	}
	kE = m.G23
	if n == kE {
		goto aV
	}
	kF = m.G24
	if n == kF {
		goto aV
	}
	kG = m.G5
	if n != kG {
		goto dc
	}
aV:
	kH = m.G23
	fq = base.B2i32(n == kH)
dd:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aW
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	if fq == 0 {
		goto de
	}
	ft = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[24])))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[25])))
	if fu < 1 {
		goto aX
	}
	kI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if kI != 40 {
		goto aX
	}
	fv = m.G1
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[25]))) = fw
	G = *(*int32)(unsafe.Add(a, uint32(fv+860884+fw<<2)+3024))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(G))) = bn
	kJ = m.Env.PyObject_Init(m, G, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
df:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
dh:
	k2 = m.G2
	aG = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[26])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[30])))
	h = Fn526(m, k3, k2+74, k4, H, k5, k6, k7)
	a = m.M
	if h == 0 {
		aI = H
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	f0 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[5])))
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[31])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cR, k9)
	a = m.M
	if aH == 0 {
		goto di
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f1 {
		p = aH
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1 + 1
	p = aH
aZ:
	ld = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[32])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if f8 == 0 {
		goto dj
	}
	lf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	an = lf
dk:
	aJ = 816
	if an == 0 {
		aM = p
		aN = F
		aO = aJ
		goto p
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	li = m.G28
	if lh == li {
		goto dl
	}
	ao = 0
	aK = p
	gd = b + 84
	ge = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	gf = 0
	lj = Fn345(m, aK, gd, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lj
	if ao == gf {
		goto Z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto Z
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	gk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if t != 0 {
		goto dn
	}
	gm = 0
	aM = gm
	aN = gm
	aO = aJ
p:
	bC = 0
	be = c
	bf = bC
	ac = bC
	ad = aM
	bg = h
	ae = bC
	af = aN
	ag = bC
	bF = aO
	goto z
cF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	kn = m.G5
	if d != kn {
		goto do
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 16104
	ko = m.G4
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, eX+102649, b)
	a = m.M
	cK = eW
a2:
	cL = 0
	a7 = c
	a8 = cL
	a9 = cK
	ba = aC
	bb = cL
	bc = cL
	bd = 794
	goto o
do:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kr = m.G9
	ks = m.G1
	if eY == kr {
		goto dp
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[33])))
	kt = m.G33
	if eY != kt {
		goto dq
	}
dp:
	e0 = m.Env.PyDict_Size(m, d)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		aD = d
		cI = 1
		cJ = e0
		goto a3
	}
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1 + e2
	aD = d
	cI = e2
	cJ = e0
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		ap = aD
		gI = cI
		gJ = cJ
		goto aH
	}
	cK = 0
	goto a2
dq:
	if eZ == 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e3 = 0
	P = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483647), e3)
	a = m.M
	if P != 0 {
		goto ds
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e4
	cK = e4
	goto a2
q:
	aD = bv
	cI = 0
	cJ = bw
	goto a3
dr:
	kw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	bv = kw
	bw = 0
	goto q
ds:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ku = m.G29
	if e5 == ku {
		goto aT
	}
	kv = m.G12
	if e5 == kv {
		goto aT
	}
	cG = m.Env.PyObject_GetIter(m, P)
	a = m.M
	cH = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		bv = cG
		bw = cH
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		bv = cG
		bw = cH
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	bv = cG
	bw = cH
	goto q
c7:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto a4
	}
	kz = m.G17
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fa, kA)
	a = m.M
	if kB != 0 {
		goto dt
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fb
	e = c
	f = fb
	g = 799
	goto a
a4:
	cN = Fn362(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	if cN != 0 {
		E = cN
		goto c9
	}
	e = c
	f = 0
	g = 799
	goto a
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
da:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fc {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fc + 1
du:
	fd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fd {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fd + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto a5
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	al = cO
	aF = bx
	fg = b + 80
	fh = 2
	goto db
j:
	a3 = c
	a4 = 0
	a5 = F
	a6 = aP
	goto h
a6:
	aM = 0
	aN = F
	aO = 816
	goto p
di:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dw
	}
	la = m.G17
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, f5, lb)
	a = m.M
	if lc == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	f6 = Fn362(m, cR)
	a = m.M
	if f6 == 0 {
		goto a6
	}
	p = f6
	goto aZ
Y:
	bA = 801
	f2 = m.G1
	Fn359(m, f2+25320, bA, f2+2146)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f3 {
		aP = bA
		goto j
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f4
	if f4 != 0 {
		aP = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	a3 = c
	a4 = 0
	a5 = F
	a6 = bA
	goto h
a7:
	fV = 0
	a7 = c
	a8 = fV
	a9 = fR
	ba = fS
	bb = fT
	bc = fV
	bd = fU
	goto o
dc:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fo <= fp {
		fq = fp
		goto dd
	}
	fR = fo
	fS = n
	fT = 0
	fU = fn
	goto a7
de:
	bz = 818
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[34])))
	am = Fn344(m, kM)
	a = m.M
	if am == 0 {
		aP = bz
		goto j
	}
	fB = m.Env.PyObject_IsInstance(m, d, am)
	a = m.M
	if fB == -1 {
		fQ = am
		goto a8
	}
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	if fB == 0 {
		goto dx
	}
	kN = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[35])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if fF == 0 {
		goto dy
	}
	kP = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cP, fE)
	a = m.M
	Q = kP
dz:
	if Q == 0 {
		aP = bz
		goto j
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[36])))
	kT = m.G24
	o = Fn516(m, Q, kS, kT)
	a = m.M
	if o == 0 {
		fQ = Q
		goto a8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fG {
		goto ba
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fH
	if fH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	kU = m.G23
	if o == kU {
		goto bb
	}
	kV = m.G24
	if o == kV {
		goto bb
	}
	kW = m.G5
	if o != kW {
		goto dA
	}
bb:
	kX = m.G23
	fK = base.B2i32(o == kX)
dB:
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto bc
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	if fK != 0 {
		goto dC
	}
dx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fN + 1
dD:
	l = c
	j = d
	goto b
aX:
	kK = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fx = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fx != 0 {
		H = fx
		goto df
	}
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < fz {
		aI = fy
		goto Y
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz + 1
	aI = fA
	goto Y
a8:
	fR = 0
	fS = fQ
	fT = F
	fU = bz
	goto a7
dC:
	kY = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[37])))
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fP == 0 {
		goto dE
	}
	k0 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	cQ = k0
dF:
	if cQ != 0 {
		l = c
		j = cQ
		goto b
	}
	a3 = c
	a4 = 0
	a5 = F
	a6 = 819
	goto h
dy:
	kQ = m.Env.PyObject_GetAttr(m, cP, fE)
	a = m.M
	Q = kQ
	goto dz
dA:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto dB
	}
	a3 = c
	a4 = fI
	a5 = o
	a6 = bz
	goto h
dE:
	k1 = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	cQ = k1
	goto dF
dj:
	lg = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	an = lg
	goto dk
dl:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f9 + 1
dG:
	ga = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ga {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ga + 1
dH:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto bd
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	ao = cT
	aK = cS
	gd = b + 80
	ge = 2
	goto dm
dn:
	lk = m.G23
	if t == lk {
		goto be
	}
	ll = m.G24
	if t == ll {
		goto be
	}
	lm = m.G5
	if t != lm {
		goto dI
	}
be:
	ln = m.G23
	gq = base.B2i32(t == ln)
dJ:
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		goto bf
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bf:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gt
	if gq == gt {
		goto dK
	}
	lo = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[32])))
	lp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if gv == 0 {
		goto dL
	}
	lq = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, d, gu)
	a = m.M
	R = lq
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	cU = 0
	if R == cU {
		cV = cU
		goto aa
	}
	ls = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lt = m.G29
	if ls != lt {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gw {
		S = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gw + 1
	S = h
bg:
	gy = 0
	bB = Fn395(m, R, S, gy)
	a = m.M
	if bB != 0 {
		goto dO
	}
	aM = S
	aN = gy
	aO = aJ
	goto p
aa:
	aM = cV
	aN = 0
	aO = aJ
	goto p
dI:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gp < gn {
		cV = gn
		goto aa
	}
	gq = gp
	goto dJ
dK:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	gE = 0
	gF = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), gE)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gG {
		goto bh
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gH
	if gH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	aL = 0
	if gF != 0 {
		L = c
		N = gF
		O = h
		goto g
	}
	be = c
	bf = aL
	ac = aL
	ad = gE
	bg = h
	ae = aL
	af = aL
	ag = aL
	bF = aJ
	goto z
dL:
	lr = m.Env.PyObject_GetAttr(m, d, gu)
	a = m.M
	R = lr
	goto dM
dN:
	gx = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if gx == 0 {
		cV = cU
		goto aa
	}
	S = gx
	goto bg
dO:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto bi
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		L = c
		N = bB
		O = h
		goto g
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		L = c
		N = bB
		O = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	L = c
	N = bB
	O = h
	goto g
i:
	I = 0
	J = aV
	K = aW
	goto c
cO:
	gR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	Fn325(m, v)
	a = m.M
	Fn325(m, u)
	a = m.M
	l = c
	j = aC
	goto b
cP:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if gP <= gQ {
		gT = gQ
		goto cQ
	}
	aV = gP
	aW = 795
	goto i
cT:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gZ < gY {
		aV = gY
		aW = gX
		goto i
	}
	g0 = gZ
	goto cU
cV:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cW
	}
	I = 0
	J = g3
	K = 796
	goto c
cZ:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hb < ha {
		aV = ha
		aW = g9
		goto i
	}
	hc = hb
	goto c0
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lX = m.G23
	if X == lX {
		goto bk
	}
	lY = m.G24
	if X == lY {
		goto bk
	}
	lZ = m.G5
	if X != lZ {
		goto dQ
	}
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	hs = base.B2i32(c2 < 1073741824)
	ht = m.G23
	if X != ht {
		c5 = X
		hw = hs
		hx = c2
		goto bl
	}
	as = ht
	hy = hs
	hz = c2
dR:
	if hy == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	y = m.Env.PyObject_VectorcallMethod(m, l6, b+80, int32(-2147483646), int32(0))
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bm
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	if y != 0 {
		goto dT
	}
	I = aq
	J = k
	K = 791
	goto c
aR:
	if hm == 0 {
		k = c1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = lU
	goto d
c2:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if !(hj <= hk) {
		I = 0
		J = hj
		K = 790
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hl = base.B2i32(c0 < 1073741824)
	if hk != 0 {
		ar = cZ
		ho = hl
		hp = c0
		goto c3
	}
	c1 = cZ
	hm = hl
	hn = c0
	goto aR
c5:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	if aT == 1073741823 {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		k = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = x
	goto d
e:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l8
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb
	mc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[38])))
	if Y != 0 {
		goto dU
	}
	I = s
	J = k
	K = 784
	goto c
bl:
	if hw == 0 {
		s = c5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hx + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = l4
	goto e
dQ:
	hu = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if !(0 <= hu) {
		I = 0
		J = k
		K = 791
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	hv = base.B2i32(c4 < 1073741824)
	if hu != 0 {
		as = c3
		hy = hv
		hz = c4
		goto dR
	}
	c5 = c3
	hw = hv
	hx = c4
	goto bl
dT:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	if aU == 1073741823 {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		s = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = y
	goto e
dU:
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hC {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hC + 1
dV:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[39])))
	at = m.Env.PyObject_VectorcallMethod(m, me, b+80, int32(-2147483646), Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bn
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hF {
		goto bo
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hG
	if hG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		goto bp
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bp:
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto bq
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hK
	if hK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bq:
	if at == 0 {
		hL = 0
		I = hL
		J = hL
		K = 784
		goto c
	}
	mf = m.Env.PyDict_SetItem(m, aC, w, at)
	a = m.M
	if mf != 0 {
		hO = 0
		hP = 784
		goto c6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto br
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	u = aQ
	v = w
	goto S
ab:
	a2 = 0
	be = c
	bf = i
	ac = a2
	ad = db
	bg = a2
	ae = a2
	af = a2
	ag = a2
	bF = dc
	goto z
bs:
	db = 0
	dc = 774
	goto ab
bt:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+52))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+56))
	if iw == 0 {
		goto bu
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if ix == 0 {
		goto bu
	}
	mA = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	bE = mA
bv:
	if bE == 0 {
		goto bs
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bw:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iA
	iR = c
	iS = bE
	df = i
	iT = iA
	goto b0
dW:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if is <= 1073741823 {
		goto dX
	}
	l = c
	j = i
	goto b
dY:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bx
	}
	mx = m.G17
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, iq, my)
	a = m.M
	if mz != 0 {
		goto dZ
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	db = ir
	dc = 774
	goto ab
ac:
	db = c9
	dc = 773
	goto ab
by:
	ik = 0
	il = m.Env.PySequence_Contains(m, i, a0)
	a = m.M
	if il < ik {
		c9 = ik
		goto ac
	}
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto bz
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if il != 1 {
		goto dW
	}
	io = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[5])))
	c8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[7])))
	mw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c8, mw)
	a = m.M
	if a1 == 0 {
		goto dY
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ip {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ip + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	ab = a1
	goto bt
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ic {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ic + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ms = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[40])))
	if aa == 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = id + 1
d3:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[41])))
	ie = m.Env.PyObject_VectorcallMethod(m, mu, b+80, int32(-2147483647), aa)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ig {
		goto bA
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ih
	if ih != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	if ie != 0 {
		l = c
		j = ie
		goto b
	}
d2:
	e = c
	f = 0
	g = 777
	goto a
bZ:
	h8 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[5])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[7])))
	mo = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mn, c6, mo)
	a = m.M
	if aZ == 0 {
		goto d4
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h9 + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = aZ
	goto by
d4:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto bC
	}
	mp = m.G17
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, ia, mq)
	a = m.M
	if mr != 0 {
		goto d6
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ib
	c9 = ib
	goto ac
bC:
	c7 = Fn362(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	if c7 != 0 {
		a0 = c7
		goto by
	}
	c9 = 0
	goto ac
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
bx:
	da = Fn362(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = da
	if da != 0 {
		ab = da
		goto bt
	}
	goto bs
dZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
dX:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	bh = c
	bi = i
	dg = i
	dh = it
	bj = 0
	goto b1
bu:
	if iv == 0 {
		goto d7
	}
	mB = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	if mB != 0 {
		mC = Fn548(m, i, ab)
		a = m.M
		bE = mC
		goto bv
	}
d7:
	mD = Fn549(m, i, ab)
	a = m.M
	bE = mD
	goto bv
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, jn, b, c5, b8, b9, c6, ca, c7, jo, c8, jp, c9, jq, da, jr int32
	var db, bs, js, cb, jt, cc, dc, cd, dd, ju, de, jv, df, bt, jw, jx int32
	var jy, n, aC, o, C, dg, bu, dh, jz, di, dj, aW, jA, jB, dk, dl int32
	var dm, dn, do, dp, c, dq, jC, ce, jD, aX, dr, ds, jE, jF, jG, dt int32
	var cf, Y, jH, du, jI, dv, jJ, jK, D, dw, dx, dy, jL, jM, cg, ch int32
	var dz, dA, dB, dC, aD, aY, dD, dE, jN, jO, dF, jP, dG, dH, dI, dJ int32
	var ci, bv, dK, dL, E, bw, dM, jQ, jR, jS, jT, dN, jU, jV, jW, jX int32
	var cj, aZ, jY, jZ, j0, j1, ck, a0, j2, j3, j4, j5, dO, dP, dQ, dR int32
	var dS, j6, cl, j7, a1, dT, dU, j8, j9, ka, dV, cm, L, kb, kc, bx int32
	var cn, dW, dX, dY, dZ, a2, d0, aE, d1, d2, t, d3, d4, d5, d6, co int32
	var Z, kd, ke, kf, kg, d7, d8, d9, ea, eb, ec, kh, ed, ki, cp, kj int32
	var a3, ee, ef, kk, kl, km, eg, F, kn, eh, ko, ei, kp, kq, p, ej int32
	var ek, el, em, kr, ks, u, en, cq, eo, ep, eq, cr, kt, ku, kv, kw int32
	var er, es, et, eu, ev, kx, ky, ew, by, ex, d, kz, kA, kB, kC, ey int32
	var ez, eA, cs, eB, eC, eD, eE, kD, eF, eG, kE, eH, e, eI, kF, ct int32
	var kG, a4, eJ, eK, kH, kI, kJ, eL, G, kK, eM, kL, eN, kM, kN, aa int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, kO, N, eW, kP, kQ, cu, eX, eY int32
	var eZ, e0, e1, e2, e3, kR, e4, kS, e5, cv, kT, kU, cw, e6, kV, kW int32
	var kX, kY, e7, e8, O, kZ, k0, bz, cx, e9, fa, fb, fc, fd, aF, fe int32
	var ff, k1, a5, fg, k2, bA, fh, fi, cy, fj, fk, fl, fm, fn, fo, f int32
	var fp, fq, k3, cz, k4, a6, fr, fs, k5, k6, k7, ft, cA, ab, k8, fu int32
	var k9, fv, la, lb, v, cB, cC, fw, fx, lc, fy, ld, fz, le, lf, ac int32
	var lg, lh, bB, cD, fA, fB, fC, fD, aG, a7, fE, fF, fG, H, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, bC, li, fP, lj, fQ, lk, ll, fR, cE, lm int32
	var ln, lo, lp, fS, cF, P, lq, fT, lr, fU, ls, lt, a8, cG, a9, cH int32
	var lu, fV, lv, fW, lw, lx, bD, Q, ly, lz, bE, bF, fX, fY, fZ, f0 int32
	var aH, f1, ba, f2, lA, ad, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var cI, cJ, gd, ge, cK, gf, lB, cL, lC, bb, gg, gh, lD, lE, lF, gi int32
	var I, lG, lH, bG, cM, gj, gk, gl, gm, aI, aJ, gn, gp, lI, ae, gq int32
	var bc, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, aK, lJ, cN, af int32
	var lK, gC, cO, gD, cP, gE, lL, ag, ah, ai, lM, gF, lN, gG, lO, lP int32
	var gH, gI, gJ, lQ, lR, lS, lT, bH, gK, R, lU, lV, cQ, cR, gL, gM int32
	var gN, gO, aL, aj, gP, gQ, lW, S, gR, bd, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, be, bf, bg, lX, lY int32
	var lZ, l4, l5, bI, g9, ha, hb, bh, l6, l7, l8, bi, l9, cS, ak, ma int32
	var hc, cT, hd, cU, he, mb, al, am, an, mc, hf, md, hg, me, mf, hh int32
	var cV, mg, mh, mi, mj, hi, bJ, cW, T, mk, hj, ml, hk, mm, mn, ao int32
	var mo, mp, bK, cX, hl, hm, hn, ho, bj, hp, ap, hq, mq, U, hr, bk int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, cY, hB, hC, hD, hE, hF, hG int32
	var hH, bl, hI, hJ, hK, bL, bM, mr, bN, ms, mt, mu, mv, mw, hL, j int32
	var hM, mx, k, hN, hO, cZ, hP, hQ, l, hR, hS, my, mz, hT, mA, mB int32
	var mC, mD, hU, bm, bn, mE, mF, aM, hV, hW, hX, mG, hY, mH, hZ, mI int32
	var mJ, J, mK, mL, aN, aO, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, mM, mN, mO, aq, ib, ic, id, ie, mP, ig, ih, ii, mQ, aP, ij int32
	var ik, il, im, in, ar, as, at, au, av, aw, bO, aQ, io, ip, mR, mS int32
	var mT, mU, mV, mW, aR, iq, ir, aS, aT, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, bo, bp, bP, iB, iC, iD, V, W, X, bQ, c0, c1, aU, c2 int32
	var g, h, i, iE, iF, iG, iH, iI, iJ, bq, w, q, x, r, y, s int32
	var K, z, A, B, bR, iK, iL, iM, iN, bS, iO, iP, iQ, iR, bT, iS int32
	var iT, iU, iV, iW, c3, bU, bV, bW, bX, bY, bZ, b0, iX, iY, aV, ax int32
	var ay, az, aA, aB, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, b1, i9 int32
	var ja, b2, jb, jc, b3, jd, je, jf, b4, mX, mY, mZ, b5, jg, jh, b6 int32
	var ji, jj, b7, jk, jl, jm, br int32
	var m0, m1 int64
	_, _, _, _ = jy, jA, mD, mZ
	c4 = 0
	jn = m.G0
	b = jn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c5 = m.G1
	m0 = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m1
	if l3 == c4 {
		goto W
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto m
	}
	if b8 == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt + 10981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt + 21592
	jw = m.G15
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, bt+102398, b+16)
	a = m.M
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b6 == 0 {
		goto n
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ji {
		goto n
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jj
	if jj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == 0 {
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jk {
		goto o
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jl
	if jl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
o:
	jm = m.G1
	Fn4423(m, jm+10974, 409, jm+2220)
	a = m.M
	br = 0
i:
	m.G0 = b + 160
	return br
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b5 == 0 {
		goto h
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jg {
		goto h
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jh
	if jh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + 10981
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4 + 21592
	mX = m.G15
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, b4+102398, b+48)
	a = m.M
	goto m
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	dg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[44])))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[45])))
	if dh < 1 {
		goto aa
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if jz != 12 {
		goto aa
	}
	di = m.G1
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45]))) = dj
	aW = *(*int32)(unsafe.Add(a, uint32(di+901380+dj<<2)+3036))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	jA = m.Env.PyObject_Init(m, aW, bu)
	a = m.M
	m.Env.PyObject_GC_Track(m, aW)
	a = m.M
	c = aW
bo:
	dq = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[46])))
	ce = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[47])))
	jD = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jC, ce, jD)
	a = m.M
	if aX == 0 {
		goto bp
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dr + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	Y = aX
br:
	jH = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[48])))
	jI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if dv == 0 {
		goto bs
	}
	jJ = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, Y, du)
	a = m.M
	D = jJ
bt:
	dw = 421
	if D == 0 {
		c2 = dw
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jM = m.G28
	if jL == jM {
		goto bu
	}
	aD = 0
	aY = D
	dD = b + 96 | 4
	dE = -2147483645
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jO
	dF = 0
	jP = Fn4448(m, aY, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jP
	if aD == dF {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dI {
		goto ac
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dJ
	if dJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ac:
	ci = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == ci {
		g = c
		h = ci
		i = dw
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dK {
		goto ad
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dL
	if dL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ad:
	E = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	bw = 423
	if E == 0 {
		g = c
		h = ci
		i = bw
		goto a
	}
	dM = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[50])))
	jS = m.G5
	jT = m.Env.PyDict_SetItem(m, E, jR, jS)
	a = m.M
	if jT < dM {
		g = c
		h = dM
		i = bw
		goto a
	}
	dN = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[51])))
	jW = m.G5
	jX = m.Env.PyDict_SetItem(m, E, jV, jW)
	a = m.M
	if jX < dN {
		g = c
		h = dN
		i = bw
		goto a
	}
	cj = 0
	aZ = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[52])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[53])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[46])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[54])))
	ck = Fn4435(m, aZ+739528, jY, cj, jZ, j0, j1)
	a = m.M
	if ck == cj {
		g = c
		h = cj
		i = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+68)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
	if a0 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	j2 = m.G23
	if n == j2 {
		goto ae
	}
	j3 = m.G24
	if n == j3 {
		goto ae
	}
	j4 = m.G5
	if n != j4 {
		goto bw
	}
ae:
	j5 = m.G23
	dQ = base.B2i32(n == j5)
bx:
	if dQ == 0 {
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		d = n
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
	d = n
af:
	kz = m.G23
	if d == kz {
		goto ag
	}
	kA = m.G24
	if d == kA {
		goto ag
	}
	kB = m.G5
	if d != kB {
		goto bz
	}
ag:
	kC = m.G23
	eA = base.B2i32(d == kC)
bA:
	cs = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[46])))
	eC = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[53])))
	eD = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[55])))
	if eA == 0 {
		goto bB
	}
	eE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[56])))
	eF = Fn4435(m, eE+739544, eD, c, eC, eB, kD)
	a = m.M
	if eF != 0 {
		e = eF
		goto ah
	}
	c0 = 0
	c1 = 430
ai:
	aU = 0
	w = c
	q = c0
	x = d
	r = aU
	y = aU
	s = aU
	K = c1
	z = aU
	A = aU
	B = aU
b:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto s
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iM {
		goto t
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iN
	if iN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bS == 0 {
		goto u
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iO {
		goto u
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iP
	if iP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto v
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bT == 0 {
		goto w
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iS {
		goto w
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iT
	if iT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	iU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iU {
		goto x
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iV
	if iV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	iW = m.G1
	Fn4423(m, iW+10974, K, iW+2220)
	a = m.M
	c3 = 0
	if x == c3 {
		aV = w
		ax = c3
		ay = y
		az = z
		aA = A
		aB = B
		goto y
	}
	bU = w
	bV = x
	bW = c3
	bX = y
	bY = z
	bZ = A
	b0 = B
bC:
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iX {
		aV = bU
		ax = bW
		ay = bX
		az = bY
		aA = bZ
		aB = b0
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iY
	if iY != 0 {
		aV = bU
		ax = bW
		ay = bX
		az = bY
		aA = bZ
		aB = b0
		goto y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	aV = bU
	ax = bW
	ay = bX
	az = bY
	aA = bZ
	aB = b0
y:
	if az == 0 {
		goto z
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iZ {
		goto z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i0
	if i0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto B
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if aB == 0 {
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i6
	if i6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	i7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i7 {
		goto aj
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i8
	if i8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b1 == 0 {
		goto D
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i9 {
		goto D
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ja
	if ja != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b2 == 0 {
		goto E
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jb {
		goto E
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jc
	if jc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b3 == 0 {
		br = ax
		goto i
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jd {
		br = ax
		goto i
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = je
	if je != 0 {
		br = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = ax
	goto i
W:
	if l2 != 2 {
		goto bn
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dc + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ju = m.G23
	de = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < de {
		goto bF
	}
	jv = m.G23
	*(*int32)(unsafe.Add(a, uint32(jv))) = de + 1
bF:
	df = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	n = df
	goto j
X:
	jo = m.G1
	c8 = 0
	jp = Fn4566(m, l3, l1+l2<<2, b+96, b+80, l2, b8, jo+10981, c8)
	a = m.M
	if jp < c8 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c9 != 0 {
		bs = c9
		goto bG
	}
	jq = m.G23
	da = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < da {
		goto bH
	}
	jr = m.G23
	*(*int32)(unsafe.Add(a, uint32(jr))) = da + 1
bH:
	db = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	bs = db
bG:
	if 1 < uint32(l2) {
		n = bs
		goto j
	}
	js = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if js == 0 {
		jf = l2
		goto Z
	}
	cb = l2 + 1
	if cb == 2 {
		n = bs
		goto j
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+80+cb<<2)))
	if jt == 0 {
		jf = cb
		goto Z
	}
	n = bs
	goto j
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c7 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = c7 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	goto X
bm:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	goto Y
ak:
	bq = 0
	w = iF
	q = iG
	x = bq
	r = iH
	y = bq
	s = iI
	K = iJ
	z = bq
	A = bq
	B = bq
	goto b
a:
	iE = 0
	iF = g
	iG = h
	iH = iE
	iI = iE
	iJ = i
	goto ak
aa:
	jB = *(*int32)(unsafe.Add(a, uint32(bu)+152))
	dk = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, bu, 0)
	a = m.M
	if dk != 0 {
		c = dk
		goto bo
	}
	dl = 0
	dm = 409
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		g = dn
		h = dl
		i = dm
		goto a
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	g = dp
	h = dl
	i = dm
	goto a
bp:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto al
	}
	jE = m.G17
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, ds, jF)
	a = m.M
	if jG != 0 {
		goto bK
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	g = c
	h = dt
	i = 421
	goto a
al:
	cf = Fn4447(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	if cf != 0 {
		Y = cf
		goto br
	}
	g = c
	h = 0
	i = 421
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	jK = m.Env.PyObject_GetAttr(m, Y, du)
	a = m.M
	D = jK
	goto bt
p:
	g = c
	h = 0
	i = c2
	goto a
bu:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dz + 1
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dA + 1
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	aD = ch
	aY = cg
	dD = b + 96
	dE = 4
	goto bv
bw:
	dO = 0
	dP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dO <= dP {
		dQ = dP
		goto bx
	}
	g = c
	h = dO
	i = 427
	goto a
by:
	dS = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[46])))
	cl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[57])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cl, j7)
	a = m.M
	if a1 == 0 {
		goto bN
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	L = a1
bP:
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kc = m.G28
	if kb == kc {
		goto bQ
	}
	a2 = L
	d0 = b + 100
	aE = 0
	d1 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	d2 = 0
	t = Fn4448(m, a2, d0, d1, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	if aE == d2 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	Z = 427
	if t == co {
		g = c
		h = co
		i = Z
		goto a
	}
	kd = m.G23
	if t == kd {
		goto ao
	}
	ke = m.G24
	if t == ke {
		goto ao
	}
	kf = m.G5
	if t != kf {
		goto bS
	}
ao:
	kg = m.G23
	d9 = base.B2i32(t == kg)
bT:
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	kh = m.G23
	if d9 == ec {
		by = kh
		goto aq
	}
	ed = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[46])))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	kj = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cp, kj)
	a = m.M
	if a3 == 0 {
		goto bU
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ee {
		F = a3
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ee + 1
	F = a3
ar:
	kn = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[59])))
	ko = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ei == 0 {
		goto bV
	}
	kp = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, F, eh)
	a = m.M
	p = kp
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if p != 0 {
		goto bX
	}
	ej = 0
	iF = c
	iG = ej
	iH = ej
	iI = F
	iJ = Z
	goto ak
bN:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto as
	}
	j8 = m.G17
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dU, j9)
	a = m.M
	if ka != 0 {
		goto bY
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV
	g = c
	h = dV
	i = 427
	goto a
as:
	cm = Fn4447(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	if cm != 0 {
		L = cm
		goto bP
	}
	g = c
	h = 0
	i = 427
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bQ:
	bx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dW + 1
bZ:
	dX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dX {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dX + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		goto at
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	a2 = bx
	d0 = b + 96
	aE = cn
	d1 = 2
	goto bR
bS:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d8 < d7 {
		g = c
		h = d7
		i = Z
		goto a
	}
	d9 = d8
	goto bT
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ex + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = by
	goto af
bU:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto b2
	}
	kk = m.G17
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, ef, kl)
	a = m.M
	if km == 0 {
		c2 = Z
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eg = Fn4447(m, cp)
	a = m.M
	if eg == 0 {
		c2 = Z
		goto p
	}
	F = eg
	goto ar
bV:
	kq = m.Env.PyObject_GetAttr(m, F, eh)
	a = m.M
	p = kq
	goto bW
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = em + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, ks, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
G:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	if u == cr {
		g = c
		h = cr
		i = Z
		goto a
	}
	kt = m.G23
	if u == kt {
		goto av
	}
	ku = m.G24
	if u == ku {
		goto av
	}
	kv = m.G5
	if u != kv {
		goto b5
	}
av:
	kw = m.G23
	et = base.B2i32(u == kw)
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		goto aw
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kx = m.G23
	ky = m.G24
	if et != 0 {
		goto b7
	}
	ew = kx
b8:
	by = ew
	goto aq
b4:
	cq = en + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ep = cq
ca:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto G
b9:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto G
	}
	ep = eo
	goto ca
b5:
	er = 0
	es = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if es < er {
		g = c
		h = er
		i = Z
		goto a
	}
	et = es
	goto b6
b7:
	ew = ky
	goto b8
bz:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ey <= ez {
		eA = ez
		goto bA
	}
	c0 = ey
	c1 = 428
	goto ai
ah:
	eI = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[46])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[58])))
	kG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kF, ct, kG)
	a = m.M
	if a4 == 0 {
		goto cb
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eJ {
		G = a4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ + 1
	G = a4
ax:
	kK = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[61])))
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if eN == 0 {
		goto cc
	}
	kM = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, G, eM)
	a = m.M
	aa = kM
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	eO = 441
	if aa != 0 {
		goto ce
	}
	V = 0
	W = G
	X = eO
c:
	bQ = 0
	w = c
	q = V
	x = d
	r = W
	y = bQ
	s = bQ
	K = X
	z = e
	A = bQ
	B = bQ
	goto b
bB:
	eG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[62])))
	eH = Fn4435(m, eG+739560, eD, c, eC, eB, kE)
	a = m.M
	if eH != 0 {
		e = eH
		goto ah
	}
	c0 = 0
	c1 = 435
	goto ai
ay:
	iD = 0
	V = iD
	W = iD
	X = 441
	goto c
cb:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto cf
	}
	kH = m.G17
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, eK, kI)
	a = m.M
	if kJ == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eL = Fn4447(m, ct)
	a = m.M
	if eL == 0 {
		goto ay
	}
	G = eL
	goto ax
cc:
	kN = m.Env.PyObject_GetAttr(m, G, eM)
	a = m.M
	aa = kN
	goto cd
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eP {
		goto az
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	eR = m.Env.PyObject_IsInstance(m, o, aa)
	a = m.M
	if eR == -1 {
		iB = eO
		goto aA
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eU
	if eR == eU {
		goto cg
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	kO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	if N != 0 {
		goto ci
	}
	e2 = o
cj:
	V = 0
	W = e2
	X = 442
	goto c
aA:
	iC = 0
	V = iC
	W = iC
	X = iB
	goto c
aC:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[46])))
	cz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[64])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, k3, cz, k4)
	a = m.M
	if a6 == fp {
		goto ck
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	ab = a6
cm:
	k8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[65])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fv == 0 {
		goto cn
	}
	la = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, ab, fu)
	a = m.M
	v = la
co:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	cB = 0
	cC = 445
	if v == cB {
		bo = cB
		bp = cC
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	lc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[66])))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if fz == 0 {
		goto cp
	}
	le = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, f, fy)
	a = m.M
	ac = le
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	if ac == 0 {
		bo = cB
		bp = cC
		goto g
	}
	lg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lh = m.G28
	if lg == lh {
		goto cr
	}
	aG = 0
	a7 = v
	fE = b + 100
	fF = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	fG = 0
	H = Fn4448(m, a7, fE, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if aG == fG {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aE
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fO
	if H == fO {
		bo = fL
		bp = cC
		goto g
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	li = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[67])))
	lj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lj)+64))
	if fQ == bC {
		goto ct
	}
	lk = m.G1
	ll = m.Env.Py_EnterRecursiveCall(m, lk+10679)
	a = m.M
	if ll != 0 {
		goto I
	}
	fR = 0
	cE = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, e, fP, fR)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE == fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	P = cE
cv:
	lq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[68])))
	lr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fU == 0 {
		goto cw
	}
	ls = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, f, fT)
	a = m.M
	a8 = ls
cx:
	cG = 0
	a9 = 446
	if a8 != 0 {
		goto cy
	}
	cH = 0
	w = c
	q = cH
	x = d
	r = cH
	y = f
	s = cH
	K = a9
	z = e
	A = H
	B = cG
	goto b
cg:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e3
	kR = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[69])))
	kS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kS)+64))
	if e5 == e3 {
		goto cz
	}
	cv = 444
	kT = m.G1
	kU = m.Env.Py_EnterRecursiveCall(m, kT+10679)
	a = m.M
	if kU != 0 {
		iB = cv
		goto aA
	}
	cw = 0
	e6 = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, e, e4, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e6 != 0 {
		O = e6
		goto aG
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto cA
	}
	V = cw
	W = 0
	X = cv
	goto c
ci:
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eW + 1
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[64])))
	cu = m.Env.PyObject_VectorcallMethod(m, kQ, b+96, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eZ {
		goto aI
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e0
	if e0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e1
	if cu != 0 {
		f = cu
		goto aC
	}
	e2 = e1
	goto cj
aG:
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k0 = m.G28
	if kZ == k0 {
		goto cC
	}
	fd = 0
	aF = O
	fe = b + 100
	ff = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fd
	k1 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	if a5 == 0 {
		fo = aF
		goto cE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
cF:
	k2 = m.Env.PyObject_Vectorcall(m, aF, fe, ff, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k2
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == 0 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fh {
		goto J
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fi
	if fi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fj {
		goto aJ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fk
	if fk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fl {
		goto aK
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	if fm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fn != 0 {
		f = fn
		goto aC
	}
	fo = 0
cE:
	V = 0
	W = fo
	X = 444
	goto c
cz:
	e7 = 0
	e8 = m.Env.PyObject_Call(m, e, e4, e7)
	a = m.M
	if e8 != 0 {
		O = e8
		goto aG
	}
	V = e7
	W = 0
	X = 444
	goto c
cA:
	kW = m.G1
	kX = m.G16
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+42561)
	a = m.M
	V = cw
	W = 0
	X = cv
	goto c
cC:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bz
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e9 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = e9 + 1
cG:
	fa = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fa + 1
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	fd = bz
	aF = cx
	fe = b + 96
	ff = 2
	goto cD
g:
	bP = 0
	w = c
	q = bo
	x = d
	r = bP
	y = f
	s = bP
	K = bp
	z = e
	A = bP
	B = bP
	goto b
ck:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aM
	}
	k5 = m.G17
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, fs, k6)
	a = m.M
	if k7 != 0 {
		goto cI
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ft
	bo = ft
	bp = 445
	goto g
aM:
	cA = Fn4447(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	if cA != 0 {
		ab = cA
		goto cm
	}
	bo = 0
	bp = 445
	goto g
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cn:
	lb = m.Env.PyObject_GetAttr(m, ab, fu)
	a = m.M
	v = lb
	goto co
cp:
	lf = m.Env.PyObject_GetAttr(m, f, fy)
	a = m.M
	ac = lf
	goto cq
cr:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fA {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fA + 1
cJ:
	fB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fB {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fB + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto aN
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	aG = cD
	a7 = bB
	fE = b + 96
	fF = 2
	goto cs
aO:
	iA = 0
	w = c
	q = iA
	x = d
	r = ix
	y = f
	s = iA
	K = iy
	z = e
	A = H
	B = iz
	goto b
aP:
	w = c
	q = it
	x = d
	r = iu
	y = f
	s = iv
	K = iw
	z = e
	A = H
	B = 0
	goto b
e:
	is = 0
	it = aS
	iu = is
	iv = is
	iw = aT
	goto aP
ct:
	cF = m.Env.PyObject_Call(m, e, fP, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	if cF != 0 {
		P = cF
		goto cv
	}
	aS = bC
	aT = 446
	goto e
I:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fS
	aS = fS
	aT = 446
	goto e
cu:
	lm = m.Env.PyErr_Occurred(m)
	a = m.M
	if lm != 0 {
		goto I
	}
	ln = m.G1
	lo = m.G16
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	m.Env.PyErr_SetString(m, lp, ln+42561)
	a = m.M
	goto I
cw:
	lt = m.Env.PyObject_GetAttr(m, f, fT)
	a = m.M
	a8 = lt
	goto cx
cy:
	lu = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[70])))
	lv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fW == 0 {
		goto cL
	}
	lw = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, f, fV)
	a = m.M
	bD = lw
cM:
	if bD == 0 {
		ix = a8
		iy = a9
		iz = cG
		goto aO
	}
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto cN
	}
	w = c
	q = 0
	x = d
	r = a8
	y = f
	s = bD
	K = a9
	z = e
	A = H
	B = cG
	goto b
cL:
	lx = m.Env.PyObject_GetAttr(m, f, fV)
	a = m.M
	bD = lx
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a8
	ly = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lz = m.G28
	if ly == lz {
		goto cO
	}
	aH = 0
	f1 = b + 96 | 4
	ba = P
	f2 = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	lA = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[71])))
	if ad == 0 {
		aS = Q
		aT = a9
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = f3 + 1
cQ:
	f4 = m.Env.PyObject_Vectorcall(m, ba, f1, f2, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f4
	if aH == 0 {
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto K
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aQ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto aS
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aS:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI
	if f4 == cI {
		aS = cI
		aT = a9
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aT:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	gf = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[46])))
	cL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[72])))
	lC = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lB, cL, lC)
	a = m.M
	if bb == cK {
		goto cR
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gg {
		I = bb
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg + 1
	I = bb
aU:
	lG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lH = m.G28
	if lG == lH {
		goto cS
	}
	aI = 0
	aJ = I
	gn = b + 96 | 4
	gp = -2147483646
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	lI = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[63])))
	if ae == 0 {
		gx = aJ
		goto cU
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gq + 1
cV:
	bc = m.Env.PyObject_Vectorcall(m, aJ, gn, gp, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	if aI == 0 {
		goto L
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aW:
	if bc != 0 {
		goto cW
	}
	gx = 0
cU:
	gy = 0
	it = gy
	iu = gy
	iv = gx
	iw = 450
	goto aP
cO:
	bE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fX {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX + 1
cX:
	fY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fY {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fY + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	fZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	aH = bE
	f1 = b + 96
	ba = bF
	f2 = 2
	goto cP
aY:
	aS = 0
	aT = 450
	goto e
cR:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cZ
	}
	lD = m.G17
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_GivenExceptionMatches(m, gh, lE)
	a = m.M
	if lF == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gi = Fn4447(m, cL)
	a = m.M
	if gi == 0 {
		goto aY
	}
	I = gi
	goto aU
cS:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gj {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj + 1
c0:
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gk {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gk + 1
c1:
	gl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gl {
		goto aZ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gm
	if gm != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	aI = bG
	aJ = cM
	gn = b + 96
	gp = 3
	goto cT
cW:
	gz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a0:
	gB = b + 96 | 4
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	cN = lJ
c2:
	af = *(*int32)(unsafe.Add(a, uint32(cN)))
	if af == 0 {
		goto c3
	}
	lK = m.G5
	if af != lK {
		goto c4
	}
c3:
	gC = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if gC != 0 {
		cN = gC
		goto c2
	}
	cO = 0
	ag = cO
	ah = cO
	ai = cO
c5:
	lM = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[73])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lN)+64))
	if gG == 0 {
		goto c6
	}
	lO = m.G1
	lP = m.Env.Py_EnterRecursiveCall(m, lO+10679)
	a = m.M
	if lP == 0 {
		goto c7
	}
	gH = 0
	be = gH
	bf = gH
k:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	Fn4405(m, be)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4405(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	lY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	Fn4405(m, bf)
	a = m.M
	lZ = m.G60
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = Fn4422(m, aK, l4)
	a = m.M
	if l5 == bg {
		goto c8
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = g9
	if bI == g9 {
		goto M
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ha {
		goto M
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hb
	if hb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	Fn4425(m, aK, ah, ag, ai)
	a = m.M
l:
	bh = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[74])))
	l8 = m.Env.PyObject_HasAttrWithError(m, f, l7)
	a = m.M
	switch l8 + 1 {
	case 0:
		w = c
		q = bh
		x = d
		r = bh
		y = f
		s = bh
		K = 465
		z = e
		A = H
		B = bh
		goto b
	case 1:
		aP = bh
		goto f
	default:
	}
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cS = l9
c9:
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak == 0 {
		goto da
	}
	ma = m.G5
	if ak != ma {
		goto db
	}
da:
	hc = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if hc != 0 {
		cS = hc
		goto c9
	}
	cT = 0
	al = cT
	am = cT
	an = cT
dc:
	mc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[75])))
	md = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(md)+64))
	if hg == 0 {
		goto dd
	}
	me = m.G1
	mf = m.Env.Py_EnterRecursiveCall(m, me+10679)
	a = m.M
	if mf != 0 {
		goto N
	}
	hh = 0
	cV = m.T0[hg].(func(*base.Module, int32, int32, int32) int32)(m, e, hf, hh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV == hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	T = cV
df:
	mk = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[74])))
	ml = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hk == 0 {
		goto dg
	}
	mm = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, f, hj)
	a = m.M
	ao = mm
dh:
	if ao != 0 {
		goto di
	}
	hK = 0
dj:
	bL = 0
	bM = hK
O:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, mr)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bN
	Fn4405(m, bL)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4405(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	mt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bN
	Fn4405(m, bM)
	a = m.M
	mu = m.G55
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = Fn4422(m, bi, mv)
	a = m.M
	if mw != 0 {
		goto dk
	}
	iq = 0
	ir = 467
dl:
	Fn4425(m, bi, am, al, an)
	a = m.M
	ix = bN
	iy = ir
	iz = iq
	goto aO
c4:
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gD + 1
dm:
	cP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gE {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gE + 1
dn:
	lL = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = af
	ah = cP
	ai = lL
	goto c5
d:
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	Fn4405(m, aw)
	a = m.M
	Fn4405(m, av)
	a = m.M
	Fn4405(m, as)
	a = m.M
	Fn4405(m, au)
	a = m.M
	Fn4572(m, bO, b+132, b+128, b+124)
	a = m.M
	Fn4424(m, bO, b+144, b+140, b+136)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < io {
		goto a1
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	if ip != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4425(m, bO, mR, mS, mT)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4468(m, bO, mU, mV, mW)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	iq = ar
	ir = at
	goto dl
a2:
	in = 0
	ar = l
	as = in
	at = bn
	au = in
	av = k
	aw = bm
	goto d
f:
	ij = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		im = ij
		goto do
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	im = il
do:
	bU = c
	bV = d
	bW = im
	bX = f
	bY = e
	bZ = H
	b0 = aP
	goto bC
c8:
	Fn4425(m, aK, ah, ag, ai)
	a = m.M
	aS = bg
	aT = 452
	goto e
a3:
	lU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lV = m.G28
	if lU == lV {
		goto dp
	}
	aL = R
	aj = 0
	gP = gB
	gQ = -2147483646
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	lW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S != 0 {
		goto dr
	}
	be = aj
	bf = aL
	goto k
c6:
	bH = 0
	gK = m.Env.PyObject_Call(m, e, gF, bH)
	a = m.M
	if gK == bH {
		be = bH
		bf = bH
		goto k
	}
	R = gK
	goto a3
c7:
	gI = 0
	gJ = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, e, gF, gI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gJ != 0 {
		R = gJ
		goto a3
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto ds
	}
	lR = m.G1
	lS = m.G16
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetString(m, lT, lR+42561)
	a = m.M
ds:
	be = 0
	bf = gI
	goto k
dp:
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gL {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gL + 1
dt:
	gM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gM {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gM + 1
du:
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gN {
		goto a4
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gO
	if gO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	aL = cQ
	aj = cR
	gP = b + 96
	gQ = 3
	goto dq
dr:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gR {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gR + 1
dv:
	bd = m.Env.PyObject_Vectorcall(m, aL, gP, gQ, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	if aj == 0 {
		goto P
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gS {
		goto P
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gT
	if gT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	gU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gU {
		goto a5
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gV
	if gV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	gZ = 0
	if bd == gZ {
		be = gZ
		bf = gW
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g0 {
		goto a7
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g1
	if g1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a7:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g2
	if ah == g2 {
		goto Q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g3 {
		goto Q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g4
	if g4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	if ag == 0 {
		goto R
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g5 {
		goto R
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g6
	if g6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if ai == 0 {
		goto l
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g7 {
		goto l
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g8
	if g8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto l
db:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hd + 1
dw:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < he {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = he + 1
dx:
	mb = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	al = ak
	am = cU
	an = mb
	goto dc
dd:
	bJ = 0
	cW = m.Env.PyObject_Call(m, e, hf, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cW
	if cW == bJ {
		bL = bJ
		bM = bJ
		goto O
	}
	T = cW
	goto df
N:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hi
	hK = hi
	goto dj
de:
	mg = m.Env.PyErr_Occurred(m)
	a = m.M
	if mg != 0 {
		goto N
	}
	mh = m.G1
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	m.Env.PyErr_SetString(m, mj, mh+42561)
	a = m.M
	goto N
dg:
	mn = m.Env.PyObject_GetAttr(m, f, hj)
	a = m.M
	ao = mn
	goto dh
di:
	mo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mp = m.G28
	if mo == mp {
		goto dy
	}
	bj = T
	hp = -2147483646
	ap = 0
	hq = gB
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	mq = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U == 0 {
		bL = ao
		bM = ap
		goto O
	}
	hr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hr {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hr + 1
dA:
	bk = m.Env.PyObject_Vectorcall(m, bj, hq, hp, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	if ap == 0 {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hs {
		goto S
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ht
	if ht != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	hu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hu {
		goto a8
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hv
	if hv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	hw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hw {
		goto a9
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hx
	if hx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hz {
		goto ba
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hA
	if hA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ba:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	if bk == cY {
		bL = cY
		bM = hy
		goto O
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hB {
		goto bb
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hC
	if hC != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bb:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	if am == hD {
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hE {
		goto T
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hF
	if hF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	if al == 0 {
		goto U
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto U
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	bl = 0
	if an == bl {
		aP = bl
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hI {
		aP = bl
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hJ
	if hJ != 0 {
		aP = bl
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aP = bl
	goto f
dy:
	bK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hl {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hl + 1
dB:
	hm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hm {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hm + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		goto bc
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ho
	if ho != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	bj = bK
	hp = 3
	ap = cX
	hq = b + 96
	goto dz
dk:
	hL = m.G1
	Fn4423(m, hL+10974, 467, hL+2220)
	a = m.M
	Fn4424(m, bi, b+156, b+152, b+148)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hM {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hM + 1
dD:
	mx = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[76])))
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hN + 1
dE:
	hO = 0
	cZ = hO
	hP = hO
	hQ = 1
dF:
	l = *(*int32)(unsafe.Add(a, uint32(k+16+hP<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hR {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hR + 1
dG:
	hS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	my = m.G11
	if hS == my {
		goto bd
	}
	mz = m.G5
	if l == mz {
		goto bd
	}
	hT = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mA
	mB = m.G15
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, hT+21363, b)
	a = m.M
	hU = 0
	ar = cZ
	as = hU
	at = 469
	au = l
	av = k
	aw = hU
	goto d
dH:
	ib = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ib {
		goto be
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ic
	if ic != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	id = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < id {
		goto bf
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ie
	if ie != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bf:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ii
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, mQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ii
	Fn4425(m, bi, am, al, an)
	a = m.M
	aP = l
	goto f
dI:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bh:
	mM = m.Env.PyThreadState_Get(m)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4468(m, mM, mN, j, mO)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = l
	as = aq
	at = 473
	au = aq
	av = aq
	aw = aq
	goto d
bd:
	Fn4405(m, cZ)
	a = m.M
	bm = 0
	bn = 470
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[77])))
	aM = Fn4427(m, mF)
	a = m.M
	if aM == bm {
		goto a2
	}
	hV = m.Env.PyObject_HasAttrWithError(m, aM, l)
	a = m.M
	if hV == -1 {
		ar = l
		as = 0
		at = bn
		au = aM
		av = k
		aw = bm
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hW {
		goto bi
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hX
	if hX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	if hV == 0 {
		goto V
	}
	mG = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[77])))
	mH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hZ == 0 {
		goto dJ
	}
	mI = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, j, hY)
	a = m.M
	J = mI
dK:
	if J == 0 {
		goto a2
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[77])))
	aN = Fn4427(m, mL)
	a = m.M
	if aN != 0 {
		goto dL
	}
	ar = l
	as = 0
	at = bn
	au = J
	av = k
	aw = bm
	goto d
V:
	h8 = 1
	if hQ&h8 != 0 {
		cZ = l
		hP = h8
		hQ = 0
		goto dF
	}
	goto dI
dJ:
	mJ = m.Env.PyObject_GetAttr(m, j, hY)
	a = m.M
	J = mJ
	goto dK
dL:
	aO = Fn4614(m, aN, l)
	a = m.M
	if aO == 0 {
		ar = l
		as = aN
		at = bn
		au = J
		av = k
		aw = bm
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h0 {
		goto bj
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h1
	if h1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	h2 = 0
	h3 = Fn4567(m, J, aO)
	a = m.M
	if !(h2 <= h3) {
		ar = l
		as = h2
		at = bn
		au = J
		av = k
		aw = aO
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h4 {
		goto bk
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h5
	if h5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < h6 {
		goto bl
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = h7
	if h7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bl:
	if h3 != 0 {
		goto dH
	}
	goto V
	goto V
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, j7, b, dK, j8, j9, dL, dM, bv, dN, ka, dO, bw, dP, dQ, aL int32
	var kb, kc, kd, ke, ct, dR, dS, dT, kf, kg, kh, aM, dU, bx, dV, by int32
	var t, ki, cu, ao, aN, dW, kj, kk, dX, dY, i, j, cv, c, C, dZ int32
	var d0, kl, cw, km, aO, d1, d2, kn, ko, kp, d3, E, d4, kq, cx, kr int32
	var aP, d5, d6, ks, kt, ku, d7, ap, kv, kw, bz, cy, d8, d9, ea, eb int32
	var ec, ed, aQ, ee, kx, ky, u, bA, ef, eg, eh, ei, ej, ek, bB, cz int32
	var el, kz, kA, em, en, eo, bC, kB, ep, kC, cA, bD, bE, bF, eq, f int32
	var bG, aR, er, es, et, cB, eu, ev, ag, n, D, F, o, p, q, r int32
	var s, kD, kE, ew, kF, cC, ex, cD, ey, cE, ez, cF, eA, eB, kG, kH int32
	var kI, cG, eC, eD, bH, kJ, eE, eF, kK, kL, bI, eG, eH, eI, eJ, kM int32
	var cH, kN, aS, eK, eL, kO, kP, kQ, eM, cI, cJ, kR, kS, J, aT, kT int32
	var kU, aq, aU, eN, eO, cK, cL, eP, eQ, ah, aV, bJ, bK, kV, kW, aW int32
	var eR, eS, cM, bL, eT, eU, ac, eV, kX, eW, cN, kY, kZ, k0, eX, eY int32
	var k1, k2, ar, eZ, e0, e1, e2, e3, e4, as, e5, e6, e7, e8, e9, ai int32
	var k3, bM, aj, at, bN, fa, fb, fc, bO, fd, fe, ff, bP, fg, fh, fi int32
	var K, cO, k4, fj, fk, fl, cP, fm, aX, fn, cQ, fo, au, av, cR, k5 int32
	var aw, k6, cS, k7, fp, k8, cT, k9, la, lb, lc, ld, le, lf, lg, aY int32
	var lh, fq, fr, li, lj, lk, fs, ll, ft, L, lm, fu, ln, lo, fv, fw int32
	var fx, bQ, fy, fz, fA, fB, fC, fD, ax, bR, bS, lp, lq, bT, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, ay, az, cU, e, aZ, fN, fO, fP, lr int32
	var ls, fQ, fR, cV, fS, lt, cW, cX, fT, lu, cY, cZ, fU, lv, c0, c1 int32
	var fV, lw, fW, c2, fX, fY, a0, lx, ly, lz, lA, c3, fZ, f0, f1, lB int32
	var lC, lD, bU, f2, bV, f3, c4, f4, c5, f5, c6, f6, k, f7, lE, lF int32
	var aA, a1, f8, lG, ad, lH, f9, lI, ga, lJ, gb, lK, lL, gc, gd, v int32
	var w, ge, gf, gg, gh, ak, gi, gj, gk, aB, gl, gm, gn, al, gp, gq int32
	var lM, gr, lN, gs, gt, N, lO, c7, am, lP, gu, c8, gv, c9, gw, lQ int32
	var gx, gy, gz, lR, da, lS, a2, gA, gB, lT, lU, lV, lW, db, lX, ae int32
	var lY, lZ, bW, bX, gC, gD, gE, gF, gG, gH, gI, gJ, d, bY, gK, gL int32
	var dc, gM, gN, l4, l5, gO, l6, gP, l7, gQ, l8, dd, l9, a3, de, gR int32
	var gS, ma, mb, mc, bZ, md, a4, b0, gT, gU, me, mf, a5, gV, gW, gX int32
	var gY, gZ, g0, g1, mg, mh, a6, g2, g3, g4, g5, g6, mi, mj, a7, g7 int32
	var g8, g9, ha, mk, aC, ml, df, mm, hb, mn, dg, mo, mp, mq, mr, ms int32
	var mt, mu, mv, a8, mw, hc, hd, mx, my, mz, he, mA, hf, G, hg, hh int32
	var hi, hj, hk, hl, b1, mB, b2, b3, hm, hn, ho, hp, hq, hr, dh, a9 int32
	var ba, b4, hs, ht, l, b5, af, di, hu, aD, hv, aE, hw, O, g, hx int32
	var mC, dj, mD, bb, hy, hz, mE, mF, mG, hA, h, mH, mI, mJ, mK, hB int32
	var mL, hC, dk, hD, dl, dm, hE, hF, dn, hG, mM, bc, hH, do, dp, hI int32
	var mN, hJ, dq, aF, mO, mP, mQ, b6, dr, hK, ds, hL, mR, hM, dt, hN int32
	var mS, hO, bd, du, mT, b7, hP, hQ, mU, mV, b8, hR, hS, hT, hU, hV int32
	var hW, dv, hX, x, hY, hZ, h0, mW, aG, mX, dw, mY, h1, mZ, dx, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, be, m8, h2, h3, m9, na, nb, h4, nc int32
	var h5, P, h6, h7, h8, b9, h9, nd, ne, nf, ia, ib, ng, nh, ca, ic int32
	var id, ie, ig, ih, ii, cb, ij, ik, il, cc, im, in, io, cd, ip, iq int32
	var ir, ce, ni, is, cf, cg, it, iu, iv, iw, ix, iy, ch, bf, iz, Q int32
	var dy, nj, iA, iB, dz, iC, bg, iD, dA, iE, iF, bh, bi, iG, iH, iI int32
	var ci, iJ, iK, iL, iM, iN, iO, aH, cj, ck, nk, nl, cl, iP, iQ, iR int32
	var iS, iT, iU, dB, cm, iV, cn, nm, co, cp, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bj, aI, bk, i4, i5, i6, nn, no, np, nq, nr, dC, dD, dE int32
	var dF, i7, i8, i9, ja, jb, jc, jd, je, jf, dG, dH, dI, jg, jh, ji int32
	var jj, jk, jl, an, jm, jn, jo, jp, ns, jq, jr, nt, nu, nv, aJ, aK int32
	var dJ, js, jt, ju, jv, jw, H, R, S, T, U, V, y, z, A, B int32
	var W, X, Y, Z, aa, ab, cq, jx, jy, jz, jA, jB, jC, jD, jE, cr int32
	var jF, jG, cs, jH, jI, jJ, jK, jL, bl, bm, bn, bo, jM, bp, bq, br int32
	var bs, bt, bu, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6 int32
	_, _, _, _, _, _, _, _, _ = ke, kh, lq, lA, lD, mV, nl, nr, nv
	I = 0
	j7 = m.G0
	b = j7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = m.G29
	if dK == j8 {
		goto bM
	}
	j9 = m.G12
	if dK != j9 {
		goto bN
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dL != 2 {
		aL = dL
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dN {
		dO = dM
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dN + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = ka
bO:
	bw = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dP {
		i = bv
		j = bw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dP + 1
	i = bv
	j = bw
b:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	c = m.Env.PyList_New(m, cv)
	a = m.M
	if c != 0 {
		goto bP
	}
	C = 0
	R = C
	S = C
	T = i
	U = j
	V = 858
	y = cv
	z = C
	A = C
	B = C
	W = C
	X = C
	Y = C
	Z = C
	aa = C
	ab = C
a:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cq == 0 {
		goto t
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jx {
		goto t
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jy
	if jy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto u
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jB {
		goto v
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jC
	if jC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto w
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cr == 0 {
		goto x
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jF {
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jG
	if jG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == 0 {
		goto y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jH {
		goto y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jI
	if jI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jJ {
		goto z
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jK
	if jK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	jL = m.G1
	Fn4841(m, jL+38703, V, jL+890)
	a = m.M
	bl = R
	bm = S
	bn = T
	bo = U
	jM = 0
	bp = W
	bq = X
	br = Y
	bs = Z
	bt = aa
	bu = ab
bQ:
	if bn == 0 {
		goto A
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jN {
		goto A
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jO
	if jO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bo == 0 {
		goto B
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jP {
		goto B
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jQ
	if jQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
B:
	if bp == 0 {
		goto C
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jR {
		goto C
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jS
	if jS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
C:
	if bm == 0 {
		goto D
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jT {
		goto D
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU
	if jU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jV {
		goto E
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jW
	if jW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jX {
		goto F
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jY
	if jY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bs == 0 {
		goto G
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jZ {
		goto G
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j0
	if j0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if br == 0 {
		goto H
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < j1 {
		goto H
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = j2
	if j2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bq == 0 {
		goto I
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < j3 {
		goto I
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = j4
	if j4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
I:
	if bl == 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j5 {
		goto J
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j6
	if j6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	m.G0 = b + 160
	return jM
aM:
	H = 0
	R = H
	S = H
	T = H
	U = H
	V = js
	y = jt
	z = ju
	A = jv
	B = jw
	W = H
	X = H
	Y = H
	Z = H
	aa = H
	ab = H
	goto a
c:
	dJ = 0
	js = aJ
	jt = aK
	ju = dJ
	jv = dJ
	jw = dJ
	goto aM
aN:
	jn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jn {
		goto aO
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jo
	if jo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	jp = 0
	ns = Fn4944(m)
	a = m.M
	if ns != 0 {
		aJ = by
		aK = jp
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jm
	jq = m.G1
	if ao != 0 {
		goto bR
	}
	jr = 21592
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq + jr
	nt = m.G35
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, jq+44210, b+80)
	a = m.M
	aJ = by
	aK = jp
	goto c
bN:
	by = 857
	t = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if t != 0 {
		goto bT
	}
	aJ = by
	aK = 0
	goto c
bU:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU + 1
bV:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dV {
		i = aM
		j = bx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
	i = aM
	j = bx
	goto b
aL:
	if aL < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kb = m.G1
	kc = m.G35
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, kb+102482, b+48)
	a = m.M
	aJ = 857
	aK = 0
	goto c
bM:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dQ == 2 {
		goto bU
	}
	aL = dQ
	goto aL
bW:
	ct = 0
	dR = 857
	if aL < ct {
		aJ = dR
		aK = ct
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dS = m.G1
	if aL == 1 {
		goto bX
	}
	dT = 21592
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	kf = m.G35
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dS+44210, b+64)
	a = m.M
	aJ = dR
	aK = ct
	goto c
bX:
	dT = 102944
	goto bY
bT:
	ki = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	ao = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	if ao == 0 {
		jm = 0
		goto aN
	}
	aN = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aN == 0 {
		jm = 1
		goto aN
	}
	dW = 0
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kk = Fn4943(m, kj, 2)
	a = m.M
	if !(dW <= kk) {
		js = by
		jt = aN
		ju = t
		jv = dW
		jw = 0
		goto aM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		i = ao
		j = aN
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		i = ao
		j = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = ao
	j = aN
	goto b
bP:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	d0 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[78])))
	cw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[79])))
	km = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cw, km)
	a = m.M
	if aO == dZ {
		goto bZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		E = aO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	E = aO
aP:
	d4 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[78])))
	cx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[80])))
	kr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kq, cx, kr)
	a = m.M
	if aP == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		ap = aP
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d5 + 1
	ap = aP
aQ:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G28
	if kv == kw {
		goto b1
	}
	ec = 0
	ed = b + 96 | 4
	aQ = E
	ee = -2147483644
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ky
	u = Fn4847(m, aQ, ed, ee)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		goto aS
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ek
	if ek != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	bB = 859
	cz = 0
	if u != 0 {
		goto b3
	}
	dG = bB
	dH = 0
	dI = cz
aT:
	jg = 0
	jh = dG
	ji = dH
	jj = jg
	jk = dI
	jl = jg
b4:
	an = 0
	R = an
	S = an
	T = i
	U = j
	V = jh
	y = ji
	z = jj
	A = jk
	B = jl
	W = c
	X = an
	Y = an
	Z = an
	aa = an
	ab = an
	goto a
aU:
	jf = 0
	dG = 859
	dH = jf
	dI = jf
	goto aT
bZ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto b5
	}
	kn = m.G17
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, d2, ko)
	a = m.M
	if kp == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	d3 = Fn4865(m, cw)
	a = m.M
	if d3 == 0 {
		goto aU
	}
	E = d3
	goto aP
aV:
	jh = jb
	ji = jc
	jj = jd
	jk = je
	jl = 0
	goto b4
aW:
	ja = 0
	jb = 859
	jc = ja
	jd = E
	je = ja
	goto aV
b0:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b6
	}
	ks = m.G17
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, d6, kt)
	a = m.M
	if ku == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	d7 = Fn4865(m, cx)
	a = m.M
	if d7 == 0 {
		goto aW
	}
	ap = d7
	goto aQ
b1:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d8 + 1
b7:
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d9 + 1
b8:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	ec = bz
	ed = b + 96
	aQ = cy
	ee = 5
	goto b2
b3:
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kz = m.G12
	if el == kz {
		goto b9
	}
	kA = m.G29
	if el != kA {
		goto ca
	}
b9:
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	if em <= 1073741823 {
		goto cb
	}
	f = u
	bG = 0
	aR = 0
L:
	er = m.G5
	es = m.G24
	et = m.G23
	cB = base.B2i32(l3 == et)
	eu = cB | (base.B2i32(l3 == es) | base.B2i32(l3 == er))
	ev = base.B2i32(l2 == et)
	ag = 0
	n = ag
	D = ag
	F = bG
	o = ag
	p = ag
	q = ag
	r = ag
	s = ag
n:
	if aR != 0 {
		goto cc
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kE = m.G12
	ew = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kD != kE {
		goto cd
	}
	if ew <= F {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(kF+F<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ex < 1073741824 {
		cE = cC
		ez = ex
		goto aY
	}
	cF = cC
aZ:
	e = cF
	aZ = F + 1
ce:
	if D == 0 {
		goto M
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lr = m.G29
	if fP == lr {
		goto cf
	}
	ls = m.G12
	if fP != ls {
		goto cg
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fQ != 5 {
		a0 = fQ
		goto a0
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fS {
		cW = fR
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fS + 1
	lt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = lt
ch:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fT {
		cY = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fT + 1
	lu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = lu
ci:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fU {
		c0 = cY
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fU + 1
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c0 = lv
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fV {
		fW = c0
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fV + 1
	lw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fW = lw
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(fW)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fX {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fX + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	v = cV
	w = cX
e:
	if s == 0 {
		goto N
	}
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto N
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if q == 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gj
	if gj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gk
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == gk {
		goto Q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gl {
		goto Q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gm
	if gm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gn
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if o == gn {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lM = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < gr {
		goto cm
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = gr + 1
cm:
	if n == 0 {
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(N)+92))
	c7 = lO
cn:
	am = *(*int32)(unsafe.Add(a, uint32(c7)))
	if am == 0 {
		goto co
	}
	lP = m.G5
	if am != lP {
		goto cp
	}
co:
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gu != 0 {
		c7 = gu
		goto cn
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	gx = c8
cq:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
	gz = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[78])))
	da = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[82])))
	lS = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, da, lS)
	a = m.M
	if a2 == gy {
		goto cr
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gA {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	ae = a2
ct:
	lY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lZ = m.G28
	if lY == lZ {
		goto cu
	}
	gG = ae
	gH = 0
	gI = -2147483645
	gJ = b + 96 | 4
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	d = Fn4847(m, gG, gJ, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bY == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a1:
	l4 = m.G5
	if d == 0 {
		dh = l4
		goto U
	}
	l5 = m.G5
	gO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gO {
		goto a2
	}
	l6 = m.G5
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = gP
	if gP != 0 {
		goto a2
	}
	l7 = m.G5
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
a2:
	gQ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[78])))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[83])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dd, l9)
	a = m.M
	if a3 == 0 {
		goto cw
	}
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		a4 = a3
		b0 = de
		goto a3
	}
	gR = de + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	a4 = a3
	b0 = gR
a3:
	if 1073741823 < b0 {
		goto a4
	}
	gT = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if l1 == a4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gU {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gU + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a5 = m.Env.PyObject_VectorcallMethod(m, mf, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a5 != 0 {
		goto cy
	}
	a9 = d
	ba = 865
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b4 == 0 {
		goto V
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hs {
		goto V
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ht
	if ht != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
V:
	l = a9
	b5 = ba
a7:
	af = *(*int32)(unsafe.Add(a, uint32(N)+88))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if af != 0 {
		goto cz
	}
	hu = 0
	O = hu
	g = hu
W:
	hx = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[78])))
	dj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[85])))
	mD = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dj, mD)
	a = m.M
	if bb == 0 {
		goto cA
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hy {
		h = bb
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hy + 1
	h = bb
a8:
	if g == h {
		b7 = 1
		goto X
	}
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto Y
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mJ&64 == 0 {
		goto Y
	}
	mK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < hB {
		goto a9
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if mL&64 == 0 {
		goto a9
	}
	hC = 1
	if g == h {
		bc = hC
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dk == 0 {
		goto cB
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if 1 <= hD {
		goto cC
	}
	hH = 0
cD:
	b7 = hH
X:
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if af == 0 {
		goto bb
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if mU == O {
		goto bb
	}
	mV = m.Env.PyException_SetTraceback(m, af, O)
	a = m.M
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if b8 == 0 {
		goto Z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hR {
		goto Z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hS
	if hS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Z:
	if g == 0 {
		goto aa
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto aa
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	hV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hV {
		goto ab
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hW
	if hW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dv
	if b7 != 0 {
		goto cE
	}
	cm = b5
ac:
	iV = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(iV)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(iV))) = nm
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cn == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ad:
	if cp == 0 {
		goto ae
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iY {
		goto ae
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iZ
	if iZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ae:
	i0 = 0
	if co == i0 {
		goto af
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i1 {
		goto af
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i2
	if i2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
af:
	i3 = 0
	R = l
	S = e
	T = i
	U = j
	V = cm
	y = i0
	z = f
	A = i3
	B = i3
	W = c
	X = al
	Y = aB
	Z = ak
	aa = w
	ab = v
	goto a
bc:
	if 1073741823 < cA {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	eq = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = bD
	bG = bE
	aR = bF
	goto L
ca:
	bC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bC == 0 {
		dG = bB
		dH = u
		dI = cz
		goto aT
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if ep == 0 {
		jb = bB
		jc = u
		jd = bC
		je = cz
		goto aV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = kC
	bD = bC
	bE = -1
	bF = ep
	goto bc
cb:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = en
	eo = 0
	cA = en
	bD = u
	bE = eo
	bF = eo
	goto bc
bd:
	R = n
	S = e
	T = i
	U = j
	V = i7
	y = i8
	z = f
	A = i9
	B = 0
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
ag:
	i7 = dE
	i8 = dF
	i9 = 0
	goto bd
ah:
	R = n
	S = e
	T = i
	U = j
	V = 860
	y = a1
	z = f
	A = dD
	B = dC
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
g:
	i4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i4 {
		goto be
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i5
	if i5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	i6 = 0
	nn = Fn4944(m)
	a = m.M
	if nn != 0 {
		dC = i6
		dD = aI
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	no = m.G1
	np = m.G35
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, no+44210, b+32)
	a = m.M
	dC = i6
	dD = aI
	goto ah
cF:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(iz)))
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(iz))) = dy
	if Q == dy {
		goto cG
	}
	nj = m.G5
	if Q != nj {
		goto cH
	}
cG:
	if Q == 0 {
		goto ai
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto ai
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	iE = 0
	iF = dy
	bh = iE
	bi = iE
cI:
	Fn4842(m, bf, b+132, b+128, b+124)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto bf
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iF
	if ci == 0 {
		goto aj
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		goto aj
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iK
	if iK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aj:
	if bi == 0 {
		goto ak
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iL {
		goto ak
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iM
	if iM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ak:
	if bh == 0 {
		goto al
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iN {
		goto al
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iO
	if iO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ck == 0 {
		goto bg
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if nk == aH {
		goto bg
	}
	nl = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = ck
	if cl == 0 {
		goto am
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iP {
		goto am
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iQ
	if iQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
am:
	if cj == 0 {
		goto an
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iR {
		goto an
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iS
	if iS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
an:
	if aH == 0 {
		goto ao
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto ao
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	cm = ch
	goto ac
o:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto bh
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	bH = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch kJ + 1 {
	case 0:
		R = n
		S = D
		T = i
		U = j
		V = 880
		y = bH
		z = bH
		A = bH
		B = bH
		W = c
		X = o
		Y = p
		Z = q
		aa = r
		ab = s
		goto a
	case 1:
		goto cJ
	default:
	}
	if eu != 0 {
		eF = cB
		goto bi
	}
	eE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= eE {
		eF = eE
		goto bi
	}
	ai = 882
d:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bM = ai
	aj = k3
ap:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	if aj == bN {
		goto aq
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fc
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO == fc {
		goto ar
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fd {
		goto ar
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fe
	if fe != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ar:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ff
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == ff {
		goto as
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto as
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
as:
	fi = *(*int32)(unsafe.Add(a, uint32(at)+92))
	K = *(*int32)(unsafe.Add(a, uint32(fi)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(fi))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	if K == cO {
		goto cK
	}
	k4 = m.G5
	if K != k4 {
		goto cL
	}
cK:
	fj = 0
	if K == fj {
		goto at
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto at
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	fo = 0
	au = fo
	av = fo
	cR = fj
cM:
	Fn4842(m, at, b+136, b+140, b+144)
	a = m.M
	k5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[86])))
	if aw == 0 {
		goto bj
	}
	k6 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[87])))
	if cS == 4 {
		goto cN
	}
	switch cS + -128 {
	case 0:
		goto cO
	case 1:
		goto bj
	case 2:
		goto cP
	default:
	}
	switch cS + -1 {
	case 0:
		goto cQ
	default:
	case 2:
		goto cR
	}
bj:
	lg = m.G0
	aY = lg - 16
	m.G0 = aY
	lh = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[88])))
	if fq != 0 {
		fs = fq
		goto cS
	}
	fr = 0
	li = Fn5013(m)
	a = m.M
	if li < fr {
		ft = fr
		goto cT
	}
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[88])))
	fs = lk
cS:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	ll = Fn4847(m, fs, aY+12, -2147483647)
	a = m.M
	ft = ll
cT:
	m.G0 = aY + 16
	L = ft
h:
	if L != 0 {
		goto cU
	}
	Fn4843(m, at, av, cR, au)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4827(m, lm)
	a = m.M
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fu
	ln = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4827(m, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fu
	lo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4827(m, lo)
	a = m.M
	fL = 887
cV:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fM
	ay = fL
	az = fM
i:
	cU = 0
	R = n
	S = D
	T = i
	U = j
	V = ay
	y = az
	z = cU
	A = cU
	B = cU
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
cc:
	eA = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if eA != 0 {
		e = eA
		aZ = F
		goto ce
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto o
	}
	kG = m.G30
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn4917(m, eB, kH)
	a = m.M
	if kI != 0 {
		goto cW
	}
	cG = 0
	R = n
	S = D
	T = i
	U = j
	V = bB
	y = cG
	z = f
	A = cG
	B = cG
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cE))) = ez + 1
	cF = cE
	goto aZ
cd:
	if ew <= F {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ey {
		cF = cD
		goto aZ
	}
	cE = cD
	ez = ey
	goto aY
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bk:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	ai = e8
	goto d
au:
	Fn4940(m, as, 0)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if e5 <= 1073741823 {
		goto cX
	}
	ai = 883
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eV = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kX
	eW = b + 100
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[90])))
	if cN != kY {
		goto cY
	}
	eX = 24
cZ:
	eY = *(*int32)(unsafe.Add(a, uint32(ac+eX)))
	if eY == 0 {
		goto bm
	}
	k1 = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, eW, -2147483646, 0)
	a = m.M
	ar = k1
c0:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e0 {
		goto bn
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e1
	if e1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto c1
	}
	bM = 884
	aj = eZ
	goto ap
cJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[85])))
	J = Fn4844(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	aT = 889
	if J == cJ {
		ay = aT
		az = cJ
		goto i
	}
	kT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kU = m.G28
	if kT == kU {
		goto c2
	}
	ah = J
	aV = 0
	bJ = b + 100
	bK = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aW = Fn4847(m, ah, bJ, bK)
	a = m.M
	Fn4827(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto bo
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cM
	if aW == cM {
		ay = aT
		az = cM
		goto i
	}
	bL = 0
	Fn4940(m, aW, bL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		ay = aT
		az = bL
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		ay = aT
		az = bL
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = aT
	az = bL
	goto i
bi:
	if eF != 0 {
		goto c3
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kK == 0 {
		goto c4
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(kL)))
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		as = bI
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
	as = bI
	goto au
c3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[78])))
	cH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[92])))
	kN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cH, kN)
	a = m.M
	if aS == eI {
		goto c5
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	ac = aS
	goto bl
c4:
	eH = Fn5011(m, c)
	a = m.M
	if eH != 0 {
		as = eH
		goto au
	}
	ai = 883
	goto d
c5:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bp
	}
	kO = m.G17
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, eL, kP)
	a = m.M
	if kQ != 0 {
		goto c7
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	bM = 884
	aj = eM
	goto ap
bp:
	cI = Fn4865(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	if cI != 0 {
		ac = cI
		goto bl
	}
	bM = 884
	aj = 0
	goto ap
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
c2:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN + 1
c8:
	eO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eO {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eO + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	cK = 2
	cL = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ah = aq
	aV = aU
	bJ = cL
	bK = cK
	goto av
bm:
	k2 = m.Env.PyObject_VectorcallDict(m, ac, eW, int32(-2147483646), int32(0))
	a = m.M
	ar = k2
	goto c0
cY:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+85)))
	if kZ&8 == 0 {
		goto bm
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	eX = k0
	goto cZ
c1:
	Fn4940(m, ar, 0)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(e2 <= 1073741823) {
		ai = 884
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3
	e4 = 884
	if e3 != 0 {
		ai = e4
		goto d
	}
	e8 = e4
	e9 = ar
	goto bk
cX:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e6
	e7 = 883
	if e6 != 0 {
		ai = e7
		goto d
	}
	e8 = e7
	e9 = as
	goto bk
cL:
	cP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fm + 1
da:
	aX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aX != 0 {
		goto db
	}
	cQ = 0
bq:
	au = cQ
	av = cP
	cR = K
	goto cM
db:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		cQ = aX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fn + 1
	cQ = aX
	goto bq
cQ:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[93])))
	lf = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, le)
	a = m.M
	L = lf
	goto h
cR:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[93])))
	lc = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, lb, 0)
	a = m.M
	L = lc
	goto h
cP:
	cT = 0
	k9 = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cT, cT, cT)
	a = m.M
	L = k9
	goto h
cO:
	fp = 0
	k8 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, fp)
	a = m.M
	L = k8
	goto h
cN:
	k7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	L = k7
	goto h
cU:
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto br
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	fx = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cR
	if bQ == 0 {
		goto aw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aw:
	if av == 0 {
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		goto ax
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if au == 0 {
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		goto bs
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if lp == ax {
		goto bs
	}
	lq = m.Env.PyException_SetTraceback(m, bS, ax)
	a = m.M
bs:
	bT = *(*int32)(unsafe.Add(a, uint32(at)+88))
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = bS
	if bT == 0 {
		goto az
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fE {
		goto az
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fF
	if fF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
az:
	if bR == 0 {
		goto aA
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aA:
	if ax == 0 {
		goto aB
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fK
	fL = bM
	goto cV
cg:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto dc
	}
	f7 = 0
	i7 = 860
	i8 = f7
	i9 = f7
	goto bd
dd:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f2 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f2 + 1
de:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3 + 1
df:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f4 + 1
dg:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f5 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f5 + 1
dh:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	f6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f6 {
		v = bU
		w = bV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f6 + 1
	v = bU
	w = bV
	goto e
a0:
	if a0 < 6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	lx = m.G1
	ly = m.G35
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, lx+102482, b)
	a = m.M
	dE = 860
	dF = 0
	goto ag
cf:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fY == 5 {
		goto dd
	}
	a0 = fY
	goto a0
di:
	c3 = 0
	fZ = 860
	if a0 < c3 {
		dE = fZ
		dF = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	f0 = m.G1
	if a0 == 1 {
		goto dj
	}
	f1 = 21592
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0 + f1
	lB = m.G35
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, f0+44210, b+16)
	a = m.M
	dE = fZ
	dF = c3
	goto ag
dj:
	f1 = 102944
	goto dk
dc:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(lF)+112))
	a1 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a1 == 0 {
		f8 = 0
		bj = lE + 21592
		aI = f8
		bk = f8
		goto g
	}
	lG = m.G1
	ad = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ad == 0 {
		bj = lG + 102944
		aI = 0
		bk = 1
		goto g
	}
	lH = m.G1
	f9 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if f9 == 0 {
		bj = lH + 21592
		aI = ad
		bk = 2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f9
	lI = m.G1
	ga = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ga == 0 {
		bj = lI + 21592
		aI = ad
		bk = 3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ga
	lJ = m.G1
	gb = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if gb == 0 {
		bj = lJ + 21592
		aI = ad
		bk = 4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	lK = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	lL = Fn4943(m, lK, 5)
	a = m.M
	if lL < 0 {
		dC = k
		dD = ad
		goto ah
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		v = a1
		w = ad
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		v = a1
		w = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = a1
	w = ad
	goto e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	gv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gv {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gv + 1
dl:
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gw + 1
dm:
	lQ = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	gx = lQ
	goto cq
U:
	a9 = dh
	ba = 863
	goto p
cr:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto dn
	}
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.G5
	lW = m.Env.PyErr_GivenExceptionMatches(m, gB, lU)
	a = m.M
	if lW == 0 {
		dh = lV
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	db = Fn4865(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	lX = m.G5
	if db == 0 {
		dh = lX
		goto U
	}
	ae = db
	goto ct
cu:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
do:
	gD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gD + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto bt
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	gG = bX
	gH = bW
	gI = 4
	gJ = b + 96
	goto cv
bu:
	l = d
	b5 = 864
	goto a7
cw:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto bv
	}
	ma = m.G17
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, gS, mb)
	a = m.M
	if mc != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bu
bv:
	bZ = Fn4865(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bZ
	if bZ == 0 {
		goto bu
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)))
	a4 = bZ
	b0 = md
	goto a3
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
a5:
	if ev|(base.B2i32(l2 == es)|base.B2i32(l2 == er)) != 0 {
		g0 = ev
		goto bw
	}
	gZ = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto bw
	}
	a9 = d
	ba = 866
	goto p
cy:
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto bx
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gY
	if gY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto a5
bw:
	if g0 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a6 = m.Env.PyObject_VectorcallMethod(m, mh, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto by
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a6 != 0 {
		goto ds
	}
	a9 = d
	ba = 867
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g6 + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a7 = m.Env.PyObject_VectorcallMethod(m, mj, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto bz
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g8
	if g8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a7 != 0 {
		goto du
	}
	a9 = d
	ba = 868
	goto p
ds:
	g4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto q
du:
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto bA
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bA:
	mk = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[86])))
	if aC == 0 {
		goto bB
	}
	ml = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[87])))
	if df == 4 {
		goto dv
	}
	switch df + -128 {
	case 0:
		goto dw
	case 1:
		goto bB
	case 2:
		goto dx
	default:
	}
	switch df + -1 {
	case 0:
		goto dy
	default:
	case 2:
		goto dz
	}
bB:
	mv = m.G0
	a8 = mv - 16
	m.G0 = a8
	mw = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[88])))
	if hc != 0 {
		he = hc
		goto dA
	}
	hd = 0
	mx = Fn5013(m)
	a = m.M
	if mx < hd {
		hf = hd
		goto dB
	}
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[88])))
	he = mz
dA:
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	mA = Fn4847(m, he, a8+12, -2147483647)
	a = m.M
	hf = mA
dB:
	m.G0 = a8 + 16
	G = hf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G != 0 {
		goto dC
	}
	l = d
	b5 = 870
	goto a7
dy:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[93])))
	mu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, mt)
	a = m.M
	G = mu
	goto j
dz:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[93])))
	mr = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, mq, 0)
	a = m.M
	G = mr
	goto j
dx:
	dg = 0
	mo = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dg, dg, dg)
	a = m.M
	G = mo
	goto j
dw:
	hb = 0
	mn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, hb, hb)
	a = m.M
	G = mn
	goto j
dv:
	mm = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	G = mm
	goto j
dC:
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hi {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hi + 1
dD:
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto bD
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bD:
	hl = *(*int32)(unsafe.Add(a, uint32(N)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(hl)))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(hl))) = mB
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b1 == 0 {
		goto aC
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aC:
	if b3 == 0 {
		goto aD
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ho {
		goto aD
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hp
	if hp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aD:
	if b2 == 0 {
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	bl = d
	bm = e
	bn = i
	bo = j
	jM = d
	bp = c
	bq = al
	br = aB
	bs = ak
	bt = w
	bu = v
	goto bQ
cz:
	aD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hv + 1
dE:
	aE = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	if aE == 0 {
		O = 0
		g = aD
		goto W
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hw {
		O = aE
		g = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hw + 1
	O = aE
	g = aD
	goto W
cA:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto bE
	}
	mE = m.G17
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, hz, mF)
	a = m.M
	if mG != 0 {
		goto dF
	}
	cm = 873
	goto ac
bE:
	hA = Fn4865(m, dj)
	a = m.M
	if hA != 0 {
		h = hA
		goto a8
	}
	cm = 873
	goto ac
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
Y:
	mT = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	b7 = mT
	goto X
a9:
	if hB&67108864 == 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= do {
		goto dG
	}
	du = 0
bF:
	b7 = du
	goto X
f:
	hH = bc
	goto cD
cB:
	dn = g
dH:
	if dn == 0 {
		goto dI
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+128))
	if hG != h {
		dn = hG
		goto dH
	}
	bc = hC
	goto f
cC:
	dl = dk + 16
	dm = hD + -1
dJ:
	hE = *(*int32)(unsafe.Add(a, uint32(dl)))
	hF = base.B2i32(hE == h)
	if hE == h {
		bc = hF
		goto f
	}
	if dm != 0 {
		dl = dl + 4
		dm = dm + -1
		goto dJ
	}
	bc = hF
	goto f
dI:
	mM = m.G20
	bc = base.B2i32(h == mM)
	goto f
dG:
	dp = h + 16
	hI = do
dK:
	mN = *(*int32)(unsafe.Add(a, uint32(dp)))
	if g == mN {
		goto dL
	}
	hJ = hI + -1
	if hJ != 0 {
		dp = dp + 4
		hI = hJ
		goto dK
	}
	dq = 0
dM:
	aF = *(*int32)(unsafe.Add(a, uint32(h+16+dq<<2)))
	mO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+84))
	if -1 < mP {
		goto k
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if mQ&64 == 0 {
		goto k
	}
	b6 = 1
	if g == aF {
		bd = b6
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dr == 0 {
		goto dN
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if hK < 1 {
		goto k
	}
	ds = dr + 16
	hL = hK
dO:
	mR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if mR == aF {
		bd = b6
		goto l
	}
	hM = hL + -1
	if hM == 0 {
		goto k
	}
	ds = ds + 4
	hL = hM
	goto dO
dL:
	du = 1
	goto bF
l:
	du = bd
	goto bF
dP:
	bd = 0
	goto l
k:
	hO = dq + 1
	if hO != do {
		dq = hO
		goto dM
	}
	goto dP
dN:
	dt = g
dQ:
	if dt == 0 {
		goto dR
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dt)+128))
	if hN != aF {
		dt = hN
		goto dQ
	}
	bd = b6
	goto l
dR:
	mS = m.G20
	if aF == mS {
		bd = b6
		goto l
	}
	goto k
cE:
	hX = m.G1
	Fn4841(m, hX+38703, b5, hX+890)
	a = m.M
	Fn4842(m, N, b+152, b+156, b+148)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hY + 1
dS:
	if eu != 0 {
		h0 = cB
		goto bG
	}
	hZ = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= hZ {
		h0 = hZ
		goto bG
	}
	ch = 874
aF:
	goto cF
bG:
	if h0 != 0 {
		goto r
	}
	mW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[86])))
	if aG == 0 {
		goto bH
	}
	mX = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[87])))
	if dw == 4 {
		goto dT
	}
	switch dw + -128 {
	case 0:
		goto dU
	case 1:
		goto bH
	case 2:
		goto dV
	default:
	}
	switch dw + -1 {
	case 0:
		goto dW
	default:
	case 2:
		goto dX
	}
bH:
	m7 = m.G0
	be = m7 - 16
	m.G0 = be
	m8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[88])))
	if h2 != 0 {
		h4 = h2
		goto dY
	}
	h3 = 0
	m9 = Fn5013(m)
	a = m.M
	if m9 < h3 {
		h5 = h3
		goto dZ
	}
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[88])))
	h4 = nb
dY:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	nc = Fn4847(m, h4, be+12, -2147483647)
	a = m.M
	h5 = nc
dZ:
	m.G0 = be + 16
	P = h5
m:
	if P != 0 {
		goto d0
	}
	ch = 875
	goto aF
r:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h8 <= b9 {
		goto bI
	}
	if b9 <= h8>>1 {
		goto bI
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h9 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	nd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+b9<<2))) = x
d2:
	nf = m.G5
	if l == nf {
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ia + 1
d3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ib
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	ca = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483647), ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bJ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bJ:
	if ca != 0 {
		goto d4
	}
	ch = 878
	goto aF
dW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[93])))
	m6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, m5)
	a = m.M
	P = m6
	goto m
dX:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[93])))
	m3 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, m2, 0)
	a = m.M
	P = m3
	goto m
dV:
	dx = 0
	m0 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dx, dx, dx)
	a = m.M
	P = m0
	goto m
dU:
	h1 = 0
	mZ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, h1)
	a = m.M
	P = mZ
	goto m
dT:
	mY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	P = mY
	goto m
d0:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto r
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
bI:
	ne = m.Env.PyList_Append(m, c, x)
	a = m.M
	if ne != -1 {
		goto d2
	}
	ch = 876
	goto aF
s:
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		goto bK
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cb == 0 {
		goto aG
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = il
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == il {
		goto aH
	}
	im = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = io
	cd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cd == io {
		goto aI
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto aI
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iq
	if iq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	ir = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(ir)))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ni
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = is
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce == is {
		goto aJ
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		goto aJ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	if cg == 0 {
		goto aK
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto aK
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aK:
	if cf == 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ix {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iy
	if iy != 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	n = l
	D = e
	F = aZ
	o = al
	p = aB
	q = ak
	r = w
	s = v
	goto n
d4:
	ie = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto s
cH:
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iC + 1
d5:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bg != 0 {
		goto d6
	}
	dA = 0
bL:
	iF = Q
	bh = dA
	bi = dz
	goto cI
d6:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		dA = bg
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iD + 1
	dA = bg
	goto bL
bR:
	jr = 102944
	goto bS
}
func Fn5770(m *base.Module) int32 {
	a := m.M
	var cR, b, a5, c, at, cS, cT, cU, cV, cW, a6, H, cX, cY, cZ, c0 int32
	var c1, c2, c3, a7, aa, c4, c5, c6, c7, c8, c9, a8, ab, da, db, dc int32
	var dd, de, df, a9, au, dg, dh, di, dj, dk, ba, I, dl, dm, dn, do int32
	var dp, dq, dr, bb, d, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, bc, av, dN, dO, dP, dQ int32
	var dR, bd, aw, dS, dT, dU, dV, dW, be, ax, dX, dY, dZ, d0, d1, bf int32
	var ay, d2, d3, d4, d5, d6, bg, az, d7, d8, d9, ea, eb, bh, aA, ec int32
	var ed, ee, ef, eg, bi, aB, eh, ei, ej, ek, el, bj, aC, em, en, eo int32
	var ep, eq, bk, aD, er, es, et, eu, ev, bl, aE, ew, ex, ey, ez, eA int32
	var bm, aF, eB, eC, eD, eE, eF, bn, e, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, bo, j, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, bp, k, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bq int32
	var q, fe, ff, fg, fh, fi, fj, fk, fl, fm, br, r, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, bs, ac, fw, fx, fy, fz, fA, fB, bt, aG, fC int32
	var fD, fE, fF, fG, bu, ad, fH, fI, fJ, fK, fL, fM, bv, y, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, bw, z, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var bx, s, f3, f4, f5, f6, f7, f8, f9, ga, gb, by, ae, gc, gd, ge int32
	var gf, gg, gh, bz, af, gi, gj, gk, gl, gm, gn, bA, aH, gp, gq, gr int32
	var gs, gt, bB, aI, gu, gv, gw, gx, gy, bC, A, gz, gA, gB, gC, gD int32
	var gE, gF, gG, bD, aJ, gH, gI, gJ, gK, gL, bE, ag, gM, gN, gO, gP int32
	var gQ, gR, bF, aK, gS, gT, gU, gV, gW, bG, B, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, bH, ah, g5, bI, g6, g7, g8, g9, bJ, f, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, bK, J, hl, hm, hn, ho, hp, hq int32
	var bL, aL, hr, hs, ht, hu, hv, bM, aM, hw, hx, hy, hz, hA, bN, aN int32
	var hB, hC, hD, hE, hF, bO, aO, hG, hH, hI, hJ, hK, bP, ai, hL, hM int32
	var hN, hO, hP, hQ, bQ, aj, hR, hS, hT, hU, hV, hW, bR, aP, hX, hY int32
	var hZ, h0, h1, bS, aQ, h2, h3, h4, h5, h6, bT, ak, h7, h8, h9, ia int32
	var ib, ic, bU, K, id, ie, ig, ih, ii, ij, ik, bV, L, il, im, in int32
	var io, ip, iq, ir, bW, C, is, it, iu, iv, iw, ix, iy, iz, bX, t int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bY, u, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, bZ, v, iS, iT, iU, iV, iW, iX, iY, iZ, i0, b0 int32
	var aR, i1, i2, i3, i4, i5, b1, N, i6, i7, i8, i9, ja, jb, jc, b2 int32
	var g, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, b3, O, jo, jp int32
	var jq, jr, js, jt, ju, b4, h, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, b5, l, jG, jH, jI, jJ, b6, b7, jK, jL, jM, jN, b8, aS int32
	var jO, jP, jQ, jR, jS, b9, P, jT, jU, jV, jW, jX, jY, jZ, ca, w int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, cb, aT, j9, ka, kb, kc, kd int32
	var cc, al, ke, kf, kg, kh, ki, kj, cd, Q, kk, kl, km, kn, ko, kp int32
	var kq, ce, aU, kr, ks, kt, ku, kv, cf, R, kw, kx, ky, kz, kA, kB int32
	var kC, cg, n, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, ch, aV, kN int32
	var kO, kP, kQ, kR, ci, S, kS, kT, kU, kV, kW, kX, kY, cj, T, kZ int32
	var k0, k1, k2, k3, k4, k5, ck, U, k6, k7, k8, k9, la, lb, lc, cl int32
	var D, ld, le, lf, lg, lh, li, lj, cm, aW, lk, ll, lm, ln, lo, cn int32
	var E, lp, lq, lr, ls, lt, lu, lv, co, F, lw, lx, ly, lz, lA, lB int32
	var lC, cp, aX, lD, lE, lF, lG, lH, cq, aY, lI, lJ, lK, lL, lM, cr int32
	var am, lN, lO, lP, lQ, lR, lS, cs, V, lT, lU, lV, lW, lX, lY, lZ int32
	var ct, i, l0, l1, l2, l3, l4, l5, l6, l7, l8, cu, o, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, cv, an, mi, mj, mk, ml, mm, mn, cw, W int32
	var mo, mp, mq, mr, ms, mt, mu, cx, aZ, mv, mw, mx, my, mz, cy, p int32
	var mA, mB, mC, mD, mE, mF, mG, mH, cz, G, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, cA, x, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cB, ao, mZ int32
	var m0, m1, m2, m3, m4, cC, ap, m5, m6, m7, m8, m9, na, cD, X, nb int32
	var nc, nd, ne, nf, ng, nh, cE, Y, ni, nj, nk, nl, nm, nn, no, cF int32
	var aq, np, nq, nr, ns, nt, nu, cG, ar, nv, nw, nx, ny, nz, nA, cH int32
	var Z, nB, nC, nD, nE, nF, nG, nH, cI, as, nI, nJ, nK, nL, nM, nN int32
	var cJ, a0, nO, nP, nQ, nR, nS, cK, a1, nT, nU, nV, nW, nX, cL, cM int32
	var cN, a3, cO, a4, cP, cQ, a2 int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6 int64
	cR = m.G0
	b = cR - 496
	m.G0 = b
	a5 = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		a2 = a5
		goto b
	}
	at = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	cV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[100])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[101])))
	a6 = Fn5791(m, b+412, b+416, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	a7 = Fn5791(m, b+408, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109]))) = a7
	if a7 == 0 {
		goto a
	}
	aa = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[112])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[113])))
	a8 = Fn5791(m, b+404, b+416, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114]))) = a8
	if a8 == 0 {
		goto a
	}
	ab = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
	a9 = Fn5791(m, b+400, b+416, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119]))) = a9
	if a9 == 0 {
		goto a
	}
	au = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	ba = Fn5791(m, b+396, b+416, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122])))
	bb = Fn5791(m, b+392, b+416, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127]))) = bb
	if bb == 0 {
		goto a
	}
	d = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	bc = Fn5791(m, b+388, b+416, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = bc
	if bc == 0 {
		goto a
	}
	av = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[99])))
	dQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[130])))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[147])))
	bd = Fn5791(m, b+384, b+416, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148]))) = bd
	if bd == 0 {
		goto a
	}
	aw = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	dW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[150])))
	be = Fn5791(m, b+380, b+416, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151]))) = be
	if be == 0 {
		goto a
	}
	ax = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[99])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[137])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[150])))
	bf = Fn5791(m, b+376, b+416, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[153]))) = bf
	if bf == 0 {
		goto a
	}
	ay = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[133])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[155])))
	bg = Fn5791(m, b+372, b+416, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[156]))) = bg
	if bg == 0 {
		goto a
	}
	az = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	bh = Fn5791(m, b+368, b+416, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159]))) = bh
	if bh == 0 {
		goto a
	}
	aA = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[99])))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[161])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	bi = Fn5791(m, b+364, b+416, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[163]))) = bi
	if bi == 0 {
		goto a
	}
	aB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
	el = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
	bj = Fn5791(m, b+360, b+416, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[166]))) = bj
	if bj == 0 {
		goto a
	}
	aC = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[99])))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[168])))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[162])))
	bk = Fn5791(m, b+356, b+416, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[169]))) = bk
	if bk == 0 {
		goto a
	}
	aD = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[99])))
	eu = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[171])))
	ev = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[162])))
	bl = Fn5791(m, b+352, b+416, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[172]))) = bl
	if bl == 0 {
		goto a
	}
	aE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[139])))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[155])))
	bm = Fn5791(m, b+348, b+416, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[174]))) = bm
	if bm == 0 {
		goto a
	}
	aF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	eE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[176])))
	eF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[177])))
	bn = Fn5791(m, b+344, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[178]))) = bn
	if bn == 0 {
		goto a
	}
	e = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	bo = Fn5791(m, b+340, b+416, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	bp = Fn5791(m, b+336, b+416, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))) = bp
	if bp == 0 {
		goto a
	}
	k = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	bq = Fn5791(m, b+332, b+416, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = bq
	if bq == 0 {
		goto a
	}
	q = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	fl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	fm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	br = Fn5791(m, b+328, b+416, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	fu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	bs = Fn5791(m, b+324, b+416, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	fB = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[209])))
	bt = Fn5791(m, b+320, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[210]))) = bt
	if bt == 0 {
		goto a
	}
	aG = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[99])))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[212])))
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[213])))
	bu = Fn5791(m, b+316, b+416, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[214]))) = bu
	if bu == 0 {
		goto a
	}
	ad = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	fL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[216])))
	fM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	bv = Fn5791(m, b+312, b+416, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[218]))) = bv
	if bv == 0 {
		goto a
	}
	y = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	bw = Fn5791(m, b+308, b+416, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224]))) = bw
	if bw == 0 {
		goto a
	}
	z = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	bx = Fn5791(m, b+304, b+416, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227]))) = bx
	if bx == 0 {
		goto a
	}
	s = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	by = Fn5791(m, b+300, b+416, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232]))) = by
	if by == 0 {
		goto a
	}
	ae = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	gg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[142])))
	gh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[234])))
	bz = Fn5791(m, b+296, b+416, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[235]))) = bz
	if bz == 0 {
		goto a
	}
	af = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	gm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[216])))
	gn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[238])))
	bA = Fn5791(m, b+292, b+416, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[239]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[99])))
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[212])))
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[213])))
	bB = Fn5791(m, b+288, b+416, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[241]))) = bB
	if bB == 0 {
		goto a
	}
	aI = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[243])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
	bC = Fn5791(m, b+284, b+416, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[245]))) = bC
	if bC == 0 {
		goto a
	}
	A = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	gG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	bD = Fn5791(m, b+280, b+416, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[249]))) = bD
	if bD == 0 {
		goto a
	}
	aJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[251])))
	gL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[252])))
	bE = Fn5791(m, b+276, b+416, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[253]))) = bE
	if bE == 0 {
		goto a
	}
	ag = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	bF = Fn5791(m, b+272, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[258]))) = bF
	if bF == 0 {
		goto a
	}
	aK = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[260])))
	gW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[244])))
	bG = Fn5791(m, b+268, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[261]))) = bG
	if bG == 0 {
		goto a
	}
	B = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216])))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	bH = Fn5791(m, b+264, b+416, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = g5
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bI
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[212])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[267])))
	bJ = Fn5791(m, b+260, b+416, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[268]))) = bJ
	if bJ == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	bK = Fn5791(m, b+256, b+416, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))) = bK
	if bK == 0 {
		goto a
	}
	J = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hm
	nY = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nY
	hn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	hq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
	bL = Fn5791(m, b+252, b+416, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[280]))) = bL
	if bL == 0 {
		goto a
	}
	aL = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[201])))
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[282])))
	bM = Fn5791(m, b+248, b+416, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[283]))) = bM
	if bM == 0 {
		goto a
	}
	aM = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[99])))
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[285])))
	hA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[286])))
	bN = Fn5791(m, b+244, b+416, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[287]))) = bN
	if bN == 0 {
		goto a
	}
	aN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[99])))
	hE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[262])))
	hF = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[289])))
	bO = Fn5791(m, b+240, b+416, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[290]))) = bO
	if bO == 0 {
		goto a
	}
	aO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[292])))
	hK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[293])))
	bP = Fn5791(m, b+236, b+416, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[294]))) = bP
	if bP == 0 {
		goto a
	}
	ai = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	hP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[256])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[296])))
	bQ = Fn5791(m, b+232, b+416, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[297]))) = bQ
	if bQ == 0 {
		goto a
	}
	aj = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	hV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[299])))
	hW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[300])))
	bR = Fn5791(m, b+228, b+416, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[301]))) = bR
	if bR == 0 {
		goto a
	}
	aP = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[260])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[303])))
	bS = Fn5791(m, b+224, b+416, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[304]))) = bS
	if bS == 0 {
		goto a
	}
	aQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[99])))
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[251])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[252])))
	bT = Fn5791(m, b+220, b+416, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[306]))) = bT
	if bT == 0 {
		goto a
	}
	ak = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	ib = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[208])))
	ic = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	bU = Fn5791(m, b+216, b+416, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[309]))) = bU
	if bU == 0 {
		goto a
	}
	K = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	ij = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	ik = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[311])))
	bV = Fn5791(m, b+212, b+416, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[312]))) = bV
	if bV == 0 {
		goto a
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = il
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = im
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = in
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	iq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314])))
	ir = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[315])))
	bW = Fn5791(m, b+208, b+416, ip, iq, ir, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[316]))) = bW
	if bW == 0 {
		goto a
	}
	C = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = is
	it = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	iy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[318])))
	iz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	bX = Fn5791(m, b+204, b+416, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[320]))) = bX
	if bX == 0 {
		goto a
	}
	t = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	iH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	iI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	bY = Fn5791(m, b+200, b+416, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325]))) = bY
	if bY == 0 {
		goto a
	}
	u = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[327])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[328])))
	bZ = Fn5791(m, b+196, b+416, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329]))) = bZ
	if bZ == 0 {
		goto a
	}
	v = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[331])))
	i0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[332])))
	b0 = Fn5791(m, b+192, b+416, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[333]))) = b0
	if b0 == 0 {
		goto a
	}
	aR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[335])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[336])))
	b1 = Fn5791(m, b+188, b+416, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[337]))) = b1
	if b1 == 0 {
		goto a
	}
	N = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	jb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[339])))
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[340])))
	b2 = Fn5791(m, b+184, b+416, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[341]))) = b2
	if b2 == 0 {
		goto a
	}
	g = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	jl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	jn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jn
	b3 = Fn5791(m, b+180, b+416, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346]))) = b3
	if b3 == 0 {
		goto a
	}
	O = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	jt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[348])))
	ju = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[349])))
	b4 = Fn5791(m, b+176, b+416, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[350]))) = b4
	if b4 == 0 {
		goto a
	}
	h = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	jE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jF
	b5 = Fn5791(m, b+172, b+416, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jJ
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b7
	jK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	jL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	jM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	jN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jN
	b8 = Fn5791(m, b+168, b+416, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357]))) = b8
	if b8 == 0 {
		goto a
	}
	aS = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[99])))
	jR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[212])))
	jS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[359])))
	b9 = Fn5791(m, b+164, b+416, jQ, jR, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[360]))) = b9
	if b9 == 0 {
		goto a
	}
	P = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	jY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[216])))
	jZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[362])))
	ca = Fn5791(m, b+160, b+416, jX, jY, jZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[363]))) = ca
	if ca == 0 {
		goto a
	}
	w = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	j7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	cb = Fn5791(m, b+156, b+416, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369]))) = cb
	if cb == 0 {
		goto a
	}
	aT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[99])))
	kc = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[371])))
	kd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[372])))
	cc = Fn5791(m, b+152, b+416, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[373]))) = cc
	if cc == 0 {
		goto a
	}
	al = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	ki = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[376])))
	kj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[377])))
	cd = Fn5791(m, b+148, b+416, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[378]))) = cd
	if cd == 0 {
		goto a
	}
	Q = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	kp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[382])))
	kq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[383])))
	ce = Fn5791(m, b+144, b+416, ko, kp, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[384]))) = ce
	if ce == 0 {
		goto a
	}
	aU = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[99])))
	ku = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[216])))
	kv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[386])))
	cf = Fn5791(m, b+140, b+416, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[387]))) = cf
	if cf == 0 {
		goto a
	}
	R = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	kB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[142])))
	kC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[389])))
	cg = Fn5791(m, b+136, b+416, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[390]))) = cg
	if cg == 0 {
		goto a
	}
	n = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[393])))
	ch = Fn5791(m, b+132, b+416, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[394]))) = ch
	if ch == 0 {
		goto a
	}
	aV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[99])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[391])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[396])))
	ci = Fn5791(m, b+128, b+416, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[397]))) = ci
	if ci == 0 {
		goto a
	}
	S = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	kX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
	kY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[399])))
	cj = Fn5791(m, b+124, b+416, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[400]))) = cj
	if cj == 0 {
		goto a
	}
	T = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[285])))
	k5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[402])))
	ck = Fn5791(m, b+120, b+416, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[403]))) = ck
	if ck == 0 {
		goto a
	}
	U = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	lb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[262])))
	lc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[405])))
	cl = Fn5791(m, b+116, b+416, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[406]))) = cl
	if cl == 0 {
		goto a
	}
	D = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lf
	nZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nZ
	lg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	li = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[278])))
	lj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[409])))
	cm = Fn5791(m, b+112, b+416, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[410]))) = cm
	if cm == 0 {
		goto a
	}
	aW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	ln = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[412])))
	lo = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[413])))
	cn = Fn5791(m, b+108, b+416, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[414]))) = cn
	if cn == 0 {
		goto a
	}
	E = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lr
	n0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n0
	ls = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	lv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[417])))
	co = Fn5791(m, b+104, b+416, lt, lu, lv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[418]))) = co
	if co == 0 {
		goto a
	}
	F = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ly
	n1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n1
	lz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	lB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[299])))
	lC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[420])))
	cp = Fn5791(m, b+100, b+416, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[421]))) = cp
	if cp == 0 {
		goto a
	}
	aX = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[99])))
	lG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[260])))
	lH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[303])))
	cq = Fn5791(m, b+96, b+416, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[423]))) = cq
	if cq == 0 {
		goto a
	}
	aY = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	lL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[251])))
	lM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[252])))
	cr = Fn5791(m, b+92, b+416, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[425]))) = cr
	if cr == 0 {
		goto a
	}
	am = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	lR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[208])))
	lS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[427])))
	cs = Fn5791(m, b+88, b+416, lQ, lR, lS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[428]))) = cs
	if cs == 0 {
		goto a
	}
	V = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	lY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[216])))
	lZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	ct = Fn5791(m, b+84, b+416, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[432]))) = ct
	if ct == 0 {
		goto a
	}
	i = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l2
	n2 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n2
	l3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l4
	n3 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = n3
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[436])))
	l6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l8
	cu = Fn5791(m, b+80, b+416, l7, l6, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[438]))) = cu
	if cu == 0 {
		goto a
	}
	o = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = md
	n4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = n4
	me = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	mg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[442])))
	cv = Fn5791(m, b+76, b+416, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[443]))) = cv
	if cv == 0 {
		goto a
	}
	an = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[445])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[446])))
	cw = Fn5791(m, b+72, b+416, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[447]))) = cw
	if cw == 0 {
		goto a
	}
	W = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	mt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[450])))
	mu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[451])))
	cx = Fn5791(m, b+68, b+416, ms, mt, mu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[452]))) = cx
	if cx == 0 {
		goto a
	}
	aZ = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[99])))
	my = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[391])))
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[454])))
	cy = Fn5791(m, b+64, b+416, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[455]))) = cy
	if cy == 0 {
		goto a
	}
	p = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mC
	n5 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n5
	mD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mD
	n6 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n6
	mE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	mG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[339])))
	mH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[457])))
	cz = Fn5791(m, b+60, b+416, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[458]))) = cz
	if cz == 0 {
		goto a
	}
	G = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	mO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[351])))
	mP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[461])))
	cA = Fn5791(m, b+56, b+416, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[462]))) = cA
	if cA == 0 {
		goto a
	}
	x = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	mX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	mY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[466])))
	cB = Fn5791(m, b+52, b+416, mW, mX, mY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[467]))) = cB
	if cB == 0 {
		goto a
	}
	ao = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[470])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[471])))
	cC = Fn5791(m, b+48, b+416, m2, m3, m4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[472]))) = cC
	if cC == 0 {
		goto a
	}
	ap = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[99])))
	m9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	na = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[475])))
	cD = Fn5791(m, b+44, b+416, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[476]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	ng = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[478])))
	nh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[479])))
	cE = Fn5791(m, b+40, b+416, nf, ng, nh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[480]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	nn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[483])))
	no = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[484])))
	cF = Fn5791(m, b+36, b+416, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[485]))) = cF
	if cF == 0 {
		goto a
	}
	aq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	nt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[487])))
	nu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[488])))
	cG = Fn5791(m, b+32, b+416, ns, nt, nu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[489]))) = cG
	if cG == 0 {
		goto a
	}
	ar = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[99])))
	nz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[256])))
	nA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[491])))
	cH = Fn5791(m, b+28, b+416, ny, nz, nA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[492]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	nG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314])))
	nH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[479])))
	cI = Fn5791(m, b+24, b+416, nF, nG, nH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[494]))) = cI
	if cI == 0 {
		goto a
	}
	as = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	nM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[318])))
	nN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[488])))
	cJ = Fn5791(m, b+20, b+416, nL, nM, nN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[496]))) = cJ
	if cJ == 0 {
		goto a
	}
	a0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	nR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[260])))
	nS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[244])))
	cK = Fn5791(m, b+16, b+416, nQ, nR, nS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[498]))) = cK
	if cK == 0 {
		goto a
	}
	a1 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	nW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[251])))
	nX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[252])))
	cL = Fn5791(m, b+12, b+416, nV, nW, nX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[500]))) = cL
	if cL == 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		a2 = 0
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	a3 = 0
	if cN == a3 {
		cQ = a3
		goto c
	}
	a2 = a3
b:
	m.G0 = b + 496
	return a2
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = cQ
	goto b
a:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		a2 = a5
		goto b
	}
	a4 = -1
	cP = cO + a4
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		a2 = a4
		goto b
	}
	cQ = a4
	goto c
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mP, b, d, e7, d1, d2, e8, d3, e9, fa, mQ, mR, bS, mS, cP, fb int32
	var cQ, fc, c, n, mT, fd, mU, fe, mV, cR, mW, mX, mY, ff, fg, cS int32
	var fh, fi, fj, mZ, aX, fk, fl, fm, m0, m1, fn, m2, fo, m3, m4, av int32
	var bT, fp, fq, fr, fs, d4, m5, m6, ft, fu, m7, m8, D, fv, fw, m9 int32
	var na, fx, aY, fy, d5, fz, fA, fB, cT, fC, nb, nc, nd, fD, fE, fF int32
	var ne, d6, nf, bU, fG, fH, ng, nh, ni, fI, A, nj, fJ, nk, fK, nl int32
	var nm, aw, fL, fM, nn, fN, no, fO, np, nq, aZ, nr, ns, d7, d8, fP int32
	var fQ, fR, fS, a0, fT, bV, fU, fV, k, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, nt, nu, f5, f6, cU, f7, nv, f8, d9, f9, ga, bW, nw, nx int32
	var ny, nz, ea, gb, gc, gd, nA, nB, nC, cV, ge, eb, gf, ec, gg, gh int32
	var bX, bY, gi, gj, y, gk, gl, nD, ed, ax, bZ, gm, nE, nF, gn, gp int32
	var gq, gr, gs, t, V, nG, nH, nI, nJ, gt, nK, gu, nL, gv, nM, nN int32
	var a1, gw, gx, nO, gy, nP, gz, nQ, gA, nR, nS, ay, gB, gC, nT, nU int32
	var b0, gD, gE, nV, nW, E, gF, gG, gH, gI, nX, nY, nZ, n0, gJ, gK int32
	var ah, gL, gM, gN, az, n1, gO, n2, gP, n3, n4, a2, gQ, gR, n5, gS int32
	var n6, gT, n7, gU, n8, n9, aA, gV, gW, gX, gY, ee, oa, ef, cW, b1 int32
	var gZ, b2, g0, g1, ob, g2, g3, g4, cX, f, oc, od, g5, oe, of, e int32
	var g6, eg, g7, og, oh, oi, g8, oj, eh, ok, b3, g9, ha, ol, om, on int32
	var hb, F, oo, hc, op, hd, oq, or, aB, os, he, ot, hf, ou, ov, a3 int32
	var hg, ow, ox, ei, ej, hh, hi, hj, hk, hl, b4, hm, a4, hn, l, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, oy, oz, hx, hy, cY, hz, oA, hA int32
	var ek, hB, hC, b5, oB, oC, oD, oE, el, hD, hE, hF, oF, oG, oH, cZ int32
	var hG, em, hH, en, hI, hJ, b6, b7, hK, hL, z, hM, hN, oI, eo, aC int32
	var b8, hO, oJ, oK, hP, hQ, hR, hS, hT, h, g, oL, oM, oN, oO, oP int32
	var hU, oQ, hV, oR, oS, o, hW, oT, oU, oV, oW, hX, hY, c0, oX, oY int32
	var oZ, o0, o1, hZ, aD, h0, h1, ai, b9, ep, p, h2, o2, o3, h3, h4 int32
	var h5, h6, h7, c1, o4, h8, o5, eq, c2, c3, c4, h9, c5, i, ca, er int32
	var ia, G, H, s, o6, o7, ib, o8, es, ic, et, id, ie, eu, ev, ig int32
	var ih, o9, pa, pb, ew, ii, ij, cb, u, ik, il, I, pc, ex, aE, pd int32
	var im, ey, in, ez, io, pe, c6, v, w, pf, ip, pg, iq, ph, pi, B int32
	var ir, pj, pk, pl, pm, pn, po, is, eA, pp, it, cc, pq, pr, eB, eC int32
	var iu, iv, iw, ix, cd, a5, iy, iz, r, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, ps, eD, pt, ce, iJ, iK, pu, pv, pw, iL, x, iM, iN, px int32
	var py, aF, iO, iP, pz, pA, iQ, iR, iS, aG, W, iT, iU, iV, iW, pB int32
	var iX, pC, iY, pD, pE, aH, iZ, pF, pG, eE, eF, i0, i1, i2, i3, aI int32
	var i4, a6, i5, pH, aJ, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, c7, jl, jm, jn, jo, jp, jq, eG, eH, c8, eI, jr int32
	var js, c9, da, db, jt, ju, cf, cg, ch, dc, dd, de, jv, jw, ci, cj int32
	var jx, ck, df, dg, dh, jy, jz, cl, cm, cn, jA, jB, di, dj, dk, C int32
	var aj, jC, co, jD, cp, jE, j, J, jF, pI, eJ, pJ, cq, jG, jH, pK int32
	var pL, pM, jI, q, pN, pO, pP, pQ, jJ, pR, jK, eK, jL, eL, eM, jM int32
	var jN, eN, jO, pS, cr, jP, eO, eP, jQ, pT, jR, eQ, a7, pU, pV, pW int32
	var dl, eR, jS, eS, jT, pX, jU, eT, jV, pY, jW, cs, eU, pZ, dm, jX int32
	var jY, p0, p1, dn, jZ, j0, j1, j2, j3, j4, eV, do, j5, j6, j7, j8 int32
	var dp, j9, ka, kb, kc, kd, ke, ct, cu, cv, cw, kf, dq, kg, kh, ki int32
	var kj, kk, kl, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, eW, km int32
	var kn, ko, p2, kp, kq, p3, p4, p5, bj, kr, ks, kt, ku, kv, eX, eY int32
	var eZ, kw, cx, p6, p7, ak, p8, p9, e0, e1, kx, ky, kz, kA, kB, kC int32
	var bk, dr, qa, aK, kD, kE, kF, kG, kH, kI, kJ, kK, kL, bl, cy, al int32
	var am, an, ao, ap, aq, ar, kM, qb, e2, qc, cz, kN, kO, qd, qe, qf int32
	var kP, X, qg, qh, e3, e4, kQ, kR, kS, kT, bm, cA, kU, kV, kW, cB int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bn, k8, k9, la, qi int32
	var lb, lc, qj, qk, ql, as, bo, bp, bq, ld, ds, dt, du, dv, dw, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, dx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e5, dy, dz, dA, dB, lJ int32
	var lK, lL, lM, lN, cC, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, lZ, l4, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, l5, l6, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, K, L, N, O, P, Q, R, Y, S, T, mm, e6, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, mn, mo, Z, aa, mp, mq, mr, ms, bN int32
	var bO, bP, bQ, bR, mt, mu, ab, U, at, au, ac, ad, ae, af, ag, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, dZ, mH, mI, d0, mJ int32
	var mK, mL, mM, mN, mO, cN, cO int32
	_, _, _, _, _, _, _, _, _ = mY, nz, nC, oE, oH, o1, p1, p5, ql
	mP = m.G0
	b = mP - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bV
	}
	cN = b
	cO = 0
l:
	m.G0 = cN + 160
	return cO
bV:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e7
	if l3 == e7 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d1 <= -1 {
		goto c
	}
	if d1 == 0 {
		goto an
	}
	if l2 != 2 {
		goto ao
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < e8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = e8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	fa = 0
	mQ = m.G1
	mR = Fn8310(m, l3, l1+l2<<2, b+144, d, b+136, fa, d1, mQ+30276, 1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mR < fa {
		goto bY
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c = bS
	n = mS
bZ:
	mT = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[501])))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fe == 0 {
		goto b0
	}
	mV = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, c, fd)
	a = m.M
	aX = mV
b1:
	fk = 451
	if aX != 0 {
		goto b2
	}
	Z = 0
	aa = fk
a:
	mp = Z
	mq = aa
	mr = 0
b3:
	ms = 0
	bN = mp
	bO = mq
	bP = mr
	bQ = ms
	bR = ms
e:
	mt = m.G1
	Fn8113(m, mt+30044, bO, mt+2298)
	a = m.M
	mu = 0
	ab = bN
	U = b
	at = d
	au = mu
	ac = 0
	ad = bP
	ae = bQ
	af = bR
	ag = mu
f:
	if ab == 0 {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mv {
		goto u
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mw
	if mw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ad == 0 {
		goto v
	}
	mx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mx {
		goto v
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = my
	if my != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mz {
		goto w
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mA
	if mA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	mB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mB {
		goto x
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mC
	if mC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	mD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mD {
		goto y
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mE
	if mE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	mF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mF {
		goto z
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mG
	if mG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if dZ == 0 {
		goto A
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mH {
		goto A
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mI
	if mI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+140))
	if d0 == 0 {
		goto B
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mJ {
		goto B
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mK
	if mK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
B:
	mL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= mL {
		cN = U
		cO = au
		goto l
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mM
	if mM != 0 {
		cN = U
		cO = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cN = U
	cO = au
	goto l
C:
	mO = m.G1
	Fn8113(m, mO+30044, 450, mO+2298)
	a = m.M
	cN = b
	cO = 0
	goto l
b4:
	mN = fj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mN
	if mN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto C
b0:
	mZ = m.Env.PyObject_GetAttr(m, c, fd)
	a = m.M
	aX = mZ
	goto b1
c:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cS == 0 {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fh {
		goto D
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = fi
	if fi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
D:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if fj < 1073741824 {
		goto b4
	}
	goto C
bY:
	if bS == 0 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ff {
		goto c
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fg
	if fg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR + 30276
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR + 21592
	mW = m.G15
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, cR+102398, b+112)
	a = m.M
	goto c
an:
	if l2 != 2 {
		goto ao
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fc {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fc + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	c = cP
	n = cQ
	goto bZ
b2:
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fl {
		goto ap
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fm
	if fm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ap:
	m0 = m.G5
	if aX == m0 {
		goto E
	}
	m1 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[501])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fo == 0 {
		goto b7
	}
	m3 = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	av = m3
b8:
	bT = 0
	if av == bT {
		bN = bT
		bO = fk
		bP = bT
		bQ = bT
		bR = bT
		goto e
	}
	fp = 0
	fq = Fn8391(m, n, av)
	a = m.M
	if fp <= fq {
		goto b9
	}
	bo = fp
	bp = av
	bq = 451
g:
	ld = 0
	ds = bo
	dt = bp
	du = ld
	dv = bq
	dw = ld
F:
	le = 0
	lf = ds
	lg = dt
	lh = le
	li = du
	lj = le
	lk = dv
	ll = dw
ca:
	lm = 0
	ln = lf
	lo = lg
	lp = lh
	lq = li
	lr = lj
	ls = lk
	lt = lm
	lu = lm
	lv = ll
cb:
	lw = 0
	lx = ln
	dx = lo
	ly = lp
	lz = lw
	lA = lq
	lB = lr
	lC = ls
	lD = lw
	lE = lt
	lF = lu
	lG = lv
cc:
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto aq
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lI
	if lI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aq:
	br = lx
	bs = lF
	bt = ly
	bu = lz
	bv = lG
	bw = lA
	bx = lB
	by = lC
	bz = lD
	bA = lE
	bB = 0
m:
	e5 = 0
	if bu == e5 {
		bC = br
		bD = bs
		bE = e5
		bF = bt
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		bM = bB
		goto n
	}
	dC = br
	dD = bs
	dE = e5
	dF = bt
	dG = bu
	dH = bv
	dI = bw
	dJ = bx
	dK = by
	dL = bz
	dM = bA
	dN = bB
cd:
	lZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lZ {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = l4
	if l4 != 0 {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	bC = dC
	bD = dD
	bE = dE
	bF = dF
	bG = dH
	bH = dI
	bI = dJ
	bJ = dK
	bK = dL
	bL = dM
	bM = dN
n:
	if bD == 0 {
		aL = bC
		aM = b
		aN = d
		aO = bE
		aP = bF
		aQ = bG
		aR = bH
		aS = bI
		aT = bJ
		aU = bK
		aV = bL
		aW = bM
		goto G
	}
	dO = bC
	dP = bD
	dQ = bE
	dR = bF
	dS = bG
	dT = bH
	dU = bI
	dV = bJ
	dW = bK
	dX = bL
	dY = bM
ce:
	l5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < l5 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = l6
	if l6 != 0 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	aL = dO
	aM = b
	aN = d
	aO = dQ
	aP = dR
	aQ = dS
	aR = dT
	aS = dU
	aT = dV
	aU = dW
	aV = dX
	aW = dY
G:
	if aO == 0 {
		goto H
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l7 {
		goto H
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l8
	if l8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aU == 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l9 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ma
	if ma != 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	mb = aL
	mc = aM
	md = aN
	me = aP
	mf = aQ
	mg = aR
	mh = aS
	mi = aT
	mj = aU
	mk = aV
	ml = aW
cf:
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
	K = mb
	L = mc
	N = md
	O = me
	P = mf
	Q = mg
	R = mh
	Y = mi
	S = mk
	T = ml
b:
	mm = m.G1
	Fn8113(m, mm+30044, Y, mm+2298)
	a = m.M
	e6 = 0
	if T == e6 {
		ab = K
		U = L
		at = N
		au = e6
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto f
	}
	cD = K
	cE = L
	cF = N
	cG = e6
	cH = O
	cI = P
	cJ = Q
	cK = R
	cL = S
	cM = T
ar:
	mn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mn {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mo
	if mo != 0 {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	ab = cD
	U = cE
	at = cF
	au = cG
	ac = cH
	ad = cI
	ae = cJ
	af = cK
	ag = cL
	goto f
I:
	Z = 0
	aa = 454
	goto a
as:
	lY = 0
	dC = lY
	dD = lO
	dE = lP
	dF = lQ
	dG = lR
	dH = lS
	dI = lT
	dJ = lU
	dK = lV
	dL = lW
	dM = lX
	dN = lY
	goto cd
at:
	cC = 0
	lO = lJ
	lP = lK
	lQ = cC
	lR = lL
	lS = cC
	lT = cC
	lU = cC
	lV = lM
	lW = lN
	lX = cC
	goto as
o:
	lJ = 0
	lK = dy
	lL = dz
	lM = dA
	lN = dB
	goto at
au:
	k9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k9 {
		goto av
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = la
	if la != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	qi = Fn8344(m)
	a = m.M
	if qi != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k8
	lb = m.G1
	if ax != 0 {
		goto ch
	}
	lc = 21592
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb + lc
	qj = m.G35
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, lb+44210, b+96)
	a = m.M
cg:
	as = 0
	br = as
	bs = as
	bt = as
	bu = ax
	bv = as
	bw = as
	bx = as
	by = 454
	bz = as
	bA = as
	bB = 0
	goto m
aw:
	k7 = m.G1
	Fn8113(m, k7+30044, k6, k7+2298)
	a = m.M
	bn = 0
	cD = t
	cE = b
	cF = d
	cG = bn
	cH = bn
	cI = bn
	cJ = bn
	cK = bn
	cL = bn
	cM = V
	goto ar
J:
	kM = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[502])))
	e2 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[503])))
	qc = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, qb, e2, qc)
	a = m.M
	if cz == 0 {
		goto cj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kN {
		X = cz
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = kN + 1
	X = cz
ax:
	qg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qh = m.G28
	if qg == qh {
		goto ck
	}
	bm = 0
	cA = X
	kU = -2147483646
	kV = b + 148
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	kW = 0
	cB = Fn8111(m, cA, kV, kU, kW)
	a = m.M
	if bm == kW {
		goto K
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kX {
		goto K
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kY
	if kY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	kZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kZ {
		goto ay
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = k0
	if k0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ay:
	k1 = 475
	if cB == 0 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k2 = 0
	Fn8148(m, cB, k2, k2)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	k5 = 475
	if k4 == 0 {
		mb = al
		mc = b
		md = d
		me = am
		mf = an
		mg = ao
		mh = ap
		mi = k5
		mj = cB
		mk = aq
		ml = ar
		goto cf
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = k5
	S = aq
	T = ar
	goto b
az:
	if kw == 0 {
		goto cm
	}
	cx = 0
	al = t
	am = cx
	an = cx
	ao = cx
	ap = cx
	aq = cx
	ar = V
	goto J
E:
	nK = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[501])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gv == 0 {
		goto cn
	}
	nM = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, gu)
	a = m.M
	a1 = nM
co:
	if a1 == 0 {
		goto aA
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aB:
	nO = m.G5
	if a1 == nO {
		goto aC
	}
	gy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gy {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gy + 1
cp:
	nP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[501])))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if gA == 0 {
		goto cq
	}
	nR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	ay = nR
cr:
	gB = 457
	gC = 0
	if ay != 0 {
		goto cs
	}
	dy = 0
	dz = n
	dA = gB
	dB = gC
	goto o
b7:
	m4 = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	av = m4
	goto b8
b9:
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aD
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	if fq == 0 {
		goto E
	}
	d4 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[504])))
	ft = m.Env.PyDict_Contains(m, d, m6)
	a = m.M
	if !(d4 <= ft) {
		Z = d4
		aa = 451
		goto a
	}
	if ft != 1 {
		goto E
	}
	fu = 453
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[504])))
	D = Fn8354(m, d, m8)
	a = m.M
	if D == 0 {
		Z = d4
		aa = fu
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fv + 1
ct:
	fw = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	fx = 0
	aY = m.Env.PyObject_VectorcallMethod(m, na, b+144, int32(-2147483646), fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto L
	}
	d5 = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		fA = d5
		goto cu
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto L
	}
	fA = fz
cu:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	cT = 0
	if aY == cT {
		bN = fx
		bO = fu
		bP = cT
		bQ = cT
		bR = cT
		goto e
	}
	fC = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[504])))
	nd = m.Env.PyDict_SetItem(m, d, nc, aY)
	a = m.M
	if !(fC <= nd) {
		bo = fC
		bp = aY
		bq = 453
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fD {
		goto aE
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	if fE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	fF = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[502])))
	d6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[507])))
	nf = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ne, d6, nf)
	a = m.M
	if bU == 0 {
		goto cv
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fG {
		A = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fG + 1
	A = bU
aF:
	nj = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[508])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if fK == 0 {
		goto cw
	}
	nl = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	aw = nl
cx:
	fL = 454
	fM = 0
	if aw != 0 {
		goto cy
	}
	dy = 0
	dz = A
	dA = fL
	dB = fM
	goto o
cv:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cz
	}
	ng = m.G17
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, fH, nh)
	a = m.M
	if ni == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	fI = Fn8120(m, d6)
	a = m.M
	if fI == 0 {
		goto I
	}
	A = fI
	goto aF
cw:
	nm = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	aw = nm
	goto cx
cy:
	nn = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[509])))
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if fO == 0 {
		goto cA
	}
	np = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	aZ = np
cB:
	if aZ == 0 {
		dy = aw
		dz = A
		dA = fL
		dB = fM
		goto o
	}
	nr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ns = m.G28
	if nr == ns {
		goto cC
	}
	a0 = 0
	fT = b + 144 | 4
	bV = A
	fU = -2147483645
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	fV = 0
	k = Fn8111(m, bV, fT, fU, fV)
	a = m.M
	if a0 == fV {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fY {
		goto aG
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	f2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f2 {
		goto aI
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3
	if f3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if k == 0 {
		goto I
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nt = m.G29
	if f4 == nt {
		goto cE
	}
	nu = m.G12
	if f4 != nu {
		goto cF
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != 2 {
		bW = f5
		goto aJ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f7 {
		f8 = f6
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f7 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = nv
cG:
	d9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if f9 <= 1073741823 {
		ec = d9
		gg = cU
		gh = f9
		goto aK
	}
	bX = d9
	bY = cU
aL:
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gi {
		t = bX
		V = bY
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gj
	if gj == 0 {
		gq = bX
		gr = bY
		gs = k
		goto aM
	}
	t = bX
	V = bY
p:
	nG = m.G23
	if t == nG {
		goto aN
	}
	nH = m.G24
	if t == nH {
		goto aN
	}
	nI = m.G5
	if t != nI {
		goto cH
	}
aN:
	nJ = m.G23
	kw = base.B2i32(t == nJ)
	goto az
cA:
	nq = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	aZ = nq
	goto cB
cC:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < fP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = fP + 1
cI:
	fQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fQ + 1
cJ:
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	a0 = d8
	fT = b + 144
	bV = d7
	fU = 4
	goto cD
aM:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	t = gq
	V = gr
	goto p
cK:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto aP
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	nD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	ax = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ax != 0 {
		goto cL
	}
	k8 = 0
	goto au
aQ:
	bo = 0
	bp = k
	bq = 454
	goto g
cF:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto cK
	}
	goto aQ
aK:
	*(*int32)(unsafe.Add(a, uint32(ec))) = gh + 1
	bX = ec
	bY = gg
	goto aL
cM:
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cN:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= gf {
		bX = eb
		bY = cV
		goto aL
	}
	ec = eb
	gg = cV
	gh = gf
	goto aK
aJ:
	if bW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	nw = m.G1
	nx = m.G35
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+102482, b+64)
	a = m.M
	goto aQ
cE:
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ga == 2 {
		goto cM
	}
	bW = ga
	goto aJ
cO:
	ea = 0
	gb = 454
	if bW < ea {
		bo = ea
		bp = k
		bq = gb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	gc = m.G1
	if bW == 1 {
		goto cP
	}
	gd = 21592
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gc + gd
	nA = m.G35
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, gc+44210, b+80)
	a = m.M
	bo = ea
	bp = k
	bq = gb
	goto g
cP:
	gd = 102944
	goto cQ
cL:
	bZ = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bZ == 0 {
		k8 = 1
		goto au
	}
	gm = 0
	nE = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nF = Fn8343(m, nE, 2)
	a = m.M
	if !(gm <= nF) {
		lJ = gm
		lK = y
		lL = ax
		lM = 454
		lN = bZ
		goto at
	}
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		t = bZ
		V = ax
		goto p
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		t = bZ
		V = ax
		goto p
	}
	gq = bZ
	gr = ax
	gs = y
	goto aM
cH:
	gt = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= gt {
		kw = gt
		goto az
	}
	k6 = 455
	goto aw
cn:
	nN = m.Env.PyObject_GetAttr(m, c, gu)
	a = m.M
	a1 = nN
	goto co
aA:
	Z = 0
	aa = 457
	goto a
aR:
	Z = 0
	aa = 463
	goto a
N:
	bN = eY
	bO = eZ
	bP = f
	bQ = e
	bR = 0
	goto e
aS:
	eY = eg
	eZ = 466
	goto N
aT:
	eX = 0
	lO = kr
	lP = ks
	lQ = eX
	lR = kt
	lS = f
	lT = e
	lU = eX
	lV = ku
	lW = kv
	lX = eX
	goto as
aU:
	kn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	p2 = Fn8344(m)
	a = m.M
	if p2 != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km
	kp = m.G1
	if aC != 0 {
		goto cS
	}
	kq = 21592
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kp + kq
	p3 = m.G35
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, kp+44210, b+32)
	a = m.M
cR:
	bj = 0
	br = bj
	bs = bj
	bt = bj
	bu = aC
	bv = f
	bw = e
	bx = bj
	by = 466
	bz = bj
	bA = bj
	bB = 0
	goto m
O:
	bN = h
	bO = eW
	bP = f
	bQ = e
	bR = g
	goto e
h:
	if a9 == 0 {
		goto cU
	}
	lx = a8
	dx = a9
	ly = bh
	lz = bf
	lA = bb
	lB = ba
	lC = bc
	lD = bd
	lE = be
	lF = bg
	lG = bi
	goto cc
aC:
	n1 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[501])))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if gP == 0 {
		goto cV
	}
	n3 = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	a2 = n3
cW:
	if a2 != 0 {
		goto cX
	}
	Z = 0
	aa = 458
	goto a
cq:
	nS = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	ay = nS
	goto cr
cs:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[510])))
	b0 = m.Env.PyNumber_Add(m, ay, nU)
	a = m.M
	if b0 == 0 {
		dy = ay
		dz = n
		dA = gB
		dB = gC
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	E = m.Env.PyObject_VectorcallMethod(m, nW, b+144, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		goto aX
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto aY
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gI
	if gI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aY:
	if E == 0 {
		goto aA
	}
	nX = m.G23
	if E == nX {
		goto aZ
	}
	nY = m.G24
	if E == nY {
		goto aZ
	}
	nZ = m.G5
	if E != nZ {
		goto cY
	}
aZ:
	n0 = m.G23
	gL = base.B2i32(E == n0)
cZ:
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto a0
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	if gL != 0 {
		goto aC
	}
	az = 0
	al = az
	am = az
	an = az
	ao = az
	ap = az
	aq = az
	ar = az
	goto J
cY:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gJ <= gK {
		gL = gK
		goto cZ
	}
	ah = 0
	a8 = ah
	a9 = E
	ba = ah
	bb = ah
	bc = 457
	bd = ah
	be = ah
	bf = gJ
	bg = ah
	bh = ah
	bi = ah
	goto h
cV:
	n4 = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	a2 = n4
	goto cW
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	n5 = m.G5
	if a2 != n5 {
		goto c0
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gS {
		f = n
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gS + 1
	f = n
a2:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[504])))
	g5 = m.Env.PyDict_GetItemWithError(m, d, od)
	a = m.M
	if g5 != 0 {
		e = g5
		goto a3
	}
	oe = m.G5
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		e = oe
		goto a3
	}
	mp = 0
	mq = 464
	mr = f
	goto b3
a4:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if hZ != 0 {
		goto c1
	}
	if 1073741823 < aD {
		goto a5
	}
	h0 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a5:
	h1 = 0
	ai = m.Env.PyList_New(m, h1)
	a = m.M
	if ai == h1 {
		eW = hW
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	if b9 == 1073741823 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b9 == 0 {
		ep = ai
		goto a6
	}
	p = ai
d:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	o2 = m.G12
	if h2 == o2 {
		goto c2
	}
	o3 = m.G29
	if h2 != o3 {
		goto c3
	}
c2:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h3 <= 1073741823 {
		goto c4
	}
	c5 = 0
	i = p
	ca = 0
P:
	er = b + 148
	ia = 0
	G = ia
	H = c5
	s = ia
q:
	if ca != 0 {
		goto c5
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o7 = m.G12
	ib = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o6 != o7 {
		goto c6
	}
	if ib <= H {
		goto r
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(o8+H<<2)))
	ic = *(*int32)(unsafe.Add(a, uint32(es)))
	if ic < 1073741824 {
		ie = ic
		eu = es
		goto a7
	}
	ev = es
a8:
	cb = H + 1
	u = ev
c7:
	if G == 0 {
		goto Q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ik {
		goto Q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = il
	if il != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ex = pc
c8:
	aE = *(*int32)(unsafe.Add(a, uint32(ex)))
	if aE == 0 {
		goto c9
	}
	pd = m.G5
	if aE != pd {
		goto da
	}
c9:
	im = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if im != 0 {
		ex = im
		goto c8
	}
	ey = 0
	c6 = ey
	v = ey
	w = ey
db:
	pf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[512])))
	pg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if iq == 0 {
		goto dc
	}
	ph = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, u, ip)
	a = m.M
	B = ph
dd:
	ir = 471
	if B == 0 {
		dk = ir
		C = s
		goto R
	}
	pj = m.G5
	if h != pj {
		goto de
	}
	pk = m.G1
	pl = m.G15
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+55479)
	a = m.M
df:
	ck = B
	df = 471
	dg = s
	dh = 0
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jy {
		goto ba
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jz
	if jz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ba:
	if dh == 0 {
		dk = df
		C = dg
		goto R
	}
	cl = df
	cm = dg
	cn = dh
bb:
	jA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jA {
		di = cl
		dj = cm
		goto S
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jB
	if jB != 0 {
		di = cl
		dj = cm
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	di = cl
	dj = cm
S:
	dk = di
	C = dj
R:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	if aj != 0 {
		goto dg
	}
	jC = 0
	j = jC
	J = jC
T:
	jF = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[502])))
	eJ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[503])))
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, pI, eJ, pJ)
	a = m.M
	if cq == 0 {
		goto dh
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		q = cq
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jG + 1
	q = cq
bc:
	if j == q {
		dm = 1
		goto U
	}
	pN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+84))
	if -1 < pO {
		goto V
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pP&64 == 0 {
		goto V
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < jJ {
		goto bd
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if pR&64 == 0 {
		goto bd
	}
	jK = 1
	if j == q {
		cr = jK
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eK == 0 {
		goto di
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if 1 <= jL {
		goto dj
	}
	jP = 0
dk:
	dm = jP
U:
	jX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jX {
		goto be
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jY
	if jY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
be:
	if aj == 0 {
		goto bf
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if p0 == J {
		goto bf
	}
	p1 = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
bf:
	dn = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aj
	if dn == 0 {
		goto W
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jZ {
		goto W
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j0
	if j0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j1 {
		goto X
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j2
	if j2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if J == 0 {
		goto Y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j3 {
		goto Y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j4
	if j4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if dm != 0 {
		goto dl
	}
	eV = 0
	ct = eV
	cu = dk
	cv = eV
	cw = eV
dm:
	kf = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = c6
	if dq == 0 {
		goto Z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kg {
		goto Z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kh
	if kh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Z:
	if v == 0 {
		goto aa
	}
	ki = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if w == 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kk {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kl
	if kl != 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a8 = h
	a9 = ct
	ba = g
	bb = e
	bc = cu
	bd = cv
	be = C
	bf = cw
	bg = i
	bh = u
	bi = f
	goto h
bg:
	oX = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oX
	oY = m.G1
	oZ = m.G15
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, oY+60018, b+48)
	a = m.M
	goto aR
c0:
	n6 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[501])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gU == 0 {
		goto dn
	}
	n8 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	aA = n8
do:
	if aA == 0 {
		goto aR
	}
	gV = m.Env.PyObject_Size(m, aA)
	a = m.M
	if gV != -1 {
		goto dp
	}
	bo = 0
	bp = aA
	bq = 463
	goto g
dn:
	n9 = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	aA = n9
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	gY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gY)+56))
	if ee == 0 {
		goto bg
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if oa == 0 {
		goto bg
	}
	ef = 463
	cW = 0
	b1 = m.Env.PyLong_FromSsize_t(m, gV+1)
	a = m.M
	if b1 == cW {
		Z = cW
		aa = ef
		goto a
	}
	gZ = m.G5
	b2 = m.Env.PySlice_New(m, b1, gZ, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bi:
	if b2 == 0 {
		Z = cW
		aa = ef
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	g2 = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bj:
	cX = 0
	if g2 == cX {
		bN = cW
		bO = ef
		bP = cX
		bQ = cX
		bR = cX
		goto e
	}
	f = g2
	goto a2
a3:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
dq:
	eg = 0
	g7 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[504])))
	oh = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[513])))
	oi = m.Env.PyDict_SetItem(m, d, og, oh)
	a = m.M
	if !(eg <= oi) {
		eY = eg
		eZ = 465
		goto N
	}
	g8 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[502])))
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[507])))
	ok = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eh, ok)
	a = m.M
	if b3 == 0 {
		goto dr
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g9 {
		F = b3
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = g9 + 1
	F = b3
bk:
	oo = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[508])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hd == 0 {
		goto ds
	}
	oq = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, hc)
	a = m.M
	aB = oq
dt:
	if aB != 0 {
		goto du
	}
	hg = 0
dv:
	kr = 0
	ks = hg
	kt = F
	ku = 466
	kv = 0
	goto aT
dr:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto dw
	}
	ol = m.G17
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, ha, om)
	a = m.M
	if on == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hb = Fn8120(m, eh)
	a = m.M
	if hb == 0 {
		goto aS
	}
	F = hb
	goto bk
ds:
	or = m.Env.PyObject_GetAttr(m, c, hc)
	a = m.M
	aB = or
	goto dt
dx:
	ow = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ox = m.G28
	if ow == ox {
		goto dy
	}
	hl = b + 144 | 4
	b4 = F
	hm = -2147483645
	a4 = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	hn = 0
	l = Fn8111(m, b4, hl, hm, hn)
	a = m.M
	if a4 == hn {
		goto ab
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ab
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ab:
	hq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hq {
		goto bl
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hr
	if hr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	hs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hs {
		goto bm
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ht
	if ht != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if l != 0 {
		goto dA
	}
	eY = 0
	eZ = 466
	goto N
du:
	os = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[509])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if hf == 0 {
		goto dB
	}
	ou = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	a3 = ou
dC:
	if a3 != 0 {
		goto dx
	}
	hg = aB
	goto dv
dB:
	ov = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	a3 = ov
	goto dC
dy:
	ei = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hh {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hh + 1
dD:
	hi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hi + 1
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto bo
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bo:
	hl = b + 144
	b4 = ei
	hm = 4
	a4 = ej
	goto dz
dA:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oy = m.G29
	if hw == oy {
		goto dF
	}
	oz = m.G12
	if hw != oz {
		goto dG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hx != 2 {
		b5 = hx
		goto bp
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hz {
		hA = hy
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hz + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hA = oA
dH:
	ek = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hB <= 1073741823 {
		en = ek
		hI = hB
		hJ = cY
		goto bq
	}
	b6 = ek
	b7 = cY
br:
	hK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hK {
		h = b6
		g = b7
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hL
	if hL == 0 {
		hR = b6
		hS = l
		hT = b7
		goto bs
	}
	h = b6
	g = b7
s:
	oL = m.G5
	if e == oL {
		goto bt
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[504])))
	oO = m.Env.PyObject_SetItem(m, h, oN, e)
	a = m.M
	if 0 <= oO {
		goto bt
	}
	eW = 468
	goto O
bs:
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
	h = hR
	g = hT
	goto s
dI:
	hM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hM {
		goto bu
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hN
	if hN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bu:
	oI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	aC = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aC != 0 {
		goto dJ
	}
	km = 0
	goto aU
bv:
	ds = 0
	dt = l
	du = e
	dv = 466
	dw = f
	goto F
dG:
	z = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if z != 0 {
		goto dI
	}
	goto bv
bq:
	*(*int32)(unsafe.Add(a, uint32(en))) = hI + 1
	b6 = en
	b7 = hJ
	goto br
dK:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hG + 1
dL:
	em = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= hH {
		b6 = em
		b7 = cZ
		goto br
	}
	en = em
	hI = hH
	hJ = cZ
	goto bq
bp:
	if b5 < 3 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oB = m.G1
	oC = m.G35
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+102482, b)
	a = m.M
	goto bv
dF:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hC == 2 {
		goto dK
	}
	b5 = hC
	goto bp
dM:
	el = 0
	hD = 466
	if b5 < el {
		ds = el
		dt = l
		du = e
		dv = hD
		dw = f
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	hE = m.G1
	if b5 == 1 {
		goto dN
	}
	hF = 21592
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hE + hF
	oF = m.G35
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hE+44210, b+16)
	a = m.M
	ds = el
	dt = l
	du = e
	dv = hD
	dw = f
	goto F
dN:
	hF = 102944
	goto dO
dJ:
	b8 = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b8 == 0 {
		km = 1
		goto aU
	}
	hO = 0
	oJ = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	oK = Fn8343(m, oJ, 2)
	a = m.M
	if !(hO <= oK) {
		kr = b8
		ks = z
		kt = aC
		ku = 466
		kv = hO
		goto aT
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		h = b8
		g = aC
		goto s
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hQ
	if hQ != 0 {
		h = b8
		g = aC
		goto s
	}
	hR = b8
	hS = z
	hT = aC
	goto bs
bt:
	oP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[514])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if hV == 0 {
		goto dP
	}
	oR = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	o = oR
dQ:
	hW = 469
	if o == 0 {
		eW = hW
		goto O
	}
	oT = m.G23
	if o == oT {
		goto bw
	}
	oU = m.G24
	if o == oU {
		goto bw
	}
	oV = m.G5
	if o != oV {
		goto dR
	}
bw:
	oW = m.G23
	hZ = base.B2i32(o == oW)
	goto a4
dP:
	oS = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	o = oS
	goto dQ
dR:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto a4
	}
	c0 = 0
	bC = h
	bD = o
	bE = c0
	bF = c0
	bG = f
	bH = e
	bI = g
	bJ = 469
	bK = hX
	bL = c0
	bM = c0
	goto n
a6:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	p = ep
	goto d
c1:
	if 1073741823 < aD {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	if aD == 1073741823 {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		p = o
		goto d
	}
	ep = o
	goto a6
bx:
	if 1073741823 < eq {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	h9 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h9
	if h9 != 0 {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = c2
	i = c3
	ca = c4
	goto P
c3:
	h6 = 469
	h7 = 0
	c1 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if c1 != 0 {
		goto dS
	}
	lf = h
	lg = p
	lh = h7
	li = e
	lj = g
	lk = h6
	ll = f
	goto ca
c4:
	h4 = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = h4
	h5 = 0
	eq = h4
	c2 = h5
	c3 = p
	c4 = h5
	goto bx
dS:
	o4 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(o4)+112))
	if h8 == 0 {
		ln = h
		lo = p
		lp = h7
		lq = e
		lr = g
		ls = h6
		lt = 0
		lu = c1
		lv = f
		goto cb
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(p)))
	eq = o5
	c2 = -1
	c3 = c1
	c4 = h8
	goto bx
r:
	ii = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ij
	if ij != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
by:
	al = h
	am = G
	an = f
	ao = e
	ap = g
	aq = s
	ar = 0
	goto J
c5:
	ig = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ig != 0 {
		cb = H
		u = ig
		goto c7
	}
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto r
	}
	o9 = m.G30
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = Fn8149(m, ih, pa)
	a = m.M
	if pb != 0 {
		goto dT
	}
	ew = 0
	dO = h
	dP = i
	dQ = ew
	dR = G
	dS = f
	dT = e
	dU = g
	dV = 469
	dW = ew
	dX = s
	dY = ew
	goto ce
a7:
	*(*int32)(unsafe.Add(a, uint32(eu))) = ie + 1
	ev = eu
	goto a8
c6:
	if ib <= H {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(i+16+H<<2)))
	id = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < id {
		ev = et
		goto a8
	}
	ie = id
	eu = et
	goto a7
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
da:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = in + 1
dU:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < io {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = io + 1
dV:
	pe = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	c6 = aE
	v = ez
	w = pe
	goto db
dc:
	pi = m.Env.PyObject_GetAttr(m, u, ip)
	a = m.M
	B = pi
	goto dd
ac:
	di = 472
	dj = r
	goto S
t:
	ab = h
	U = b
	at = d
	au = i7
	ac = u
	ad = f
	ae = e
	af = g
	ag = r
	goto f
bz:
	pq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pr = m.G28
	if pq == pr {
		goto dW
	}
	cd = B
	a5 = 0
	iy = -2147483647
	iz = er
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	r = m.Env.PyObject_VectorcallDict(m, cd, iz, iy, cc)
	a = m.M
	if a5 == 0 {
		goto ad
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto ad
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ad:
	iC = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iC {
		goto bA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iD
	if iD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bA:
	iE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iE {
		goto bB
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iF
	if iF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bB:
	if r == 0 {
		dk = ir
		C = s
		goto R
	}
	if s == 0 {
		goto ae
	}
	iG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iG {
		goto ae
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iH
	if iH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	iI = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[502])))
	eD = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[515])))
	pt = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, ps, eD, pt)
	a = m.M
	if ce == 0 {
		goto dY
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iJ {
		x = ce
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = iJ + 1
	x = ce
bC:
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iM + 1
dZ:
	iN = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = px
	py = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	aF = m.Env.PyObject_VectorcallMethod(m, py, b+144, int32(-2147483646), int32(0))
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iO {
		goto bD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iP
	if iP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	if aF != 0 {
		goto d0
	}
	cl = 472
	cm = r
	cn = x
	goto bb
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	pp = m.G9
	it = Fn8111(m, pp, er, -2147483647, eA)
	a = m.M
	if it != 0 {
		cc = it
		goto bz
	}
	ck = B
	df = 471
	dg = s
	dh = eA
	goto a9
de:
	pn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	po = m.G9
	if pn != po {
		goto d1
	}
	is = m.Env.PyDict_Copy(m, h)
	a = m.M
	if is != 0 {
		cc = is
		goto bz
	}
	goto df
dW:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iu {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iu + 1
d2:
	iv = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iv {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iv + 1
d3:
	iw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iw {
		goto bE
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ix
	if ix != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bE:
	cd = eB
	a5 = eC
	iy = 2
	iz = b + 144
	goto dX
dY:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto d4
	}
	pu = m.G17
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iK, pv)
	a = m.M
	if pw == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iL = Fn8120(m, eD)
	a = m.M
	if iL == 0 {
		goto ac
	}
	x = iL
	goto bC
d0:
	pz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pA = m.G11
	if pz != pA {
		goto d5
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		aG = r
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iQ + 1
	aG = r
bF:
	W = m.Env.PyNumber_Add(m, aF, aG)
	a = m.M
	if W != 0 {
		goto d6
	}
	eG = 0
	eH = aF
	c8 = aG
	eI = x
d7:
	jr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jr {
		goto bG
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = js
	if js != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bG:
	if W == 0 {
		cf = eG
		cg = eH
		ch = eI
		goto af
	}
	c9 = eG
	da = eH
	db = eI
d8:
	jt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jt {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ju
	if ju != 0 {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cf = c9
	cg = da
	ch = db
af:
	if cg == 0 {
		ci = cf
		cj = ch
		goto ag
	}
	dc = cf
	dd = cg
	de = ch
d9:
	jv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jv {
		ci = dc
		cj = de
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jw
	if jw != 0 {
		ci = dc
		cj = de
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ci = dc
	cj = de
ag:
	jx = 472
	if ci == 0 {
		cl = jx
		cm = r
		cn = cj
		goto bb
	}
	ck = ci
	df = jx
	dg = r
	dh = cj
	goto a9
d5:
	iR = 0
	iS = m.Env.PyObject_Str(m, r)
	a = m.M
	if iS == iR {
		dc = iR
		dd = aF
		de = x
		goto d9
	}
	aG = iS
	goto bF
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iT {
		goto bH
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iU
	if iU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bH:
	iV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iV {
		goto bI
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iW
	if iW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bI:
	pB = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[517])))
	pC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if iY == 0 {
		goto ea
	}
	pD = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, r, iX)
	a = m.M
	aH = pD
eb:
	if aH != 0 {
		goto ec
	}
	iZ = 0
	c9 = iZ
	da = iZ
	db = x
	goto d8
ea:
	pE = m.Env.PyObject_GetAttr(m, r, iX)
	a = m.M
	aH = pE
	goto eb
ec:
	pF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pG = m.G28
	if pF == pG {
		goto ed
	}
	aI = 0
	i4 = -2147483648
	a6 = x
	i5 = er
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	pH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[518])))
	if aJ == 0 {
		goto ef
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i6 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i6 + 1
eg:
	i7 = m.Env.PyObject_Vectorcall(m, a6, i5, i4, aJ)
	a = m.M
	if aI == 0 {
		goto ah
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i8 {
		goto ah
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i9
	if i9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	ja = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ja {
		goto bJ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jb
	if jb != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jc {
		goto bK
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jd
	if jd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bK:
	je = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < je {
		goto bL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jf
	if jf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bL:
	jg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	if i7 == 0 {
		goto ac
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ji {
		goto bN
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jj
	if jj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bN:
	jk = *(*int32)(unsafe.Add(a, uint32(I)+92))
	c7 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = c6
	if c7 == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ai:
	if v == 0 {
		goto aj
	}
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto aj
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if w == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jp {
		goto t
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jq
	if jq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto t
ed:
	eE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < i0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = i0 + 1
eh:
	i1 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < i1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = i1 + 1
ei:
	i2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i2 {
		goto bO
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i3
	if i3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	aI = eF
	i4 = 1
	a6 = eE
	i5 = b + 144
	goto ee
ef:
	eG = aI
	eH = 0
	c8 = aH
	eI = a6
	goto d7
dg:
	co = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jD {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jD + 1
ej:
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if cp == 0 {
		j = co
		J = 0
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		j = co
		J = cp
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jE + 1
	j = co
	J = cp
	goto T
dh:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto ek
	}
	pK = m.G17
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_GivenExceptionMatches(m, jH, pL)
	a = m.M
	if pM == 0 {
		goto el
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	jI = Fn8120(m, eJ)
	a = m.M
	if jI != 0 {
		q = jI
		goto bc
	}
el:
	ct = j
	cu = 473
	cv = aj
	cw = J
	goto dm
V:
	pZ = m.Env.PyErr_GivenExceptionMatches(m, j, q)
	a = m.M
	dm = pZ
	goto U
bd:
	if jJ&67108864 == 0 {
		goto V
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= eO {
		goto em
	}
	eU = 0
bP:
	dm = eU
	goto U
i:
	jP = cr
	goto dk
di:
	eN = j
en:
	if eN == 0 {
		goto eo
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if jO != q {
		eN = jO
		goto en
	}
	cr = jK
	goto i
dj:
	eL = eK + 16
	eM = jL + -1
ep:
	jM = *(*int32)(unsafe.Add(a, uint32(eL)))
	jN = base.B2i32(jM == q)
	if jM == q {
		cr = jN
		goto i
	}
	if eM != 0 {
		eL = eL + 4
		eM = eM + -1
		goto ep
	}
	cr = jN
	goto i
eo:
	pS = m.G20
	cr = base.B2i32(q == pS)
	goto i
em:
	eP = q + 16
	jQ = eO
eq:
	pT = *(*int32)(unsafe.Add(a, uint32(eP)))
	if j == pT {
		goto er
	}
	jR = jQ + -1
	if jR != 0 {
		eP = eP + 4
		jQ = jR
		goto eq
	}
	eQ = 0
es:
	a7 = *(*int32)(unsafe.Add(a, uint32(q+16+eQ<<2)))
	pU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+84))
	if -1 < pV {
		goto j
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if pW&64 == 0 {
		goto j
	}
	dl = 1
	if j == a7 {
		cs = dl
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eR == 0 {
		goto et
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if jS < 1 {
		goto j
	}
	eS = eR + 16
	jT = jS
eu:
	pX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if pX == a7 {
		cs = dl
		goto k
	}
	jU = jT + -1
	if jU == 0 {
		goto j
	}
	eS = eS + 4
	jT = jU
	goto eu
er:
	eU = 1
	goto bP
k:
	eU = cs
	goto bP
ev:
	cs = 0
	goto k
j:
	jW = eQ + 1
	if jW != eO {
		eQ = jW
		goto es
	}
	goto ev
et:
	eT = j
ew:
	if eT == 0 {
		goto ex
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+128))
	if jV != a7 {
		eT = jV
		goto ew
	}
	cs = dl
	goto k
ex:
	pY = m.G20
	if a7 == pY {
		cs = dl
		goto k
	}
	goto j
dl:
	do = *(*int32)(unsafe.Add(a, uint32(I)+88))
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = j5
	if do == j5 {
		goto ak
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j6 {
		goto ak
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = j7
	if j7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ak:
	j8 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dp = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = c6
	if dp == 0 {
		goto al
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j9 {
		goto al
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ka
	if ka != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
al:
	if v == 0 {
		goto am
	}
	kb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kb {
		goto am
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kc
	if kc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if w == 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kd {
		G = u
		H = cb
		s = C
		goto q
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ke
	if ke != 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = u
	H = cb
	s = C
	goto q
cU:
	br = a8
	bs = bg
	bt = bh
	bu = bf
	bv = bi
	bw = bb
	bx = ba
	by = bc
	bz = bd
	bA = be
	bB = 0
	goto m
cS:
	kq = 102944
	goto cT
cm:
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[515])))
	ak = Fn8110(m, p7)
	a = m.M
	if ak == 0 {
		k6 = 456
		goto aw
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G28
	if p8 == p9 {
		goto ey
	}
	kB = b + 148
	kC = -2147483648
	bk = ak
	dr = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	qa = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[519])))
	if aK == 0 {
		kK = bk
		kL = dr
		goto eA
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kD {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kD + 1
eB:
	kE = m.Env.PyObject_Vectorcall(m, bk, kB, kC, aK)
	a = m.M
	Fn8074(m, dr)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kF {
		goto bQ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kG
	if kG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kH {
		goto bR
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kI
	if kI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if kE != 0 {
		goto eC
	}
	kJ = 0
	kK = kJ
	kL = kJ
eA:
	bl = 0
	br = t
	bs = bl
	bt = bl
	bu = kK
	bv = bl
	bw = bl
	bx = bl
	by = 456
	bz = kL
	bA = bl
	bB = V
	goto m
ey:
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kx {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kx + 1
eD:
	ky = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ky {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ky + 1
eE:
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kz {
		goto bS
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kA
	if kA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bS:
	kB = b + 144
	kC = 1
	bk = e0
	dr = e1
	goto ez
eC:
	cy = 0
	cD = t
	cE = b
	cF = d
	cG = kE
	cH = cy
	cI = cy
	cJ = cy
	cK = cy
	cL = cy
	cM = V
	goto ar
cj:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto bT
	}
	qd = m.G17
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, kO, qe)
	a = m.M
	if qf != 0 {
		goto eF
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
bT:
	kP = Fn8120(m, e2)
	a = m.M
	if kP != 0 {
		X = kP
		goto ax
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
ck:
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kQ {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kQ + 1
eG:
	kR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kR {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kR + 1
eH:
	kS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bU:
	bm = e4
	cA = e3
	kU = 3
	kV = b + 144
	goto cl
ch:
	lc = 102944
	goto ci
}
